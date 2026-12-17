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
	"mysso/backend/internal/store"
)

func (s *MySQLStore) saveVerificationCodeUnbounded(channel, target, country, purpose, verificationCode, id string, expiresAt time.Time, consumed bool, createdAt time.Time) error {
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
		WHERE channel = ? AND target = ? AND purpose = ? AND consumed = 0
	`, channel, target, purpose); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, channel, target, country, purpose, verificationCode, expiresAt, consumed, createdAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) getVerificationCodeByChannel(channel, target, purpose, code string, requireActive bool) (id, outTarget, country, outPurpose, outCode string, expiresAt time.Time, consumed bool, createdAt time.Time, err error) {
	query := `
		SELECT id, target, country, purpose, code, expires_at, consumed, created_at
		FROM verification_codes
		WHERE channel = ? AND target = ? AND purpose = ?`
	args := []any{channel, target, purpose}
	if requireActive {
		query += ` AND code = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()`
		args = append(args, code)
	}
	query += ` ORDER BY created_at DESC LIMIT 1`
	// #nosec G202 -- query uses only fixed internal SQL predicates.
	err = s.db.QueryRow(query, args...).Scan(&id, &outTarget, &country, &outPurpose, &outCode, &expiresAt, &consumed, &createdAt)
	if err == sql.ErrNoRows {
		err = ErrNotFound
	}
	return
}

func (s *MySQLStore) consumeVerificationCodeByChannel(channel, id string) error {
	res, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE id = ? AND channel = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, id, channel)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) invalidateVerificationCodesByChannel(channel, target, purpose string) error {
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = 1
		WHERE channel = ? AND target = ? AND purpose = ? AND consumed = 0
	`, channel, target, strings.TrimSpace(purpose))
	return err
}

func (s *MySQLStore) incrementVerificationCodeAttemptByChannel(channel, target, purpose string, maxAttempts int) error {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	// Note: MySQL evaluates single-table UPDATE SET assignments left-to-right, so consumed MUST be evaluated before incrementing failed_attempts.
	_, err := s.db.Exec(`
		UPDATE verification_codes
		SET consumed = CASE WHEN failed_attempts + 1 >= ? THEN 1 ELSE consumed END,
		    failed_attempts = failed_attempts + 1
		WHERE channel = ? AND target = ? AND purpose = ? AND consumed = 0 AND expires_at >= UTC_TIMESTAMP()
	`, maxAttempts, channel, target, strings.ToLower(strings.TrimSpace(purpose)))
	return err
}

func (s *MySQLStore) SaveEmailVerificationCode(code domain.EmailVerificationCode) error {
	return s.saveVerificationCodeUnbounded("email", strings.ToLower(strings.TrimSpace(code.Email)), code.Country, strings.ToLower(strings.TrimSpace(code.Purpose)), code.Code, code.ID, code.ExpiresAt, code.Consumed, code.CreatedAt)
}

func (s *MySQLStore) SaveEmailVerificationCodeWithinDailyLimit(code domain.EmailVerificationCode, startAt, endAt time.Time, limit int) (bool, error) {
	return s.saveVerificationCodeWithinDailyLimit(
		"email",
		strings.ToLower(strings.TrimSpace(code.Email)),
		code.Country,
		strings.ToLower(strings.TrimSpace(code.Purpose)),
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
	id, outTarget, country, outPurpose, outCode, expiresAt, consumed, createdAt, err := s.getVerificationCodeByChannel("email", strings.ToLower(strings.TrimSpace(email)), strings.ToLower(strings.TrimSpace(purpose)), code, true)
	if err != nil {
		return domain.EmailVerificationCode{}, err
	}
	return domain.EmailVerificationCode{
		ID:        id,
		Email:     outTarget,
		Country:   country,
		Purpose:   outPurpose,
		Code:      outCode,
		ExpiresAt: expiresAt,
		Consumed:  consumed,
		CreatedAt: createdAt,
	}, nil
}

func (s *MySQLStore) GetLatestEmailVerificationCode(email, purpose string) (domain.EmailVerificationCode, error) {
	id, outTarget, country, outPurpose, outCode, expiresAt, consumed, createdAt, err := s.getVerificationCodeByChannel("email", strings.ToLower(strings.TrimSpace(email)), strings.ToLower(strings.TrimSpace(purpose)), "", false)
	if err != nil {
		return domain.EmailVerificationCode{}, err
	}
	return domain.EmailVerificationCode{
		ID:        id,
		Email:     outTarget,
		Country:   country,
		Purpose:   outPurpose,
		Code:      outCode,
		ExpiresAt: expiresAt,
		Consumed:  consumed,
		CreatedAt: createdAt,
	}, nil
}

func (s *MySQLStore) ConsumeEmailVerificationCode(id string) error {
	return s.consumeVerificationCodeByChannel("email", id)
}

func (s *MySQLStore) InvalidateEmailVerificationCodes(email, purpose string) error {
	return s.invalidateVerificationCodesByChannel("email", strings.ToLower(strings.TrimSpace(email)), purpose)
}

func (s *MySQLStore) IncrementEmailVerificationCodeAttempt(email, purpose string, maxAttempts int) error {
	return s.incrementVerificationCodeAttemptByChannel("email", strings.ToLower(strings.TrimSpace(email)), purpose, maxAttempts)
}

func (s *MySQLStore) SaveSMSVerificationCode(code domain.SMSVerificationCode) error {
	return s.saveVerificationCodeUnbounded("sms", code.Phone, "", code.Purpose, code.Code, code.ID, code.ExpiresAt, code.Consumed, code.CreatedAt)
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
		if err := s.saveVerificationCodeUnbounded(channel, target, country, purpose, verificationCode, id, expiresAt, consumed, createdAt); err != nil {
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

	// Fast path: increment existing daily quota row without running COUNT(*) subqueries.
	res, err := tx.ExecContext(ctx, `
		UPDATE verification_daily_quotas
		SET send_count = send_count + 1, updated_at = ?
		WHERE channel = ? AND target = ? AND day_date = ? AND send_count < ?
	`, createdAt, channel, targetKey, dayDate, limit)
	if err != nil {
		return false, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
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
		retryRes, retryErr := tx.ExecContext(ctx, `
			UPDATE verification_daily_quotas
			SET send_count = send_count + 1, updated_at = ?
			WHERE channel = ? AND target = ? AND day_date = ? AND send_count < ?
		`, createdAt, channel, targetKey, dayDate, limit)
		if retryErr != nil {
			return false, retryErr
		}
		if retryAffected, _ := retryRes.RowsAffected(); retryAffected == 0 {
			return false, nil
		}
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
	id, outTarget, _, outPurpose, outCode, expiresAt, consumed, createdAt, err := s.getVerificationCodeByChannel("sms", phone, purpose, code, true)
	if err != nil {
		return domain.SMSVerificationCode{}, err
	}
	return domain.SMSVerificationCode{
		ID:        id,
		Phone:     outTarget,
		Purpose:   outPurpose,
		Code:      outCode,
		ExpiresAt: expiresAt,
		Consumed:  consumed,
		CreatedAt: createdAt,
	}, nil
}

func (s *MySQLStore) GetLatestSMSVerificationCode(phone, purpose string) (domain.SMSVerificationCode, error) {
	id, outTarget, _, outPurpose, outCode, expiresAt, consumed, createdAt, err := s.getVerificationCodeByChannel("sms", phone, purpose, "", false)
	if err != nil {
		return domain.SMSVerificationCode{}, err
	}
	return domain.SMSVerificationCode{
		ID:        id,
		Phone:     outTarget,
		Purpose:   outPurpose,
		Code:      outCode,
		ExpiresAt: expiresAt,
		Consumed:  consumed,
		CreatedAt: createdAt,
	}, nil
}

func (s *MySQLStore) ConsumeSMSVerificationCode(id string) error {
	return s.consumeVerificationCodeByChannel("sms", id)
}

func (s *MySQLStore) InvalidateSMSVerificationCodes(phone, purpose string) error {
	return s.invalidateVerificationCodesByChannel("sms", strings.TrimSpace(phone), purpose)
}

func (s *MySQLStore) IncrementSMSVerificationCodeAttempt(phone, purpose string, maxAttempts int) error {
	return s.incrementVerificationCodeAttemptByChannel("sms", strings.TrimSpace(phone), purpose, maxAttempts)
}

func (s *MySQLStore) SaveMFALoginChallenge(challenge domain.MFALoginChallenge) error {
	encoded, err := store.EncodeMFALoginChallenge(challenge)
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(encoded)
}

func (s *MySQLStore) GetMFALoginChallenge(token string) (domain.MFALoginChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeMFA, true)
	if err != nil {
		return domain.MFALoginChallenge{}, err
	}
	return store.DecodeMFALoginChallenge(item)
}

func (s *MySQLStore) DeleteMFALoginChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeMFA)
}

func (s *MySQLStore) ConsumeMFALoginChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeMFA, consumedAt)
}

func (s *MySQLStore) SaveDeletionLoginChallenge(challenge domain.DeletionLoginChallenge) error {
	encoded, err := store.EncodeDeletionLoginChallenge(challenge)
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(encoded)
}

func (s *MySQLStore) GetDeletionLoginChallenge(token string) (domain.DeletionLoginChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeDeletionLogin, true)
	if err != nil {
		return domain.DeletionLoginChallenge{}, err
	}
	return store.DecodeDeletionLoginChallenge(item)
}

func (s *MySQLStore) DeleteDeletionLoginChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeDeletionLogin)
}

func (s *MySQLStore) ConsumeDeletionLoginChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeDeletionLogin, consumedAt)
}
