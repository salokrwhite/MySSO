package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) AppendAudit(log domain.AuditLog) {
	_, _ = s.db.Exec(`
		INSERT INTO audit_logs (id, actor_id, actor_role, action, target_id, detail_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.ActorID, log.ActorRole, log.Action, log.TargetID, mustJSON(log.Detail), log.CreatedAt)
}

func (s *MySQLStore) ListAudit() []domain.AuditLog {
	rows, err := s.db.Query(`
		SELECT id, actor_id, actor_role, action, target_id, detail_json, created_at
		FROM audit_logs ORDER BY created_at DESC
	`)
	if err != nil {
		return []domain.AuditLog{}
	}
	defer rows.Close()

	items := []domain.AuditLog{}
	for rows.Next() {
		var item domain.AuditLog
		var detail string
		if err := rows.Scan(&item.ID, &item.ActorID, &item.ActorRole, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err == nil {
			item.Detail = parseMap(detail)
			items = append(items, item)
		}
	}
	return items
}

func (s *MySQLStore) ListAuditPaginated(page, pageSize int) ([]domain.AuditLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM audit_logs LIMIT ?) bounded`, adminLogsBoundedCountLimit).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Query(`
		SELECT id, actor_id, actor_role, action, target_id, detail_json, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.AuditLog, 0, pageSize)
	for rows.Next() {
		var item domain.AuditLog
		var detail string
		if err := rows.Scan(&item.ID, &item.ActorID, &item.ActorRole, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.Detail = parseMap(detail)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *MySQLStore) ListAuditByTarget(targetID string) []domain.AuditLog {
	items, _, err := s.ListAuditByTargetPaginated(targetID, 1, 200)
	if err != nil {
		return []domain.AuditLog{}
	}
	return items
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
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM audit_logs WHERE target_id = ? LIMIT ?) bounded`, targetID, adminLogsBoundedCountLimit).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AuditLog{}, 0, nil
	}
	rows, err := s.db.Query(`
		SELECT id, actor_id, actor_role, action, target_id, detail_json, created_at
		FROM audit_logs
		WHERE target_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, targetID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.AuditLog, 0, pageSize)
	for rows.Next() {
		var item domain.AuditLog
		var detail string
		if err := rows.Scan(&item.ID, &item.ActorID, &item.ActorRole, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.Detail = parseMap(detail)
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func buildDeveloperAuditWhere(actorID string, targetIDs []string) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 1+len(targetIDs))
	if trimmedActor := strings.TrimSpace(actorID); trimmedActor != "" {
		clauses = append(clauses, "actor_id = ?")
		args = append(args, trimmedActor)
	}
	if len(targetIDs) > 0 {
		placeholders := make([]string, len(targetIDs))
		for i, tid := range targetIDs {
			placeholders[i] = "?"
			args = append(args, tid)
		}
		clauses = append(clauses, "target_id IN ("+strings.Join(placeholders, ",")+")")
	}
	if len(clauses) == 0 {
		return "WHERE 1 = 0", nil
	}
	return "WHERE (" + strings.Join(clauses, " OR ") + ")", args
}

func (s *MySQLStore) ListDeveloperAuditLogsPaginated(actorID string, targetIDs []string, page, pageSize int) ([]domain.AuditLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 500 {
		pageSize = 500
	}
	whereSQL, args := buildDeveloperAuditWhere(actorID, targetIDs)
	var total int
	// #nosec G202 -- whereSQL uses fixed parameterized fragments.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_logs `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.AuditLog{}, 0, nil
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	// #nosec G202 -- whereSQL uses fixed parameterized fragments.
	rows, err := s.db.Query(`
		SELECT id, actor_id, actor_role, action, target_id, detail_json, created_at
		FROM audit_logs
		`+whereSQL+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.AuditLog, 0, pageSize)
	for rows.Next() {
		var item domain.AuditLog
		var detail string
		if err := rows.Scan(&item.ID, &item.ActorID, &item.ActorRole, &item.Action, &item.TargetID, &detail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.Detail = parseMap(detail)
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) FilterDeletableDeveloperAuditLogIDs(actorID string, targetIDs, logIDs []string) ([]string, error) {
	if len(logIDs) == 0 {
		return nil, nil
	}
	whereSQL, baseArgs := buildDeveloperAuditWhere(actorID, targetIDs)
	allowed := make([]string, 0, len(logIDs))
	for _, chunk := range chunkStrings(logIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := append([]any{}, baseArgs...)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G202 -- placeholders and whereSQL are fixed parameterized predicates.
		rows, err := s.db.Query(`
			SELECT id FROM audit_logs
			`+whereSQL+` AND id IN (`+strings.Join(placeholders, ",")+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err == nil {
				allowed = append(allowed, id)
			}
		}
		_ = rows.Close()
	}
	return allowed, nil
}

func (s *MySQLStore) AggregateDeveloperOAuthMetrics(clientIDs []string) (map[string]domain.AppOAuthMetrics, error) {
	out := make(map[string]domain.AppOAuthMetrics, len(clientIDs))
	for _, chunk := range chunkStrings(clientIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, cid := range chunk {
			placeholders[i] = "?"
			args = append(args, cid)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`
			SELECT
				target_id,
				COALESCE(SUM(CASE WHEN action = 'oauth.authorize' THEN 1 ELSE 0 END), 0) AS auth_cnt,
				COALESCE(SUM(CASE WHEN action = 'oauth.token' AND JSON_UNQUOTE(JSON_EXTRACT(detail_json, '$.grant_type')) = 'authorization_code' THEN 1 ELSE 0 END), 0) AS tok_cnt,
				COUNT(DISTINCT CASE
					WHEN actor_id <> '' AND (
						action = 'oauth.authorize'
						OR (action = 'oauth.token' AND JSON_UNQUOTE(JSON_EXTRACT(detail_json, '$.grant_type')) = 'authorization_code')
					) THEN actor_id
					ELSE NULL
				END) AS active_users
			FROM audit_logs
			WHERE target_id IN (`+strings.Join(placeholders, ",")+`)
			  AND action IN ('oauth.authorize', 'oauth.token')
			GROUP BY target_id
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var cid string
			var m domain.AppOAuthMetrics
			if err := rows.Scan(&cid, &m.AuthorizeCount, &m.TokenCount, &m.ActiveUsers); err == nil {
				out[cid] = m
			}
		}
		_ = rows.Close()
	}
	return out, nil
}

func (s *MySQLStore) CountAuditLogs() (int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_logs`).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *MySQLStore) DeleteAuditLogs(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		if _, err := s.db.Exec(
			fmt.Sprintf("DELETE FROM audit_logs WHERE id IN (%s)", strings.Join(placeholders, ",")),
			args...,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) DeleteAuditLogsByTarget(targetID string, startAt, endAt *time.Time) (int64, error) {
	query := `DELETE FROM audit_logs WHERE target_id = ?`
	args := []any{targetID}
	if startAt != nil {
		query += ` AND created_at >= ?`
		args = append(args, *startAt)
	}
	if endAt != nil {
		query += ` AND created_at <= ?`
		args = append(args, *endAt)
	}
	query += ` LIMIT 5000`
	var total int64
	for {
		result, err := s.db.Exec(query, args...)
		if err != nil {
			return total, err
		}
		affected, err := result.RowsAffected()
		total += affected
		if err != nil || affected < 5000 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	return total, nil
}

func (s *MySQLStore) AppendUserOperationLog(log domain.UserOperationLog) {
	_, _ = s.db.Exec(`
		INSERT INTO user_operation_logs (id, user_id, action, target_id, detail_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, log.ID, log.UserID, log.Action, log.TargetID, mustJSON(log.Detail), log.CreatedAt)
}

func (s *MySQLStore) ListUserOperationLogs(userID string, page, pageSize int) ([]domain.UserOperationLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM user_operation_logs WHERE user_id = ?`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(`
		SELECT id, user_id, action, target_id, detail_json, created_at
		FROM user_operation_logs
		WHERE user_id = ?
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
	return items, total, nil
}

func (s *MySQLStore) DeleteUserOperationLogs(userID string, startAt, endAt *time.Time) (int64, error) {
	query := `DELETE FROM user_operation_logs WHERE user_id = ?`
	args := []any{userID}
	if startAt != nil {
		query += ` AND created_at >= ?`
		args = append(args, *startAt)
	}
	if endAt != nil {
		query += ` AND created_at <= ?`
		args = append(args, *endAt)
	}
	result, err := s.db.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *MySQLStore) AppendEmailSendLog(log domain.EmailSendLog) {
	_, _ = s.db.Exec(`
		INSERT INTO send_logs (id, channel, target, content, account_email, created_at)
		VALUES (?, 'email', ?, ?, ?, ?)
	`, log.ID, log.TargetEmail, log.Content, log.AccountEmail, log.CreatedAt)
}

func (s *MySQLStore) ListEmailSendLogs() []domain.EmailSendLog {
	items, _, _ := s.ListEmailSendLogsPaginated(1, 200, "")
	return items
}

func (s *MySQLStore) ListEmailSendLogsPaginated(page, pageSize int, keyword string) ([]domain.EmailSendLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	where := `WHERE channel = 'email'`
	args := []any{}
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
		return []domain.EmailSendLog{}, 0, nil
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
	defer rows.Close()

	items := make([]domain.EmailSendLog, 0, pageSize)
	for rows.Next() {
		var item domain.EmailSendLog
		if err := rows.Scan(&item.ID, &item.TargetEmail, &item.Content, &item.AccountEmail, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) DeleteEmailSendLogs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	_, err := s.db.Exec(
		fmt.Sprintf("DELETE FROM send_logs WHERE channel = 'email' AND id IN (%s)", strings.Join(placeholders, ",")),
		args...,
	)
	return err
}

func (s *MySQLStore) AppendPhoneSendLog(log domain.PhoneSendLog) {
	_, _ = s.db.Exec(`
		INSERT INTO send_logs (id, channel, target, content, account_email, created_at)
		VALUES (?, 'sms', ?, ?, ?, ?)
	`, log.ID, log.TargetPhone, log.Content, log.AccountEmail, log.CreatedAt)
}

func (s *MySQLStore) ListPhoneSendLogs() []domain.PhoneSendLog {
	items, _, _ := s.ListPhoneSendLogsPaginated(1, 200, "")
	return items
}

func (s *MySQLStore) ListPhoneSendLogsPaginated(page, pageSize int, keyword string) ([]domain.PhoneSendLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	where := `WHERE channel = 'sms'`
	args := []any{}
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
		return []domain.PhoneSendLog{}, 0, nil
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
	defer rows.Close()

	items := make([]domain.PhoneSendLog, 0, pageSize)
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
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	_, err := s.db.Exec(
		fmt.Sprintf("DELETE FROM send_logs WHERE channel = 'sms' AND id IN (%s)", strings.Join(placeholders, ",")),
		args...,
	)
	return err
}

func (s *MySQLStore) ListPolicies() []domain.GatewayPolicy {
	return s.ListPoliciesByOrg("")
}

func (s *MySQLStore) ListPoliciesByOrg(orgID string) []domain.GatewayPolicy {
	rows, err := s.db.Query(`
		SELECT id, org_id, name, path, method, scopes, claims, enabled, description, updated_at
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
		if err := rows.Scan(&item.ID, &item.OrgID, &item.Name, &item.Path, &item.Method, &scopes, &claims, &item.Enabled, &item.Description, &item.UpdatedAt); err == nil {
			item.Scopes = parseStringSlice(scopes)
			item.Claims = parseStringSlice(claims)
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
	err := s.db.QueryRow(`
		SELECT id, org_id, name, path, method, scopes, claims, enabled, description, updated_at
		FROM gateway_policies WHERE id = ?
	`, id).Scan(&item.ID, &item.OrgID, &item.Name, &item.Path, &item.Method, &scopes, &claims, &item.Enabled, &item.Description, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.GatewayPolicy{}, ErrNotFound
		}
		return domain.GatewayPolicy{}, err
	}
	item.Scopes = parseStringSlice(scopes)
	item.Claims = parseStringSlice(claims)
	return item, nil
}

func (s *MySQLStore) UpsertPolicy(policy domain.GatewayPolicy) error {
	scopesJSON := marshalStringSliceJSON(policy.Scopes)
	claimsJSON := marshalStringSliceJSON(policy.Claims)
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
			SET name = ?, path = ?, method = ?, scopes = ?, claims = ?, enabled = ?, description = ?, updated_at = ?
			WHERE id = ? AND org_id = ?
		`, policy.Name, policy.Path, policy.Method, scopesJSON, claimsJSON, policy.Enabled, policy.Description, policy.UpdatedAt, policy.ID, policy.OrgID); err != nil {
			return err
		}
		return tx.Commit()
	} else if qErr != sql.ErrNoRows {
		return qErr
	}

	if _, err := tx.Exec(`
		INSERT INTO gateway_policies (id, org_id, name, path, method, scopes, claims, enabled, description, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, policy.ID, policy.OrgID, policy.Name, policy.Path, policy.Method, scopesJSON, claimsJSON, policy.Enabled, policy.Description, policy.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) DeletePolicy(id string) error {
	return s.DeletePolicyByOrg("", id)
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
