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

func (s *MySQLStore) GetRolesByIDs(ids []string) (map[string]domain.RBACRole, error) {
	out := make(map[string]domain.RBACRole, len(ids))
	for _, batch := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(batch)), ",")
		args := make([]any, 0, len(batch))
		for _, id := range batch {
			args = append(args, id)
		}
		// #nosec G202 -- placeholders are generated strictly from slice length.
		rows, err := s.db.Query(`
			SELECT id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at
			FROM roles
			WHERE id IN (`+placeholders+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var r domain.RBACRole
			var permsJSON sql.NullString
			if err := rows.Scan(&r.ID, &r.Scope, &r.OrgID, &r.Code, &r.Name, &r.Description, &r.IsBuiltin, &r.DataScope, &permsJSON, &r.CreatedAt, &r.UpdatedAt); err == nil {
				r.Permissions = unmarshalStringSliceJSON(permsJSON)
				out[r.ID] = r
			}
		}
		_ = rows.Close()
	}
	return out, nil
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

func verifyRemainingActiveProtectedRoleHoldersTx(tx *sql.Tx, roleID, roleCode, roleScope, orgID string) error {
	if roleScope == string(domain.RoleScopePlatform) && roleCode == domain.RoleCodePlatformSuperAdmin {
		var count int
		if err := tx.QueryRow(`
			SELECT COUNT(DISTINCT rb.subject_id)
			FROM role_bindings rb
			INNER JOIN users u ON u.id = rb.subject_id
			WHERE rb.role_id = ?
			  AND rb.subject_type = 'user'
			  AND u.status = 'active'
			  AND u.deletion_scheduled_at IS NULL
		`, roleID).Scan(&count); err != nil {
			return err
		}
		if count < 1 {
			return fmt.Errorf("cannot remove the last active platform super administrator")
		}
	}
	if roleScope == string(domain.RoleScopeOrg) && roleCode == domain.RoleCodeOrgOwner {
		var count int
		if err := tx.QueryRow(`
			SELECT COUNT(DISTINCT rb.subject_id)
			FROM role_bindings rb
			INNER JOIN org_members om ON om.org_id = rb.org_id AND om.user_id = rb.subject_id
			INNER JOIN users u ON u.id = rb.subject_id
			WHERE rb.role_id = ?
			  AND rb.org_id = ?
			  AND rb.subject_type = 'user'
			  AND om.status = 'active'
			  AND u.status = 'active'
		`, roleID, orgID).Scan(&count); err != nil {
			return err
		}
		if count < 1 {
			return fmt.Errorf("cannot remove the last active organization owner")
		}
	}
	return nil
}

func (s *MySQLStore) DeleteRoleBindingProtected(id string, guardLastActiveOwnerOrSuper bool) error {
	if !guardLastActiveOwnerOrSuper {
		return s.DeleteRoleBinding(id)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var roleID, roleCode, roleScope, orgID string
	if err := tx.QueryRow(`
		SELECT r.id, r.code, r.scope, r.org_id
		FROM role_bindings rb
		INNER JOIN roles r ON r.id = rb.role_id
		WHERE rb.id = ?
		FOR UPDATE
	`, id).Scan(&roleID, &roleCode, &roleScope, &orgID); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	if err := tx.QueryRow(`SELECT id FROM roles WHERE id = ? FOR UPDATE`, roleID).Scan(&roleID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM role_bindings WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	if err := verifyRemainingActiveProtectedRoleHoldersTx(tx, roleID, roleCode, roleScope, orgID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) ReplaceRoleBindingsBySubjectProtected(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, bindings []domain.RoleBinding, guardLastActiveOwnerOrSuper bool) error {
	if !guardLastActiveOwnerOrSuper {
		return s.ReplaceRoleBindingsBySubject(scope, orgID, subjectType, subjectID, bindings)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	type protectedRole struct {
		id    string
		code  string
		scope string
		orgID string
	}
	var toCheck []protectedRole
	rows, err := tx.Query(`
		SELECT r.id, r.code, r.scope, r.org_id
		FROM roles r
		WHERE r.scope = ? AND r.org_id = ? AND r.code IN (?, ?)
		ORDER BY r.id ASC
		FOR UPDATE
	`, scope, orgID, domain.RoleCodePlatformSuperAdmin, domain.RoleCodeOrgOwner)
	if err != nil {
		return err
	}
	for rows.Next() {
		var pr protectedRole
		if scanErr := rows.Scan(&pr.id, &pr.code, &pr.scope, &pr.orgID); scanErr == nil {
			toCheck = append(toCheck, pr)
		}
	}
	_ = rows.Close()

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
	for _, pr := range toCheck {
		if err := verifyRemainingActiveProtectedRoleHoldersTx(tx, pr.id, pr.code, pr.scope, pr.orgID); err != nil {
			return err
		}
	}
	return tx.Commit()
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

func (s *MySQLStore) ListRoleBindingsByOrgsAndUser(orgIDs []string, userID string) (map[string][]domain.RoleBinding, error) {
	out := make(map[string][]domain.RoleBinding)
	userID = strings.TrimSpace(userID)
	if len(orgIDs) == 0 || userID == "" {
		return out, nil
	}
	for _, batch := range chunkStrings(orgIDs, defaultSQLInBatchSize) {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(batch)), ",")
		args := make([]any, 0, len(batch)+1)
		args = append(args, userID)
		for _, oid := range batch {
			args = append(args, oid)
		}
		// #nosec G202 -- placeholders are generated strictly from slice length.
		rows, err := s.db.Query(`
			SELECT b.id, b.scope, b.org_id, b.subject_type, b.subject_id, b.role_id,
			       COALESCE(r.code, ''), COALESCE(r.name, ''), b.created_at
			FROM role_bindings b
			LEFT JOIN roles r ON r.id = b.role_id
			WHERE b.scope = 'org'
			  AND b.subject_type = 'user'
			  AND b.subject_id = ?
			  AND b.org_id IN (`+placeholders+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var b domain.RoleBinding
			if err := rows.Scan(&b.ID, &b.Scope, &b.OrgID, &b.SubjectType, &b.SubjectID, &b.RoleID, &b.RoleCode, &b.RoleName, &b.CreatedAt); err == nil {
				out[b.OrgID] = append(out[b.OrgID], b)
			}
		}
		_ = rows.Close()
	}
	return out, nil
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
