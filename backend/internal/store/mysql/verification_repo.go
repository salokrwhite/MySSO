package mysql

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

func (s *MySQLStore) SaveEmailVerificationCode(code domain.EmailVerificationCode) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = 'email' AND target = ? AND purpose = ? AND consumed = 0
	`, code.Email, code.Purpose); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
		VALUES (?, 'email', ?, ?, ?, ?, ?, ?, ?)
	`, code.ID, code.Email, code.Country, code.Purpose, code.Code, code.ExpiresAt, code.Consumed, code.CreatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) SaveEmailVerificationCodeWithinDailyLimit(code domain.EmailVerificationCode, startAt, endAt time.Time, limit int) (bool, error) {
	return s.saveVerificationCodeWithinDailyLimit(
		"email",
		code.Email,
		code.Country,
		code.Purpose,
		code.Code,
		code.ID,
		code.ExpiresAt,
		code.Consumed,
		code.CreatedAt,
		startAt,
		endAt,
		limit,
	)
}

func (s *MySQLStore) CountEmailVerificationCodes(email string, startAt, endAt time.Time) (int, error) {
	var count int
	err := s.db.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM verification_codes WHERE channel = 'email' AND target = ? AND created_at >= ? AND created_at < ?) +
			(SELECT COUNT(*) FROM magic_link_challenges WHERE email = ? AND created_at >= ? AND created_at < ?)
	`, email, startAt, endAt, email, startAt, endAt).Scan(&count)
	return count, err
}

func (s *MySQLStore) GetEmailVerificationCode(email, purpose, code string) (domain.EmailVerificationCode, error) {
	row := s.db.QueryRow(`
		SELECT id, target, country, purpose, code, expires_at, consumed, created_at
		FROM verification_codes
		WHERE channel = 'email' AND target = ? AND purpose = ? AND code = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
		ORDER BY created_at DESC
		LIMIT 1
	`, email, purpose, code)
	var item domain.EmailVerificationCode
	if err := row.Scan(&item.ID, &item.Email, &item.Country, &item.Purpose, &item.Code, &item.ExpiresAt, &item.Consumed, &item.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.EmailVerificationCode{}, ErrNotFound
		}
		return domain.EmailVerificationCode{}, err
	}
	return item, nil
}

func (s *MySQLStore) GetLatestEmailVerificationCode(email, purpose string) (domain.EmailVerificationCode, error) {
	row := s.db.QueryRow(`
		SELECT id, target, country, purpose, code, expires_at, consumed, created_at
		FROM verification_codes
		WHERE channel = 'email' AND target = ? AND purpose = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, email, purpose)
	var item domain.EmailVerificationCode
	if err := row.Scan(&item.ID, &item.Email, &item.Country, &item.Purpose, &item.Code, &item.ExpiresAt, &item.Consumed, &item.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.EmailVerificationCode{}, ErrNotFound
		}
		return domain.EmailVerificationCode{}, err
	}
	return item, nil
}

func (s *MySQLStore) ConsumeEmailVerificationCode(id string) error {
	res, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE id = ? AND channel = 'email' AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) InvalidateEmailVerificationCodes(email, purpose string) error {
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = 'email' AND target = ? AND purpose = ? AND consumed = 0
	`, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(purpose))
	return err
}

func (s *MySQLStore) IncrementEmailVerificationCodeAttempt(email, purpose string, maxAttempts int) error {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET failed_attempts = failed_attempts + 1,
		    consumed = CASE WHEN failed_attempts + 1 >= ? THEN 1 ELSE consumed END
		WHERE channel = 'email' AND target = ? AND purpose = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, maxAttempts, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(purpose))
	return err
}

func (s *MySQLStore) SaveSMSVerificationCode(code domain.SMSVerificationCode) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = 'sms' AND target = ? AND purpose = ? AND consumed = 0
	`, code.Phone, code.Purpose); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
		VALUES (?, 'sms', ?, '', ?, ?, ?, ?, ?)
	`, code.ID, code.Phone, code.Purpose, code.Code, code.ExpiresAt, code.Consumed, code.CreatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) SaveSMSVerificationCodeWithinDailyLimit(code domain.SMSVerificationCode, startAt, endAt time.Time, limit int) (bool, error) {
	return s.saveVerificationCodeWithinDailyLimit(
		"sms",
		code.Phone,
		"",
		code.Purpose,
		code.Code,
		code.ID,
		code.ExpiresAt,
		code.Consumed,
		code.CreatedAt,
		startAt,
		endAt,
		limit,
	)
}

func quotaTargetKey(target string) string {
	cleaned := strings.ToLower(strings.TrimSpace(target))
	if len(cleaned) <= 180 {
		return cleaned
	}
	sum := sha256.Sum256([]byte(cleaned))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (s *MySQLStore) saveVerificationCodeWithinDailyLimit(channel, target, country, purpose, verificationCode, id string, expiresAt time.Time, consumed bool, createdAt, startAt, endAt time.Time, limit int) (bool, error) {
	if limit <= 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return false, err
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, `
			UPDATE verification_codes
			SET consumed = 1
			WHERE channel = ? AND target = ? AND purpose = ? AND consumed = 0
		`, channel, target, purpose); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, id, channel, target, country, purpose, verificationCode, expiresAt, consumed, createdAt); err != nil {
			return false, err
		}
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	}

	cst := time.FixedZone("CST", 8*3600)
	dayDate := startAt.In(cst).Format("2006-01-02")
	targetKey := quotaTargetKey(target)

	// Fast-path rejection via Redis daily quota when Redis is active (DB remains authoritative below).
	if runtimekv.Default().IsRedisActive() {
		ttl := time.Until(endAt)
		if ttl <= 0 {
			ttl = 24 * time.Hour
		}
		if allowed, fromRedis := runtimekv.Default().AllowDailyQuota(channel+":"+dayDate+":"+targetKey, limit, ttl); fromRedis && !allowed {
			return false, nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	if channel == "email" {
		if _, err := tx.ExecContext(ctx, `
			INSERT IGNORE INTO verification_daily_quotas (channel, target, day_date, send_count, updated_at)
			SELECT ?, ?, ?, (
				(SELECT COUNT(*) FROM verification_codes WHERE channel = 'email' AND target = ? AND created_at >= ? AND created_at < ?) +
				(SELECT COUNT(*) FROM magic_link_challenges WHERE email = ? AND created_at >= ? AND created_at < ?)
			), ?
		`, channel, targetKey, dayDate, target, startAt, endAt, target, startAt, endAt, createdAt); err != nil {
			return false, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT IGNORE INTO verification_daily_quotas (channel, target, day_date, send_count, updated_at)
			SELECT ?, ?, ?, COUNT(*), ?
			FROM verification_codes
			WHERE channel = ? AND target = ? AND created_at >= ? AND created_at < ?
		`, channel, targetKey, dayDate, createdAt, channel, target, startAt, endAt); err != nil {
			return false, err
		}
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE verification_daily_quotas
		SET send_count = send_count + 1, updated_at = ?
		WHERE channel = ? AND target = ? AND day_date = ? AND send_count < ?
	`, createdAt, channel, targetKey, dayDate, limit)
	if err != nil {
		return false, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return false, nil
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = ? AND target = ? AND purpose = ? AND consumed = 0
	`, channel, target, purpose); err != nil {
		return false, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, channel, target, country, purpose, verificationCode, expiresAt, consumed, createdAt); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *MySQLStore) CountSMSVerificationCodes(phone string, startAt, endAt time.Time) (int, error) {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(*)
		FROM verification_codes
		WHERE channel = 'sms' AND target = ? AND created_at >= ? AND created_at < ?
	`, phone, startAt, endAt).Scan(&count)
	return count, err
}

func (s *MySQLStore) GetSMSVerificationCode(phone, purpose, code string) (domain.SMSVerificationCode, error) {
	row := s.db.QueryRow(`
		SELECT id, target, purpose, code, expires_at, consumed, created_at
		FROM verification_codes
		WHERE channel = 'sms' AND target = ? AND purpose = ? AND code = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
		ORDER BY created_at DESC
		LIMIT 1
	`, phone, purpose, code)
	var item domain.SMSVerificationCode
	if err := row.Scan(&item.ID, &item.Phone, &item.Purpose, &item.Code, &item.ExpiresAt, &item.Consumed, &item.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.SMSVerificationCode{}, ErrNotFound
		}
		return domain.SMSVerificationCode{}, err
	}
	return item, nil
}

func (s *MySQLStore) GetLatestSMSVerificationCode(phone, purpose string) (domain.SMSVerificationCode, error) {
	row := s.db.QueryRow(`
		SELECT id, target, purpose, code, expires_at, consumed, created_at
		FROM verification_codes
		WHERE channel = 'sms' AND target = ? AND purpose = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, phone, purpose)
	var item domain.SMSVerificationCode
	if err := row.Scan(&item.ID, &item.Phone, &item.Purpose, &item.Code, &item.ExpiresAt, &item.Consumed, &item.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.SMSVerificationCode{}, ErrNotFound
		}
		return domain.SMSVerificationCode{}, err
	}
	return item, nil
}

func (s *MySQLStore) ConsumeSMSVerificationCode(id string) error {
	res, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE id = ? AND channel = 'sms' AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) InvalidateSMSVerificationCodes(phone, purpose string) error {
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = 'sms' AND target = ? AND purpose = ? AND consumed = 0
	`, strings.TrimSpace(phone), strings.TrimSpace(purpose))
	return err
}

func (s *MySQLStore) IncrementSMSVerificationCodeAttempt(phone, purpose string, maxAttempts int) error {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET failed_attempts = failed_attempts + 1,
		    consumed = CASE WHEN failed_attempts + 1 >= ? THEN 1 ELSE consumed END
		WHERE channel = 'sms' AND target = ? AND purpose = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, maxAttempts, strings.TrimSpace(phone), strings.TrimSpace(purpose))
	return err
}

func (s *MySQLStore) SaveMFALoginChallenge(challenge domain.MFALoginChallenge) error {
	payload, err := authChallengePayload(struct {
		RiskClientJSON string `json:"risk_client_json,omitempty"`
		TargetOrgID    string `json:"target_org_id,omitempty"`
	}{RiskClientJSON: challenge.RiskClientJSON, TargetOrgID: challenge.TargetOrgID})
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeMFA,
		UserID:        challenge.UserID,
		Channel:       challenge.Method,
		Target:        challenge.Target,
		ACR:           challenge.PrimaryACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetMFALoginChallenge(token string) (domain.MFALoginChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeMFA, true)
	if err != nil {
		return domain.MFALoginChallenge{}, err
	}
	payload, err := parseAuthChallengePayload[struct {
		RiskClientJSON string `json:"risk_client_json,omitempty"`
		TargetOrgID    string `json:"target_org_id,omitempty"`
	}](item.PayloadJSON)
	if err != nil {
		return domain.MFALoginChallenge{}, err
	}
	return domain.MFALoginChallenge{
		Token:          item.Token,
		UserID:         item.UserID,
		TargetOrgID:    payload.TargetOrgID,
		PrimaryACR:     item.ACR,
		Method:         item.Channel,
		Target:         item.Target,
		RiskClientJSON: payload.RiskClientJSON,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeleteMFALoginChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeMFA)
}

func (s *MySQLStore) ConsumeMFALoginChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeMFA, consumedAt)
}

func (s *MySQLStore) SaveDeletionLoginChallenge(challenge domain.DeletionLoginChallenge) error {
	payload, err := authChallengePayload(struct {
		DeletionScheduledAt time.Time `json:"deletion_scheduled_at"`
		RiskClientJSON      string    `json:"risk_client_json,omitempty"`
		TargetOrgID         string    `json:"target_org_id,omitempty"`
	}{DeletionScheduledAt: challenge.DeletionScheduledAt, RiskClientJSON: challenge.RiskClientJSON, TargetOrgID: challenge.TargetOrgID})
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeDeletionLogin,
		UserID:        challenge.UserID,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetDeletionLoginChallenge(token string) (domain.DeletionLoginChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeDeletionLogin, true)
	if err != nil {
		return domain.DeletionLoginChallenge{}, err
	}
	payload, err := parseAuthChallengePayload[struct {
		DeletionScheduledAt time.Time `json:"deletion_scheduled_at"`
		RiskClientJSON      string    `json:"risk_client_json,omitempty"`
		TargetOrgID         string    `json:"target_org_id,omitempty"`
	}](item.PayloadJSON)
	if err != nil {
		return domain.DeletionLoginChallenge{}, err
	}
	return domain.DeletionLoginChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		ACR:                 item.ACR,
		RiskClientJSON:      payload.RiskClientJSON,
		DeletionScheduledAt: payload.DeletionScheduledAt,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeleteDeletionLoginChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeDeletionLogin)
}

func (s *MySQLStore) ConsumeDeletionLoginChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeDeletionLogin, consumedAt)
}
