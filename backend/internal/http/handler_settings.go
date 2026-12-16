package http

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/captcha"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service"
	"mysso/backend/internal/service/common/appurl"
)

func (s *Server) handlePublicSettings(c *gin.Context) {
	siteName := appdefaults.DefaultSiteName
	siteNameEN := ""
	siteBrowserTitle := ""
	siteBrowserTitleEN := ""
	siteLogoDataURL := ""
	siteFooterText := ""
	siteICPRecordNumber := ""
	sitePublicSecurityRecordNumber := ""
	homePageAnnouncementEnabled := appdefaults.DefaultHomePageAnnouncementEnabled
	homePageAnnouncementContent := appdefaults.DefaultHomePageAnnouncementContent
	userCenterAnnouncementEnabled := appdefaults.DefaultUserCenterAnnouncementEnabled
	userCenterAnnouncementContent := appdefaults.DefaultUserCenterAnnouncementContent
	developerAnnouncementEnabled := appdefaults.DefaultDeveloperAnnouncementEnabled
	developerAnnouncementContent := appdefaults.DefaultDeveloperAnnouncementContent
	frontendBaseURL := strings.TrimSpace(s.cfg.HTTP.FrontendBase)
	firstPartyClientID := strings.TrimSpace(s.cfg.OIDC.FirstPartyClientID)
	firstPartyScope := strings.TrimSpace(s.cfg.OIDC.FirstPartyScope)
	verificationCodeCooldownSeconds := appdefaults.DefaultVerificationCodeCooldownSeconds
	captchaEnabled := appdefaults.DefaultCaptchaEnabled
	passwordLoginEnabled := true
	emailOTPLoginEnabled := true
	magicLinkLoginEnabled := appdefaults.DefaultEnableMagicLinkLogin
	magicLinkTTLMinutes := appdefaults.DefaultMagicLinkTTLMinutes
	passkeyLoginEnabled := true
	totpMFAEnabled := appdefaults.DefaultEnableTOTPMFA
	qrLoginEnabled := false
	appCurrentVersionCode := 1
	appCurrentVersionName := ""
	appDownloadURL := ""
	appForceUpdate := false
	allowedCountries := []string{}
	allowUserRegistration := appdefaults.DefaultAllowUserRegistration
	enablePhoneVerification := true
	includeCountries := containsCSVToken(c.Query("include"), "countries")
	if s.services != nil {
		settings, err := s.services.Settings.GetSystemSettingsReadOnly()
		if err == nil && settings != nil && strings.TrimSpace(settings.SiteName) != "" {
			siteName = settings.SiteName
		}
		if err == nil && settings != nil {
			allowUserRegistration = settings.AllowUserRegistration
			enablePhoneVerification = settings.EnablePhoneVerification
			siteNameEN = strings.TrimSpace(settings.SiteNameEN)
			siteBrowserTitle = strings.TrimSpace(settings.SiteBrowserTitle)
			siteBrowserTitleEN = strings.TrimSpace(settings.SiteBrowserTitleEN)
			siteLogoDataURL = strings.TrimSpace(settings.SiteLogoDataURL)
			siteFooterText = settings.SiteFooterText
			siteICPRecordNumber = strings.TrimSpace(settings.SiteICPRecordNumber)
			sitePublicSecurityRecordNumber = strings.TrimSpace(settings.SitePublicSecurityRecordNumber)
			homePageAnnouncementEnabled = settings.HomePageAnnouncementEnabled
			if homePageAnnouncementEnabled {
				homePageAnnouncementContent = strings.TrimSpace(settings.HomePageAnnouncementContent)
			} else {
				homePageAnnouncementContent = ""
			}
			userCenterAnnouncementEnabled = settings.UserCenterAnnouncementEnabled
			if userCenterAnnouncementEnabled {
				userCenterAnnouncementContent = strings.TrimSpace(settings.UserCenterAnnouncementContent)
			} else {
				userCenterAnnouncementContent = ""
			}
			developerAnnouncementEnabled = settings.DeveloperAnnouncementEnabled
			if developerAnnouncementEnabled {
				developerAnnouncementContent = strings.TrimSpace(settings.DeveloperAnnouncementContent)
			} else {
				developerAnnouncementContent = ""
			}
			frontendBaseURL = strings.TrimSpace(settings.FrontendBaseURL)
			firstPartyClientID = strings.TrimSpace(settings.OIDCFirstPartyClientID)
			firstPartyScope = strings.TrimSpace(settings.OIDCFirstPartyScope)
			verificationCodeCooldownSeconds = settings.SMTPVerificationCodeCooldownSecond
			captchaEnabled = settings.CaptchaEnabled
			passwordLoginEnabled = settings.EnablePasswordLogin
			emailOTPLoginEnabled = settings.EnableEmailOTPLogin
			magicLinkLoginEnabled = settings.EnableMagicLinkLogin
			if settings.MagicLinkTTLMinute > 0 {
				magicLinkTTLMinutes = settings.MagicLinkTTLMinute
			}
			passkeyLoginEnabled = settings.EnablePasskeyLogin
			totpMFAEnabled = settings.EnableTOTPMFA
			qrLoginEnabled = settings.EnableQRLogin
			if qrLoginEnabled {
				appCurrentVersionCode = settings.APPCurrentVersionCode
				appCurrentVersionName = strings.TrimSpace(settings.APPCurrentVersionName)
				appDownloadURL = service.NormalizePublicHTTPURL(settings.APPDownloadURL)
				appForceUpdate = settings.APPForceUpdate
			}
			if includeCountries && len(settings.AllowedCountries) > 0 {
				allowedCountries = append([]string{}, settings.AllowedCountries...)
			}
		}
	}
	payload := gin.H{
		"site_name":                               siteName,
		"site_name_en":                            siteNameEN,
		"site_browser_title":                      siteBrowserTitle,
		"site_browser_title_en":                   siteBrowserTitleEN,
		"allow_user_registration":                 allowUserRegistration,
		"enable_password_login":                   passwordLoginEnabled,
		"enable_email_otp_login":                  emailOTPLoginEnabled,
		"enable_magic_link_login":                 magicLinkLoginEnabled,
		"magic_link_ttl_minutes":                  magicLinkTTLMinutes,
		"enable_passkey_login":                    passkeyLoginEnabled,
		"enable_totp_mfa":                         totpMFAEnabled,
		"enable_phone_verification":               enablePhoneVerification,
		"enable_qr_login":                         qrLoginEnabled,
		"site_logo_data_url":                      siteLogoDataURL,
		"site_footer_text":                        siteFooterText,
		"site_icp_record_number":                  siteICPRecordNumber,
		"site_public_security_record_number":      sitePublicSecurityRecordNumber,
		"frontend_base_url":                       frontendBaseURL,
		"oidc_first_party_client_id":              firstPartyClientID,
		"oidc_first_party_scope":                  firstPartyScope,
		"smtp_verification_code_cooldown_seconds": verificationCodeCooldownSeconds,
		"captcha_enabled":                         captchaEnabled,
		"home_page_announcement_enabled":          homePageAnnouncementEnabled,
		"home_page_announcement_content":          homePageAnnouncementContent,
		"user_center_announcement_enabled":        userCenterAnnouncementEnabled,
		"user_center_announcement_content":        userCenterAnnouncementContent,
		"developer_announcement_enabled":          developerAnnouncementEnabled,
		"developer_announcement_content":          developerAnnouncementContent,
	}
	if s.services != nil && s.services.Settings != nil {
		pwdPolicy := s.services.Settings.GetPasswordPolicy()
		payload["password_min_length"] = pwdPolicy.MinLength
		payload["password_max_length"] = pwdPolicy.MaxLength
		payload["password_require_uppercase"] = pwdPolicy.RequireUppercase
		payload["password_require_lowercase"] = pwdPolicy.RequireLowercase
		payload["password_require_digit"] = pwdPolicy.RequireDigit
		payload["password_require_special"] = pwdPolicy.RequireSpecial
		payload["password_forbid_email_substring"] = pwdPolicy.ForbidEmailSubstring
	}
	if qrLoginEnabled {
		payload["app_current_version_code"] = appCurrentVersionCode
		payload["app_current_version_name"] = appCurrentVersionName
		payload["app_download_url"] = appDownloadURL
		payload["app_force_update"] = appForceUpdate
	}
	if includeCountries {
		payload["allowed_countries"] = allowedCountries
	}
	c.JSON(http.StatusOK, gin.H{
		"data": payload,
	})
}

func containsCSVToken(raw, target string) bool {
	target = strings.ToLower(strings.TrimSpace(target))
	if target == "" || strings.TrimSpace(raw) == "" {
		return false
	}
	for _, part := range strings.Split(raw, ",") {
		if strings.ToLower(strings.TrimSpace(part)) == target {
			return true
		}
	}
	return false
}

func (s *Server) isAutoApproveClientRedirect(clientID, redirectURI string) bool {
	clientID = strings.TrimSpace(clientID)
	redirectURI = strings.TrimSpace(redirectURI)
	if clientID == "" || redirectURI == "" {
		return false
	}
	parsedRedirect, err := url.Parse(redirectURI)
	if err != nil || parsedRedirect.Host == "" {
		return false
	}
	firstPartyClientID := strings.TrimSpace(s.cfg.OIDC.FirstPartyClientID)
	frontendBaseURL := strings.TrimSpace(s.cfg.HTTP.FrontendBase)
	approvedClientIDs := append([]string{}, s.cfg.OIDC.AutoApproveClientIDs...)
	approvedHosts := append([]string{}, s.cfg.OIDC.AutoApproveHosts...)
	if s.services != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil {
			if v := strings.TrimSpace(settings.OIDCFirstPartyClientID); v != "" {
				firstPartyClientID = v
			}
			if v := strings.TrimSpace(settings.FrontendBaseURL); v != "" {
				frontendBaseURL = v
			}
			for _, id := range service.SplitListSetting(settings.OIDCAutoApproveClientIDs) {
				if !containsString(approvedClientIDs, id) {
					approvedClientIDs = append(approvedClientIDs, id)
				}
			}
			for _, host := range service.SplitListSetting(settings.OIDCAutoApproveRedirectHosts) {
				if !containsString(approvedHosts, host) {
					approvedHosts = append(approvedHosts, host)
				}
			}
		}
	}
	if firstPartyClientID != "" && !containsString(approvedClientIDs, firstPartyClientID) {
		approvedClientIDs = append(approvedClientIDs, firstPartyClientID)
	}
	if !containsString(approvedClientIDs, clientID) {
		return false
	}
	if parsedFrontend, err := url.Parse(frontendBaseURL); err == nil && parsedFrontend.Host != "" {
		approvedHosts = append(approvedHosts, parsedFrontend.Host)
	}
	redirectHost := strings.ToLower(strings.TrimSpace(parsedRedirect.Hostname()))
	redirectAuthority := strings.ToLower(strings.TrimSpace(parsedRedirect.Host))
	for _, rawHost := range approvedHosts {
		normalized := strings.ToLower(strings.TrimSpace(rawHost))
		if normalized == "" {
			continue
		}
		if strings.Contains(normalized, "://") {
			if parsed, err := url.Parse(normalized); err == nil && strings.ToLower(strings.TrimSpace(parsed.Host)) == redirectAuthority {
				return true
			}
			continue
		}
		if strings.Contains(normalized, ":") {
			if redirectAuthority == normalized {
				return true
			}
			continue
		}
		if redirectHost == normalized {
			return true
		}
	}
	return false
}

func (s *Server) handleCaptcha(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	rateLimit := s.services.Settings.GetCaptchaRateLimit()
	if !s.allowCaptchaRate(c, "image", rateLimit.ImagePerMinute) {
		return
	}
	var req captchaImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := captchaContext{Flow: req.Flow, Purpose: req.Purpose, Target: req.Target}
	challengeReq, ok := s.buildCaptchaChallengeRequest(c, ctx)
	if !ok {
		writeCaptchaChallengeError(c)
		return
	}
	settings := s.services.Settings.GetCaptchaSettings()
	result, err := s.captchaService.Generate(settings, req.Challenge, req.Sign, challengeReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, captcha.ErrDisabled) {
			status = http.StatusBadRequest
		}
		if errors.Is(err, captcha.ErrInvalidChallenge) || errors.Is(err, captcha.ErrChallengeUsed) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (s *Server) handleCaptchaPrecheck(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	rateLimit := s.services.Settings.GetCaptchaRateLimit()
	if !s.allowCaptchaRate(c, "precheck", rateLimit.PrecheckPerMinute) {
		return
	}
	var req captchaPrecheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	settings := s.services.Settings.GetCaptchaSettings()
	if !settings.Enabled {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"required": false}})
		return
	}
	ctx := captchaContext{Flow: req.Flow, Purpose: req.Purpose, Target: req.Target}
	challengeReq, ok := s.buildCaptchaChallengeRequest(c, ctx)
	if !ok {
		writeCaptchaChallengeError(c)
		return
	}
	if !s.allowCaptchaRate(c, "precheck-target:"+challengeReq.Flow+":"+challengeReq.Purpose+":"+challengeReq.Target, rateLimit.TargetPerMinute) {
		return
	}
	result, err := s.captchaService.CreateChallenge(challengeReq, 2*time.Minute)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"required":   true,
		"challenge":  result.Challenge,
		"sign":       result.Sign,
		"expires_at": result.ExpiresAt,
	}})
}

func (s *Server) handlePublicScopes(c *gin.Context) {
	if s.services == nil {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{
			{"key": "openid", "display_name": "基础登录", "description": "确认用户身份并建立 OIDC 登录会话。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "profile", "display_name": "公开资料", "description": "允许读取昵称、头像等公开资料。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "email", "display_name": "邮箱资料", "description": "允许读取账号邮箱地址。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "phone", "display_name": "手机号资料", "description": "允许读取账号绑定手机号。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "country", "display_name": "国家/地区资料", "description": "允许读取账号注册的国家/地区。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "role", "display_name": "账号角色信息", "description": "允许读取账号当前角色标识，例如 user、developer、admin。", "enabled": true, "developer_selectable": true, "system": true},
			{"key": "gateway.read", "display_name": "网关受保护资源读取", "description": "允许访问系统里受 scope 保护的网关或 API 资源。", "enabled": true, "developer_selectable": true, "system": true},
		}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": s.services.Apps.ListEnabledScopes()})
}

func (s *Server) handleGetSystemSettings(c *gin.Context) {
	settings, err := s.services.Settings.GetSystemSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	settings.OIDCFirstPartyClientSecret = ""
	settings.SMTPPassword = ""
	settings.SMSPassword = ""
	settings.AliyunSMSAccessKeySecret = ""
	settings.RedisPassword = ""
	c.JSON(http.StatusOK, gin.H{"data": settings})
}

func (s *Server) handleUpdateSystemSettings(c *gin.Context) {
	var req updateSystemSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	currentSettings, err := s.services.Settings.GetSystemSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	enablePasswordLogin := currentSettings.EnablePasswordLogin
	if req.EnablePasswordLogin != nil {
		enablePasswordLogin = *req.EnablePasswordLogin
	}
	passwordMinLength := currentSettings.PasswordMinLength
	if req.PasswordMinLength != nil {
		passwordMinLength = *req.PasswordMinLength
	}
	passwordMaxLength := currentSettings.PasswordMaxLength
	if req.PasswordMaxLength != nil {
		passwordMaxLength = *req.PasswordMaxLength
	}
	passwordRequireUppercase := currentSettings.PasswordRequireUppercase
	if req.PasswordRequireUppercase != nil {
		passwordRequireUppercase = *req.PasswordRequireUppercase
	}
	passwordRequireLowercase := currentSettings.PasswordRequireLowercase
	if req.PasswordRequireLowercase != nil {
		passwordRequireLowercase = *req.PasswordRequireLowercase
	}
	passwordRequireDigit := currentSettings.PasswordRequireDigit
	if req.PasswordRequireDigit != nil {
		passwordRequireDigit = *req.PasswordRequireDigit
	}
	passwordRequireSpecial := currentSettings.PasswordRequireSpecial
	if req.PasswordRequireSpecial != nil {
		passwordRequireSpecial = *req.PasswordRequireSpecial
	}
	passwordForbidEmailSubstring := currentSettings.PasswordForbidEmailSubstring
	if req.PasswordForbidEmailSubstring != nil {
		passwordForbidEmailSubstring = *req.PasswordForbidEmailSubstring
	}
	passwordHistoryCount := currentSettings.PasswordHistoryCount
	if req.PasswordHistoryCount != nil {
		passwordHistoryCount = *req.PasswordHistoryCount
	}
	passwordMaxAgeDays := currentSettings.PasswordMaxAgeDays
	if req.PasswordMaxAgeDays != nil {
		passwordMaxAgeDays = *req.PasswordMaxAgeDays
	}
	sessionAbsoluteTTLHours := currentSettings.SessionAbsoluteTTLHours
	if req.SessionAbsoluteTTLHours != nil {
		sessionAbsoluteTTLHours = *req.SessionAbsoluteTTLHours
	}
	sessionIdleTimeoutMinutes := currentSettings.SessionIdleTimeoutMinutes
	if req.SessionIdleTimeoutMinutes != nil {
		sessionIdleTimeoutMinutes = *req.SessionIdleTimeoutMinutes
	}
	sessionMaxConcurrentPerUser := currentSettings.SessionMaxConcurrentPerUser
	if req.SessionMaxConcurrentPerUser != nil {
		sessionMaxConcurrentPerUser = *req.SessionMaxConcurrentPerUser
	}
	loginIPAllowlist := currentSettings.LoginIPAllowlist
	if req.LoginIPAllowlist != nil {
		loginIPAllowlist = *req.LoginIPAllowlist
	}
	loginTimeWindowEnabled := currentSettings.LoginTimeWindowEnabled
	if req.LoginTimeWindowEnabled != nil {
		loginTimeWindowEnabled = *req.LoginTimeWindowEnabled
	}
	loginTimeWindowStart := currentSettings.LoginTimeWindowStart
	if req.LoginTimeWindowStart != nil {
		loginTimeWindowStart = *req.LoginTimeWindowStart
	}
	loginTimeWindowEnd := currentSettings.LoginTimeWindowEnd
	if req.LoginTimeWindowEnd != nil {
		loginTimeWindowEnd = *req.LoginTimeWindowEnd
	}
	loginTimeWindowDays := currentSettings.LoginTimeWindowDays
	if req.LoginTimeWindowDays != nil {
		loginTimeWindowDays = *req.LoginTimeWindowDays
	}
	loginTimeWindowTimezone := currentSettings.LoginTimeWindowTimezone
	if req.LoginTimeWindowTimezone != nil {
		loginTimeWindowTimezone = *req.LoginTimeWindowTimezone
	}
	enableEmailOTPLogin := currentSettings.EnableEmailOTPLogin
	if req.EnableEmailOTPLogin != nil {
		enableEmailOTPLogin = *req.EnableEmailOTPLogin
	}
	enableMagicLinkLogin := currentSettings.EnableMagicLinkLogin
	if req.EnableMagicLinkLogin != nil {
		enableMagicLinkLogin = *req.EnableMagicLinkLogin
	}
	magicLinkTTLMinute := currentSettings.MagicLinkTTLMinute
	if req.MagicLinkTTLMinute != nil {
		magicLinkTTLMinute = *req.MagicLinkTTLMinute
	}
	enablePasskeyLogin := currentSettings.EnablePasskeyLogin
	if req.EnablePasskeyLogin != nil {
		enablePasskeyLogin = *req.EnablePasskeyLogin
	}
	enableTOTPMFA := currentSettings.EnableTOTPMFA
	if req.EnableTOTPMFA != nil {
		enableTOTPMFA = *req.EnableTOTPMFA
	}
	logAutoCleanupEnabled := currentSettings.LogAutoCleanupEnabled
	if req.LogAutoCleanupEnabled != nil {
		logAutoCleanupEnabled = *req.LogAutoCleanupEnabled
	}
	orgBlockedEmailDomains := currentSettings.OrgBlockedEmailDomains
	if req.OrgBlockedEmailDomains != nil {
		orgBlockedEmailDomains = append([]string{}, (*req.OrgBlockedEmailDomains)...)
	}
	allowedCountries := currentSettings.AllowedCountries
	if req.AllowedCountries != nil {
		allowedCountries = append([]string{}, (*req.AllowedCountries)...)
	}
	userNotificationEnabled := currentSettings.UserNotificationEnabled
	if req.UserNotificationEnabled != nil {
		userNotificationEnabled = *req.UserNotificationEnabled
	}
	userNotificationEnabledTypes := currentSettings.UserNotificationEnabledTypes
	if req.UserNotificationEnabledTypes != nil {
		userNotificationEnabledTypes = append([]string{}, (*req.UserNotificationEnabledTypes)...)
	}
	redisEnabled := currentSettings.RedisEnabled
	if req.RedisEnabled != nil {
		redisEnabled = *req.RedisEnabled
	}
	redisAddr := currentSettings.RedisAddr
	if req.RedisAddr != nil {
		redisAddr = *req.RedisAddr
	}
	redisUsername := currentSettings.RedisUsername
	if req.RedisUsername != nil {
		redisUsername = *req.RedisUsername
	}
	redisDB := currentSettings.RedisDB
	if req.RedisDB != nil {
		redisDB = *req.RedisDB
	}
	redisTLSEnabled := currentSettings.RedisTLSEnabled
	if req.RedisTLSEnabled != nil {
		redisTLSEnabled = *req.RedisTLSEnabled
	}
	redisKeyPrefix := currentSettings.RedisKeyPrefix
	if req.RedisKeyPrefix != nil {
		redisKeyPrefix = *req.RedisKeyPrefix
	}
	actor := s.currentPlatformActor(c)
	if err := s.services.Settings.UpdateSystemSettingsWithPrivilege(service.SystemSettings{
		AllowUserRegistration:                req.AllowUserRegistration,
		EnablePasswordLogin:                  enablePasswordLogin,
		PasswordMinLength:                    passwordMinLength,
		PasswordMaxLength:                    passwordMaxLength,
		PasswordRequireUppercase:             passwordRequireUppercase,
		PasswordRequireLowercase:             passwordRequireLowercase,
		PasswordRequireDigit:                 passwordRequireDigit,
		PasswordRequireSpecial:               passwordRequireSpecial,
		PasswordForbidEmailSubstring:         passwordForbidEmailSubstring,
		PasswordHistoryCount:                 passwordHistoryCount,
		PasswordMaxAgeDays:                   passwordMaxAgeDays,
		SessionAbsoluteTTLHours:              sessionAbsoluteTTLHours,
		SessionIdleTimeoutMinutes:            sessionIdleTimeoutMinutes,
		SessionMaxConcurrentPerUser:          sessionMaxConcurrentPerUser,
		LoginIPAllowlist:                     loginIPAllowlist,
		LoginTimeWindowEnabled:               loginTimeWindowEnabled,
		LoginTimeWindowStart:                 loginTimeWindowStart,
		LoginTimeWindowEnd:                   loginTimeWindowEnd,
		LoginTimeWindowDays:                  loginTimeWindowDays,
		LoginTimeWindowTimezone:              loginTimeWindowTimezone,
		EnableEmailOTPLogin:                  enableEmailOTPLogin,
		EnableMagicLinkLogin:                 enableMagicLinkLogin,
		MagicLinkTTLMinute:                   magicLinkTTLMinute,
		EnablePasskeyLogin:                   enablePasskeyLogin,
		EnableTOTPMFA:                        enableTOTPMFA,
		EnablePhoneVerification:              req.EnablePhoneVerification,
		OrgBlockedEmailDomains:               orgBlockedEmailDomains,
		EnableQRLogin:                        req.EnableQRLogin,
		APPCurrentVersionCode:                req.APPCurrentVersionCode,
		APPCurrentVersionName:                req.APPCurrentVersionName,
		APPDownloadURL:                       req.APPDownloadURL,
		APPForceUpdate:                       req.APPForceUpdate,
		SiteName:                             req.SiteName,
		SiteNameEN:                           req.SiteNameEN,
		SiteBrowserTitle:                     req.SiteBrowserTitle,
		SiteBrowserTitleEN:                   req.SiteBrowserTitleEN,
		SiteLogoDataURL:                      req.SiteLogoDataURL,
		SiteFooterText:                       req.SiteFooterText,
		SiteICPRecordNumber:                  req.SiteICPRecordNumber,
		SitePublicSecurityRecordNumber:       req.SitePublicSecurityRecordNumber,
		HomePageAnnouncementEnabled:          req.HomePageAnnouncementEnabled,
		HomePageAnnouncementContent:          req.HomePageAnnouncementContent,
		UserCenterAnnouncementEnabled:        req.UserCenterAnnouncementEnabled,
		UserCenterAnnouncementContent:        req.UserCenterAnnouncementContent,
		DeveloperAnnouncementEnabled:         req.DeveloperAnnouncementEnabled,
		DeveloperAnnouncementContent:         req.DeveloperAnnouncementContent,
		PublicBaseURL:                        req.PublicBaseURL,
		FrontendBaseURL:                      req.FrontendBaseURL,
		OIDCFirstPartyClientID:               req.OIDCFirstPartyClientID,
		OIDCFirstPartyClientSecret:           req.OIDCFirstPartyClientSecret,
		OIDCFirstPartyScope:                  req.OIDCFirstPartyScope,
		OIDCAutoApproveClientIDs:             req.OIDCAutoApproveClientIDs,
		OIDCAutoApproveRedirectHosts:         req.OIDCAutoApproveRedirectHosts,
		AllowedCountries:                     allowedCountries,
		SMTPHost:                             req.SMTPHost,
		SMTPPort:                             req.SMTPPort,
		SMTPUsername:                         req.SMTPUsername,
		SMTPPassword:                         req.SMTPPassword,
		SMTPFrom:                             req.SMTPFrom,
		SMTPForceSSL:                         req.SMTPForceSSL,
		SMTPVerificationCodeTTLMinute:        req.SMTPVerificationCodeTTLMinute,
		SMTPVerificationCodeCooldownSecond:   req.SMTPVerificationCodeCooldownSecond,
		EmailVerificationCodeDailyLimit:      req.EmailVerificationCodeDailyLimit,
		SMSVerificationCodeDailyLimit:        req.SMSVerificationCodeDailyLimit,
		CaptchaEnabled:                       req.CaptchaEnabled,
		CaptchaMode:                          req.CaptchaMode,
		CaptchaComplexOfNoiseText:            req.CaptchaComplexOfNoiseText,
		CaptchaComplexOfNoiseDot:             req.CaptchaComplexOfNoiseDot,
		CaptchaIsShowHollowLine:              req.CaptchaIsShowHollowLine,
		CaptchaIsShowNoiseDot:                req.CaptchaIsShowNoiseDot,
		CaptchaIsShowNoiseText:               req.CaptchaIsShowNoiseText,
		CaptchaIsShowSlimeLine:               req.CaptchaIsShowSlimeLine,
		CaptchaIsShowSineLine:                req.CaptchaIsShowSineLine,
		CaptchaLength:                        req.CaptchaLength,
		CaptchaTTLSeconds:                    req.CaptchaTTLSeconds,
		CaptchaImageRateLimitPerMinute:       req.CaptchaImageRateLimitPerMinute,
		CaptchaPrecheckRateLimitPerMinute:    req.CaptchaPrecheckRateLimitPerMinute,
		CaptchaTargetRateLimitPerMinute:      req.CaptchaTargetRateLimitPerMinute,
		LoginCodeSubjectTemplate:             req.LoginCodeSubjectTemplate,
		LoginCodeBodyTemplate:                req.LoginCodeBodyTemplate,
		LoginCodeSubjectTemplateEN:           req.LoginCodeSubjectTemplateEN,
		LoginCodeBodyTemplateEN:              req.LoginCodeBodyTemplateEN,
		RegisterCodeSubjectTemplate:          req.RegisterCodeSubjectTemplate,
		RegisterCodeBodyTemplate:             req.RegisterCodeBodyTemplate,
		RegisterCodeSubjectTemplateEN:        req.RegisterCodeSubjectTemplateEN,
		RegisterCodeBodyTemplateEN:           req.RegisterCodeBodyTemplateEN,
		ResetPasswordCodeSubjectTemplate:     req.ResetPasswordCodeSubjectTemplate,
		ResetPasswordCodeBodyTemplate:        req.ResetPasswordCodeBodyTemplate,
		ResetPasswordCodeSubjectTemplateEN:   req.ResetPasswordCodeSubjectTemplateEN,
		ResetPasswordCodeBodyTemplateEN:      req.ResetPasswordCodeBodyTemplateEN,
		DeleteAccountCodeSubjectTemplate:     req.DeleteAccountCodeSubjectTemplate,
		DeleteAccountCodeBodyTemplate:        req.DeleteAccountCodeBodyTemplate,
		DeleteAccountCodeSubjectTemplateEN:   req.DeleteAccountCodeSubjectTemplateEN,
		DeleteAccountCodeBodyTemplateEN:      req.DeleteAccountCodeBodyTemplateEN,
		ChangeEmailCodeSubjectTemplate:       req.ChangeEmailCodeSubjectTemplate,
		ChangeEmailCodeBodyTemplate:          req.ChangeEmailCodeBodyTemplate,
		ChangeEmailCodeSubjectTemplateEN:     req.ChangeEmailCodeSubjectTemplateEN,
		ChangeEmailCodeBodyTemplateEN:        req.ChangeEmailCodeBodyTemplateEN,
		MagicLinkSubjectTemplate:             req.MagicLinkSubjectTemplate,
		MagicLinkBodyTemplate:                req.MagicLinkBodyTemplate,
		MagicLinkSubjectTemplateEN:           req.MagicLinkSubjectTemplateEN,
		MagicLinkBodyTemplateEN:              req.MagicLinkBodyTemplateEN,
		SMSProvider:                          req.SMSProvider,
		SMSTemplateProvider:                  req.SMSTemplateProvider,
		SMSAPIBase:                           req.SMSAPIBase,
		SMSUsername:                          req.SMSUsername,
		SMSPassword:                          req.SMSPassword,
		SMSSignature:                         req.SMSSignature,
		SMSLoginTemplate:                     req.SMSLoginTemplate,
		SMSRegisterTemplate:                  req.SMSRegisterTemplate,
		SMSResetPasswordTemplate:             req.SMSResetPasswordTemplate,
		SMSBindPhoneTemplate:                 req.SMSBindPhoneTemplate,
		SMSDeleteAccountTemplate:             req.SMSDeleteAccountTemplate,
		AliyunSMSAccessKeyID:                 req.AliyunSMSAccessKeyID,
		AliyunSMSAccessKeySecret:             req.AliyunSMSAccessKeySecret,
		AliyunSMSEndpoint:                    req.AliyunSMSEndpoint,
		AliyunSMSRegionID:                    req.AliyunSMSRegionID,
		AliyunSMSSignName:                    req.AliyunSMSSignName,
		AliyunSMSLoginTemplateCode:           req.AliyunSMSLoginTemplateCode,
		AliyunSMSRegisterTemplateCode:        req.AliyunSMSRegisterTemplateCode,
		AliyunSMSResetTemplateCode:           req.AliyunSMSResetTemplateCode,
		AliyunSMSBindPhoneTemplateCode:       req.AliyunSMSBindPhoneTemplateCode,
		AliyunSMSDeleteTemplateCode:          req.AliyunSMSDeleteTemplateCode,
		RiskControlEnabled:                   req.RiskControlEnabled,
		RiskMediumThreshold:                  req.RiskMediumThreshold,
		RiskHighThreshold:                    req.RiskHighThreshold,
		RiskCriticalThreshold:                req.RiskCriticalThreshold,
		RiskAutoBlockThreshold:               req.RiskAutoBlockThreshold,
		RiskMaxFailedLogins:                  req.RiskMaxFailedLogins,
		RiskLockoutMinutes:                   req.RiskLockoutMinutes,
		RiskEnableGeoCheck:                   req.RiskEnableGeoCheck,
		RiskEnableDeviceCheck:                req.RiskEnableDeviceCheck,
		RiskEnableBehaviorCheck:              req.RiskEnableBehaviorCheck,
		RiskEnableIPBlacklist:                req.RiskEnableIPBlacklist,
		RiskEnableMitigation:                 req.RiskEnableMitigation,
		RiskAllowBlockStepUp:                 req.RiskAllowBlockStepUp,
		RiskTrustedDeviceDays:                req.RiskTrustedDeviceDays,
		RiskMitigationHours:                  req.RiskMitigationHours,
		RiskTrustedIPs:                       req.RiskTrustedIPs,
		RiskHighRiskCountries:                req.RiskHighRiskCountries,
		DeveloperManagedUsersSearchWindowSec: req.DeveloperManagedUsersSearchWindowSec,
		DeveloperManagedUsersSearchLimit:     req.DeveloperManagedUsersSearchLimit,
		LogAutoCleanupEnabled:                logAutoCleanupEnabled,
		LogAuditRetentionDays:                req.LogAuditRetentionDays,
		LogOrgAuditRetentionDays:             req.LogOrgAuditRetentionDays,
		LogRiskRetentionDays:                 req.LogRiskRetentionDays,
		LogSendRetentionDays:                 req.LogSendRetentionDays,
		LogRevokedConsentRetentionDays:       req.LogRevokedConsentRetentionDays,
		LogUserNotificationRetentionDays:     req.LogUserNotificationRetentionDays,
		UserNotificationEnabled:              userNotificationEnabled,
		UserNotificationEnabledTypes:         userNotificationEnabledTypes,
		RedisEnabled:                         redisEnabled,
		RedisAddr:                            redisAddr,
		RedisUsername:                        redisUsername,
		RedisPassword:                        req.RedisPassword,
		RedisClearPassword:                   req.RedisClearPassword,
		RedisDB:                              redisDB,
		RedisTLSEnabled:                      redisTLSEnabled,
		RedisKeyPrefix:                       redisKeyPrefix,
	}, actor.IsOwnerOrSuper); err != nil {
		if errors.Is(err, appurl.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "super administrator privilege required to modify core infrastructure settings"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (s *Server) handleSendTestEmail(c *gin.Context) {
	if !s.allowRateLimited(c, "admin_test_email:"+c.ClientIP(), 10, time.Minute) {
		return
	}
	admin := c.MustGet("user").(domain.User)
	var req testEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Settings.SendTestEmail(admin.ID, req.Email); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true})
}

func (s *Server) handleSendTestSMS(c *gin.Context) {
	if !s.allowRateLimited(c, "admin_test_sms:"+c.ClientIP(), 10, time.Minute) {
		return
	}
	admin := c.MustGet("user").(domain.User)
	var req testSMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Settings.SendTestSMS(admin.ID, req.Provider, req.Phone, req.Content); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true})
}

func (s *Server) handleUploadSiteLogo(c *gin.Context) {
	url, err := s.storeUploadedImage(c, "file", "site-logos", "site-logo")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing logo file"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: url}})
}

func (s *Server) handleTestRedis(c *gin.Context) {
	if !s.currentPlatformActor(c).IsOwnerOrSuper {
		c.JSON(http.StatusForbidden, gin.H{"error": "super administrator privilege required to test Redis configuration"})
		return
	}
	if !s.allowRateLimited(c, "admin_test_redis:"+c.ClientIP(), 15, time.Minute) {
		return
	}
	var req testRedisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	latencyMs, err := s.services.Settings.TestRedisConnection(service.TestRedisInput{
		Addr:          req.Addr,
		Username:      req.Username,
		Password:      req.Password,
		ClearPassword: req.ClearPassword,
		DB:            req.DB,
		TLSEnabled:    req.TLSEnabled,
		KeyPrefix:     req.KeyPrefix,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":         true,
		"latency_ms": latencyMs,
	})
}
