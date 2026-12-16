package mysql

import (
	"database/sql"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) ListAppResources(appID string) ([]domain.AppResource, error) {
	rows, err := s.db.Query(`
		SELECT id, app_id, COALESCE(parent_id, ''), code, name, type, COALESCE(http_method, ''), COALESCE(path, ''),
		       sort_order, enabled, COALESCE(description, ''), COALESCE(meta_json, ''), created_at, updated_at
		FROM app_resources
		WHERE app_id = ?
		ORDER BY sort_order ASC, created_at ASC
	`, strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.AppResource{}
	for rows.Next() {
		var r domain.AppResource
		var resType string
		if err := rows.Scan(
			&r.ID, &r.AppID, &r.ParentID, &r.Code, &r.Name, &resType,
			&r.HTTPMethod, &r.Path, &r.SortOrder, &r.Enabled,
			&r.Description, &r.MetaJSON, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		r.Type = domain.AppResourceType(resType)
		items = append(items, r)
	}
	return items, rows.Err()
}

func (s *MySQLStore) GetAppResource(id string) (domain.AppResource, error) {
	var r domain.AppResource
	var resType string
	err := s.db.QueryRow(`
		SELECT id, app_id, COALESCE(parent_id, ''), code, name, type, COALESCE(http_method, ''), COALESCE(path, ''),
		       sort_order, enabled, COALESCE(description, ''), COALESCE(meta_json, ''), created_at, updated_at
		FROM app_resources
		WHERE id = ?
	`, strings.TrimSpace(id)).Scan(
		&r.ID, &r.AppID, &r.ParentID, &r.Code, &r.Name, &resType,
		&r.HTTPMethod, &r.Path, &r.SortOrder, &r.Enabled,
		&r.Description, &r.MetaJSON, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppResource{}, ErrNotFound
		}
		return domain.AppResource{}, err
	}
	r.Type = domain.AppResourceType(resType)
	return r, nil
}

func (s *MySQLStore) CreateAppResource(res domain.AppResource) error {
	_, err := s.db.Exec(`
		INSERT INTO app_resources (id, app_id, parent_id, code, name, type, http_method, path, sort_order, enabled, description, meta_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, res.ID, res.AppID, res.ParentID, res.Code, res.Name, string(res.Type), res.HTTPMethod, res.Path,
		res.SortOrder, res.Enabled, res.Description, res.MetaJSON, res.CreatedAt, res.UpdatedAt)
	return err
}

func (s *MySQLStore) UpdateAppResource(res domain.AppResource) error {
	_, err := s.db.Exec(`
		UPDATE app_resources
		SET parent_id = ?, code = ?, name = ?, type = ?, http_method = ?, path = ?, sort_order = ?, enabled = ?, description = ?, meta_json = ?, updated_at = ?
		WHERE id = ? AND app_id = ?
	`, res.ParentID, res.Code, res.Name, string(res.Type), res.HTTPMethod, res.Path,
		res.SortOrder, res.Enabled, res.Description, res.MetaJSON, res.UpdatedAt, res.ID, res.AppID)
	return err
}

func (s *MySQLStore) DeleteAppResource(appID, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM app_role_resources WHERE resource_id = ?`, strings.TrimSpace(id)); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM app_resources WHERE app_id = ? AND id = ?`, strings.TrimSpace(appID), strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *MySQLStore) ListAppRoles(appID string) ([]domain.AppRole, error) {
	rows, err := s.db.Query(`
		SELECT id, app_id, code, name, COALESCE(description, ''), enabled, created_at, updated_at
		FROM app_roles
		WHERE app_id = ?
		ORDER BY created_at ASC
	`, strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.AppRole{}
	for rows.Next() {
		var r domain.AppRole
		if err := rows.Scan(&r.ID, &r.AppID, &r.Code, &r.Name, &r.Description, &r.Enabled, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func (s *MySQLStore) GetAppRole(id string) (domain.AppRole, error) {
	var r domain.AppRole
	err := s.db.QueryRow(`
		SELECT id, app_id, code, name, COALESCE(description, ''), enabled, created_at, updated_at
		FROM app_roles
		WHERE id = ?
	`, strings.TrimSpace(id)).Scan(&r.ID, &r.AppID, &r.Code, &r.Name, &r.Description, &r.Enabled, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppRole{}, ErrNotFound
		}
		return domain.AppRole{}, err
	}
	return r, nil
}

func (s *MySQLStore) CreateAppRole(role domain.AppRole) error {
	_, err := s.db.Exec(`
		INSERT INTO app_roles (id, app_id, code, name, description, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, role.ID, role.AppID, role.Code, role.Name, role.Description, role.Enabled, role.CreatedAt, role.UpdatedAt)
	return err
}

func (s *MySQLStore) UpdateAppRole(role domain.AppRole) error {
	_, err := s.db.Exec(`
		UPDATE app_roles
		SET code = ?, name = ?, description = ?, enabled = ?, updated_at = ?
		WHERE id = ? AND app_id = ?
	`, role.Code, role.Name, role.Description, role.Enabled, role.UpdatedAt, role.ID, role.AppID)
	return err
}

func (s *MySQLStore) DeleteAppRole(appID, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	roleID := strings.TrimSpace(id)
	if _, err := tx.Exec(`DELETE FROM app_role_resources WHERE role_id = ?`, roleID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM app_role_bindings WHERE app_id = ? AND role_id = ?`, strings.TrimSpace(appID), roleID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM app_roles WHERE app_id = ? AND id = ?`, strings.TrimSpace(appID), roleID)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *MySQLStore) ListAppRoleResourceIDs(roleID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT resource_id FROM app_role_resources WHERE role_id = ?`, strings.TrimSpace(roleID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var rid string
		if err := rows.Scan(&rid); err != nil {
			return nil, err
		}
		ids = append(ids, rid)
	}
	return ids, rows.Err()
}

func (s *MySQLStore) ListAppRoleResourceMapByApp(appID string) (map[string][]string, error) {
	rows, err := s.db.Query(`
		SELECT arr.role_id, arr.resource_id
		FROM app_role_resources arr
		INNER JOIN app_roles ar ON ar.id = arr.role_id
		WHERE ar.app_id = ?
	`, strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string][]string{}
	for rows.Next() {
		var roleID, resID string
		if err := rows.Scan(&roleID, &resID); err != nil {
			return nil, err
		}
		out[roleID] = append(out[roleID], resID)
	}
	return out, rows.Err()
}

func (s *MySQLStore) ReplaceAppRoleResources(roleID string, resourceIDs []string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rid := strings.TrimSpace(roleID)
	if _, err := tx.Exec(`DELETE FROM app_role_resources WHERE role_id = ?`, rid); err != nil {
		return err
	}
	for _, resID := range resourceIDs {
		trimmed := strings.TrimSpace(resID)
		if trimmed == "" {
			continue
		}
		if _, err := tx.Exec(`
			INSERT IGNORE INTO app_role_resources (role_id, resource_id, created_at)
			VALUES (?, ?, ?)
		`, rid, trimmed, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) ListAppRoleBindings(appID string) ([]domain.AppRoleBinding, error) {
	rows, err := s.db.Query(`
		SELECT id, app_id, role_id, subject_type, subject_id, include_sub_departments, COALESCE(created_by, ''), created_at
		FROM app_role_bindings
		WHERE app_id = ?
		ORDER BY created_at DESC
	`, strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.AppRoleBinding{}
	for rows.Next() {
		var b domain.AppRoleBinding
		var st string
		if err := rows.Scan(&b.ID, &b.AppID, &b.RoleID, &st, &b.SubjectID, &b.IncludeSubDepartments, &b.CreatedBy, &b.CreatedAt); err != nil {
			return nil, err
		}
		b.SubjectType = domain.AppRoleSubjectType(st)
		items = append(items, b)
	}
	return items, rows.Err()
}

func (s *MySQLStore) CreateAppRoleBinding(binding domain.AppRoleBinding) error {
	_, err := s.db.Exec(`
		INSERT INTO app_role_bindings (id, app_id, role_id, subject_type, subject_id, include_sub_departments, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			include_sub_departments = VALUES(include_sub_departments)
	`, binding.ID, binding.AppID, binding.RoleID, string(binding.SubjectType), binding.SubjectID,
		binding.IncludeSubDepartments, binding.CreatedBy, binding.CreatedAt)
	return err
}

func (s *MySQLStore) DeleteAppRoleBinding(appID, bindingID string) error {
	res, err := s.db.Exec(`DELETE FROM app_role_bindings WHERE app_id = ? AND id = ?`, strings.TrimSpace(appID), strings.TrimSpace(bindingID))
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) DeleteAppRoleBindingsBySubject(subjectType domain.AppRoleSubjectType, subjectID string) error {
	_, err := s.db.Exec(`DELETE FROM app_role_bindings WHERE subject_type = ? AND subject_id = ?`, string(subjectType), strings.TrimSpace(subjectID))
	return err
}
