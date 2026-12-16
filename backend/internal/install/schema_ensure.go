package install

import (
	"database/sql"
	"strings"
	"time"
)

func ensureUserGenderColumn(db *sql.DB) error {
	return ensureColumn(db, "users", "gender", `ALTER TABLE users ADD COLUMN gender VARCHAR(16) NOT NULL DEFAULT '' AFTER country`)
}

func ensureUserMFAMethodColumn(db *sql.DB) error {
	return ensureColumn(db, "users", "mfa_method", `ALTER TABLE users ADD COLUMN mfa_method VARCHAR(32) NOT NULL DEFAULT '' AFTER mfa_enabled`)
}

func ensureUserAuthVersionColumn(db *sql.DB) error {
	exists, err := columnExists(db, "users", "auth_version")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if err := ensureColumn(db, "users", "auth_version", `ALTER TABLE users ADD COLUMN auth_version INT NOT NULL DEFAULT 1 AFTER mfa_secret`); err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE users SET auth_version = 1 WHERE auth_version < 1`)
	return err
}

func ensureUserFreezeReasonColumn(db *sql.DB) error {
	return ensureColumn(db, "users", "freeze_reason", `ALTER TABLE users ADD COLUMN freeze_reason VARCHAR(500) NOT NULL DEFAULT '' AFTER status`)
}

func ensureUserDeletionColumns(db *sql.DB) error {
	if err := ensureColumn(db, "users", "deletion_requested_at", `ALTER TABLE users ADD COLUMN deletion_requested_at DATETIME NULL AFTER last_device_ip`); err != nil {
		return err
	}
	return ensureColumn(db, "users", "deletion_scheduled_at", `ALTER TABLE users ADD COLUMN deletion_scheduled_at DATETIME NULL AFTER deletion_requested_at`)
}

func ensureSessionAuthColumns(db *sql.DB) error {
	exists, err := columnExists(db, "sessions", "authenticated_at")
	if err != nil {
		return err
	}
	if !exists {
		if err := ensureColumn(db, "sessions", "authenticated_at", `ALTER TABLE sessions ADD COLUMN authenticated_at DATETIME NULL AFTER role`); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE sessions SET authenticated_at = DATE_SUB(expires_at, INTERVAL 24 HOUR) WHERE authenticated_at IS NULL`); err != nil {
			return err
		}
	}
	if err := ensureColumn(db, "sessions", "acr", `ALTER TABLE sessions ADD COLUMN acr VARCHAR(255) NOT NULL DEFAULT '' AFTER authenticated_at`); err != nil {
		return err
	}
	if err := ensureColumn(db, "sessions", "device_key_id", `ALTER TABLE sessions ADD COLUMN device_key_id VARCHAR(128) NOT NULL DEFAULT '' AFTER acr`); err != nil {
		return err
	}
	return ensureColumn(db, "sessions", "device_public_key", `ALTER TABLE sessions ADD COLUMN device_public_key TEXT NULL AFTER device_key_id`)
}

func ensureAuthorizationCodeOIDCColumns(db *sql.DB) error {
	if err := ensureColumn(db, "authorization_codes", "auth_time", `ALTER TABLE authorization_codes ADD COLUMN auth_time DATETIME NULL AFTER state`); err != nil {
		return err
	}
	return ensureColumn(db, "authorization_codes", "acr", `ALTER TABLE authorization_codes ADD COLUMN acr VARCHAR(255) NOT NULL DEFAULT '' AFTER auth_time`)
}

func ensureRefreshTokenRotationColumns(db *sql.DB) error {
	checks := []struct {
		column string
		query  string
	}{
		{column: "rotated_from_token", query: `ALTER TABLE refresh_tokens ADD COLUMN rotated_from_token VARCHAR(255) NOT NULL DEFAULT '' AFTER scopes`},
		{column: "replaced_by_token", query: `ALTER TABLE refresh_tokens ADD COLUMN replaced_by_token VARCHAR(255) NOT NULL DEFAULT '' AFTER rotated_from_token`},
		{column: "created_at", query: `ALTER TABLE refresh_tokens ADD COLUMN created_at DATETIME NULL AFTER replaced_by_token`},
		{column: "revoked_at", query: `ALTER TABLE refresh_tokens ADD COLUMN revoked_at DATETIME NULL AFTER revoked`},
	}
	addedCreatedAt := false
	for _, check := range checks {
		exists, err := columnExists(db, "refresh_tokens", check.column)
		if err != nil {
			return err
		}
		if !exists {
			if err := ensureColumn(db, "refresh_tokens", check.column, check.query); err != nil {
				return err
			}
			if check.column == "created_at" {
				addedCreatedAt = true
			}
		}
	}
	if addedCreatedAt {
		if _, err := db.Exec(`UPDATE refresh_tokens SET created_at = DATE_SUB(expires_at, INTERVAL 24 HOUR) WHERE created_at IS NULL`); err != nil {
			return err
		}
	}
	return nil
}

func ensureCleanupIndexes(db *sql.DB) error {
	indexes := []struct {
		table string
		index string
		query string
	}{
		{
			table: "authorization_codes",
			index: "idx_authorization_codes_cleanup",
			query: `ALTER TABLE authorization_codes ADD INDEX idx_authorization_codes_cleanup (expires_at, used)`,
		},
		{
			table: "refresh_tokens",
			index: "idx_refresh_tokens_expires_at",
			query: `ALTER TABLE refresh_tokens ADD INDEX idx_refresh_tokens_expires_at (expires_at)`,
		},
		{
			table: "audit_logs",
			index: "idx_audit_logs_created_at",
			query: `ALTER TABLE audit_logs ADD INDEX idx_audit_logs_created_at (created_at)`,
		},
		{
			table: "user_operation_logs",
			index: "idx_user_operation_logs_created_at",
			query: `ALTER TABLE user_operation_logs ADD INDEX idx_user_operation_logs_created_at (created_at)`,
		},
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureConsentIndexes(db *sql.DB) error {
	indexes := []struct {
		table string
		index string
		query string
	}{
		{
			table: "consents",
			index: "idx_consents_user_revoked_created_at",
			query: `ALTER TABLE consents ADD INDEX idx_consents_user_revoked_created_at (user_id, revoked_at, created_at)`,
		},
		{
			table: "consents",
			index: "idx_consents_client_id",
			query: `ALTER TABLE consents ADD INDEX idx_consents_client_id (client_id)`,
		},
		{
			table: "consents",
			index: "idx_consents_client_created_at",
			query: `ALTER TABLE consents ADD INDEX idx_consents_client_created_at (client_id, created_at)`,
		},
		{
			table: "consents",
			index: "idx_consents_revoked_at",
			query: `ALTER TABLE consents ADD INDEX idx_consents_revoked_at (revoked_at)`,
		},
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureOrgAccessIndexes(db *sql.DB) error {
	indexes := []struct {
		table string
		index string
		query string
	}{
		{
			table: "org_group_members",
			index: "idx_developer_group_members_user_group",
			query: `ALTER TABLE org_group_members ADD INDEX idx_developer_group_members_user_group (user_id, group_id)`,
		},
		{
			table: "org_group_members",
			index: "idx_org_group_members_group_created",
			query: `ALTER TABLE org_group_members ADD INDEX idx_org_group_members_group_created (group_id, created_at, user_id)`,
		},
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureOrgGroupScaleIndexes(db *sql.DB) error {
	return ensureIndex(
		db,
		"org_members",
		"idx_org_members_org_empno",
		`ALTER TABLE org_members ADD INDEX idx_org_members_org_empno (org_id, employee_no)`,
	)
}

func ensureEmailLookupIndexes(db *sql.DB) error {
	indexes := []struct {
		table string
		index string
		query string
	}{
		{
			table: "verification_codes",
			index: "idx_verification_latest",
			query: `ALTER TABLE verification_codes ADD INDEX idx_verification_latest (channel, target, purpose, created_at)`,
		},
		{
			table: "verification_codes",
			index: "idx_verification_lookup",
			query: `ALTER TABLE verification_codes ADD INDEX idx_verification_lookup (channel, target, purpose, code, consumed, expires_at)`,
		},
	}

	for _, item := range indexes {
		exists, err := tableExists(db, item.table)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureStabilityIndexes(db *sql.DB) error {
	indexes := []struct {
		table string
		index string
		query string
	}{
		{
			table: "users",
			index: "idx_users_phone",
			query: `ALTER TABLE users ADD INDEX idx_users_phone (phone)`,
		},
		{
			table: "users",
			index: "idx_users_created_at",
			query: `ALTER TABLE users ADD INDEX idx_users_created_at (created_at)`,
		},
		{
			table: "users",
			index: "idx_users_deletion_scheduled_at",
			query: `ALTER TABLE users ADD INDEX idx_users_deletion_scheduled_at (deletion_scheduled_at)`,
		},
		{
			table: "client_apps",
			index: "idx_client_apps_created_at",
			query: `ALTER TABLE client_apps ADD INDEX idx_client_apps_created_at (created_at)`,
		},
	}

	for _, item := range indexes {
		if err := ensureIndex(db, item.table, item.index, item.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureIndex(db *sql.DB, tableName, indexName, createQuery string) error {
	key := strings.ToLower(tableName) + "." + strings.ToLower(indexName)
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil && snap.indexes[key] {
		activeSchemaMetaMu.RUnlock()
		return nil
	}
	activeSchemaMetaMu.RUnlock()

	if snap == nil {
		var count int
		if err := db.QueryRow(`
			SELECT COUNT(*)
			FROM information_schema.statistics
			WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?
		`, tableName, indexName).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
	}
	if _, err := db.Exec(createQuery); err != nil {
		return err
	}
	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil {
		activeSchemaMeta.indexes[key] = true
	}
	activeSchemaMetaMu.Unlock()
	return nil
}

func ensureVerificationCodesTable(db *sql.DB) error {
	exists, err := tableExists(db, "verification_codes")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := db.Exec(`
			CREATE TABLE verification_codes (
				id VARCHAR(64) PRIMARY KEY,
				channel VARCHAR(32) NOT NULL,
				target VARCHAR(255) NOT NULL,
				country VARCHAR(64) NOT NULL DEFAULT '',
				purpose VARCHAR(32) NOT NULL,
				code VARCHAR(16) NOT NULL,
				expires_at DATETIME NOT NULL,
				consumed TINYINT(1) NOT NULL DEFAULT 0,
				created_at DATETIME NOT NULL,
				INDEX idx_verification_lookup (channel, target, purpose, code, consumed, expires_at),
				INDEX idx_verification_latest (channel, target, purpose, created_at),
				INDEX idx_verification_expires_at (expires_at)
			)
		`); err != nil {
			return err
		}
	}
	indexes := []struct {
		name  string
		query string
	}{
		{name: "idx_verification_lookup", query: `ALTER TABLE verification_codes ADD INDEX idx_verification_lookup (channel, target, purpose, code, consumed, expires_at)`},
		{name: "idx_verification_latest", query: `ALTER TABLE verification_codes ADD INDEX idx_verification_latest (channel, target, purpose, created_at)`},
		{name: "idx_verification_expires_at", query: `ALTER TABLE verification_codes ADD INDEX idx_verification_expires_at (expires_at)`},
	}
	for _, index := range indexes {
		if err := ensureIndex(db, "verification_codes", index.name, index.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureAuthChallengesTable(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'auth_challenges'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ensureAuthChallengeColumnsAndIndexes(db)
	}
	_, err := db.Exec(`
		CREATE TABLE auth_challenges (
			token VARCHAR(64) PRIMARY KEY,
			challenge_type VARCHAR(64) NOT NULL,
			lookup_token VARCHAR(128) NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			user_id VARCHAR(64) NOT NULL DEFAULT '',
			channel VARCHAR(32) NOT NULL DEFAULT '',
			target VARCHAR(255) NOT NULL DEFAULT '',
			acr VARCHAR(255) NOT NULL DEFAULT '',
			payload_json JSON NULL,
			expires_at DATETIME NOT NULL,
			consumed_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NULL,
			UNIQUE KEY uniq_auth_challenges_type_lookup_token (challenge_type, lookup_token),
			INDEX idx_auth_challenges_type_expires (challenge_type, expires_at),
			INDEX idx_auth_challenges_type_status_expires (challenge_type, status, expires_at),
			INDEX idx_auth_challenges_type_user (challenge_type, user_id),
			INDEX idx_auth_challenges_user_id (user_id),
			INDEX idx_auth_challenges_type_created (challenge_type, created_at),
			INDEX idx_auth_challenges_consumed_at (consumed_at),
			INDEX idx_auth_challenges_expires_at (expires_at)
		)
	`)
	if err != nil {
		return err
	}
	return ensureAuthChallengeColumnsAndIndexes(db)
}

func ensureAuthChallengeColumnsAndIndexes(db *sql.DB) error {
	columns := []struct {
		name  string
		query string
	}{
		{name: "challenge_type", query: `ALTER TABLE auth_challenges ADD COLUMN challenge_type VARCHAR(64) NOT NULL DEFAULT '' AFTER token`},
		{name: "lookup_token", query: `ALTER TABLE auth_challenges ADD COLUMN lookup_token VARCHAR(128) NULL AFTER token`},
		{name: "status", query: `ALTER TABLE auth_challenges ADD COLUMN status VARCHAR(32) NOT NULL DEFAULT 'pending' AFTER challenge_type`},
		{name: "user_id", query: `ALTER TABLE auth_challenges ADD COLUMN user_id VARCHAR(64) NOT NULL DEFAULT '' AFTER status`},
		{name: "channel", query: `ALTER TABLE auth_challenges ADD COLUMN channel VARCHAR(32) NOT NULL DEFAULT '' AFTER user_id`},
		{name: "target", query: `ALTER TABLE auth_challenges ADD COLUMN target VARCHAR(255) NOT NULL DEFAULT '' AFTER channel`},
		{name: "acr", query: `ALTER TABLE auth_challenges ADD COLUMN acr VARCHAR(255) NOT NULL DEFAULT '' AFTER target`},
		{name: "payload_json", query: `ALTER TABLE auth_challenges ADD COLUMN payload_json JSON NULL AFTER acr`},
		{name: "expires_at", query: `ALTER TABLE auth_challenges ADD COLUMN expires_at DATETIME NOT NULL AFTER payload_json`},
		{name: "consumed_at", query: `ALTER TABLE auth_challenges ADD COLUMN consumed_at DATETIME NULL AFTER expires_at`},
		{name: "created_at", query: `ALTER TABLE auth_challenges ADD COLUMN created_at DATETIME NOT NULL AFTER consumed_at`},
		{name: "updated_at", query: `ALTER TABLE auth_challenges ADD COLUMN updated_at DATETIME NULL AFTER created_at`},
	}
	for _, column := range columns {
		if err := ensureColumn(db, "auth_challenges", column.name, column.query); err != nil {
			return err
		}
	}
	indexes := []struct {
		name  string
		query string
	}{
		{name: "uniq_auth_challenges_type_lookup_token", query: `ALTER TABLE auth_challenges ADD UNIQUE KEY uniq_auth_challenges_type_lookup_token (challenge_type, lookup_token)`},
		{name: "idx_auth_challenges_type_expires", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_type_expires (challenge_type, expires_at)`},
		{name: "idx_auth_challenges_type_status_expires", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_type_status_expires (challenge_type, status, expires_at)`},
		{name: "idx_auth_challenges_type_user", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_type_user (challenge_type, user_id)`},
		{name: "idx_auth_challenges_user_id", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_user_id (user_id)`},
		{name: "idx_auth_challenges_type_created", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_type_created (challenge_type, created_at)`},
		{name: "idx_auth_challenges_consumed_at", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_consumed_at (consumed_at)`},
		{name: "idx_auth_challenges_expires_at", query: `ALTER TABLE auth_challenges ADD INDEX idx_auth_challenges_expires_at (expires_at)`},
	}
	for _, index := range indexes {
		if err := ensureIndex(db, "auth_challenges", index.name, index.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureColumn(db *sql.DB, tableName, columnName, alterQuery string) error {
	exists, err := columnExists(db, tableName, columnName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err = db.Exec(alterQuery); err != nil {
		return err
	}
	key := strings.ToLower(tableName) + "." + strings.ToLower(columnName)
	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil {
		activeSchemaMeta.columns[key] = true
	}
	activeSchemaMetaMu.Unlock()
	return nil
}

func columnExists(db *sql.DB, tableName, columnName string) (bool, error) {
	key := strings.ToLower(tableName) + "." + strings.ToLower(columnName)
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil {
		exists := snap.columns[key]
		activeSchemaMetaMu.RUnlock()
		return exists, nil
	}
	activeSchemaMetaMu.RUnlock()

	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?
	`, tableName, columnName).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func tableExists(db *sql.DB, tableName string) (bool, error) {
	key := strings.ToLower(tableName)
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil {
		exists := snap.tables[key]
		activeSchemaMetaMu.RUnlock()
		return exists, nil
	}
	activeSchemaMetaMu.RUnlock()

	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = ?
	`, tableName).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func ensurePasskeysTable(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'passkeys'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := db.Exec(`
		CREATE TABLE passkeys (
			id VARCHAR(64) PRIMARY KEY,
			user_id VARCHAR(64) NOT NULL,
			name VARCHAR(255) NOT NULL,
			credential_id VARCHAR(512) NOT NULL,
			credential_json JSON NOT NULL,
			sign_count INT UNSIGNED NOT NULL DEFAULT 0,
			aaguid VARCHAR(64) NOT NULL DEFAULT '',
			transports_json JSON NULL,
			last_used_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			UNIQUE KEY uniq_passkeys_credential_id (credential_id),
			INDEX idx_passkeys_user_id (user_id)
		)
	`)
	return err
}

func ensureClientAppIconColumn(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = 'client_apps' AND column_name = 'icon_url'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := db.Exec(`ALTER TABLE client_apps ADD COLUMN icon_url VARCHAR(255) NOT NULL DEFAULT '' AFTER name`)
	return err
}

func ensureClientAppFrontChannelLogoutColumn(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = 'client_apps' AND column_name = 'frontchannel_logout_uri'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := db.Exec(`ALTER TABLE client_apps ADD COLUMN frontchannel_logout_uri VARCHAR(255) NOT NULL DEFAULT '' AFTER description`)
	return err
}

func ensureClientAppAllowGetSessionLogoutColumn(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = 'client_apps' AND column_name = 'allow_get_session_logout'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := db.Exec(`ALTER TABLE client_apps ADD COLUMN allow_get_session_logout TINYINT(1) NOT NULL DEFAULT 0 AFTER frontchannel_logout_uri`)
	return err
}

func ensureSendLogsTable(db *sql.DB) error {
	exists, err := tableExists(db, "send_logs")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := db.Exec(`
			CREATE TABLE send_logs (
				id VARCHAR(64) PRIMARY KEY,
				channel VARCHAR(32) NOT NULL,
				target VARCHAR(255) NOT NULL,
				content TEXT NOT NULL,
				account_email VARCHAR(255) NOT NULL DEFAULT '',
				created_at DATETIME NOT NULL,
				INDEX idx_send_logs_channel_created_at (channel, created_at),
				INDEX idx_send_logs_created_at (created_at)
			)
		`); err != nil {
			return err
		}
	}
	indexes := []struct {
		name  string
		query string
	}{
		{name: "idx_send_logs_channel_created_at", query: `ALTER TABLE send_logs ADD INDEX idx_send_logs_channel_created_at (channel, created_at)`},
		{name: "idx_send_logs_created_at", query: `ALTER TABLE send_logs ADD INDEX idx_send_logs_created_at (created_at)`},
	}
	for _, index := range indexes {
		if err := ensureIndex(db, "send_logs", index.name, index.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureAppUserAccessStatesTable(db *sql.DB) error {
	exists, err := tableExists(db, "app_user_access_states")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := db.Exec(`
			CREATE TABLE app_user_access_states (
				app_id VARCHAR(64) NOT NULL,
				user_id VARCHAR(64) NOT NULL,
				access_version INT NOT NULL DEFAULT 1,
				ban_id VARCHAR(64) NOT NULL DEFAULT '',
				ban_reason VARCHAR(500) NOT NULL DEFAULT '',
				ban_expires_at DATETIME NULL,
				ban_created_at DATETIME NULL,
				ban_updated_at DATETIME NULL,
				updated_at DATETIME NOT NULL,
				PRIMARY KEY (app_id, user_id),
				INDEX idx_app_user_access_states_user_id (user_id),
				INDEX idx_app_user_access_states_user_app_ban (user_id, app_id, ban_id, ban_expires_at),
				INDEX idx_app_user_access_states_app_ban_updated_at (app_id, ban_updated_at),
				INDEX idx_app_user_access_states_ban_expires_at (ban_expires_at)
			)
		`); err != nil {
			return err
		}
	}
	indexes := []struct {
		name  string
		query string
	}{
		{name: "idx_app_user_access_states_user_id", query: `ALTER TABLE app_user_access_states ADD INDEX idx_app_user_access_states_user_id (user_id)`},
		{name: "idx_app_user_access_states_user_app_ban", query: `ALTER TABLE app_user_access_states ADD INDEX idx_app_user_access_states_user_app_ban (user_id, app_id, ban_id, ban_expires_at)`},
		{name: "idx_app_user_access_states_app_ban_updated_at", query: `ALTER TABLE app_user_access_states ADD INDEX idx_app_user_access_states_app_ban_updated_at (app_id, ban_updated_at)`},
		{name: "idx_app_user_access_states_ban_expires_at", query: `ALTER TABLE app_user_access_states ADD INDEX idx_app_user_access_states_ban_expires_at (ban_expires_at)`},
	}
	for _, index := range indexes {
		if err := ensureIndex(db, "app_user_access_states", index.name, index.query); err != nil {
			return err
		}
	}
	return nil
}

func ensureScopeDefinitionsTable(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'scope_definitions'
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := db.Exec(`
		CREATE TABLE scope_definitions (
			scope_key VARCHAR(128) PRIMARY KEY,
			display_name VARCHAR(128) NOT NULL,
			description TEXT NOT NULL,
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			developer_selectable TINYINT(1) NOT NULL DEFAULT 1,
			is_system TINYINT(1) NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL
		)
	`)
	return err
}

func seedDefaultScopeDefinitions(db *sql.DB) error {
	now := time.Now().UTC()
	items := []struct {
		key                 string
		displayName         string
		description         string
		developerSelectable bool
	}{
		{"openid", "基础登录", "确认用户身份并建立 OIDC 登录会话。", true},
		{"profile", "公开资料", "允许读取昵称、头像等公开资料。", true},
		{"email", "邮箱资料", "允许读取账号邮箱地址。", true},
		{"phone", "手机号资料", "允许读取账号绑定手机号。", true},
		{"country", "国家/地区资料", "允许读取账号注册的国家/地区。", true},
		{"role", "账号角色信息", "允许读取账号当前角色标识，例如 user、developer、admin。", true},
		{"gateway.read", "网关受保护资源读取", "允许访问系统里受 scope 保护的网关或 API 资源。", true},
	}
	for _, item := range items {
		if _, err := db.Exec(`
			INSERT IGNORE INTO scope_definitions (scope_key, display_name, description, enabled, developer_selectable, is_system, updated_at)
			VALUES (?, ?, ?, 1, ?, 1, ?)
		`, item.key, item.displayName, item.description, item.developerSelectable, now); err != nil {
			return err
		}
	}
	return nil
}

func ensureRiskControlTables(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS risk_events (
			id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL DEFAULT '',
			event_type VARCHAR(64) NOT NULL,
			identifier_hash VARCHAR(128) NOT NULL DEFAULT '',
			failure_reason VARCHAR(128) NOT NULL DEFAULT '',
			risk_score INT NOT NULL DEFAULT 0,
			risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
			action_taken VARCHAR(32) NOT NULL DEFAULT 'logged',
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			ip_country VARCHAR(64) NOT NULL DEFAULT '',
			ip_region VARCHAR(128) NOT NULL DEFAULT '',
			ip_city VARCHAR(128) NOT NULL DEFAULT '',
			device_fingerprint VARCHAR(128) NOT NULL DEFAULT '',
			device_key_id VARCHAR(128) NOT NULL DEFAULT '',
			client_type VARCHAR(32) NOT NULL DEFAULT '',
			user_agent TEXT,
			signals_json JSON DEFAULT NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			INDEX idx_risk_events_user_created_at (user_id, created_at),
			INDEX idx_risk_events_type_created_at (event_type, created_at),
			INDEX idx_risk_events_identifier_created_at (identifier_hash, created_at),
			INDEX idx_risk_events_ip_created_at (ip_address, created_at),
			INDEX idx_risk_events_level_created_at (risk_level, created_at)
		)`,
		`CREATE TABLE IF NOT EXISTS device_profiles (
			id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			device_fingerprint VARCHAR(128) NOT NULL,
			device_key_id VARCHAR(128) NOT NULL DEFAULT '',
			client_type VARCHAR(32) NOT NULL DEFAULT '',
			first_ip VARCHAR(64) NOT NULL DEFAULT '',
			last_ip VARCHAR(64) NOT NULL DEFAULT '',
			first_seen_at DATETIME NOT NULL,
			last_seen_at DATETIME NOT NULL,
			last_risk_score INT NOT NULL DEFAULT 0,
			last_risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
			blocked_at DATETIME DEFAULT NULL,
			trusted_until DATETIME DEFAULT NULL,
			mitigated_until DATETIME DEFAULT NULL,
			profile_reset_at DATETIME DEFAULT NULL,
			trust_reason VARCHAR(500) NOT NULL DEFAULT '',
			trust_updated_by VARCHAR(64) NOT NULL DEFAULT '',
			PRIMARY KEY (id),
			UNIQUE KEY uniq_device_profiles_user_fingerprint (user_id, device_fingerprint),
			INDEX idx_device_profiles_user_last_seen (user_id, last_seen_at),
			INDEX idx_device_profiles_trusted_until (trusted_until),
			INDEX idx_device_profiles_mitigated_until (mitigated_until)
		)`,
		`CREATE TABLE IF NOT EXISTS login_history (
			id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			ip_country VARCHAR(64) NOT NULL DEFAULT '',
			ip_region VARCHAR(128) NOT NULL DEFAULT '',
			ip_city VARCHAR(128) NOT NULL DEFAULT '',
			device_fingerprint VARCHAR(128) NOT NULL DEFAULT '',
			device_key_id VARCHAR(128) NOT NULL DEFAULT '',
			client_type VARCHAR(32) NOT NULL DEFAULT '',
			risk_score INT NOT NULL DEFAULT 0,
			risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
			success TINYINT(1) NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			INDEX idx_login_history_user_created_at (user_id, created_at),
			INDEX idx_login_history_ip_created_at (ip_address, created_at)
		)`,
		`CREATE TABLE IF NOT EXISTS ip_blacklist (
			id VARCHAR(64) NOT NULL,
			ip_address VARCHAR(64) NOT NULL,
			reason VARCHAR(500) NOT NULL DEFAULT '',
			created_by VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL,
			expires_at DATETIME DEFAULT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_ip_blacklist_ip (ip_address),
			INDEX idx_ip_blacklist_expires_at (expires_at)
		)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	riskColumns := []struct {
		name  string
		query string
	}{
		{name: "identifier_hash", query: `ALTER TABLE risk_events ADD COLUMN identifier_hash VARCHAR(128) NOT NULL DEFAULT '' AFTER event_type`},
		{name: "failure_reason", query: `ALTER TABLE risk_events ADD COLUMN failure_reason VARCHAR(128) NOT NULL DEFAULT '' AFTER identifier_hash`},
	}
	for _, column := range riskColumns {
		if err := ensureColumn(db, "risk_events", column.name, column.query); err != nil {
			return err
		}
	}
	if err := ensureIndex(db, "risk_events", "idx_risk_events_identifier_created_at", `ALTER TABLE risk_events ADD INDEX idx_risk_events_identifier_created_at (identifier_hash, created_at)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "risk_events", "idx_risk_events_user_created_id", `ALTER TABLE risk_events ADD INDEX idx_risk_events_user_created_id (user_id, created_at, id)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "login_history", "idx_login_history_created_at", `ALTER TABLE login_history ADD INDEX idx_login_history_created_at (created_at)`); err != nil {
		return err
	}
	deviceColumns := []struct {
		name  string
		query string
	}{
		{name: "trusted_until", query: `ALTER TABLE device_profiles ADD COLUMN trusted_until DATETIME DEFAULT NULL AFTER blocked_at`},
		{name: "mitigated_until", query: `ALTER TABLE device_profiles ADD COLUMN mitigated_until DATETIME DEFAULT NULL AFTER trusted_until`},
		{name: "profile_reset_at", query: `ALTER TABLE device_profiles ADD COLUMN profile_reset_at DATETIME DEFAULT NULL AFTER mitigated_until`},
		{name: "trust_reason", query: `ALTER TABLE device_profiles ADD COLUMN trust_reason VARCHAR(500) NOT NULL DEFAULT '' AFTER mitigated_until`},
		{name: "trust_updated_by", query: `ALTER TABLE device_profiles ADD COLUMN trust_updated_by VARCHAR(64) NOT NULL DEFAULT '' AFTER trust_reason`},
	}
	for _, column := range deviceColumns {
		if err := ensureColumn(db, "device_profiles", column.name, column.query); err != nil {
			return err
		}
	}
	if err := ensureIndex(db, "device_profiles", "idx_device_profiles_trusted_until", `ALTER TABLE device_profiles ADD INDEX idx_device_profiles_trusted_until (trusted_until)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "device_profiles", "idx_device_profiles_mitigated_until", `ALTER TABLE device_profiles ADD INDEX idx_device_profiles_mitigated_until (mitigated_until)`); err != nil {
		return err
	}
	now := time.Now().UTC()
	defaults := map[string]string{
		"risk_medium_threshold":     "30",
		"risk_high_threshold":       "60",
		"risk_critical_threshold":   "80",
		"risk_auto_block_threshold": "90",
		"risk_max_failed_logins":    "5",
		"risk_lockout_minutes":      "15",
		"risk_enable_geo_check":     "true",
		"risk_enable_device_check":  "true",
		"risk_enable_behavior_check": "true",
		"risk_enable_ip_blacklist":  "true",
		"risk_enable_mitigation":    "true",
		"risk_allow_block_step_up":  "true",
		"risk_trusted_device_days":  "30",
		"risk_mitigation_hours":     "72",
		"risk_trusted_ips":          "[]",
		"risk_high_risk_countries":  "[]",
	}
	for key, value := range defaults {
		if _, err := db.Exec(`
			INSERT INTO system_settings (setting_key, setting_value, updated_at)
			VALUES (?, ?, ?)
			ON DUPLICATE KEY UPDATE setting_key = setting_key
		`, key, value, now); err != nil {
			return err
		}
	}
	return nil
}

func ensurePasswordLifecycleSchema(db *sql.DB) error {
	if err := ensureColumn(db, "users", "password_changed_at", `ALTER TABLE users ADD COLUMN password_changed_at DATETIME NULL AFTER auth_version`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_password_histories (
			id VARCHAR(64) PRIMARY KEY,
			user_id VARCHAR(64) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at DATETIME NOT NULL,
			INDEX idx_uph_user_created (user_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	return nil
}

func ensureSessionManagementAndAppACLSchema(db *sql.DB) error {
	if err := ensureColumn(db, "sessions", "session_id", `ALTER TABLE sessions ADD COLUMN session_id VARCHAR(64) NOT NULL DEFAULT '' AFTER token`); err != nil {
		return err
	}
	if err := ensureColumn(db, "sessions", "last_seen_at", `ALTER TABLE sessions ADD COLUMN last_seen_at DATETIME NULL AFTER authenticated_at`); err != nil {
		return err
	}
	if err := ensureColumn(db, "sessions", "ip_address", `ALTER TABLE sessions ADD COLUMN ip_address VARCHAR(64) NOT NULL DEFAULT '' AFTER last_seen_at`); err != nil {
		return err
	}
	if err := ensureColumn(db, "sessions", "user_agent", `ALTER TABLE sessions ADD COLUMN user_agent VARCHAR(512) NOT NULL DEFAULT '' AFTER ip_address`); err != nil {
		return err
	}
	if err := ensureColumn(db, "sessions", "client_type", `ALTER TABLE sessions ADD COLUMN client_type VARCHAR(32) NOT NULL DEFAULT '' AFTER user_agent`); err != nil {
		return err
	}
	if err := ensureIndex(db, "sessions", "idx_sessions_session_id", `CREATE INDEX idx_sessions_session_id ON sessions (session_id)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "sessions", "idx_sessions_last_seen_at", `CREATE INDEX idx_sessions_last_seen_at ON sessions (last_seen_at)`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE sessions SET session_id = LEFT(SHA2(token, 256), 32) WHERE session_id = ''`); err != nil {
		return err
	}
	if err := ensureColumn(db, "app_user_access_states", "acl_effect", `ALTER TABLE app_user_access_states ADD COLUMN acl_effect VARCHAR(16) NOT NULL DEFAULT '' AFTER ban_updated_at`); err != nil {
		return err
	}
	if err := ensureColumn(db, "app_user_access_states", "acl_reason", `ALTER TABLE app_user_access_states ADD COLUMN acl_reason VARCHAR(500) NOT NULL DEFAULT '' AFTER acl_effect`); err != nil {
		return err
	}
	if err := ensureColumn(db, "app_user_access_states", "acl_expires_at", `ALTER TABLE app_user_access_states ADD COLUMN acl_expires_at DATETIME NULL AFTER acl_reason`); err != nil {
		return err
	}
	if err := ensureColumn(db, "app_user_access_states", "acl_updated_by", `ALTER TABLE app_user_access_states ADD COLUMN acl_updated_by VARCHAR(64) NOT NULL DEFAULT '' AFTER acl_expires_at`); err != nil {
		return err
	}
	if err := ensureColumn(db, "app_user_access_states", "acl_updated_at", `ALTER TABLE app_user_access_states ADD COLUMN acl_updated_at DATETIME NULL AFTER acl_updated_by`); err != nil {
		return err
	}
	return ensureIndex(db, "app_user_access_states", "idx_app_user_access_states_app_acl", `CREATE INDEX idx_app_user_access_states_app_acl ON app_user_access_states (app_id, acl_effect, acl_expires_at)`)
}

func ensureOpenAPIM2MAndDelegationSchema(db *sql.DB) error {
	if err := ensureColumn(db, "client_apps", "grant_types_json", `ALTER TABLE client_apps ADD COLUMN grant_types_json TEXT NULL AFTER scopes_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "client_apps", "allowed_audiences_json", `ALTER TABLE client_apps ADD COLUMN allowed_audiences_json TEXT NULL AFTER grant_types_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "gateway_policies", "required_audience", `ALTER TABLE gateway_policies ADD COLUMN required_audience VARCHAR(255) NOT NULL DEFAULT '' AFTER claims`); err != nil {
		return err
	}
	if err := ensureColumn(db, "gateway_policies", "allowed_token_types", `ALTER TABLE gateway_policies ADD COLUMN allowed_token_types VARCHAR(32) NOT NULL DEFAULT 'any' AFTER required_audience`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS api_resources (
			id VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL DEFAULT '',
			identifier VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			scopes_json TEXT,
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uq_api_resources_identifier (identifier),
			KEY idx_api_resources_org_id (org_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS org_resource_delegations (
			id VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL,
			resource_type VARCHAR(32) NOT NULL,
			resource_id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			permission_level VARCHAR(16) NOT NULL DEFAULT 'manage',
			created_by VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uq_org_res_delegation (org_id, resource_type, resource_id, user_id),
			KEY idx_org_res_delegation_user (org_id, user_id, resource_type),
			KEY idx_org_res_delegation_res (org_id, resource_type, resource_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	return nil
}

func ensureAppPermissionCenterSchema(db *sql.DB) error {
	if err := ensureColumn(db, "gateway_policies", "required_app_permissions_json", `ALTER TABLE gateway_policies ADD COLUMN required_app_permissions_json TEXT NULL AFTER allowed_token_types`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_resources (
			id VARCHAR(64) NOT NULL,
			app_id VARCHAR(64) NOT NULL,
			parent_id VARCHAR(64) NOT NULL DEFAULT '',
			code VARCHAR(128) NOT NULL,
			name VARCHAR(128) NOT NULL,
			type VARCHAR(24) NOT NULL DEFAULT 'menu',
			http_method VARCHAR(16) NOT NULL DEFAULT '',
			path VARCHAR(255) NOT NULL DEFAULT '',
			sort_order INT NOT NULL DEFAULT 0,
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			description VARCHAR(500) NOT NULL DEFAULT '',
			meta_json TEXT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uq_app_resources_app_code (app_id, code),
			KEY idx_app_resources_app_parent (app_id, parent_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_roles (
			id VARCHAR(64) NOT NULL,
			app_id VARCHAR(64) NOT NULL,
			code VARCHAR(128) NOT NULL,
			name VARCHAR(128) NOT NULL,
			description VARCHAR(500) NOT NULL DEFAULT '',
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uq_app_roles_app_code (app_id, code),
			KEY idx_app_roles_app_id (app_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_role_resources (
			role_id VARCHAR(64) NOT NULL,
			resource_id VARCHAR(64) NOT NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (role_id, resource_id),
			KEY idx_app_role_resources_res (resource_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_role_bindings (
			id VARCHAR(64) NOT NULL,
			app_id VARCHAR(64) NOT NULL,
			role_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(24) NOT NULL,
			subject_id VARCHAR(64) NOT NULL,
			include_sub_departments TINYINT(1) NOT NULL DEFAULT 1,
			created_by VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uq_app_role_binding (app_id, role_id, subject_type, subject_id),
			KEY idx_app_role_bindings_app_subject (app_id, subject_type, subject_id),
			KEY idx_app_role_bindings_role (role_id),
			KEY idx_app_role_bindings_subject (subject_type, subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	return nil
}
