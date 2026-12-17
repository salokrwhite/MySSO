package install

import "database/sql"

func ensureUserNotificationsTable(db *sql.DB) error {
	if _, err := ensureTable(db, "user_notifications", `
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
	`); err != nil {
		return err
	}
	return ensureIndex(db, "login_history", "idx_login_history_created_at", `ALTER TABLE login_history ADD INDEX idx_login_history_created_at (created_at)`)
}

func ensureClientAppAccessScopeColumn(db *sql.DB) error {
	return ensureColumn(db, "client_apps", "access_scope", `ALTER TABLE client_apps ADD COLUMN access_scope VARCHAR(32) NOT NULL DEFAULT 'all_users' AFTER status`)
}
