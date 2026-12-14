package install

import (
	"bufio"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/config"
	"mysso/backend/internal/security"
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
		strings.ContainsAny(raw, "#\"'\t")
	if !needsQuote {
		return raw, nil
	}
	escaped := strings.ReplaceAll(raw, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`, nil
}

func writeEnvFile(req CompleteRequest, cfg config.Config) error {
	envPath := filepath.Join(".env")
	databaseURL := buildDatabaseURL(req.DB)
	lines := map[string]string{
		"INSTALL_ENABLED":                     "false",
		"HTTP_ADDR":                           sdefault(strings.TrimSpace(cfg.HTTP.Addr), ":8080"),
		"HTTP_TRUSTED_PROXIES":                strings.Join(cfg.HTTP.TrustedProxies, ","),
		"PUBLIC_BASE_URL":                     req.PublicBaseURL,
		"FRONTEND_BASE_URL":                   cfg.HTTP.FrontendBase,
		"DEVICE_COOKIE_SECRET":                cfg.HTTP.DeviceCookieSecret,
		"OIDC_ISSUER":                         req.Issuer,
		"OIDC_AUTH_CODE_TTL_MINUTES":          "5",
		"OIDC_ACCESS_TOKEN_TTL_MINUTES":       "15",
		"OIDC_REFRESH_TOKEN_TTL_HOURS":        "24",
		"OIDC_SIGNING_KEY_ID":                 sdefault(strings.TrimSpace(cfg.OIDC.DefaultSigningKeyID), "default-rsa-key"),
		"OIDC_SIGNING_PRIVATE_KEY_PATH":       sdefault(strings.TrimSpace(cfg.OIDC.SigningPrivateKeyPath), "data/oidc_signing_key.pem"),
		"OIDC_SIGNING_PRIVATE_KEY_PEM":        "",
		"OIDC_ADDITIONAL_VERIFY_KEY_IDS":      strings.Join(cfg.OIDC.AdditionalVerifyKeyIDs, ","),
		"OIDC_ADDITIONAL_VERIFY_KEY_PATHS":    strings.Join(cfg.OIDC.AdditionalVerifyKeyPaths, ","),
		"OIDC_DEFAULT_AUDIENCE":               sdefault(strings.TrimSpace(cfg.OIDC.DefaultAudience), "mysso-resource"),
		"OIDC_FIRST_PARTY_CLIENT_ID":          cfg.OIDC.FirstPartyClientID,
		"OIDC_FIRST_PARTY_CLIENT_SECRET":      cfg.OIDC.FirstPartyClientSecret,
		"OIDC_FIRST_PARTY_SCOPE":              cfg.OIDC.FirstPartyScope,
		"OIDC_AUTO_APPROVE_CLIENT_IDS":        strings.Join(cfg.OIDC.AutoApproveClientIDs, ","),
		"OIDC_AUTO_APPROVE_REDIRECT_HOSTS":    strings.Join(cfg.OIDC.AutoApproveHosts, ","),
		"DB_DRIVER":                           req.DB.Driver,
		"DATABASE_URL":                        databaseURL,
		"SMTP_HOST":                           "",
		"SMTP_PORT":                           appdefaults.DefaultSMTPPort,
		"SMTP_USERNAME":                       "",
		"SMTP_PASSWORD":                       "",
		"SMTP_FROM":                           "",
		"SMTP_FORCE_SSL":                      "false",
		"SMTP_VERIFICATION_CODE_TTL_MINUTES":  strconv.Itoa(appdefaults.DefaultVerificationCodeTTLMinutes),
		"SMS_PROVIDER":                        appdefaults.DefaultSMSProvider,
		"SMS_TEMPLATE_PROVIDER":               appdefaults.DefaultSMSTemplateProvider,
		"SMS_API_BASE":                        appdefaults.DefaultSMSAPIBase,
		"SMS_USERNAME":                        "",
		"SMS_PASSWORD":                        "",
		"SMS_SIGNATURE":                       appdefaults.DefaultSMSSignature,
		"SMS_LOGIN_TEMPLATE":                  appdefaults.DefaultSMSLoginTemplate,
		"SMS_REGISTER_TEMPLATE":               appdefaults.DefaultSMSRegisterTemplate,
		"SMS_RESET_PASSWORD_TEMPLATE":         appdefaults.DefaultSMSResetPasswordTemplate,
		"SMS_BIND_PHONE_TEMPLATE":             appdefaults.DefaultSMSBindPhoneTemplate,
		"SMS_DELETE_ACCOUNT_TEMPLATE":         appdefaults.DefaultSMSDeleteAccountTemplate,
		"ALIYUN_SMS_ACCESS_KEY_ID":            "",
		"ALIYUN_SMS_ACCESS_KEY_SECRET":        "",
		"ALIYUN_SMS_ENDPOINT":                 appdefaults.DefaultAliyunSMSEndpoint,
		"ALIYUN_SMS_REGION_ID":                appdefaults.DefaultAliyunSMSRegionID,
		"ALIYUN_SMS_SIGN_NAME":                appdefaults.DefaultAliyunSMSSignName,
		"ALIYUN_SMS_LOGIN_TEMPLATE_CODE":      appdefaults.DefaultAliyunSMSLoginTemplateCode,
		"ALIYUN_SMS_REGISTER_TEMPLATE_CODE":   appdefaults.DefaultAliyunSMSRegisterTemplateCode,
		"ALIYUN_SMS_RESET_TEMPLATE_CODE":      appdefaults.DefaultAliyunSMSResetTemplateCode,
		"ALIYUN_SMS_BIND_PHONE_TEMPLATE_CODE": appdefaults.DefaultAliyunSMSBindPhoneTemplateCode,
		"ALIYUN_SMS_DELETE_TEMPLATE_CODE":     appdefaults.DefaultAliyunSMSDeleteTemplateCode,
		"IP2REGION_IPV4_XDB":                  sdefault(strings.TrimSpace(cfg.Risk.IP2RegionIPv4Path), "data/geoip/ip2region_v4.xdb"),
		"IP2REGION_IPV6_XDB":                  sdefault(strings.TrimSpace(cfg.Risk.IP2RegionIPv6Path), "data/geoip/ip2region_v6.xdb"),
	}
	order := []string{
		"INSTALL_ENABLED",
		"HTTP_ADDR",
		"HTTP_TRUSTED_PROXIES",
		"PUBLIC_BASE_URL",
		"FRONTEND_BASE_URL",
		"DEVICE_COOKIE_SECRET",
		"OIDC_ISSUER",
		"OIDC_AUTH_CODE_TTL_MINUTES",
		"OIDC_ACCESS_TOKEN_TTL_MINUTES",
		"OIDC_REFRESH_TOKEN_TTL_HOURS",
		"OIDC_SIGNING_KEY_ID",
		"OIDC_SIGNING_PRIVATE_KEY_PATH",
		"OIDC_SIGNING_PRIVATE_KEY_PEM",
		"OIDC_ADDITIONAL_VERIFY_KEY_IDS",
		"OIDC_ADDITIONAL_VERIFY_KEY_PATHS",
		"OIDC_DEFAULT_AUDIENCE",
		"OIDC_FIRST_PARTY_CLIENT_ID",
		"OIDC_FIRST_PARTY_CLIENT_SECRET",
		"OIDC_FIRST_PARTY_SCOPE",
		"OIDC_AUTO_APPROVE_CLIENT_IDS",
		"OIDC_AUTO_APPROVE_REDIRECT_HOSTS",
		"DB_DRIVER",
		"DATABASE_URL",
		"SMTP_HOST",
		"SMTP_PORT",
		"SMTP_USERNAME",
		"SMTP_PASSWORD",
		"SMTP_FROM",
		"SMTP_FORCE_SSL",
		"SMTP_VERIFICATION_CODE_TTL_MINUTES",
		"SMS_PROVIDER",
		"SMS_TEMPLATE_PROVIDER",
		"SMS_API_BASE",
		"SMS_USERNAME",
		"SMS_PASSWORD",
		"SMS_SIGNATURE",
		"SMS_LOGIN_TEMPLATE",
		"SMS_REGISTER_TEMPLATE",
		"SMS_RESET_PASSWORD_TEMPLATE",
		"SMS_BIND_PHONE_TEMPLATE",
		"SMS_DELETE_ACCOUNT_TEMPLATE",
		"ALIYUN_SMS_ACCESS_KEY_ID",
		"ALIYUN_SMS_ACCESS_KEY_SECRET",
		"ALIYUN_SMS_ENDPOINT",
		"ALIYUN_SMS_REGION_ID",
		"ALIYUN_SMS_SIGN_NAME",
		"ALIYUN_SMS_LOGIN_TEMPLATE_CODE",
		"ALIYUN_SMS_REGISTER_TEMPLATE_CODE",
		"ALIYUN_SMS_RESET_TEMPLATE_CODE",
		"ALIYUN_SMS_BIND_PHONE_TEMPLATE_CODE",
		"ALIYUN_SMS_DELETE_TEMPLATE_CODE",
		"IP2REGION_IPV4_XDB",
		"IP2REGION_IPV6_XDB",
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

	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat OIDC signing private key file: %w", err)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("generate OIDC signing private key: %w", err)
	}
	encodedKey, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("marshal OIDC signing private key: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create OIDC signing key directory: %w", err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: encodedKey,
	}), 0600); err != nil {
		return fmt.Errorf("write OIDC signing private key file: %w", err)
	}
	return nil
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
	cfg.DB = req.DB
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
	value = strings.ToLower(strings.TrimSpace(value))
	return value == "" || value == "demo-secret" || value == "123456" || strings.Contains(value, "change-me")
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
	return fmt.Sprintf("mysql://%s@%s:%s/%s?charset=%s",
		userInfo,
		cfg.Host,
		cfg.Port,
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

func sdefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
