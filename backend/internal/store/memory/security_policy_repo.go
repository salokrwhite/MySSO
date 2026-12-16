package memory

import (
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) GetUserSecurityPolicy(userID string) (domain.UserSecurityPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	policy, ok := s.userSecurityPolicies[userID]
	if !ok {
		return domain.UserSecurityPolicy{
			UserID:          userID,
			LoginStepUpMode: domain.LoginStepUpModeNone,
		}, ErrNotFound
	}
	return policy, nil
}

func (s *MemoryStore) UpsertUserSecurityPolicy(policy domain.UserSecurityPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.userSecurityPolicies[policy.UserID]
	if ok {
		policy.CreatedAt = current.CreatedAt
	} else if policy.CreatedAt.IsZero() {
		policy.CreatedAt = time.Now().UTC()
	}
	if policy.UpdatedAt.IsZero() {
		policy.UpdatedAt = time.Now().UTC()
	}
	if policy.LoginStepUpMode == "" {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	s.userSecurityPolicies[policy.UserID] = policy
	return nil
}

func (s *MemoryStore) DeleteUserSecurityPolicy(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.userSecurityPolicies, userID)
	return nil
}

func (s *MemoryStore) SaveLoginStepUpChallenge(challenge domain.LoginStepUpChallenge) error {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginStepUp,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetLoginStepUpChallenge(token string) (domain.LoginStepUpChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginStepUp, true)
	if err != nil {
		return domain.LoginStepUpChallenge{}, ErrNotFound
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
		LoginMethod:    item.Channel,
		ACR:            item.ACR,
		EffectiveMode:  effectiveMode,
		EmailTarget:    payload.EmailTarget,
		PhoneTarget:    payload.PhoneTarget,
		RiskClientJSON: payload.RiskClientJSON,
		TargetOrgID:    payload.TargetOrgID,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeleteLoginStepUpChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypeLoginStepUp)
}

func (s *MemoryStore) ConsumeLoginStepUpChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypeLoginStepUp, consumedAt)
}

func (s *MemoryStore) SaveLoginMFAEnrollmentChallenge(challenge domain.LoginMFAEnrollmentChallenge) error {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginMFAEnrollment,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetLoginMFAEnrollmentChallenge(token string) (domain.LoginMFAEnrollmentChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginMFAEnrollment, true)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, ErrNotFound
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
		LoginMethod:         item.Channel,
		ACR:                 item.ACR,
		ClientIP:            payload.ClientIP,
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
		RiskAssessed:        payload.RiskAssessed,
		TargetOrgID:         payload.TargetOrgID,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeleteLoginMFAEnrollmentChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypeLoginMFAEnrollment)
}

func (s *MemoryStore) ConsumeLoginMFAEnrollmentChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypeLoginMFAEnrollment, consumedAt)
}

func (s *MemoryStore) SaveLoginPasswordChangeChallenge(challenge domain.LoginPasswordChangeChallenge) error {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeLoginPasswordChange,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetLoginPasswordChangeChallenge(token string) (domain.LoginPasswordChangeChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginPasswordChange, true)
	if err != nil {
		return domain.LoginPasswordChangeChallenge{}, ErrNotFound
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

func (s *MemoryStore) DeleteLoginPasswordChangeChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypeLoginPasswordChange)
}

func (s *MemoryStore) ConsumeLoginPasswordChangeChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypeLoginPasswordChange, consumedAt)
}

func (s *MemoryStore) AppendUserPasswordHistory(item domain.UserPasswordHistory) error {
	if item.UserID == "" || item.PasswordHash == "" {
		return nil
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.userPasswordHistories == nil {
		s.userPasswordHistories = map[string][]domain.UserPasswordHistory{}
	}
	s.userPasswordHistories[item.UserID] = append([]domain.UserPasswordHistory{item}, s.userPasswordHistories[item.UserID]...)
	return nil
}

func (s *MemoryStore) ListRecentUserPasswordHistories(userID string, limit int) ([]domain.UserPasswordHistory, error) {
	if userID == "" || limit <= 0 {
		return []domain.UserPasswordHistory{}, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.userPasswordHistories[userID]
	if len(list) == 0 {
		return []domain.UserPasswordHistory{}, nil
	}
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]domain.UserPasswordHistory, len(list))
	copy(out, list)
	return out, nil
}

func (s *MemoryStore) PruneUserPasswordHistories(userID string, keep int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if keep <= 0 {
		delete(s.userPasswordHistories, userID)
		return nil
	}
	list := s.userPasswordHistories[userID]
	if len(list) > keep {
		s.userPasswordHistories[userID] = list[:keep]
	}
	return nil
}
