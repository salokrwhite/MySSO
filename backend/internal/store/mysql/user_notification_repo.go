package mysql

import (
	"database/sql"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MySQLStore) CreateUserNotification(item domain.UserNotification) error {
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if strings.TrimSpace(item.Category) == "" {
		item.Category = "system"
	}
	_, err := s.db.Exec(`
		INSERT INTO user_notifications (id, user_id, category, type, org_id, org_name, title, body, payload_json, read_at, deleted_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.ID, item.UserID, item.Category, item.Type, item.OrgID, item.OrgName, item.Title, item.Body, item.Payload, nullableTime(item.ReadAt), nullableTime(item.DeletedAt), item.CreatedAt)
	return err
}

func (s *MySQLStore) ListUserNotifications(userID string, limit, offset int) ([]domain.UserNotification, int, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := s.db.QueryRow(`
		SELECT COUNT(*) FROM user_notifications
		WHERE user_id = ? AND deleted_at IS NULL
	`, userID).Scan(&total); err != nil {
		return nil, 0, 0, err
	}

	var unread int
	if err := s.db.QueryRow(`
		SELECT COUNT(*) FROM user_notifications
		WHERE user_id = ? AND deleted_at IS NULL AND read_at IS NULL
	`, userID).Scan(&unread); err != nil {
		return nil, 0, 0, err
	}

	rows, err := s.db.Query(`
		SELECT id, user_id, category, type, org_id, org_name, title, COALESCE(body, ''), COALESCE(payload_json, ''), read_at, deleted_at, created_at
		FROM user_notifications
		WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	items := make([]domain.UserNotification, 0)
	for rows.Next() {
		var item domain.UserNotification
		var readAt, deletedAt sql.NullTime
		if scanErr := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Category,
			&item.Type,
			&item.OrgID,
			&item.OrgName,
			&item.Title,
			&item.Body,
			&item.Payload,
			&readAt,
			&deletedAt,
			&item.CreatedAt,
		); scanErr != nil {
			return nil, 0, 0, scanErr
		}
		if readAt.Valid {
			t := readAt.Time.UTC()
			item.ReadAt = &t
		}
		if deletedAt.Valid {
			t := deletedAt.Time.UTC()
			item.DeletedAt = &t
		}
		items = append(items, item)
	}
	return items, total, unread, nil
}

func (s *MySQLStore) MarkUserNotificationsRead(userID string, ids []string) error {
	cleanIDs := make([]string, 0, len(ids))
	for _, raw := range ids {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			cleanIDs = append(cleanIDs, trimmed)
		}
	}
	if len(cleanIDs) == 0 {
		_, err := s.db.Exec(`
			UPDATE user_notifications
			SET read_at = UTC_TIMESTAMP()
			WHERE user_id = ? AND deleted_at IS NULL AND read_at IS NULL
		`, userID)
		return err
	}

	for _, chunk := range chunkStrings(cleanIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, userID)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholder list contains only fixed '?' tokens
		query := `
			UPDATE user_notifications
			SET read_at = UTC_TIMESTAMP()
			WHERE user_id = ? AND deleted_at IS NULL AND read_at IS NULL AND id IN (` + strings.Join(placeholders, ",") + `)
		`
		if _, err := s.db.Exec(query, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) SoftDeleteUserNotification(userID, id string) error {
	_, err := s.db.Exec(`
		UPDATE user_notifications
		SET read_at = COALESCE(read_at, UTC_TIMESTAMP()), deleted_at = UTC_TIMESTAMP()
		WHERE user_id = ? AND id = ? AND deleted_at IS NULL
	`, userID, id)
	return err
}

func (s *MySQLStore) SoftDeleteReadUserNotifications(userID string) (int64, error) {
	res, err := s.db.Exec(`
		UPDATE user_notifications
		SET deleted_at = UTC_TIMESTAMP()
		WHERE user_id = ? AND deleted_at IS NULL AND read_at IS NOT NULL
	`, userID)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}
