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

func (s *MySQLStore) UpdatePhoneBindingRiskState(userID, mode string, required bool, loginCount int) error {
	if loginCount < 0 {
		loginCount = 0
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var raw sql.NullString
	if err := tx.QueryRow(`SELECT security_policy_json FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	now := time.Now().UTC()
	policy := domain.UserSecurityPolicy{
		UserID:          userID,
		LoginStepUpMode: domain.LoginStepUpModeNone,
		CreatedAt:       now,
	}
	if raw.Valid && strings.TrimSpace(raw.String) != "" {
		var parsed domain.UserSecurityPolicy
		if json.Unmarshal([]byte(raw.String), &parsed) == nil {
			policy = parsed
			policy.UserID = userID
			if policy.LoginStepUpMode == "" {
				policy.LoginStepUpMode = domain.LoginStepUpModeNone
			}
		}
	}
	policy.PhoneBindingRiskMode = strings.TrimSpace(mode)
	policy.PhoneBindingRiskRequired = required
	policy.PhoneBindingRiskLoginCount = loginCount
	policy.UpdatedAt = now
	encoded, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE users SET security_policy_json = ? WHERE id = ?`, string(encoded), userID); err != nil {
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
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
		TargetOrgID         string `json:"target_org_id,omitempty"`
	}{RiskClientJSON: challenge.RiskClientJSON, RiskStepUpSatisfied: challenge.RiskStepUpSatisfied, TargetOrgID: challenge.TargetOrgID})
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
		RiskClientJSON      string `json:"risk_client_json,omitempty"`
		RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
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
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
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
