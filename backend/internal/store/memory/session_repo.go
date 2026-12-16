package memory

import (
	"strings"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) CreateSession(session domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	return session, nil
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
