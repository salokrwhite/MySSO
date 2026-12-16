package mysql

import (
	"database/sql"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

const sessionSelectCols = `token, COALESCE(session_id, ''), user_id, role, COALESCE(active_org_id, ''), authenticated_at, last_seen_at, COALESCE(ip_address, ''), COALESCE(user_agent, ''), COALESCE(client_type, ''), acr, COALESCE(device_key_id, ''), COALESCE(device_public_key, ''), expires_at`

func scanSessionRow(scanner interface{ Scan(dest ...any) error }) (domain.Session, error) {
	var item domain.Session
	var authenticatedAt sql.NullTime
	var lastSeenAt sql.NullTime
	if err := scanner.Scan(
		&item.Token,
		&item.SessionID,
		&item.UserID,
		&item.Role,
		&item.ActiveOrgID,
		&authenticatedAt,
		&lastSeenAt,
		&item.IPAddress,
		&item.UserAgent,
		&item.ClientType,
		&item.ACR,
		&item.DeviceKeyID,
		&item.DevicePublicKey,
		&item.ExpiresAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.Session{}, ErrNotFound
		}
		return domain.Session{}, err
	}
	if authenticatedAt.Valid {
		item.AuthenticatedAt = authenticatedAt.Time
	}
	if lastSeenAt.Valid {
		t := lastSeenAt.Time
		item.LastSeenAt = &t
	}
	item.SessionID = item.EffectiveSessionID()
	return item, nil
}

func (s *MySQLStore) CreateSession(session domain.Session) error {
	sid := session.EffectiveSessionID()
	ua := strings.TrimSpace(session.UserAgent)
	if len(ua) > 512 {
		ua = ua[:512]
	}
	_, err := s.db.Exec(`
		INSERT INTO sessions (token, session_id, user_id, role, active_org_id, authenticated_at, last_seen_at, ip_address, user_agent, client_type, acr, device_key_id, device_public_key, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		session.Token,
		sid,
		session.UserID,
		session.Role,
		strings.TrimSpace(session.ActiveOrgID),
		session.AuthenticatedAt,
		nullableTime(session.LastSeenAt),
		strings.TrimSpace(session.IPAddress),
		ua,
		strings.TrimSpace(session.ClientType),
		session.ACR,
		strings.TrimSpace(session.DeviceKeyID),
		strings.TrimSpace(session.DevicePublicKey),
		session.ExpiresAt,
	)
	return err
}

func (s *MySQLStore) GetSession(token string) (domain.Session, error) {
	row := s.db.QueryRow(`SELECT `+sessionSelectCols+` FROM sessions WHERE token = ?`, token)
	return scanSessionRow(row)
}

func (s *MySQLStore) GetSessionByID(sessionID string) (domain.Session, error) {
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return domain.Session{}, ErrNotFound
	}
	row := s.db.QueryRow(`SELECT `+sessionSelectCols+` FROM sessions WHERE session_id = ? LIMIT 1`, sid)
	return scanSessionRow(row)
}

func (s *MySQLStore) ListSessionsByUser(userID string) ([]domain.Session, error) {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return []domain.Session{}, nil
	}
	rows, err := s.db.Query(`
		SELECT `+sessionSelectCols+`
		FROM sessions
		WHERE user_id = ?
		ORDER BY COALESCE(last_seen_at, authenticated_at) DESC, expires_at DESC
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Session, 0)
	for rows.Next() {
		item, scanErr := scanSessionRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) ListSessionsPaginated(page, pageSize int, userID, orgID, ipKeyword string, now time.Time) ([]domain.Session, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	whereParts := []string{"expires_at > ?"}
	args := []any{now}
	if uid := strings.TrimSpace(userID); uid != "" {
		whereParts = append(whereParts, "user_id = ?")
		args = append(args, uid)
	}
	if oid := strings.TrimSpace(orgID); oid != "" {
		whereParts = append(whereParts, "(active_org_id = ? OR user_id IN (SELECT id FROM users WHERE home_org_id = ? AND account_type = 'managed'))")
		args = append(args, oid, oid)
	}
	if ip := strings.TrimSpace(ipKeyword); ip != "" {
		whereParts = append(whereParts, "ip_address LIKE ?")
		args = append(args, "%"+ip+"%")
	}
	whereSQL := " WHERE " + strings.Join(whereParts, " AND ")

	var total int
	// #nosec G202 -- whereSQL only combines fixed parameterized predicates.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sessions`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	// #nosec G202 -- whereSQL only combines fixed parameterized predicates.
	rows, err := s.db.Query(`
		SELECT `+sessionSelectCols+`
		FROM sessions`+whereSQL+`
		ORDER BY COALESCE(last_seen_at, authenticated_at) DESC, expires_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.Session, 0, pageSize)
	for rows.Next() {
		item, scanErr := scanSessionRow(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) UpdateSessionLastSeen(token string, lastSeenAt time.Time) error {
	_, err := s.db.Exec(`UPDATE sessions SET last_seen_at = ? WHERE token = ?`, lastSeenAt, token)
	return err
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

func (s *MySQLStore) UpdateSessionACR(token, acr string) error {
	res, err := s.db.Exec(`UPDATE sessions SET acr = ? WHERE token = ?`, strings.TrimSpace(acr), token)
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

func (s *MySQLStore) DeleteSessionByID(sessionID string) error {
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return ErrNotFound
	}
	result, err := s.db.Exec(`DELETE FROM sessions WHERE session_id = ?`, sid)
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

func (s *MySQLStore) DeleteSessionsByUser(userID string) error {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, uid)
	return err
}
