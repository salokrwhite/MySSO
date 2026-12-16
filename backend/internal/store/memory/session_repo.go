package memory

import (
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) CreateSession(session domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	session.SessionID = session.EffectiveSessionID()
	s.sessions[session.Token] = session
	return nil
}

func (s *MemoryStore) GetSession(token string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[token]
	if !ok {
		return domain.Session{}, ErrNotFound
	}
	session.SessionID = session.EffectiveSessionID()
	return session, nil
}

func (s *MemoryStore) GetSessionByID(sessionID string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sid := strings.TrimSpace(sessionID)
	for _, session := range s.sessions {
		if session.EffectiveSessionID() == sid {
			session.SessionID = sid
			return session, nil
		}
	}
	return domain.Session{}, ErrNotFound
}

func (s *MemoryStore) ListSessionsByUser(userID string) ([]domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	uid := strings.TrimSpace(userID)
	items := make([]domain.Session, 0)
	for _, session := range s.sessions {
		if session.UserID == uid {
			session.SessionID = session.EffectiveSessionID()
			items = append(items, session)
		}
	}
	slices.SortFunc(items, func(a, b domain.Session) int {
		at := a.AuthenticatedAt
		if a.LastSeenAt != nil {
			at = *a.LastSeenAt
		}
		bt := b.AuthenticatedAt
		if b.LastSeenAt != nil {
			bt = *b.LastSeenAt
		}
		if bt.After(at) {
			return 1
		}
		if at.After(bt) {
			return -1
		}
		return 0
	})
	return items, nil
}

func (s *MemoryStore) ListSessionsPaginated(page, pageSize int, userID, orgID, ipKeyword string, now time.Time) ([]domain.Session, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	uid := strings.TrimSpace(userID)
	oid := strings.TrimSpace(orgID)
	ip := strings.TrimSpace(ipKeyword)
	items := make([]domain.Session, 0)
	for _, session := range s.sessions {
		if !session.ExpiresAt.After(now) {
			continue
		}
		if uid != "" && session.UserID != uid {
			continue
		}
		if oid != "" {
			u, ok := s.users[session.UserID]
			isManagedInOrg := ok && u.AccountType == domain.AccountTypeManaged && u.HomeOrgID == oid
			if session.ActiveOrgID != oid && !isManagedInOrg {
				continue
			}
		}
		if ip != "" && !strings.Contains(session.IPAddress, ip) {
			continue
		}
		session.SessionID = session.EffectiveSessionID()
		items = append(items, session)
	}
	slices.SortFunc(items, func(a, b domain.Session) int {
		at := a.AuthenticatedAt
		if a.LastSeenAt != nil {
			at = *a.LastSeenAt
		}
		bt := b.AuthenticatedAt
		if b.LastSeenAt != nil {
			bt = *b.LastSeenAt
		}
		if bt.After(at) {
			return 1
		}
		if at.After(bt) {
			return -1
		}
		return 0
	})
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.Session{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func (s *MemoryStore) UpdateSessionLastSeen(token string, lastSeenAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	if !ok {
		return nil
	}
	t := lastSeenAt
	session.LastSeenAt = &t
	s.sessions[token] = session
	return nil
}

func (s *MemoryStore) DeleteSession(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[token]; !ok {
		return ErrNotFound
	}
	delete(s.sessions, token)
	return nil
}

func (s *MemoryStore) DeleteSessionByID(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sid := strings.TrimSpace(sessionID)
	for token, session := range s.sessions {
		if session.EffectiveSessionID() == sid {
			delete(s.sessions, token)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) DeleteOtherSessions(userID, keepToken string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	uid := strings.TrimSpace(userID)
	keep := strings.TrimSpace(keepToken)
	for token, sess := range s.sessions {
		if sess.UserID == uid && (keep == "" || token != keep) {
			delete(s.sessions, token)
		}
	}
	return nil
}

func (s *MemoryStore) DeleteSessionsByUser(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	uid := strings.TrimSpace(userID)
	for token, sess := range s.sessions {
		if sess.UserID == uid {
			delete(s.sessions, token)
		}
	}
	return nil
}

func (s *MemoryStore) ClearSessionsActiveOrgByUser(userID, orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, session := range s.sessions {
		if session.UserID == userID && session.ActiveOrgID == orgID {
			session.ActiveOrgID = ""
			s.sessions[token] = session
		}
	}
	return nil
}

func (s *MemoryStore) ClearSessionsActiveOrgByOrg(orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, session := range s.sessions {
		if session.ActiveOrgID == orgID {
			session.ActiveOrgID = ""
			s.sessions[token] = session
		}
	}
	return nil
}
