package mysql

import (
	"database/sql"
	"strings"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) CreateSession(session domain.Session) error {
	_, err := s.db.Exec(`
		INSERT INTO sessions (token, user_id, role, active_org_id, authenticated_at, acr, device_key_id, device_public_key, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, session.Token, session.UserID, session.Role, strings.TrimSpace(session.ActiveOrgID), session.AuthenticatedAt, session.ACR, strings.TrimSpace(session.DeviceKeyID), strings.TrimSpace(session.DevicePublicKey), session.ExpiresAt)
	return err
}

func (s *MySQLStore) GetSession(token string) (domain.Session, error) {
	row := s.db.QueryRow(`SELECT token, user_id, role, COALESCE(active_org_id, ''), authenticated_at, acr, COALESCE(device_key_id, ''), COALESCE(device_public_key, ''), expires_at FROM sessions WHERE token = ?`, token)
	var item domain.Session
	var authenticatedAt sql.NullTime
	if err := row.Scan(&item.Token, &item.UserID, &item.Role, &item.ActiveOrgID, &authenticatedAt, &item.ACR, &item.DeviceKeyID, &item.DevicePublicKey, &item.ExpiresAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.Session{}, ErrNotFound
		}
		return domain.Session{}, err
	}
	if authenticatedAt.Valid {
		item.AuthenticatedAt = authenticatedAt.Time
	}
	return item, nil
}

func (s *MySQLStore) UpdateSessionActiveOrg(token, activeOrgID string) error {
	res, err := s.db.Exec(`UPDATE sessions SET active_org_id = ? WHERE token = ?`, strings.TrimSpace(activeOrgID), token)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		var count int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token = ?`, token).Scan(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func (s *MySQLStore) ClearSessionsActiveOrgByUser(userID, orgID string) error {
	_, err := s.db.Exec(`
		UPDATE sessions SET active_org_id = '' WHERE user_id = ? AND active_org_id = ?
	`, strings.TrimSpace(userID), strings.TrimSpace(orgID))
	return err
}

func (s *MySQLStore) ClearSessionsActiveOrgByOrg(orgID string) error {
	_, err := s.db.Exec(`
		UPDATE sessions SET active_org_id = '' WHERE active_org_id = ?
	`, strings.TrimSpace(orgID))
	return err
}

func (s *MySQLStore) DeleteSession(token string) error {
	result, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) DeleteOtherSessions(userID, keepToken string) error {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return nil
	}
	keep := strings.TrimSpace(keepToken)
	if keep == "" {
		_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, uid)
		return err
	}
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ? AND token <> ?`, uid, keep)
	return err
}
