package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/captcha"
	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/templateutil"
)

func (s *SettingsService) UpdateSystemSettingsWithPrivilege(input SystemSettings, actorIsSuperAdmin bool) error {
	currentBundle, err := s.loadSystemSettingsBundleFromStore()
	if err != nil {
		return err
	}
	currentSettings := currentBundle.value

	normalizedSMSProvider := strings.ToLower(strings.TrimSpace(input.SMSProvider))
	if normalizedSMSProvider == "" {
		normalizedSMSProvider = "disabled"
	}
	if normalizedSMSProvider == "disabled" {
		if input.EnablePhoneVerification && !currentSettings.EnablePhoneVerification {
			return fmt.Errorf("please configure an sms provider before enabling phone verification")
		}
		// Automatically turn off phone verification if the SMS provider is disabled so the invariant never drifts.
		input.EnablePhoneVerification = false
	}

	if !input.EnablePasswordLogin && !input.EnableEmailOTPLogin && !input.EnableMagicLinkLogin && !input.EnablePasskeyLogin && !input.EnablePhoneVerification && !input.EnableQRLogin {
		return fmt.Errorf("at least one login method must remain enabled")
	}
	currentOIDCFirstPartyClientSecret := currentBundle.rawFirstPartySecret
	currentSMTPPassword := currentBundle.rawSMTPPassword
	currentSMSPassword := currentBundle.rawSMSPassword
	currentAliyunSMSAccessKeySecret := currentBundle.rawAliyunSecret
	currentRedisPassword := currentBundle.rawRedisPassword

	if strings.TrimSpace(input.SiteName) == "" {
		input.SiteName = appdefaults.DefaultSiteName
	}
	if input.APPCurrentVersionCode < 1 {
		input.APPCurrentVersionCode = 1
	}
	input.APPDownloadURL = strings.TrimSpace(input.APPDownloadURL)
	if input.APPDownloadURL != "" {
		if normalizedURL := normalizeHTTPURL(input.APPDownloadURL); normalizedURL == "" {
			return fmt.Errorf("app download url must be a valid http or https URL")
		} else {
			input.APPDownloadURL = normalizedURL
		}
	}
	if strings.TrimSpace(input.PublicBaseURL) == "" {
		input.PublicBaseURL = s.deps.Cfg.HTTP.PublicBase
	}
	if strings.TrimSpace(input.FrontendBaseURL) == "" {
		input.FrontendBaseURL = s.deps.Cfg.HTTP.FrontendBase
	}
	if strings.TrimSpace(input.OIDCFirstPartyClientID) == "" {
		input.OIDCFirstPartyClientID = s.deps.Cfg.OIDC.FirstPartyClientID
	}
	isChangingFirstPartySecret := strings.TrimSpace(input.OIDCFirstPartyClientSecret) != "" &&
		strings.TrimSpace(input.OIDCFirstPartyClientSecret) != currentOIDCFirstPartyClientSecret
	if strings.TrimSpace(input.OIDCFirstPartyClientSecret) == "" {
		input.OIDCFirstPartyClientSecret = currentOIDCFirstPartyClientSecret
	}
	if strings.TrimSpace(input.OIDCFirstPartyClientSecret) == "" {
		return fmt.Errorf("first-party client secret is required")
	}
	if strings.TrimSpace(input.OIDCFirstPartyScope) == "" {
		input.OIDCFirstPartyScope = s.deps.Cfg.OIDC.FirstPartyScope
	}

	input.RedisAddr = strings.TrimSpace(input.RedisAddr)
	if input.RedisAddr != "" {
		normalizedRedisAddr, addrErr := runtimekv.ValidateRedisAddr(input.RedisAddr)
		if addrErr != nil {
			return addrErr
		}
		input.RedisAddr = normalizedRedisAddr
	} else if input.RedisEnabled {
		return fmt.Errorf("redis address (host:port) is required when Redis is enabled")
	}
	if input.RedisDB < 0 || input.RedisDB > 15 {
		return fmt.Errorf("redis db index must be between 0 and 15")
	}
	input.RedisKeyPrefix = runtimekv.SanitizeKeyPrefix(input.RedisKeyPrefix)

	// Guard security-critical platform infrastructure and outbound authentication delivery channels strictly
	// to Super Administrators (preventing delegated PermPlatformSettingsWrite operators from hijacking CORS,
	// first-party OIDC, Redis, or redirecting SMTP/SMS channels to capture Super Admin Magic Links / OTPs).
	if !actorIsSuperAdmin {
		normalizedAutoIDs := templateutil.NormalizeListSetting(input.OIDCAutoApproveClientIDs)
		normalizedAutoHosts := templateutil.NormalizeListSetting(input.OIDCAutoApproveRedirectHosts)
		nextSMTPPort := strings.TrimSpace(input.SMTPPort)
		if nextSMTPPort == "" {
			nextSMTPPort = appdefaults.DefaultSMTPPort
		}
		nextSMSBase := strings.TrimRight(strings.TrimSpace(input.SMSAPIBase), "/")
		if nextSMSBase == "" {
			nextSMSBase = strings.TrimRight(appdefaults.DefaultSMSAPIBase, "/")
		}
		currSMSBase := strings.TrimRight(strings.TrimSpace(currentSettings.SMSAPIBase), "/")
		nextAliyunEp := strings.TrimSpace(input.AliyunSMSEndpoint)
		if nextAliyunEp == "" {
			nextAliyunEp = appdefaults.DefaultAliyunSMSEndpoint
		}
		isChangingInfra := strings.TrimSpace(input.PublicBaseURL) != strings.TrimSpace(currentSettings.PublicBaseURL) ||
			strings.TrimSpace(input.FrontendBaseURL) != strings.TrimSpace(currentSettings.FrontendBaseURL) ||
			strings.TrimSpace(input.OIDCFirstPartyClientID) != strings.TrimSpace(currentSettings.OIDCFirstPartyClientID) ||
			isChangingFirstPartySecret ||
			strings.TrimSpace(input.OIDCFirstPartyScope) != strings.TrimSpace(currentSettings.OIDCFirstPartyScope) ||
			normalizedAutoIDs != templateutil.NormalizeListSetting(currentSettings.OIDCAutoApproveClientIDs) ||
			normalizedAutoHosts != templateutil.NormalizeListSetting(currentSettings.OIDCAutoApproveRedirectHosts) ||
			input.RedisEnabled != currentSettings.RedisEnabled ||
			input.RedisAddr != strings.TrimSpace(currentSettings.RedisAddr) ||
			strings.TrimSpace(input.RedisUsername) != strings.TrimSpace(currentSettings.RedisUsername) ||
			strings.TrimSpace(input.RedisPassword) != "" ||
			input.RedisClearPassword ||
			input.RedisDB != currentSettings.RedisDB ||
			input.RedisTLSEnabled != currentSettings.RedisTLSEnabled ||
			input.RedisKeyPrefix != currentSettings.RedisKeyPrefix ||
			!strings.EqualFold(strings.TrimSpace(input.SMTPHost), strings.TrimSpace(currentSettings.SMTPHost)) ||
			nextSMTPPort != strings.TrimSpace(currentSettings.SMTPPort) ||
			strings.TrimSpace(input.SMTPUsername) != strings.TrimSpace(currentSettings.SMTPUsername) ||
			strings.TrimSpace(input.SMTPPassword) != "" ||
			strings.TrimSpace(input.SMTPFrom) != strings.TrimSpace(currentSettings.SMTPFrom) ||
			input.SMTPForceSSL != currentSettings.SMTPForceSSL ||
			strings.TrimSpace(input.SMSProvider) != strings.TrimSpace(currentSettings.SMSProvider) ||
			strings.TrimSpace(input.SMSTemplateProvider) != strings.TrimSpace(currentSettings.SMSTemplateProvider) ||
			!strings.EqualFold(nextSMSBase, currSMSBase) ||
			strings.TrimSpace(input.SMSUsername) != strings.TrimSpace(currentSettings.SMSUsername) ||
			strings.TrimSpace(input.SMSPassword) != "" ||
			strings.TrimSpace(input.AliyunSMSAccessKeyID) != strings.TrimSpace(currentSettings.AliyunSMSAccessKeyID) ||
			strings.TrimSpace(input.AliyunSMSAccessKeySecret) != "" ||
			!strings.EqualFold(nextAliyunEp, strings.TrimSpace(currentSettings.AliyunSMSEndpoint))
		if isChangingInfra {
			return appurl.ErrForbidden
		}
	}

	if strings.TrimSpace(input.SMTPPort) == "" {
		input.SMTPPort = appdefaults.DefaultSMTPPort
	}
	if err := notify.ValidateSafeSMTPHostPort(input.SMTPHost, input.SMTPPort); err != nil {
		return err
	}
	if strings.TrimSpace(input.SMTPPassword) == "" {
		if strings.TrimSpace(input.SMTPHost) != "" &&
			!strings.EqualFold(strings.TrimSpace(input.SMTPHost), strings.TrimSpace(currentSettings.SMTPHost)) &&
			strings.TrimSpace(currentSMTPPassword) != "" {
			return fmt.Errorf("changing SMTP host requires re-entering the SMTP password")
		}
		input.SMTPPassword = currentSMTPPassword
	}
	if strings.TrimSpace(input.SMSAPIBase) == "" {
		input.SMSAPIBase = appdefaults.DefaultSMSAPIBase
	}
	safeSMSBase, smsBaseErr := notify.ValidateSafeSMSAPIBase(input.SMSAPIBase)
	if smsBaseErr != nil {
		return smsBaseErr
	}
	input.SMSAPIBase = safeSMSBase
	oldSMSBase := strings.TrimRight(strings.TrimSpace(currentSettings.SMSAPIBase), "/") + "/"
	if strings.TrimSpace(input.SMSPassword) == "" {
		if !strings.EqualFold(input.SMSAPIBase, oldSMSBase) && strings.TrimSpace(currentSMSPassword) != "" {
			return fmt.Errorf("changing SMS API base URL requires re-entering the SMS password")
		}
		input.SMSPassword = currentSMSPassword
	}
	if strings.TrimSpace(input.AliyunSMSEndpoint) == "" {
		input.AliyunSMSEndpoint = appdefaults.DefaultAliyunSMSEndpoint
	}
	safeAliyunEndpoint, aliyunEpErr := notify.ValidateSafeAliyunEndpoint(input.AliyunSMSEndpoint)
	if aliyunEpErr != nil {
		return aliyunEpErr
	}
	input.AliyunSMSEndpoint = safeAliyunEndpoint
	if strings.TrimSpace(input.AliyunSMSAccessKeySecret) == "" {
		prevAliyunEp, _ := notify.ValidateSafeAliyunEndpoint(currentSettings.AliyunSMSEndpoint)
		if !strings.EqualFold(input.AliyunSMSEndpoint, prevAliyunEp) &&
			strings.TrimSpace(currentAliyunSMSAccessKeySecret) != "" {
			return fmt.Errorf("changing Aliyun SMS endpoint requires re-entering the AccessKey secret")
		}
		input.AliyunSMSAccessKeySecret = currentAliyunSMSAccessKeySecret
	}

	if input.RedisClearPassword {
		input.RedisPassword = ""
	} else if input.RedisPassword == "" {
		if strings.TrimSpace(currentRedisPassword) != "" &&
			((input.RedisAddr != "" && !strings.EqualFold(input.RedisAddr, strings.TrimSpace(currentSettings.RedisAddr))) ||
				strings.TrimSpace(input.RedisUsername) != strings.TrimSpace(currentSettings.RedisUsername) ||
				(currentSettings.RedisTLSEnabled && !input.RedisTLSEnabled)) {
			return fmt.Errorf("changing Redis address, username, or disabling TLS requires re-entering or clearing the Redis password")
		}
		input.RedisPassword = currentRedisPassword
	}

	nextRedisCfg := config.RedisConfig{
		Enabled:    input.RedisEnabled,
		Addr:       strings.TrimSpace(input.RedisAddr),
		Username:   strings.TrimSpace(input.RedisUsername),
		Password:   input.RedisPassword,
		DB:         input.RedisDB,
		TLSEnabled: input.RedisTLSEnabled,
		KeyPrefix:  input.RedisKeyPrefix,
	}
	// Verify candidate Redis connectivity BEFORE writing to MySQL so failed Redis changes never corrupt DB state.
	if input.RedisEnabled {
		if _, pingErr := runtimekv.TestConnection(context.Background(), nextRedisCfg); pingErr != nil {
			return pingErr
		}
	}

	if input.SMTPVerificationCodeTTLMinute <= 0 {
		input.SMTPVerificationCodeTTLMinute = appdefaults.DefaultVerificationCodeTTLMinutes
	}
	if input.MagicLinkTTLMinute <= 0 {
		input.MagicLinkTTLMinute = appdefaults.DefaultMagicLinkTTLMinutes
	}
	input.MagicLinkTTLMinute = clampInt(input.MagicLinkTTLMinute, 1, 60)
	if input.SMTPVerificationCodeCooldownSecond < 0 {
		input.SMTPVerificationCodeCooldownSecond = 0
	}
	input.EmailVerificationCodeDailyLimit = clampRateLimit(input.EmailVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit)
	input.SMSVerificationCodeDailyLimit = clampRateLimit(input.SMSVerificationCodeDailyLimit, appdefaults.MaxVerificationCodeDailyLimit)
	captchaSettings := captcha.NormalizeSettings(captcha.Settings{
		Enabled:            input.CaptchaEnabled,
		Height:             appdefaults.DefaultCaptchaHeight,
		Width:              appdefaults.DefaultCaptchaWidth,
		Mode:               input.CaptchaMode,
		ComplexOfNoiseText: input.CaptchaComplexOfNoiseText,
		ComplexOfNoiseDot:  input.CaptchaComplexOfNoiseDot,
		IsShowHollowLine:   input.CaptchaIsShowHollowLine,
		IsShowNoiseDot:     input.CaptchaIsShowNoiseDot,
		IsShowNoiseText:    input.CaptchaIsShowNoiseText,
		IsShowSlimeLine:    input.CaptchaIsShowSlimeLine,
		IsShowSineLine:     input.CaptchaIsShowSineLine,
		Length:             input.CaptchaLength,
		TTL:                time.Duration(input.CaptchaTTLSeconds) * time.Second,
	})
	input.CaptchaMode = captchaSettings.Mode
	input.CaptchaComplexOfNoiseText = captchaSettings.ComplexOfNoiseText
	input.CaptchaComplexOfNoiseDot = captchaSettings.ComplexOfNoiseDot
	input.CaptchaIsShowHollowLine = captchaSettings.IsShowHollowLine
	input.CaptchaIsShowNoiseDot = captchaSettings.IsShowNoiseDot
	input.CaptchaIsShowNoiseText = captchaSettings.IsShowNoiseText
	input.CaptchaIsShowSlimeLine = captchaSettings.IsShowSlimeLine
	input.CaptchaIsShowSineLine = captchaSettings.IsShowSineLine
	input.CaptchaLength = captchaSettings.Length
	input.CaptchaTTLSeconds = int(captchaSettings.TTL.Seconds())

	if strings.TrimSpace(input.LoginCodeSubjectTemplate) == "" {
		input.LoginCodeSubjectTemplate = appdefaults.DefaultLoginCodeSubjectTemplate
	}
	if strings.TrimSpace(input.LoginCodeBodyTemplate) == "" {
		input.LoginCodeBodyTemplate = appdefaults.DefaultLoginCodeBodyTemplate
	}
	if strings.TrimSpace(input.LoginCodeSubjectTemplateEN) == "" {
		input.LoginCodeSubjectTemplateEN = appdefaults.DefaultLoginCodeSubjectTemplateEN
	}
	if strings.TrimSpace(input.LoginCodeBodyTemplateEN) == "" {
		input.LoginCodeBodyTemplateEN = appdefaults.DefaultLoginCodeBodyTemplateEN
	}
	if strings.TrimSpace(input.RegisterCodeSubjectTemplate) == "" {
		input.RegisterCodeSubjectTemplate = appdefaults.DefaultRegisterCodeSubjectTemplate
	}
	if strings.TrimSpace(input.RegisterCodeBodyTemplate) == "" {
		input.RegisterCodeBodyTemplate = appdefaults.DefaultRegisterCodeBodyTemplate
	}
	if strings.TrimSpace(input.RegisterCodeSubjectTemplateEN) == "" {
		input.RegisterCodeSubjectTemplateEN = appdefaults.DefaultRegisterCodeSubjectTemplateEN
	}
	if strings.TrimSpace(input.RegisterCodeBodyTemplateEN) == "" {
		input.RegisterCodeBodyTemplateEN = appdefaults.DefaultRegisterCodeBodyTemplateEN
	}
	if strings.TrimSpace(input.ResetPasswordCodeSubjectTemplate) == "" {
		input.ResetPasswordCodeSubjectTemplate = appdefaults.DefaultResetPasswordCodeSubjectTemplate
	}
	if strings.TrimSpace(input.ResetPasswordCodeBodyTemplate) == "" {
		input.ResetPasswordCodeBodyTemplate = appdefaults.DefaultResetPasswordCodeBodyTemplate
	}
	if strings.TrimSpace(input.ResetPasswordCodeSubjectTemplateEN) == "" {
		input.ResetPasswordCodeSubjectTemplateEN = appdefaults.DefaultResetPasswordCodeSubjectTemplateEN
	}
	if strings.TrimSpace(input.ResetPasswordCodeBodyTemplateEN) == "" {
		input.ResetPasswordCodeBodyTemplateEN = appdefaults.DefaultResetPasswordCodeBodyTemplateEN
	}
	if strings.TrimSpace(input.DeleteAccountCodeSubjectTemplate) == "" {
		input.DeleteAccountCodeSubjectTemplate = appdefaults.DefaultDeleteAccountCodeSubjectTemplate
	}
	if strings.TrimSpace(input.DeleteAccountCodeBodyTemplate) == "" {
		input.DeleteAccountCodeBodyTemplate = appdefaults.DefaultDeleteAccountCodeBodyTemplate
	}
	if strings.TrimSpace(input.DeleteAccountCodeSubjectTemplateEN) == "" {
		input.DeleteAccountCodeSubjectTemplateEN = appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN
	}
	if strings.TrimSpace(input.DeleteAccountCodeBodyTemplateEN) == "" {
		input.DeleteAccountCodeBodyTemplateEN = appdefaults.DefaultDeleteAccountCodeBodyTemplateEN
	}
	if strings.TrimSpace(input.ChangeEmailCodeSubjectTemplate) == "" {
		input.ChangeEmailCodeSubjectTemplate = appdefaults.DefaultChangeEmailCodeSubjectTemplate
	}
	if strings.TrimSpace(input.ChangeEmailCodeBodyTemplate) == "" {
		input.ChangeEmailCodeBodyTemplate = appdefaults.DefaultChangeEmailCodeBodyTemplate
	}
	if strings.TrimSpace(input.ChangeEmailCodeSubjectTemplateEN) == "" {
		input.ChangeEmailCodeSubjectTemplateEN = appdefaults.DefaultChangeEmailCodeSubjectTemplateEN
	}
	if strings.TrimSpace(input.ChangeEmailCodeBodyTemplateEN) == "" {
		input.ChangeEmailCodeBodyTemplateEN = appdefaults.DefaultChangeEmailCodeBodyTemplateEN
	}
	if strings.TrimSpace(input.MagicLinkSubjectTemplate) == "" {
		input.MagicLinkSubjectTemplate = appdefaults.DefaultMagicLinkSubjectTemplate
	}
	if strings.TrimSpace(input.MagicLinkBodyTemplate) == "" {
		input.MagicLinkBodyTemplate = appdefaults.DefaultMagicLinkBodyTemplate
	}
	if strings.TrimSpace(input.MagicLinkSubjectTemplateEN) == "" {
		input.MagicLinkSubjectTemplateEN = appdefaults.DefaultMagicLinkSubjectTemplateEN
	}
	if strings.TrimSpace(input.MagicLinkBodyTemplateEN) == "" {
		input.MagicLinkBodyTemplateEN = appdefaults.DefaultMagicLinkBodyTemplateEN
	}
	if strings.TrimSpace(input.SMSProvider) == "" {
		input.SMSProvider = appdefaults.DefaultSMSProvider
	}
	if strings.TrimSpace(input.SMSTemplateProvider) == "" {
		input.SMSTemplateProvider = appdefaults.DefaultSMSTemplateProvider
	}
	if strings.TrimSpace(input.SMSLoginTemplate) == "" {
		input.SMSLoginTemplate = appdefaults.DefaultSMSLoginTemplate
	}
	if strings.TrimSpace(input.SMSRegisterTemplate) == "" {
		input.SMSRegisterTemplate = appdefaults.DefaultSMSRegisterTemplate
	}
	if strings.TrimSpace(input.SMSResetPasswordTemplate) == "" {
		input.SMSResetPasswordTemplate = appdefaults.DefaultSMSResetPasswordTemplate
	}
	if strings.TrimSpace(input.SMSBindPhoneTemplate) == "" {
		input.SMSBindPhoneTemplate = appdefaults.DefaultSMSBindPhoneTemplate
	}
	if strings.TrimSpace(input.SMSDeleteAccountTemplate) == "" {
		input.SMSDeleteAccountTemplate = appdefaults.DefaultSMSDeleteAccountTemplate
	}
	if strings.TrimSpace(input.AliyunSMSRegionID) == "" {
		input.AliyunSMSRegionID = appdefaults.DefaultAliyunSMSRegionID
	}

	input.RiskImmediateBindProbability = clampInt(input.RiskImmediateBindProbability, 0, 100)
	input.RiskDelayedBindProbability = clampInt(input.RiskDelayedBindProbability, 0, 100)
	if input.RiskDelayedBindLoginCount <= 0 {
		input.RiskDelayedBindLoginCount = appdefaults.DefaultRiskDelayedBindLoginCount
	}
	input.RiskTrustedDeviceDays = clampInt(input.RiskTrustedDeviceDays, 0, 365)
	input.RiskMitigationHours = clampInt(input.RiskMitigationHours, 0, 8760)
	input.RiskTrustedDeviceScoreDiscount = clampInt(input.RiskTrustedDeviceScoreDiscount, 0, 100)
	input.RiskMitigationScoreDiscount = clampInt(input.RiskMitigationScoreDiscount, 0, 100)
	input.RiskHighRiskGeoDiscount = clampInt(input.RiskHighRiskGeoDiscount, 0, 100)
	input.RiskNewDeviceDiscount = clampInt(input.RiskNewDeviceDiscount, 0, 100)
	input.RiskIPChangeDiscount = clampInt(input.RiskIPChangeDiscount, 0, 100)
	input.RiskScoreWindowDays = clampInt(input.RiskScoreWindowDays, 1, 365)
	input.RiskFailedLoginScoreWeight = clampInt(input.RiskFailedLoginScoreWeight, 0, 100)
	input.RiskFailedLoginScoreCap = clampInt(input.RiskFailedLoginScoreCap, 0, 100)
	if input.RiskImmediateBindProbability+input.RiskDelayedBindProbability != 100 {
		return fmt.Errorf("risk probabilities must add up to 100")
	}
	if input.RiskControlEnabled || input.RiskPhoneBindingEnabled {
		if err := validateRiskControlPrerequisites(input); err != nil {
			return err
		}
	}
	input.DeveloperManagedUsersSearchWindowSec = clampInt(input.DeveloperManagedUsersSearchWindowSec, 0, appdefaults.MaxDeveloperManagedUsersSearchWindow)
	input.DeveloperManagedUsersSearchLimit = clampInt(input.DeveloperManagedUsersSearchLimit, 0, appdefaults.MaxDeveloperManagedUsersSearchLimit)
	input.CaptchaImageRateLimitPerMinute = clampRateLimit(input.CaptchaImageRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)
	input.CaptchaPrecheckRateLimitPerMinute = clampRateLimit(input.CaptchaPrecheckRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)
	input.CaptchaTargetRateLimitPerMinute = clampRateLimit(input.CaptchaTargetRateLimitPerMinute, appdefaults.MaxCaptchaRateLimitPerMinute)

	if input.LogAuditRetentionDays <= 0 {
		input.LogAuditRetentionDays = currentSettings.LogAuditRetentionDays
	}
	if input.LogOrgAuditRetentionDays <= 0 {
		input.LogOrgAuditRetentionDays = currentSettings.LogOrgAuditRetentionDays
	}
	if input.LogRiskRetentionDays <= 0 {
		input.LogRiskRetentionDays = currentSettings.LogRiskRetentionDays
	}
	if input.LogSendRetentionDays <= 0 {
		input.LogSendRetentionDays = currentSettings.LogSendRetentionDays
	}
	if input.LogRevokedConsentRetentionDays <= 0 {
		input.LogRevokedConsentRetentionDays = currentSettings.LogRevokedConsentRetentionDays
	}

	orgBlockedDomains := currentSettings.OrgBlockedEmailDomains
	if input.OrgBlockedEmailDomains != nil {
		normalizedBlocked, normErr := domain.NormalizeEmailDomainList(input.OrgBlockedEmailDomains)
		if normErr != nil {
			return normErr
		}
		orgBlockedDomains = normalizedBlocked
	}
	orgBlockedDomainsJSON, _ := json.Marshal(orgBlockedDomains)

	if err := s.deps.Store.UpsertSettings(map[string]string{
		"allow_user_registration":                       strconv.FormatBool(input.AllowUserRegistration),
		"enable_password_login":                         strconv.FormatBool(input.EnablePasswordLogin),
		"enable_email_otp_login":                        strconv.FormatBool(input.EnableEmailOTPLogin),
		"enable_magic_link_login":                       strconv.FormatBool(input.EnableMagicLinkLogin),
		"magic_link_ttl_minutes":                        strconv.Itoa(input.MagicLinkTTLMinute),
		"enable_passkey_login":                          strconv.FormatBool(input.EnablePasskeyLogin),
		"enable_totp_mfa":                               strconv.FormatBool(input.EnableTOTPMFA),
		"enable_phone_verification":                     strconv.FormatBool(input.EnablePhoneVerification),
		"org_blocked_email_domains":                     string(orgBlockedDomainsJSON),
		"enable_qr_login":                               strconv.FormatBool(input.EnableQRLogin),
		"app_current_version_code":                      strconv.Itoa(input.APPCurrentVersionCode),
		"app_current_version_name":                      strings.TrimSpace(input.APPCurrentVersionName),
		"app_download_url":                              input.APPDownloadURL,
		"app_force_update":                              strconv.FormatBool(input.APPForceUpdate),
		"site_name":                                     strings.TrimSpace(input.SiteName),
		"site_name_en":                                  strings.TrimSpace(input.SiteNameEN),
		"site_browser_title":                            strings.TrimSpace(input.SiteBrowserTitle),
		"site_browser_title_en":                         strings.TrimSpace(input.SiteBrowserTitleEN),
		"site_logo_data_url":                            strings.TrimSpace(input.SiteLogoDataURL),
		"site_footer_text":                              input.SiteFooterText,
		"site_icp_record_number":                        strings.TrimSpace(input.SiteICPRecordNumber),
		"site_public_security_record_number":            strings.TrimSpace(input.SitePublicSecurityRecordNumber),
		"home_page_announcement_enabled":                strconv.FormatBool(input.HomePageAnnouncementEnabled),
		"home_page_announcement_content":                strings.TrimSpace(input.HomePageAnnouncementContent),
		"user_center_announcement_enabled":              strconv.FormatBool(input.UserCenterAnnouncementEnabled),
		"user_center_announcement_content":              strings.TrimSpace(input.UserCenterAnnouncementContent),
		"developer_announcement_enabled":                strconv.FormatBool(input.DeveloperAnnouncementEnabled),
		"developer_announcement_content":                strings.TrimSpace(input.DeveloperAnnouncementContent),
		"public_base_url":                               strings.TrimSpace(input.PublicBaseURL),
		"frontend_base_url":                             strings.TrimSpace(input.FrontendBaseURL),
		"oidc_first_party_client_id":                    strings.TrimSpace(input.OIDCFirstPartyClientID),
		"oidc_first_party_client_secret":                strings.TrimSpace(input.OIDCFirstPartyClientSecret),
		"oidc_first_party_scope":                        strings.TrimSpace(input.OIDCFirstPartyScope),
		"oidc_auto_approve_client_ids":                  templateutil.NormalizeListSetting(input.OIDCAutoApproveClientIDs),
		"oidc_auto_approve_redirect_hosts":              templateutil.NormalizeListSetting(input.OIDCAutoApproveRedirectHosts),
		"allowed_countries":                             strings.Join(normalizeAllowedCountries(input.AllowedCountries), ","),
		"smtp_host":                                     strings.TrimSpace(input.SMTPHost),
		"smtp_port":                                     strings.TrimSpace(input.SMTPPort),
		"smtp_username":                                 strings.TrimSpace(input.SMTPUsername),
		"smtp_password":                                 input.SMTPPassword,
		"smtp_from":                                     strings.TrimSpace(input.SMTPFrom),
		"smtp_force_ssl":                                strconv.FormatBool(input.SMTPForceSSL),
		"smtp_verification_code_ttl_minutes":            strconv.Itoa(input.SMTPVerificationCodeTTLMinute),
		"smtp_verification_code_cooldown_seconds":       strconv.Itoa(input.SMTPVerificationCodeCooldownSecond),
		"email_verification_code_daily_limit":           strconv.Itoa(input.EmailVerificationCodeDailyLimit),
		"sms_verification_code_daily_limit":             strconv.Itoa(input.SMSVerificationCodeDailyLimit),
		"captcha_enabled":                               strconv.FormatBool(input.CaptchaEnabled),
		"captcha_mode":                                  strconv.Itoa(input.CaptchaMode),
		"captcha_ComplexOfNoiseText":                    strconv.Itoa(input.CaptchaComplexOfNoiseText),
		"captcha_ComplexOfNoiseDot":                     strconv.Itoa(input.CaptchaComplexOfNoiseDot),
		"captcha_IsShowHollowLine":                      strconv.FormatBool(input.CaptchaIsShowHollowLine),
		"captcha_IsShowNoiseDot":                        strconv.FormatBool(input.CaptchaIsShowNoiseDot),
		"captcha_IsShowNoiseText":                       strconv.FormatBool(input.CaptchaIsShowNoiseText),
		"captcha_IsShowSlimeLine":                       strconv.FormatBool(input.CaptchaIsShowSlimeLine),
		"captcha_IsShowSineLine":                        strconv.FormatBool(input.CaptchaIsShowSineLine),
		"captcha_CaptchaLen":                            strconv.Itoa(input.CaptchaLength),
		"captcha_ttl_seconds":                           strconv.Itoa(input.CaptchaTTLSeconds),
		"captcha_image_rate_limit_per_minute":           strconv.Itoa(input.CaptchaImageRateLimitPerMinute),
		"captcha_precheck_rate_limit_per_minute":        strconv.Itoa(input.CaptchaPrecheckRateLimitPerMinute),
		"captcha_target_rate_limit_per_minute":          strconv.Itoa(input.CaptchaTargetRateLimitPerMinute),
		"login_code_subject_template":                   strings.TrimSpace(input.LoginCodeSubjectTemplate),
		"login_code_body_template":                      input.LoginCodeBodyTemplate,
		"login_code_subject_template_en":                strings.TrimSpace(input.LoginCodeSubjectTemplateEN),
		"login_code_body_template_en":                   input.LoginCodeBodyTemplateEN,
		"register_code_subject_template":                strings.TrimSpace(input.RegisterCodeSubjectTemplate),
		"register_code_body_template":                   input.RegisterCodeBodyTemplate,
		"register_code_subject_template_en":             strings.TrimSpace(input.RegisterCodeSubjectTemplateEN),
		"register_code_body_template_en":                input.RegisterCodeBodyTemplateEN,
		"reset_password_code_subject_template":          strings.TrimSpace(input.ResetPasswordCodeSubjectTemplate),
		"reset_password_code_body_template":             input.ResetPasswordCodeBodyTemplate,
		"reset_password_code_subject_template_en":       strings.TrimSpace(input.ResetPasswordCodeSubjectTemplateEN),
		"reset_password_code_body_template_en":          input.ResetPasswordCodeBodyTemplateEN,
		"delete_account_code_subject_template":          strings.TrimSpace(input.DeleteAccountCodeSubjectTemplate),
		"delete_account_code_body_template":             input.DeleteAccountCodeBodyTemplate,
		"delete_account_code_subject_template_en":       strings.TrimSpace(input.DeleteAccountCodeSubjectTemplateEN),
		"delete_account_code_body_template_en":          input.DeleteAccountCodeBodyTemplateEN,
		"change_email_code_subject_template":            strings.TrimSpace(input.ChangeEmailCodeSubjectTemplate),
		"change_email_code_body_template":               input.ChangeEmailCodeBodyTemplate,
		"change_email_code_subject_template_en":         strings.TrimSpace(input.ChangeEmailCodeSubjectTemplateEN),
		"change_email_code_body_template_en":            input.ChangeEmailCodeBodyTemplateEN,
		"magic_link_subject_template":                   strings.TrimSpace(input.MagicLinkSubjectTemplate),
		"magic_link_body_template":                      input.MagicLinkBodyTemplate,
		"magic_link_subject_template_en":                strings.TrimSpace(input.MagicLinkSubjectTemplateEN),
		"magic_link_body_template_en":                   input.MagicLinkBodyTemplateEN,
		"sms_provider":                                  strings.TrimSpace(input.SMSProvider),
		"sms_template_provider":                         strings.TrimSpace(input.SMSTemplateProvider),
		"sms_api_base":                                  strings.TrimSpace(input.SMSAPIBase),
		"sms_username":                                  strings.TrimSpace(input.SMSUsername),
		"sms_password":                                  input.SMSPassword,
		"sms_signature":                                 strings.TrimSpace(input.SMSSignature),
		"sms_login_template":                            input.SMSLoginTemplate,
		"sms_register_template":                         input.SMSRegisterTemplate,
		"sms_reset_password_template":                   input.SMSResetPasswordTemplate,
		"sms_bind_phone_template":                       input.SMSBindPhoneTemplate,
		"sms_delete_account_template":                   input.SMSDeleteAccountTemplate,
		"aliyun_sms_access_key_id":                      strings.TrimSpace(input.AliyunSMSAccessKeyID),
		"aliyun_sms_access_key_secret":                  input.AliyunSMSAccessKeySecret,
		"aliyun_sms_endpoint":                           strings.TrimSpace(input.AliyunSMSEndpoint),
		"aliyun_sms_region_id":                          strings.TrimSpace(input.AliyunSMSRegionID),
		"aliyun_sms_sign_name":                          strings.TrimSpace(input.AliyunSMSSignName),
		"aliyun_sms_login_template_code":                strings.TrimSpace(input.AliyunSMSLoginTemplateCode),
		"aliyun_sms_register_template_code":             strings.TrimSpace(input.AliyunSMSRegisterTemplateCode),
		"aliyun_sms_reset_template_code":                strings.TrimSpace(input.AliyunSMSResetTemplateCode),
		"aliyun_sms_bind_phone_template_code":           strings.TrimSpace(input.AliyunSMSBindPhoneTemplateCode),
		"aliyun_sms_delete_template_code":               strings.TrimSpace(input.AliyunSMSDeleteTemplateCode),
		"risk_control_enabled":                          strconv.FormatBool(input.RiskControlEnabled),
		"risk_phone_binding_enabled":                    strconv.FormatBool(input.RiskPhoneBindingEnabled),
		"risk_immediate_bind_probability":               strconv.Itoa(input.RiskImmediateBindProbability),
		"risk_delayed_bind_probability":                 strconv.Itoa(input.RiskDelayedBindProbability),
		"risk_delayed_bind_login_count":                 strconv.Itoa(input.RiskDelayedBindLoginCount),
		"risk_medium_threshold":                         strconv.Itoa(input.RiskMediumThreshold),
		"risk_high_threshold":                           strconv.Itoa(input.RiskHighThreshold),
		"risk_critical_threshold":                       strconv.Itoa(input.RiskCriticalThreshold),
		"risk_auto_block_threshold":                     strconv.Itoa(input.RiskAutoBlockThreshold),
		"risk_max_failed_logins":                        strconv.Itoa(input.RiskMaxFailedLogins),
		"risk_lockout_minutes":                          strconv.Itoa(input.RiskLockoutMinutes),
		"risk_score_window_days":                        strconv.Itoa(input.RiskScoreWindowDays),
		"risk_failed_login_score_weight":                strconv.Itoa(input.RiskFailedLoginScoreWeight),
		"risk_failed_login_score_cap":                   strconv.Itoa(input.RiskFailedLoginScoreCap),
		"risk_enable_geo_check":                         strconv.FormatBool(input.RiskEnableGeoCheck),
		"risk_enable_device_check":                      strconv.FormatBool(input.RiskEnableDeviceCheck),
		"risk_enable_behavior_check":                    strconv.FormatBool(input.RiskEnableBehaviorCheck),
		"risk_enable_ip_blacklist":                      strconv.FormatBool(input.RiskEnableIPBlacklist),
		"risk_enable_mitigation":                        strconv.FormatBool(input.RiskEnableMitigation),
		"risk_allow_block_step_up":                      strconv.FormatBool(input.RiskAllowBlockStepUp),
		"risk_trusted_device_days":                      strconv.Itoa(input.RiskTrustedDeviceDays),
		"risk_mitigation_hours":                         strconv.Itoa(input.RiskMitigationHours),
		"risk_trusted_device_score_discount":            strconv.Itoa(input.RiskTrustedDeviceScoreDiscount),
		"risk_mitigation_score_discount":                strconv.Itoa(input.RiskMitigationScoreDiscount),
		"risk_high_risk_geo_discount":                   strconv.Itoa(input.RiskHighRiskGeoDiscount),
		"risk_new_device_discount":                      strconv.Itoa(input.RiskNewDeviceDiscount),
		"risk_ip_change_discount":                       strconv.Itoa(input.RiskIPChangeDiscount),
		"risk_trusted_ips":                              strings.TrimSpace(input.RiskTrustedIPs),
		"risk_high_risk_countries":                      strings.TrimSpace(input.RiskHighRiskCountries),
		"developer_managed_users_search_window_seconds": strconv.Itoa(input.DeveloperManagedUsersSearchWindowSec),
		"developer_managed_users_search_limit":          strconv.Itoa(input.DeveloperManagedUsersSearchLimit),
		"log_auto_cleanup_enabled":                      strconv.FormatBool(input.LogAutoCleanupEnabled),
		"log_audit_retention_days":                      strconv.Itoa(clampInt(input.LogAuditRetentionDays, 7, 3650)),
		"log_org_audit_retention_days":                  strconv.Itoa(clampInt(input.LogOrgAuditRetentionDays, 7, 3650)),
		"log_risk_retention_days":                       strconv.Itoa(clampInt(input.LogRiskRetentionDays, 7, 3650)),
		"log_send_retention_days":                       strconv.Itoa(clampInt(input.LogSendRetentionDays, 7, 3650)),
		"log_revoked_consent_retention_days":            strconv.Itoa(clampInt(input.LogRevokedConsentRetentionDays, 7, 3650)),
		"log_user_notification_retention_days":          strconv.Itoa(clampInt(input.LogUserNotificationRetentionDays, 7, 3650)),
		"user_notification_enabled":                     strconv.FormatBool(input.UserNotificationEnabled),
		"user_notification_enabled_types":               marshalUserNotificationEnabledTypes(input.UserNotificationEnabledTypes, currentSettings.UserNotificationEnabledTypes),
		"redis_enabled":                                 strconv.FormatBool(input.RedisEnabled),
		"redis_addr":                                    strings.TrimSpace(input.RedisAddr),
		"redis_username":                                strings.TrimSpace(input.RedisUsername),
		"redis_password":                                input.RedisPassword,
		"redis_db":                                      strconv.Itoa(input.RedisDB),
		"redis_tls_enabled":                             strconv.FormatBool(input.RedisTLSEnabled),
		"redis_key_prefix":                              input.RedisKeyPrefix,
	}); err != nil {
		return err
	}

	if actorIsSuperAdmin {
		if err := s.syncFirstPartyClient(input); err != nil {
			return err
		}
	}

	appurl.RemoveReplacedUploadedFileWithPrefix(currentSettings.SiteLogoDataURL, input.SiteLogoDataURL, "site-logo-")

	s.InvalidateCache()
	var reconfigErr error
	if nextBundle, loadErr := s.loadSystemSettingsBundleFromStore(); loadErr == nil {
		s.cache.Store(nextBundle)
		reconfigErr = s.applyBundleToRuntime(nextBundle)
	}
	runtimekv.Default().PublishInvalidation("system_settings", "all")
	runtimekv.Default().PublishInvalidation("risk_config", "all")
	runtimekv.Default().PublishInvalidation("gateway_app", input.OIDCFirstPartyClientID)
	if input.RedisEnabled && reconfigErr != nil {
		return reconfigErr
	}
	return nil
}

func (s *SettingsService) syncFirstPartyClient(settings SystemSettings) error {
	redirectBase := strings.TrimSpace(settings.FrontendBaseURL)
	if redirectBase == "" {
		redirectBase = s.deps.Cfg.HTTP.PublicBase
	}
	redirectURI := strings.TrimRight(redirectBase, "/") + "/callback"
	scopes := authutil.ParseScope(settings.OIDCFirstPartyScope)
	now := time.Now().UTC()

	app, err := s.deps.Store.FindAppByClientID(settings.OIDCFirstPartyClientID)
	if err == nil {
		app.Name = appdefaults.FirstPartyWebPortalName
		app.OwnerUserID = appdefaults.FirstPartyClientOwnerID
		app.ClientSecret = settings.OIDCFirstPartyClientSecret
		app.HasClientSecret = true
		app.RedirectURIs = []string{redirectURI}
		app.Scopes = scopes
		app.Status = domain.AppApproved
		app.Description = appdefaults.FirstPartyWebPortalDescription
		app.UpdatedAt = now
		return s.deps.Store.UpdateApp(app)
	}
	hashedSecret, err := security.HashPassword(settings.OIDCFirstPartyClientSecret)
	if err != nil {
		return err
	}

	_, err = s.deps.Store.CreateApp(domain.ClientApp{
		ID:              uuid.NewString(),
		Name:            appdefaults.FirstPartyWebPortalName,
		OwnerUserID:     appdefaults.FirstPartyClientOwnerID,
		ClientID:        settings.OIDCFirstPartyClientID,
		ClientSecret:    hashedSecret,
		HasClientSecret: true,
		RedirectURIs:    []string{redirectURI},
		Scopes:          scopes,
		Status:          domain.AppApproved,
		AccessEpoch:     1,
		Description:     appdefaults.FirstPartyWebPortalDescription,
		CreatedAt:       now,
		UpdatedAt:       now,
	})
	return err
}

func validateRiskControlPrerequisites(input SystemSettings) error {
	if input.RiskMediumThreshold < 0 || input.RiskHighThreshold < 0 || input.RiskCriticalThreshold < 0 || input.RiskAutoBlockThreshold < 0 ||
		input.RiskMediumThreshold > 100 || input.RiskHighThreshold > 100 || input.RiskCriticalThreshold > 100 || input.RiskAutoBlockThreshold > 100 {
		return fmt.Errorf("risk thresholds must be between 0 and 100")
	}
	if !(input.RiskMediumThreshold <= input.RiskHighThreshold &&
		input.RiskHighThreshold <= input.RiskCriticalThreshold &&
		input.RiskCriticalThreshold <= input.RiskAutoBlockThreshold) {
		return fmt.Errorf("risk thresholds must be ordered as medium <= high <= critical <= auto block")
	}
	if input.RiskMaxFailedLogins <= 0 {
		return fmt.Errorf("risk max failed logins must be greater than 0")
	}
	if input.RiskLockoutMinutes <= 0 {
		return fmt.Errorf("risk lockout minutes must be greater than 0")
	}
	if input.RiskScoreWindowDays <= 0 || input.RiskScoreWindowDays > 365 {
		return fmt.Errorf("risk score window days must be between 1 and 365")
	}
	if input.RiskFailedLoginScoreWeight < 0 || input.RiskFailedLoginScoreWeight > 100 {
		return fmt.Errorf("risk failed login score weight must be between 0 and 100")
	}
	if input.RiskFailedLoginScoreCap < 0 || input.RiskFailedLoginScoreCap > 100 {
		return fmt.Errorf("risk failed login score cap must be between 0 and 100")
	}
	for _, item := range parseRiskListSetting(input.RiskTrustedIPs) {
		if net.ParseIP(item) == nil {
			if _, _, err := net.ParseCIDR(item); err != nil {
				return fmt.Errorf("risk trusted IPs must contain only valid IP or CIDR values")
			}
		}
	}

	if strings.TrimSpace(input.SMTPHost) == "" ||
		strings.TrimSpace(input.SMTPPort) == "" ||
		strings.TrimSpace(input.SMTPUsername) == "" ||
		strings.TrimSpace(input.SMTPPassword) == "" ||
		strings.TrimSpace(input.SMTPFrom) == "" {
		return fmt.Errorf("please complete the email delivery configuration before enabling risk control")
	}
	if strings.TrimSpace(input.SMSProvider) == "" || strings.EqualFold(strings.TrimSpace(input.SMSProvider), "disabled") {
		return fmt.Errorf("please complete the sms delivery configuration before enabling risk control")
	}
	if strings.TrimSpace(input.SMSTemplateProvider) == "" || strings.EqualFold(strings.TrimSpace(input.SMSTemplateProvider), "disabled") {
		return fmt.Errorf("please complete the sms template configuration before enabling risk control")
	}

	switch strings.TrimSpace(input.SMSProvider) {
	case "smsbao":
		if strings.TrimSpace(input.SMSAPIBase) == "" || strings.TrimSpace(input.SMSUsername) == "" || strings.TrimSpace(input.SMSPassword) == "" {
			return fmt.Errorf("please complete the sms delivery configuration before enabling risk control")
		}
	case "aliyun":
		if strings.TrimSpace(input.AliyunSMSAccessKeyID) == "" ||
			strings.TrimSpace(input.AliyunSMSAccessKeySecret) == "" ||
			strings.TrimSpace(input.AliyunSMSEndpoint) == "" ||
			strings.TrimSpace(input.AliyunSMSRegionID) == "" ||
			strings.TrimSpace(input.AliyunSMSSignName) == "" ||
			strings.TrimSpace(input.AliyunSMSBindPhoneTemplateCode) == "" {
			return fmt.Errorf("please complete the sms delivery configuration before enabling risk control")
		}
	}
	if strings.TrimSpace(input.SMSBindPhoneTemplate) == "" {
		return fmt.Errorf("please complete the sms template configuration before enabling risk control")
	}
	return nil
}
