package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) CreateOrgDepartment(dept domain.OrgDepartment) error {
	_, err := s.db.Exec(`
		INSERT INTO org_departments (id, org_id, parent_id, path, name, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, dept.ID, dept.OrgID, dept.ParentID, dept.Path, strings.TrimSpace(dept.Name), dept.SortOrder, dept.CreatedAt, dept.UpdatedAt)
	return err
}

func (s *MySQLStore) GetOrgDepartment(id string) (domain.OrgDepartment, error) {
	var d domain.OrgDepartment
	err := s.db.QueryRow(`
		SELECT id, org_id, parent_id, path, name, sort_order, created_at, updated_at
		FROM org_departments WHERE id = ?
	`, id).Scan(&d.ID, &d.OrgID, &d.ParentID, &d.Path, &d.Name, &d.SortOrder, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.OrgDepartment{}, ErrNotFound
		}
		return domain.OrgDepartment{}, err
	}
	return d, nil
}

func (s *MySQLStore) ListOrgDepartments(orgID string) ([]domain.OrgDepartment, error) {
	rows, err := s.db.Query(`
		SELECT id, org_id, parent_id, path, name, sort_order, created_at, updated_at
		FROM org_departments
		WHERE org_id = ?
		ORDER BY sort_order ASC, created_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgDepartment{}
	for rows.Next() {
		var d domain.OrgDepartment
		if err := rows.Scan(&d.ID, &d.OrgID, &d.ParentID, &d.Path, &d.Name, &d.SortOrder, &d.CreatedAt, &d.UpdatedAt); err == nil {
			items = append(items, d)
		}
	}
	return items, nil
}

func (s *MySQLStore) UpdateOrgDepartment(dept domain.OrgDepartment) error {
	_, err := s.db.Exec(`
		UPDATE org_departments SET parent_id = ?, path = ?, name = ?, sort_order = ?, updated_at = ?
		WHERE id = ? AND org_id = ?
	`, dept.ParentID, dept.Path, strings.TrimSpace(dept.Name), dept.SortOrder, dept.UpdatedAt, dept.ID, dept.OrgID)
	return err
}

func (s *MySQLStore) UpdateOrgDepartmentPaths(orgID, oldPrefix, newPrefix string) error {
	if strings.TrimSpace(oldPrefix) == "" {
		return nil
	}
	_, err := s.db.Exec(`
		UPDATE org_departments
		SET path = CONCAT(?, SUBSTRING(path, CHAR_LENGTH(?) + 1))
		WHERE org_id = ? AND (path = ? OR LEFT(path, CHAR_LENGTH(?) + 1) = CONCAT(?, '/'))
	`, newPrefix, oldPrefix, orgID, oldPrefix, oldPrefix, oldPrefix)
	return err
}

func (s *MySQLStore) MoveOrgDepartmentAtomic(dept domain.OrgDepartment, oldPrefix, newPrefix string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock organization departments to prevent concurrent cycle creation.
	lockRows, err := tx.Query(`SELECT id, parent_id, path FROM org_departments WHERE org_id = ? FOR UPDATE`, dept.OrgID)
	if err != nil {
		return err
	}
	deptMap := map[string]struct {
		parentID string
		path     string
	}{}
	for lockRows.Next() {
		var id, parentID, p string
		if scanErr := lockRows.Scan(&id, &parentID, &p); scanErr == nil {
			deptMap[id] = struct {
				parentID string
				path     string
			}{parentID: parentID, path: p}
		}
	}
	lockRows.Close()

	cur, exists := deptMap[dept.ID]
	if !exists {
		return ErrNotFound
	}
	if dept.ParentID != "" {
		parent, pExists := deptMap[dept.ParentID]
		if !pExists {
			return fmt.Errorf("parent department not found")
		}
		if cur.path != "" && (parent.path == cur.path || strings.HasPrefix(parent.path, cur.path+"/")) {
			return fmt.Errorf("cannot move department into its own descendant")
		}
	}

	if _, err := tx.Exec(`
		UPDATE org_departments SET parent_id = ?, path = ?, name = ?, sort_order = ?, updated_at = ?
		WHERE id = ? AND org_id = ?
	`, dept.ParentID, dept.Path, strings.TrimSpace(dept.Name), dept.SortOrder, dept.UpdatedAt, dept.ID, dept.OrgID); err != nil {
		return err
	}
	if oldPrefix != "" && oldPrefix != newPrefix {
		if _, err := tx.Exec(`
			UPDATE org_departments
			SET path = CONCAT(?, SUBSTRING(path, CHAR_LENGTH(?) + 1))
			WHERE org_id = ? AND id <> ? AND LEFT(path, CHAR_LENGTH(?) + 1) = CONCAT(?, '/')
		`, newPrefix, oldPrefix, dept.OrgID, dept.ID, oldPrefix, oldPrefix); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) DeleteOrgDepartment(orgID, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND department_id = ?`, orgID, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ? AND subject_type = 'department' AND subject_id = ?`, orgID, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE org_invitations SET department_id = '' WHERE org_id = ? AND department_id = ? AND status = 'pending'`, orgID, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM org_departments WHERE org_id = ? AND id = ?`, orgID, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *MySQLStore) ReplaceOrgMemberDepartments(orgID, userID string, departmentIDs []string, primaryDeptID string, createdAt time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND user_id = ?`, orgID, userID); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	for i, deptID := range departmentIDs {
		deptID = strings.TrimSpace(deptID)
		if deptID == "" {
			continue
		}
		if _, ok := seen[deptID]; ok {
			continue
		}
		seen[deptID] = struct{}{}
		isPrimary := deptID == primaryDeptID || (primaryDeptID == "" && i == 0)
		res, err := tx.Exec(`
			INSERT INTO org_member_departments (org_id, user_id, department_id, is_primary, created_at)
			SELECT ?, ?, d.id, ?, ?
			FROM org_departments d
			WHERE d.org_id = ? AND d.id = ?
		`, orgID, userID, isPrimary, createdAt, orgID, deptID)
		if err != nil {
			return err
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return fmt.Errorf("department does not belong to target organization")
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) ListOrgMemberDepartments(orgID, userID string) ([]domain.OrgMemberDepartment, error) {
	rows, err := s.db.Query(`
		SELECT id, org_id, user_id, department_id, is_primary, created_at
		FROM org_member_departments
		WHERE org_id = ? AND user_id = ?
		ORDER BY is_primary DESC, created_at ASC
	`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgMemberDepartment{}
	for rows.Next() {
		var item domain.OrgMemberDepartment
		if err := rows.Scan(&item.ID, &item.OrgID, &item.UserID, &item.DepartmentID, &item.IsPrimary, &item.CreatedAt); err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}
