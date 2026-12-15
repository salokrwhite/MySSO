package memory

import (
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) SaveEmailVerificationCode(code domain.EmailVerificationCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range s.emailCodes {
		if strings.EqualFold(item.Email, code.Email) && item.Purpose == code.Purpose && !item.Consumed {
			item.Consumed = true
			s.emailCodes[id] = item
		}
	}
	s.emailCodes[code.ID] = code
	return nil
}

func (s *MemoryStore) SaveEmailVerificationCodeWithinDailyLimit(code domain.EmailVerificationCode, startAt, endAt time.Time, limit int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit > 0 {
		count := 0
		for _, item := range s.emailCodes {
			if strings.EqualFold(item.Email, code.Email) && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
				count++
			}
		}
		for _, item := range s.magicLinkChallenges {
			if strings.EqualFold(item.Email, code.Email) && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
				count++
			}
		}
		if count >= limit {
			return false, nil
		}
	}
	for id, item := range s.emailCodes {
		if strings.EqualFold(item.Email, code.Email) && item.Purpose == code.Purpose && !item.Consumed {
			item.Consumed = true
			s.emailCodes[id] = item
		}
	}
	s.emailCodes[code.ID] = code
	return true, nil
}

func (s *MemoryStore) CountEmailVerificationCodes(email string, startAt, endAt time.Time) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, item := range s.emailCodes {
		if strings.EqualFold(item.Email, email) && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
			count++
		}
	}
	for _, item := range s.magicLinkChallenges {
		if strings.EqualFold(item.Email, email) && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
			count++
		}
	}
	return count, nil
}

func (s *MemoryStore) GetEmailVerificationCode(email, purpose, code string) (domain.EmailVerificationCode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.emailCodes {
		if strings.EqualFold(item.Email, email) && item.Purpose == purpose && item.Code == code && !item.Consumed && item.ExpiresAt.After(time.Now().UTC()) {
			return item, nil
		}
	}
	return domain.EmailVerificationCode{}, ErrNotFound
}

func (s *MemoryStore) GetLatestEmailVerificationCode(email, purpose string) (domain.EmailVerificationCode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest domain.EmailVerificationCode
	found := false
	for _, item := range s.emailCodes {
		if strings.EqualFold(item.Email, email) && item.Purpose == purpose {
			if !found || item.CreatedAt.After(latest.CreatedAt) {
				latest = item
				found = true
			}
		}
	}
	if !found {
		return domain.EmailVerificationCode{}, ErrNotFound
	}
	return latest, nil
}

func (s *MemoryStore) ConsumeEmailVerificationCode(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.emailCodes[id]
	if !ok || item.Consumed || !item.ExpiresAt.After(time.Now().UTC()) {
		return ErrNotFound
	}
	item.Consumed = true
	s.emailCodes[id] = item
	return nil
}

func (s *MemoryStore) InvalidateEmailVerificationCodes(email, purpose string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range s.emailCodes {
		if strings.EqualFold(item.Email, email) && item.Purpose == purpose && !item.Consumed {
			item.Consumed = true
			s.emailCodes[id] = item
		}
	}
	return nil
}

func (s *MemoryStore) IncrementEmailVerificationCodeAttempt(email, purpose string, maxAttempts int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	now := time.Now().UTC()
	var latestID string
	var latest domain.EmailVerificationCode
	found := false
	for id, item := range s.emailCodes {
		if strings.EqualFold(item.Email, email) && item.Purpose == purpose && !item.Consumed && item.ExpiresAt.After(now) {
			if !found || item.CreatedAt.After(latest.CreatedAt) {
				latest = item
				latestID = id
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	latest.FailedAttempts++
	if latest.FailedAttempts >= maxAttempts {
		latest.Consumed = true
	}
	s.emailCodes[latestID] = latest
	return nil
}

func (s *MemoryStore) SaveSMSVerificationCode(code domain.SMSVerificationCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	phone := strings.TrimSpace(code.Phone)
	for id, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == phone && item.Purpose == code.Purpose && !item.Consumed {
			item.Consumed = true
			s.smsCodes[id] = item
		}
	}
	s.smsCodes[code.ID] = code
	return nil
}

func (s *MemoryStore) SaveSMSVerificationCodeWithinDailyLimit(code domain.SMSVerificationCode, startAt, endAt time.Time, limit int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phone := strings.TrimSpace(code.Phone)
	if limit > 0 {
		count := 0
		for _, item := range s.smsCodes {
			if strings.TrimSpace(item.Phone) == phone && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
				count++
			}
		}
		if count >= limit {
			return false, nil
		}
	}
	for id, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == phone && item.Purpose == code.Purpose && !item.Consumed {
			item.Consumed = true
			s.smsCodes[id] = item
		}
	}
	s.smsCodes[code.ID] = code
	return true, nil
}

func (s *MemoryStore) CountSMSVerificationCodes(phone string, startAt, endAt time.Time) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	phone = strings.TrimSpace(phone)
	count := 0
	for _, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == phone && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
			count++
		}
	}
	return count, nil
}

func (s *MemoryStore) GetSMSVerificationCode(phone, purpose, code string) (domain.SMSVerificationCode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == strings.TrimSpace(phone) &&
			item.Purpose == purpose &&
			item.Code == code &&
			!item.Consumed &&
			item.ExpiresAt.After(time.Now().UTC()) {
			return item, nil
		}
	}
	return domain.SMSVerificationCode{}, ErrNotFound
}

func (s *MemoryStore) GetLatestSMSVerificationCode(phone, purpose string) (domain.SMSVerificationCode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest domain.SMSVerificationCode
	found := false
	for _, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == strings.TrimSpace(phone) && item.Purpose == purpose {
			if !found || item.CreatedAt.After(latest.CreatedAt) {
				latest = item
				found = true
			}
		}
	}
	if !found {
		return domain.SMSVerificationCode{}, ErrNotFound
	}
	return latest, nil
}

func (s *MemoryStore) ConsumeSMSVerificationCode(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.smsCodes[id]
	if !ok || item.Consumed || !item.ExpiresAt.After(time.Now().UTC()) {
		return ErrNotFound
	}
	item.Consumed = true
	s.smsCodes[id] = item
	return nil
}

func (s *MemoryStore) InvalidateSMSVerificationCodes(phone, purpose string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	phone = strings.TrimSpace(phone)
	for id, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == phone && item.Purpose == purpose && !item.Consumed {
			item.Consumed = true
			s.smsCodes[id] = item
		}
	}
	return nil
}

func (s *MemoryStore) IncrementSMSVerificationCodeAttempt(phone, purpose string, maxAttempts int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	phone = strings.TrimSpace(phone)
	now := time.Now().UTC()
	var latestID string
	var latest domain.SMSVerificationCode
	found := false
	for id, item := range s.smsCodes {
		if strings.TrimSpace(item.Phone) == phone && item.Purpose == purpose && !item.Consumed && item.ExpiresAt.After(now) {
			if !found || item.CreatedAt.After(latest.CreatedAt) {
				latest = item
				latestID = id
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	latest.FailedAttempts++
	if latest.FailedAttempts >= maxAttempts {
		latest.Consumed = true
	}
	s.smsCodes[latestID] = latest
	return nil
}

func (s *MemoryStore) SaveMFALoginChallenge(challenge domain.MFALoginChallenge) error {
	payload, err := authChallengePayload(struct {
		RiskClientJSON string `json:"risk_client_json,omitempty"`
		TargetOrgID    string `json:"target_org_id,omitempty"`
	}{RiskClientJSON: challenge.RiskClientJSON, TargetOrgID: challenge.TargetOrgID})
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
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
	return nil
}

func (s *MemoryStore) GetMFALoginChallenge(token string) (domain.MFALoginChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeMFA, true)
	if err != nil {
		return domain.MFALoginChallenge{}, ErrNotFound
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
		PrimaryACR:     item.ACR,
		Method:         item.Channel,
		Target:         item.Target,
		RiskClientJSON: payload.RiskClientJSON,
		TargetOrgID:    payload.TargetOrgID,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeleteMFALoginChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypeMFA)
}

func (s *MemoryStore) ConsumeMFALoginChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypeMFA, consumedAt)
}

func (s *MemoryStore) SaveDeletionLoginChallenge(challenge domain.DeletionLoginChallenge) error {
	payload, err := authChallengePayload(struct {
		DeletionScheduledAt time.Time `json:"deletion_scheduled_at"`
		RiskClientJSON      string    `json:"risk_client_json,omitempty"`
		TargetOrgID         string    `json:"target_org_id,omitempty"`
	}{DeletionScheduledAt: challenge.DeletionScheduledAt, RiskClientJSON: challenge.RiskClientJSON, TargetOrgID: challenge.TargetOrgID})
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypeDeletionLogin,
		UserID:        challenge.UserID,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetDeletionLoginChallenge(token string) (domain.DeletionLoginChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeDeletionLogin, true)
	if err != nil {
		return domain.DeletionLoginChallenge{}, ErrNotFound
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
		ACR:                 item.ACR,
		RiskClientJSON:      payload.RiskClientJSON,
		TargetOrgID:         payload.TargetOrgID,
		DeletionScheduledAt: payload.DeletionScheduledAt,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeleteDeletionLoginChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypeDeletionLogin)
}

func (s *MemoryStore) ConsumeDeletionLoginChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypeDeletionLogin, consumedAt)
}
