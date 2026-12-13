package mysql

import (
	"database/sql"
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
	_, err := s.db.Exec(`
		UPDATE org_departments
		SET path = CONCAT(?, SUBSTRING(path, CHAR_LENGTH(?) + 1))
		WHERE org_id = ? AND (path = ? OR path LIKE CONCAT(?, '/%'))
	`, newPrefix, oldPrefix, orgID, oldPrefix, oldPrefix)
	return err
}

func (s *MySQLStore) DeleteOrgDepartment(orgID, id string) error {
	_, _ = s.db.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND department_id = ?`, orgID, id)
	_, _ = s.db.Exec(`DELETE FROM role_bindings WHERE scope = 'org' AND org_id = ? AND subject_type = 'department' AND subject_id = ?`, orgID, id)
	res, err := s.db.Exec(`DELETE FROM org_departments WHERE org_id = ? AND id = ?`, orgID, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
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
		if _, err := tx.Exec(`
			INSERT INTO org_member_departments (org_id, user_id, department_id, is_primary, created_at)
			VALUES (?, ?, ?, ?, ?)
		`, orgID, userID, deptID, isPrimary, createdAt); err != nil {
			return err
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
