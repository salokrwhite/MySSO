package mysql

import (
	"fmt"
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

const orgGroupSQLBatchSize = 500

func (s *MySQLStore) CountDeveloperGroupMembersByOrg(orgID string) (map[string]domain.OrgGroupStats, error) {
	rows, err := s.db.Query(`
		SELECT
			g.id,
			COUNT(om.user_id) AS member_count,
			COALESCE(SUM(CASE WHEN u.account_type = 'managed' THEN 1 ELSE 0 END), 0) AS managed_count,
			COALESCE(SUM(CASE WHEN u.account_type <> 'managed' THEN 1 ELSE 0 END), 0) AS personal_count
		FROM org_groups g
		LEFT JOIN org_group_members gm ON gm.group_id = g.id
		LEFT JOIN org_members om ON om.org_id = g.org_id AND om.user_id = gm.user_id
		LEFT JOIN users u ON u.id = om.user_id
		WHERE g.org_id = ?
		GROUP BY g.id
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]domain.OrgGroupStats)
	for rows.Next() {
		var st domain.OrgGroupStats
		if err := rows.Scan(&st.GroupID, &st.MemberCount, &st.ManagedCount, &st.PersonalCount); err != nil {
			return nil, err
		}
		out[st.GroupID] = st
	}
	return out, nil
}

func (s *MySQLStore) ListOrgGroupMembersPage(orgID, groupID string, filter domain.OrgGroupMemberFilter) ([]domain.OrgGroupMemberItem, int, domain.OrgGroupMemberSummary, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}

	scopeWhere := ""
	var scopeArgs []any
	if len(filter.AllowedDepartmentIDs) > 0 || strings.TrimSpace(filter.IncludeSelfUserID) != "" {
		scopeClauses := make([]string, 0, 2)
		if selfUID := strings.TrimSpace(filter.IncludeSelfUserID); selfUID != "" {
			scopeClauses = append(scopeClauses, "om.user_id = ?")
			scopeArgs = append(scopeArgs, selfUID)
		}
		if len(filter.AllowedDepartmentIDs) > 0 {
			placeholders := make([]string, len(filter.AllowedDepartmentIDs))
			for i, did := range filter.AllowedDepartmentIDs {
				placeholders[i] = "?"
				scopeArgs = append(scopeArgs, did)
			}
			scopeClauses = append(scopeClauses, `EXISTS (
				SELECT 1 FROM org_member_departments md
				WHERE md.org_id = om.org_id AND md.user_id = om.user_id
				  AND md.department_id IN (`+strings.Join(placeholders, ",")+`)
			)`)
		}
		if len(scopeClauses) == 0 {
			scopeWhere = "1 = 0"
		} else {
			scopeWhere = "(" + strings.Join(scopeClauses, " OR ") + ")"
		}
	}

	var summary domain.OrgGroupMemberSummary
	summarySQL := `
		SELECT
			COUNT(om.user_id),
			COALESCE(SUM(CASE WHEN u.account_type = 'managed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN u.account_type <> 'managed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN om.status = 'suspended' THEN 1 ELSE 0 END), 0)
		FROM org_group_members gm
		INNER JOIN org_members om ON om.org_id = ? AND om.user_id = gm.user_id
		INNER JOIN users u ON u.id = om.user_id
		WHERE gm.group_id = ?`
	summaryArgs := []any{orgID, groupID}
	if scopeWhere != "" {
		summarySQL += " AND " + scopeWhere
		summaryArgs = append(summaryArgs, scopeArgs...)
	}
	// #nosec G202 -- scopeWhere only contains fixed parameterized predicates.
	if err := s.db.QueryRow(summarySQL, summaryArgs...).Scan(&summary.Total, &summary.ManagedCount, &summary.PersonalCount, &summary.SuspendedCount); err != nil {
		return nil, 0, domain.OrgGroupMemberSummary{}, err
	}

	where := []string{"gm.group_id = ?", "om.org_id = ?"}
	args := []any{groupID, orgID}
	if scopeWhere != "" {
		where = append(where, scopeWhere)
		args = append(args, scopeArgs...)
	}

	hasExtraFilter := false
	if kw := strings.TrimSpace(filter.Keyword); kw != "" {
		hasExtraFilter = true
		like := "%" + escapeLikePattern(strings.ToLower(kw)) + "%"
		where = append(where, `(u.email LIKE ? ESCAPE '\\' OR u.display_name LIKE ? ESCAPE '\\' OR om.employee_no LIKE ? ESCAPE '\\')`)
		args = append(args, like, like, like)
	}
	if acct := strings.TrimSpace(filter.AccountType); acct == string(domain.AccountTypeManaged) || acct == string(domain.AccountTypePersonal) {
		hasExtraFilter = true
		where = append(where, "u.account_type = ?")
		args = append(args, acct)
	}
	if st := strings.TrimSpace(filter.Status); st == string(domain.OrgMemberActive) || st == string(domain.OrgMemberSuspended) {
		hasExtraFilter = true
		where = append(where, "om.status = ?")
		args = append(args, st)
	}
	if deptID := strings.TrimSpace(filter.DepartmentID); deptID != "" {
		hasExtraFilter = true
		var deptPath string
		if err := s.db.QueryRow(`SELECT path FROM org_departments WHERE id = ? AND org_id = ? LIMIT 1`, deptID, orgID).Scan(&deptPath); err == nil && strings.TrimSpace(deptPath) != "" {
			where = append(where, `EXISTS (
				SELECT 1 FROM org_member_departments md
				INNER JOIN org_departments d ON d.id = md.department_id AND d.org_id = om.org_id
				WHERE md.org_id = om.org_id AND md.user_id = om.user_id
				AND (d.id = ? OR d.path LIKE ? ESCAPE '\\')
			)`)
			args = append(args, deptID, escapeLikePattern(deptPath)+"/%")
		} else {
			where = append(where, `1 = 0`)
		}
	}

	whereSQL := strings.Join(where, " AND ")

	filteredTotal := summary.Total
	if hasExtraFilter {
		// #nosec G202 -- whereSQL only contains fixed parameterized predicates.
		countQuery := `
			SELECT COUNT(*)
			FROM org_group_members gm
			INNER JOIN org_members om ON om.org_id = ? AND om.user_id = gm.user_id
			INNER JOIN users u ON u.id = om.user_id
			WHERE ` + whereSQL
		countArgs := append([]any{orgID}, args...)
		if err := s.db.QueryRow(countQuery, countArgs...).Scan(&filteredTotal); err != nil {
			return nil, 0, domain.OrgGroupMemberSummary{}, err
		}
	}

	// #nosec G202 -- whereSQL only contains fixed parameterized predicates.
	listQuery := `
		SELECT
			om.user_id, u.email, COALESCE(u.phone, ''), COALESCE(u.display_name, ''),
			COALESCE(u.account_type, 'personal'), om.status, COALESCE(om.employee_no, ''),
			COALESCE(om.title, ''), gm.created_at
		FROM org_group_members gm
		INNER JOIN org_members om ON om.org_id = ? AND om.user_id = gm.user_id
		INNER JOIN users u ON u.id = om.user_id
		WHERE ` + whereSQL + `
		ORDER BY gm.created_at DESC, gm.user_id ASC
		LIMIT ? OFFSET ?
	`
	listArgs := append([]any{orgID}, args...)
	listArgs = append(listArgs, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, domain.OrgGroupMemberSummary{}, err
	}
	defer rows.Close()

	items := make([]domain.OrgGroupMemberItem, 0)
	for rows.Next() {
		var item domain.OrgGroupMemberItem
		var acctType, status string
		if err := rows.Scan(
			&item.UserID,
			&item.Email,
			&item.Phone,
			&item.DisplayName,
			&acctType,
			&status,
			&item.EmployeeNo,
			&item.Title,
			&item.AddedAt,
		); err != nil {
			return nil, 0, domain.OrgGroupMemberSummary{}, err
		}
		item.AccountType = domain.AccountType(acctType)
		item.Status = domain.OrgMemberStatus(status)
		item.DepartmentIDs = []string{}
		items = append(items, item)
	}
	return items, filteredTotal, summary, nil
}

func (s *MySQLStore) BatchAddDeveloperGroupMembers(groupID string, userIDs []string, createdAt time.Time) (int, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	totalAdded := 0
	for start := 0; start < len(userIDs); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(userIDs) {
			end = len(userIDs)
		}
		chunk := userIDs[start:end]
		placeholders := make([]string, 0, len(chunk))
		args := make([]any, 0, len(chunk)*3)
		for _, uid := range chunk {
			placeholders = append(placeholders, "(?, ?, ?)")
			args = append(args, groupID, uid, createdAt)
		}
		// #nosec G202 -- placeholders only contain fixed "(?, ?, ?)" tuples.
		query := fmt.Sprintf(
			`INSERT IGNORE INTO org_group_members (group_id, user_id, created_at) VALUES %s`,
			strings.Join(placeholders, ","),
		)
		res, err := tx.Exec(query, args...)
		if err != nil {
			return 0, err
		}
		affected, _ := res.RowsAffected()
		totalAdded += int(affected)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalAdded, nil
}

func (s *MySQLStore) BatchRemoveDeveloperGroupMembers(groupID string, userIDs []string) (int, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	totalRemoved := 0
	for start := 0; start < len(userIDs); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(userIDs) {
			end = len(userIDs)
		}
		chunk := userIDs[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, groupID)
		for i, uid := range chunk {
			placeholders[i] = "?"
			args = append(args, uid)
		}
		// #nosec G202 -- placeholders only contain "?" markers.
		query := fmt.Sprintf(
			`DELETE FROM org_group_members WHERE group_id = ? AND user_id IN (%s)`,
			strings.Join(placeholders, ","),
		)
		res, err := tx.Exec(query, args...)
		if err != nil {
			return 0, err
		}
		affected, _ := res.RowsAffected()
		totalRemoved += int(affected)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalRemoved, nil
}

func (s *MySQLStore) RemoveSuspendedOrgGroupMembers(orgID, groupID string) (int, error) {
	ids, err := s.RemoveSuspendedOrgGroupMembersWithIDs(orgID, groupID)
	return len(ids), err
}

func (s *MySQLStore) RemoveSuspendedOrgGroupMembersWithIDs(orgID, groupID string) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.Query(`
		SELECT gm.user_id
		FROM org_group_members gm
		INNER JOIN org_members om ON om.org_id = ? AND om.user_id = gm.user_id
		WHERE gm.group_id = ? AND om.status = 'suspended'
		FOR UPDATE
	`, orgID, groupID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var uid string
		if scanErr := rows.Scan(&uid); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		ids = append(ids, uid)
	}
	_ = rows.Close()
	if len(ids) == 0 {
		return []string{}, nil
	}
	if _, err := tx.Exec(`
		DELETE gm FROM org_group_members gm
		INNER JOIN org_members om ON om.org_id = ? AND om.user_id = gm.user_id
		WHERE gm.group_id = ? AND om.status = 'suspended'
	`, orgID, groupID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *MySQLStore) ListUserGroupIDsByOrgUsers(orgID string, userIDs []string) (map[string][]string, error) {
	out := make(map[string][]string)
	if len(userIDs) == 0 {
		return out, nil
	}
	for start := 0; start < len(userIDs); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(userIDs) {
			end = len(userIDs)
		}
		chunk := userIDs[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, orgID)
		for i, uid := range chunk {
			placeholders[i] = "?"
			args = append(args, uid)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`
			SELECT gm.user_id, gm.group_id
			FROM org_group_members gm
			INNER JOIN org_groups g ON g.id = gm.group_id
			WHERE g.org_id = ? AND gm.user_id IN (`+strings.Join(placeholders, ",")+`)
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var uid, gid string
			if scanErr := rows.Scan(&uid, &gid); scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			out[uid] = append(out[uid], gid)
		}
		_ = rows.Close()
	}
	return out, nil
}

func (s *MySQLStore) ListExistingGroupMemberIDs(groupID string, userIDs []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(userIDs) == 0 {
		return result, nil
	}
	for start := 0; start < len(userIDs); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(userIDs) {
			end = len(userIDs)
		}
		chunk := userIDs[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, groupID)
		for i, uid := range chunk {
			placeholders[i] = "?"
			args = append(args, uid)
		}
		// #nosec G202 -- placeholders only contain "?" markers.
		query := fmt.Sprintf(
			`SELECT user_id FROM org_group_members WHERE group_id = ? AND user_id IN (%s)`,
			strings.Join(placeholders, ","),
		)
		rows, err := s.db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var uid string
			if err := rows.Scan(&uid); err != nil {
				_ = rows.Close()
				return nil, err
			}
			result[uid] = true
		}
		_ = rows.Close()
	}
	return result, nil
}

func (s *MySQLStore) FilterOrgMemberUserIDs(orgID string, userIDs []string) ([]string, error) {
	if len(userIDs) == 0 {
		return []string{}, nil
	}
	valid := make([]string, 0, len(userIDs))
	for start := 0; start < len(userIDs); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(userIDs) {
			end = len(userIDs)
		}
		chunk := userIDs[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, orgID)
		for i, uid := range chunk {
			placeholders[i] = "?"
			args = append(args, uid)
		}
		// #nosec G202 -- placeholders only contain "?" markers.
		query := fmt.Sprintf(
			`SELECT user_id FROM org_members WHERE org_id = ? AND user_id IN (%s)`,
			strings.Join(placeholders, ","),
		)
		rows, err := s.db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var uid string
			if err := rows.Scan(&uid); err != nil {
				_ = rows.Close()
				return nil, err
			}
			valid = append(valid, uid)
		}
		_ = rows.Close()
	}
	return valid, nil
}

func (s *MySQLStore) ListOrgMemberUserIDsByDepartment(orgID, departmentID string, includeSub bool) ([]string, error) {
	var (
		query string
		args  []any
	)
	if includeSub {
		var deptPath string
		if err := s.db.QueryRow(`SELECT path FROM org_departments WHERE id = ? AND org_id = ? LIMIT 1`, departmentID, orgID).Scan(&deptPath); err != nil || strings.TrimSpace(deptPath) == "" {
			return []string{}, nil
		}
		query = `
			SELECT DISTINCT md.user_id
			FROM org_member_departments md
			INNER JOIN org_departments d ON d.id = md.department_id AND d.org_id = md.org_id
			INNER JOIN org_members om ON om.org_id = md.org_id AND om.user_id = md.user_id
			WHERE md.org_id = ?
			  AND (d.id = ? OR d.path LIKE ? ESCAPE '\\')
		`
		args = []any{orgID, departmentID, escapeLikePattern(deptPath) + "/%"}
	} else {
		query = `
			SELECT DISTINCT md.user_id
			FROM org_member_departments md
			INNER JOIN org_members om ON om.org_id = md.org_id AND om.user_id = md.user_id
			WHERE md.org_id = ? AND md.department_id = ?
		`
		args = []any{orgID, departmentID}
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		ids = append(ids, uid)
	}
	return ids, nil
}

func (s *MySQLStore) FindOrgMembersByIdentifiers(orgID string, identifiers []string) ([]domain.OrgMember, error) {
	if len(identifiers) == 0 {
		return []domain.OrgMember{}, nil
	}
	seen := make(map[string]struct{})
	out := make([]domain.OrgMember, 0)
	for start := 0; start < len(identifiers); start += orgGroupSQLBatchSize {
		end := start + orgGroupSQLBatchSize
		if end > len(identifiers) {
			end = len(identifiers)
		}
		chunk := identifiers[start:end]
		emailPH := make([]string, len(chunk))
		empPH := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)*2+2)
		args = append(args, orgID)
		for i, idf := range chunk {
			emailPH[i] = "?"
			args = append(args, strings.ToLower(idf))
		}
		args = append(args, orgID)
		for i, idf := range chunk {
			empPH[i] = "?"
			args = append(args, strings.ToLower(idf))
		}
		// #nosec G202 -- placeholders only contain "?" markers; UNION lets each branch use its own index.
		query := fmt.Sprintf(`
			SELECT
				om.id, om.org_id, om.user_id, om.status, COALESCE(om.employee_no, ''),
				COALESCE(om.title, ''), om.joined_at, om.updated_at,
				u.email, COALESCE(u.phone, ''), COALESCE(u.display_name, ''),
				COALESCE(u.account_type, 'personal'), COALESCE(u.status, 'active')
			FROM users u
			INNER JOIN org_members om ON om.user_id = u.id
			WHERE om.org_id = ? AND u.email IN (%s)
			UNION
			SELECT
				om.id, om.org_id, om.user_id, om.status, COALESCE(om.employee_no, ''),
				COALESCE(om.title, ''), om.joined_at, om.updated_at,
				u.email, COALESCE(u.phone, ''), COALESCE(u.display_name, ''),
				COALESCE(u.account_type, 'personal'), COALESCE(u.status, 'active')
			FROM org_members om
			INNER JOIN users u ON u.id = om.user_id
			WHERE om.org_id = ? AND om.employee_no <> '' AND om.employee_no IN (%s)
		`, strings.Join(emailPH, ","), strings.Join(empPH, ","))
		rows, err := s.db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var m domain.OrgMember
			var status, acctType, userStatus string
			if err := rows.Scan(
				&m.ID, &m.OrgID, &m.UserID, &status, &m.EmployeeNo,
				&m.Title, &m.JoinedAt, &m.UpdatedAt,
				&m.Email, &m.Phone, &m.DisplayName,
				&acctType, &userStatus,
			); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if _, dup := seen[m.UserID]; dup {
				continue
			}
			seen[m.UserID] = struct{}{}
			m.Status = domain.OrgMemberStatus(status)
			m.AccountType = domain.AccountType(acctType)
			m.UserStatus = domain.UserStatus(userStatus)
			out = append(out, m)
		}
		_ = rows.Close()
	}
	return out, nil
}
