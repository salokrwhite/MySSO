package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func scanAPIResource(scanner interface{ Scan(dest ...any) error }) (domain.APIResource, error) {
	var item domain.APIResource
	var scopesJSON sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.OrgID,
		&item.Identifier,
		&item.Name,
		&item.Description,
		&scopesJSON,
		&item.Enabled,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.APIResource{}, ErrNotFound
		}
		return domain.APIResource{}, err
	}
	item.Scopes = unmarshalStringSliceJSON(scopesJSON)
	return item, nil
}

func (s *MySQLStore) ListAPIResourcesByOrg(orgID string) ([]domain.APIResource, error) {
	rows, err := s.db.Query(`
		SELECT id, COALESCE(org_id, ''), identifier, name, COALESCE(description, ''), scopes_json, enabled, created_at, updated_at
		FROM api_resources
		WHERE org_id = ?
		ORDER BY updated_at DESC, name ASC
	`, strings.TrimSpace(orgID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.APIResource, 0)
	for rows.Next() {
		item, scanErr := scanAPIResource(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) GetAPIResource(id string) (domain.APIResource, error) {
	row := s.db.QueryRow(`
		SELECT id, COALESCE(org_id, ''), identifier, name, COALESCE(description, ''), scopes_json, enabled, created_at, updated_at
		FROM api_resources
		WHERE id = ?
	`, strings.TrimSpace(id))
	return scanAPIResource(row)
}

func (s *MySQLStore) FindAPIResourceByIdentifier(identifier string) (domain.APIResource, error) {
	row := s.db.QueryRow(`
		SELECT id, COALESCE(org_id, ''), identifier, name, COALESCE(description, ''), scopes_json, enabled, created_at, updated_at
		FROM api_resources
		WHERE identifier = ?
	`, strings.TrimSpace(identifier))
	return scanAPIResource(row)
}

func (s *MySQLStore) UpsertAPIResource(res domain.APIResource) error {
	now := res.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	createdAt := res.CreatedAt
	if createdAt.IsZero() {
		createdAt = now
	}
	id := strings.TrimSpace(res.ID)
	orgID := strings.TrimSpace(res.OrgID)
	scopesJSON := marshalStringSliceJSON(res.Scopes)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var existingOrgID string
	qErr := tx.QueryRow(`SELECT COALESCE(org_id, '') FROM api_resources WHERE id = ? FOR UPDATE`, id).Scan(&existingOrgID)
	if qErr == nil {
		if existingOrgID != orgID {
			return fmt.Errorf("api resource does not belong to target scope")
		}
		if _, err := tx.Exec(`
			UPDATE api_resources
			SET identifier = ?, name = ?, description = ?, scopes_json = ?, enabled = ?, updated_at = ?
			WHERE id = ? AND org_id = ?
		`,
			strings.TrimSpace(res.Identifier),
			strings.TrimSpace(res.Name),
			strings.TrimSpace(res.Description),
			scopesJSON,
			res.Enabled,
			now,
			id,
			orgID,
		); err != nil {
			return err
		}
		return tx.Commit()
	} else if qErr != sql.ErrNoRows {
		return qErr
	}

	if _, err := tx.Exec(`
		INSERT INTO api_resources (id, org_id, identifier, name, description, scopes_json, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		id,
		orgID,
		strings.TrimSpace(res.Identifier),
		strings.TrimSpace(res.Name),
		strings.TrimSpace(res.Description),
		scopesJSON,
		res.Enabled,
		createdAt,
		now,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) DeleteAPIResourceByOrg(orgID, id string) error {
	res, err := s.db.Exec(`DELETE FROM api_resources WHERE org_id = ? AND id = ?`, strings.TrimSpace(orgID), strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}
