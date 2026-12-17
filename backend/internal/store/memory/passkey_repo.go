package memory

import (
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) ListPasskeysByUser(userID string) ([]domain.Passkey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Passkey, 0)
	for _, passkey := range s.passkeys {
		if passkey.UserID == userID {
			items = append(items, passkey)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) CountPasskeysByUsers(userIDs []string) (map[string]int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]int, len(userIDs))
	idSet := make(map[string]struct{}, len(userIDs))
	for _, uid := range userIDs {
		idSet[uid] = struct{}{}
	}
	for _, pk := range s.passkeys {
		if _, ok := idSet[pk.UserID]; ok {
			out[pk.UserID]++
		}
	}
	return out, nil
}

func (s *MemoryStore) GetPasskeyByCredentialID(credentialID string) (domain.Passkey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	target := strings.TrimSpace(credentialID)
	for _, passkey := range s.passkeys {
		if passkey.CredentialID == target {
			return passkey, nil
		}
	}
	return domain.Passkey{}, ErrNotFound
}

func (s *MemoryStore) CreatePasskey(passkey domain.Passkey) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.passkeys {
		if existing.CredentialID == passkey.CredentialID {
			return ErrAuthorizationCodeRequestMismatch
		}
	}
	s.passkeys[passkey.ID] = passkey
	return nil
}

func (s *MemoryStore) UpdatePasskeyUsage(passkeyID string, signCount uint32, lastUsedAt time.Time, credentialJSON string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	passkey, ok := s.passkeys[passkeyID]
	if !ok {
		return ErrNotFound
	}
	passkey.SignCount = signCount
	passkey.LastUsedAt = &lastUsedAt
	if strings.TrimSpace(credentialJSON) != "" {
		passkey.CredentialJSON = credentialJSON
	}
	passkey.UpdatedAt = time.Now().UTC()
	s.passkeys[passkeyID] = passkey
	return nil
}

func (s *MemoryStore) DeletePasskey(userID, passkeyID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	passkey, ok := s.passkeys[passkeyID]
	if !ok || passkey.UserID != userID {
		return ErrNotFound
	}
	delete(s.passkeys, passkeyID)
	return nil
}

func (s *MemoryStore) DeletePasskeys(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	for id := range idSet {
		delete(s.passkeys, id)
	}
	return nil
}

func (s *MemoryStore) SavePasskeyRegistrationChallenge(challenge domain.PasskeyRegistrationChallenge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypePasskeyRegistration,
		UserID:        challenge.UserID,
		PayloadJSON:   challenge.SessionDataJSON,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetPasskeyRegistrationChallenge(token string) (domain.PasskeyRegistrationChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypePasskeyRegistration, true)
	if err != nil {
		return domain.PasskeyRegistrationChallenge{}, ErrNotFound
	}
	return domain.PasskeyRegistrationChallenge{
		Token:           item.Token,
		UserID:          item.UserID,
		SessionDataJSON: item.PayloadJSON,
		ExpiresAt:       item.ExpiresAt,
		CreatedAt:       item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeletePasskeyRegistrationChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypePasskeyRegistration)
}

func (s *MemoryStore) ConsumePasskeyRegistrationChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypePasskeyRegistration, consumedAt)
}

func (s *MemoryStore) SavePasskeyLoginChallenge(challenge domain.PasskeyLoginChallenge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveAuthChallengeLocked(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypePasskeyLogin,
		PayloadJSON:   challenge.SessionDataJSON,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
	return nil
}

func (s *MemoryStore) GetPasskeyLoginChallenge(token string) (domain.PasskeyLoginChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, err := s.getAuthChallengeLocked(token, authChallengeTypePasskeyLogin, true)
	if err != nil {
		return domain.PasskeyLoginChallenge{}, ErrNotFound
	}
	return domain.PasskeyLoginChallenge{
		Token:           item.Token,
		SessionDataJSON: item.PayloadJSON,
		ExpiresAt:       item.ExpiresAt,
		CreatedAt:       item.CreatedAt,
	}, nil
}

func (s *MemoryStore) DeletePasskeyLoginChallenge(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteAuthChallengeLocked(token, authChallengeTypePasskeyLogin)
}

func (s *MemoryStore) ConsumePasskeyLoginChallenge(token string, consumedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumeAuthChallengeLocked(token, authChallengeTypePasskeyLogin, consumedAt)
}

func (s *MemoryStore) AppendPasskeyUsageLog(log domain.PasskeyUsageLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.passkeyUsageLogs = append([]domain.PasskeyUsageLog{log}, s.passkeyUsageLogs...)
	return nil
}

func (s *MemoryStore) ListPasskeyUsageLogsByUser(userID string) []domain.PasskeyUsageLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.PasskeyUsageLog, 0)
	for _, item := range s.passkeyUsageLogs {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	if len(items) > 1000 {
		items = items[:1000]
	}
	return items
}
