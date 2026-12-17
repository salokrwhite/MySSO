package install

import "database/sql"

// ensureHighScaleIndexesAndTables ensures high-scale composite indexes, daily quota table,
// and user risk summary table columns/indexes exist cleanly.
func ensureHighScaleIndexesAndTables(db *sql.DB) error {
	if _, err := ensureTable(db, "verification_daily_quotas", `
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

	createdRiskSummaries, err := ensureTable(db, "user_risk_summaries", `
		CREATE TABLE IF NOT EXISTS user_risk_summaries (
			user_id VARCHAR(64) NOT NULL,
			event_count INT NOT NULL DEFAULT 0,
			login_success_count INT NOT NULL DEFAULT 0,
			failed_login_count INT NOT NULL DEFAULT 0,
			blocked_count INT NOT NULL DEFAULT 0,
			step_up_count INT NOT NULL DEFAULT 0,
			captcha_count INT NOT NULL DEFAULT 0,
			max_risk_score INT NOT NULL DEFAULT 0,
			comprehensive_score INT NOT NULL DEFAULT 0,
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
			KEY idx_user_risk_summaries_event_score (last_event_at, comprehensive_score),
			KEY idx_user_risk_summaries_level_score (last_risk_level, max_risk_score)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return err
	}
	if !createdRiskSummaries {
		for _, col := range []struct {
			name  string
			query string
		}{
			{"login_success_count", `ALTER TABLE user_risk_summaries ADD COLUMN login_success_count INT NOT NULL DEFAULT 0 AFTER event_count`},
			{"step_up_count", `ALTER TABLE user_risk_summaries ADD COLUMN step_up_count INT NOT NULL DEFAULT 0 AFTER blocked_count`},
			{"captcha_count", `ALTER TABLE user_risk_summaries ADD COLUMN captcha_count INT NOT NULL DEFAULT 0 AFTER step_up_count`},
			{"comprehensive_score", `ALTER TABLE user_risk_summaries ADD COLUMN comprehensive_score INT NOT NULL DEFAULT 0 AFTER max_risk_score`},
			{"last_event_type", `ALTER TABLE user_risk_summaries ADD COLUMN last_event_type VARCHAR(64) NOT NULL DEFAULT '' AFTER last_risk_level`},
			{"last_ip_region", `ALTER TABLE user_risk_summaries ADD COLUMN last_ip_region VARCHAR(128) NOT NULL DEFAULT '' AFTER last_ip_country`},
			{"last_client_type", `ALTER TABLE user_risk_summaries ADD COLUMN last_client_type VARCHAR(32) NOT NULL DEFAULT '' AFTER last_ip_city`},
		} {
			if err := ensureColumn(db, "user_risk_summaries", col.name, col.query); err != nil {
				return err
			}
		}
		if err := ensureIndex(db, "user_risk_summaries", "idx_user_risk_summaries_event_score", `ALTER TABLE user_risk_summaries ADD INDEX idx_user_risk_summaries_event_score (last_event_at, comprehensive_score)`); err != nil {
			return err
		}
	}

	if err := ensureColumn(db, "refresh_tokens", "auth_time", `ALTER TABLE refresh_tokens ADD COLUMN auth_time DATETIME NULL AFTER scopes`); err != nil {
		return err
	}
	if err := ensureColumn(db, "refresh_tokens", "acr", `ALTER TABLE refresh_tokens ADD COLUMN acr VARCHAR(255) NOT NULL DEFAULT '' AFTER auth_time`); err != nil {
		return err
	}

	if err := ensureColumn(db, "users", "avatar_url", `ALTER TABLE users ADD COLUMN avatar_url VARCHAR(512) NOT NULL DEFAULT '' AFTER display_name`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "security_policy_json", `ALTER TABLE users ADD COLUMN security_policy_json JSON NULL`); err != nil {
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

	indexes := []struct {
		table string
		index string
		query string
	}{
		{"refresh_tokens", "idx_refresh_tokens_user_client_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_user_client_revoked (user_id, client_id, revoked)`},
		{"refresh_tokens", "idx_refresh_tokens_client_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_client_revoked (client_id, revoked)`},
		{"refresh_tokens", "idx_refresh_tokens_org_revoked", `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_org_revoked (org_id, revoked)`},
		{"authorization_codes", "idx_authorization_codes_user_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_user_id (user_id)`},
		{"authorization_codes", "idx_authorization_codes_client_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_client_id (client_id)`},
		{"authorization_codes", "idx_authorization_codes_org_id", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_org_id (org_id)`},
		{"authorization_codes", "idx_authorization_codes_used", `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_used (used)`},
		{"sessions", "idx_sessions_active_org_id", `ALTER TABLE sessions ADD INDEX idx_sessions_active_org_id (active_org_id)`},
		{"risk_events", "idx_risk_events_created_at", `ALTER TABLE risk_events ADD INDEX idx_risk_events_created_at (created_at)`},
		{"risk_events", "idx_risk_events_ip_type_created", `ALTER TABLE risk_events ADD INDEX idx_risk_events_ip_type_created (ip_address, event_type, created_at)`},
		{"risk_events", "idx_risk_events_ident_type_created", `ALTER TABLE risk_events ADD INDEX idx_risk_events_ident_type_created (identifier_hash, event_type, created_at)`},
		{"org_audit_logs", "idx_org_audit_logs_created_at", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_created_at (created_at)`},
		{"org_audit_logs", "idx_org_audit_logs_deleted_created", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_deleted_created (deleted_at, created_at)`},
		{"org_audit_logs", "idx_org_audit_logs_org_deleted_created", `ALTER TABLE org_audit_logs ADD INDEX idx_org_audit_logs_org_deleted_created (org_id, deleted_at, created_at)`},
		{"audit_logs", "idx_audit_logs_target_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_target_created (target_id, created_at)`},
		{"audit_logs", "idx_audit_logs_actor_created", `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_actor_created (actor_id, created_at)`},
		{"org_email_domains", "idx_org_email_domains_status_created", `ALTER TABLE org_email_domains ADD INDEX idx_org_email_domains_status_created (status, created_at)`},
		{"org_invitations", "idx_org_invitations_status_expires", `ALTER TABLE org_invitations ADD INDEX idx_org_invitations_status_expires (status, expires_at)`},
		{"role_bindings", "idx_role_bindings_subject_global", `ALTER TABLE role_bindings ADD INDEX idx_role_bindings_subject_global (subject_type, subject_id)`},
		{"role_bindings", "idx_role_bindings_scope_org_created", `ALTER TABLE role_bindings ADD INDEX idx_role_bindings_scope_org_created (scope, org_id, created_at)`},
		{"org_members", "idx_org_members_org_joined", `ALTER TABLE org_members ADD INDEX idx_org_members_org_joined (org_id, joined_at)`},
		{"org_members", "idx_org_members_org_status_joined", `ALTER TABLE org_members ADD INDEX idx_org_members_org_status_joined (org_id, status, joined_at)`},
		{"org_member_departments", "idx_org_member_dept_user_only", `ALTER TABLE org_member_departments ADD INDEX idx_org_member_dept_user_only (user_id)`},
		{"org_member_departments", "idx_org_member_dept_org_dept_user", `ALTER TABLE org_member_departments ADD INDEX idx_org_member_dept_org_dept_user (org_id, department_id, user_id)`},
		{"org_invitations", "idx_org_invitations_org_created", `ALTER TABLE org_invitations ADD INDEX idx_org_invitations_org_created (org_id, created_at)`},
		{"org_invitations", "idx_org_invitations_role_status", `ALTER TABLE org_invitations ADD INDEX idx_org_invitations_role_status (role_id, status)`},
		{"login_history", "idx_login_history_user_success_created", `ALTER TABLE login_history ADD INDEX idx_login_history_user_success_created (user_id, success, created_at)`},
		{"login_history", "idx_login_history_success_created", `ALTER TABLE login_history ADD INDEX idx_login_history_success_created (success, created_at)`},
		{"user_operation_logs", "idx_user_operation_logs_action_created", `ALTER TABLE user_operation_logs ADD INDEX idx_user_operation_logs_action_created (action, created_at)`},
		{"user_notifications", "idx_user_notif_type_created", `ALTER TABLE user_notifications ADD INDEX idx_user_notif_type_created (type, created_at)`},
		{"consents", "idx_consents_client_revoked_user_created", `ALTER TABLE consents ADD INDEX idx_consents_client_revoked_user_created (client_id, revoked_at, user_id, created_at)`},
		{"verification_codes", "idx_verification_channel_target_created", `ALTER TABLE verification_codes ADD INDEX idx_verification_channel_target_created (channel, target, created_at)`},
		{"users", "idx_users_org_creation_status", `ALTER TABLE users ADD INDEX idx_users_org_creation_status (org_creation_status, updated_at)`},
		{"users", "idx_users_status_del_created", `ALTER TABLE users ADD INDEX idx_users_status_del_created (status, deletion_scheduled_at, created_at)`},
	}

	if exists, err := tableExists(db, "user_notifications"); err == nil && exists {
		if err := ensureColumn(db, "user_notifications", "is_deleted", `ALTER TABLE user_notifications ADD COLUMN is_deleted TINYINT(1) GENERATED ALWAYS AS (deleted_at IS NOT NULL) VIRTUAL AFTER deleted_at`); err != nil {
			return err
		}
		if err := ensureColumn(db, "user_notifications", "is_read", `ALTER TABLE user_notifications ADD COLUMN is_read TINYINT(1) GENERATED ALWAYS AS (read_at IS NOT NULL) VIRTUAL AFTER is_deleted`); err != nil {
			return err
		}
		if err := ensureIndex(db, "user_notifications", "idx_user_notif_state_created", `ALTER TABLE user_notifications ADD INDEX idx_user_notif_state_created (is_deleted, is_read, created_at, id)`); err != nil {
			return err
		}
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureTOTPAndMagicLinkSchema(db *sql.DB) error {
	if err := ensureColumn(db, "users", "mfa_recovery_codes_json", `ALTER TABLE users ADD COLUMN mfa_recovery_codes_json TEXT NULL AFTER mfa_secret`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "totp_last_step", `ALTER TABLE users ADD COLUMN totp_last_step BIGINT NOT NULL DEFAULT 0 AFTER mfa_recovery_codes_json`); err != nil {
		return err
	}
	createdMagicLink, err := ensureTable(db, "magic_link_challenges", `
		CREATE TABLE IF NOT EXISTS magic_link_challenges (
			id VARCHAR(64) NOT NULL,
			token_hash CHAR(64) NOT NULL,
			poll_token_hash CHAR(64) NOT NULL DEFAULT '',
			user_id VARCHAR(64) NOT NULL,
			email VARCHAR(255) NOT NULL,
			target_org_id VARCHAR(64) NOT NULL DEFAULT '',
			oidc_query TEXT NOT NULL,
			request_ip VARCHAR(64) NOT NULL DEFAULT '',
			request_device_id VARCHAR(128) NOT NULL DEFAULT '',
			request_ua VARCHAR(128) NOT NULL DEFAULT '',
			verify_code VARCHAR(8) NOT NULL DEFAULT '',
			status VARCHAR(16) NOT NULL DEFAULT 'pending',
			approved_at DATETIME NULL,
			approved_ip VARCHAR(64) NOT NULL DEFAULT '',
			expires_at DATETIME NOT NULL,
			consumed_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_magic_link_token_hash (token_hash),
			KEY idx_magic_link_poll_token_hash (poll_token_hash),
			KEY idx_magic_link_email_created (email, created_at),
			KEY idx_magic_link_user_id (user_id),
			KEY idx_magic_link_expires_at (expires_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil || createdMagicLink {
		return err
	}
	magicLinkCols := []struct {
		col   string
		query string
	}{
		{"poll_token_hash", `ALTER TABLE magic_link_challenges ADD COLUMN poll_token_hash CHAR(64) NOT NULL DEFAULT '' AFTER token_hash`},
		{"request_device_id", `ALTER TABLE magic_link_challenges ADD COLUMN request_device_id VARCHAR(128) NOT NULL DEFAULT '' AFTER request_ip`},
		{"request_ua", `ALTER TABLE magic_link_challenges ADD COLUMN request_ua VARCHAR(128) NOT NULL DEFAULT '' AFTER request_device_id`},
		{"verify_code", `ALTER TABLE magic_link_challenges ADD COLUMN verify_code VARCHAR(8) NOT NULL DEFAULT '' AFTER request_ua`},
		{"status", `ALTER TABLE magic_link_challenges ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'pending' AFTER verify_code`},
		{"approved_at", `ALTER TABLE magic_link_challenges ADD COLUMN approved_at DATETIME NULL AFTER status`},
		{"approved_ip", `ALTER TABLE magic_link_challenges ADD COLUMN approved_ip VARCHAR(64) NOT NULL DEFAULT '' AFTER approved_at`},
	}
	for _, c := range magicLinkCols {
		if err := ensureColumn(db, "magic_link_challenges", c.col, c.query); err != nil {
			return err
		}
	}
	return ensureIndex(db, "magic_link_challenges", "idx_magic_link_poll_token_hash", `ALTER TABLE magic_link_challenges ADD INDEX idx_magic_link_poll_token_hash (poll_token_hash)`)
}
