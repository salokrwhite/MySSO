package memory

import (
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MemoryStore) SavePhoneBindingChallenge(challenge domain.PhoneBindingChallenge) error {
	encoded, err := store.EncodePhoneBindingChallenge(challenge)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.saveAuthChallengeLocked(encoded)
	return nil
}

func (s *MemoryStore) GetPhoneBindingChallenge(token string) (domain.PhoneBindingChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, err := s.getAuthChallengeLocked(token, authChallengeTypePhoneBinding, true)
	if err != nil {
		return domain.PhoneBindingChallenge{}, ErrNotFound
	}
	return store.DecodePhoneBindingChallenge(item)
}

func (s *MemoryStore) DeletePhoneBindingChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.deleteAuthChallengeLocked(token, authChallengeTypePhoneBinding)
}

func (s *MemoryStore) ConsumePhoneBindingChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.consumeAuthChallengeLocked(token, authChallengeTypePhoneBinding, consumedAt)
}
