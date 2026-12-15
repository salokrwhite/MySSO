package mysql

import (
	"database/sql"
	"fmt"
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

func (s *MySQLStore) CreateOrUpdateAppUserBan(ban domain.AppUserBan) error {
	_, err := s.db.Exec(`
		INSERT INTO app_user_access_states (app_id, user_id, access_version, ban_id, ban_reason, ban_expires_at, ban_created_at, ban_updated_at, updated_at)
		VALUES (?, ?, 1, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			ban_reason = VALUES(ban_reason),
			ban_expires_at = VALUES(ban_expires_at),
			ban_updated_at = VALUES(ban_updated_at),
			updated_at = VALUES(updated_at),
			ban_id = VALUES(ban_id),
			ban_created_at = COALESCE(LEAST(ban_created_at, VALUES(ban_created_at)), VALUES(ban_created_at))
	`, ban.AppID, ban.UserID, ban.ID, ban.Reason, nullableTime(ban.ExpiresAt), ban.CreatedAt, ban.UpdatedAt, ban.UpdatedAt)
	return err
}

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

func (s *MySQLStore) ListAppUserBans(appID string, includeExpired bool, now time.Time) ([]domain.AppUserBan, error) {
	query := `
		SELECT ban_id, app_id, user_id, ban_reason, ban_expires_at, ban_created_at, ban_updated_at
		FROM app_user_access_states
		WHERE app_id = ? AND ban_id <> ''
	`
	args := []any{appID}
	if !includeExpired {
		query += ` AND (ban_expires_at IS NULL OR ban_expires_at > ?)`
		args = append(args, now)
	}
	query += ` ORDER BY ban_updated_at DESC, ban_created_at DESC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.AppUserBan, 0)
	for rows.Next() {
		item, err := scanAppUserBan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) DeleteAppUserBan(appID, userID string) error {
	_, err := s.db.Exec(`
		UPDATE app_user_access_states
		SET ban_id = '', ban_reason = '', ban_expires_at = NULL, ban_created_at = NULL, ban_updated_at = NULL, updated_at = UTC_TIMESTAMP()
		WHERE app_id = ? AND user_id = ?
	`, appID, userID)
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

func (s *MySQLStore) AppendDeveloperAccessLog(log domain.DeveloperAccessLog) error {
	_, err := s.db.Exec(`
		INSERT INTO org_audit_logs (id, owner_user_id, org_id, actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.OwnerUserID, log.OrgID, log.ActorID, log.Action, log.TargetType, log.TargetID, log.AppID, log.UserID, log.GroupID, mustJSON(log.Detail), log.CreatedAt, nullableTime(log.DeletedAt))
	return err
}

func scanDeveloperAccessLog(scanner interface{ Scan(dest ...any) error }) (domain.DeveloperAccessLog, error) {
	var item domain.DeveloperAccessLog
	var detail string
	var deletedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.ActorID, &item.Action, &item.TargetType, &item.TargetID, &item.AppID, &item.UserID, &item.GroupID, &detail, &item.CreatedAt, &deletedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.DeveloperAccessLog{}, ErrNotFound
		}
		return domain.DeveloperAccessLog{}, err
	}
	item.Detail = parseMap(detail)
	if deletedAt.Valid {
		t := deletedAt.Time
		item.DeletedAt = &t
	}
	return item, nil
}

func (s *MySQLStore) ListDeveloperAccessLogs(ownerUserID string, includeDeleted bool) ([]domain.DeveloperAccessLog, error) {
	query := `
		SELECT id, owner_user_id, COALESCE(org_id, ''), actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at
		FROM org_audit_logs
		WHERE owner_user_id = ?
	`
	args := []any{ownerUserID}
	if !includeDeleted {
		query += ` AND deleted_at IS NULL`
	}
	query += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperAccessLog, 0)
	for rows.Next() {
		item, err := scanDeveloperAccessLog(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ListDeveloperAccessLogsPaginated(ownerUserID string, includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error) {
	countWhere := `WHERE owner_user_id = ?`
	countArgs := []any{ownerUserID}
	if !includeDeleted {
		countWhere += ` AND deleted_at IS NULL`
	}
	countArgs = append(countArgs, adminLogsBoundedCountLimit)

	var total int
	// #nosec G202 -- countWhere consists only of fixed parameterized predicates
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM org_audit_logs `+countWhere+` LIMIT ?) bounded`, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	query := `
		SELECT id, owner_user_id, COALESCE(org_id, ''), actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at
		FROM org_audit_logs
		WHERE owner_user_id = ?
	`
	args := []any{ownerUserID}
	if !includeDeleted {
		query += ` AND deleted_at IS NULL`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.DeveloperAccessLog, 0, pageSize)
	for rows.Next() {
		item, err := scanDeveloperAccessLog(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (s *MySQLStore) ListDeveloperAccessLogsByOrgPaginated(orgID string, includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	countWhere := `WHERE org_id = ?`
	countArgs := []any{orgID}
	if !includeDeleted {
		countWhere += ` AND deleted_at IS NULL`
	}
	countArgs = append(countArgs, adminLogsBoundedCountLimit)
	var total int
	// #nosec G202 -- countWhere consists only of fixed parameterized predicates
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM org_audit_logs `+countWhere+` LIMIT ?) bounded`, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	query := `
		SELECT id, owner_user_id, COALESCE(org_id, ''), actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at
		FROM org_audit_logs
		WHERE org_id = ?
	`
	args := []any{orgID}
	if !includeDeleted {
		query += ` AND deleted_at IS NULL`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, offset)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperAccessLog, 0, pageSize)
	for rows.Next() {
		item, err := scanDeveloperAccessLog(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (s *MySQLStore) ListAllDeveloperAccessLogs(includeDeleted bool) ([]domain.DeveloperAccessLog, error) {
	query := `
		SELECT id, owner_user_id, COALESCE(org_id, ''), actor_id, action, target_type, target_id, app_id, user_id, group_id, detail_json, created_at, deleted_at
		FROM org_audit_logs
	`
	if !includeDeleted {
		query += ` WHERE deleted_at IS NULL`
	}
	query += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperAccessLog, 0)
	for rows.Next() {
		item, err := scanDeveloperAccessLog(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ListAllDeveloperAccessLogsPaginated(includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error) {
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

	items := make([]domain.DeveloperAccessLog, 0, pageSize)
	for rows.Next() {
		item, err := scanDeveloperAccessLog(rows)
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

func (s *MySQLStore) SoftDeleteDeveloperAccessLogs(ownerUserID string, ids []string, deletedAt time.Time) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+2)
		args = append(args, deletedAt, ownerUserID)
		for index, id := range chunk {
			placeholders[index] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(fmt.Sprintf(`
			UPDATE org_audit_logs
			SET deleted_at = ?
			WHERE owner_user_id = ? AND id IN (%s) AND deleted_at IS NULL
		`, strings.Join(placeholders, ",")), args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) HardDeleteDeveloperAccessLogs(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for index, id := range chunk {
			placeholders[index] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(fmt.Sprintf(
			`DELETE FROM org_audit_logs WHERE id IN (%s)`,
			strings.Join(placeholders, ","),
		), args...); err != nil {
			return err
		}
	}
	return nil
}
