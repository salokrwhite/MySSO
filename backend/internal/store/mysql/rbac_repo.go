package mysql

import (
	"database/sql"
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) CreateRole(role domain.RBACRole) error {
	if role.DataScope == "" {
		role.DataScope = domain.RoleDataScopeAll
	}
	if _, err := s.db.Exec(`
		INSERT INTO roles (id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, role.ID, role.Scope, role.OrgID, strings.TrimSpace(role.Code), strings.TrimSpace(role.Name), role.Description, role.IsBuiltin, role.DataScope, marshalStringSliceJSON(role.Permissions), role.CreatedAt, role.UpdatedAt); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("role code already exists")
		}
		return err
	}
	return nil
}

func (s *MySQLStore) GetRole(id string) (domain.RBACRole, error) {
	var r domain.RBACRole
	var permsJSON sql.NullString
	err := s.db.QueryRow(`
		SELECT id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at
		FROM roles WHERE id = ?
	`, id).Scan(&r.ID, &r.Scope, &r.OrgID, &r.Code, &r.Name, &r.Description, &r.IsBuiltin, &r.DataScope, &permsJSON, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.RBACRole{}, ErrNotFound
		}
		return domain.RBACRole{}, err
	}
	r.Permissions = unmarshalStringSliceJSON(permsJSON)
	return r, nil
}

func (s *MySQLStore) FindRoleByCode(scope domain.RoleScope, orgID, code string) (domain.RBACRole, error) {
	var r domain.RBACRole
	var permsJSON sql.NullString
	err := s.db.QueryRow(`
		SELECT id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at
		FROM roles WHERE scope = ? AND org_id = ? AND code = ?
	`, scope, orgID, strings.TrimSpace(code)).Scan(&r.ID, &r.Scope, &r.OrgID, &r.Code, &r.Name, &r.Description, &r.IsBuiltin, &r.DataScope, &permsJSON, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.RBACRole{}, ErrNotFound
		}
		return domain.RBACRole{}, err
	}
	r.Permissions = unmarshalStringSliceJSON(permsJSON)
	return r, nil
}

func (s *MySQLStore) ListRoles(scope domain.RoleScope, orgID string) ([]domain.RBACRole, error) {
	rows, err := s.db.Query(`
		SELECT id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at
		FROM roles
		WHERE scope = ? AND org_id = ?
		ORDER BY is_builtin DESC, created_at ASC
	`, scope, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.RBACRole{}
	for rows.Next() {
		var r domain.RBACRole
		var permsJSON sql.NullString
		if err := rows.Scan(&r.ID, &r.Scope, &r.OrgID, &r.Code, &r.Name, &r.Description, &r.IsBuiltin, &r.DataScope, &permsJSON, &r.CreatedAt, &r.UpdatedAt); err == nil {
			r.Permissions = unmarshalStringSliceJSON(permsJSON)
			items = append(items, r)
		}
	}
	return items, nil
}

func (s *MySQLStore) UpdateRole(role domain.RBACRole) error {
	if role.DataScope == "" {
		role.DataScope = domain.RoleDataScopeAll
	}
	_, err := s.db.Exec(`
		UPDATE roles SET name = ?, description = ?, data_scope = ?, permissions_json = ?, updated_at = ?
		WHERE id = ? AND scope = ? AND org_id = ?
	`, strings.TrimSpace(role.Name), role.Description, role.DataScope, marshalStringSliceJSON(role.Permissions), role.UpdatedAt, role.ID, role.Scope, role.OrgID)
	return err
}

func (s *MySQLStore) DeleteRole(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM role_bindings WHERE role_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE org_invitations SET role_id = '' WHERE role_id = ? AND status = 'pending'`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM roles WHERE id = ? AND is_builtin = 0`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *MySQLStore) CreateRoleBinding(binding domain.RoleBinding) error {
	_, err := s.db.Exec(`
		INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, binding.ID, binding.Scope, binding.OrgID, binding.SubjectType, binding.SubjectID, binding.RoleID, binding.CreatedAt)
	return err
}

func (s *MySQLStore) DeleteRoleBinding(id string) error {
	res, err := s.db.Exec(`DELETE FROM role_bindings WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) DeleteRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string) error {
	_, err := s.db.Exec(`
		DELETE FROM role_bindings
		WHERE scope = ? AND org_id = ? AND subject_type = ? AND subject_id = ?
	`, scope, orgID, subjectType, subjectID)
	return err
}

func (s *MySQLStore) ReplaceRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, bindings []domain.RoleBinding) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		DELETE FROM role_bindings
		WHERE scope = ? AND org_id = ? AND subject_type = ? AND subject_id = ?
	`, scope, orgID, subjectType, subjectID); err != nil {
		return err
	}
	for _, binding := range bindings {
		if _, err := tx.Exec(`
			INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, binding.ID, scope, orgID, subjectType, subjectID, binding.RoleID, binding.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) ListRoleBindings(scope domain.RoleScope, orgID string) ([]domain.RoleBinding, error) {
	rows, err := s.db.Query(`
		SELECT b.id, b.scope, b.org_id, b.subject_type, b.subject_id, b.role_id,
		       COALESCE(r.code, ''), COALESCE(r.name, ''), b.created_at
		FROM role_bindings b
		LEFT JOIN roles r ON r.id = b.role_id
		WHERE b.scope = ? AND b.org_id = ?
		ORDER BY b.created_at DESC
	`, scope, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.RoleBinding{}
	for rows.Next() {
		var b domain.RoleBinding
		if err := rows.Scan(&b.ID, &b.Scope, &b.OrgID, &b.SubjectType, &b.SubjectID, &b.RoleID, &b.RoleCode, &b.RoleName, &b.CreatedAt); err == nil {
			items = append(items, b)
		}
	}
	return items, nil
}

func (s *MySQLStore) ListRoleBindingsBySubjects(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectIDs []string) ([]domain.RoleBinding, error) {
	chunks := chunkStrings(subjectIDs, defaultSQLInBatchSize)
	if len(chunks) == 0 {
		return []domain.RoleBinding{}, nil
	}
	items := []domain.RoleBinding{}
	for _, batch := range chunks {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(batch)), ",")
		args := make([]any, 0, 3+len(batch))
		args = append(args, scope, orgID, subjectType)
		for _, id := range batch {
			args = append(args, id)
		}
		// #nosec G202 -- placeholders are generated strictly from slice length; values are bound parameters.
		rows, err := s.db.Query(`
			SELECT b.id, b.scope, b.org_id, b.subject_type, b.subject_id, b.role_id,
			       COALESCE(r.code, ''), COALESCE(r.name, ''), b.created_at
			FROM role_bindings b
			LEFT JOIN roles r ON r.id = b.role_id
			WHERE b.scope = ? AND b.org_id = ? AND b.subject_type = ? AND b.subject_id IN (`+placeholders+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var b domain.RoleBinding
			if err := rows.Scan(&b.ID, &b.Scope, &b.OrgID, &b.SubjectType, &b.SubjectID, &b.RoleID, &b.RoleCode, &b.RoleName, &b.CreatedAt); err == nil {
				items = append(items, b)
			}
		}
		rows.Close()
	}
	return items, nil
}

func (s *MySQLStore) ListRoleBindingsByRole(roleID string) ([]domain.RoleBinding, error) {
	rows, err := s.db.Query(`
		SELECT b.id, b.scope, b.org_id, b.subject_type, b.subject_id, b.role_id,
		       COALESCE(r.code, ''), COALESCE(r.name, ''), b.created_at
		FROM role_bindings b
		LEFT JOIN roles r ON r.id = b.role_id
		WHERE b.role_id = ?
		ORDER BY b.created_at DESC
	`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.RoleBinding{}
	for rows.Next() {
		var b domain.RoleBinding
		if err := rows.Scan(&b.ID, &b.Scope, &b.OrgID, &b.SubjectType, &b.SubjectID, &b.RoleID, &b.RoleCode, &b.RoleName, &b.CreatedAt); err == nil {
			items = append(items, b)
		}
	}
	return items, nil
}
