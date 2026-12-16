package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
)

const appSelectColumns = `id, owner_user_id, COALESCE(org_id, ''), name, icon_url, client_id, client_secret, description, frontchannel_logout_uri, allow_get_session_logout, redirect_uris_json, post_logout_redirect_uris_json, scopes_json, grant_types_json, allowed_audiences_json, status, COALESCE(access_scope, 'all_users'), COALESCE(access_epoch, 1), review_comment, created_at, updated_at`

func marshalStringSliceJSON(items []string) string {
	cleaned := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	raw, err := json.Marshal(cleaned)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func unmarshalStringSliceJSON(raw sql.NullString) []string {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw.String), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func (s *MySQLStore) ListAppsByOrg(orgID string) []domain.ClientApp {
	return s.listApps(`WHERE org_id = ?`, orgID)
}

func (s *MySQLStore) ListAppsPaginated(page, pageSize int, statusFilter, nameKeyword, ownerType string) ([]domain.ClientApp, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	where, args := buildAppListFilters(statusFilter, nameKeyword, ownerType)
	var total int
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM client_apps`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, offset)
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	rows, err := s.db.Query(`
		SELECT `+appSelectColumns+`
		FROM client_apps
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := s.scanAppRows(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func buildAppListFilters(statusFilter, nameKeyword, ownerType string) (string, []any) {
	clauses := []string{}
	args := []any{}
	if normalizedStatus := strings.TrimSpace(statusFilter); normalizedStatus != "" && normalizedStatus != "all" {
		clauses = append(clauses, "status = ?")
		args = append(args, normalizedStatus)
	}
	switch strings.ToLower(strings.TrimSpace(ownerType)) {
	case "org":
		clauses = append(clauses, "COALESCE(org_id, '') <> ''")
	case "personal":
		clauses = append(clauses, "COALESCE(org_id, '') = ''")
	}
	if keyword := strings.TrimSpace(nameKeyword); keyword != "" {
		clauses = append(clauses, `name LIKE ? ESCAPE '\\'`)
		args = append(args, "%"+escapeLikePattern(keyword)+"%")
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func (s *MySQLStore) CountApps(status string) (int, error) {
	query := "SELECT COUNT(*) FROM client_apps"
	args := make([]any, 0, 1)
	normalizedStatus := strings.TrimSpace(status)
	if normalizedStatus != "" {
		query += " WHERE status = ?"
		args = append(args, normalizedStatus)
	}
	var total int
	if err := s.db.QueryRow(query, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *MySQLStore) CreateApp(app domain.ClientApp) (domain.ClientApp, error) {
	normalizedSecret, err := normalizeAppClientSecret(app.ClientSecret)
	if err != nil {
		return domain.ClientApp{}, err
	}
	app.ClientSecret = normalizedSecret
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	if app.AccessEpoch < 1 {
		app.AccessEpoch = 1
	}
	if _, err := s.db.Exec(`
		INSERT INTO client_apps (id, owner_user_id, org_id, name, icon_url, client_id, client_secret, description, frontchannel_logout_uri, allow_get_session_logout, redirect_uris_json, post_logout_redirect_uris_json, scopes_json, grant_types_json, allowed_audiences_json, status, access_scope, access_epoch, review_comment, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, app.ID, app.OwnerUserID, app.OrgID, app.Name, app.IconURL, app.ClientID, app.ClientSecret, app.Description, app.FrontChannelLogoutURI, app.AllowGetSessionLogout, marshalStringSliceJSON(app.RedirectURIs), marshalStringSliceJSON(app.PostLogoutRedirectURIs), marshalStringSliceJSON(app.Scopes), marshalStringSliceJSON(app.EffectiveGrantTypes()), marshalStringSliceJSON(app.AllowedAudiences), app.Status, domain.NormalizeAppAccessScope(string(app.AccessScope)), app.AccessEpoch, app.ReviewComment, app.CreatedAt, app.UpdatedAt); err != nil {
		return domain.ClientApp{}, err
	}
	return app, nil
}

func (s *MySQLStore) UpdateApp(app domain.ClientApp) error {
	normalizedSecret, err := normalizeAppClientSecret(app.ClientSecret)
	if err != nil {
		return err
	}
	app.ClientSecret = normalizedSecret
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	_, err = s.db.Exec(`
		UPDATE client_apps
		SET owner_user_id = ?, org_id = ?, name = ?, icon_url = ?, client_id = ?, client_secret = ?, description = ?, frontchannel_logout_uri = ?, allow_get_session_logout = ?, redirect_uris_json = ?, post_logout_redirect_uris_json = ?, scopes_json = ?, grant_types_json = ?, allowed_audiences_json = ?, status = ?, access_scope = ?, review_comment = ?, updated_at = ?
		WHERE id = ?
	`, app.OwnerUserID, app.OrgID, app.Name, app.IconURL, app.ClientID, app.ClientSecret, app.Description, app.FrontChannelLogoutURI, app.AllowGetSessionLogout, marshalStringSliceJSON(app.RedirectURIs), marshalStringSliceJSON(app.PostLogoutRedirectURIs), marshalStringSliceJSON(app.Scopes), marshalStringSliceJSON(app.EffectiveGrantTypes()), marshalStringSliceJSON(app.AllowedAudiences), app.Status, domain.NormalizeAppAccessScope(string(app.AccessScope)), app.ReviewComment, app.UpdatedAt, app.ID)
	return err
}

func (s *MySQLStore) BumpAppsAccessEpoch(appIDs []string, updatedAt time.Time) error {
	for _, chunk := range chunkStrings(appIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, updatedAt)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		if _, err := s.db.Exec(`
			UPDATE client_apps
			SET access_epoch = COALESCE(access_epoch, 1) + 1, updated_at = ?
			WHERE id IN (`+strings.Join(placeholders, ",")+`)
		`, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) FindAllowedGetLogoutClientsByURI(postLogoutURI string) ([]domain.ClientApp, error) {
	trimmed := strings.TrimSpace(postLogoutURI)
	if trimmed == "" {
		return nil, nil
	}
	likePattern := "%" + escapeLikePattern(trimmed) + "%"
	rows, err := s.db.Query(`
		SELECT `+appSelectColumns+`
		FROM client_apps
		WHERE status = 'approved'
		  AND allow_get_session_logout = 1
		  AND (
		    redirect_uris_json LIKE ? ESCAPE '\\'
		    OR post_logout_redirect_uris_json LIKE ? ESCAPE '\\'
		    OR frontchannel_logout_uri LIKE ? ESCAPE '\\'
		  )
	`, likePattern, likePattern, likePattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanAppRows(rows)
}

func normalizeAppClientSecret(secret string) (string, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" || security.LooksLikeBcryptHash(secret) {
		return secret, nil
	}
	hashedSecret, err := security.HashPassword(secret)
	if err != nil {
		return "", err
	}
	return hashedSecret, nil
}

func (s *MySQLStore) DeleteApp(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var clientID string
	if err := tx.QueryRow(`SELECT client_id FROM client_apps WHERE id = ?`, id).Scan(&clientID); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}

	statements := []struct {
		query string
		args  []any
	}{
		{query: `DELETE FROM app_group_bindings WHERE app_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_user_access_states WHERE app_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_role_bindings WHERE app_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_role_resources WHERE role_id IN (SELECT id FROM app_roles WHERE app_id = ?)`, args: []any{id}},
		{query: `DELETE FROM app_roles WHERE app_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_resources WHERE app_id = ?`, args: []any{id}},
		{query: `DELETE FROM authorization_codes WHERE client_id = ?`, args: []any{clientID}},
		{query: `DELETE FROM refresh_tokens WHERE client_id = ?`, args: []any{clientID}},
		{query: `DELETE FROM consents WHERE client_id = ?`, args: []any{clientID}},
		{query: `DELETE FROM client_apps WHERE id = ?`, args: []any{id}},
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt.query, stmt.args...); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) FindAppByClientID(clientID string) (domain.ClientApp, error) {
	row := s.db.QueryRow(`SELECT `+appSelectColumns+` FROM client_apps WHERE client_id = ?`, clientID)
	return s.scanAppBase(row)
}

func (s *MySQLStore) GetApp(id string) (domain.ClientApp, error) {
	row := s.db.QueryRow(`SELECT `+appSelectColumns+` FROM client_apps WHERE id = ?`, id)
	return s.scanAppBase(row)
}

func (s *MySQLStore) listApps(whereClause string, arg any) []domain.ClientApp {
	query := `SELECT ` + appSelectColumns + ` FROM client_apps`
	args := []any{}
	if whereClause != "" {
		// #nosec G202 -- callers pass fixed internal WHERE fragments; values are bound as parameters.
		query += " " + whereClause
		args = append(args, arg)
	}
	query += " ORDER BY created_at DESC"
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return []domain.ClientApp{}
	}
	defer rows.Close()

	items := []domain.ClientApp{}
	for rows.Next() {
		app, err := s.scanAppBase(rows)
		if err == nil {
			items = append(items, app)
		}
	}
	return items
}

func (s *MySQLStore) scanAppBase(scanner interface{ Scan(dest ...any) error }) (domain.ClientApp, error) {
	var item domain.ClientApp
	var redirectURIsJSON, postLogoutURIsJSON, scopesJSON, grantTypesJSON, allowedAudiencesJSON sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.OwnerUserID,
		&item.OrgID,
		&item.Name,
		&item.IconURL,
		&item.ClientID,
		&item.ClientSecret,
		&item.Description,
		&item.FrontChannelLogoutURI,
		&item.AllowGetSessionLogout,
		&redirectURIsJSON,
		&postLogoutURIsJSON,
		&scopesJSON,
		&grantTypesJSON,
		&allowedAudiencesJSON,
		&item.Status,
		&item.AccessScope,
		&item.AccessEpoch,
		&item.ReviewComment,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.ClientApp{}, ErrNotFound
		}
		return domain.ClientApp{}, err
	}
	item.RedirectURIs = unmarshalStringSliceJSON(redirectURIsJSON)
	item.PostLogoutRedirectURIs = unmarshalStringSliceJSON(postLogoutURIsJSON)
	item.Scopes = unmarshalStringSliceJSON(scopesJSON)
	item.GrantTypes = unmarshalStringSliceJSON(grantTypesJSON)
	if len(item.GrantTypes) == 0 {
		item.GrantTypes = []string{"authorization_code", "refresh_token"}
	}
	item.AllowedAudiences = unmarshalStringSliceJSON(allowedAudiencesJSON)
	if item.AccessEpoch < 1 {
		item.AccessEpoch = 1
	}
	item.HasClientSecret = strings.TrimSpace(item.ClientSecret) != ""
	return item, nil
}

func (s *MySQLStore) scanAppRows(rows *sql.Rows) ([]domain.ClientApp, error) {
	items := []domain.ClientApp{}
	for rows.Next() {
		app, err := s.scanAppBase(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, app)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
