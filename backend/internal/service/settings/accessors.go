package settings

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/captcha"
	"mysso/backend/internal/domain"
)

func (s *SettingsService) IsUserRegistrationAllowed() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	return sys.AllowUserRegistration
}

func (s *SettingsService) IsPasswordLoginEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	return sys.EnablePasswordLogin
}

func (s *SettingsService) IsEmailOTPLoginEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	return sys.EnableEmailOTPLogin
}

func (s *SettingsService) IsMagicLinkLoginEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return appdefaults.DefaultEnableMagicLinkLogin
	}
	return sys.EnableMagicLinkLogin
}

func (s *SettingsService) GetMagicLinkTTL() time.Duration {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil || sys == nil || sys.MagicLinkTTLMinute <= 0 {
		return time.Duration(appdefaults.DefaultMagicLinkTTLMinutes) * time.Minute
	}
	return time.Duration(clampInt(sys.MagicLinkTTLMinute, 1, 60)) * time.Minute
}

func (s *SettingsService) IsTOTPMFAEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return appdefaults.DefaultEnableTOTPMFA
	}
	return sys.EnableTOTPMFA
}

func (s *SettingsService) IsPasskeyLoginEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	return sys.EnablePasskeyLogin
}

func (s *SettingsService) IsPhoneVerificationEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	return sys.EnablePhoneVerification
}

func (s *SettingsService) IsAccountDeletionPhoneCodeRequired() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	if !sys.EnablePhoneVerification {
		return false
	}
	return sys.RequirePhoneCodeForAccountDeletion
}

func (s *SettingsService) GetOrgBlockedEmailDomains() []string {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return domain.DefaultBlockedOrgEmailDomains()
	}
	return append([]string{}, sys.OrgBlockedEmailDomains...)
}

func (s *SettingsService) IsQRLoginEnabled() bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return false
	}
	return sys.EnableQRLogin
}

func (s *SettingsService) GetVerificationCodeCooldownSeconds() int {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return appdefaults.DefaultVerificationCodeCooldownSeconds
	}
	return sys.SMTPVerificationCodeCooldownSecond
}

func (s *SettingsService) GetVerificationCodeDailyLimit() VerificationCodeDailyLimit {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return VerificationCodeDailyLimit{
			Email: appdefaults.DefaultEmailVerificationCodeDailyLimit,
			SMS:   appdefaults.DefaultSMSVerificationCodeDailyLimit,
		}
	}
	return VerificationCodeDailyLimit{
		Email: sys.EmailVerificationCodeDailyLimit,
		SMS:   sys.SMSVerificationCodeDailyLimit,
	}
}

func (s *SettingsService) GetCaptchaSettings() captcha.Settings {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return captcha.NormalizeSettings(captcha.Settings{
			Enabled:            appdefaults.DefaultCaptchaEnabled,
			Height:             appdefaults.DefaultCaptchaHeight,
			Width:              appdefaults.DefaultCaptchaWidth,
			Mode:               appdefaults.DefaultCaptchaMode,
			ComplexOfNoiseText: appdefaults.DefaultCaptchaComplexOfNoiseText,
			ComplexOfNoiseDot:  appdefaults.DefaultCaptchaComplexOfNoiseDot,
			IsShowHollowLine:   appdefaults.DefaultCaptchaIsShowHollowLine,
			IsShowNoiseDot:     appdefaults.DefaultCaptchaIsShowNoiseDot,
			IsShowNoiseText:    appdefaults.DefaultCaptchaIsShowNoiseText,
			IsShowSlimeLine:    appdefaults.DefaultCaptchaIsShowSlimeLine,
			IsShowSineLine:     appdefaults.DefaultCaptchaIsShowSineLine,
			Length:             appdefaults.DefaultCaptchaLength,
			TTL:                time.Duration(appdefaults.DefaultCaptchaTTLSeconds) * time.Second,
		})
	}
	return captcha.NormalizeSettings(captcha.Settings{
		Enabled:            sys.CaptchaEnabled,
		Height:             appdefaults.DefaultCaptchaHeight,
		Width:              appdefaults.DefaultCaptchaWidth,
		Mode:               sys.CaptchaMode,
		ComplexOfNoiseText: sys.CaptchaComplexOfNoiseText,
		ComplexOfNoiseDot:  sys.CaptchaComplexOfNoiseDot,
		IsShowHollowLine:   sys.CaptchaIsShowHollowLine,
		IsShowNoiseDot:     sys.CaptchaIsShowNoiseDot,
		IsShowNoiseText:    sys.CaptchaIsShowNoiseText,
		IsShowSlimeLine:    sys.CaptchaIsShowSlimeLine,
		IsShowSineLine:     sys.CaptchaIsShowSineLine,
		Length:             sys.CaptchaLength,
		TTL:                time.Duration(sys.CaptchaTTLSeconds) * time.Second,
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
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return CaptchaRateLimit{
			ImagePerMinute:    appdefaults.DefaultCaptchaImageRateLimitPerMinute,
			PrecheckPerMinute: appdefaults.DefaultCaptchaPrecheckRateLimitPerMinute,
			TargetPerMinute:   appdefaults.DefaultCaptchaTargetRateLimitPerMinute,
		}
	}
	return CaptchaRateLimit{
		ImagePerMinute:    sys.CaptchaImageRateLimitPerMinute,
		PrecheckPerMinute: sys.CaptchaPrecheckRateLimitPerMinute,
		TargetPerMinute:   sys.CaptchaTargetRateLimitPerMinute,
	}
}
