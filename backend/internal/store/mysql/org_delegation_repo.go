package mysql

import (
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) ListOrgResourceDelegations(orgID string, resourceType domain.OrgResourceType, resourceID string) ([]domain.OrgResourceDelegation, error) {
	rows, err := s.db.Query(`
		SELECT id, org_id, resource_type, resource_id, user_id, permission_level, COALESCE(created_by, ''), created_at, updated_at
		FROM org_resource_delegations
		WHERE org_id = ? AND resource_type = ? AND resource_id = ?
		ORDER BY created_at DESC
	`, strings.TrimSpace(orgID), string(resourceType), strings.TrimSpace(resourceID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.OrgResourceDelegation, 0)
	for rows.Next() {
		var item domain.OrgResourceDelegation
		var rType, permLevel string
		if scanErr := rows.Scan(&item.ID, &item.OrgID, &rType, &item.ResourceID, &item.UserID, &permLevel, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); scanErr != nil {
			return nil, scanErr
		}
		item.ResourceType = domain.OrgResourceType(rType)
		item.PermissionLevel = domain.OrgDelegationLevel(permLevel)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) ListUserOrgResourceDelegations(orgID, userID string) ([]domain.OrgResourceDelegation, error) {
	rows, err := s.db.Query(`
		SELECT id, org_id, resource_type, resource_id, user_id, permission_level, COALESCE(created_by, ''), created_at, updated_at
		FROM org_resource_delegations
		WHERE org_id = ? AND user_id = ?
	`, strings.TrimSpace(orgID), strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.OrgResourceDelegation, 0)
	for rows.Next() {
		var item domain.OrgResourceDelegation
		var rType, permLevel string
		if scanErr := rows.Scan(&item.ID, &item.OrgID, &rType, &item.ResourceID, &item.UserID, &permLevel, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); scanErr != nil {
			return nil, scanErr
		}
		item.ResourceType = domain.OrgResourceType(rType)
		item.PermissionLevel = domain.OrgDelegationLevel(permLevel)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) UpsertOrgResourceDelegation(item domain.OrgResourceDelegation) error {
	now := item.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	createdAt := item.CreatedAt
	if createdAt.IsZero() {
		createdAt = now
	}
	_, err := s.db.Exec(`
		INSERT INTO org_resource_delegations (id, org_id, resource_type, resource_id, user_id, permission_level, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			permission_level = VALUES(permission_level),
			updated_at = VALUES(updated_at)
	`,
		strings.TrimSpace(item.ID),
		strings.TrimSpace(item.OrgID),
		string(item.ResourceType),
		strings.TrimSpace(item.ResourceID),
		strings.TrimSpace(item.UserID),
		string(item.PermissionLevel),
		strings.TrimSpace(item.CreatedBy),
		createdAt,
		now,
	)
	return err
}

func (s *MySQLStore) DeleteOrgResourceDelegation(orgID string, resourceType domain.OrgResourceType, resourceID, userID string) error {
	_, err := s.db.Exec(`
		DELETE FROM org_resource_delegations
		WHERE org_id = ? AND resource_type = ? AND resource_id = ? AND user_id = ?
	`, strings.TrimSpace(orgID), string(resourceType), strings.TrimSpace(resourceID), strings.TrimSpace(userID))
	return err
}

func (s *MySQLStore) DeleteOrgResourceDelegationsByResource(orgID string, resourceType domain.OrgResourceType, resourceID string) error {
	_, err := s.db.Exec(`
		DELETE FROM org_resource_delegations
		WHERE org_id = ? AND resource_type = ? AND resource_id = ?
	`, strings.TrimSpace(orgID), string(resourceType), strings.TrimSpace(resourceID))
	return err
}

func (s *MySQLStore) DeleteOrgResourceDelegationsByUser(orgID, userID string) error {
	_, err := s.db.Exec(`
		DELETE FROM org_resource_delegations
		WHERE org_id = ? AND user_id = ?
	`, strings.TrimSpace(orgID), strings.TrimSpace(userID))
	return err
}
