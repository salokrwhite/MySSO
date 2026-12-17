package settings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/captcha"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/loginpolicy"
	"mysso/backend/internal/service/common/orgdomain"
)

type runtimeRedisFingerprintPayload struct {
	RedisEnabled    bool   `json:"redis_enabled"`
	RedisAddr       string `json:"redis_addr"`
	RedisUsername   string `json:"redis_username"`
	RedisPassword   string `json:"redis_password"`
	RedisDB         int    `json:"redis_db"`
	RedisTLSEnabled bool   `json:"redis_tls_enabled"`
	RedisKeyPrefix  string `json:"redis_key_prefix"`
}

type runtimeSenderFingerprintPayload struct {
	SMTPHost                      string `json:"smtp_host"`
	SMTPPort                      string `json:"smtp_port"`
	SMTPUsername                  string `json:"smtp_username"`
	SMTPPassword                  string `json:"smtp_password"`
	SMTPFrom                      string `json:"smtp_from"`
	SMTPForceSSL                  bool   `json:"smtp_force_ssl"`
	SMTPVerificationCodeTTLMinute int    `json:"smtp_verification_code_ttl_minute"`

	SMSProvider                    string `json:"sms_provider"`
	SMSAPIBase                     string `json:"sms_api_base"`
	SMSUsername                    string `json:"sms_username"`
	SMSPassword                    string `json:"sms_password"`
	SMSSignature                   string `json:"sms_signature"`
	AliyunSMSAccessKeyID           string `json:"aliyun_sms_access_key_id"`
	AliyunSMSAccessKeySecret       string `json:"aliyun_sms_access_key_secret"`
	AliyunSMSEndpoint              string `json:"aliyun_sms_endpoint"`
	AliyunSMSRegionID              string `json:"aliyun_sms_region_id"`
	AliyunSMSSignName              string `json:"aliyun_sms_sign_name"`
	AliyunSMSLoginTemplateCode     string `json:"aliyun_sms_login_template_code"`
	AliyunSMSRegisterTemplateCode  string `json:"aliyun_sms_register_template_code"`
	AliyunSMSResetTemplateCode     string `json:"aliyun_sms_reset_template_code"`
	AliyunSMSBindPhoneTemplateCode string `json:"aliyun_sms_bind_phone_template_code"`
	AliyunSMSDeleteTemplateCode    string `json:"aliyun_sms_delete_template_code"`
}

func normalizeSMSTemplateProvider(raw string) string {
	switch v := strings.ToLower(strings.TrimSpace(raw)); v {
	case "disabled", "smsbao", "aliyun":
		return v
	default:
		return appdefaults.DefaultSMSTemplateProvider
	}
}

func hashFingerprintPayload(v any) string {
	encoded, err := json.Marshal(v)
	if err != nil {
		encoded = []byte(fmt.Sprintf("%+v", v))
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func computeRedisRuntimeFingerprint(sys SystemSettings, redisPass string) string {
	return hashFingerprintPayload(runtimeRedisFingerprintPayload{
		RedisEnabled:    sys.RedisEnabled,
		RedisAddr:       strings.TrimSpace(sys.RedisAddr),
		RedisUsername:   strings.TrimSpace(sys.RedisUsername),
		RedisPassword:   redisPass,
		RedisDB:         sys.RedisDB,
		RedisTLSEnabled: sys.RedisTLSEnabled,
		RedisKeyPrefix:  sys.RedisKeyPrefix,
	})
}

func computeDeliverySenderFingerprint(sys SystemSettings, smtpPass, smsPass, aliyunSecret string) string {
	return hashFingerprintPayload(runtimeSenderFingerprintPayload{
		SMTPHost:                       strings.TrimSpace(sys.SMTPHost),
		SMTPPort:                       strings.TrimSpace(sys.SMTPPort),
		SMTPUsername:                   strings.TrimSpace(sys.SMTPUsername),
		SMTPPassword:                   smtpPass,
		SMTPFrom:                       strings.TrimSpace(sys.SMTPFrom),
		SMTPForceSSL:                   sys.SMTPForceSSL,
		SMTPVerificationCodeTTLMinute:  sys.SMTPVerificationCodeTTLMinute,
		SMSProvider:                    strings.TrimSpace(sys.SMSProvider),
		SMSAPIBase:                     strings.TrimSpace(sys.SMSAPIBase),
		SMSUsername:                    strings.TrimSpace(sys.SMSUsername),
		SMSPassword:                    smsPass,
		SMSSignature:                   strings.TrimSpace(sys.SMSSignature),
		AliyunSMSAccessKeyID:           strings.TrimSpace(sys.AliyunSMSAccessKeyID),
		AliyunSMSAccessKeySecret:       aliyunSecret,
		AliyunSMSEndpoint:              strings.TrimSpace(sys.AliyunSMSEndpoint),
		AliyunSMSRegionID:              strings.TrimSpace(sys.AliyunSMSRegionID),
		AliyunSMSSignName:              strings.TrimSpace(sys.AliyunSMSSignName),
		AliyunSMSLoginTemplateCode:     strings.TrimSpace(sys.AliyunSMSLoginTemplateCode),
		AliyunSMSRegisterTemplateCode:  strings.TrimSpace(sys.AliyunSMSRegisterTemplateCode),
		AliyunSMSResetTemplateCode:     strings.TrimSpace(sys.AliyunSMSResetTemplateCode),
		AliyunSMSBindPhoneTemplateCode: strings.TrimSpace(sys.AliyunSMSBindPhoneTemplateCode),
		AliyunSMSDeleteTemplateCode:    strings.TrimSpace(sys.AliyunSMSDeleteTemplateCode),
	})
}

func combineRuntimeFingerprints(redisFP, deliveryFP string) string {
	sum := sha256.Sum256([]byte(redisFP + ":" + deliveryFP))
	return hex.EncodeToString(sum[:])
}

func computeRuntimeDeliveryFingerprint(sys SystemSettings, smtpPass, smsPass, aliyunSecret, redisPass string) string {
	redisFP := computeRedisRuntimeFingerprint(sys, redisPass)
	deliveryFP := computeDeliverySenderFingerprint(sys, smtpPass, smsPass, aliyunSecret)
	return combineRuntimeFingerprints(redisFP, deliveryFP)
}

func (s *SettingsService) loadSystemSettingsBundleFromStore() (*cachedSystemSettings, error) {
	values, err := s.deps.Store.GetSettings(
		"allow_user_registration",
		"enable_password_login",
		"password_min_length",
		"password_max_length",
		"password_require_uppercase",
		"password_require_lowercase",
		"password_require_digit",
		"password_require_special",
		"password_forbid_email_substring",
		"password_history_count",
		"password_max_age_days",
		"session_absolute_ttl_hours",
		"session_idle_timeout_minutes",
		"session_max_concurrent_per_user",
		"login_ip_allowlist",
		"login_time_window_enabled",
		"login_time_window_start",
		"login_time_window_end",
		"login_time_window_days",
		"login_time_window_timezone",
		"enable_email_otp_login",
		"enable_magic_link_login",
		"magic_link_ttl_minutes",
		"enable_passkey_login",
		"enable_totp_mfa",
		"enable_phone_verification",
		"org_blocked_email_domains",
		"enable_qr_login",
		"app_current_version_code",
		"app_current_version_name",
		"app_download_url",
		"app_force_update",
		"site_name",
		"site_name_en",
		"site_browser_title",
		"site_browser_title_en",
		"site_logo_data_url",
		"site_footer_text",
		"site_icp_record_number",
		"site_public_security_record_number",
		"home_page_announcement_enabled",
		"home_page_announcement_content",
		"user_center_announcement_enabled",
		"user_center_announcement_content",
		"developer_announcement_enabled",
		"developer_announcement_content",
		"public_base_url",
		"frontend_base_url",
		"oidc_first_party_client_id",
		"oidc_first_party_client_secret",
		"oidc_first_party_scope",
		"oidc_auto_approve_client_ids",
		"oidc_auto_approve_redirect_hosts",
		"allowed_countries",
		"smtp_host",
		"smtp_port",
		"smtp_username",
		"smtp_password",
		"smtp_from",
		"smtp_force_ssl",
		"smtp_verification_code_ttl_minutes",
		"smtp_verification_code_cooldown_seconds",
		"email_verification_code_daily_limit",
		"sms_verification_code_daily_limit",
		"captcha_enabled",
		"captcha_mode",
		"captcha_ComplexOfNoiseText",
		"captcha_ComplexOfNoiseDot",
		"captcha_IsShowHollowLine",
		"captcha_IsShowNoiseDot",
		"captcha_IsShowNoiseText",
		"captcha_IsShowSlimeLine",
		"captcha_IsShowSineLine",
		"captcha_CaptchaLen",
		"captcha_ttl_seconds",
		"captcha_image_rate_limit_per_minute",
		"captcha_precheck_rate_limit_per_minute",
		"captcha_target_rate_limit_per_minute",
		"login_code_subject_template",
		"login_code_body_template",
		"login_code_subject_template_en",
		"login_code_body_template_en",
		"register_code_subject_template",
		"register_code_body_template",
		"register_code_subject_template_en",
		"register_code_body_template_en",
		"reset_password_code_subject_template",
		"reset_password_code_body_template",
		"reset_password_code_subject_template_en",
		"reset_password_code_body_template_en",
		"delete_account_code_subject_template",
		"delete_account_code_body_template",
		"delete_account_code_subject_template_en",
		"delete_account_code_body_template_en",
		"change_email_code_subject_template",
		"change_email_code_body_template",
		"change_email_code_subject_template_en",
		"change_email_code_body_template_en",
		"magic_link_subject_template",
		"magic_link_body_template",
		"magic_link_subject_template_en",
		"magic_link_body_template_en",
		"sms_provider",
		"sms_template_provider",
		"sms_api_base",
		"sms_username",
		"sms_password",
		"sms_signature",
		"sms_login_template",
		"sms_register_template",
		"sms_reset_password_template",
		"sms_bind_phone_template",
		"sms_delete_account_template",
		"aliyun_sms_access_key_id",
		"aliyun_sms_access_key_secret",
		"aliyun_sms_endpoint",
		"aliyun_sms_region_id",
		"aliyun_sms_sign_name",
		"aliyun_sms_login_template_code",
		"aliyun_sms_register_template_code",
		"aliyun_sms_reset_template_code",
		"aliyun_sms_bind_phone_template_code",
		"aliyun_sms_delete_template_code",
		"risk_control_enabled",
		"risk_medium_threshold",
		"risk_high_threshold",
		"risk_critical_threshold",
		"risk_auto_block_threshold",
		"risk_max_failed_logins",
		"risk_lockout_minutes",
		"risk_enable_geo_check",
		"risk_enable_device_check",
		"risk_enable_behavior_check",
		"risk_enable_ip_blacklist",
		"risk_enable_mitigation",
		"risk_allow_block_step_up",
		"risk_trusted_device_days",
		"risk_mitigation_hours",
		"risk_trusted_ips",
		"risk_high_risk_countries",
		"developer_managed_users_search_window_seconds",
		"developer_managed_users_search_limit",
		"log_auto_cleanup_enabled",
		"log_audit_retention_days",
		"log_org_audit_retention_days",
		"log_risk_retention_days",
		"log_send_retention_days",
		"log_revoked_consent_retention_days",
		"log_user_notification_retention_days",
		"user_notification_enabled",
		"user_notification_enabled_types",
		"redis_enabled",
		"redis_addr",
		"redis_username",
		"redis_password",
		"redis_db",
		"redis_tls_enabled",
		"redis_key_prefix",
	)
	if err != nil {
		return nil, err
	}

	ttlMinutes := int(s.deps.VerificationCodeTTL().Minutes())
	if ttlMinutes <= 0 {
		ttlMinutes = appdefaults.DefaultVerificationCodeTTLMinutes
	}
	if raw := strings.TrimSpace(values["smtp_verification_code_ttl_minutes"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed > 0 {
			ttlMinutes = parsed
		}
	}

	cooldownSeconds := appdefaults.DefaultVerificationCodeCooldownSeconds
	if raw := strings.TrimSpace(values["smtp_verification_code_cooldown_seconds"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
			cooldownSeconds = parsed
		}
	}
	captchaSettings := captcha.NormalizeSettings(captcha.Settings{
		Enabled:            authutil.FallbackBoolSetting(values["captcha_enabled"], appdefaults.DefaultCaptchaEnabled),
		Height:             appdefaults.DefaultCaptchaHeight,
		Width:              appdefaults.DefaultCaptchaWidth,
		Mode:               parseIntSetting(values["captcha_mode"], appdefaults.DefaultCaptchaMode),
		ComplexOfNoiseText: parseIntSetting(values["captcha_ComplexOfNoiseText"], appdefaults.DefaultCaptchaComplexOfNoiseText),
		ComplexOfNoiseDot:  parseIntSetting(values["captcha_ComplexOfNoiseDot"], appdefaults.DefaultCaptchaComplexOfNoiseDot),
		IsShowHollowLine:   authutil.FallbackBoolSetting(values["captcha_IsShowHollowLine"], appdefaults.DefaultCaptchaIsShowHollowLine),
		IsShowNoiseDot:     authutil.FallbackBoolSetting(values["captcha_IsShowNoiseDot"], appdefaults.DefaultCaptchaIsShowNoiseDot),
		IsShowNoiseText:    authutil.FallbackBoolSetting(values["captcha_IsShowNoiseText"], appdefaults.DefaultCaptchaIsShowNoiseText),
		IsShowSlimeLine:    authutil.FallbackBoolSetting(values["captcha_IsShowSlimeLine"], appdefaults.DefaultCaptchaIsShowSlimeLine),
		IsShowSineLine:     authutil.FallbackBoolSetting(values["captcha_IsShowSineLine"], appdefaults.DefaultCaptchaIsShowSineLine),
		Length:             parseIntSetting(values["captcha_CaptchaLen"], appdefaults.DefaultCaptchaLength),
		TTL:                time.Duration(parseIntSetting(values["captcha_ttl_seconds"], appdefaults.DefaultCaptchaTTLSeconds)) * time.Second,
	})

	developerManagedUsersSearchWindowSec := appdefaults.DefaultDeveloperManagedUsersSearchWindow
	if raw := strings.TrimSpace(values["developer_managed_users_search_window_seconds"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
			developerManagedUsersSearchWindowSec = parsed
		}
	}
	developerManagedUsersSearchLimit := appdefaults.DefaultDeveloperManagedUsersSearchLimit
	if raw := strings.TrimSpace(values["developer_managed_users_search_limit"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
			developerManagedUsersSearchLimit = parsed
		}
	}
	captchaImageRateLimit := normalizeRateLimitSetting(values["captcha_image_rate_limit_per_minute"], appdefaults.DefaultCaptchaImageRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)
	captchaPrecheckRateLimit := normalizeRateLimitSetting(values["captcha_precheck_rate_limit_per_minute"], appdefaults.DefaultCaptchaPrecheckRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)
	captchaTargetRateLimit := normalizeRateLimitSetting(values["captcha_target_rate_limit_per_minute"], appdefaults.DefaultCaptchaTargetRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)
	emailVerificationCodeDailyLimit := normalizeRateLimitSetting(values["email_verification_code_daily_limit"], appdefaults.DefaultEmailVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit)
	smsVerificationCodeDailyLimit := normalizeRateLimitSetting(values["sms_verification_code_daily_limit"], appdefaults.DefaultSMSVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit)

	baseRedisCfg := s.deps.GetRedisConfig()
	oidcFirstPartyClientSecret := strings.TrimSpace(authutil.FallbackSetting(values["oidc_first_party_client_secret"], s.deps.Cfg.OIDC.FirstPartyClientSecret))
	smtpPassword := authutil.FallbackSetting(values["smtp_password"], s.deps.Cfg.SMTP.Password)
	smsPassword := values["sms_password"]
	aliyunSMSAccessKeySecret := values["aliyun_sms_access_key_secret"]
	redisPassword := authutil.FallbackSetting(values["redis_password"], baseRedisCfg.Password)

	resolvedSMSProvider := strings.ToLower(strings.TrimSpace(authutil.FallbackSetting(values["sms_provider"], appdefaults.DefaultSMSProvider)))

	sys := SystemSettings{
		AllowUserRegistration:                authutil.FallbackBoolSetting(values["allow_user_registration"], appdefaults.DefaultAllowUserRegistration),
		EnablePasswordLogin:                  authutil.FallbackBoolSetting(values["enable_password_login"], true),
		PasswordMinLength:                    clampInt(parseIntSetting(values["password_min_length"], 8), 6, 64),
		PasswordMaxLength:                    clampInt(parseIntSetting(values["password_max_length"], 72), 16, 72),
		PasswordRequireUppercase:             authutil.FallbackBoolSetting(values["password_require_uppercase"], false),
		PasswordRequireLowercase:             authutil.FallbackBoolSetting(values["password_require_lowercase"], false),
		PasswordRequireDigit:                 authutil.FallbackBoolSetting(values["password_require_digit"], false),
		PasswordRequireSpecial:               authutil.FallbackBoolSetting(values["password_require_special"], false),
		PasswordForbidEmailSubstring:         authutil.FallbackBoolSetting(values["password_forbid_email_substring"], false),
		PasswordHistoryCount:                 clampInt(parseIntSetting(values["password_history_count"], 0), 0, 20),
		PasswordMaxAgeDays:                   clampInt(parseIntSetting(values["password_max_age_days"], 0), 0, 3650),
		SessionAbsoluteTTLHours:              clampInt(parseIntSetting(values["session_absolute_ttl_hours"], 24), 1, 720),
		SessionIdleTimeoutMinutes:            clampInt(parseIntSetting(values["session_idle_timeout_minutes"], 0), 0, 43200),
		SessionMaxConcurrentPerUser:          clampInt(parseIntSetting(values["session_max_concurrent_per_user"], 0), 0, 50),
		LoginIPAllowlist:                     strings.TrimSpace(values["login_ip_allowlist"]),
		LoginTimeWindowEnabled:               authutil.FallbackBoolSetting(values["login_time_window_enabled"], false),
		LoginTimeWindowStart:                 authutil.FallbackSetting(values["login_time_window_start"], loginpolicy.DefaultTimeWindowStart),
		LoginTimeWindowEnd:                   authutil.FallbackSetting(values["login_time_window_end"], loginpolicy.DefaultTimeWindowEnd),
		LoginTimeWindowDays:                  authutil.FallbackSetting(values["login_time_window_days"], loginpolicy.DefaultTimeWindowDays),
		LoginTimeWindowTimezone:              authutil.FallbackSetting(values["login_time_window_timezone"], loginpolicy.DefaultTimeWindowTimezone),
		EnableEmailOTPLogin:                  authutil.FallbackBoolSetting(values["enable_email_otp_login"], true),
		EnableMagicLinkLogin:                 authutil.FallbackBoolSetting(values["enable_magic_link_login"], appdefaults.DefaultEnableMagicLinkLogin),
		MagicLinkTTLMinute:                   clampInt(parseIntSetting(values["magic_link_ttl_minutes"], appdefaults.DefaultMagicLinkTTLMinutes), 1, 60),
		EnablePasskeyLogin:                   authutil.FallbackBoolSetting(values["enable_passkey_login"], true),
		EnableTOTPMFA:                        authutil.FallbackBoolSetting(values["enable_totp_mfa"], appdefaults.DefaultEnableTOTPMFA),
		EnablePhoneVerification:              authutil.FallbackBoolSetting(values["enable_phone_verification"], false) && resolvedSMSProvider != "" && resolvedSMSProvider != "disabled",
		OrgBlockedEmailDomains:               parseOrgBlockedEmailDomainsSetting(values["org_blocked_email_domains"]),
		EnableQRLogin:                        authutil.FallbackBoolSetting(values["enable_qr_login"], false),
		APPCurrentVersionCode:                parseIntSetting(values["app_current_version_code"], 1),
		APPCurrentVersionName:                strings.TrimSpace(values["app_current_version_name"]),
		APPDownloadURL:                       strings.TrimSpace(values["app_download_url"]),
		APPForceUpdate:                       authutil.FallbackBoolSetting(values["app_force_update"], false),
		SiteName:                             authutil.FallbackSetting(values["site_name"], appdefaults.DefaultSiteName),
		SiteNameEN:                           strings.TrimSpace(values["site_name_en"]),
		SiteBrowserTitle:                     strings.TrimSpace(values["site_browser_title"]),
		SiteBrowserTitleEN:                   strings.TrimSpace(values["site_browser_title_en"]),
		SiteLogoDataURL:                      strings.TrimSpace(values["site_logo_data_url"]),
		SiteFooterText:                       strings.TrimSpace(values["site_footer_text"]),
		SiteICPRecordNumber:                  strings.TrimSpace(values["site_icp_record_number"]),
		SitePublicSecurityRecordNumber:       strings.TrimSpace(values["site_public_security_record_number"]),
		HomePageAnnouncementEnabled:          authutil.FallbackBoolSetting(values["home_page_announcement_enabled"], appdefaults.DefaultHomePageAnnouncementEnabled),
		HomePageAnnouncementContent:          strings.TrimSpace(values["home_page_announcement_content"]),
		UserCenterAnnouncementEnabled:        authutil.FallbackBoolSetting(values["user_center_announcement_enabled"], appdefaults.DefaultUserCenterAnnouncementEnabled),
		UserCenterAnnouncementContent:        strings.TrimSpace(values["user_center_announcement_content"]),
		DeveloperAnnouncementEnabled:         authutil.FallbackBoolSetting(values["developer_announcement_enabled"], appdefaults.DefaultDeveloperAnnouncementEnabled),
		DeveloperAnnouncementContent:         strings.TrimSpace(values["developer_announcement_content"]),
		PublicBaseURL:                        authutil.FallbackSetting(values["public_base_url"], s.deps.Cfg.HTTP.PublicBase),
		FrontendBaseURL:                      authutil.FallbackSetting(values["frontend_base_url"], s.deps.Cfg.HTTP.FrontendBase),
		OIDCFirstPartyClientID:               authutil.FallbackSetting(values["oidc_first_party_client_id"], s.deps.Cfg.OIDC.FirstPartyClientID),
		OIDCFirstPartyClientSecret:           "",
		OIDCFirstPartyClientSecretConfigured: oidcFirstPartyClientSecret != "",
		OIDCFirstPartyScope:                  authutil.FallbackSetting(values["oidc_first_party_scope"], s.deps.Cfg.OIDC.FirstPartyScope),
		OIDCAutoApproveClientIDs:             strings.TrimSpace(values["oidc_auto_approve_client_ids"]),
		OIDCAutoApproveRedirectHosts:         strings.TrimSpace(values["oidc_auto_approve_redirect_hosts"]),
		AllowedCountries:                     parseAllowedCountriesSetting(values["allowed_countries"]),
		SMTPHost:                             authutil.FallbackSetting(values["smtp_host"], s.deps.Cfg.SMTP.Host),
		SMTPPort:                             authutil.FallbackSetting(values["smtp_port"], s.deps.Cfg.SMTP.Port),
		SMTPUsername:                         authutil.FallbackSetting(values["smtp_username"], s.deps.Cfg.SMTP.Username),
		SMTPPassword:                         "",
		SMTPPasswordConfigured:               strings.TrimSpace(smtpPassword) != "",
		SMTPFrom:                             authutil.FallbackSetting(values["smtp_from"], s.deps.Cfg.SMTP.From),
		SMTPForceSSL:                         authutil.FallbackBoolSetting(values["smtp_force_ssl"], s.deps.Cfg.SMTP.ForceSSL),
		SMTPVerificationCodeTTLMinute:        ttlMinutes,
		SMTPVerificationCodeCooldownSecond:   cooldownSeconds,
		EmailVerificationCodeDailyLimit:      emailVerificationCodeDailyLimit,
		SMSVerificationCodeDailyLimit:        smsVerificationCodeDailyLimit,
		CaptchaEnabled:                       captchaSettings.Enabled,
		CaptchaMode:                          captchaSettings.Mode,
		CaptchaComplexOfNoiseText:            captchaSettings.ComplexOfNoiseText,
		CaptchaComplexOfNoiseDot:             captchaSettings.ComplexOfNoiseDot,
		CaptchaIsShowHollowLine:              captchaSettings.IsShowHollowLine,
		CaptchaIsShowNoiseDot:                captchaSettings.IsShowNoiseDot,
		CaptchaIsShowNoiseText:               captchaSettings.IsShowNoiseText,
		CaptchaIsShowSlimeLine:               captchaSettings.IsShowSlimeLine,
		CaptchaIsShowSineLine:                captchaSettings.IsShowSineLine,
		CaptchaLength:                        captchaSettings.Length,
		CaptchaTTLSeconds:                    int(captchaSettings.TTL.Seconds()),
		CaptchaImageRateLimitPerMinute:       captchaImageRateLimit,
		CaptchaPrecheckRateLimitPerMinute:    captchaPrecheckRateLimit,
		CaptchaTargetRateLimitPerMinute:      captchaTargetRateLimit,
		LoginCodeSubjectTemplate:             authutil.FallbackSetting(values["login_code_subject_template"], appdefaults.DefaultLoginCodeSubjectTemplate),
		LoginCodeBodyTemplate:                authutil.FallbackSetting(values["login_code_body_template"], appdefaults.DefaultLoginCodeBodyTemplate),
		LoginCodeSubjectTemplateEN:           authutil.FallbackSetting(values["login_code_subject_template_en"], appdefaults.DefaultLoginCodeSubjectTemplateEN),
		LoginCodeBodyTemplateEN:              authutil.FallbackSetting(values["login_code_body_template_en"], appdefaults.DefaultLoginCodeBodyTemplateEN),
		RegisterCodeSubjectTemplate:          authutil.FallbackSetting(values["register_code_subject_template"], appdefaults.DefaultRegisterCodeSubjectTemplate),
		RegisterCodeBodyTemplate:             authutil.FallbackSetting(values["register_code_body_template"], appdefaults.DefaultRegisterCodeBodyTemplate),
		RegisterCodeSubjectTemplateEN:        authutil.FallbackSetting(values["register_code_subject_template_en"], appdefaults.DefaultRegisterCodeSubjectTemplateEN),
		RegisterCodeBodyTemplateEN:           authutil.FallbackSetting(values["register_code_body_template_en"], appdefaults.DefaultRegisterCodeBodyTemplateEN),
		ResetPasswordCodeSubjectTemplate:     authutil.FallbackSetting(values["reset_password_code_subject_template"], appdefaults.DefaultResetPasswordCodeSubjectTemplate),
		ResetPasswordCodeBodyTemplate:        authutil.FallbackSetting(values["reset_password_code_body_template"], appdefaults.DefaultResetPasswordCodeBodyTemplate),
		ResetPasswordCodeSubjectTemplateEN:   authutil.FallbackSetting(values["reset_password_code_subject_template_en"], appdefaults.DefaultResetPasswordCodeSubjectTemplateEN),
		ResetPasswordCodeBodyTemplateEN:      authutil.FallbackSetting(values["reset_password_code_body_template_en"], appdefaults.DefaultResetPasswordCodeBodyTemplateEN),
		DeleteAccountCodeSubjectTemplate:     authutil.FallbackSetting(values["delete_account_code_subject_template"], appdefaults.DefaultDeleteAccountCodeSubjectTemplate),
		DeleteAccountCodeBodyTemplate:        authutil.FallbackSetting(values["delete_account_code_body_template"], appdefaults.DefaultDeleteAccountCodeBodyTemplate),
		DeleteAccountCodeSubjectTemplateEN:   authutil.FallbackSetting(values["delete_account_code_subject_template_en"], appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN),
		DeleteAccountCodeBodyTemplateEN:      authutil.FallbackSetting(values["delete_account_code_body_template_en"], appdefaults.DefaultDeleteAccountCodeBodyTemplateEN),
		ChangeEmailCodeSubjectTemplate:       authutil.FallbackSetting(values["change_email_code_subject_template"], appdefaults.DefaultChangeEmailCodeSubjectTemplate),
		ChangeEmailCodeBodyTemplate:          authutil.FallbackSetting(values["change_email_code_body_template"], appdefaults.DefaultChangeEmailCodeBodyTemplate),
		ChangeEmailCodeSubjectTemplateEN:     authutil.FallbackSetting(values["change_email_code_subject_template_en"], appdefaults.DefaultChangeEmailCodeSubjectTemplateEN),
		ChangeEmailCodeBodyTemplateEN:        authutil.FallbackSetting(values["change_email_code_body_template_en"], appdefaults.DefaultChangeEmailCodeBodyTemplateEN),
		MagicLinkSubjectTemplate:             authutil.FallbackSetting(values["magic_link_subject_template"], appdefaults.DefaultMagicLinkSubjectTemplate),
		MagicLinkBodyTemplate:                authutil.FallbackSetting(values["magic_link_body_template"], appdefaults.DefaultMagicLinkBodyTemplate),
		MagicLinkSubjectTemplateEN:           authutil.FallbackSetting(values["magic_link_subject_template_en"], appdefaults.DefaultMagicLinkSubjectTemplateEN),
		MagicLinkBodyTemplateEN:              authutil.FallbackSetting(values["magic_link_body_template_en"], appdefaults.DefaultMagicLinkBodyTemplateEN),
		SMSProvider:                          authutil.FallbackSetting(values["sms_provider"], appdefaults.DefaultSMSProvider),
		SMSTemplateProvider:                  normalizeSMSTemplateProvider(values["sms_template_provider"]),
		SMSAPIBase:                           authutil.FallbackSetting(values["sms_api_base"], appdefaults.DefaultSMSAPIBase),
		SMSUsername:                          strings.TrimSpace(values["sms_username"]),
		SMSPassword:                          "",
		SMSPasswordConfigured:                strings.TrimSpace(smsPassword) != "",
		SMSSignature:                         authutil.FallbackSetting(values["sms_signature"], appdefaults.DefaultSMSSignature),
		SMSLoginTemplate:                     authutil.FallbackSetting(values["sms_login_template"], appdefaults.DefaultSMSLoginTemplate),
		SMSRegisterTemplate:                  authutil.FallbackSetting(values["sms_register_template"], appdefaults.DefaultSMSRegisterTemplate),
		SMSResetPasswordTemplate:             authutil.FallbackSetting(values["sms_reset_password_template"], appdefaults.DefaultSMSResetPasswordTemplate),
		SMSBindPhoneTemplate:                 authutil.FallbackSetting(values["sms_bind_phone_template"], appdefaults.DefaultSMSBindPhoneTemplate),
		SMSDeleteAccountTemplate:             authutil.FallbackSetting(values["sms_delete_account_template"], appdefaults.DefaultSMSDeleteAccountTemplate),
		AliyunSMSAccessKeyID:                 strings.TrimSpace(values["aliyun_sms_access_key_id"]),
		AliyunSMSAccessKeySecret:             "",
		AliyunSMSAccessKeySecretConfigured:   strings.TrimSpace(aliyunSMSAccessKeySecret) != "",
		AliyunSMSEndpoint:                    authutil.FallbackSetting(values["aliyun_sms_endpoint"], appdefaults.DefaultAliyunSMSEndpoint),
		AliyunSMSRegionID:                    authutil.FallbackSetting(values["aliyun_sms_region_id"], appdefaults.DefaultAliyunSMSRegionID),
		AliyunSMSSignName:                    authutil.FallbackSetting(values["aliyun_sms_sign_name"], appdefaults.DefaultAliyunSMSSignName),
		AliyunSMSLoginTemplateCode:           strings.TrimSpace(values["aliyun_sms_login_template_code"]),
		AliyunSMSRegisterTemplateCode:        strings.TrimSpace(values["aliyun_sms_register_template_code"]),
		AliyunSMSResetTemplateCode:           strings.TrimSpace(values["aliyun_sms_reset_template_code"]),
		AliyunSMSBindPhoneTemplateCode:       strings.TrimSpace(values["aliyun_sms_bind_phone_template_code"]),
		AliyunSMSDeleteTemplateCode:          strings.TrimSpace(values["aliyun_sms_delete_template_code"]),
		RiskControlEnabled:                   authutil.FallbackBoolSetting(values["risk_control_enabled"], appdefaults.DefaultRiskControlEnabled),
		RiskMediumThreshold:                  parseIntSetting(values["risk_medium_threshold"], 30),
		RiskHighThreshold:                    parseIntSetting(values["risk_high_threshold"], 60),
		RiskCriticalThreshold:                parseIntSetting(values["risk_critical_threshold"], 80),
		RiskAutoBlockThreshold:               parseIntSetting(values["risk_auto_block_threshold"], 90),
		RiskMaxFailedLogins:                  parseIntSetting(values["risk_max_failed_logins"], 5),
		RiskLockoutMinutes:                   parseIntSetting(values["risk_lockout_minutes"], 15),
		RiskEnableGeoCheck:                   authutil.FallbackBoolSetting(values["risk_enable_geo_check"], true),
		RiskEnableDeviceCheck:                authutil.FallbackBoolSetting(values["risk_enable_device_check"], true),
		RiskEnableBehaviorCheck:              authutil.FallbackBoolSetting(values["risk_enable_behavior_check"], true),
		RiskEnableIPBlacklist:                authutil.FallbackBoolSetting(values["risk_enable_ip_blacklist"], true),
		RiskEnableMitigation:                 authutil.FallbackBoolSetting(values["risk_enable_mitigation"], true),
		RiskAllowBlockStepUp:                 authutil.FallbackBoolSetting(values["risk_allow_block_step_up"], true),
		RiskTrustedDeviceDays:                parseIntSetting(values["risk_trusted_device_days"], 30),
		RiskMitigationHours:                  parseIntSetting(values["risk_mitigation_hours"], 72),
		RiskTrustedIPs:                       strings.TrimSpace(values["risk_trusted_ips"]),
		RiskHighRiskCountries:                strings.TrimSpace(values["risk_high_risk_countries"]),
		DeveloperManagedUsersSearchWindowSec: developerManagedUsersSearchWindowSec,
		DeveloperManagedUsersSearchLimit:     developerManagedUsersSearchLimit,
		LogAutoCleanupEnabled:                authutil.FallbackBoolSetting(values["log_auto_cleanup_enabled"], true),
		LogAuditRetentionDays:                clampInt(parseIntSetting(values["log_audit_retention_days"], 180), 7, 3650),
		LogOrgAuditRetentionDays:             clampInt(parseIntSetting(values["log_org_audit_retention_days"], 180), 7, 3650),
		LogRiskRetentionDays:                 clampInt(parseIntSetting(values["log_risk_retention_days"], 90), 7, 3650),
		LogSendRetentionDays:                 clampInt(parseIntSetting(values["log_send_retention_days"], 90), 7, 3650),
		LogRevokedConsentRetentionDays:       clampInt(parseIntSetting(values["log_revoked_consent_retention_days"], 365), 7, 3650),
		LogUserNotificationRetentionDays:     clampInt(parseIntSetting(values["log_user_notification_retention_days"], 90), 7, 3650),
		UserNotificationEnabled:              authutil.FallbackBoolSetting(values["user_notification_enabled"], true),
		UserNotificationEnabledTypes:         parseUserNotificationEnabledTypes(values["user_notification_enabled_types"]),
		RedisEnabled:                         authutil.FallbackBoolSetting(values["redis_enabled"], baseRedisCfg.Enabled),
		RedisAddr:                            strings.TrimSpace(authutil.FallbackSetting(values["redis_addr"], baseRedisCfg.Addr)),
		RedisUsername:                        strings.TrimSpace(authutil.FallbackSetting(values["redis_username"], baseRedisCfg.Username)),
		RedisPassword:                        "",
		RedisPasswordConfigured:              strings.TrimSpace(redisPassword) != "",
		RedisDB:                              clampInt(parseIntSetting(values["redis_db"], baseRedisCfg.DB), 0, 15),
		RedisTLSEnabled:                      authutil.FallbackBoolSetting(values["redis_tls_enabled"], baseRedisCfg.TLSEnabled),
		RedisKeyPrefix:                       runtimekv.SanitizeKeyPrefix(authutil.FallbackSetting(values["redis_key_prefix"], baseRedisCfg.KeyPrefix)),
		RedisRuntimeActive:                   runtimekv.Default().IsRedisActive(),
	}

	redisFP := computeRedisRuntimeFingerprint(sys, redisPassword)
	deliveryFP := computeDeliverySenderFingerprint(sys, smtpPassword, smsPassword, aliyunSMSAccessKeySecret)
	fp := combineRuntimeFingerprints(redisFP, deliveryFP)
	return &cachedSystemSettings{
		seq:                 s.loadSeq.Add(1),
		loadedAt:            time.Now(),
		value:               sys,
		rawFirstPartySecret: oidcFirstPartyClientSecret,
		rawSMTPPassword:     smtpPassword,
		rawSMSPassword:      smsPassword,
		rawAliyunSecret:     aliyunSMSAccessKeySecret,
		rawRedisPassword:    redisPassword,
		redisFingerprint:    redisFP,
		deliveryFingerprint: deliveryFP,
		runtimeFingerprint:  fp,
	}, nil
}

func parseRiskListSetting(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err == nil {
		out := make([]string, 0, len(items))
		for _, item := range items {
			if item = strings.TrimSpace(item); item != "" {
				out = append(out, item)
			}
		}
		return out
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' || r == ';' })
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func parseOrgBlockedEmailDomainsSetting(raw string) []string {
	return orgdomain.ParseBlockedEmailDomains(raw)
}

func parseAllowedCountriesSetting(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	return normalizeAllowedCountries(parseRiskListSetting(raw))
}

func parseUserNotificationEnabledTypes(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		out := make([]string, len(DefaultUserNotificationTypes))
		copy(out, DefaultUserNotificationTypes)
		return out
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		out := make([]string, len(DefaultUserNotificationTypes))
		copy(out, DefaultUserNotificationTypes)
		return out
	}
	return normalizeUserNotificationTypes(items)
}

func normalizeUserNotificationTypes(items []string) []string {
	allowed := make(map[string]struct{}, len(DefaultUserNotificationTypes))
	for _, t := range DefaultUserNotificationTypes {
		allowed[t] = struct{}{}
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		k := strings.TrimSpace(item)
		if _, ok := allowed[k]; !ok {
			continue
		}
		if _, exists := seen[k]; exists {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

func marshalUserNotificationEnabledTypes(input []string, fallback []string) string {
	types := input
	if types == nil {
		types = fallback
	}
	normalized := normalizeUserNotificationTypes(types)
	raw, err := json.Marshal(normalized)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func normalizeAllowedCountries(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		code := strings.ToUpper(strings.TrimSpace(item))
		if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
			continue
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}
		result = append(result, code)
	}
	return result
}
