package install

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func hasMigrationMarker(db *sql.DB, key string) bool {
	var val string
	err := db.QueryRow(`SELECT setting_value FROM system_settings WHERE setting_key = ? LIMIT 1`, key).Scan(&val)
	return err == nil && strings.EqualFold(strings.TrimSpace(val), "true")
}

func setMigrationMarker(db *sql.DB, key string) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'system_settings'
	`).Scan(&count); err != nil || count == 0 {
		return err
	}
	_, err := db.Exec(`
		INSERT INTO system_settings (setting_key, setting_value, updated_at)
		VALUES (?, 'true', ?)
		ON DUPLICATE KEY UPDATE setting_value = 'true', updated_at = VALUES(updated_at)
	`, key, time.Now().UTC())
	return err
}

// ensureHighScaleIndexesAndTables adds all missing high-scale composite indexes, daily quota table,
// risk summary table, refresh token OIDC metadata columns, and user org-creation status index.
func ensureHighScaleIndexesAndTables(db *sql.DB) error {
	// 1. Atomic daily verification code quota table (replaces session-level GET_LOCK).
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS verification_daily_quotas (
			channel VARCHAR(16) NOT NULL,
			target VARCHAR(191) NOT NULL,
			day_date CHAR(10) NOT NULL,
			send_count INT NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (channel, target, day_date),
			KEY idx_verification_daily_quotas_day (day_date)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}

	// 2. Pre-aggregated user risk summary table for 1M+ user scale.
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_risk_summaries (
			user_id VARCHAR(64) NOT NULL,
			event_count INT NOT NULL DEFAULT 0,
			login_success_count INT NOT NULL DEFAULT 0,
			failed_login_count INT NOT NULL DEFAULT 0,
			blocked_count INT NOT NULL DEFAULT 0,
			step_up_count INT NOT NULL DEFAULT 0,
			captcha_count INT NOT NULL DEFAULT 0,
			max_risk_score INT NOT NULL DEFAULT 0,
			last_risk_score INT NOT NULL DEFAULT 0,
			last_risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
			last_event_type VARCHAR(64) NOT NULL DEFAULT '',
			last_action_taken VARCHAR(32) NOT NULL DEFAULT '',
			last_ip VARCHAR(64) NOT NULL DEFAULT '',
			last_ip_country VARCHAR(64) NOT NULL DEFAULT '',
			last_ip_region VARCHAR(128) NOT NULL DEFAULT '',
			last_ip_city VARCHAR(128) NOT NULL DEFAULT '',
			last_client_type VARCHAR(32) NOT NULL DEFAULT '',
			last_event_at DATETIME NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (user_id),
			KEY idx_user_risk_summaries_score (max_risk_score, last_event_at),
			KEY idx_user_risk_summaries_level_score (last_risk_level, max_risk_score)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	for _, col := range []struct {
		name  string
		query string
	}{
		{"login_success_count", `ALTER TABLE user_risk_summaries ADD COLUMN login_success_count INT NOT NULL DEFAULT 0 AFTER event_count`},
		{"step_up_count", `ALTER TABLE user_risk_summaries ADD COLUMN step_up_count INT NOT NULL DEFAULT 0 AFTER blocked_count`},
		{"captcha_count", `ALTER TABLE user_risk_summaries ADD COLUMN captcha_count INT NOT NULL DEFAULT 0 AFTER step_up_count`},
		{"last_event_type", `ALTER TABLE user_risk_summaries ADD COLUMN last_event_type VARCHAR(64) NOT NULL DEFAULT '' AFTER last_risk_level`},
		{"last_ip_region", `ALTER TABLE user_risk_summaries ADD COLUMN last_ip_region VARCHAR(128) NOT NULL DEFAULT '' AFTER last_ip_country`},
		{"last_client_type", `ALTER TABLE user_risk_summaries ADD COLUMN last_client_type VARCHAR(32) NOT NULL DEFAULT '' AFTER last_ip_city`},
	} {
		if err := ensureColumn(db, "user_risk_summaries", col.name, col.query); err != nil {
			return err
		}
	}

	// 3. Refresh token auth_time & acr preservation columns (OIDC Core 1.0 §12.2).
	if err := ensureColumn(db, "refresh_tokens", "auth_time", `ALTER TABLE refresh_tokens ADD COLUMN auth_time DATETIME NULL AFTER scopes`); err != nil {
		return err
	}
	if err := ensureColumn(db, "refresh_tokens", "acr", `ALTER TABLE refresh_tokens ADD COLUMN acr VARCHAR(255) NOT NULL DEFAULT '' AFTER auth_time`); err != nil {
		return err
	}

	// 4. User avatar, personal announcement, and indexed org_creation_status columns on users.
	if err := ensureColumn(db, "users", "avatar_url", `ALTER TABLE users ADD COLUMN avatar_url VARCHAR(512) NOT NULL DEFAULT '' AFTER display_name`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "announcement_enabled", `ALTER TABLE users ADD COLUMN announcement_enabled TINYINT(1) NOT NULL DEFAULT 0 AFTER security_policy_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "announcement_content", `ALTER TABLE users ADD COLUMN announcement_content TEXT NULL AFTER announcement_enabled`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "org_creation_status", `ALTER TABLE users ADD COLUMN org_creation_status VARCHAR(32) NOT NULL DEFAULT '' AFTER can_create_org`); err != nil {
		return err
	}

	// 5. All 13-table composite & lookup indexes for 1M+ users / 50k+ org members / 100M+ logs / 5k QPS.
	indexes := []struct {
		table string
		index string
		query string
	}{
		// refresh_tokens
		{"refresh_tokens", "idx_refresh_tokens_user_client_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_user_client_revoked (user_id, client_id, revoked)`},
		{"refresh_tokens", "idx_refresh_tokens_client_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_client_revoked (client_id, revoked)`},
		{"refresh_tokens", "idx_refresh_tokens_org_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_org_revoked (org_id, revoked)`},
		// authorization_codes
		{"authorization_codes", "idx_authorization_codes_user_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_user_id (user_id)`},
		{"authorization_codes", "idx_authorization_codes_client_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_client_id (client_id)`},
		{"authorization_codes", "idx_authorization_codes_org_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_org_id (org_id)`},
		{"authorization_codes", "idx_authorization_codes_used", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_used (used)`},
		// sessions
		{"sessions", "idx_sessions_active_org_id", `ALTER TABLE sessions ADD INDEX idx_sessions_active_org_id (active_org_id)`},
		// risk_events
		{"risk_events", "idx_risk_events_created_at", `ALTER TABLE risk_events ADD INDEX idx_risk_events_created_at (created_at)`},
		{"risk_events", "idx_risk_events_ip_type_created", `ALTER TABLE risk_events ADD INDEX idx_risk_events_ip_type_created (ip_address, event_type, created_at)`},
		{"risk_events", "idx_risk_events_ident_type_created", `ALTER TABLE risk_events ADD INDEX idx_risk_events_ident_type_created (identifier_hash, event_type, created_at)`},
		// org_audit_logs
		{"org_audit_logs", "idx_org_audit_logs_created_at", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_created_at (created_at)`},
		{"org_audit_logs", "idx_org_audit_logs_deleted_created", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_deleted_created (deleted_at, created_at)`},
		{"org_audit_logs", "idx_org_audit_logs_org_deleted_created", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_org_deleted_created (org_id, deleted_at, created_at)`},
		// audit_logs
		{"audit_logs", "idx_audit_logs_target_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_target_created (target_id, created_at)`},
		{"audit_logs", "idx_audit_logs_actor_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_actor_created (actor_id, created_at)`},
		// role_bindings
		{"role_bindings", "idx_role_bindings_subject_global", `ALTER TABLE role_bindings ADD INDEX idx_role_bindings_subject_global (subject_type, subject_id)`},
		{"role_bindings", "idx_role_bindings_scope_org_created", `ALTER TABLE role_bindings ADD INDEX idx_role_bindings_scope_org_created (scope, org_id, created_at)`},
		// org_members
		{"org_members", "idx_org_members_org_joined", `ALTER TABLE org_members ADD INDEX idx_org_members_org_joined (org_id, joined_at)`},
		{"org_members", "idx_org_members_org_status_joined", `ALTER TABLE org_members ADD INDEX idx_org_members_org_status_joined (org_id, status, joined_at)`},
		// org_member_departments
		{"org_member_departments", "idx_org_member_dept_user_only", `ALTER TABLE org_member_departments ADD INDEX idx_org_member_dept_user_only (user_id)`},
		{"org_member_departments", "idx_org_member_dept_org_dept_user", `ALTER TABLE org_member_departments ADD INDEX idx_org_member_dept_org_dept_user (org_id, department_id, user_id)`},
		// org_invitations
		{"org_invitations", "idx_org_invitations_org_created", `ALTER TABLE org_invitations ADD INDEX idx_org_invitations_org_created (org_id, created_at)`},
		{"org_invitations", "idx_org_invitations_role_status", `ALTER TABLE org_invitations ADD INDEX idx_org_invitations_role_status (role_id, status)`},
		// login_history
		{"login_history", "idx_login_history_user_success_created", `ALTER TABLE login_history ADD INDEX idx_login_history_user_success_created (user_id, success, created_at)`},
		{"login_history", "idx_login_history_success_created", `ALTER TABLE login_history ADD INDEX idx_login_history_success_created (success, created_at)`},
		// user_operation_logs
		{"user_operation_logs", "idx_user_operation_logs_action_created", `ALTER TABLE user_operation_logs ADD INDEX idx_user_operation_logs_action_created (action, created_at)`},
		// user_notifications
		{"user_notifications", "idx_user_notif_type_created", `ALTER TABLE user_notifications ADD INDEX idx_user_notif_type_created (type, created_at)`},
		{"user_notifications", "idx_user_notif_deleted_read_created", `ALTER TABLE user_notifications ADD INDEX idx_user_notif_deleted_read_created (deleted_at, read_at, created_at)`},
		// verification_codes
		{"verification_codes", "idx_verification_channel_target_created", `ALTER TABLE verification_codes ADD INDEX idx_verification_channel_target_created (channel, target, created_at)`},
		// users
		{"users", "idx_users_org_creation_status", `ALTER TABLE users ADD INDEX idx_users_org_creation_status (org_creation_status, updated_at)`},
		{"users", "idx_users_status_del_created", `ALTER TABLE users ADD INDEX idx_users_status_del_created (status, deletion_scheduled_at, created_at)`},
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}

	// 6. Populate users.org_creation_status for any pending/reviewed org creation applications, and remove any obsolete user_* entries from system_settings.
	if !hasMigrationMarker(db, "migration_user_columns_and_org_app_status_v1") {
		if err := populateOrgCreationStatusColumn(db); err != nil {
			return err
		}
		_, _ = db.Exec(`DELETE FROM system_settings WHERE setting_key LIKE 'user_avatar_%' OR setting_key LIKE 'user_announcement_%'`)
		_ = setMigrationMarker(db, "migration_user_columns_and_org_app_status_v1")
	}

	// 7. Upgrade org_email_domains primary key from (domain) to (org_id, domain) + nullable verified_domain unique index
	// so pending claims cannot lock out legitimate domain owners for 72h.
	if err := ensureOrgEmailDomainsMultiOrgPendingSchema(db); err != nil {
		return err
	}

	if !hasMigrationMarker(db, "migration_user_risk_summaries_backfill_v1") {
		_, _ = db.Exec(`
			INSERT INTO user_risk_summaries (
				user_id, event_count, login_success_count, failed_login_count, blocked_count, step_up_count, captcha_count,
				max_risk_score, last_risk_score, last_risk_level, last_event_type, last_action_taken,
				last_ip, last_ip_country, last_ip_region, last_ip_city, last_client_type, last_event_at, updated_at
			)
			SELECT
				agg.user_id,
				agg.event_count,
				agg.login_success_count,
				agg.failed_login_count,
				agg.blocked_count,
				agg.step_up_count,
				agg.captcha_count,
				agg.max_risk_score,
				COALESCE(latest.risk_score, 0),
				COALESCE(latest.risk_level, 'low'),
				COALESCE(latest.event_type, ''),
				COALESCE(latest.action_taken, ''),
				COALESCE(latest.ip_address, ''),
				COALESCE(latest.ip_country, ''),
				COALESCE(latest.ip_region, ''),
				COALESCE(latest.ip_city, ''),
				COALESCE(latest.client_type, ''),
				agg.last_event_at,
				UTC_TIMESTAMP()
			FROM (
				SELECT
					re.user_id,
					COUNT(*) AS event_count,
					SUM(CASE WHEN re.event_type IN ('login', 'login_success', 'login_allowed') AND re.action_taken = 'allow' THEN 1 ELSE 0 END) AS login_success_count,
					SUM(CASE WHEN re.event_type IN ('login_failed', 'login_blocked') THEN 1 ELSE 0 END) AS failed_login_count,
					SUM(CASE WHEN re.action_taken = 'block' THEN 1 ELSE 0 END) AS blocked_count,
					SUM(CASE WHEN re.action_taken = 'step_up' THEN 1 ELSE 0 END) AS step_up_count,
					SUM(CASE WHEN re.action_taken = 'captcha' THEN 1 ELSE 0 END) AS captcha_count,
					MAX(re.risk_score) AS max_risk_score,
					MAX(re.created_at) AS last_event_at
				FROM risk_events re
				LEFT JOIN device_profiles ap
					ON ap.user_id = re.user_id AND ap.device_fingerprint = '__account__'
				WHERE re.user_id <> ''
					AND (ap.profile_reset_at IS NULL OR re.created_at >= ap.profile_reset_at)
				GROUP BY re.user_id
			) agg
			LEFT JOIN (
				SELECT user_id, risk_score, risk_level, event_type, action_taken, ip_address, ip_country, ip_region, ip_city, client_type
				FROM (
					SELECT
						re.user_id, re.risk_score, re.risk_level, re.event_type, re.action_taken,
						re.ip_address, re.ip_country, re.ip_region, re.ip_city, re.client_type,
						ROW_NUMBER() OVER (PARTITION BY re.user_id ORDER BY re.created_at DESC, re.id DESC) AS rn
					FROM risk_events re
					WHERE re.user_id <> ''
				) ranked
				WHERE rn = 1
			) latest ON latest.user_id = agg.user_id
			ON DUPLICATE KEY UPDATE
				event_count = VALUES(event_count),
				login_success_count = VALUES(login_success_count),
				failed_login_count = VALUES(failed_login_count),
				blocked_count = VALUES(blocked_count),
				step_up_count = VALUES(step_up_count),
				captcha_count = VALUES(captcha_count),
				max_risk_score = VALUES(max_risk_score),
				last_risk_score = VALUES(last_risk_score),
				last_risk_level = VALUES(last_risk_level),
				last_event_type = VALUES(last_event_type),
				last_action_taken = VALUES(last_action_taken),
				last_ip = VALUES(last_ip),
				last_ip_country = VALUES(last_ip_country),
				last_ip_region = VALUES(last_ip_region),
				last_ip_city = VALUES(last_ip_city),
				last_client_type = VALUES(last_client_type),
				last_event_at = VALUES(last_event_at),
				updated_at = VALUES(updated_at)
		`)
		_ = setMigrationMarker(db, "migration_user_risk_summaries_backfill_v1")
	}

	return nil
}

func populateOrgCreationStatusColumn(db *sql.DB) error {
	rows, err := db.Query(`
		SELECT id, org_creation_application_json
		FROM users
		WHERE org_creation_application_json IS NOT NULL AND org_creation_application_json <> ''
	`)
	if err != nil {
		return err
	}
	type appStatusItem struct {
		uid    string
		status string
	}
	var items []appStatusItem
	for rows.Next() {
		var uid, raw string
		if scanErr := rows.Scan(&uid, &raw); scanErr != nil {
			continue
		}
		var app domain.OrgCreationApplication
		if jErr := json.Unmarshal([]byte(raw), &app); jErr == nil {
			st := strings.ToLower(strings.TrimSpace(app.Status))
			if st == "" {
				st = "pending"
			}
			items = append(items, appStatusItem{uid: uid, status: st})
		}
	}
	rows.Close()
	for _, it := range items {
		_, _ = db.Exec(`UPDATE users SET org_creation_status = ? WHERE id = ?`, it.status, it.uid)
	}
	return nil
}

func ensureOrgEmailDomainsMultiOrgPendingSchema(db *sql.DB) error {
	if exists, err := tableExists(db, "org_email_domains"); err != nil || !exists {
		return err
	}
	if err := ensureColumn(db, "org_email_domains", "verified_domain", `ALTER TABLE org_email_domains ADD COLUMN verified_domain VARCHAR(191) NULL AFTER status`); err != nil {
		return err
	}

	// Check if PRIMARY KEY currently has only 1 column ('domain') instead of ('org_id', 'domain').
	var pkColCount int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.statistics
		WHERE table_schema = DATABASE() AND table_name = 'org_email_domains' AND index_name = 'PRIMARY'
	`).Scan(&pkColCount); err != nil {
		return err
	}
	if pkColCount == 1 {
		if _, err := db.Exec(`ALTER TABLE org_email_domains MODIFY COLUMN domain VARCHAR(191) NOT NULL`); err != nil {
			return err
		}
		if _, err := db.Exec(`ALTER TABLE org_email_domains DROP PRIMARY KEY, ADD PRIMARY KEY (org_id, domain)`); err != nil {
			return err
		}
	}

	if !hasMigrationMarker(db, "migration_org_email_domains_verified_col_v1") {
		if _, err := db.Exec(`
			UPDATE org_email_domains
			SET verified_domain = CASE WHEN status = 'verified' THEN LEFT(domain, 191) ELSE NULL END
		`); err != nil {
			return err
		}
		_ = setMigrationMarker(db, "migration_org_email_domains_verified_col_v1")
	}

	if err := ensureIndex(db, "org_email_domains", "uniq_org_email_domains_verified", `ALTER TABLE org_email_domains ADD UNIQUE INDEX uniq_org_email_domains_verified (verified_domain)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "org_email_domains", "idx_org_email_domains_domain", `ALTER TABLE org_email_domains ADD INDEX idx_org_email_domains_domain (domain)`); err != nil {
		return err
	}
	return nil
}
