package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

const maxOrgDepartmentDepth = 16

func orgDepartmentDepth(path string) int {
	trimmed := strings.Trim(strings.TrimSpace(path), "/")
	if trimmed == "" {
		return 0
	}
	return strings.Count(trimmed, "/") + 1
}

func (s *MySQLStore) CreateOrgDepartment(dept domain.OrgDepartment) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	actualPath := "/" + strings.TrimSpace(dept.ID)
	if parentID := strings.TrimSpace(dept.ParentID); parentID != "" {
		var parentPath string
		if err := tx.QueryRow(`SELECT path FROM org_departments WHERE org_id = ? AND id = ? FOR UPDATE`, dept.OrgID, parentID).Scan(&parentPath); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("parent department not found")
			}
			return err
		}
		actualPath = parentPath + "/" + strings.TrimSpace(dept.ID)
	}
	if orgDepartmentDepth(actualPath) > maxOrgDepartmentDepth {
		return fmt.Errorf("department hierarchy cannot exceed %d levels", maxOrgDepartmentDepth)
	}

	if _, err := tx.Exec(`
		INSERT INTO org_departments (id, org_id, parent_id, path, name, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, dept.ID, dept.OrgID, strings.TrimSpace(dept.ParentID), actualPath, strings.TrimSpace(dept.Name), dept.SortOrder, dept.CreatedAt, dept.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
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
	likePrefix := escapeLikePattern(oldPrefix) + "/%"
	_, err := s.db.Exec(`
		UPDATE org_departments
		SET path = CONCAT(?, SUBSTRING(path, CHAR_LENGTH(?) + 1))
		WHERE org_id = ? AND (path = ? OR path LIKE ? ESCAPE '\\')
	`, newPrefix, oldPrefix, orgID, oldPrefix, likePrefix)
	return err
}

func (s *MySQLStore) MoveOrgDepartmentAtomic(dept domain.OrgDepartment, _, _ string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock organization departments to prevent concurrent cycle creation and recompute paths from locked state.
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
	actualOldPrefix := cur.path
	if actualOldPrefix == "" {
		actualOldPrefix = "/" + dept.ID
	}
	parentID := strings.TrimSpace(dept.ParentID)
	actualNewPrefix := "/" + dept.ID
	if parentID != "" {
		if parentID == dept.ID {
			return fmt.Errorf("department cannot be its own parent")
		}
		parent, pExists := deptMap[parentID]
		if !pExists {
			return fmt.Errorf("parent department not found")
		}
		if parent.path == actualOldPrefix || strings.HasPrefix(parent.path, actualOldPrefix+"/") {
			return fmt.Errorf("cannot move department into its own descendant")
		}
		actualNewPrefix = parent.path + "/" + dept.ID
	}
	if orgDepartmentDepth(actualNewPrefix) > maxOrgDepartmentDepth {
		return fmt.Errorf("department hierarchy cannot exceed %d levels", maxOrgDepartmentDepth)
	}
	if actualOldPrefix != actualNewPrefix {
		for id, node := range deptMap {
			if id != dept.ID && strings.HasPrefix(node.path, actualOldPrefix+"/") {
				candidatePath := actualNewPrefix + strings.TrimPrefix(node.path, actualOldPrefix)
				if orgDepartmentDepth(candidatePath) > maxOrgDepartmentDepth {
					return fmt.Errorf("department hierarchy cannot exceed %d levels", maxOrgDepartmentDepth)
				}
			}
		}
	}

	if _, err := tx.Exec(`
		UPDATE org_departments SET parent_id = ?, path = ?, name = ?, sort_order = ?, updated_at = ?
		WHERE id = ? AND org_id = ?
	`, parentID, actualNewPrefix, strings.TrimSpace(dept.Name), dept.SortOrder, dept.UpdatedAt, dept.ID, dept.OrgID); err != nil {
		return err
	}
	if actualOldPrefix != "" && actualOldPrefix != actualNewPrefix {
		likePrefix := escapeLikePattern(actualOldPrefix) + "/%"
		if _, err := tx.Exec(`
			UPDATE org_departments
			SET path = CONCAT(?, SUBSTRING(path, CHAR_LENGTH(?) + 1))
			WHERE org_id = ? AND id <> ? AND path LIKE ? ESCAPE '\\'
		`, actualNewPrefix, actualOldPrefix, dept.OrgID, dept.ID, likePrefix); err != nil {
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

	var childCount int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM org_departments WHERE org_id = ? AND parent_id = ? FOR UPDATE`, orgID, id).Scan(&childCount); err != nil {
		return err
	}
	if childCount > 0 {
		return fmt.Errorf("cannot delete department that still has child departments")
	}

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

func (s *MySQLStore) ListOrgMemberDepartmentsByUsers(orgID string, userIDs []string) (map[string][]string, error) {
	out := make(map[string][]string)
	if len(userIDs) == 0 {
		return out, nil
	}
	for _, chunk := range chunkStrings(userIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, orgID)
		for i, uid := range chunk {
			placeholders[i] = "?"
			args = append(args, uid)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`
			SELECT user_id, department_id
			FROM org_member_departments
			WHERE org_id = ? AND user_id IN (`+strings.Join(placeholders, ",")+`)
			ORDER BY is_primary DESC, created_at ASC
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var uid, did string
			if scanErr := rows.Scan(&uid, &did); scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			out[uid] = append(out[uid], did)
		}
		_ = rows.Close()
	}
	return out, nil
}
