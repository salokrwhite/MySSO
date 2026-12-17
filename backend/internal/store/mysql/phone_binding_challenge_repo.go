package mysql

import (
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MySQLStore) SavePhoneBindingChallenge(challenge domain.PhoneBindingChallenge) error {
	encoded, err := store.EncodePhoneBindingChallenge(challenge)
	if err != nil {
		return err
	}
	return s.saveAuthChallenge(encoded)
}

func (s *MySQLStore) GetPhoneBindingChallenge(token string) (domain.PhoneBindingChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypePhoneBinding, true)
	if err != nil {
		return domain.PhoneBindingChallenge{}, err
	}
	return store.DecodePhoneBindingChallenge(item)
}

func (s *MySQLStore) DeletePhoneBindingChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypePhoneBinding)
}

func (s *MySQLStore) ConsumePhoneBindingChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypePhoneBinding, consumedAt)
}
