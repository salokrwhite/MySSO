package mysql

import (
	"database/sql"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

type sqlRowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

func (s *MySQLStore) SaveAuthorizationCode(code domain.AuthorizationCode) error {
	_, err := s.db.Exec(`
		INSERT INTO authorization_codes (code, user_id, org_id, client_id, redirect_uri, scopes, code_challenge, code_challenge_method, nonce, state, auth_time, acr, expires_at, used)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, code.Code, code.UserID, code.OrgID, code.ClientID, code.RedirectURI, mustJSON(code.Scopes), code.CodeChallenge, code.CodeChallengeMeth, code.Nonce, code.State, nullableTime(&code.AuthTime), code.ACR, code.ExpiresAt, code.Used)
	return err
}

func scanAuthorizationCode(scanner interface{ Scan(dest ...any) error }) (domain.AuthorizationCode, error) {
	var item domain.AuthorizationCode
	var scopes string
	var authTime sql.NullTime
	if err := scanner.Scan(&item.Code, &item.UserID, &item.OrgID, &item.ClientID, &item.RedirectURI, &scopes, &item.CodeChallenge, &item.CodeChallengeMeth, &item.Nonce, &item.State, &authTime, &item.ACR, &item.ExpiresAt, &item.Used); err != nil {
		if err == sql.ErrNoRows {
			return domain.AuthorizationCode{}, ErrNotFound
		}
		return domain.AuthorizationCode{}, err
	}
	item.Scopes = parseStringSlice(scopes)
	if authTime.Valid {
		item.AuthTime = authTime.Time
	}
	return item, nil
}

func getAuthorizationCode(q sqlRowQuerier, query string, args ...any) (domain.AuthorizationCode, error) {
	row := q.QueryRow(query, args...)
	return scanAuthorizationCode(row)
}

func (s *MySQLStore) ConsumeAuthorizationCode(value, clientID, redirectURI, expectedCodeChallenge string) (domain.AuthorizationCode, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return domain.AuthorizationCode{}, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.Exec(`
		UPDATE authorization_codes
		SET used = 1
		WHERE code = ? AND used = 0 AND expires_at >= UTC_TIMESTAMP() AND client_id = ? AND redirect_uri = ? AND (code_challenge = '' OR code_challenge = ?)
	`, value, clientID, redirectURI, expectedCodeChallenge)
	if err != nil {
		return domain.AuthorizationCode{}, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.AuthorizationCode{}, err
	}
	if rowsAffected != 1 {
		code, err := getAuthorizationCode(tx, `
			SELECT code, user_id, COALESCE(org_id, ''), client_id, redirect_uri, scopes, code_challenge, code_challenge_method, nonce, state, auth_time, acr, expires_at, used
			FROM authorization_codes WHERE code = ?
		`, value)
		if err != nil {
			if err == ErrNotFound {
				return domain.AuthorizationCode{}, ErrNotFound
			}
			return domain.AuthorizationCode{}, err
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
		return domain.AuthorizationCode{}, ErrAuthorizationCodeUnavailable
	}

	code, err := getAuthorizationCode(tx, `
		SELECT code, user_id, COALESCE(org_id, ''), client_id, redirect_uri, scopes, code_challenge, code_challenge_method, nonce, state, auth_time, acr, expires_at, used
		FROM authorization_codes WHERE code = ?
	`, value)
	if err != nil {
		return domain.AuthorizationCode{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.AuthorizationCode{}, err
	}
	return code, nil
}

func (s *MySQLStore) SaveConsent(consent domain.Consent) error {
	_, err := s.db.Exec(`
		INSERT INTO consents (id, user_id, client_id, scopes, created_at, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, consent.ID, consent.UserID, consent.ClientID, mustJSON(consent.Scopes), consent.CreatedAt, nullableTime(&consent.RevokedAt))
	return err
}

func (s *MySQLStore) ListConsentsByUser(userID string) []domain.Consent {
	rows, err := s.db.Query(`
		SELECT c.id, c.user_id, c.client_id, a.name, a.icon_url, c.scopes, c.created_at, c.revoked_at
		FROM consents c
		LEFT JOIN client_apps a ON c.client_id = a.client_id
		WHERE c.user_id = ? AND c.revoked_at IS NULL ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		return []domain.Consent{}
	}
	defer rows.Close()

	items := []domain.Consent{}
	for rows.Next() {
		var item domain.Consent
		var scopes string
		var revokedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.UserID, &item.ClientID, &item.AppName, &item.IconURL, &scopes, &item.CreatedAt, &revokedAt); err == nil {
			item.Scopes = parseStringSlice(scopes)
			if revokedAt.Valid {
				item.RevokedAt = revokedAt.Time
			}
			items = append(items, item)
		}
	}
	return items
}

func (s *MySQLStore) ListConsentsByUsers(userIDs []string) (map[string][]domain.Consent, error) {
	out := make(map[string][]domain.Consent)
	if len(userIDs) == 0 {
		return out, nil
	}
	for _, chunk := range chunkStrings(userIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`
			SELECT c.id, c.user_id, c.client_id, COALESCE(a.name, ''), COALESCE(a.icon_url, ''), c.scopes, c.created_at, c.revoked_at
			FROM consents c
			LEFT JOIN client_apps a ON c.client_id = a.client_id
			WHERE c.user_id IN (`+strings.Join(placeholders, ",")+`)
			ORDER BY c.created_at DESC
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var item domain.Consent
			var scopes string
			var revokedAt sql.NullTime
			if scanErr := rows.Scan(&item.ID, &item.UserID, &item.ClientID, &item.AppName, &item.IconURL, &scopes, &item.CreatedAt, &revokedAt); scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			item.Scopes = parseStringSlice(scopes)
			if revokedAt.Valid {
				item.RevokedAt = revokedAt.Time
			}
			out[item.UserID] = append(out[item.UserID], item)
		}
		_ = rows.Close()
	}
	return out, nil
}

func (s *MySQLStore) ListConsentsByClientID(clientID string, includeRevoked bool) ([]domain.Consent, error) {
	query := `
		SELECT c.id, c.user_id, c.client_id, a.name, a.icon_url, c.scopes, c.created_at, c.revoked_at
		FROM consents c
		LEFT JOIN client_apps a ON c.client_id = a.client_id
		WHERE c.client_id = ?
	`
	args := []any{clientID}
	if !includeRevoked {
		query += ` AND c.revoked_at IS NULL`
	}
	query += ` ORDER BY c.created_at DESC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Consent, 0)
	for rows.Next() {
		var item domain.Consent
		var scopes string
		var revokedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.UserID, &item.ClientID, &item.AppName, &item.IconURL, &scopes, &item.CreatedAt, &revokedAt); err != nil {
			return nil, err
		}
		item.Scopes = parseStringSlice(scopes)
		if revokedAt.Valid {
			item.RevokedAt = revokedAt.Time
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) RevokeConsent(id string) error {
	_, err := s.db.Exec(`UPDATE consents SET revoked_at = UTC_TIMESTAMP() WHERE id = ?`, id)
	return err
}

func (s *MySQLStore) DeleteConsentsByUser(userID string) error {
	_, err := s.db.Exec(`DELETE FROM consents WHERE user_id = ?`, strings.TrimSpace(userID))
	return err
}

func (s *MySQLStore) SaveRefreshToken(token domain.RefreshToken) error {
	var authTimePtr *time.Time
	if !token.AuthTime.IsZero() {
		t := token.AuthTime
		authTimePtr = &t
	}
	_, err := s.db.Exec(`
		INSERT INTO refresh_tokens (token, user_id, org_id, client_id, scopes, auth_time, acr, rotated_from_token, replaced_by_token, created_at, expires_at, revoked, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, token.Token, token.UserID, token.OrgID, token.ClientID, mustJSON(token.Scopes), nullableTime(authTimePtr), strings.TrimSpace(token.ACR), token.RotatedFrom, token.ReplacedByToken, token.CreatedAt, token.ExpiresAt, token.Revoked, nullableTime(token.RevokedAt))
	return err
}

func scanRefreshToken(scanner interface{ Scan(dest ...any) error }) (domain.RefreshToken, error) {
	var item domain.RefreshToken
	var scopes string
	var authTime sql.NullTime
	var revokedAt sql.NullTime
	if err := scanner.Scan(&item.Token, &item.UserID, &item.OrgID, &item.ClientID, &scopes, &authTime, &item.ACR, &item.RotatedFrom, &item.ReplacedByToken, &item.CreatedAt, &item.ExpiresAt, &item.Revoked, &revokedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.RefreshToken{}, ErrNotFound
		}
		return domain.RefreshToken{}, err
	}
	item.Scopes = parseStringSlice(scopes)
	if authTime.Valid {
		item.AuthTime = authTime.Time
	} else {
		item.AuthTime = item.CreatedAt
	}
	if revokedAt.Valid {
		t := revokedAt.Time
		item.RevokedAt = &t
	}
	return item, nil
}

func getRefreshToken(q sqlRowQuerier, query, value string) (domain.RefreshToken, error) {
	row := q.QueryRow(query, value)
	return scanRefreshToken(row)
}

func (s *MySQLStore) RotateRefreshToken(oldToken, expectedClientID string, next domain.RefreshToken) (domain.RefreshToken, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return domain.RefreshToken{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := getRefreshToken(tx, `
		SELECT token, user_id, COALESCE(org_id, ''), client_id, scopes, auth_time, COALESCE(acr, ''), rotated_from_token, replaced_by_token, created_at, expires_at, revoked, revoked_at
		FROM refresh_tokens WHERE token = ? FOR UPDATE
	`, oldToken)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	if current.ClientID != expectedClientID {
		return current, ErrRefreshTokenClientMismatch
	}
	if current.Revoked {
		if current.ReplacedByToken != "" {
			return current, ErrRefreshTokenReuseDetected
		}
		return current, ErrRefreshTokenRevoked
	}
	if current.ExpiresAt.Before(time.Now().UTC()) {
		return current, ErrRefreshTokenExpired
	}
	next.UserID = current.UserID
	next.OrgID = current.OrgID
	next.ClientID = current.ClientID
	next.Scopes = current.Scopes
	next.AuthTime = current.AuthTime
	next.ACR = current.ACR
	next.RotatedFrom = current.Token

	result, err := tx.Exec(`
		UPDATE refresh_tokens
		SET revoked = 1, revoked_at = UTC_TIMESTAMP(), replaced_by_token = ?
		WHERE token = ? AND revoked = 0 AND expires_at >= UTC_TIMESTAMP()
	`, next.Token, oldToken)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.RefreshToken{}, err
	}
	if rowsAffected != 1 {
		latest, err := getRefreshToken(tx, `
			SELECT token, user_id, COALESCE(org_id, ''), client_id, scopes, auth_time, COALESCE(acr, ''), rotated_from_token, replaced_by_token, created_at, expires_at, revoked, revoked_at
			FROM refresh_tokens WHERE token = ? FOR UPDATE
		`, oldToken)
		if err != nil {
			return domain.RefreshToken{}, err
		}
		if latest.Revoked {
			if latest.ReplacedByToken != "" {
				return latest, ErrRefreshTokenReuseDetected
			}
			return latest, ErrRefreshTokenRevoked
		}
		if latest.ExpiresAt.Before(time.Now().UTC()) {
			return latest, ErrRefreshTokenExpired
		}
		return latest, ErrRefreshTokenRevoked
	}

	var nextAuthTimePtr *time.Time
	if !next.AuthTime.IsZero() {
		t := next.AuthTime
		nextAuthTimePtr = &t
	}
	if _, err := tx.Exec(`
		INSERT INTO refresh_tokens (token, user_id, org_id, client_id, scopes, auth_time, acr, rotated_from_token, replaced_by_token, created_at, expires_at, revoked, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, next.Token, next.UserID, next.OrgID, next.ClientID, mustJSON(next.Scopes), nullableTime(nextAuthTimePtr), strings.TrimSpace(next.ACR), next.RotatedFrom, next.ReplacedByToken, next.CreatedAt, next.ExpiresAt, next.Revoked, nullableTime(next.RevokedAt)); err != nil {
		return domain.RefreshToken{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.RefreshToken{}, err
	}
	return current, nil
}

func (s *MySQLStore) GetRefreshToken(value string) (domain.RefreshToken, error) {
	return getRefreshToken(s.db, `
		SELECT token, user_id, COALESCE(org_id, ''), client_id, scopes, auth_time, COALESCE(acr, ''), rotated_from_token, replaced_by_token, created_at, expires_at, revoked, revoked_at
		FROM refresh_tokens WHERE token = ?
	`, value)
}

func (s *MySQLStore) RevokeRefreshToken(value string) error {
	_, err := s.db.Exec(`UPDATE refresh_tokens SET revoked = 1, revoked_at = UTC_TIMESTAMP() WHERE token = ?`, value)
	return err
}

func (s *MySQLStore) RevokeRefreshTokensByUser(userID string) error {
	_, err := s.db.Exec(`
		UPDATE refresh_tokens
		SET revoked = 1, revoked_at = UTC_TIMESTAMP()
		WHERE user_id = ? AND revoked = 0
	`, userID)
	return err
}

func (s *MySQLStore) RevokeRefreshTokensByUserClient(userID, clientID string) error {
	_, err := s.db.Exec(`
		UPDATE refresh_tokens
		SET revoked = 1, revoked_at = UTC_TIMESTAMP()
		WHERE user_id = ? AND client_id = ? AND revoked = 0
	`, userID, clientID)
	return err
}

func (s *MySQLStore) BatchRevokeRefreshTokensForClientsAndUsers(clientIDs, userIDs []string) error {
	if len(clientIDs) == 0 || len(userIDs) == 0 {
		return nil
	}
	cleanClients := make([]string, 0, len(clientIDs))
	for _, cid := range clientIDs {
		if trimmed := strings.TrimSpace(cid); trimmed != "" {
			cleanClients = append(cleanClients, trimmed)
		}
	}
	if len(cleanClients) == 0 {
		return nil
	}
	for _, clientChunk := range chunkStrings(cleanClients, 50) {
		cPH := make([]string, len(clientChunk))
		cArgs := make([]any, len(clientChunk))
		for i, cid := range clientChunk {
			cPH[i] = "?"
			cArgs[i] = cid
		}
		for _, userChunk := range chunkStrings(userIDs, defaultSQLInBatchSize) {
			uPH := make([]string, len(userChunk))
			args := make([]any, 0, len(cArgs)+len(userChunk))
			args = append(args, cArgs...)
			for i, uid := range userChunk {
				uPH[i] = "?"
				args = append(args, uid)
			}
			// #nosec G202 -- placeholders are fixed '?' markers.
			if _, err := s.db.Exec(`UPDATE refresh_tokens SET revoked = 1, revoked_at = UTC_TIMESTAMP() WHERE revoked = 0 AND client_id IN (`+strings.Join(cPH, ",")+`) AND user_id IN (`+strings.Join(uPH, ",")+`)`, args...); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *MySQLStore) RevokeRefreshTokensByUserAndOrg(userID, orgID string) error {
	userID = strings.TrimSpace(userID)
	orgID = strings.TrimSpace(orgID)
	if userID == "" || orgID == "" {
		return nil
	}
	_, err := s.db.Exec(`
		UPDATE refresh_tokens
		SET revoked = 1, revoked_at = UTC_TIMESTAMP()
		WHERE user_id = ? AND org_id = ? AND revoked = 0
	`, userID, orgID)
	return err
}

func (s *MySQLStore) RevokeRefreshTokensByOrg(orgID string) error {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return nil
	}
	if _, err := s.db.Exec(`
		UPDATE refresh_tokens
		SET revoked = 1, revoked_at = UTC_TIMESTAMP()
		WHERE org_id = ? AND revoked = 0
	`, orgID); err != nil {
		return err
	}
	_, err := s.db.Exec(`
		UPDATE refresh_tokens rt
		INNER JOIN client_apps a ON a.client_id = rt.client_id
		SET rt.revoked = 1, rt.revoked_at = UTC_TIMESTAMP()
		WHERE a.org_id = ? AND rt.revoked = 0
	`, orgID)
	return err
}
