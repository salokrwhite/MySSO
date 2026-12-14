package settings

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/captcha"
	"mysso/backend/internal/service/common/authutil"
)

func (s *SettingsService) IsUserRegistrationAllowed() bool {
	settings, err := s.deps.Store.GetSettings("allow_user_registration")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["allow_user_registration"], true)
}

func (s *SettingsService) IsPasswordLoginEnabled() bool {
	settings, err := s.deps.Store.GetSettings("enable_password_login")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["enable_password_login"], true)
}

func (s *SettingsService) IsEmailOTPLoginEnabled() bool {
	settings, err := s.deps.Store.GetSettings("enable_email_otp_login")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["enable_email_otp_login"], true)
}

func (s *SettingsService) IsPasskeyLoginEnabled() bool {
	settings, err := s.deps.Store.GetSettings("enable_passkey_login")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["enable_passkey_login"], true)
}

func (s *SettingsService) IsPhoneVerificationEnabled() bool {
	settings, err := s.deps.Store.GetSettings("enable_phone_verification")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["enable_phone_verification"], true)
}

func (s *SettingsService) IsAccountDeletionPhoneCodeRequired() bool {
	if !s.IsPhoneVerificationEnabled() {
		return false
	}
	settings, err := s.deps.Store.GetSettings("require_phone_code_for_account_deletion")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(settings["require_phone_code_for_account_deletion"], true)
}

func (s *SettingsService) GetOrgBlockedEmailDomains() []string {
	values, err := s.deps.Store.GetSettings("org_blocked_email_domains")
	if err != nil {
		return parseOrgBlockedEmailDomainsSetting("")
	}
	return parseOrgBlockedEmailDomainsSetting(values["org_blocked_email_domains"])
}

func (s *SettingsService) IsQRLoginEnabled() bool {
	settings, err := s.deps.Store.GetSettings("enable_qr_login")
	if err != nil {
		return false
	}
	return authutil.FallbackBoolSetting(settings["enable_qr_login"], false)
}

func (s *SettingsService) GetVerificationCodeCooldownSeconds() int {
	settings, err := s.deps.Store.GetSettings("smtp_verification_code_cooldown_seconds")
	if err == nil {
		if raw := strings.TrimSpace(settings["smtp_verification_code_cooldown_seconds"]); raw != "" {
			if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
				return parsed
			}
		}
	}
	return appdefaults.DefaultVerificationCodeCooldownSeconds
}

func (s *SettingsService) GetVerificationCodeDailyLimit() VerificationCodeDailyLimit {
	values, err := s.deps.Store.GetSettings(
		"email_verification_code_daily_limit",
		"sms_verification_code_daily_limit",
	)
	if err != nil {
		return VerificationCodeDailyLimit{
			Email: appdefaults.DefaultEmailVerificationCodeDailyLimit,
			SMS:   appdefaults.DefaultSMSVerificationCodeDailyLimit,
		}
	}
	return VerificationCodeDailyLimit{
		Email: normalizeRateLimitSetting(values["email_verification_code_daily_limit"], appdefaults.DefaultEmailVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit),
		SMS:   normalizeRateLimitSetting(values["sms_verification_code_daily_limit"], appdefaults.DefaultSMSVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit),
	}
}

func (s *SettingsService) GetCaptchaSettings() captcha.Settings {
	values, err := s.deps.Store.GetSettings(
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
	)
	if err != nil {
		values = map[string]string{}
	}
	return captcha.NormalizeSettings(captcha.Settings{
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
}

func parseIntSetting(raw string, fallback int) int {
	if parsed, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil {
		return parsed
	}
	return fallback
}

func normalizeHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsedURL, err := url.ParseRequestURI(trimmed)
	if err != nil || parsedURL == nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return ""
	}
	return trimmed
}

func NormalizePublicHTTPURL(raw string) string {
	return normalizeHTTPURL(raw)
}

func normalizeRateLimitSetting(raw string, fallback, max int) int {
	value := parseIntSetting(raw, fallback)
	return clampRateLimit(value, max)
}

func clampRateLimit(value, max int) int {
	if value < 0 {
		return 0
	}
	if value > max {
		return max
	}
	return value
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func (s *SettingsService) GetCaptchaRateLimit() CaptchaRateLimit {
	values, err := s.deps.Store.GetSettings(
		"captcha_image_rate_limit_per_minute",
		"captcha_precheck_rate_limit_per_minute",
		"captcha_target_rate_limit_per_minute",
	)
	if err != nil {
		return CaptchaRateLimit{
			ImagePerMinute:    appdefaults.DefaultCaptchaImageRateLimitPerMinute,
			PrecheckPerMinute: appdefaults.DefaultCaptchaPrecheckRateLimitPerMinute,
			TargetPerMinute:   appdefaults.DefaultCaptchaTargetRateLimitPerMinute,
		}
	}
	return CaptchaRateLimit{
		ImagePerMinute:    normalizeRateLimitSetting(values["captcha_image_rate_limit_per_minute"], appdefaults.DefaultCaptchaImageRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute),
		PrecheckPerMinute: normalizeRateLimitSetting(values["captcha_precheck_rate_limit_per_minute"], appdefaults.DefaultCaptchaPrecheckRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute),
		TargetPerMinute:   normalizeRateLimitSetting(values["captcha_target_rate_limit_per_minute"], appdefaults.DefaultCaptchaTargetRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute),
	}
}

func (s *SettingsService) GetDeveloperManagedUsersSearchRateLimit() DeveloperManagedUsersSearchRateLimit {
	values, err := s.deps.Store.GetSettings(
		"developer_managed_users_search_window_seconds",
		"developer_managed_users_search_limit",
	)
	if err != nil {
		return DeveloperManagedUsersSearchRateLimit{
			WindowSeconds: appdefaults.DefaultDeveloperManagedUsersSearchWindow,
			Limit:         appdefaults.DefaultDeveloperManagedUsersSearchLimit,
		}
	}
	windowSeconds := appdefaults.DefaultDeveloperManagedUsersSearchWindow
	if raw := strings.TrimSpace(values["developer_managed_users_search_window_seconds"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
			windowSeconds = parsed
		}
	}
	limit := appdefaults.DefaultDeveloperManagedUsersSearchLimit
	if raw := strings.TrimSpace(values["developer_managed_users_search_limit"]); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed >= 0 {
			limit = parsed
		}
	}
	return DeveloperManagedUsersSearchRateLimit{
		WindowSeconds: windowSeconds,
		Limit:         limit,
	}
}
