package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MySQLStore) AppendAudit(log domain.AuditLog) {
	log = store.NormalizeAuditLog(log)
	_, _ = s.db.Exec(`
		INSERT INTO audit_logs (id, category, scope, actor_id, actor_role, subject_user_id, action, target_id, detail_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.Category, log.Scope, log.ActorID, string(log.ActorRole), log.SubjectUserID, log.Action, log.TargetID, mustJSON(log.Detail), log.CreatedAt)
}

func (s *MySQLStore) ListAuditPaginated(page, pageSize int) ([]domain.AuditLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM audit_logs WHERE category = ? LIMIT ?) bounded`, domain.AuditLogCategoryAudit, adminLogsBoundedCountLimit).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Query(`
		SELECT id, category, scope, actor_id, actor_role, subject_user_id, action, target_id, detail_json, created_at
		FROM audit_logs
		WHERE category = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, domain.AuditLogCategoryAudit, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.AuditLog, 0, pageSize)
	for rows.Next() {
		var item domain.AuditLog
		var role string
		var detail sql.NullString
		if err := rows.Scan(&item.ID, &item.Category, &item.Scope, &item.ActorID, &role, &item.SubjectUserID, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.ActorRole = domain.Role(role)
		if detail.Valid {
			item.Detail = parseMap(detail.String)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *MySQLStore) ListAuditByTargetPaginated(targetID string, page, pageSize int) ([]domain.AuditLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM audit_logs WHERE target_id = ? AND category = ? LIMIT ?) bounded`, targetID, domain.AuditLogCategoryAudit, adminLogsBoundedCountLimit).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AuditLog{}, 0, nil
	}
	rows, err := s.db.Query(`
		SELECT id, category, scope, actor_id, actor_role, subject_user_id, action, target_id, detail_json, created_at
		FROM audit_logs
		WHERE target_id = ? AND category = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, targetID, domain.AuditLogCategoryAudit, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.AuditLog, 0, pageSize)
	for rows.Next() {
		var item domain.AuditLog
		var role string
		var detail sql.NullString
		if err := rows.Scan(&item.ID, &item.Category, &item.Scope, &item.ActorID, &role, &item.SubjectUserID, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.ActorRole = domain.Role(role)
		if detail.Valid {
			item.Detail = parseMap(detail.String)
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) CountAuditLogs() (int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE category = ?`, domain.AuditLogCategoryAudit).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *MySQLStore) DeleteAuditLogs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		// Hide dual-visible rows from the audit view while keeping them in user operation logs.
		updateSQL := `UPDATE audit_logs SET category = ?, scope = ? WHERE category = ? AND subject_user_id <> '' AND id IN (` + clause + `)`
		updateArgs := append([]any{domain.AuditLogCategoryUserOperation, domain.AuditLogScopeUser, domain.AuditLogCategoryAudit}, args...)
		// #nosec G202 -- clause contains only fixed '?' placeholders; SQL fragments are constants.
		if _, err := tx.Exec(updateSQL, updateArgs...); err != nil {
			_ = tx.Rollback()
			return err
		}
		deleteSQL := `DELETE FROM audit_logs WHERE category = ? AND id IN (` + clause + `)`
		deleteArgs := append([]any{domain.AuditLogCategoryAudit}, args...)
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

func (s *MySQLStore) DeleteAuditLogsByTarget(targetID string, startAt, endAt *time.Time) (int64, error) {
	where := `target_id = ? AND category = ?`
	queryArgs := []any{targetID, domain.AuditLogCategoryAudit}
	timeClause := ""
	if startAt != nil {
		timeClause += ` AND created_at >= ?`
		queryArgs = append(queryArgs, *startAt)
	}
	if endAt != nil {
		timeClause += ` AND created_at <= ?`
		queryArgs = append(queryArgs, *endAt)
	}

	var cleared int64
	updateArgs := append([]any{domain.AuditLogCategoryUserOperation, domain.AuditLogScopeUser}, queryArgs...)
	// #nosec G202 -- where and timeClause contain only fixed predicates with '?' placeholders.
	updateSQL := `UPDATE audit_logs SET category = ?, scope = ? WHERE ` + where + timeClause + ` AND subject_user_id <> '' LIMIT 5000`
	converted, err := s.chunkedHardUpdate(updateSQL, updateArgs, 5*time.Millisecond)
	if err != nil {
		return 0, err
	}
	cleared += converted

	// #nosec G202 -- where and timeClause contain only fixed predicates with '?' placeholders.
	deleteSQL := `DELETE FROM audit_logs WHERE ` + where + timeClause + ` LIMIT 5000`
	deleted, err := s.execChunkedDelete(deleteSQL, queryArgs, adminLogHardDeleteChunkSize, 0, 5*time.Millisecond)
	return cleared + deleted, err
}

func (s *MySQLStore) AppendUserOperationLog(log domain.UserOperationLog) {
	s.AppendAudit(store.UserOperationToAuditLog(log))
}

func (s *MySQLStore) ListUserOperationLogs(userID string, page, pageSize int) ([]domain.UserOperationLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE subject_user_id = ?`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(`
		SELECT id, subject_user_id, action, target_id, detail_json, created_at
		FROM audit_logs
		WHERE subject_user_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.UserOperationLog, 0, pageSize)
	for rows.Next() {
		var item domain.UserOperationLog
		var detail sql.NullString
		if err := rows.Scan(&item.ID, &item.UserID, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		if detail.Valid {
			item.Detail = parseMap(detail.String)
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) DeleteUserOperationLogs(userID string, startAt, endAt *time.Time) (int64, error) {
	timeClause := ""
	updateArgs := []any{domain.AuditLogScopePlatform, domain.AuditLogCategoryAudit, userID}
	deleteArgs := []any{domain.AuditLogCategoryUserOperation, userID}
	if startAt != nil {
		timeClause += ` AND created_at >= ?`
		updateArgs = append(updateArgs, *startAt)
		deleteArgs = append(deleteArgs, *startAt)
	}
	if endAt != nil {
		timeClause += ` AND created_at <= ?`
		updateArgs = append(updateArgs, *endAt)
		deleteArgs = append(deleteArgs, *endAt)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// #nosec G202 -- timeClause contains only fixed predicates with '?' placeholders.
	updateSQL := `UPDATE audit_logs SET subject_user_id = '', scope = ? WHERE category = ? AND subject_user_id = ?` + timeClause
	updateRes, err := tx.Exec(updateSQL, updateArgs...)
	if err != nil {
		return 0, err
	}
	hidden, _ := updateRes.RowsAffected()

	// #nosec G202 -- timeClause contains only fixed predicates with '?' placeholders.
	deleteSQL := `DELETE FROM audit_logs WHERE category = ? AND subject_user_id = ?` + timeClause
	deleteRes, err := tx.Exec(deleteSQL, deleteArgs...)
	if err != nil {
		return 0, err
	}
	deleted, _ := deleteRes.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return hidden + deleted, nil
}

func (s *MySQLStore) AppendEmailSendLog(log domain.EmailSendLog) {
	_, _ = s.db.Exec(`
		INSERT INTO send_logs (id, channel, target, content, account_email, created_at)
		VALUES (?, 'email', ?, ?, ?, ?)
	`, log.ID, log.TargetEmail, log.Content, log.AccountEmail, log.CreatedAt)
}

func (s *MySQLStore) querySendLogsByChannelPaginated(channel string, page, pageSize int, keyword string) (*sql.Rows, int, error) {
	page, pageSize = normalizePage(page, pageSize, 20, 200)
	where := `WHERE channel = ?`
	args := []any{channel}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + escapeLikePattern(kw) + "%"
		where += ` AND (target LIKE ? ESCAPE '\\' OR account_email LIKE ? ESCAPE '\\')`
		args = append(args, like, like)
	}
	var total int
	countArgs := append(append([]any{}, args...), adminLogsBoundedCountLimit)
	// #nosec G202 -- where consists of fixed parameterized SQL predicates.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM send_logs `+where+` LIMIT ?) bounded`, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return nil, 0, nil
	}
	listArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	// #nosec G202 -- where consists of fixed parameterized SQL predicates.
	rows, err := s.db.Query(`
		SELECT id, target, content, account_email, created_at
		FROM send_logs
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *MySQLStore) ListEmailSendLogsPaginated(page, pageSize int, keyword string) ([]domain.EmailSendLog, int, error) {
	rows, total, err := s.querySendLogsByChannelPaginated("email", page, pageSize, keyword)
	if err != nil || total == 0 {
		return []domain.EmailSendLog{}, total, err
	}
	defer rows.Close()

	items := make([]domain.EmailSendLog, 0)
	for rows.Next() {
		var item domain.EmailSendLog
		if err := rows.Scan(&item.ID, &item.TargetEmail, &item.Content, &item.AccountEmail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) deleteSendLogsByChannel(channel string, ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, channel)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(
			fmt.Sprintf("DELETE FROM send_logs WHERE channel = ? AND id IN (%s)", strings.Join(placeholders, ",")),
			args...,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) DeleteEmailSendLogs(ids []string) error {
	return s.deleteSendLogsByChannel("email", ids)
}

func (s *MySQLStore) AppendPhoneSendLog(log domain.PhoneSendLog) {
	_, _ = s.db.Exec(`
		INSERT INTO send_logs (id, channel, target, content, account_email, created_at)
		VALUES (?, 'sms', ?, ?, ?, ?)
	`, log.ID, log.TargetPhone, log.Content, log.AccountEmail, log.CreatedAt)
}

func (s *MySQLStore) ListPhoneSendLogsPaginated(page, pageSize int, keyword string) ([]domain.PhoneSendLog, int, error) {
	rows, total, err := s.querySendLogsByChannelPaginated("sms", page, pageSize, keyword)
	if err != nil || total == 0 {
		return []domain.PhoneSendLog{}, total, err
	}
	defer rows.Close()

	items := make([]domain.PhoneSendLog, 0)
	for rows.Next() {
		var item domain.PhoneSendLog
		if err := rows.Scan(&item.ID, &item.TargetPhone, &item.Content, &item.AccountEmail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) DeletePhoneSendLogs(ids []string) error {
	return s.deleteSendLogsByChannel("sms", ids)
}

func (s *MySQLStore) ListPolicies() []domain.GatewayPolicy {
	return s.ListPoliciesByOrg("")
}

func (s *MySQLStore) ListPoliciesByOrg(orgID string) []domain.GatewayPolicy {
	rows, err := s.db.Query(`
		SELECT id, org_id, name, path, method, scopes, claims, COALESCE(required_audience, ''), COALESCE(allowed_token_types, 'any'), COALESCE(required_app_permissions_json, '[]'), enabled, description, updated_at
		FROM gateway_policies
		WHERE org_id = ?
		ORDER BY updated_at DESC
	`, orgID)
	if err != nil {
		return []domain.GatewayPolicy{}
	}
	defer rows.Close()

	items := []domain.GatewayPolicy{}
	for rows.Next() {
		var item domain.GatewayPolicy
		var scopes string
		var claims string
		var reqAppPerms string
		if err := rows.Scan(&item.ID, &item.OrgID, &item.Name, &item.Path, &item.Method, &scopes, &claims, &item.RequiredAudience, &item.AllowedTokenTypes, &reqAppPerms, &item.Enabled, &item.Description, &item.UpdatedAt); err == nil {
			item.Scopes = parseStringSlice(scopes)
			item.Claims = parseStringSlice(claims)
			item.RequiredAppPermissions = parseStringSlice(reqAppPerms)
			if strings.TrimSpace(item.AllowedTokenTypes) == "" {
				item.AllowedTokenTypes = "any"
			}
			items = append(items, item)
		}
	}
	return items
}

func (s *MySQLStore) CountPolicies() (int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM gateway_policies WHERE org_id = ''`).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *MySQLStore) GetPolicy(id string) (domain.GatewayPolicy, error) {
	var item domain.GatewayPolicy
	var scopes string
	var claims string
	var reqAppPerms string
	err := s.db.QueryRow(`
		SELECT id, org_id, name, path, method, scopes, claims, COALESCE(required_audience, ''), COALESCE(allowed_token_types, 'any'), COALESCE(required_app_permissions_json, '[]'), enabled, description, updated_at
		FROM gateway_policies WHERE id = ?
	`, id).Scan(&item.ID, &item.OrgID, &item.Name, &item.Path, &item.Method, &scopes, &claims, &item.RequiredAudience, &item.AllowedTokenTypes, &reqAppPerms, &item.Enabled, &item.Description, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.GatewayPolicy{}, ErrNotFound
		}
		return domain.GatewayPolicy{}, err
	}
	item.Scopes = parseStringSlice(scopes)
	item.Claims = parseStringSlice(claims)
	item.RequiredAppPermissions = parseStringSlice(reqAppPerms)
	if strings.TrimSpace(item.AllowedTokenTypes) == "" {
		item.AllowedTokenTypes = "any"
	}
	return item, nil
}

func (s *MySQLStore) UpsertPolicy(policy domain.GatewayPolicy) error {
	scopesJSON := marshalStringSliceJSON(policy.Scopes)
	claimsJSON := marshalStringSliceJSON(policy.Claims)
	reqAppPermsJSON := marshalStringSliceJSON(policy.RequiredAppPermissions)
	allowedTokenTypes := strings.TrimSpace(policy.AllowedTokenTypes)
	if allowedTokenTypes == "" {
		allowedTokenTypes = "any"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var existingOrgID string
	qErr := tx.QueryRow(`SELECT org_id FROM gateway_policies WHERE id = ? FOR UPDATE`, policy.ID).Scan(&existingOrgID)
	if qErr == nil {
		if existingOrgID != policy.OrgID {
			return fmt.Errorf("policy does not belong to target scope")
		}
		if _, err := tx.Exec(`
			UPDATE gateway_policies
			SET name = ?, path = ?, method = ?, scopes = ?, claims = ?, required_audience = ?, allowed_token_types = ?, required_app_permissions_json = ?, enabled = ?, description = ?, updated_at = ?
			WHERE id = ? AND org_id = ?
		`, policy.Name, policy.Path, policy.Method, scopesJSON, claimsJSON, strings.TrimSpace(policy.RequiredAudience), allowedTokenTypes, reqAppPermsJSON, policy.Enabled, policy.Description, policy.UpdatedAt, policy.ID, policy.OrgID); err != nil {
			return err
		}
		return tx.Commit()
	} else if qErr != sql.ErrNoRows {
		return qErr
	}

	if _, err := tx.Exec(`
		INSERT INTO gateway_policies (id, org_id, name, path, method, scopes, claims, required_audience, allowed_token_types, required_app_permissions_json, enabled, description, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, policy.ID, policy.OrgID, policy.Name, policy.Path, policy.Method, scopesJSON, claimsJSON, strings.TrimSpace(policy.RequiredAudience), allowedTokenTypes, reqAppPermsJSON, policy.Enabled, policy.Description, policy.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) DeletePolicyByOrg(orgID, id string) error {
	res, err := s.db.Exec(`DELETE FROM gateway_policies WHERE org_id = ? AND id = ?`, orgID, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) GetSettings(keys ...string) (map[string]string, error) {
	result := map[string]string{}
	query := `SELECT setting_key, setting_value FROM system_settings`
	args := []any{}
	if len(keys) > 0 {
		placeholders := make([]string, len(keys))
		for i, key := range keys {
			placeholders[i] = "?"
			args = append(args, key)
		}
		// #nosec G202 -- placeholders are generated constants; setting keys are bound as query parameters.
		query += " WHERE setting_key IN (" + strings.Join(placeholders, ",") + ")"
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		result[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *MySQLStore) UpsertSettings(values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	valueTuples := make([]string, 0, len(values))
	args := make([]any, 0, len(values)*2)
	for key, value := range values {
		valueTuples = append(valueTuples, "(?, ?, UTC_TIMESTAMP())")
		args = append(args, key, value)
	}
	// #nosec G202 -- valueTuples contains only fixed placeholder tuples.
	if _, err := tx.Exec(`
		INSERT INTO system_settings (setting_key, setting_value, updated_at)
		VALUES `+strings.Join(valueTuples, ",")+`
		ON DUPLICATE KEY UPDATE setting_value = VALUES(setting_value), updated_at = VALUES(updated_at)
	`, args...); err != nil {
		return err
	}
	return tx.Commit()
}
