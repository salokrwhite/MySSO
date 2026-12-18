package install

import "database/sql"

// ensureUnifiedAuditLogs adds the unified audit/operation columns to audit_logs,
// ensures supporting indexes, and migrates legacy user_operation_logs rows into it.
func ensureUnifiedAuditLogs(db *sql.DB) error {
	if _, err := ensureTable(db, "audit_logs", `
		CREATE TABLE IF NOT EXISTS audit_logs (
			id VARCHAR(64) NOT NULL,
			category VARCHAR(32) NOT NULL DEFAULT 'audit',
			scope VARCHAR(32) NOT NULL DEFAULT 'platform',
			actor_id VARCHAR(64) NOT NULL,
			actor_role VARCHAR(32) NOT NULL,
			subject_user_id VARCHAR(64) NOT NULL DEFAULT '',
			action VARCHAR(128) NOT NULL,
			target_id VARCHAR(64) NOT NULL,
			detail_json JSON NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			KEY idx_audit_logs_created_at (created_at),
			KEY idx_audit_logs_category_created (category, created_at),
			KEY idx_audit_logs_subject_created (subject_user_id, created_at),
			KEY idx_audit_logs_action_created (action, created_at),
			KEY idx_audit_logs_target_created (target_id, created_at),
			KEY idx_audit_logs_actor_created (actor_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}

	columns := []struct {
		name  string
		query string
	}{
		{"category", `ALTER TABLE audit_logs ADD COLUMN category VARCHAR(32) NOT NULL DEFAULT 'audit' AFTER id`},
		{"scope", `ALTER TABLE audit_logs ADD COLUMN scope VARCHAR(32) NOT NULL DEFAULT 'platform' AFTER category`},
		{"subject_user_id", `ALTER TABLE audit_logs ADD COLUMN subject_user_id VARCHAR(64) NOT NULL DEFAULT '' AFTER actor_role`},
	}
	for _, col := range columns {
		if err := ensureColumn(db, "audit_logs", col.name, col.query); err != nil {
			return err
		}
	}

	indexes := []struct {
		name  string
		query string
	}{
		{"idx_audit_logs_category_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_category_created (category, created_at)`},
		{"idx_audit_logs_subject_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_subject_created (subject_user_id, created_at)`},
		{"idx_audit_logs_action_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_action_created (action, created_at)`},
	}
	for _, idx := range indexes {
		if err := ensureIndex(db, "audit_logs", idx.name, idx.query); err != nil {
			return err
		}
	}

	return migrateLegacyUserOperationLogs(db)
}

func migrateLegacyUserOperationLogs(db *sql.DB) error {
	hasLegacyTable, err := tableExists(db, "user_operation_logs")
	if err != nil || !hasLegacyTable {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Mark existing audit rows that were dual-written with the same event.
	if _, err := tx.Exec(`
		UPDATE audit_logs a
		INNER JOIN user_operation_logs u
			ON a.action = u.action
			AND a.created_at = u.created_at
			AND (a.actor_id = u.user_id OR a.target_id = u.user_id)
		SET a.subject_user_id = u.user_id,
			a.scope = 'user',
			a.detail_json = CASE
				WHEN a.detail_json IS NULL THEN u.detail_json
				WHEN u.detail_json IS NULL THEN a.detail_json
				ELSE JSON_MERGE_PATCH(a.detail_json, u.detail_json)
			END
		WHERE a.category = 'audit' AND a.subject_user_id = ''
	`); err != nil {
		return err
	}

	// Copy user-operation-only events that never existed in audit_logs.
	if _, err := tx.Exec(`
		INSERT IGNORE INTO audit_logs (
			id, category, scope, actor_id, actor_role, subject_user_id,
			action, target_id, detail_json, created_at
		)
		SELECT
			u.id, 'user_operation', 'user', u.user_id, 'user', u.user_id,
			u.action, u.target_id, u.detail_json, u.created_at
		FROM user_operation_logs u
		WHERE NOT EXISTS (
			SELECT 1
			FROM audit_logs a
			WHERE a.action = u.action
				AND a.created_at = u.created_at
				AND (a.actor_id = u.user_id OR a.target_id = u.user_id)
		)
	`); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// DDL commits implicitly, so drop the legacy table only after data migration succeeds.
	if _, err := db.Exec(`DROP TABLE IF EXISTS user_operation_logs`); err != nil {
		return err
	}
	return nil
}
