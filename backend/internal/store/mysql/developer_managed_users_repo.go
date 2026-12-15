package mysql

import (
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

func managedUsersEmailPredicate(emailKeyword string) (string, []any) {
	keyword := strings.ToLower(strings.TrimSpace(emailKeyword))
	if keyword == "" {
		return "", nil
	}
	return ` AND LOWER(u.email) LIKE ? ESCAPE '\\'`, []any{"%" + escapeLikePattern(keyword) + "%"}
}

func managedUsersAppPredicate(appID string) (string, []any) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return "", nil
	}
	return " AND a.id = ?", []any{appID}
}

func managedUsersGroupPredicate(groupScopeCol, scopeID string, groupIDs []string) (string, []any) {
	normalized := make([]string, 0, len(groupIDs))
	seen := map[string]struct{}{}
	for _, groupID := range groupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" {
			continue
		}
		if _, ok := seen[groupID]; ok {
			continue
		}
		seen[groupID] = struct{}{}
		normalized = append(normalized, groupID)
		if len(normalized) >= 100 {
			break
		}
	}
	if len(normalized) == 0 {
		return "", nil
	}
	placeholders := make([]string, 0, len(normalized))
	args := make([]any, 0, 1+len(normalized))
	args = append(args, scopeID)
	for _, groupID := range normalized {
		placeholders = append(placeholders, "?")
		args = append(args, groupID)
	}
	// #nosec G202 -- groupScopeCol is an internal constant and placeholders are "?" tokens; values are bound parameters.
	return " AND EXISTS (SELECT 1 FROM org_group_members gm INNER JOIN org_groups g ON g.id = gm.group_id WHERE gm.user_id = c.user_id AND " + groupScopeCol + " = ? AND gm.group_id IN (" + strings.Join(placeholders, ",") + "))", args
}

func appendUserIDInClause(query string, args []any, userIDs []string) (string, []any) {
	placeholders := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		placeholders = append(placeholders, "?")
		args = append(args, userID)
	}
	// #nosec G202 -- placeholders are generated constants; user IDs are bound as query parameters.
	return query + strings.Join(placeholders, ",") + ")", args
}

func maskManagedUserEmail(email string) string {
	email = strings.TrimSpace(email)
	at := strings.LastIndex(email, "@")
	if at <= 0 || at >= len(email)-1 {
		return email
	}
	local := email[:at]
	domainPart := email[at:]
	runes := []rune(local)
	if len(runes) <= 2 {
		return string(runes[:1]) + "***" + domainPart
	}
	return string(runes[:2]) + "***" + domainPart
}

func maskManagedUserPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

func (s *MySQLStore) HasManagedUser(ownerUserID, userID string) (bool, error) {
	var exists int
	err := s.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM client_apps a
			INNER JOIN consents c ON c.client_id = a.client_id
			WHERE a.owner_user_id = ? AND c.user_id = ?
			LIMIT 1
		)
	`, ownerUserID, strings.TrimSpace(userID)).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists == 1, nil
}

func (s *MySQLStore) ListManagedUsersPaginated(ownerUserID string, page, pageSize int, appID, emailKeyword string, groupIDs []string, now time.Time) ([]domain.DeveloperManagedUser, int, error) {
	return s.listManagedUsersByScope("owner", ownerUserID, page, pageSize, appID, emailKeyword, groupIDs, now)
}

func (s *MySQLStore) ListManagedUsersByOrgPaginated(orgID string, page, pageSize int, appID, emailKeyword string, groupIDs []string, now time.Time) ([]domain.DeveloperManagedUser, int, error) {
	return s.listManagedUsersByScope("org", orgID, page, pageSize, appID, emailKeyword, groupIDs, now)
}

func (s *MySQLStore) listManagedUsersByScope(scopeType, scopeID string, page, pageSize int, appID, emailKeyword string, groupIDs []string, now time.Time) ([]domain.DeveloperManagedUser, int, error) {
	scopeCol := "a.owner_user_id"
	groupScopeCol := "g.owner_user_id"
	if scopeType == "org" {
		scopeCol = "a.org_id"
		groupScopeCol = "g.org_id"
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	appClause, appArgs := managedUsersAppPredicate(appID)
	emailClause, emailArgs := managedUsersEmailPredicate(emailKeyword)
	groupClause, groupArgs := managedUsersGroupPredicate(groupScopeCol, scopeID, groupIDs)
	baseArgs := []any{scopeID}
	baseArgs = append(baseArgs, appArgs...)
	baseArgs = append(baseArgs, emailArgs...)
	baseArgs = append(baseArgs, groupArgs...)

	// #nosec G202 -- scopeCol is selected from fixed internal constants; values are bound parameters.
	countQuery := `
		SELECT COUNT(*) FROM (
			SELECT c.user_id
			FROM client_apps a
			INNER JOIN consents c ON c.client_id = a.client_id AND c.revoked_at IS NULL
			INNER JOIN users u ON u.id = c.user_id
			WHERE ` + scopeCol + ` = ?` + appClause + emailClause + groupClause + `
			GROUP BY c.user_id
			LIMIT 50001
		) managed_users
	`
	var total int
	if err := s.db.QueryRow(countQuery, baseArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.DeveloperManagedUser{}, 0, nil
	}

	offset := (page - 1) * pageSize
	pageArgs := append([]any{}, baseArgs...)
	pageArgs = append(pageArgs, pageSize, offset)
	rows, err := s.db.Query(managedUsersPageQuery(scopeCol, appClause, emailClause, groupClause), pageArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.DeveloperManagedUser, 0, pageSize)
	itemByUserID := map[string]*domain.DeveloperManagedUser{}
	userIDs := make([]string, 0, pageSize)
	for rows.Next() {
		var item domain.DeveloperManagedUser
		var email, phone string
		if err := rows.Scan(&item.UserID, &item.DisplayName, &email, &phone, &item.LastAuthorizedAt); err != nil {
			return nil, 0, err
		}
		item.DisplayName = strings.TrimSpace(item.DisplayName)
		item.MaskedEmail = maskManagedUserEmail(email)
		item.MaskedPhone = maskManagedUserPhone(phone)
		item.AuthorizedApps = []domain.DeveloperManagedUserAuthorizedApp{}
		item.GroupIDs = []string{}
		item.GroupNames = []string{}
		item.AppBans = []domain.AppUserBan{}
		items = append(items, item)
		itemByUserID[item.UserID] = &items[len(items)-1]
		userIDs = append(userIDs, item.UserID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(userIDs) == 0 {
		return items, total, nil
	}

	if err := s.loadManagedUserAuthorizedApps(scopeCol, scopeID, appID, userIDs, itemByUserID); err != nil {
		return nil, 0, err
	}
	if err := s.loadManagedUserGroups(groupScopeCol, scopeID, userIDs, itemByUserID); err != nil {
		return nil, 0, err
	}
	if err := s.loadManagedUserBans(scopeCol, scopeID, appID, userIDs, now, itemByUserID); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func managedUsersPageQuery(scopeCol, appClause, emailClause, groupClause string) string {
	// #nosec G202 -- clauses are fixed predicates returned by managedUsers*Predicate; values are bound parameters.
	if emailClause == "" {
		return `
			SELECT paged.user_id, u.display_name, u.email, u.phone, paged.last_authorized_at
			FROM (
				SELECT c.user_id, MAX(c.created_at) AS last_authorized_at
				FROM client_apps a
				INNER JOIN consents c ON c.client_id = a.client_id AND c.revoked_at IS NULL
				WHERE ` + scopeCol + ` = ?` + appClause + groupClause + `
				GROUP BY c.user_id
				ORDER BY last_authorized_at DESC, c.user_id ASC
				LIMIT ? OFFSET ?
			) paged
			INNER JOIN users u ON u.id = paged.user_id
			ORDER BY paged.last_authorized_at DESC, paged.user_id ASC
		`
	}
	return `
		SELECT c.user_id, u.display_name, u.email, u.phone, MAX(c.created_at) AS last_authorized_at
		FROM client_apps a
		INNER JOIN consents c ON c.client_id = a.client_id AND c.revoked_at IS NULL
		INNER JOIN users u ON u.id = c.user_id
		WHERE ` + scopeCol + ` = ?` + appClause + emailClause + groupClause + `
		GROUP BY c.user_id, u.display_name, u.email, u.phone
		ORDER BY last_authorized_at DESC, c.user_id ASC
		LIMIT ? OFFSET ?
	`
}

func (s *MySQLStore) loadManagedUserAuthorizedApps(scopeCol, scopeID, appID string, userIDs []string, itemByUserID map[string]*domain.DeveloperManagedUser) error {
	appClause, appArgs := managedUsersAppPredicate(appID)
	// #nosec G202 -- app predicate and IN placeholders are fixed fragments; all values are bound parameters.
	query := `
		SELECT c.user_id, a.id, a.client_id, a.name, MAX(c.created_at) AS last_authorized_at
		FROM client_apps a
		INNER JOIN consents c ON c.client_id = a.client_id AND c.revoked_at IS NULL
		WHERE ` + scopeCol + ` = ?` + appClause + ` AND c.user_id IN (`
	args := []any{scopeID}
	args = append(args, appArgs...)
	query, args = appendUserIDInClause(query, args, userIDs)
	query += `
		GROUP BY c.user_id, a.id, a.client_id, a.name
		ORDER BY c.user_id ASC, last_authorized_at DESC
	`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var app domain.DeveloperManagedUserAuthorizedApp
		if err := rows.Scan(&userID, &app.AppID, &app.ClientID, &app.AppName, &app.LastAuthorizedAt); err != nil {
			return err
		}
		if item := itemByUserID[userID]; item != nil {
			item.AuthorizedApps = append(item.AuthorizedApps, app)
		}
	}
	return rows.Err()
}

func (s *MySQLStore) loadManagedUserGroups(groupScopeCol, scopeID string, userIDs []string, itemByUserID map[string]*domain.DeveloperManagedUser) error {
	// #nosec G202 -- app predicate and IN placeholders are fixed fragments; all values are bound parameters.
	query := `
		SELECT m.user_id, g.id, g.name
		FROM org_group_members m
		INNER JOIN org_groups g ON g.id = m.group_id
		WHERE ` + groupScopeCol + ` = ? AND m.user_id IN (`
	args := []any{scopeID}
	query, args = appendUserIDInClause(query, args, userIDs)
	query += ` ORDER BY m.user_id ASC, g.name ASC, g.created_at ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var userID, groupID, groupName string
		if err := rows.Scan(&userID, &groupID, &groupName); err != nil {
			return err
		}
		if item := itemByUserID[userID]; item != nil {
			item.GroupIDs = append(item.GroupIDs, groupID)
			item.GroupNames = append(item.GroupNames, groupName)
		}
	}
	return rows.Err()
}

func (s *MySQLStore) loadManagedUserBans(scopeCol, scopeID, appID string, userIDs []string, now time.Time, itemByUserID map[string]*domain.DeveloperManagedUser) error {
	appClause, appArgs := managedUsersAppPredicate(appID)
	// #nosec G202 -- app predicate and IN placeholders are fixed fragments; all values are bound parameters.
	query := `
		SELECT b.ban_id, b.app_id, b.user_id, b.ban_reason, b.ban_expires_at, b.ban_created_at, b.ban_updated_at
		FROM app_user_access_states b
		INNER JOIN client_apps a ON a.id = b.app_id
		WHERE ` + scopeCol + ` = ?` + appClause + ` AND b.user_id IN (`
	args := []any{scopeID}
	args = append(args, appArgs...)
	query, args = appendUserIDInClause(query, args, userIDs)
	query += ` AND b.ban_id <> '' AND (b.ban_expires_at IS NULL OR b.ban_expires_at > ?)
		ORDER BY b.user_id ASC, b.ban_updated_at DESC`
	args = append(args, now)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		ban, err := scanAppUserBan(rows)
		if err != nil {
			return err
		}
		if item := itemByUserID[ban.UserID]; item != nil {
			item.AppBans = append(item.AppBans, ban)
		}
	}
	return rows.Err()
}
