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
		whereParts = append(whereParts, "(LOWER(name) LIKE ? OR LOWER(slug) LIKE ?)")
		args = append(args, "%"+kw+"%", "%"+kw+"%")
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
		// Organization gateway policies & gateway config
		{`DELETE FROM gateway_policies WHERE org_id = ?`, []any{id}},
		{`DELETE FROM system_settings WHERE setting_key IN (?, ?)`, []any{"org_gateway_default_deny:" + id, "org_gateway_shared_secret:" + id}},
		// Departments, invitations, members
		{`DELETE FROM org_member_departments WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_departments WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_invitations WHERE org_id = ?`, []any{id}},
		{`DELETE FROM org_members WHERE org_id = ?`, []any{id}},
		// Organization RBAC roles & bindings
		{`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ?`, []any{id}},
		{`DELETE FROM roles WHERE scope = 'org' AND org_id = ?`, []any{id}},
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

func (s *MySQLStore) ListOrgMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	whereParts := []string{"m.org_id = ?"}
	args := []any{orgID}
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		whereParts = append(whereParts, "(LOWER(u.email) LIKE ? OR LOWER(u.display_name) LIKE ? OR LOWER(m.employee_no) LIKE ?)")
		args = append(args, "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
	}
	if st := strings.TrimSpace(statusFilter); st != "" && st != "all" {
		whereParts = append(whereParts, "m.status = ?")
		args = append(args, st)
	}
	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		whereParts = append(whereParts, `EXISTS (
			SELECT 1 FROM org_member_departments md
			INNER JOIN org_departments d ON d.id = md.department_id
			WHERE md.org_id = m.org_id AND md.user_id = m.user_id
			  AND (d.id = ? OR d.path LIKE CONCAT((SELECT path FROM org_departments WHERE id = ? LIMIT 1), '/%'))
		)`)
		args = append(args, deptID, deptID)
	}
	where := " WHERE " + strings.Join(whereParts, " AND ")

	var total int
	// #nosec G202 -- filter SQL is built from fixed fragments; values are bound parameters.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM org_members m LEFT JOIN users u ON u.id = m.user_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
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

func (s *MySQLStore) ListOrgMembersByUser(userID string) ([]domain.OrgMember, error) {
	rows, err := s.db.Query(`
		SELECT id, org_id, user_id, status, employee_no, title, joined_at, updated_at
		FROM org_members
		WHERE user_id = ?
		ORDER BY joined_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgMember{}
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(&m.ID, &m.OrgID, &m.UserID, &m.Status, &m.EmployeeNo, &m.Title, &m.JoinedAt, &m.UpdatedAt); err == nil {
			items = append(items, m)
		}
	}
	return items, nil
}

func (s *MySQLStore) DeleteOrgMember(orgID, userID string) error {
	_, _ = s.db.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND user_id = ?`, orgID, userID)
	_, _ = s.db.Exec(`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ? AND subject_type = 'user' AND subject_id = ?`, orgID, userID)
	_, _ = s.db.Exec(`DELETE gm FROM org_group_members gm INNER JOIN org_groups g ON g.id = gm.group_id WHERE g.org_id = ? AND gm.user_id = ?`, orgID, userID)
	res, err := s.db.Exec(`DELETE FROM org_members WHERE org_id = ? AND user_id = ?`, orgID, userID)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}
