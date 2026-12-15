package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mysso/backend/internal/domain"
)

const adminLogHardDeleteChunkSize = 5000

func (s *MySQLStore) chunkedHardDelete(query string, args ...any) (int64, error) {
	var totalDeleted int64
	for {
		res, err := s.db.Exec(query, args...)
		if err != nil {
			return totalDeleted, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return totalDeleted, err
		}
		totalDeleted += affected
		if affected < adminLogHardDeleteChunkSize {
			break
		}
	}
	return totalDeleted, nil
}

func (s *MySQLStore) DeleteAllAuditLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM audit_logs LIMIT 5000`)
}

func (s *MySQLStore) HardDeleteAllDeveloperAccessLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM org_audit_logs LIMIT 5000`)
}

func (s *MySQLStore) DeleteAllEmailSendLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM send_logs WHERE channel = 'email' LIMIT 5000`)
}

func (s *MySQLStore) DeleteAllPhoneSendLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM send_logs WHERE channel = 'sms' LIMIT 5000`)
}

const adminLogsBoundedCountLimit = 50001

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
		ph := make([]string, len(matchedUserIDs))
		for i, uid := range matchedUserIDs {
			ph[i] = "?"
			args = append(args, uid)
		}
		parts = append(parts, col+` IN (`+strings.Join(ph, ",")+`)`)
	}
	like := "%" + escapeLikePattern(kw) + "%"
	for _, c := range extraCols {
		parts = append(parts, c+` LIKE ? ESCAPE '\\'`)
		args = append(args, like)
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

func (s *MySQLStore) ListAllUserOperationLogsPaginated(page, pageSize int, keyword, action string) ([]domain.AdminUserOperationLogItem, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	where := make([]string, 0, 2)
	args := make([]any, 0, 8)
	if trimmedAction := strings.TrimSpace(action); trimmedAction != "" {
		where = append(where, `l.action = ?`)
		args = append(args, trimmedAction)
	}
	kw := strings.TrimSpace(keyword)
	if kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("l.user_id", kw, matchedUserIDs, []string{"l.action", "l.target_id"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	countQuery := `SELECT COUNT(*) FROM (SELECT 1 FROM user_operation_logs l` + whereSQL + ` LIMIT ?) bounded`
	countArgs := append(append([]any{}, args...), adminLogsBoundedCountLimit)
	if err := s.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminUserOperationLogItem{}, 0, nil
	}

	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	listQuery := `
		SELECT l.id, l.user_id, COALESCE(u.email, ''), l.action, l.target_id, COALESCE(CAST(l.detail_json AS CHAR), ''), l.created_at
		FROM (SELECT id FROM user_operation_logs l` + whereSQL + ` ORDER BY l.created_at DESC, l.id DESC LIMIT ? OFFSET ?) page_ids
		INNER JOIN user_operation_logs l ON l.id = page_ids.id
		LEFT JOIN users u ON u.id = l.user_id
		ORDER BY l.created_at DESC, l.id DESC`
	listArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (s *MySQLStore) DeleteUserOperationLogsByIDs(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(`DELETE FROM user_operation_logs WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) DeleteAllUserOperationLogs() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM user_operation_logs LIMIT 5000`)
}

func (s *MySQLStore) ListAllLoginHistoryPaginated(page, pageSize int, keyword, result string) ([]domain.AdminLoginHistoryItem, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	where := make([]string, 0, 2)
	args := make([]any, 0, 4)
	switch strings.ToLower(strings.TrimSpace(result)) {
	case "success":
		where = append(where, `h.success = 1`)
	case "failed":
		where = append(where, `h.success = 0`)
	}
	kw := strings.TrimSpace(keyword)
	if kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("h.user_id", kw, matchedUserIDs, []string{"h.ip_address", "h.ip_city"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	countQuery := `SELECT COUNT(*) FROM (SELECT 1 FROM login_history h` + whereSQL + ` LIMIT ?) bounded`
	countArgs := append(append([]any{}, args...), adminLogsBoundedCountLimit)
	if err := s.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminLoginHistoryItem{}, 0, nil
	}

	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	listQuery := `
		SELECT h.id, h.user_id, COALESCE(u.email, ''), h.ip_address, h.ip_country, h.ip_region, h.ip_city,
		       h.device_fingerprint, h.device_key_id, h.client_type, h.risk_score, h.risk_level, h.success, h.created_at
		FROM (SELECT id FROM login_history h` + whereSQL + ` ORDER BY h.created_at DESC, h.id DESC LIMIT ? OFFSET ?) page_ids
		INNER JOIN login_history h ON h.id = page_ids.id
		LEFT JOIN users u ON u.id = h.user_id
		ORDER BY h.created_at DESC, h.id DESC`
	listArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (s *MySQLStore) DeleteLoginHistoryByIDs(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(`DELETE FROM login_history WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) DeleteAllLoginHistory() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM login_history LIMIT 5000`)
}

func (s *MySQLStore) ListAllUserNotificationsPaginated(page, pageSize int, keyword, notifType, status string) ([]domain.AdminUserNotificationItem, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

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
	kw := strings.TrimSpace(keyword)
	if kw != "" {
		matchedUserIDs := s.resolveUserIDsByEmailPrefix(kw, 200)
		clause, kwArgs := appendLogUserIDOrClause("n.user_id", kw, matchedUserIDs, []string{"n.org_name", "n.type"})
		where = append(where, clause)
		args = append(args, kwArgs...)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	countQuery := `SELECT COUNT(*) FROM (SELECT 1 FROM user_notifications n` + whereSQL + ` LIMIT ?) bounded`
	countArgs := append(append([]any{}, args...), adminLogsBoundedCountLimit)
	if err := s.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AdminUserNotificationItem{}, 0, nil
	}

	// #nosec G202 -- whereSQL consists only of fixed parameterized predicates
	listQuery := `
		SELECT n.id, n.user_id, COALESCE(u.email, ''), n.category, n.type, n.org_id, n.org_name, n.title,
		       COALESCE(n.body, ''), COALESCE(n.payload_json, ''), n.read_at, n.deleted_at, n.created_at
		FROM (SELECT id FROM user_notifications n` + whereSQL + ` ORDER BY n.created_at DESC, n.id DESC LIMIT ? OFFSET ?) page_ids
		INNER JOIN user_notifications n ON n.id = page_ids.id
		LEFT JOIN users u ON u.id = n.user_id
		ORDER BY n.created_at DESC, n.id DESC`
	listArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (s *MySQLStore) HardDeleteUserNotificationsByIDs(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(`DELETE FROM user_notifications WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) HardDeleteAllUserNotifications() (int64, error) {
	return s.chunkedHardDelete(`DELETE FROM user_notifications LIMIT 5000`)
}
