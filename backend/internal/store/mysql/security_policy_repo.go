package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) GetUserSecurityPolicy(userID string) (domain.UserSecurityPolicy, error) {
	var raw sql.NullString
	if err := s.db.QueryRow(`SELECT security_policy_json FROM users WHERE id = ? LIMIT 1`, userID).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return domain.UserSecurityPolicy{}, ErrNotFound
		}
		return domain.UserSecurityPolicy{}, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return domain.UserSecurityPolicy{}, ErrNotFound
	}
	var item domain.UserSecurityPolicy
	if err := json.Unmarshal([]byte(raw.String), &item); err != nil {
		return domain.UserSecurityPolicy{}, ErrNotFound
	}
	item.UserID = userID
	if item.LoginStepUpMode == "" {
		item.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	return item, nil
}

func (s *MySQLStore) UpsertUserSecurityPolicy(policy domain.UserSecurityPolicy) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var raw sql.NullString
	if err := tx.QueryRow(`SELECT security_policy_json FROM users WHERE id = ? FOR UPDATE`, policy.UserID).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	if raw.Valid && strings.TrimSpace(raw.String) != "" {
		var existing domain.UserSecurityPolicy
		if json.Unmarshal([]byte(raw.String), &existing) == nil && policy.CreatedAt.IsZero() {
			policy.CreatedAt = existing.CreatedAt
		}
	}
	if policy.CreatedAt.IsZero() {
		policy.CreatedAt = time.Now().UTC()
	}
	if policy.UpdatedAt.IsZero() {
		policy.UpdatedAt = time.Now().UTC()
	}
	if policy.LoginStepUpMode == "" {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	encoded, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE users SET security_policy_json = ? WHERE id = ?`, string(encoded), policy.UserID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) DeleteUserSecurityPolicy(userID string) error {
	_, err := s.db.Exec(`UPDATE users SET security_policy_json = NULL WHERE id = ?`, userID)
	return err
}

func (s *MySQLStore) SaveLoginStepUpChallenge(challenge domain.LoginStepUpChallenge) error {
	payload, err := authChallengePayload(struct {
		EffectiveMode  string `json:"effective_mode"`
		EmailTarget    string `json:"email_target"`
		PhoneTarget    string `json:"phone_target"`
		RiskClientJSON string `json:"risk_client_json,omitempty"`
		TargetOrgID    string `json:"target_org_id,omitempty"`
	}{
		EffectiveMode:  string(challenge.EffectiveMode),
		EmailTarget:    challenge.EmailTarget,
		PhoneTarget:    challenge.PhoneTarget,
		RiskClientJSON: challenge.RiskClientJSON,
		TargetOrgID:    challenge.TargetOrgID,
	})
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginStepUp,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetLoginStepUpChallenge(token string) (domain.LoginStepUpChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeLoginStepUp, true)
	if err != nil {
		return domain.LoginStepUpChallenge{}, err
	}
	payload, err := parseAuthChallengePayload[struct {
		EffectiveMode  string `json:"effective_mode"`
		EmailTarget    string `json:"email_target"`
		PhoneTarget    string `json:"phone_target"`
		RiskClientJSON string `json:"risk_client_json,omitempty"`
		TargetOrgID    string `json:"target_org_id,omitempty"`
	}](item.PayloadJSON)
	if err != nil {
		return domain.LoginStepUpChallenge{}, err
	}
	effectiveMode := domain.LoginStepUpMode(payload.EffectiveMode)
	if effectiveMode == "" {
		effectiveMode = domain.LoginStepUpModeNone
	}
	return domain.LoginStepUpChallenge{
		Token:          item.Token,
		UserID:         item.UserID,
		TargetOrgID:    payload.TargetOrgID,
		LoginMethod:    item.Channel,
		ACR:            item.ACR,
		EffectiveMode:  effectiveMode,
		EmailTarget:    payload.EmailTarget,
		PhoneTarget:    payload.PhoneTarget,
		RiskClientJSON: payload.RiskClientJSON,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeleteLoginStepUpChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeLoginStepUp)
}

func (s *MySQLStore) ConsumeLoginStepUpChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeLoginStepUp, consumedAt)
}

func (s *MySQLStore) SaveLoginMFAEnrollmentChallenge(challenge domain.LoginMFAEnrollmentChallenge) error {
	payload, err := authChallengePayload(struct {
		ClientIP            string `json:"client_ip,omitempty"`
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
		RiskAssessed        bool   `json:"risk_assessed,omitempty"`
		TargetOrgID         string `json:"target_org_id,omitempty"`
	}{
		ClientIP:            challenge.ClientIP,
		RiskClientJSON:      challenge.RiskClientJSON,
		RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
		RiskAssessed:        challenge.RiskAssessed,
		TargetOrgID:         challenge.TargetOrgID,
	})
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginMFAEnrollment,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetLoginMFAEnrollmentChallenge(token string) (domain.LoginMFAEnrollmentChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeLoginMFAEnrollment, true)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, err
	}
	payload, err := parseAuthChallengePayload[struct {
		ClientIP            string `json:"client_ip,omitempty"`
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
		RiskAssessed        bool   `json:"risk_assessed,omitempty"`
		TargetOrgID         string `json:"target_org_id,omitempty"`
	}](item.PayloadJSON)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, err
	}
	return domain.LoginMFAEnrollmentChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		LoginMethod:         item.Channel,
		ACR:                 item.ACR,
		ClientIP:            payload.ClientIP,
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
		RiskAssessed:        payload.RiskAssessed,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeleteLoginMFAEnrollmentChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeLoginMFAEnrollment)
}

func (s *MySQLStore) ConsumeLoginMFAEnrollmentChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeLoginMFAEnrollment, consumedAt)
}

func (s *MySQLStore) SaveLoginPasswordChangeChallenge(challenge domain.LoginPasswordChangeChallenge) error {
	payload, err := authChallengePayload(struct {
		TargetOrgID         string `json:"target_org_id,omitempty"`
		ForceOrgMFA         bool   `json:"force_org_mfa,omitempty"`
		Reason              string `json:"reason,omitempty"`
		PasswordAgeDays     int    `json:"password_age_days,omitempty"`
		MaxAgeDays          int    `json:"max_age_days,omitempty"`
		ClientIP            string `json:"client_ip,omitempty"`
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
		RiskAssessed        bool   `json:"risk_assessed,omitempty"`
	}{
		TargetOrgID:         challenge.TargetOrgID,
		ForceOrgMFA:         challenge.ForceOrgMFA,
		Reason:              challenge.Reason,
		PasswordAgeDays:     challenge.PasswordAgeDays,
		MaxAgeDays:          challenge.MaxAgeDays,
		ClientIP:            challenge.ClientIP,
		RiskClientJSON:      challenge.RiskClientJSON,
		RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
		RiskAssessed:        challenge.RiskAssessed,
	})
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginPasswordChange,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetLoginPasswordChangeChallenge(token string) (domain.LoginPasswordChangeChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypeLoginPasswordChange, true)
	if err != nil {
		return domain.LoginPasswordChangeChallenge{}, err
	}
	payload, err := parseAuthChallengePayload[struct {
		TargetOrgID         string `json:"target_org_id,omitempty"`
		ForceOrgMFA         bool   `json:"force_org_mfa,omitempty"`
		Reason              string `json:"reason,omitempty"`
		PasswordAgeDays     int    `json:"password_age_days,omitempty"`
		MaxAgeDays          int    `json:"max_age_days,omitempty"`
		ClientIP            string `json:"client_ip,omitempty"`
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
		RiskAssessed        bool   `json:"risk_assessed,omitempty"`
	}](item.PayloadJSON)
	if err != nil {
		return domain.LoginPasswordChangeChallenge{}, err
	}
	return domain.LoginPasswordChangeChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		ForceOrgMFA:         payload.ForceOrgMFA,
		LoginMethod:         item.Channel,
		ACR:                 item.ACR,
		Reason:              payload.Reason,
		PasswordAgeDays:     payload.PasswordAgeDays,
		MaxAgeDays:          payload.MaxAgeDays,
		ClientIP:            payload.ClientIP,
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
		RiskAssessed:        payload.RiskAssessed,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeleteLoginPasswordChangeChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypeLoginPasswordChange)
}

func (s *MySQLStore) ConsumeLoginPasswordChangeChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypeLoginPasswordChange, consumedAt)
}

func (s *MySQLStore) AppendUserPasswordHistory(item domain.UserPasswordHistory) error {
	if strings.TrimSpace(item.UserID) == "" || strings.TrimSpace(item.PasswordHash) == "" {
		return nil
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		INSERT INTO user_password_histories (id, user_id, password_hash, created_at)
		VALUES (?, ?, ?, ?)
	`, item.ID, item.UserID, item.PasswordHash, item.CreatedAt)
	return err
}

func (s *MySQLStore) ListRecentUserPasswordHistories(userID string, limit int) ([]domain.UserPasswordHistory, error) {
	if strings.TrimSpace(userID) == "" || limit <= 0 {
		return []domain.UserPasswordHistory{}, nil
	}
	rows, err := s.db.Query(`
		SELECT id, user_id, password_hash, created_at
		FROM user_password_histories
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.UserPasswordHistory, 0, limit)
	for rows.Next() {
		var h domain.UserPasswordHistory
		if scanErr := rows.Scan(&h.ID, &h.UserID, &h.PasswordHash, &h.CreatedAt); scanErr != nil {
			return nil, scanErr
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *MySQLStore) PruneUserPasswordHistories(userID string, keep int) error {
	if strings.TrimSpace(userID) == "" {
		return nil
	}
	if keep <= 0 {
		_, err := s.db.Exec(`DELETE FROM user_password_histories WHERE user_id = ?`, userID)
		return err
	}
	_, err := s.db.Exec(`
		DELETE FROM user_password_histories
		WHERE user_id = ?
		  AND id NOT IN (
			SELECT id FROM (
				SELECT id FROM user_password_histories
				WHERE user_id = ?
				ORDER BY created_at DESC
				LIMIT ?
			) AS recent_histories
		  )
	`, userID, userID, keep)
	return err
}
