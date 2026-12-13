package mysql

import (
	"database/sql"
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
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM org_invitations WHERE org_id = ?`, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.OrgInvitation{}, 0, nil
	}
	offset := (page - 1) * pageSize
	rows, err := s.db.Query(`
		SELECT id, org_id, '', '', '',
		       email, inviter_user_id, role_id, department_id,
		       token, status, expires_at, accepted_at, created_at
		FROM org_invitations
		WHERE org_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, orgID, pageSize, offset)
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
		WHERE LOWER(i.email) = ? AND i.status = 'pending' AND i.expires_at > ?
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
		UPDATE org_invitations SET status = ?, accepted_at = ? WHERE id = ?
	`, status, nullableTime(acceptedAt), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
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
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids)+1)
	args = append(args, orgID)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	// #nosec G202 -- placeholders only contains "?" tokens
	query := "DELETE FROM org_invitations WHERE org_id = ? AND id IN (" + strings.Join(placeholders, ",") + ")"
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}
