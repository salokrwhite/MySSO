package install

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

func ensureUserNotificationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_notifications (
			id VARCHAR(64) PRIMARY KEY,
			user_id VARCHAR(64) NOT NULL,
			category VARCHAR(32) NOT NULL DEFAULT 'system',
			type VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL DEFAULT '',
			org_name VARCHAR(255) NOT NULL DEFAULT '',
			title VARCHAR(255) NOT NULL DEFAULT '',
			body TEXT NULL,
			payload_json TEXT NULL,
			read_at DATETIME NULL,
			deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			KEY idx_user_notif_inbox (user_id, deleted_at, created_at),
			KEY idx_user_notif_unread (user_id, deleted_at, read_at),
			KEY idx_user_notif_created_at (created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return err
	}
	return ensureIndex(db, "login_history", "idx_login_history_created_at", `ALTER TABLE login_history ADD INDEX idx_login_history_created_at (created_at)`)
}

func ensureClientAppAccessScopeColumn(db *sql.DB) error {
	exists, err := columnExists(db, "client_apps", "access_scope")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE client_apps ADD COLUMN access_scope VARCHAR(32) NOT NULL DEFAULT 'all_users' AFTER status`); err != nil {
		return err
	}
	// Preserve existing restricted-group behavior for legacy apps that already bound access control groups.
	_, err = db.Exec(`
		UPDATE client_apps
		SET access_scope = 'restricted_groups'
		WHERE access_scope = 'all_users'
		  AND id IN (SELECT DISTINCT app_id FROM app_group_bindings)
	`)
	return err
}

func migrateLegacyUserNotifications(db *sql.DB) error {
	hasLegacyStateCol, err := columnExists(db, "users", "notification_state_json")
	if err != nil {
		return err
	}
	if !hasLegacyStateCol {
		return nil
	}

	type legacyState struct {
		ReadIDs      []string `json:"read_ids"`
		DismissedIDs []string `json:"dismissed_ids"`
	}
	readByUser := make(map[string]map[string]struct{})
	dismissedByUser := make(map[string]map[string]struct{})

	stateRows, err := db.Query(`SELECT id, notification_state_json FROM users WHERE notification_state_json IS NOT NULL AND notification_state_json <> ''`)
	if err == nil {
		defer stateRows.Close()
		for stateRows.Next() {
			var uid string
			var raw sql.NullString
			if scanErr := stateRows.Scan(&uid, &raw); scanErr != nil || !raw.Valid {
				continue
			}
			var st legacyState
			if unmarshalErr := json.Unmarshal([]byte(raw.String), &st); unmarshalErr != nil {
				continue
			}
			if len(st.ReadIDs) > 0 {
				m := make(map[string]struct{}, len(st.ReadIDs))
				for _, id := range st.ReadIDs {
					m[id] = struct{}{}
				}
				readByUser[uid] = m
			}
			if len(st.DismissedIDs) > 0 {
				m := make(map[string]struct{}, len(st.DismissedIDs))
				for _, id := range st.DismissedIDs {
					m[id] = struct{}{}
				}
				dismissedByUser[uid] = m
			}
		}
	}

	auditRows, err := db.Query(`
		SELECT l.id, l.target_id, l.action, COALESCE(l.org_id, ''), COALESCE(o.name, ''), COALESCE(l.detail_json, ''), l.created_at
		FROM org_audit_logs l
		LEFT JOIN organizations o ON o.id = l.org_id
		WHERE l.action IN ('org.member.remove', 'org.member.suspend', 'org.member.enable')
		  AND l.deleted_at IS NULL
		ORDER BY l.created_at DESC
		LIMIT 2000
	`)
	if err == nil {
		defer auditRows.Close()
		now := time.Now().UTC()
		for auditRows.Next() {
			var auditID, targetUserID, action, orgID, orgName, metaRaw string
			var createdAt time.Time
			if scanErr := auditRows.Scan(&auditID, &targetUserID, &action, &orgID, &orgName, &metaRaw, &createdAt); scanErr != nil {
				continue
			}
			if strings.TrimSpace(targetUserID) == "" {
				continue
			}
			notifType := ""
			legacyKeyPrefix := ""
			switch action {
			case "org.member.remove":
				notifType = "org_member_removed"
				legacyKeyPrefix = "org-removed-"
			case "org.member.suspend":
				notifType = "org_member_suspended"
				legacyKeyPrefix = "org-suspended-"
			case "org.member.enable":
				notifType = "org_member_enabled"
				legacyKeyPrefix = "org-enabled-"
			default:
				continue
			}
			if strings.TrimSpace(orgName) == "" && strings.TrimSpace(metaRaw) != "" {
				var meta map[string]any
				if json.Unmarshal([]byte(metaRaw), &meta) == nil {
					if name, ok := meta["org_name"].(string); ok && strings.TrimSpace(name) != "" {
						orgName = strings.TrimSpace(name)
					}
				}
			}
			if strings.TrimSpace(orgName) == "" {
				orgName = orgID
			}
			legacyID := legacyKeyPrefix + auditID
			var readAt any
			var deletedAt any
			if _, ok := readByUser[targetUserID][legacyID]; ok {
				readAt = now
			}
			if _, ok := dismissedByUser[targetUserID][legacyID]; ok {
				readAt = now
				deletedAt = now
			}
			_, _ = db.Exec(`
				INSERT IGNORE INTO user_notifications (id, user_id, category, type, org_id, org_name, title, body, payload_json, read_at, deleted_at, created_at)
				VALUES (?, ?, 'org', ?, ?, ?, '', '', '', ?, ?, ?)
			`, "legacy-"+auditID, targetUserID, notifType, orgID, orgName, readAt, deletedAt, createdAt)
		}
	}

	_, err = db.Exec(`ALTER TABLE users DROP COLUMN notification_state_json`)
	return err
}
