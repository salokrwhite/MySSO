package mysql

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const magicLinkSelectCols = `id, token_hash, poll_token_hash, user_id, email, target_org_id, oidc_query, request_ip, request_device_id, request_ua, verify_code, status, approved_at, approved_ip, expires_at, consumed_at, created_at`

func scanMagicLinkChallenge(row interface{ Scan(...any) error }) (domain.MagicLinkChallenge, error) {
	var item domain.MagicLinkChallenge
	var status string
	var approvedAt sql.NullTime
	var consumedAt sql.NullTime
	if err := row.Scan(
		&item.ID,
		&item.TokenHash,
		&item.PollTokenHash,
		&item.UserID,
		&item.Email,
		&item.TargetOrgID,
		&item.OIDCQuery,
		&item.RequestIP,
		&item.RequestDeviceID,
		&item.RequestUA,
		&item.VerifyCode,
		&status,
		&approvedAt,
		&item.ApprovedIP,
		&item.ExpiresAt,
		&consumedAt,
		&item.CreatedAt,
	); err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	item.Status = domain.MagicLinkStatus(strings.TrimSpace(status))
	if item.Status == "" {
		item.Status = domain.MagicLinkStatusPending
	}
	if approvedAt.Valid {
		t := approvedAt.Time
		item.ApprovedAt = &t
	}
	if consumedAt.Valid {
		t := consumedAt.Time
		item.ConsumedAt = &t
	}
	return item, nil
}

func (s *MySQLStore) SaveMagicLinkChallengeWithinDailyLimit(challenge domain.MagicLinkChallenge, startAt, endAt time.Time, limit int) (bool, error) {
	email := strings.ToLower(strings.TrimSpace(challenge.Email))
	challenge.Email = email
	createdAt := challenge.CreatedAt.UTC()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	status := challenge.Status
	if status == "" {
		status = domain.MagicLinkStatusPending
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	insertFn := func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			UPDATE magic_link_challenges
			SET status = ?, consumed_at = ?
			WHERE email = ? AND target_org_id = ? AND consumed_at IS NULL
		`, string(domain.MagicLinkStatusConsumed), createdAt, email, strings.TrimSpace(challenge.TargetOrgID)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO magic_link_challenges (
				id, token_hash, poll_token_hash, user_id, email, target_org_id, oidc_query,
				request_ip, request_device_id, request_ua, verify_code, status, approved_at, approved_ip,
				expires_at, consumed_at, created_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, '', ?, NULL, ?)
		`,
			challenge.ID,
			challenge.TokenHash,
			challenge.PollTokenHash,
			challenge.UserID,
			email,
			strings.TrimSpace(challenge.TargetOrgID),
			challenge.OIDCQuery,
			strings.TrimSpace(challenge.RequestIP),
			strings.TrimSpace(challenge.RequestDeviceID),
			strings.TrimSpace(challenge.RequestUA),
			strings.TrimSpace(challenge.VerifyCode),
			string(status),
			challenge.ExpiresAt.UTC(),
			createdAt,
		)
		return err
	}

	if limit > 0 {
		cst := time.FixedZone("CST", 8*3600)
		dayDate := startAt.In(cst).Format("2006-01-02")
		targetKey := quotaTargetKey(email)

		if runtimekv.Default().IsRedisActive() {
			ttl := time.Until(endAt)
			if ttl <= 0 {
				ttl = 24 * time.Hour
			}
			if allowed, fromRedis := runtimekv.Default().AllowDailyQuota("email:"+dayDate+":"+targetKey, limit, ttl); fromRedis && !allowed {
				return false, nil
			}
		}

		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return false, err
		}
		defer func() { _ = tx.Rollback() }()

		if _, err := tx.ExecContext(ctx, `
			INSERT IGNORE INTO verification_daily_quotas (channel, target, day_date, send_count, updated_at)
			SELECT 'email', ?, ?, (
				(SELECT COUNT(*) FROM verification_codes WHERE channel = 'email' AND target = ? AND created_at >= ? AND created_at < ?) +
				(SELECT COUNT(*) FROM magic_link_challenges WHERE email = ? AND created_at >= ? AND created_at < ?)
			), ?
		`, targetKey, dayDate, email, startAt, endAt, email, startAt, endAt, createdAt); err != nil {
			return false, err
		}

		res, err := tx.ExecContext(ctx, `
			UPDATE verification_daily_quotas
			SET send_count = send_count + 1, updated_at = ?
			WHERE channel = 'email' AND target = ? AND day_date = ? AND send_count < ?
		`, createdAt, targetKey, dayDate, limit)
		if err != nil {
			return false, err
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return false, nil
		}

		if err := insertFn(tx); err != nil {
			return false, err
		}
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertFn(tx); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *MySQLStore) GetLatestMagicLinkChallenge(email string) (domain.MagicLinkChallenge, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	item, err := scanMagicLinkChallenge(s.db.QueryRow(`
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE email = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, email))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}

func (s *MySQLStore) GetMagicLinkChallengeByTokenHash(tokenHash string) (domain.MagicLinkChallenge, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	item, err := scanMagicLinkChallenge(s.db.QueryRow(`
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE token_hash = ?
		LIMIT 1
	`, tokenHash))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}

func (s *MySQLStore) GetMagicLinkChallengeByPollTokenHash(pollTokenHash string) (domain.MagicLinkChallenge, error) {
	pollTokenHash = strings.TrimSpace(pollTokenHash)
	if pollTokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	item, err := scanMagicLinkChallenge(s.db.QueryRow(`
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE poll_token_hash = ?
		LIMIT 1
	`, pollTokenHash))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}

func (s *MySQLStore) ApproveMagicLinkChallenge(tokenHash, approvedIP string, now time.Time) (domain.MagicLinkChallenge, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE magic_link_challenges
		SET status = ?, approved_at = ?, approved_ip = ?
		WHERE token_hash = ? AND status = ? AND consumed_at IS NULL AND expires_at >= ?
	`, string(domain.MagicLinkStatusApproved), nowUTC, strings.TrimSpace(approvedIP), tokenHash, string(domain.MagicLinkStatusPending), nowUTC)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}

	item, err := scanMagicLinkChallenge(tx.QueryRowContext(ctx, `
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE token_hash = ?
		LIMIT 1
	`, tokenHash))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}

func (s *MySQLStore) RejectMagicLinkChallenge(tokenHash, rejectedIP string, now time.Time) (domain.MagicLinkChallenge, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE magic_link_challenges
		SET status = ?, consumed_at = ?, approved_ip = ?
		WHERE token_hash = ? AND status = ? AND consumed_at IS NULL AND expires_at >= ?
	`, string(domain.MagicLinkStatusRejected), nowUTC, strings.TrimSpace(rejectedIP), tokenHash, string(domain.MagicLinkStatusPending), nowUTC)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}

	item, err := scanMagicLinkChallenge(tx.QueryRowContext(ctx, `
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE token_hash = ?
		LIMIT 1
	`, tokenHash))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}

func (s *MySQLStore) ConsumeApprovedMagicLinkChallenge(pollTokenHash string, now time.Time) (domain.MagicLinkChallenge, error) {
	pollTokenHash = strings.TrimSpace(pollTokenHash)
	if pollTokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE magic_link_challenges
		SET status = ?, consumed_at = ?
		WHERE poll_token_hash = ? AND status = ? AND consumed_at IS NULL AND expires_at >= ?
	`, string(domain.MagicLinkStatusConsumed), nowUTC, pollTokenHash, string(domain.MagicLinkStatusApproved), nowUTC)
	if err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}

	item, err := scanMagicLinkChallenge(tx.QueryRowContext(ctx, `
		SELECT `+magicLinkSelectCols+`
		FROM magic_link_challenges
		WHERE poll_token_hash = ?
		LIMIT 1
	`, pollTokenHash))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		return domain.MagicLinkChallenge{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MagicLinkChallenge{}, err
	}
	return item, nil
}
