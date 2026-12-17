package settings

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/loginpolicy"
	"mysso/backend/internal/service/common/passwordpolicy"
)

type SystemSettings struct {
	AllowUserRegistration                bool     `json:"allow_user_registration"`
	EnablePasswordLogin                  bool     `json:"enable_password_login"`
	PasswordMinLength                    int      `json:"password_min_length"`
	PasswordMaxLength                    int      `json:"password_max_length"`
	PasswordRequireUppercase             bool     `json:"password_require_uppercase"`
	PasswordRequireLowercase             bool     `json:"password_require_lowercase"`
	PasswordRequireDigit                 bool     `json:"password_require_digit"`
	PasswordRequireSpecial               bool     `json:"password_require_special"`
	PasswordForbidEmailSubstring         bool     `json:"password_forbid_email_substring"`
	PasswordHistoryCount                 int      `json:"password_history_count"`
	PasswordMaxAgeDays                   int      `json:"password_max_age_days"`
	SessionAbsoluteTTLHours              int      `json:"session_absolute_ttl_hours"`
	SessionIdleTimeoutMinutes            int      `json:"session_idle_timeout_minutes"`
	SessionMaxConcurrentPerUser          int      `json:"session_max_concurrent_per_user"`
	LoginIPAllowlist                     string   `json:"login_ip_allowlist"`
	LoginTimeWindowEnabled               bool     `json:"login_time_window_enabled"`
	LoginTimeWindowStart                 string   `json:"login_time_window_start"`
	LoginTimeWindowEnd                   string   `json:"login_time_window_end"`
	LoginTimeWindowDays                  string   `json:"login_time_window_days"`
	LoginTimeWindowTimezone              string   `json:"login_time_window_timezone"`
	EnableEmailOTPLogin                  bool     `json:"enable_email_otp_login"`
	EnableMagicLinkLogin                 bool     `json:"enable_magic_link_login"`
	MagicLinkTTLMinute                   int      `json:"magic_link_ttl_minutes"`
	EnablePasskeyLogin                   bool     `json:"enable_passkey_login"`
	EnableTOTPMFA                        bool     `json:"enable_totp_mfa"`
	EnablePhoneVerification              bool     `json:"enable_phone_verification"`
	OrgBlockedEmailDomains               []string `json:"org_blocked_email_domains"`
	EnableQRLogin                        bool     `json:"enable_qr_login"`
	APPCurrentVersionCode                int      `json:"app_current_version_code"`
	APPCurrentVersionName                string   `json:"app_current_version_name"`
	APPDownloadURL                       string   `json:"app_download_url"`
	APPForceUpdate                       bool     `json:"app_force_update"`
	SiteName                             string   `json:"site_name"`
	SiteNameEN                           string   `json:"site_name_en"`
	SiteBrowserTitle                     string   `json:"site_browser_title"`
	SiteBrowserTitleEN                   string   `json:"site_browser_title_en"`
	SiteLogoDataURL                      string   `json:"site_logo_data_url"`
	SiteFooterText                       string   `json:"site_footer_text"`
	SiteICPRecordNumber                  string   `json:"site_icp_record_number"`
	SitePublicSecurityRecordNumber       string   `json:"site_public_security_record_number"`
	HomePageAnnouncementEnabled          bool     `json:"home_page_announcement_enabled"`
	HomePageAnnouncementContent          string   `json:"home_page_announcement_content"`
	UserCenterAnnouncementEnabled        bool     `json:"user_center_announcement_enabled"`
	UserCenterAnnouncementContent        string   `json:"user_center_announcement_content"`
	DeveloperAnnouncementEnabled         bool     `json:"developer_announcement_enabled"`
	DeveloperAnnouncementContent         string   `json:"developer_announcement_content"`
	PublicBaseURL                        string   `json:"public_base_url"`
	FrontendBaseURL                      string   `json:"frontend_base_url"`
	OIDCFirstPartyClientID               string   `json:"oidc_first_party_client_id"`
	OIDCFirstPartyClientSecret           string   `json:"oidc_first_party_client_secret"`
	OIDCFirstPartyClientSecretConfigured bool     `json:"oidc_first_party_client_secret_configured"`
	OIDCFirstPartyScope                  string   `json:"oidc_first_party_scope"`
	OIDCAutoApproveClientIDs             string   `json:"oidc_auto_approve_client_ids"`
	OIDCAutoApproveRedirectHosts         string   `json:"oidc_auto_approve_redirect_hosts"`
	AllowedCountries                     []string `json:"allowed_countries"`
	SMTPHost                             string   `json:"smtp_host"`
	SMTPPort                             string   `json:"smtp_port"`
	SMTPUsername                         string   `json:"smtp_username"`
	SMTPPassword                         string   `json:"smtp_password"`
	SMTPPasswordConfigured               bool     `json:"smtp_password_configured"`
	SMTPFrom                             string   `json:"smtp_from"`
	SMTPForceSSL                         bool     `json:"smtp_force_ssl"`
	SMTPVerificationCodeTTLMinute        int      `json:"smtp_verification_code_ttl_minutes"`
	SMTPVerificationCodeCooldownSecond   int      `json:"smtp_verification_code_cooldown_seconds"`
	EmailVerificationCodeDailyLimit      int      `json:"email_verification_code_daily_limit"`
	SMSVerificationCodeDailyLimit        int      `json:"sms_verification_code_daily_limit"`
	CaptchaEnabled                       bool     `json:"captcha_enabled"`
	CaptchaMode                          int      `json:"captcha_mode"`
	CaptchaComplexOfNoiseText            int      `json:"captcha_ComplexOfNoiseText"`
	CaptchaComplexOfNoiseDot             int      `json:"captcha_ComplexOfNoiseDot"`
	CaptchaIsShowHollowLine              bool     `json:"captcha_IsShowHollowLine"`
	CaptchaIsShowNoiseDot                bool     `json:"captcha_IsShowNoiseDot"`
	CaptchaIsShowNoiseText               bool     `json:"captcha_IsShowNoiseText"`
	CaptchaIsShowSlimeLine               bool     `json:"captcha_IsShowSlimeLine"`
	CaptchaIsShowSineLine                bool     `json:"captcha_IsShowSineLine"`
	CaptchaLength                        int      `json:"captcha_CaptchaLen"`
	CaptchaTTLSeconds                    int      `json:"captcha_ttl_seconds"`
	CaptchaImageRateLimitPerMinute       int      `json:"captcha_image_rate_limit_per_minute"`
	CaptchaPrecheckRateLimitPerMinute    int      `json:"captcha_precheck_rate_limit_per_minute"`
	CaptchaTargetRateLimitPerMinute      int      `json:"captcha_target_rate_limit_per_minute"`
	LoginCodeSubjectTemplate             string   `json:"login_code_subject_template"`
	LoginCodeBodyTemplate                string   `json:"login_code_body_template"`
	LoginCodeSubjectTemplateEN           string   `json:"login_code_subject_template_en"`
	LoginCodeBodyTemplateEN              string   `json:"login_code_body_template_en"`
	RegisterCodeSubjectTemplate          string   `json:"register_code_subject_template"`
	RegisterCodeBodyTemplate             string   `json:"register_code_body_template"`
	RegisterCodeSubjectTemplateEN        string   `json:"register_code_subject_template_en"`
	RegisterCodeBodyTemplateEN           string   `json:"register_code_body_template_en"`
	ResetPasswordCodeSubjectTemplate     string   `json:"reset_password_code_subject_template"`
	ResetPasswordCodeBodyTemplate        string   `json:"reset_password_code_body_template"`
	ResetPasswordCodeSubjectTemplateEN   string   `json:"reset_password_code_subject_template_en"`
	ResetPasswordCodeBodyTemplateEN      string   `json:"reset_password_code_body_template_en"`
	DeleteAccountCodeSubjectTemplate     string   `json:"delete_account_code_subject_template"`
	DeleteAccountCodeBodyTemplate        string   `json:"delete_account_code_body_template"`
	DeleteAccountCodeSubjectTemplateEN   string   `json:"delete_account_code_subject_template_en"`
	DeleteAccountCodeBodyTemplateEN      string   `json:"delete_account_code_body_template_en"`
	ChangeEmailCodeSubjectTemplate       string   `json:"change_email_code_subject_template"`
	ChangeEmailCodeBodyTemplate          string   `json:"change_email_code_body_template"`
	ChangeEmailCodeSubjectTemplateEN     string   `json:"change_email_code_subject_template_en"`
	ChangeEmailCodeBodyTemplateEN        string   `json:"change_email_code_body_template_en"`
	MagicLinkSubjectTemplate             string   `json:"magic_link_subject_template"`
	MagicLinkBodyTemplate                string   `json:"magic_link_body_template"`
	MagicLinkSubjectTemplateEN           string   `json:"magic_link_subject_template_en"`
	MagicLinkBodyTemplateEN              string   `json:"magic_link_body_template_en"`
	SMSProvider                          string   `json:"sms_provider"`
	SMSTemplateProvider                  string   `json:"sms_template_provider"`
	SMSAPIBase                           string   `json:"sms_api_base"`
	SMSUsername                          string   `json:"sms_username"`
	SMSPassword                          string   `json:"sms_password"`
	SMSPasswordConfigured                bool     `json:"sms_password_configured"`
	SMSSignature                         string   `json:"sms_signature"`
	SMSLoginTemplate                     string   `json:"sms_login_template"`
	SMSRegisterTemplate                  string   `json:"sms_register_template"`
	SMSResetPasswordTemplate             string   `json:"sms_reset_password_template"`
	SMSBindPhoneTemplate                 string   `json:"sms_bind_phone_template"`
	SMSDeleteAccountTemplate             string   `json:"sms_delete_account_template"`
	AliyunSMSAccessKeyID                 string   `json:"aliyun_sms_access_key_id"`
	AliyunSMSAccessKeySecret             string   `json:"aliyun_sms_access_key_secret"`
	AliyunSMSAccessKeySecretConfigured   bool     `json:"aliyun_sms_access_key_secret_configured"`
	AliyunSMSEndpoint                    string   `json:"aliyun_sms_endpoint"`
	AliyunSMSRegionID                    string   `json:"aliyun_sms_region_id"`
	AliyunSMSSignName                    string   `json:"aliyun_sms_sign_name"`
	AliyunSMSLoginTemplateCode           string   `json:"aliyun_sms_login_template_code"`
	AliyunSMSRegisterTemplateCode        string   `json:"aliyun_sms_register_template_code"`
	AliyunSMSResetTemplateCode           string   `json:"aliyun_sms_reset_template_code"`
	AliyunSMSBindPhoneTemplateCode       string   `json:"aliyun_sms_bind_phone_template_code"`
	AliyunSMSDeleteTemplateCode          string   `json:"aliyun_sms_delete_template_code"`
	RiskControlEnabled                   bool     `json:"risk_control_enabled"`
	RiskMediumThreshold                  int      `json:"risk_medium_threshold"`
	RiskHighThreshold                    int      `json:"risk_high_threshold"`
	RiskCriticalThreshold                int      `json:"risk_critical_threshold"`
	RiskAutoBlockThreshold               int      `json:"risk_auto_block_threshold"`
	RiskMaxFailedLogins                  int      `json:"risk_max_failed_logins"`
	RiskLockoutMinutes                   int      `json:"risk_lockout_minutes"`
	RiskEnableGeoCheck                   bool     `json:"risk_enable_geo_check"`
	RiskEnableDeviceCheck                bool     `json:"risk_enable_device_check"`
	RiskEnableBehaviorCheck              bool     `json:"risk_enable_behavior_check"`
	RiskEnableIPBlacklist                bool     `json:"risk_enable_ip_blacklist"`
	RiskEnableMitigation                 bool     `json:"risk_enable_mitigation"`
	RiskAllowBlockStepUp                 bool     `json:"risk_allow_block_step_up"`
	RiskTrustedDeviceDays                int      `json:"risk_trusted_device_days"`
	RiskMitigationHours                  int      `json:"risk_mitigation_hours"`
	RiskTrustedIPs                       string   `json:"risk_trusted_ips"`
	RiskHighRiskCountries                string   `json:"risk_high_risk_countries"`
	DeveloperManagedUsersSearchWindowSec int      `json:"developer_managed_users_search_window_seconds"`
	DeveloperManagedUsersSearchLimit     int      `json:"developer_managed_users_search_limit"`
	LogAutoCleanupEnabled                bool     `json:"log_auto_cleanup_enabled"`
	LogAuditRetentionDays                int      `json:"log_audit_retention_days"`
	LogOrgAuditRetentionDays             int      `json:"log_org_audit_retention_days"`
	LogRiskRetentionDays                 int      `json:"log_risk_retention_days"`
	LogSendRetentionDays                 int      `json:"log_send_retention_days"`
	LogRevokedConsentRetentionDays       int      `json:"log_revoked_consent_retention_days"`
	LogUserNotificationRetentionDays     int      `json:"log_user_notification_retention_days"`
	UserNotificationEnabled              bool     `json:"user_notification_enabled"`
	UserNotificationEnabledTypes         []string `json:"user_notification_enabled_types"`
	RedisEnabled                         bool     `json:"redis_enabled"`
	RedisAddr                            string   `json:"redis_addr"`
	RedisUsername                        string   `json:"redis_username"`
	RedisPassword                        string   `json:"redis_password"`
	RedisPasswordConfigured              bool     `json:"redis_password_configured"`
	RedisClearPassword                   bool     `json:"redis_clear_password,omitempty"`
	RedisDB                              int      `json:"redis_db"`
	RedisTLSEnabled                      bool     `json:"redis_tls_enabled"`
	RedisKeyPrefix                       string   `json:"redis_key_prefix"`
	RedisRuntimeActive                   bool     `json:"redis_runtime_active"`
}

type VerificationCooldownError struct {
	RetryAfterSeconds int
	Message           string
}

type DeviceBindingInput struct {
	KeyID     string
	PublicKey string
}

type CaptchaRateLimit struct {
	ImagePerMinute    int
	PrecheckPerMinute int
	TargetPerMinute   int
}

func (e *VerificationCooldownError) Error() string {
	if strings.TrimSpace(e.Message) != "" {
		return e.Message
	}
	return fmt.Sprintf("please wait %d seconds before requesting another verification code", e.RetryAfterSeconds)
}

type RegisterInput struct {
	Country           string
	Email             string
	Code              string
	Password          string
	AgreementAccepted bool
	PrivacyAccepted   bool
	Role              domain.Role
	IP                string
	DeviceID          string
	Device            DeviceBindingInput
}

type cachedSystemSettings struct {
	seq                 uint64
	loadedAt            time.Time
	value               SystemSettings
	rawFirstPartySecret string
	rawSMTPPassword     string
	rawSMSPassword      string
	rawAliyunSecret     string
	rawRedisPassword    string
	redisFingerprint    string
	deliveryFingerprint string
	runtimeFingerprint  string
}

type SettingsService struct {
	deps                    *deps.Deps
	cache                   atomic.Pointer[cachedSystemSettings]
	loadSF                  runtimekv.SingleFlight[*cachedSystemSettings]
	loadSeq                 atomic.Uint64
	runtimeSyncMu           sync.Mutex
	lastAppliedSeq          uint64
	lastRedisFingerprint    atomic.Pointer[string]
	lastDeliveryFingerprint atomic.Pointer[string]
	lastRuntimeFingerprint  atomic.Pointer[string]
}

type Service = SettingsService

func (s *SettingsService) GetPasswordPolicy() passwordpolicy.Policy {
	if s == nil {
		return passwordpolicy.DefaultPolicy()
	}
	sys, err := s.GetSystemSettings()
	if err != nil {
		return passwordpolicy.DefaultPolicy()
	}
	return passwordpolicy.Normalize(passwordpolicy.Policy{
		MinLength:            sys.PasswordMinLength,
		MaxLength:            sys.PasswordMaxLength,
		RequireUppercase:     sys.PasswordRequireUppercase,
		RequireLowercase:     sys.PasswordRequireLowercase,
		RequireDigit:         sys.PasswordRequireDigit,
		RequireSpecial:       sys.PasswordRequireSpecial,
		ForbidEmailSubstring: sys.PasswordForbidEmailSubstring,
		HistoryCount:         sys.PasswordHistoryCount,
		MaxAgeDays:           sys.PasswordMaxAgeDays,
	})
}

type SessionPolicy struct {
	AbsoluteTTL           time.Duration
	IdleTimeout           time.Duration
	MaxConcurrentPerUser  int
}

func (s *SettingsService) GetSessionPolicy() SessionPolicy {
	def := SessionPolicy{
		AbsoluteTTL:          24 * time.Hour,
		IdleTimeout:          0,
		MaxConcurrentPerUser: 0,
	}
	if s == nil {
		return def
	}
	sys, err := s.GetSystemSettings()
	if err != nil {
		return def
	}
	ttlHours := sys.SessionAbsoluteTTLHours
	if ttlHours < 1 {
		ttlHours = 24
	}
	if ttlHours > 720 {
		ttlHours = 720
	}
	idleMinutes := sys.SessionIdleTimeoutMinutes
	if idleMinutes < 0 {
		idleMinutes = 0
	}
	if idleMinutes > 43200 {
		idleMinutes = 43200
	}
	maxConcurrent := sys.SessionMaxConcurrentPerUser
	if maxConcurrent < 0 {
		maxConcurrent = 0
	}
	if maxConcurrent > 50 {
		maxConcurrent = 50
	}
	return SessionPolicy{
		AbsoluteTTL:          time.Duration(ttlHours) * time.Hour,
		IdleTimeout:          time.Duration(idleMinutes) * time.Minute,
		MaxConcurrentPerUser: maxConcurrent,
	}
}

func (s *SettingsService) GetLoginAccessPolicy() loginpolicy.Policy {
	if s == nil {
		return loginpolicy.Policy{}
	}
	sys, err := s.GetSystemSettings()
	if err != nil {
		return loginpolicy.Policy{}
	}
	return loginpolicy.Policy{
		IPAllowlist:        sys.LoginIPAllowlist,
		TimeWindowEnabled:  sys.LoginTimeWindowEnabled,
		TimeWindowStart:    sys.LoginTimeWindowStart,
		TimeWindowEnd:      sys.LoginTimeWindowEnd,
		TimeWindowDays:     sys.LoginTimeWindowDays,
		TimeWindowTimezone: sys.LoginTimeWindowTimezone,
	}
}

type VerificationCodeDailyLimit struct {
	Email int
	SMS   int
}

func ChinaDayRange(now time.Time) (time.Time, time.Time) {
	location := time.FixedZone("UTC+8", 8*60*60)
	localNow := now.In(location)
	startLocal := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location)
	endLocal := startLocal.Add(24 * time.Hour)
	return startLocal.UTC(), endLocal.UTC()
}

func VerificationDailyLimitError(now time.Time) *VerificationCooldownError {
	_, endAt := ChinaDayRange(now)
	retryAfter := int(endAt.Sub(now.UTC()).Seconds())
	if retryAfter < 1 {
		retryAfter = 1
	}
	return &VerificationCooldownError{
		RetryAfterSeconds: retryAfter,
		Message:           "verification code daily send limit exceeded",
	}
}
