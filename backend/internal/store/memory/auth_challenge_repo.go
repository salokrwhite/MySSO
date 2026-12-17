package memory

import (
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

const (
	authChallengeTypeMFA                 = store.AuthChallengeTypeMFA
	authChallengeTypeDeletionLogin       = store.AuthChallengeTypeDeletionLogin
	authChallengeTypePasskeyRegistration = store.AuthChallengeTypePasskeyRegistration
	authChallengeTypePasskeyLogin        = store.AuthChallengeTypePasskeyLogin
	authChallengeTypePhoneBinding        = store.AuthChallengeTypePhoneBinding
	authChallengeTypeLoginStepUp         = store.AuthChallengeTypeLoginStepUp
	authChallengeTypeLoginMFAEnrollment  = store.AuthChallengeTypeLoginMFAEnrollment
	authChallengeTypeLoginPasswordChange = store.AuthChallengeTypeLoginPasswordChange
)

func (s *MemoryStore) saveAuthChallengeLocked(challenge domain.AuthChallenge) {
	if strings.TrimSpace(challenge.Status) == "" {
		challenge.Status = "pending"
	}
	s.authChallenges[challenge.Token] = challenge
}

func (s *MemoryStore) getAuthChallengeLocked(token, challengeType string, requireUnconsumed bool) (domain.AuthChallenge, error) {
	item, ok := s.authChallenges[strings.TrimSpace(token)]
	if !ok || item.ChallengeType != challengeType || item.ExpiresAt.Before(time.Now().UTC()) {
		return domain.AuthChallenge{}, ErrNotFound
	}
	if requireUnconsumed && item.ConsumedAt != nil {
		return domain.AuthChallenge{}, ErrNotFound
	}
	return item, nil
}

func (s *MemoryStore) deleteAuthChallengeLocked(token, challengeType string) error {
	item, ok := s.authChallenges[token]
	if !ok || item.ChallengeType != challengeType {
		return ErrNotFound
	}
	delete(s.authChallenges, token)
	return nil
}

func (s *MemoryStore) consumeAuthChallengeLocked(token, challengeType string, consumedAt time.Time) error {
	item, err := s.getAuthChallengeLocked(token, challengeType, true)
	if err != nil {
		return err
	}
	item.Status = "consumed"
	item.ConsumedAt = &consumedAt
	s.authChallenges[strings.TrimSpace(token)] = item
	return nil
}
