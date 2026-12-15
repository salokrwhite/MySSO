package install

import (
	"database/sql"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/infra/runtimekv"
)

type schemaMetadataSnapshot struct {
	tables  map[string]bool
	columns map[string]bool
	indexes map[string]bool
}

var (
	activeSchemaMetaMu sync.RWMutex
	activeSchemaMeta   *schemaMetadataSnapshot
)

func loadSchemaMetadataSnapshot(db *sql.DB) *schemaMetadataSnapshot {
	snap := &schemaMetadataSnapshot{
		tables:  make(map[string]bool, 32),
		columns: make(map[string]bool, 256),
		indexes: make(map[string]bool, 128),
	}
	if tRows, err := db.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`); err == nil {
		for tRows.Next() {
			var t string
			if tRows.Scan(&t) == nil {
				snap.tables[strings.ToLower(t)] = true
			}
		}
		_ = tRows.Close()
	} else {
		return nil
	}
	if cRows, err := db.Query(`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE()`); err == nil {
		for cRows.Next() {
			var t, c string
			if cRows.Scan(&t, &c) == nil {
				snap.columns[strings.ToLower(t)+"."+strings.ToLower(c)] = true
			}
		}
		_ = cRows.Close()
	} else {
		return nil
	}
	if iRows, err := db.Query(`SELECT DISTINCT table_name, index_name FROM information_schema.statistics WHERE table_schema = DATABASE()`); err == nil {
		for iRows.Next() {
			var t, idx string
			if iRows.Scan(&t, &idx) == nil {
				snap.indexes[strings.ToLower(t)+"."+strings.ToLower(idx)] = true
			}
		}
		_ = iRows.Close()
	} else {
		return nil
	}
	return snap
}

func ApplyRuntimeSettings(db *sql.DB, cfg *config.Config) error {
	if db == nil || cfg == nil {
		return nil
	}
	snap := loadSchemaMetadataSnapshot(db)
	activeSchemaMetaMu.Lock()
	activeSchemaMeta = snap
	activeSchemaMetaMu.Unlock()
	defer func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	}()

	schemaSteps := []func(*sql.DB) error{
		ensureUserGenderColumn,
		ensureUserMFAMethodColumn,
		ensureUserAuthVersionColumn,
		ensureUserFreezeReasonColumn,
		ensureUserDeletionColumns,
		ensureSessionAuthColumns,
		ensureAuthorizationCodeOIDCColumns,
		ensureRefreshTokenRotationColumns,
		ensureCleanupIndexes,
		ensureConsentIndexes,
		ensureDeveloperAccessIndexes,
		ensureEmailLookupIndexes,
		ensureStabilityIndexes,
		ensureVerificationCodesTable,
		ensureAuthChallengesTable,
		ensurePasskeysTable,
		ensureClientAppIconColumn,
		ensureClientAppFrontChannelLogoutColumn,
		ensureClientAppAllowGetSessionLogoutColumn,
		ensureSendLogsTable,
		ensureAppUserAccessStatesTable,
		ensureScopeDefinitionsTable,
		ensureRiskControlTables,
		ensureOrgAndRBACTables,
		ensureOrgAndRBACColumns,
		ensureOrgGroupScaleIndexes,
		ensureGatewayPolicyOrgIDColumn,
		ensureOrganizationDeletionColumns,
		ensureUserNotificationsTable,
		ensureClientAppAccessScopeColumn,
		seedDefaultScopeDefinitions,
		seedBuiltinPlatformRoles,
		ensureOrgGroupsTenantUniqueIndex,
		ensureOrgEmailDomainsTable,
		ensureHighScaleIndexesAndTables,
		ensureTOTPAndMagicLinkSchema,
	}
	for _, step := range schemaSteps {
		if err := step(db); err != nil {
			return err
		}
	}

	exists, err := tableExists(db, "system_settings")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	rows, err := db.Query(`
		SELECT setting_key, setting_value
		FROM system_settings
		WHERE setting_key IN (
			'public_base_url',
			'frontend_base_url',
			'site_name',
			'site_logo_data_url',
			'site_icp_record_number',
			'site_public_security_record_number',
			'oidc_issuer',
			'oidc_first_party_client_id',
			'oidc_first_party_client_secret',
			'oidc_first_party_scope',
			'oidc_auto_approve_client_ids',
			'oidc_auto_approve_redirect_hosts',
			'smtp_host',
			'smtp_port',
			'smtp_username',
			'smtp_password',
			'smtp_from',
			'smtp_force_ssl',
			'smtp_verification_code_ttl_minutes',
			'sms_provider',
			'sms_template_provider',
			'sms_api_base',
			'sms_username',
			'sms_password',
			'sms_signature',
			'sms_login_template',
			'sms_register_template',
			'sms_reset_password_template',
			'sms_bind_phone_template',
			'sms_delete_account_template',
			'aliyun_sms_access_key_id',
			'aliyun_sms_access_key_secret',
			'aliyun_sms_endpoint',
			'aliyun_sms_region_id',
			'aliyun_sms_sign_name',
			'aliyun_sms_login_template_code',
			'aliyun_sms_register_template_code',
			'aliyun_sms_reset_template_code',
			'aliyun_sms_bind_phone_template_code',
			'aliyun_sms_delete_template_code',
			'redis_enabled',
			'redis_addr',
			'redis_username',
			'redis_password',
			'redis_db',
			'redis_tls_enabled',
			'redis_key_prefix'
		)
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	settings := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return err
		}
		settings[key] = value
	}

	if value := strings.TrimSpace(settings["public_base_url"]); value != "" {
		cfg.HTTP.PublicBase = value
	}
	if value := strings.TrimSpace(settings["frontend_base_url"]); value != "" {
		cfg.HTTP.FrontendBase = value
	}
	if value := strings.TrimSpace(settings["oidc_issuer"]); value != "" {
		cfg.OIDC.Issuer = value
	}
	if value := strings.TrimSpace(settings["oidc_first_party_client_id"]); value != "" {
		cfg.OIDC.FirstPartyClientID = value
	}
	if value := strings.TrimSpace(settings["oidc_first_party_client_secret"]); value != "" {
		cfg.OIDC.FirstPartyClientSecret = value
	}
	if value := strings.TrimSpace(settings["oidc_first_party_scope"]); value != "" {
		cfg.OIDC.FirstPartyScope = value
	}
	if value, ok := settings["oidc_auto_approve_client_ids"]; ok {
		cfg.OIDC.AutoApproveClientIDs = splitCSVSetting(value)
	}
	if value, ok := settings["oidc_auto_approve_redirect_hosts"]; ok {
		cfg.OIDC.AutoApproveHosts = splitCSVSetting(value)
	}
	if value := strings.TrimSpace(settings["smtp_host"]); value != "" {
		cfg.SMTP.Host = value
	}
	if value := strings.TrimSpace(settings["smtp_port"]); value != "" {
		cfg.SMTP.Port = value
	}
	if value := strings.TrimSpace(settings["smtp_username"]); value != "" {
		cfg.SMTP.Username = value
	}
	if value := settings["smtp_password"]; value != "" {
		cfg.SMTP.Password = value
	}
	if value := strings.TrimSpace(settings["smtp_from"]); value != "" {
		cfg.SMTP.From = value
	}
	if value := strings.TrimSpace(settings["smtp_force_ssl"]); value != "" {
		if enabled, err := strconv.ParseBool(value); err == nil {
			cfg.SMTP.ForceSSL = enabled
		}
	}
	if value := strings.TrimSpace(settings["smtp_verification_code_ttl_minutes"]); value != "" {
		if minutes, err := strconv.Atoi(value); err == nil && minutes > 0 {
			cfg.SMTP.VerificationCodeTTL = time.Duration(minutes) * time.Minute
		}
	}
	if value := strings.TrimSpace(settings["sms_provider"]); value != "" {
		cfg.SMS.Provider = value
	}
	if value := strings.TrimSpace(settings["sms_template_provider"]); value != "" {
		cfg.SMS.TemplateProvider = value
	}
	if value := strings.TrimSpace(settings["sms_api_base"]); value != "" {
		cfg.SMS.APIBase = value
	}
	if value := strings.TrimSpace(settings["sms_username"]); value != "" {
		cfg.SMS.Username = value
	}
	if value := settings["sms_password"]; value != "" {
		cfg.SMS.Password = value
	}
	if value := strings.TrimSpace(settings["sms_signature"]); value != "" {
		cfg.SMS.Signature = value
	}
	if value := settings["sms_login_template"]; value != "" {
		cfg.SMS.LoginTemplate = value
	}
	if value := settings["sms_register_template"]; value != "" {
		cfg.SMS.RegisterTemplate = value
	}
	if value := settings["sms_reset_password_template"]; value != "" {
		cfg.SMS.ResetPasswordTemplate = value
	}
	if value := settings["sms_bind_phone_template"]; value != "" {
		cfg.SMS.BindPhoneTemplate = value
	}
	if value := settings["sms_delete_account_template"]; value != "" {
		cfg.SMS.DeleteAccountTemplate = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_access_key_id"]); value != "" {
		cfg.SMS.AliyunAccessKeyID = value
	}
	if value := settings["aliyun_sms_access_key_secret"]; value != "" {
		cfg.SMS.AliyunAccessKeySecret = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_endpoint"]); value != "" {
		cfg.SMS.AliyunEndpoint = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_region_id"]); value != "" {
		cfg.SMS.AliyunRegionID = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_sign_name"]); value != "" {
		cfg.SMS.AliyunSignName = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_login_template_code"]); value != "" {
		cfg.SMS.AliyunLoginTemplateCode = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_register_template_code"]); value != "" {
		cfg.SMS.AliyunRegisterTemplateCode = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_reset_template_code"]); value != "" {
		cfg.SMS.AliyunResetTemplateCode = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_bind_phone_template_code"]); value != "" {
		cfg.SMS.AliyunBindPhoneTemplateCode = value
	}
	if value := strings.TrimSpace(settings["aliyun_sms_delete_template_code"]); value != "" {
		cfg.SMS.AliyunDeleteTemplateCode = value
	}
	if value := strings.TrimSpace(settings["redis_enabled"]); value != "" {
		if enabled, err := strconv.ParseBool(value); err == nil {
			cfg.Redis.Enabled = enabled
		}
	}
	if value, ok := settings["redis_addr"]; ok && strings.TrimSpace(value) != "" {
		cfg.Redis.Addr = strings.TrimSpace(value)
	}
	if value, ok := settings["redis_username"]; ok {
		cfg.Redis.Username = strings.TrimSpace(value)
	}
	if value := settings["redis_password"]; value != "" {
		cfg.Redis.Password = value
	}
	if value := strings.TrimSpace(settings["redis_db"]); value != "" {
		if dbIdx, err := strconv.Atoi(value); err == nil && dbIdx >= 0 && dbIdx <= 15 {
			cfg.Redis.DB = dbIdx
		}
	}
	if value := strings.TrimSpace(settings["redis_tls_enabled"]); value != "" {
		if tlsEnabled, err := strconv.ParseBool(value); err == nil {
			cfg.Redis.TLSEnabled = tlsEnabled
		}
	}
	if value := strings.TrimSpace(settings["redis_key_prefix"]); value != "" {
		cfg.Redis.KeyPrefix = value
	}
	if err := runtimekv.Default().Reconfigure(cfg.Redis); err != nil {
		log.Printf("MySSO Redis unavailable at startup (%v); falling back to sharded in-memory backend", err)
	}
	return nil
}

func splitCSVSetting(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
