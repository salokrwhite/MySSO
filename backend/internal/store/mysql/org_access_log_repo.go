package mysql

import (
	"database/sql"
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

func scanAppUserBan(scanner interface{ Scan(dest ...any) error }) (domain.AppUserBan, error) {
	var item domain.AppUserBan
	var expiresAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.AppID, &item.UserID, &item.Reason, &expiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUserBan{}, ErrNotFound
		}
		return domain.AppUserBan{}, err
	}
	if expiresAt.Valid {
		t := expiresAt.Time
		item.ExpiresAt = &t
	}
	return item, nil
}

func (s *MySQLStore) GetActiveAppUserBan(appID, userID string, now time.Time) (domain.AppUserBan, error) {
	row := s.db.QueryRow(`
		SELECT ban_id, app_id, user_id, ban_reason, ban_expires_at, ban_created_at, ban_updated_at
		FROM app_user_access_states
		WHERE app_id = ? AND user_id = ? AND ban_id <> '' AND (ban_expires_at IS NULL OR ban_expires_at > ?)
	`, appID, userID, now)
	return scanAppUserBan(row)
}

func scanAppUserACL(scanner interface{ Scan(dest ...any) error }) (domain.AppUserACL, error) {
	var item domain.AppUserACL
	var effect string
	var expiresAt sql.NullTime
	var updatedAt sql.NullTime
	var fallbackUpdatedAt time.Time
	if err := scanner.Scan(&item.AppID, &item.UserID, &effect, &item.Reason, &expiresAt, &item.UpdatedBy, &updatedAt, &fallbackUpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUserACL{}, ErrNotFound
		}
		return domain.AppUserACL{}, err
	}
	item.Effect = domain.AppUserACLEffect(strings.TrimSpace(effect))
	if expiresAt.Valid {
		t := expiresAt.Time
		item.ExpiresAt = &t
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time
	} else {
		item.UpdatedAt = fallbackUpdatedAt
	}
	return item, nil
}

func (s *MySQLStore) ListAppUserACLs(appID string) ([]domain.AppUserACL, error) {
	rows, err := s.db.Query(`
		SELECT app_id, user_id,
			CASE WHEN acl_effect <> '' THEN acl_effect WHEN ban_id <> '' THEN 'deny' ELSE '' END AS eff,
			CASE WHEN acl_effect <> '' THEN acl_reason ELSE ban_reason END AS reason,
			CASE WHEN acl_effect <> '' THEN acl_expires_at ELSE ban_expires_at END AS exp_at,
			COALESCE(acl_updated_by, ''),
			COALESCE(acl_updated_at, ban_updated_at),
			updated_at
		FROM app_user_access_states
		WHERE app_id = ? AND (acl_effect <> '' OR ban_id <> '')
		ORDER BY COALESCE(acl_updated_at, ban_updated_at, updated_at) DESC
	`, strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.AppUserACL, 0)
	for rows.Next() {
		item, scanErr := scanAppUserACL(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) GetActiveAppUserACL(appID, userID string, now time.Time) (domain.AppUserACL, error) {
	row := s.db.QueryRow(`
		SELECT app_id, user_id, acl_effect, acl_reason, acl_expires_at, COALESCE(acl_updated_by, ''), acl_updated_at, updated_at
		FROM app_user_access_states
		WHERE app_id = ? AND user_id = ? AND acl_effect <> '' AND (acl_expires_at IS NULL OR acl_expires_at > ?)
	`, strings.TrimSpace(appID), strings.TrimSpace(userID), now)
	return scanAppUserACL(row)
}

func (s *MySQLStore) UpsertAppUserACL(acl domain.AppUserACL) error {
	now := acl.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	banID := ""
	banReason := ""
	var banExpiresAt *time.Time
	var banCreatedAt *time.Time
	var banUpdatedAt *time.Time
	if acl.Effect == domain.AppUserACLEffectDeny {
		banID = "acl_deny"
		banReason = strings.TrimSpace(acl.Reason)
		banExpiresAt = acl.ExpiresAt
		banCreatedAt = &now
		banUpdatedAt = &now
	}
	_, err := s.db.Exec(`
		INSERT INTO app_user_access_states (
			app_id, user_id, access_version,
			ban_id, ban_reason, ban_expires_at, ban_created_at, ban_updated_at,
			acl_effect, acl_reason, acl_expires_at, acl_updated_by, acl_updated_at,
			updated_at
		)
		VALUES (?, ?, 2, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			access_version = access_version + 1,
			ban_id = VALUES(ban_id),
			ban_reason = VALUES(ban_reason),
			ban_expires_at = VALUES(ban_expires_at),
			ban_created_at = CASE WHEN VALUES(ban_id) <> '' THEN COALESCE(ban_created_at, VALUES(ban_created_at)) ELSE NULL END,
			ban_updated_at = VALUES(ban_updated_at),
			acl_effect = VALUES(acl_effect),
			acl_reason = VALUES(acl_reason),
			acl_expires_at = VALUES(acl_expires_at),
			acl_updated_by = VALUES(acl_updated_by),
			acl_updated_at = VALUES(acl_updated_at),
			updated_at = VALUES(updated_at)
	`,
		strings.TrimSpace(acl.AppID),
		strings.TrimSpace(acl.UserID),
		banID,
		banReason,
		nullableTime(banExpiresAt),
		nullableTime(banCreatedAt),
		nullableTime(banUpdatedAt),
		string(acl.Effect),
		strings.TrimSpace(acl.Reason),
		nullableTime(acl.ExpiresAt),
		strings.TrimSpace(acl.UpdatedBy),
		now,
		now,
	)
	return err
}

func (s *MySQLStore) DeleteAppUserACL(appID, userID string, updatedAt time.Time) error {
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		UPDATE app_user_access_states
		SET access_version = access_version + 1,
			ban_id = '',
			ban_reason = '',
			ban_expires_at = NULL,
			ban_created_at = NULL,
			ban_updated_at = NULL,
			acl_effect = '',
			acl_reason = '',
			acl_expires_at = NULL,
			acl_updated_by = '',
			acl_updated_at = NULL,
			updated_at = ?
		WHERE app_id = ? AND user_id = ?
	`, updatedAt, strings.TrimSpace(appID), strings.TrimSpace(userID))
	return err
}

func (s *MySQLStore) GetAppUserAccessVersion(appID, userID string) (domain.AppUserAccessVersion, error) {
	var item domain.AppUserAccessVersion
	err := s.db.QueryRow(`
		SELECT app_id, user_id, access_version, updated_at
		FROM app_user_access_states
		WHERE app_id = ? AND user_id = ? AND access_version > 1
	`, appID, userID).Scan(&item.AppID, &item.UserID, &item.Version, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUserAccessVersion{}, ErrNotFound
		}
		return domain.AppUserAccessVersion{}, err
	}
	return item, nil
}

func (s *MySQLStore) BumpAppUserAccessVersion(appID, userID string, updatedAt time.Time) (domain.AppUserAccessVersion, error) {
	if _, err := s.db.Exec(`
		INSERT INTO app_user_access_states (app_id, user_id, access_version, updated_at)
		VALUES (?, ?, 2, ?)
		ON DUPLICATE KEY UPDATE
			access_version = access_version + 1,
			updated_at = VALUES(updated_at)
	`, appID, userID, updatedAt); err != nil {
		return domain.AppUserAccessVersion{}, err
	}
	return s.GetAppUserAccessVersion(appID, userID)
}

func (s *MySQLStore) BatchBumpAppUsersAccessVersion(appIDs, userIDs []string, updatedAt time.Time) error {
	if len(appIDs) == 0 || len(userIDs) == 0 {
		return nil
	}
	for _, rawAppID := range appIDs {
		appID := strings.TrimSpace(rawAppID)
		if appID == "" {
			continue
		}
		for _, userChunk := range chunkStrings(userIDs, defaultSQLInBatchSize) {
			placeholders := make([]string, 0, len(userChunk))
			args := make([]any, 0, len(userChunk)*3)
			for _, rawUID := range userChunk {
				uid := strings.TrimSpace(rawUID)
				if uid == "" {
					continue
				}
				placeholders = append(placeholders, "(?, ?, 2, ?)")
				args = append(args, appID, uid, updatedAt)
			}
			if len(placeholders) == 0 {
				continue
			}
			// #nosec G202 -- placeholders only contain fixed "(?, ?, 2, ?)" tuples.
			if _, err := s.db.Exec(`
				INSERT INTO app_user_access_states (app_id, user_id, access_version, updated_at)
				VALUES `+strings.Join(placeholders, ",")+`
				ON DUPLICATE KEY UPDATE
					access_version = access_version + 1,
					updated_at = VALUES(updated_at)
			`, args...); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *MySQLStore) AppendOrgAccessLog(log domain.OrgAccessLog) error {
	_, err := s.db.Exec(`
		INSERT INTO org_audit_logs (id, owner_user_id, org_id, actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.OwnerUserID, log.OrgID, log.ActorID, log.Action, log.TargetType, log.TargetID, log.AppID, log.UserID, log.GroupID, mustJSON(log.Detail), log.CreatedAt, nullableTime(log.DeletedAt))
	return err
}

func scanOrgAccessLog(scanner interface{ Scan(dest ...any) error }) (domain.OrgAccessLog, error) {
	var item domain.OrgAccessLog
	var detail sql.NullString
	var deletedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.ActorID, &item.Action, &item.TargetType, &item.TargetID, &item.AppID, &item.UserID, &item.GroupID, &detail, &item.CreatedAt, &deletedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.OrgAccessLog{}, ErrNotFound
		}
		return domain.OrgAccessLog{}, err
	}
	if detail.Valid {
		item.Detail = parseMap(detail.String)
	}
	if deletedAt.Valid {
		t := deletedAt.Time
		item.DeletedAt = &t
	}
	return item, nil
}

func parseOrgAccessLogFilters(filters ...string) (keyword, targetType string) {
	if len(filters) > 0 {
		keyword = strings.ToLower(strings.TrimSpace(filters[0]))
	}
	if len(filters) > 1 {
		targetType = strings.ToLower(strings.TrimSpace(filters[1]))
		if targetType == "all" {
			targetType = ""
		}
	}
	return keyword, targetType
}

func (s *MySQLStore) ListOrgAccessLogsByOrgPaginated(orgID string, includeDeleted bool, page, pageSize int, filters ...string) ([]domain.OrgAccessLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	keyword, targetType := parseOrgAccessLogFilters(filters...)
	whereClause := `WHERE l.org_id = ?`
	filterArgs := []any{orgID}
	if !includeDeleted {
		whereClause += ` AND l.deleted_at IS NULL`
	}
	if targetType == "delegated_app" {
		whereClause += ` AND (l.target_type = 'app' OR l.app_id <> '')`
	} else if targetType != "" {
		whereClause += ` AND l.target_type = ?`
		filterArgs = append(filterArgs, targetType)
	}
	if keyword != "" {
		escaped := "%" + escapeLikePattern(keyword) + "%"
		whereClause += ` AND (l.action LIKE ? ESCAPE '\\' OR l.target_type LIKE ? ESCAPE '\\' OR l.target_id LIKE ? ESCAPE '\\' OR EXISTS (SELECT 1 FROM users u WHERE u.id = l.actor_id AND (u.email LIKE ? ESCAPE '\\' OR u.display_name LIKE ? ESCAPE '\\')))`
		filterArgs = append(filterArgs, escaped, escaped, escaped, escaped, escaped)
	}
	countArgs := append([]any{}, filterArgs...)
	countArgs = append(countArgs, adminLogsBoundedCountLimit)
	var total int
	// #nosec G202 -- whereClause consists only of fixed parameterized predicates
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM org_audit_logs l `+whereClause+` LIMIT ?) bounded`, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	// #nosec G202 -- whereClause consists only of fixed parameterized predicates
	query := `
		SELECT l.id, l.owner_user_id, COALESCE(l.org_id, ''), l.actor_id, l.action, l.target_type, l.target_id, l.app_id, l.user_id, l.group_id, l.detail_json, l.created_at, l.deleted_at
		FROM org_audit_logs l
		` + whereClause + `
		ORDER BY l.created_at DESC LIMIT ? OFFSET ?`
	args := append([]any{}, filterArgs...)
	args = append(args, pageSize, offset)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.OrgAccessLog, 0, pageSize)
	for rows.Next() {
		item, err := scanOrgAccessLog(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) ListAllOrgAccessLogsPaginated(includeDeleted bool, page, pageSize int) ([]domain.OrgAccessLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	countQuery := `SELECT COUNT(*) FROM org_audit_logs`
	if !includeDeleted {
		countQuery += ` WHERE deleted_at IS NULL`
	}
	var total int
	if err := s.db.QueryRow(countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, owner_user_id, COALESCE(org_id, ''), actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at
		FROM org_audit_logs
	`
	if !includeDeleted {
		query += ` WHERE deleted_at IS NULL`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := s.db.Query(query, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.OrgAccessLog, 0, pageSize)
	for rows.Next() {
		item, err := scanOrgAccessLog(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *MySQLStore) HardDeleteOrgAccessLogs(ids []string) error {
	return s.deleteRowsByIDs("org_audit_logs", "id", ids)
}
