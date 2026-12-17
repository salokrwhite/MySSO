package memory

import (
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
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
	encoded, err := store.EncodeLoginStepUpChallenge(challenge)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(encoded)
	return nil
}

func (s *MemoryStore) GetLoginStepUpChallenge(token string) (domain.LoginStepUpChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginStepUp, true)
	if err != nil {
		return domain.LoginStepUpChallenge{}, ErrNotFound
	}
	return store.DecodeLoginStepUpChallenge(item)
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
	encoded, err := store.EncodeLoginMFAEnrollmentChallenge(challenge)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(encoded)
	return nil
}

func (s *MemoryStore) GetLoginMFAEnrollmentChallenge(token string) (domain.LoginMFAEnrollmentChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginMFAEnrollment, true)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, ErrNotFound
	}
	return store.DecodeLoginMFAEnrollmentChallenge(item)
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
	encoded, err := store.EncodeLoginPasswordChangeChallenge(challenge)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(encoded)
	return nil
}

func (s *MemoryStore) GetLoginPasswordChangeChallenge(token string) (domain.LoginPasswordChangeChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypeLoginPasswordChange, true)
	if err != nil {
		return domain.LoginPasswordChangeChallenge{}, ErrNotFound
	}
	return store.DecodeLoginPasswordChangeChallenge(item)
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
