package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) CreateOrgInvitation(inv domain.OrgInvitation) error {
	if inv.Status == "" {
		inv.Status = domain.OrgInvitationPending
	}
	_, err := s.db.Exec(`
		INSERT INTO org_invitations (id, org_id, email, inviter_user_id, role_id, department_id, token, status, expires_at, accepted_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, inv.ID, inv.OrgID, strings.ToLower(strings.TrimSpace(inv.Email)), inv.InviterUserID, inv.RoleID, inv.DepartmentID, inv.Token, inv.Status, inv.ExpiresAt, nullableTime(inv.AcceptedAt), inv.CreatedAt)
	return err
}

func scanOrgInvitation(row interface{ Scan(dest ...any) error }) (domain.OrgInvitation, error) {
	var inv domain.OrgInvitation
	var acceptedAt sql.NullTime
	if err := row.Scan(
		&inv.ID, &inv.OrgID, &inv.OrgName, &inv.OrgSlug, &inv.OrgLogoURL,
		&inv.Email, &inv.InviterUserID, &inv.RoleID, &inv.DepartmentID,
		&inv.Token, &inv.Status, &inv.ExpiresAt, &acceptedAt, &inv.CreatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.OrgInvitation{}, ErrNotFound
		}
		return domain.OrgInvitation{}, err
	}
	if acceptedAt.Valid {
		t := acceptedAt.Time
		inv.AcceptedAt = &t
	}
	return inv, nil
}

func (s *MySQLStore) GetOrgInvitationByID(id string) (domain.OrgInvitation, error) {
	return scanOrgInvitation(s.db.QueryRow(`
		SELECT i.id, i.org_id, COALESCE(o.name, ''), COALESCE(o.slug, ''), COALESCE(o.logo_url, ''),
		       i.email, i.inviter_user_id, i.role_id, i.department_id,
		       i.token, i.status, i.expires_at, i.accepted_at, i.created_at
		FROM org_invitations i
		LEFT JOIN organizations o ON o.id = i.org_id
		WHERE i.id = ?
	`, strings.TrimSpace(id)))
}

func (s *MySQLStore) GetOrgInvitationByToken(token string) (domain.OrgInvitation, error) {
	return scanOrgInvitation(s.db.QueryRow(`
		SELECT i.id, i.org_id, COALESCE(o.name, ''), COALESCE(o.slug, ''), COALESCE(o.logo_url, ''),
		       i.email, i.inviter_user_id, i.role_id, i.department_id,
		       i.token, i.status, i.expires_at, i.accepted_at, i.created_at
		FROM org_invitations i
		LEFT JOIN organizations o ON o.id = i.org_id
		WHERE i.token = ?
	`, token))
}

func (s *MySQLStore) ListOrgInvitationsByOrg(orgID string) ([]domain.OrgInvitation, error) {
	rows, err := s.db.Query(`
		SELECT i.id, i.org_id, COALESCE(o.name, ''), COALESCE(o.slug, ''), COALESCE(o.logo_url, ''),
		       i.email, i.inviter_user_id, i.role_id, i.department_id,
		       i.token, i.status, i.expires_at, i.accepted_at, i.created_at
		FROM org_invitations i
		LEFT JOIN organizations o ON o.id = i.org_id
		WHERE i.org_id = ?
		ORDER BY i.created_at DESC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgInvitation{}
	for rows.Next() {
		item, err := scanOrgInvitation(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) ListOrgInvitationsByOrgPaged(orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	return s.ListOrgInvitationsByOrgScopedPaged(orgID, nil, page, pageSize)
}

func (s *MySQLStore) ListOrgInvitationsByOrgScopedPaged(orgID string, allowedDeptIDs []string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	where := "WHERE org_id = ?"
	args := []any{orgID}
	if allowedDeptIDs != nil {
		if len(allowedDeptIDs) == 0 {
			return []domain.OrgInvitation{}, 0, nil
		}
		placeholders := make([]string, len(allowedDeptIDs))
		for i, did := range allowedDeptIDs {
			placeholders[i] = "?"
			args = append(args, did)
		}
		where += " AND department_id IN (" + strings.Join(placeholders, ",") + ")"
	}
	var total int
	// #nosec G202 -- where is built strictly from fixed parameterized predicates.
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM org_invitations `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.OrgInvitation{}, 0, nil
	}
	offset := (page - 1) * pageSize
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	// #nosec G202 -- where is built strictly from fixed parameterized predicates.
	rows, err := s.db.Query(`
		SELECT id, org_id, '', '', '',
		       email, inviter_user_id, role_id, department_id,
		       token, status, expires_at, accepted_at, created_at
		FROM org_invitations
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.OrgInvitation, 0, pageSize)
	for rows.Next() {
		item, scanErr := scanOrgInvitation(rows)
		if scanErr == nil {
			items = append(items, item)
		}
	}
	return items, total, nil
}

func (s *MySQLStore) ListPendingOrgInvitationsByEmail(email string) ([]domain.OrgInvitation, error) {
	rows, err := s.db.Query(`
		SELECT i.id, i.org_id, COALESCE(o.name, ''), COALESCE(o.slug, ''), COALESCE(o.logo_url, ''),
		       i.email, i.inviter_user_id, i.role_id, i.department_id,
		       i.token, i.status, i.expires_at, i.accepted_at, i.created_at
		FROM org_invitations i
		INNER JOIN organizations o ON o.id = i.org_id AND o.status = 'active'
		WHERE i.email = ? AND i.status = 'pending' AND i.expires_at > ?
		ORDER BY i.created_at DESC
	`, strings.ToLower(strings.TrimSpace(email)), time.Now().UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgInvitation{}
	for rows.Next() {
		item, err := scanOrgInvitation(rows)
		if err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) UpdateOrgInvitationStatus(id string, status domain.OrgInvitationStatus, acceptedAt *time.Time) error {
	res, err := s.db.Exec(`
		UPDATE org_invitations SET status = ?, accepted_at = ? WHERE id = ? AND status = 'pending'
	`, status, nullableTime(acceptedAt), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) RevokePendingOrgInvitationsByOrg(orgID string) error {
	_, err := s.db.Exec(`
		UPDATE org_invitations SET status = 'revoked' WHERE org_id = ? AND status = 'pending'
	`, strings.TrimSpace(orgID))
	return err
}

func (s *MySQLStore) RevokePendingOrgInvitationsByEmail(orgID, email string) error {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if strings.TrimSpace(orgID) == "" || normalizedEmail == "" {
		return nil
	}
	_, err := s.db.Exec(`
		UPDATE org_invitations SET status = 'revoked'
		WHERE org_id = ? AND email = ? AND status = 'pending'
	`, strings.TrimSpace(orgID), normalizedEmail)
	return err
}

func (s *MySQLStore) AcceptOrgInvitationAtomic(invID, orgID, expectedEmail string, member domain.OrgMember, roleBinding *domain.RoleBinding, departmentID string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	orgID = strings.TrimSpace(orgID)
	normalizedEmail := strings.ToLower(strings.TrimSpace(expectedEmail))

	var orgStatus string
	var orgDeletionScheduled sql.NullTime
	if err := tx.QueryRow(`SELECT status, deletion_scheduled_at FROM organizations WHERE id = ? FOR UPDATE`, orgID).Scan(&orgStatus, &orgDeletionScheduled); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	if orgStatus != string(domain.OrgStatusActive) || orgDeletionScheduled.Valid {
		return fmt.Errorf("organization is not active")
	}

	var existingMemberStatus string
	if err := tx.QueryRow(`SELECT status FROM org_members WHERE org_id = ? AND user_id = ? FOR UPDATE`, orgID, member.UserID).Scan(&existingMemberStatus); err == nil {
		return fmt.Errorf("user is already a member of this organization")
	} else if err != sql.ErrNoRows {
		return err
	}

	res, err := tx.Exec(`
		UPDATE org_invitations
		SET status = 'accepted', accepted_at = ?
		WHERE id = ? AND org_id = ? AND email = ? AND status = 'pending' AND expires_at > ?
	`, now, strings.TrimSpace(invID), orgID, normalizedEmail, now)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected != 1 {
		return ErrNotFound
	}

	_, _ = tx.Exec(`
		UPDATE org_invitations
		SET status = 'revoked'
		WHERE org_id = ? AND email = ? AND status = 'pending' AND id <> ?
	`, orgID, normalizedEmail, strings.TrimSpace(invID))

	if member.Status == "" {
		member.Status = domain.OrgMemberActive
	}
	if _, err := tx.Exec(`
		INSERT INTO org_members (id, org_id, user_id, status, employee_no, title, joined_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, member.ID, member.OrgID, member.UserID, member.Status, member.EmployeeNo, member.Title, member.JoinedAt, member.UpdatedAt); err != nil {
		return err
	}

	if roleBinding != nil && strings.TrimSpace(roleBinding.RoleID) != "" {
		if _, err := tx.Exec(`
			INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
			SELECT ?, 'org', ?, 'user', ?, r.id, ?
			FROM roles r
			WHERE r.id = ? AND r.scope = 'org' AND r.org_id = ?
		`, roleBinding.ID, orgID, member.UserID, now, roleBinding.RoleID, orgID); err != nil {
			return err
		}
	}

	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		if _, err := tx.Exec(`DELETE FROM org_member_departments WHERE org_id = ? AND user_id = ?`, orgID, member.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT INTO org_member_departments (org_id, user_id, department_id, is_primary, created_at)
			SELECT ?, ?, d.id, 1, ?
			FROM org_departments d
			WHERE d.org_id = ? AND d.id = ?
		`, orgID, member.UserID, now, orgID, deptID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) DeleteOrgInvitation(orgID, id string) error {
	res, err := s.db.Exec(`
		DELETE FROM org_invitations WHERE org_id = ? AND id = ?
	`, orgID, id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) BatchDeleteOrgInvitations(orgID string, ids []string) (int64, error) {
	chunks := chunkStrings(ids, defaultSQLInBatchSize)
	if len(chunks) == 0 {
		return 0, nil
	}
	var totalDeleted int64
	for _, batch := range chunks {
		placeholders := make([]string, len(batch))
		args := make([]any, 0, len(batch)+1)
		args = append(args, orgID)
		for i, id := range batch {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G202 -- placeholders only contains "?" tokens
		query := "DELETE FROM org_invitations WHERE org_id = ? AND id IN (" + strings.Join(placeholders, ",") + ")"
		res, err := s.db.Exec(query, args...)
		if err != nil {
			return totalDeleted, err
		}
		affected, _ := res.RowsAffected()
		totalDeleted += affected
	}
	return totalDeleted, nil
}
