package memory

import (
	"sort"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) SaveAuthorizationCode(code domain.AuthorizationCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.authCodes[code.Code] = code
	return nil
}

func (s *MemoryStore) ConsumeAuthorizationCode(value, clientID, redirectURI, expectedCodeChallenge string) (domain.AuthorizationCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, ok := s.authCodes[value]
	if !ok {
		return domain.AuthorizationCode{}, ErrNotFound
	}
	if code.Used || code.ExpiresAt.Before(time.Now().UTC()) {
		return domain.AuthorizationCode{}, ErrAuthorizationCodeUnavailable
	}
	if code.ClientID != clientID || code.RedirectURI != redirectURI {
		return domain.AuthorizationCode{}, ErrAuthorizationCodeRequestMismatch
	}
	if code.CodeChallenge != "" && code.CodeChallenge != expectedCodeChallenge {
		return domain.AuthorizationCode{}, ErrAuthorizationCodePKCEMismatch
	}
	code.Used = true
	s.authCodes[value] = code
	return code, nil
}

func (s *MemoryStore) SaveConsent(consent domain.Consent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.consents[consent.ID] = consent
	return nil
}

func (s *MemoryStore) ListConsentsByUser(userID string) []domain.Consent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	consents := []domain.Consent{}
	for _, consent := range s.consents {
		if consent.UserID == userID && consent.RevokedAt.IsZero() {
			if appID, ok := s.appsByClientID[consent.ClientID]; ok {
				if app, ok := s.apps[appID]; ok {
					consent.AppName = app.Name
					consent.IconURL = app.IconURL
				}
			}
			consents = append(consents, consent)
		}
	}
	sort.Slice(consents, func(i, j int) bool {
		return consents[i].CreatedAt.After(consents[j].CreatedAt)
	})
	return consents
}

func (s *MemoryStore) ListConsentsByUsers(userIDs []string) (map[string][]domain.Consent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]domain.Consent)
	idSet := make(map[string]struct{}, len(userIDs))
	for _, uid := range userIDs {
		idSet[uid] = struct{}{}
	}
	for _, consent := range s.consents {
		if _, ok := idSet[consent.UserID]; !ok {
			continue
		}
		if !consent.RevokedAt.IsZero() {
			continue
		}
		if appID, ok := s.appsByClientID[consent.ClientID]; ok {
			if app, ok := s.apps[appID]; ok {
				consent.AppName = app.Name
				consent.IconURL = app.IconURL
			}
		}
		out[consent.UserID] = append(out[consent.UserID], consent)
	}
	for uid := range out {
		list := out[uid]
		sort.Slice(list, func(i, j int) bool {
			return list[i].CreatedAt.After(list[j].CreatedAt)
		})
		out[uid] = list
	}
	return out, nil
}

func (s *MemoryStore) ListConsentsByClientID(clientID string, includeRevoked bool) ([]domain.Consent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	consents := make([]domain.Consent, 0)
	for _, consent := range s.consents {
		if consent.ClientID != clientID {
			continue
		}
		if !includeRevoked && !consent.RevokedAt.IsZero() {
			continue
		}
		if appID, ok := s.appsByClientID[consent.ClientID]; ok {
			if app, ok := s.apps[appID]; ok {
				consent.AppName = app.Name
				consent.IconURL = app.IconURL
			}
		}
		consents = append(consents, consent)
	}
	sort.Slice(consents, func(i, j int) bool {
		return consents[i].CreatedAt.After(consents[j].CreatedAt)
	})
	return consents, nil
}

func (s *MemoryStore) RevokeConsent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	consent, ok := s.consents[id]
	if !ok {
		return nil
	}
	consent.RevokedAt = time.Now().UTC()
	s.consents[id] = consent
	return nil
}

func (s *MemoryStore) DeleteConsentsByUser(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, consent := range s.consents {
		if consent.UserID == userID {
			delete(s.consents, id)
		}
	}
	return nil
}

func (s *MemoryStore) SaveRefreshToken(token domain.RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token.AuthTime.IsZero() {
		token.AuthTime = token.CreatedAt
	}
	s.refreshTokens[token.Token] = token
	return nil
}

func (s *MemoryStore) RotateRefreshToken(oldToken, expectedClientID string, next domain.RefreshToken) (domain.RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, ok := s.refreshTokens[oldToken]
	if !ok {
		return domain.RefreshToken{}, ErrNotFound
	}
	if token.ClientID != expectedClientID {
		return token, ErrRefreshTokenClientMismatch
	}
	if token.Revoked {
		if token.ReplacedByToken != "" {
			return token, ErrRefreshTokenReuseDetected
		}
		return token, ErrRefreshTokenRevoked
	}
	if token.ExpiresAt.Before(time.Now().UTC()) {
		return token, ErrRefreshTokenExpired
	}
	now := time.Now().UTC()
	token.Revoked = true
	token.RevokedAt = &now
	token.ReplacedByToken = next.Token
	next.UserID = token.UserID
	next.ClientID = token.ClientID
	next.OrgID = token.OrgID
	next.Scopes = token.Scopes
	next.AuthTime = token.AuthTime
	if next.AuthTime.IsZero() {
		next.AuthTime = token.CreatedAt
	}
	next.ACR = token.ACR
	next.RotatedFrom = token.Token
	s.refreshTokens[oldToken] = token
	s.refreshTokens[next.Token] = next
	return token, nil
}

func (s *MemoryStore) GetRefreshToken(value string) (domain.RefreshToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	token, ok := s.refreshTokens[value]
	if !ok {
		return domain.RefreshToken{}, ErrNotFound
	}
	return token, nil
}

func (s *MemoryStore) RevokeRefreshToken(value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, ok := s.refreshTokens[value]
	if !ok {
		return nil
	}
	token.Revoked = true
	now := time.Now().UTC()
	token.RevokedAt = &now
	s.refreshTokens[value] = token
	return nil
}

func (s *MemoryStore) RevokeRefreshTokensByUserClient(userID, clientID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for key, token := range s.refreshTokens {
		if token.UserID == userID && token.ClientID == clientID && !token.Revoked {
			token.Revoked = true
			token.RevokedAt = &now
			s.refreshTokens[key] = token
		}
	}
	return nil
}

func (s *MemoryStore) BatchRevokeRefreshTokensForClientsAndUsers(clientIDs, userIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cSet := make(map[string]struct{}, len(clientIDs))
	for _, cid := range clientIDs {
		cSet[cid] = struct{}{}
	}
	uSet := make(map[string]struct{}, len(userIDs))
	for _, uid := range userIDs {
		uSet[uid] = struct{}{}
	}
	now := time.Now().UTC()
	for key, token := range s.refreshTokens {
		if !token.Revoked {
			if _, okC := cSet[token.ClientID]; okC {
				if _, okU := uSet[token.UserID]; okU {
					token.Revoked = true
					token.RevokedAt = &now
					s.refreshTokens[key] = token
				}
			}
		}
	}
	return nil
}

func (s *MemoryStore) RevokeRefreshTokensByUserAndOrg(userID, orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for key, token := range s.refreshTokens {
		if token.UserID == userID && token.OrgID == orgID && !token.Revoked {
			token.Revoked = true
			token.RevokedAt = &now
			s.refreshTokens[key] = token
		}
	}
	return nil
}

func (s *MemoryStore) RevokeRefreshTokensByOrg(orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for key, token := range s.refreshTokens {
		if !token.Revoked {
			matched := token.OrgID == orgID
			if !matched {
				if appID, ok := s.appsByClientID[token.ClientID]; ok {
					if app, exists := s.apps[appID]; exists && app.OrgID == orgID {
						matched = true
					}
				}
			}
			if matched {
				token.Revoked = true
				token.RevokedAt = &now
				s.refreshTokens[key] = token
			}
		}
	}
	return nil
}
