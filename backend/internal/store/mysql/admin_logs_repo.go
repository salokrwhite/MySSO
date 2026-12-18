package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

const (
	adminLogHardDeleteChunkSize = 5000
	adminLogsBoundedCountLimit  = 50001
)

func (s *MySQLStore) chunkedHardDelete(query string, args ...any) (int64, error) {
	return s.execChunkedDelete(query, args, adminLogHardDeleteChunkSize, 0, 0)
}

func (s *MySQLStore) chunkedHardUpdate(query string, args []any, pause time.Duration) (int64, error) {
	var total int64
	for {
		res, err := s.db.Exec(query, args...)
		if err != nil {
			return total, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += affected
		if affected < adminLogHardDeleteChunkSize {
			return total, nil
		}
		if pause > 0 {
			time.Sleep(pause)
		}
	}
}

func (s *MySQLStore) DeleteAllAuditLogs() (int64, error) {
	converted, err := s.chunkedHardUpdate(
		`UPDATE audit_logs SET category = ?, scope = ? WHERE category = ? AND subject_user_id <> '' LIMIT 5000`,
		[]any{domain.AuditLogCategoryUserOperation, domain.AuditLogScopeUser, domain.AuditLogCategoryAudit},
		5*time.Millisecond,
	)
	if err != nil {
		return converted, err
	}
	deleted, err := s.chunkedHardDelete(`DELETE FROM audit_logs WHERE category = ? LIMIT 5000`, domain.AuditLogCategoryAudit)
	return converted + deleted, err
}

func (s *MySQLStore) HardDeleteAllOrgAccessLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM org_audit_logs LIMIT 5000`)
}

func (s *MySQLStore) DeleteAllEmailSendLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM send_logs WHERE channel = 'email' LIMIT 5000`)
}

func (s *MySQLStore) DeleteAllPhoneSendLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM send_logs WHERE channel = 'sms' LIMIT 5000`)
}

func (s *MySQLStore) resolveUserIDsByEmailPrefix(keyword string, limit int) []string {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || limit <= 0 {
		return nil
	}
	rows, err := s.db.Query(
		`SELECT id FROM users WHERE email LIKE ? ESCAPE '\\' LIMIT ?`,
		escapeLikePattern(kw)+"%", limit,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()
	ids := make([]string, 0, 8)
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func appendLogUserIDOrClause(col string, kw string, matchedUserIDs []string, extraCols []string) (string, []any) {
	parts := make([]string, 0, len(extraCols)+2)
	args := make([]any, 0, len(extraCols)+len(matchedUserIDs)+1)
	parts = append(parts, col+` = ?`)
	args = append(args, kw)
	if len(matchedUserIDs) > 0 {
		clause, idArgs := inPlaceholders(matchedUserIDs)
		parts = append(parts, col+` IN (`+clause+`)`)
		args = append(args, idArgs...)
	}
	like := "%" + escapeLikePattern(kw) + "%"
	for _, c := range extraCols {
		parts = append(parts, c+` LIKE ? ESCAPE '\\'`)
		args = append(args, like)
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

func (s *MySQLStore) ListAllUserOperationLogsPaginated(page, pageSize int, keyword, action string) ([]domain.AdminUserOperationLogItem, int, error) {
	page, pageSize = normalizePage(page, pageSize, 20, 100)

	where := []string{`l.subject_user_id <> ''`}
	args := make([]any, 0, 8)
	if trimmedAction := strings.TrimSpace(action); trimmedAction != "" {
		where = append(where, `l.action = ?`)
		args = append(args, trimmedAction)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("l.subject_user_id", kw, matchedUserIDs, []string{"l.action", "l.target_id"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")

	rows, total, err := s.queryBoundedUserJoinedLogPage(
		"audit_logs", "l", "subject_user_id",
		`l.id, l.subject_user_id, COALESCE(u.email, ''), l.action, l.target_id, COALESCE(CAST(l.detail_json AS CHAR), ''), l.created_at`,
		whereSQL, args, page, pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminUserOperationLogItem{}, 0, nil
	}
	defer rows.Close()

	items := make([]domain.AdminUserOperationLogItem, 0, pageSize)
	for rows.Next() {
		var item domain.AdminUserOperationLogItem
		var detailRaw string
		if scanErr := rows.Scan(&item.ID, &item.UserID, &item.UserEmail, &item.Action, &item.TargetID, &detailRaw, &item.CreatedAt); scanErr != nil {
			return nil, 0, scanErr
		}
		if strings.TrimSpace(detailRaw) != "" {
			var detail map[string]any
			if json.Unmarshal([]byte(detailRaw), &detail) == nil {
				item.Detail = detail
			}
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) DeleteUserOperationLogsByIDs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		updateSQL := `UPDATE audit_logs SET subject_user_id = '', scope = ? WHERE category = ? AND subject_user_id <> '' AND id IN (` + clause + `)`
		updateArgs := append([]any{domain.AuditLogScopePlatform, domain.AuditLogCategoryAudit}, args...)
		// #nosec G202 -- clause contains only fixed '?' placeholders; SQL fragments are constants.
		if _, err := tx.Exec(updateSQL, updateArgs...); err != nil {
			_ = tx.Rollback()
			return err
		}
		deleteSQL := `DELETE FROM audit_logs WHERE category = ? AND id IN (` + clause + `)`
		deleteArgs := append([]any{domain.AuditLogCategoryUserOperation}, args...)
		// #nosec G202 -- clause contains only fixed '?' placeholders; SQL fragments are constants.
		if _, err := tx.Exec(deleteSQL, deleteArgs...); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) DeleteAllUserOperationLogs() (int64, error) {
	hidden, err := s.chunkedHardUpdate(
		`UPDATE audit_logs SET subject_user_id = '', scope = ? WHERE category = ? AND subject_user_id <> '' LIMIT 5000`,
		[]any{domain.AuditLogScopePlatform, domain.AuditLogCategoryAudit},
		5*time.Millisecond,
	)
	if err != nil {
		return hidden, err
	}
	deleted, err := s.chunkedHardDelete(`DELETE FROM audit_logs WHERE category = ? LIMIT 5000`, domain.AuditLogCategoryUserOperation)
	return hidden + deleted, err
}

func (s *MySQLStore) ListAllLoginHistoryPaginated(page, pageSize int, keyword, result string) ([]domain.AdminLoginHistoryItem, int, error) {
	page, pageSize = normalizePage(page, pageSize, 20, 100)

	where := make([]string, 0, 2)
	args := make([]any, 0, 4)
	switch strings.ToLower(strings.TrimSpace(result)) {
	case "success":
		where = append(where, `h.success = 1`)
	case "failed":
		where = append(where, `h.success = 0`)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("h.user_id", kw, matchedUserIDs, []string{"h.ip_address", "h.ip_city"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	rows, total, err := s.queryBoundedUserJoinedLogPage(
		"login_history", "h", "user_id",
		`h.id, h.user_id, COALESCE(u.email, ''), h.ip_address, h.ip_country, h.ip_region, h.ip_city, h.device_fingerprint, h.device_key_id, h.client_type, h.risk_score, h.risk_level, h.success, h.created_at`,
		whereSQL, args, page, pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminLoginHistoryItem{}, 0, nil
	}
	defer rows.Close()

	items := make([]domain.AdminLoginHistoryItem, 0, pageSize)
	for rows.Next() {
		var item domain.AdminLoginHistoryItem
		if scanErr := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.IPAddress, &item.IPCountry, &item.IPRegion, &item.IPCity,
			&item.DeviceFingerprint, &item.DeviceKeyID, &item.ClientType, &item.RiskScore, &item.RiskLevel, &item.Success, &item.CreatedAt,
		); scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) DeleteLoginHistoryByIDs(ids []string) error {
	return s.deleteRowsByIDs("login_history", "id", ids)
}

func (s *MySQLStore) DeleteAllLoginHistory() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM login_history LIMIT 5000`)
}

func (s *MySQLStore) ListAllUserNotificationsPaginated(page, pageSize int, keyword, notifType, status string) ([]domain.AdminUserNotificationItem, int, error) {
	page, pageSize = normalizePage(page, pageSize, 20, 100)

	where := make([]string, 0, 3)
	args := make([]any, 0, 5)
	if t := strings.TrimSpace(notifType); t != "" {
		where = append(where, `n.type = ?`)
		args = append(args, t)
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "unread":
		where = append(where, `n.is_deleted = 0 AND n.is_read = 0`)
	case "read":
		where = append(where, `n.is_deleted = 0 AND n.is_read = 1`)
	case "deleted":
		where = append(where, `n.is_deleted = 1`)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("n.user_id", kw, matchedUserIDs, []string{"n.org_name", "n.type"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	rows, total, err := s.queryBoundedUserJoinedLogPage(
		"user_notifications", "n", "user_id",
		`n.id, n.user_id, COALESCE(u.email, ''), n.category, n.type, n.org_id, n.org_name, n.title, COALESCE(n.body, ''), COALESCE(n.payload_json, ''), n.read_at, n.deleted_at, n.created_at`,
		whereSQL, args, page, pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminUserNotificationItem{}, 0, nil
	}
	defer rows.Close()

	items := make([]domain.AdminUserNotificationItem, 0, pageSize)
	for rows.Next() {
		var item domain.AdminUserNotificationItem
		var readAt, deletedAt sql.NullTime
		if scanErr := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.Category, &item.Type, &item.OrgID, &item.OrgName, &item.Title,
			&item.Body, &item.Payload, &readAt, &deletedAt, &item.CreatedAt,
		); scanErr != nil {
			return nil, 0, scanErr
		}
		if readAt.Valid {
			t := readAt.Time.UTC()
			item.ReadAt = &t
		}
		if deletedAt.Valid {
			t := deletedAt.Time.UTC()
			item.DeletedAt = &t
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) HardDeleteUserNotificationsByIDs(ids []string) error {
	return s.deleteRowsByIDs("user_notifications", "id", ids)
}

func (s *MySQLStore) HardDeleteAllUserNotifications() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM user_notifications LIMIT 5000`)
}
