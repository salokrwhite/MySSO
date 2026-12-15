package mysql

import (
	"database/sql"
	"fmt"
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

func mysqlAppUserKey(appID, userID string) []any {
	return []any{strings.TrimSpace(appID), strings.TrimSpace(userID)}
}

func (s *MySQLStore) ListDeveloperGroups(ownerUserID string) ([]domain.DeveloperGroup, error) {
	// #nosec G202 -- app/email/group SQL fragments are fixed predicates; all values are bound parameters.
	rows, err := s.db.Query(`
		SELECT id, owner_user_id, COALESCE(org_id, ''), name, description, created_at, updated_at
		FROM org_groups
		WHERE owner_user_id = ?
		ORDER BY name ASC, created_at ASC
	`, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperGroup, 0)
	for rows.Next() {
		var item domain.DeveloperGroup
		if err := rows.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.Name, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ListDeveloperGroupsByOrg(orgID string) ([]domain.DeveloperGroup, error) {
	rows, err := s.db.Query(`
		SELECT id, owner_user_id, COALESCE(org_id, ''), name, description, created_at, updated_at
		FROM org_groups
		WHERE org_id = ?
		ORDER BY name ASC, created_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperGroup, 0)
	for rows.Next() {
		var item domain.DeveloperGroup
		if err := rows.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.Name, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) GetDeveloperGroup(id string) (domain.DeveloperGroup, error) {
	var item domain.DeveloperGroup
	err := s.db.QueryRow(`
		SELECT id, owner_user_id, COALESCE(org_id, ''), name, description, created_at, updated_at
		FROM org_groups
		WHERE id = ?
	`, id).Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.Name, &item.Description, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.DeveloperGroup{}, ErrNotFound
		}
		return domain.DeveloperGroup{}, err
	}
	return item, nil
}

func (s *MySQLStore) CreateDeveloperGroup(group domain.DeveloperGroup) error {
	_, err := s.db.Exec(`
		INSERT INTO org_groups (id, owner_user_id, org_id, name, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, group.ID, group.OwnerUserID, group.OrgID, group.Name, group.Description, group.CreatedAt, group.UpdatedAt)
	return err
}

func (s *MySQLStore) UpdateDeveloperGroup(group domain.DeveloperGroup) error {
	_, err := s.db.Exec(`
		UPDATE org_groups
		SET name = ?, description = ?, updated_at = ?
		WHERE id = ?
	`, group.Name, group.Description, group.UpdatedAt, group.ID)
	return err
}

func (s *MySQLStore) DeleteDeveloperGroup(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := []struct {
		query string
		args  []any
	}{
		{query: `DELETE FROM org_group_members WHERE group_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_group_bindings WHERE group_id = ?`, args: []any{id}},
		{query: `DELETE FROM role_bindings WHERE subject_type = 'group' AND subject_id = ?`, args: []any{id}},
		{query: `DELETE FROM org_groups WHERE id = ?`, args: []any{id}},
	}
	for _, item := range queries {
		if _, err := tx.Exec(item.query, item.args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) ListDeveloperGroupMembers(groupID string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT user_id
		FROM org_group_members
		WHERE group_id = ?
		ORDER BY user_id ASC
	`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]string, 0)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		items = append(items, userID)
	}
	return items, nil
}

func (s *MySQLStore) AddDeveloperGroupMember(groupID, userID string) error {
	_, err := s.db.Exec(`
		INSERT IGNORE INTO org_group_members (group_id, user_id, created_at)
		VALUES (?, ?, UTC_TIMESTAMP())
	`, groupID, userID)
	return err
}

func (s *MySQLStore) RemoveDeveloperGroupMember(groupID, userID string) error {
	_, err := s.db.Exec(`DELETE FROM org_group_members WHERE group_id = ? AND user_id = ?`, groupID, userID)
	return err
}

func (s *MySQLStore) ListUserGroupsByOwner(ownerUserID, userID string) ([]domain.DeveloperGroup, error) {
	rows, err := s.db.Query(`
		SELECT g.id, g.owner_user_id, COALESCE(g.org_id, ''), g.name, g.description, g.created_at, g.updated_at
		FROM org_groups g
		INNER JOIN org_group_members m ON m.group_id = g.id
		WHERE g.owner_user_id = ? AND m.user_id = ?
		ORDER BY g.name ASC, g.created_at ASC
	`, ownerUserID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperGroup, 0)
	for rows.Next() {
		var item domain.DeveloperGroup
		if err := rows.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.Name, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ListUserGroupsByOrg(orgID, userID string) ([]domain.DeveloperGroup, error) {
	rows, err := s.db.Query(`
		SELECT g.id, g.owner_user_id, COALESCE(g.org_id, ''), g.name, g.description, g.created_at, g.updated_at
		FROM org_groups g
		INNER JOIN org_group_members m ON m.group_id = g.id
		WHERE g.org_id = ? AND m.user_id = ?
		ORDER BY g.name ASC, g.created_at ASC
	`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.DeveloperGroup, 0)
	for rows.Next() {
		var item domain.DeveloperGroup
		if err := rows.Scan(&item.ID, &item.OwnerUserID, &item.OrgID, &item.Name, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ListAppGroupBindings(appID string) ([]domain.AppGroupBinding, error) {
	rows, err := s.db.Query(`
		SELECT b.app_id, b.group_id, g.name, b.created_at
		FROM app_group_bindings b
		INNER JOIN client_apps a ON a.id = b.app_id
		INNER JOIN org_groups g ON g.id = b.group_id
		WHERE b.app_id = ? AND ((a.org_id <> '' AND g.org_id = a.org_id) OR (a.org_id = '' AND g.org_id = '' AND g.owner_user_id = a.owner_user_id))
		ORDER BY g.name ASC, b.created_at ASC
	`, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.AppGroupBinding, 0)
	for rows.Next() {
		var item domain.AppGroupBinding
		if err := rows.Scan(&item.AppID, &item.GroupID, &item.GroupName, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) ReplaceAppGroupBindings(appID string, groupIDs []string, createdAt time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM app_group_bindings WHERE app_id = ?`, appID); err != nil {
		return err
	}
	for _, groupID := range groupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" {
			continue
		}
		res, err := tx.Exec(`
			INSERT INTO app_group_bindings (app_id, group_id, created_at)
			SELECT a.id, g.id, ?
			FROM client_apps a
			INNER JOIN org_groups g ON g.id = ?
			WHERE a.id = ? AND ((a.org_id <> '' AND g.org_id = a.org_id) OR (a.org_id = '' AND g.org_id = '' AND g.owner_user_id = a.owner_user_id))
		`, createdAt, groupID, appID)
		if err != nil {
			return err
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return fmt.Errorf("group does not belong to target application scope")
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) ListAppIDsByGroup(groupID string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT app_id
		FROM app_group_bindings
		WHERE group_id = ?
		ORDER BY app_id ASC
	`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]string, 0)
	for rows.Next() {
		var appID string
		if err := rows.Scan(&appID); err != nil {
			return nil, err
		}
		items = append(items, appID)
	}
	return items, nil
}

func (s *MySQLStore) CountDeveloperGroupMembersByOwner(ownerUserID string) (map[string]int, error) {
	rows, err := s.db.Query(`
		SELECT g.id, COUNT(gm.user_id)
		FROM org_groups g
		LEFT JOIN org_group_members gm ON gm.group_id = g.id
		WHERE g.owner_user_id = ? AND g.org_id = ''
		GROUP BY g.id
	`, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]int)
	for rows.Next() {
		var gid string
		var cnt int
		if err := rows.Scan(&gid, &cnt); err != nil {
			return nil, err
		}
		out[gid] = cnt
	}
	return out, nil
}

func (s *MySQLStore) ListAppIDsByGroups(groupIDs []string) (map[string][]string, error) {
	out := make(map[string][]string)
	for _, chunk := range chunkStrings(groupIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, gid := range chunk {
			placeholders[i] = "?"
			args = append(args, gid)
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`
			SELECT group_id, app_id
			FROM app_group_bindings
			WHERE group_id IN (`+strings.Join(placeholders, ",")+`)
			ORDER BY app_id ASC
		`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var gid, aid string
			if err := rows.Scan(&gid, &aid); err != nil {
				_ = rows.Close()
				return nil, err
			}
			out[gid] = append(out[gid], aid)
		}
		_ = rows.Close()
	}
	return out, nil
}
