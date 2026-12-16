package http

import (
	"errors"
	"github.com/gin-gonic/gin"
	"mysso/backend/internal/service"
	"net/http"
	"net/url"
	"strings"
)

func writeLoginFlowResponse(c *gin.Context, s *Server, result service.PasswordLoginResult) {
	writeLoginFlowPayload(c, s, result, http.StatusOK)
}

func attachExtraLoginFlowMeta(payload gin.H, result service.PasswordLoginResult) {
	if len(result.RecoveryCodes) > 0 {
		payload["recovery_codes"] = result.RecoveryCodes
	}
	if strings.TrimSpace(result.OIDCQuery) != "" {
		payload["oidc_query"] = result.OIDCQuery
	}
	if result.TargetOrg != nil {
		payload["org_id"] = result.TargetOrg.ID
		payload["org_slug"] = result.TargetOrg.Slug
		payload["entry_path"] = "/org/" + result.TargetOrg.ID + "/overview"
	}
}

func buildLoginFlowPayload(result service.PasswordLoginResult) (gin.H, bool) {
	if result.RequiresMFA {
		payload := gin.H{
			"requires_mfa":    true,
			"challenge_token": result.ChallengeToken,
			"mfa_method":      result.MFAMethod,
			"masked_target":   result.MaskedTarget,
		}
		addRiskPayload(payload, result)
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	if result.RequiresDeletionConfirmation {
		payload := gin.H{
			"requires_deletion_confirmation": true,
			"deletion_challenge_token":       result.DeletionChallengeToken,
			"deletion_scheduled_at":          result.DeletionScheduledAt,
		}
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	if result.RequiresPhoneBinding {
		payload := gin.H{
			"requires_phone_binding":        true,
			"phone_binding_challenge_token": result.PhoneBindingChallengeToken,
			"phone_binding_reason":          result.PhoneBindingReason,
		}
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	if result.RequiresStepUpVerification {
		payload := gin.H{
			"requires_step_up_verification": true,
			"step_up_challenge_token":       result.StepUpChallengeToken,
			"step_up_mode":                  result.StepUpMode,
			"masked_email_target":           result.MaskedEmailTarget,
			"masked_phone_target":           result.MaskedPhoneTarget,
		}
		addRiskPayload(payload, result)
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	if result.RequiresPasswordChange {
		payload := gin.H{
			"requires_password_change":       true,
			"password_change_challenge_token": result.PasswordChangeChallengeToken,
			"password_change_reason":         result.PasswordChangeReason,
			"password_age_days":              result.PasswordAgeDays,
			"password_max_age_days":          result.PasswordMaxAgeDays,
		}
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	if result.RequiresMFAEnrollmentSetup {
		payload := gin.H{
			"requires_mfa_enrollment_setup":  true,
			"mfa_enrollment_challenge_token": result.MFAEnrollmentChallengeToken,
			"available_mfa_methods":          result.AvailableMFAMethods,
		}
		attachExtraLoginFlowMeta(payload, result)
		return payload, false
	}
	payload := gin.H{
		"user": buildUserResponse(
			result.User,
			strings.TrimSpace(result.User.AvatarURL),
			result.User.AnnouncementEnabled,
			strings.TrimSpace(result.User.AnnouncementContent),
		),
	}
	addRiskPayload(payload, result)
	attachExtraLoginFlowMeta(payload, result)
	return payload, true
}

func writeLoginFlowPayload(c *gin.Context, s *Server, result service.PasswordLoginResult, status int) {
	payload, hasSession := buildLoginFlowPayload(result)
	if !hasSession {
		c.JSON(status, payload)
		return
	}
	s.setSessionCookie(c, result.Session.Token, result.Session.ExpiresAt)
	c.JSON(status, payload)
}

func addRiskPayload(payload gin.H, result service.PasswordLoginResult) {
	if result.RiskMessage != "" {
		payload["risk_message"] = result.RiskMessage
	}
}

func deviceBindingInput(keyID, publicKey string) service.DeviceBindingInput {
	return service.DeviceBindingInput{
		KeyID:     strings.TrimSpace(keyID),
		PublicKey: strings.TrimSpace(publicKey),
	}
}

func (s *Server) handleLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsPasswordLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "password login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	clientRisk := clientRiskWithServerDevice(c, deviceID)
	riskOptions := service.PasswordLoginRiskOptions{}
	hasCaptchaProof := req.Captcha != "" || req.CaptchaTicket != "" || req.CaptchaChallenge != "" || req.CaptchaSign != ""
	mfaCaptchaSatisfied := false
	if hasCaptchaProof {
		settings := s.services.Settings.GetCaptchaSettings()
		if settings.Enabled {
			riskChallengeReq, riskOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_risk",
				Purpose: "risk_login",
				Target:  req.Email,
			})
			if riskOK && s.captchaService.Verify(req.CaptchaTicket, req.Captcha, req.CaptchaChallenge, req.CaptchaSign, riskChallengeReq) {
				riskOptions.CaptchaSatisfied = true
			}
			mfaChallengeReq, mfaOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_mfa",
				Purpose: "mfa_login",
				Target:  req.Email,
			})
			mfaCaptchaSatisfied = mfaOK && s.captchaService.Verify(req.CaptchaTicket, req.Captcha, req.CaptchaChallenge, req.CaptchaSign, mfaChallengeReq)
		}
	}
	result, err := s.services.Auth.StartPasswordLoginWithRisk(req.Email, req.Password, c.ClientIP(), deviceID, func() error {
		settings := s.services.Settings.GetCaptchaSettings()
		if !settings.Enabled {
			return nil
		}
		if !mfaCaptchaSatisfied {
			return service.ErrCaptchaRequired
		}
		return nil
	}, clientRisk, riskOptions, deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if errors.Is(err, service.ErrCaptchaRequired) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":            "captcha is invalid or expired",
				"captcha_required": true,
				"captcha_flow":     "password_login_mfa",
				"captcha_purpose":  "mfa_login",
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "access_denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handlePreparePasskeyLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	result, err := s.services.Passkey.PrepareLogin()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleCompletePasskeyLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req passkeyVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Passkey.CompleteLoginWithRisk(req.ChallengeToken, req.Credential, c.ClientIP(), deviceID, c.Request.UserAgent(), clientRiskWithServerDevice(c, deviceID), deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleOTPLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsEmailOTPLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "email otp login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req otpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.LoginWithOTPWithRisk(req.Email, req.OTP, c.ClientIP(), deviceID, clientRiskWithServerDevice(c, deviceID), deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleSMSLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req smsLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.LoginWithPhoneOTPWithRisk(req.Phone, req.OTP, c.ClientIP(), deviceID, clientRiskWithServerDevice(c, deviceID), deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handlePasswordChangeChallengeInfo(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req struct {
		ChallengeToken string `json:"challenge_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token := strings.TrimSpace(req.ChallengeToken)
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "challenge token is required"})
		return
	}
	info, err := s.services.Auth.GetPasswordChangeChallengeInfo(token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

func (s *Server) handleCompletePasswordChangeChallenge(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req struct {
		ChallengeToken  string `json:"challenge_token"`
		NewPassword     string `json:"new_password"`
		DeviceKeyID     string `json:"device_key_id"`
		DevicePublicKey string `json:"device_public_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.CompletePasswordChangeChallenge(
		req.ChallengeToken,
		req.NewPassword,
		c.ClientIP(),
		deviceID,
		deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey),
	)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleLogout(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if s.rejectCrossSiteUnsafeRequest(c) {
		return
	}
	sessionToken := s.extractSessionToken(c)
	if sessionToken != "" {
		_ = s.services.Auth.Logout(sessionToken)
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"logged_out": true})
}

func (s *Server) handleBrowserLogout(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if s.rejectCrossSiteUnsafeRequest(c) {
		return
	}
	returnTo := strings.TrimSpace(c.Query("return_to"))
	if returnTo != "" && s.isAllowedLegacyLogoutReturnTo(returnTo) {
		result, err := s.services.OAuth.Logout(s.extractSessionToken(c), "", "", "", "")
		if err == nil {
			result.PostLogoutRedirectURI = returnTo
			s.clearSessionCookie(c)
			c.Redirect(http.StatusFound, s.buildLogoutBridgeURL(result))
			return
		}
	}
	s.handleOIDCLogout(c)
}

func (s *Server) isAllowedLegacyLogoutReturnTo(target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") && !strings.Contains(target, "\\") && !strings.ContainsAny(target, "\r\n\x00") {
		return true
	}
	parsedTarget, err := url.Parse(target)
	if err != nil {
		return false
	}
	allowedOrigins := []string{strings.TrimRight(s.cfg.HTTP.PublicBase, "/")}
	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil && strings.TrimSpace(settings.FrontendBaseURL) != "" {
			allowedOrigins = append(allowedOrigins, strings.TrimRight(strings.TrimSpace(settings.FrontendBaseURL), "/"))
		}
	}
	for _, origin := range allowedOrigins {
		parsedOrigin, err := url.Parse(origin)
		if err == nil && strings.EqualFold(parsedOrigin.Scheme, parsedTarget.Scheme) && strings.EqualFold(parsedOrigin.Host, parsedTarget.Host) {
			return true
		}
	}
	return false
}

func (s *Server) handleOrgLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsPasswordLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "password login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req struct {
		Mode             string `json:"mode"`
		OrgSlug          string `json:"org_slug"`
		Email            string `json:"email"`
		Password         string `json:"password"`
		DeviceKeyID      string `json:"device_key_id"`
		DevicePublicKey  string `json:"device_public_key"`
		Captcha          string `json:"captcha"`
		CaptchaTicket    string `json:"captcha_ticket"`
		CaptchaChallenge string `json:"captcha_challenge"`
		CaptchaSign      string `json:"captcha_sign"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	clientRisk := clientRiskWithServerDevice(c, deviceID)
	riskOptions := service.PasswordLoginRiskOptions{}
	hasCaptchaProof := req.Captcha != "" || req.CaptchaTicket != "" || req.CaptchaChallenge != "" || req.CaptchaSign != ""
	mfaCaptchaSatisfied := false
	if hasCaptchaProof {
		settings := s.services.Settings.GetCaptchaSettings()
		if settings.Enabled {
			riskChallengeReq, riskOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_risk",
				Purpose: "risk_login",
				Target:  req.Email,
			})
			if riskOK && s.captchaService.Verify(req.CaptchaTicket, req.Captcha, req.CaptchaChallenge, req.CaptchaSign, riskChallengeReq) {
				riskOptions.CaptchaSatisfied = true
			}
			mfaChallengeReq, mfaOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_mfa",
				Purpose: "mfa_login",
				Target:  req.Email,
			})
			mfaCaptchaSatisfied = mfaOK && s.captchaService.Verify(req.CaptchaTicket, req.Captcha, req.CaptchaChallenge, req.CaptchaSign, mfaChallengeReq)
		}
	}
	result, orgItem, err := s.services.Auth.OrgPasswordLoginWithRisk(
		req.Mode,
		req.OrgSlug,
		req.Email,
		req.Password,
		c.ClientIP(),
		deviceID,
		func() error {
			settings := s.services.Settings.GetCaptchaSettings()
			if !settings.Enabled {
				return nil
			}
			if !mfaCaptchaSatisfied {
				return service.ErrCaptchaRequired
			}
			return nil
		},
		clientRisk,
		riskOptions,
		deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey),
	)
	if err != nil {
		if errors.Is(err, service.ErrCaptchaRequired) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":            "captcha is invalid or expired",
				"captcha_required": true,
				"captcha_flow":     "password_login_mfa",
				"captcha_purpose":  "mfa_login",
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "access_denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	payload, hasSession := buildLoginFlowPayload(result)
	payload["org_id"] = orgItem.ID
	payload["org_slug"] = orgItem.Slug
	payload["entry_path"] = "/org/" + orgItem.ID + "/overview"
	if !hasSession {
		c.JSON(http.StatusOK, payload)
		return
	}
	s.setSessionCookie(c, result.Session.Token, result.Session.ExpiresAt)
	c.JSON(http.StatusOK, payload)
}

func (s *Server) handleSendMagicLink(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsMagicLinkLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "magic link login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req sendMagicLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	targetEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "magic_link",
		Purpose: "magic_link",
		Target:  targetEmail,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	sendResult, err := s.services.Auth.SendMagicLink(service.SendMagicLinkInput{
		Email:     targetEmail,
		Locale:    req.Locale,
		OIDCQuery: req.OIDCQuery,
		OrgMode:   req.OrgMode,
		OrgSlug:   req.OrgSlug,
		IP:        c.ClientIP(),
		DeviceID:  deviceID,
		UserAgent: c.GetHeader("User-Agent"),
	})
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    sendResult.CooldownSeconds,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"sent":             true,
		"cooldown_seconds": sendResult.CooldownSeconds,
		"poll_token":       sendResult.PollToken,
		"verify_code":      sendResult.VerifyCode,
		"expires_at":       sendResult.ExpiresAt,
	})
}

func (s *Server) handleInspectMagicLink(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsMagicLinkLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "magic link login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req magicLinkTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	info, err := s.services.Auth.InspectMagicLink(req.Token, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

func (s *Server) handleApproveMagicLink(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsMagicLinkLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "magic link login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req magicLinkTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Auth.ApproveMagicLink(req.Token, c.ClientIP(), deviceID); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"approved": true})
}

func (s *Server) handleRejectMagicLink(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsMagicLinkLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "magic link login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req magicLinkTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Auth.RejectMagicLink(req.Token, c.ClientIP(), deviceID); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rejected": true})
}

func (s *Server) handlePollMagicLink(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Settings.IsMagicLinkLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "magic link login is disabled"})
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req pollMagicLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pollRes, err := s.services.Auth.PollMagicLinkWithRisk(
		req.PollToken,
		c.ClientIP(),
		deviceID,
		clientRiskWithServerDevice(c, deviceID),
		deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey),
	)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "access_denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	if pollRes.Status != "completed" || pollRes.Login == nil {
		c.JSON(http.StatusOK, gin.H{"status": pollRes.Status})
		return
	}
	payload, hasSession := buildLoginFlowPayload(*pollRes.Login)
	payload["status"] = "completed"
	if hasSession {
		s.setSessionCookie(c, pollRes.Login.Session.Token, pollRes.Login.Session.ExpiresAt)
	}
	c.JSON(http.StatusOK, payload)
}
