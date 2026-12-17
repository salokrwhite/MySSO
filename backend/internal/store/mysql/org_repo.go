package mysql

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func marshalOrgSettings(settings domain.OrgSettings) string {
	raw, err := json.Marshal(settings)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func unmarshalOrgSettings(raw sql.NullString) domain.OrgSettings {
	settings := domain.DefaultOrgSettings()
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return settings
	}
	_ = json.Unmarshal([]byte(raw.String), &settings)
	return settings
}

func (s *MySQLStore) CreateOrganization(org domain.Organization) error {
	if org.OrgType == "" {
		org.OrgType = domain.OrgTypeEnterprise
	}
	if org.Status == "" {
		org.Status = domain.OrgStatusActive
	}
	_, err := s.db.Exec(`
		INSERT INTO organizations (id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, org.ID, strings.ToLower(strings.TrimSpace(org.Slug)), strings.TrimSpace(org.Name), org.LogoURL, org.Description, org.OrgType, org.Status, org.OwnerUserID, marshalOrgSettings(org.Settings), nullableTime(org.DeletionRequestedAt), nullableTime(org.DeletionScheduledAt), org.CreatedAt, org.UpdatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("organization slug already exists")
		}
		return err
	}
	return nil
}

func scanOrganization(row interface{ Scan(dest ...any) error }) (domain.Organization, error) {
	var org domain.Organization
	var settingsJSON sql.NullString
	var description sql.NullString
	var deletionRequestedAt sql.NullTime
	var deletionScheduledAt sql.NullTime
	if err := row.Scan(
		&org.ID,
		&org.Slug,
		&org.Name,
		&org.LogoURL,
		&description,
		&org.OrgType,
		&org.Status,
		&org.OwnerUserID,
		&settingsJSON,
		&deletionRequestedAt,
		&deletionScheduledAt,
		&org.CreatedAt,
		&org.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.Organization{}, ErrNotFound
		}
		return domain.Organization{}, err
	}
	if description.Valid {
		org.Description = description.String
	}
	if deletionRequestedAt.Valid {
		t := deletionRequestedAt.Time
		org.DeletionRequestedAt = &t
	}
	if deletionScheduledAt.Valid {
		t := deletionScheduledAt.Time
		org.DeletionScheduledAt = &t
	}
	org.Settings = unmarshalOrgSettings(settingsJSON)
	return org, nil
}

func (s *MySQLStore) GetOrganization(id string) (domain.Organization, error) {
	return scanOrganization(s.db.QueryRow(`
		SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
		FROM organizations WHERE id = ?
	`, id))
}

func (s *MySQLStore) GetOrganizationsByIDs(ids []string) (map[string]domain.Organization, error) {
	result := make(map[string]domain.Organization)
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		// #nosec G202 -- clause consists solely of '?' placeholders.
		rows, err := s.db.Query(`
			SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
			FROM organizations WHERE id IN (`+clause+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			org, scanErr := scanOrganization(rows)
			if scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			result[org.ID] = org
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return result, nil
}

func (s *MySQLStore) FindOrganizationBySlug(slug string) (domain.Organization, error) {
	return scanOrganization(s.db.QueryRow(`
		SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
		FROM organizations WHERE slug = ?
	`, strings.ToLower(strings.TrimSpace(slug))))
}

func (s *MySQLStore) ListOrganizations(page, pageSize int, keyword, statusFilter string) ([]domain.Organization, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	whereParts := []string{"1 = 1"}
	args := []any{}
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		escaped := "%" + escapeLikePattern(kw) + "%"
		whereParts = append(whereParts, `(name LIKE ? ESCAPE '\\' OR slug LIKE ? ESCAPE '\\')`)
		args = append(args, escaped, escaped)
	}
	if st := strings.TrimSpace(statusFilter); st != "" && st != "all" {
		whereParts = append(whereParts, "status = ?")
		args = append(args, st)
	}
	where := " WHERE " + strings.Join(whereParts, " AND ")

	var total int
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM organizations`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	rows, err := s.db.Query(`
		SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
		FROM organizations`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []domain.Organization{}
	for rows.Next() {
		item, err := scanOrganization(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, total, nil
}

func (s *MySQLStore) ListOrganizationsByUser(userID string) ([]domain.Organization, error) {
	rows, err := s.db.Query(`
		SELECT o.id, o.slug, o.name, o.logo_url, o.description, o.org_type, o.status, o.owner_user_id, o.settings_json, o.deletion_requested_at, o.deletion_scheduled_at, o.created_at, o.updated_at
		FROM organizations o
		INNER JOIN org_members m ON m.org_id = o.id
		WHERE m.user_id = ? AND m.status = 'active' AND o.status = 'active'
		ORDER BY o.created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.Organization{}
	for rows.Next() {
		item, err := scanOrganization(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) ListAllOrganizationsByUser(userID string) ([]domain.Organization, error) {
	rows, err := s.db.Query(`
		SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
		FROM (
			SELECT o.id, o.slug, o.name, o.logo_url, o.description, o.org_type, o.status, o.owner_user_id, o.settings_json, o.deletion_requested_at, o.deletion_scheduled_at, o.created_at, o.updated_at
			FROM organizations o
			WHERE o.owner_user_id = ?
			UNION
			SELECT o.id, o.slug, o.name, o.logo_url, o.description, o.org_type, o.status, o.owner_user_id, o.settings_json, o.deletion_requested_at, o.deletion_scheduled_at, o.created_at, o.updated_at
			FROM org_members m
			INNER JOIN organizations o ON o.id = m.org_id
			WHERE m.user_id = ?
		) merged
		ORDER BY merged.created_at ASC
	`, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.Organization{}
	for rows.Next() {
		item, err := scanOrganization(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) UpdateOrganization(org domain.Organization) error {
	res, err := s.db.Exec(`
		UPDATE organizations
		SET slug = ?, name = ?, logo_url = ?, description = ?, org_type = ?, status = ?, owner_user_id = ?, settings_json = ?, deletion_requested_at = ?, deletion_scheduled_at = ?, updated_at = ?
		WHERE id = ?
	`, strings.ToLower(strings.TrimSpace(org.Slug)), strings.TrimSpace(org.Name), org.LogoURL, org.Description, org.OrgType, org.Status, org.OwnerUserID, marshalOrgSettings(org.Settings), nullableTime(org.DeletionRequestedAt), nullableTime(org.DeletionScheduledAt), org.UpdatedAt, org.ID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("organization slug already exists")
		}
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		var count int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM organizations WHERE id = ?`, org.ID).Scan(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func (s *MySQLStore) ListOrganizationsScheduledForDeletion(before time.Time) ([]domain.Organization, error) {
	rows, err := s.db.Query(`
		SELECT id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, deletion_requested_at, deletion_scheduled_at, created_at, updated_at
		FROM organizations
		WHERE deletion_scheduled_at IS NOT NULL AND deletion_scheduled_at <= ?
		ORDER BY deletion_scheduled_at ASC
	`, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.Organization{}
	for rows.Next() {
		item, err := scanOrganization(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) DeleteOrganization(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("organization id is required")
	}
	// Pre-drain high-volume log, token, and group-member rows in bounded batches outside the metadata transaction
	// so deleting a 100k-member / multi-million-log organization never hits the 10s MySQL WriteTimeout.
	for _, drainQuery := range []string{
		`DELETE FROM org_audit_logs WHERE org_id = ? LIMIT 5000`,
		`DELETE FROM refresh_tokens WHERE org_id = ? LIMIT 5000`,
		`DELETE FROM authorization_codes WHERE org_id = ? LIMIT 5000`,
	} {
		for {
			res, dErr := s.db.Exec(drainQuery, id)
			if dErr != nil {
				break
			}
			affected, _ := res.RowsAffected()
			if affected < 5000 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	// Strictly scoped to this org_id only; never touches personal data (org_id = '') or other organizations.
	statements := []struct {
		query string
		args  []any
	}{
		// Custom groups & bindings
		{`DELETE gm FROM org_group_members gm INNER JOIN org_groups g ON g.id = gm.group_id WHERE g.org_id = ?`, []any{id}},
		{`DELETE b FROM app_group_bindings b INNER JOIN org_groups g ON g.id = b.group_id WHERE g.org_id = ?`, []any{id}},
		{`DELETE FROM org_groups WHERE org_id = ?`, []any{id}},
		// Residual app-linked data (safety net if admin force-deletes an org with apps)
		{`DELETE arb FROM app_role_bindings arb INNER JOIN client_apps a ON a.id = arb.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE rr FROM app_role_resources rr INNER JOIN app_roles r ON r.id = rr.role_id INNER JOIN client_apps a ON a.id = r.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE r FROM app_roles r INNER JOIN client_apps a ON a.id = r.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE res FROM app_resources res INNER JOIN client_apps a ON a.id = res.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE b FROM app_group_bindings b INNER JOIN client_apps a ON a.id = b.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE st FROM app_user_access_states st INNER JOIN client_apps a ON a.id = st.app_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE c FROM consents c INNER JOIN client_apps a ON a.client_id = c.client_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE rt FROM refresh_tokens rt INNER JOIN client_apps a ON a.client_id = rt.client_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE FROM refresh_tokens WHERE org_id = ?`, []any{id}},
		{`DELETE ac FROM authorization_codes ac INNER JOIN client_apps a ON a.client_id = ac.client_id WHERE a.org_id = ?`, []any{id}},
		{`DELETE FROM authorization_codes WHERE org_id = ?`, []any{id}},
		{`DELETE FROM client_apps WHERE org_id = ?`, []any{id}},
		// Organization logs
		{`DELETE FROM org_audit_logs WHERE org_id = ?`, []any{id}},
		// Organization delegations, API resources, gateway policies & gateway config
		{`DELETE FROM org_resource_delegations WHERE org_id = ?`, []any{id}},
		{`DELETE FROM api_resources WHERE org_id = ?`, []any{id}},
		{`DELETE FROM gateway_policies WHERE org_id = ?`, []any{id}},
		{`DELETE FROM system_settings WHERE setting_key IN (?, ?, ?)`, []any{"org_gateway_default_deny:" + id, "org_gateway_shared_secret:" + id, "org_gateway_proxy_mode:" + id}},
		// Departments, invitations, members
		{`DELETE FROM org_member_departments WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_departments WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_invitations WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_members WHERE org_id = ?`, []any{id}},
		// Organization RBAC roles & bindings
		{`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ?`, []any{id}},
		{`DELETE FROM roles WHERE scope = 'org' AND org_id = ?`, []any{id}},
		// Organization email domains
		{`DELETE FROM org_email_domains WHERE org_id = ?`, []any{id}},
		// Freeze enterprise-managed accounts bound to this deleted organization and invalidate their auth state
		{`DELETE s FROM sessions s INNER JOIN users u ON u.id = s.user_id WHERE u.account_type = 'managed' AND u.home_org_id = ?`, []any{id}},
		{`UPDATE refresh_tokens rt INNER JOIN users u ON u.id = rt.user_id SET rt.revoked = 1, rt.revoked_at = UTC_TIMESTAMP() WHERE u.account_type = 'managed' AND u.home_org_id = ? AND rt.revoked = 0`, []any{id}},
		{`DELETE ac FROM auth_challenges ac INNER JOIN users u ON u.id = ac.user_id WHERE u.account_type = 'managed' AND u.home_org_id = ?`, []any{id}},
		{`DELETE p FROM passkeys p INNER JOIN users u ON u.id = p.user_id WHERE u.account_type = 'managed' AND u.home_org_id = ?`, []any{id}},
		{`UPDATE users SET status = 'frozen', freeze_source = 'org', freeze_reason = 'Organization deleted', auth_version = auth_version + 1, updated_at = UTC_TIMESTAMP() WHERE account_type = 'managed' AND home_org_id = ?`, []any{id}},
		{`UPDATE users SET home_org_id = '' WHERE account_type <> 'managed' AND home_org_id = ?`, []any{id}},
		// Clear active_org_id on user sessions without revoking personal sessions
		{`UPDATE sessions SET active_org_id = '' WHERE active_org_id = ?`, []any{id}},
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt.query, stmt.args...); err != nil {
			return err
		}
	}

	res, err := tx.Exec(`DELETE FROM organizations WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	tx = nil
	return nil
}

func (s *MySQLStore) UpsertOrgMember(member domain.OrgMember) error {
	if member.Status == "" {
		member.Status = domain.OrgMemberActive
	}
	_, err := s.db.Exec(`
		INSERT INTO org_members (id, org_id, user_id, status, employee_no, title, joined_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status = VALUES(status),
			employee_no = VALUES(employee_no),
			title = VALUES(title),
			updated_at = VALUES(updated_at)
	`, member.ID, member.OrgID, member.UserID, member.Status, member.EmployeeNo, member.Title, member.JoinedAt, member.UpdatedAt)
	return err
}

func (s *MySQLStore) GetOrgMember(orgID, userID string) (domain.OrgMember, error) {
	var m domain.OrgMember
	err := s.db.QueryRow(`
		SELECT m.id, m.org_id, m.user_id, m.status, m.employee_no, m.title, m.joined_at, m.updated_at,
		       COALESCE(u.email, ''), COALESCE(u.phone, ''), COALESCE(u.display_name, ''), COALESCE(u.account_type, 'personal'), COALESCE(u.status, 'active')
		FROM org_members m
		LEFT JOIN users u ON u.id = m.user_id
		WHERE m.org_id = ? AND m.user_id = ?
	`, orgID, userID).Scan(
		&m.ID, &m.OrgID, &m.UserID, &m.Status, &m.EmployeeNo, &m.Title, &m.JoinedAt, &m.UpdatedAt,
		&m.Email, &m.Phone, &m.DisplayName, &m.AccountType, &m.UserStatus,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.OrgMember{}, ErrNotFound
		}
		return domain.OrgMember{}, err
	}
	return m, nil
}

func normalizeMemberAccountTypeFilter(filters ...string) string {
	if len(filters) == 0 {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(filters[0])) {
	case string(domain.AccountTypeManaged):
		return string(domain.AccountTypeManaged)
	case string(domain.AccountTypePersonal):
		return string(domain.AccountTypePersonal)
	default:
		return ""
	}
}

func (s *MySQLStore) ListOrgMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	whereParts := []string{"m.org_id = ?"}
	args := []any{orgID}
	needsUserJoin := false
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		needsUserJoin = true
		escaped := "%" + escapeLikePattern(kw) + "%"
		whereParts = append(whereParts, `(u.email LIKE ? ESCAPE '\\' OR u.display_name LIKE ? ESCAPE '\\' OR m.employee_no LIKE ? ESCAPE '\\')`)
		args = append(args, escaped, escaped, escaped)
	}
	if acctType := normalizeMemberAccountTypeFilter(accountTypeFilter...); acctType != "" {
		needsUserJoin = true
		if acctType == string(domain.AccountTypePersonal) {
			whereParts = append(whereParts, "(u.account_type = ? OR u.account_type = '' OR u.account_type IS NULL)")
		} else {
			whereParts = append(whereParts, "u.account_type = ?")
		}
		args = append(args, acctType)
	}
	if st := strings.TrimSpace(statusFilter); st != "" && st != "all" {
		whereParts = append(whereParts, "m.status = ?")
		args = append(args, st)
	}
	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		var deptPath string
		if err := s.db.QueryRow(`SELECT path FROM org_departments WHERE id = ? AND org_id = ? LIMIT 1`, deptID, orgID).Scan(&deptPath); err == nil && strings.TrimSpace(deptPath) != "" {
			whereParts = append(whereParts, `EXISTS (
				SELECT 1 FROM org_member_departments md
				INNER JOIN org_departments d ON d.id = md.department_id AND d.org_id = md.org_id
				WHERE md.org_id = m.org_id AND md.user_id = m.user_id
				  AND (d.id = ? OR d.path LIKE ? ESCAPE '\\')
			)`)
			args = append(args, deptID, escapeLikePattern(deptPath)+"/%")
		} else {
			whereParts = append(whereParts, "1 = 0")
		}
	}
	where := " WHERE " + strings.Join(whereParts, " AND ")

	var total int
	countSQL := `SELECT COUNT(*) FROM org_members m`
	if needsUserJoin {
		countSQL += ` LEFT JOIN users u ON u.id = m.user_id`
	}
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	if err := s.db.QueryRow(countSQL+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.OrgMember{}, 0, nil
	}
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	rows, err := s.db.Query(`
		SELECT m.id, m.org_id, m.user_id, m.status, m.employee_no, m.title, m.joined_at, m.updated_at,
		       COALESCE(u.email, ''), COALESCE(u.phone, ''), COALESCE(u.display_name, ''), COALESCE(u.account_type, 'personal'), COALESCE(u.status, 'active')
		FROM org_members m
		LEFT JOIN users u ON u.id = m.user_id`+where+`
		ORDER BY m.joined_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []domain.OrgMember{}
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(
			&m.ID, &m.OrgID, &m.UserID, &m.Status, &m.EmployeeNo, &m.Title, &m.JoinedAt, &m.UpdatedAt,
			&m.Email, &m.Phone, &m.DisplayName, &m.AccountType, &m.UserStatus,
		); err == nil {
			items = append(items, m)
		}
	}
	return items, total, nil
}

func (s *MySQLStore) ListOrgMembersByAllowedDepartments(orgID string, allowedDepartmentIDs []string, includeSelfUserID string, page, pageSize int, keyword, statusFilter string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	whereParts := []string{"m.org_id = ?"}
	args := []any{orgID}

	needsUserJoin := false
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		needsUserJoin = true
		escaped := "%" + escapeLikePattern(kw) + "%"
		whereParts = append(whereParts, `(u.email LIKE ? ESCAPE '\\' OR u.display_name LIKE ? ESCAPE '\\' OR m.employee_no LIKE ? ESCAPE '\\')`)
		args = append(args, escaped, escaped, escaped)
	}
	if acctType := normalizeMemberAccountTypeFilter(accountTypeFilter...); acctType != "" {
		needsUserJoin = true
		if acctType == string(domain.AccountTypePersonal) {
			whereParts = append(whereParts, "(u.account_type = ? OR u.account_type = '' OR u.account_type IS NULL)")
		} else {
			whereParts = append(whereParts, "u.account_type = ?")
		}
		args = append(args, acctType)
	}
	if st := strings.TrimSpace(statusFilter); st != "" && st != "all" {
		whereParts = append(whereParts, "m.status = ?")
		args = append(args, st)
	}

	var scopeClauses []string
	if selfID := strings.TrimSpace(includeSelfUserID); selfID != "" {
		scopeClauses = append(scopeClauses, "m.user_id = ?")
		args = append(args, selfID)
	}
	if len(allowedDepartmentIDs) > 0 {
		ph := make([]string, len(allowedDepartmentIDs))
		for i, did := range allowedDepartmentIDs {
			ph[i] = "?"
			args = append(args, did)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		scopeClauses = append(scopeClauses, `EXISTS (SELECT 1 FROM org_member_departments md WHERE md.org_id = m.org_id AND md.user_id = m.user_id AND md.department_id IN (`+strings.Join(ph, ",")+`))`)
	}
	if len(scopeClauses) == 0 {
		return []domain.OrgMember{}, 0, nil
	}
	whereParts = append(whereParts, "("+strings.Join(scopeClauses, " OR ")+")")
	where := " WHERE " + strings.Join(whereParts, " AND ")

	var total int
	countSQL := `SELECT COUNT(*) FROM org_members m`
	if needsUserJoin {
		countSQL += ` LEFT JOIN users u ON u.id = m.user_id`
	}
	// #nosec G202 -- fixed SQL fragments with bound parameters.
	if err := s.db.QueryRow(countSQL+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.OrgMember{}, 0, nil
	}
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	// #nosec G202 -- fixed SQL fragments with bound parameters.
	rows, err := s.db.Query(`
		SELECT m.id, m.org_id, m.user_id, m.status, m.employee_no, m.title, m.joined_at, m.updated_at,
		       COALESCE(u.email, ''), COALESCE(u.phone, ''), COALESCE(u.display_name, ''), COALESCE(u.account_type, 'personal'), COALESCE(u.status, 'active')
		FROM org_members m
		LEFT JOIN users u ON u.id = m.user_id`+where+`
		ORDER BY m.joined_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []domain.OrgMember{}
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(
			&m.ID, &m.OrgID, &m.UserID, &m.Status, &m.EmployeeNo, &m.Title, &m.JoinedAt, &m.UpdatedAt,
			&m.Email, &m.Phone, &m.DisplayName, &m.AccountType, &m.UserStatus,
		); err == nil {
			items = append(items, m)
		}
	}
	return items, total, nil
}

func (s *MySQLStore) DeleteOrgMember(orgID, userID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND user_id = ?`, orgID, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ? AND subject_type = 'user' AND subject_id = ?`, orgID, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE gm FROM org_group_members gm INNER JOIN org_groups g ON g.id = gm.group_id WHERE g.org_id = ? AND gm.user_id = ?`, orgID, userID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM org_members WHERE org_id = ? AND user_id = ?`, orgID, userID)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
