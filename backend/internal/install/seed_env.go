package install

import (
	"bufio"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/config"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/scopeutil"
)

func seedInitialData(db *sql.DB, req CompleteRequest, cfg config.Config) error {
	now := time.Now().UTC()
	passwordHash, err := security.HashPassword(req.AdminPassword)
	if err != nil {
		return err
	}
	adminID := uuid.NewString()
	if _, err := db.Exec(`
		INSERT INTO users (id, country, gender, email, phone, display_name, password_hash, role, status, freeze_reason, mfa_enabled, mfa_method, mfa_secret, auth_version, last_login_at, last_device_ip, created_at, updated_at)
		VALUES (?, '', '', ?, '', ?, ?, 'admin', 'active', '', ?, '', ?, 1, NULL, '', ?, ?)
	`, adminID, req.AdminEmail, req.AdminDisplayName, passwordHash, false, "", now, now); err != nil {
		return fmt.Errorf("create admin: %w", err)
	}
	if err := seedDefaultScopeDefinitions(db); err != nil {
		return err
	}
	if err := seedBuiltinPlatformRoles(db); err != nil {
		return fmt.Errorf("seed builtin platform roles: %w", err)
	}
	if _, err := db.Exec(`
		INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
		SELECT ?, 'platform', '', 'user', ?, r.id, ?
		FROM roles r
		WHERE r.scope = 'platform' AND r.org_id = '' AND r.code = 'platform_super_admin'
		LIMIT 1
	`, "rb_init_"+adminID, adminID, now); err != nil {
		return fmt.Errorf("bind initial super admin role: %w", err)
	}
	initialSettings := []struct {
		key   string
		value string
	}{
		{"installed", "true"},
		{"installed_at", now.Format(time.RFC3339)},
		{"public_base_url", req.PublicBaseURL},
		{"site_name", appdefaults.DefaultSiteName},
		{"allow_user_registration", strconv.FormatBool(appdefaults.DefaultAllowUserRegistration)},
		{"site_logo_data_url", appdefaults.DefaultSiteLogoDataURL},
		{"site_icp_record_number", appdefaults.DefaultSiteICPRecordNumber},
		{"site_public_security_record_number", appdefaults.DefaultSitePublicSecurityRecordNumber},
		{"home_page_announcement_enabled", strconv.FormatBool(appdefaults.DefaultHomePageAnnouncementEnabled)},
		{"home_page_announcement_content", appdefaults.DefaultHomePageAnnouncementContent},
		{"user_center_announcement_enabled", strconv.FormatBool(appdefaults.DefaultUserCenterAnnouncementEnabled)},
		{"user_center_announcement_content", appdefaults.DefaultUserCenterAnnouncementContent},
		{"developer_announcement_enabled", strconv.FormatBool(appdefaults.DefaultDeveloperAnnouncementEnabled)},
		{"developer_announcement_content", appdefaults.DefaultDeveloperAnnouncementContent},
		{"frontend_base_url", cfg.HTTP.FrontendBase},
		{"oidc_first_party_client_id", cfg.OIDC.FirstPartyClientID},
		{"oidc_first_party_client_secret", cfg.OIDC.FirstPartyClientSecret},
		{"oidc_first_party_scope", cfg.OIDC.FirstPartyScope},
		{"oidc_auto_approve_client_ids", appdefaults.DefaultOIDCAutoApproveClientIDs},
		{"oidc_auto_approve_redirect_hosts", appdefaults.DefaultOIDCAutoApproveRedirectHosts},
		{"oidc_issuer", req.Issuer},
		{"smtp_host", cfg.SMTP.Host},
		{"smtp_port", cfg.SMTP.Port},
		{"smtp_username", cfg.SMTP.Username},
		{"smtp_password", cfg.SMTP.Password},
		{"smtp_from", cfg.SMTP.From},
		{"smtp_force_ssl", strconv.FormatBool(cfg.SMTP.ForceSSL)},
		{"smtp_verification_code_ttl_minutes", strconv.Itoa(int(cfg.SMTP.VerificationCodeTTL.Minutes()))},
		{"smtp_verification_code_cooldown_seconds", strconv.Itoa(appdefaults.DefaultVerificationCodeCooldownSeconds)},
		{"email_verification_code_daily_limit", strconv.Itoa(appdefaults.DefaultEmailVerificationCodeDailyLimit)},
		{"sms_verification_code_daily_limit", strconv.Itoa(appdefaults.DefaultSMSVerificationCodeDailyLimit)},
		{"developer_managed_users_search_window_seconds", strconv.Itoa(appdefaults.DefaultDeveloperManagedUsersSearchWindow)},
		{"developer_managed_users_search_limit", strconv.Itoa(appdefaults.DefaultDeveloperManagedUsersSearchLimit)},
		{"captcha_image_rate_limit_per_minute", strconv.Itoa(appdefaults.DefaultCaptchaImageRateLimitPerMinute)},
		{"captcha_precheck_rate_limit_per_minute", strconv.Itoa(appdefaults.DefaultCaptchaPrecheckRateLimitPerMinute)},
		{"captcha_target_rate_limit_per_minute", strconv.Itoa(appdefaults.DefaultCaptchaTargetRateLimitPerMinute)},
		{"login_code_subject_template", appdefaults.DefaultLoginCodeSubjectTemplate},
		{"login_code_body_template", appdefaults.DefaultLoginCodeBodyTemplate},
		{"login_code_subject_template_en", appdefaults.DefaultLoginCodeSubjectTemplateEN},
		{"login_code_body_template_en", appdefaults.DefaultLoginCodeBodyTemplateEN},
		{"register_code_subject_template", appdefaults.DefaultRegisterCodeSubjectTemplate},
		{"register_code_body_template", appdefaults.DefaultRegisterCodeBodyTemplate},
		{"register_code_subject_template_en", appdefaults.DefaultRegisterCodeSubjectTemplateEN},
		{"register_code_body_template_en", appdefaults.DefaultRegisterCodeBodyTemplateEN},
		{"reset_password_code_subject_template", appdefaults.DefaultResetPasswordCodeSubjectTemplate},
		{"reset_password_code_body_template", appdefaults.DefaultResetPasswordCodeBodyTemplate},
		{"reset_password_code_subject_template_en", appdefaults.DefaultResetPasswordCodeSubjectTemplateEN},
		{"reset_password_code_body_template_en", appdefaults.DefaultResetPasswordCodeBodyTemplateEN},
		{"delete_account_code_subject_template", appdefaults.DefaultDeleteAccountCodeSubjectTemplate},
		{"delete_account_code_body_template", appdefaults.DefaultDeleteAccountCodeBodyTemplate},
		{"delete_account_code_subject_template_en", appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN},
		{"delete_account_code_body_template_en", appdefaults.DefaultDeleteAccountCodeBodyTemplateEN},
		{"change_email_code_subject_template", appdefaults.DefaultChangeEmailCodeSubjectTemplate},
		{"change_email_code_body_template", appdefaults.DefaultChangeEmailCodeBodyTemplate},
		{"change_email_code_subject_template_en", appdefaults.DefaultChangeEmailCodeSubjectTemplateEN},
		{"change_email_code_body_template_en", appdefaults.DefaultChangeEmailCodeBodyTemplateEN},
		{"magic_link_subject_template", appdefaults.DefaultMagicLinkSubjectTemplate},
		{"magic_link_body_template", appdefaults.DefaultMagicLinkBodyTemplate},
		{"magic_link_subject_template_en", appdefaults.DefaultMagicLinkSubjectTemplateEN},
		{"magic_link_body_template_en", appdefaults.DefaultMagicLinkBodyTemplateEN},
		{"sms_provider", appdefaults.DefaultSMSProvider},
		{"sms_template_provider", appdefaults.DefaultSMSTemplateProvider},
		{"sms_api_base", appdefaults.DefaultSMSAPIBase},
		{"sms_username", ""},
		{"sms_password", ""},
		{"sms_signature", appdefaults.DefaultSMSSignature},
		{"sms_login_template", appdefaults.DefaultSMSLoginTemplate},
		{"sms_register_template", appdefaults.DefaultSMSRegisterTemplate},
		{"sms_reset_password_template", appdefaults.DefaultSMSResetPasswordTemplate},
		{"sms_bind_phone_template", appdefaults.DefaultSMSBindPhoneTemplate},
		{"sms_delete_account_template", appdefaults.DefaultSMSDeleteAccountTemplate},
		{"aliyun_sms_access_key_id", ""},
		{"aliyun_sms_access_key_secret", ""},
		{"aliyun_sms_endpoint", appdefaults.DefaultAliyunSMSEndpoint},
		{"aliyun_sms_region_id", appdefaults.DefaultAliyunSMSRegionID},
		{"aliyun_sms_sign_name", appdefaults.DefaultAliyunSMSSignName},
		{"aliyun_sms_login_template_code", appdefaults.DefaultAliyunSMSLoginTemplateCode},
		{"aliyun_sms_register_template_code", appdefaults.DefaultAliyunSMSRegisterTemplateCode},
		{"aliyun_sms_reset_template_code", appdefaults.DefaultAliyunSMSResetTemplateCode},
		{"aliyun_sms_bind_phone_template_code", appdefaults.DefaultAliyunSMSBindPhoneTemplateCode},
		{"aliyun_sms_delete_template_code", appdefaults.DefaultAliyunSMSDeleteTemplateCode},
	}
	for _, item := range initialSettings {
		if err := upsertSetting(db, item.key, item.value, now); err != nil {
			return err
		}
	}
	appID := uuid.NewString()
	hashedFirstPartySecret, err := security.HashPassword(cfg.OIDC.FirstPartyClientSecret)
	if err != nil {
		return fmt.Errorf("hash first-party client secret: %w", err)
	}
	redirectURIsJSON, _ := json.Marshal([]string{strings.TrimRight(cfg.HTTP.FrontendBase, "/") + "/callback"})
	postLogoutURIsJSON, _ := json.Marshal([]string{strings.TrimRight(cfg.HTTP.FrontendBase, "/") + "/login"})
	scopesJSON, _ := json.Marshal(strings.Fields(strings.TrimSpace(cfg.OIDC.FirstPartyScope)))
	if _, err := db.Exec(`
		INSERT INTO client_apps (id, owner_user_id, org_id, name, icon_url, client_id, client_secret, description, frontchannel_logout_uri, allow_get_session_logout, redirect_uris_json, post_logout_redirect_uris_json, scopes_json, status, review_comment, created_at, updated_at)
		VALUES (?, ?, '', ?, '', ?, ?, ?, '', 0, ?, ?, ?, 'approved', '', ?, ?)
	`, appID, appdefaults.FirstPartyClientOwnerID, appdefaults.FirstPartyWebPortalName, cfg.OIDC.FirstPartyClientID, hashedFirstPartySecret, appdefaults.FirstPartyWebPortalDescription, string(redirectURIsJSON), string(postLogoutURIsJSON), string(scopesJSON), now, now); err != nil {
		return fmt.Errorf("create first-party app: %w", err)
	}
	return nil
}

func upsertSetting(db *sql.DB, key, value string, updatedAt time.Time) error {
	_, err := db.Exec(`
		INSERT INTO system_settings (setting_key, setting_value, updated_at)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE setting_value = VALUES(setting_value), updated_at = VALUES(updated_at)
	`, key, value, updatedAt)
	return err
}

func formatSafeEnvValue(key, raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n\x00") {
		return "", fmt.Errorf("invalid control character in configuration value for %s", key)
	}
	if raw == "" {
		return "", nil
	}
	needsQuote := strings.HasPrefix(raw, " ") ||
		strings.HasSuffix(raw, " ") ||
		strings.ContainsAny(raw, "#\"'\t$\\")
	if !needsQuote {
		return raw, nil
	}
	// Single-quoted values in godotenv suppress $VAR expansion and have no trailing-backslash escape bug.
	if !strings.Contains(raw, "'") {
		return "'" + raw + "'", nil
	}
	// Fallback when literal single quote is present: reject unescaped variable tokens or trailing odd hazard;
	// append no trailing backslash hazard because every '\' becomes '\\', and avoid godotenv's prevChar=='\\' bug
	// when value ends with '\' by rejecting trailing backslash on values that also contain single quotes.
	if strings.HasSuffix(raw, `\`) {
		return "", fmt.Errorf("configuration value for %s cannot combine single quotes with a trailing backslash", key)
	}
	escaped := strings.ReplaceAll(raw, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, `$`, `\$`)
	return `"` + escaped + `"`, nil
}

func writeEnvFile(req CompleteRequest, cfg config.Config) error {
	envPath := filepath.Join(".env")
	databaseURL := buildDatabaseURL(req.DB)
	lines := map[string]string{
		"INSTALL_ENABLED":               "false",
		"HTTP_ADDR":                     sdefault(strings.TrimSpace(cfg.HTTP.Addr), ":8080"),
		"HTTP_TRUSTED_PROXIES":          strings.Join(cfg.HTTP.TrustedProxies, ","),
		"DEVICE_COOKIE_SECRET":          cfg.HTTP.DeviceCookieSecret,
		"DB_DRIVER":                     req.DB.Driver,
		"DATABASE_URL":                  databaseURL,
		"DB_MAX_OPEN_CONNS":             strconv.Itoa(positiveIntOrDefault(cfg.DB.MaxOpenConns, config.DefaultDBMaxOpenConns)),
		"DB_MAX_IDLE_CONNS":             strconv.Itoa(positiveIntOrDefault(cfg.DB.MaxIdleConns, config.DefaultDBMaxIdleConns)),
		"DB_CONN_MAX_IDLE_TIME_SECONDS": strconv.Itoa(positiveIntOrDefault(cfg.DB.ConnMaxIdleTimeSeconds, config.DefaultDBConnMaxIdleTimeSeconds)),
		"DB_CONN_MAX_LIFETIME_SECONDS":  strconv.Itoa(positiveIntOrDefault(cfg.DB.ConnMaxLifetimeSeconds, config.DefaultDBConnMaxLifetimeSeconds)),
	}
	order := []string{
		"INSTALL_ENABLED",
		"HTTP_ADDR",
		"HTTP_TRUSTED_PROXIES",
		"DEVICE_COOKIE_SECRET",
		"DB_DRIVER",
		"DATABASE_URL",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_IDLE_TIME_SECONDS",
		"DB_CONN_MAX_LIFETIME_SECONDS",
	}
	builder := strings.Builder{}
	for _, key := range order {
		formattedVal, err := formatSafeEnvValue(key, lines[key])
		if err != nil {
			return err
		}
		builder.WriteString(key)
		builder.WriteString("=")
		builder.WriteString(formattedVal)
		builder.WriteString("\n")
	}
	return os.WriteFile(envPath, []byte(builder.String()), 0600)
}

func positiveIntOrDefault(val, fallback int) int {
	if val <= 0 {
		return fallback
	}
	return val
}

func ensureSigningKeyMaterial(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("missing install runtime config")
	}
	if strings.TrimSpace(cfg.OIDC.SigningPrivateKeyPEM) != "" {
		return nil
	}
	path := strings.TrimSpace(cfg.OIDC.SigningPrivateKeyPath)
	if path == "" {
		path = filepath.Join("data", "oidc_signing_key.pem")
		cfg.OIDC.SigningPrivateKeyPath = path
	}
	return crypto.EnsureRSAPrivateKeyFile(path)
}

func generateEnvSecret(byteLength int) (string, error) {
	buf := make([]byte, byteLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func buildInstallRuntimeConfig(base config.Config, req CompleteRequest) (config.Config, error) {
	cfg := base
	mergedDB := req.DB
	if mergedDB.MaxOpenConns <= 0 {
		mergedDB.MaxOpenConns = base.DB.MaxOpenConns
	}
	if mergedDB.MaxIdleConns <= 0 {
		mergedDB.MaxIdleConns = base.DB.MaxIdleConns
	}
	if mergedDB.ConnMaxIdleTimeSeconds <= 0 {
		mergedDB.ConnMaxIdleTimeSeconds = base.DB.ConnMaxIdleTimeSeconds
	}
	if mergedDB.ConnMaxLifetimeSeconds <= 0 {
		mergedDB.ConnMaxLifetimeSeconds = base.DB.ConnMaxLifetimeSeconds
	}
	cfg.DB = mergedDB
	cfg.HTTP.PublicBase = strings.TrimSpace(req.PublicBaseURL)
	cfg.HTTP.FrontendBase = strings.TrimSpace(req.FrontendBaseURL)
	cfg.OIDC.Issuer = strings.TrimSpace(req.Issuer)
	if requiresGeneratedSecret(cfg.HTTP.DeviceCookieSecret) {
		deviceSecret, err := generateEnvSecret(32)
		if err != nil {
			return config.Config{}, err
		}
		cfg.HTTP.DeviceCookieSecret = deviceSecret
	}
	if strings.TrimSpace(cfg.OIDC.FirstPartyClientID) == "" {
		cfg.OIDC.FirstPartyClientID = appdefaults.DefaultFirstPartyClientID
	}
	if strings.TrimSpace(cfg.OIDC.FirstPartyScope) == "" {
		cfg.OIDC.FirstPartyScope = appdefaults.DefaultFirstPartyScope
	}
	if requiresGeneratedSecret(cfg.OIDC.FirstPartyClientSecret) {
		clientSecret, err := generateEnvSecret(32)
		if err != nil {
			return config.Config{}, err
		}
		cfg.OIDC.FirstPartyClientSecret = clientSecret
	}
	return cfg, nil
}

func requiresGeneratedSecret(value string) bool {
	return strings.TrimSpace(value) == "" || config.IsWeakPlaceholderSecret(value)
}

func isAllowedInstallDBHost(host string, allowedHosts []string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(host))
	if trimmed == "" {
		return false
	}
	for _, item := range allowedHosts {
		if strings.EqualFold(strings.TrimSpace(item), trimmed) {
			return true
		}
	}
	return false
}

func (s *Service) validateInstallDBTarget(dbCfg config.DBConfig) error {
	host := strings.ToLower(strings.TrimSpace(dbCfg.Host))
	rawURL := strings.TrimSpace(dbCfg.URL)
	if host == "" && rawURL == "" {
		return fmt.Errorf("database host is required")
	}
	allowedHosts := s.cfg.Install.AllowedDBHosts
	if len(allowedHosts) == 0 {
		allowedHosts = []string{"127.0.0.1", "localhost", "::1"}
	}
	if rawURL != "" {
		parsed, err := url.Parse(rawURL)
		if err != nil || !strings.EqualFold(parsed.Scheme, "mysql") {
			return fmt.Errorf("invalid database url")
		}
		if !isAllowedInstallDBHost(parsed.Hostname(), allowedHosts) {
			return fmt.Errorf("database host is not allowed during installation")
		}
	}
	if host != "" && !isAllowedInstallDBHost(host, allowedHosts) {
		return fmt.Errorf("database host is not allowed during installation")
	}
	if _, err := dbCfg.DSN(); err != nil {
		return err
	}
	return nil
}

func buildDatabaseURL(cfg config.DBConfig) string {
	if strings.TrimSpace(cfg.URL) != "" {
		return cfg.URL
	}
	charset := sdefault(cfg.Charset, "utf8mb4")
	userInfo := url.UserPassword(cfg.User, cfg.Password).String()
	hostPort := net.JoinHostPort(strings.TrimSpace(cfg.Host), sdefault(strings.TrimSpace(cfg.Port), "3306"))
	return fmt.Sprintf("mysql://%s@%s/%s?charset=%s",
		userInfo,
		hostPort,
		url.PathEscape(cfg.Name),
		url.QueryEscape(charset),
	)
}

func splitSQLStatements(content string) []string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	statements := []string{}
	var current strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		current.WriteString(line)
		current.WriteString("\n")
		if strings.HasSuffix(strings.TrimSpace(line), ";") {
			statements = append(statements, strings.TrimSuffix(strings.TrimSpace(current.String()), ";"))
			current.Reset()
		}
	}
	if strings.TrimSpace(current.String()) != "" {
		statements = append(statements, strings.TrimSpace(current.String()))
	}
	return statements
}

func seedDefaultScopeDefinitions(db *sql.DB) error {
	now := time.Now().UTC()
	for _, item := range scopeutil.DefaultScopeDefinitions() {
		if _, err := db.Exec(`
			INSERT IGNORE INTO scope_definitions (scope_key, display_name, description, enabled, developer_selectable, is_system, updated_at)
			VALUES (?, ?, ?, 1, ?, 1, ?)
		`, item.Key, item.DisplayName, item.Description, item.DeveloperSelectable, now); err != nil {
			return err
		}
	}
	return nil
}

func seedBuiltinPlatformRoles(db *sql.DB) error {
	now := time.Now().UTC()
	type roleSeed struct {
		id          string
		code        string
		name        string
		description string
		perms       []string
	}
	seeds := []roleSeed{
		{
			id:          "role_platform_super_admin",
			code:        domain.RoleCodePlatformSuperAdmin,
			name:        "Super Administrator",
			description: "Full access to all platform governance, security, RBAC, and organization features.",
			perms:       []string{domain.PermPlatformWildcard},
		},
		{
			id:          "role_platform_security_admin",
			code:        domain.RoleCodePlatformSecurityAdmin,
			name:        "Security & Audit Administrator",
			description: "Manage risk control, IP blacklist, audit logs, and send logs.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformRiskRead,
				domain.PermPlatformRiskWrite,
				domain.PermPlatformAuditRead,
				domain.PermPlatformSendLogsRead,
			},
		},
		{
			id:          "role_platform_app_reviewer",
			code:        domain.RoleCodePlatformAppReviewer,
			name:        "Application Reviewer",
			description: "Review, approve, reject, or disable OIDC client applications.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformAppsRead,
				domain.PermPlatformAppsReview,
			},
		},
		{
			id:          "role_platform_user_operator",
			code:        domain.RoleCodePlatformUserOperator,
			name:        "User Operations Administrator",
			description: "Inspect users, freeze/unfreeze accounts, and manage user security policies.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformUsersRead,
				domain.PermPlatformUsersWrite,
			},
		},
	}

	for _, seed := range seeds {
		permsJSON, _ := json.Marshal(seed.perms)
		var existingID string
		err := db.QueryRow(
			`SELECT id FROM roles WHERE scope = 'platform' AND org_id = '' AND code = ? LIMIT 1`,
			seed.code,
		).Scan(&existingID)
		if err == sql.ErrNoRows {
			if _, err := db.Exec(`
				INSERT INTO roles (id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at)
				VALUES (?, 'platform', '', ?, ?, ?, 1, 'all', ?, ?, ?)
			`, seed.id, seed.code, seed.name, seed.description, string(permsJSON), now, now); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func sdefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
