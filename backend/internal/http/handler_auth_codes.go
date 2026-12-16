package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service"
)

func (s *Server) handleSendEmailCode(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req emailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.EqualFold(strings.TrimSpace(req.Purpose), "login") && !s.services.Settings.IsEmailOTPLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "email otp login is disabled"})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "email_code",
		Purpose: req.Purpose,
		Target:  req.Email,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, err := s.services.Auth.SendPublicEmailVerificationCode(req.Email, req.Country, req.Purpose)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds})
}

func (s *Server) handleSendMFAChallenge(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req mfaChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "password_login_mfa",
		Purpose: "mfa_login",
		Target:  req.Email,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, method, err := s.services.Auth.SendPasswordLoginMFAChallenge(req.Email, req.Password, c.ClientIP(), deviceID)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
				"method":              method,
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds, "method": method})
}

func (s *Server) handleCompleteMFALogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req completeMFALoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.CompletePasswordLoginMFA(req.ChallengeToken, req.OTP, c.ClientIP(), deviceID, deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleConfirmDeletionLogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	s.ensureDeviceIDCookie(c)
	var req confirmDeletionLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.ConfirmDeletionLogin(req.ChallengeToken, c.ClientIP(), deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleResendMFALogin(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req resendMFALoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "mfa_login",
		Purpose: "mfa_login",
		Target:  req.ChallengeToken,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, method, maskedTarget, err := s.services.Auth.ResendPasswordLoginMFAChallenge(req.ChallengeToken, c.ClientIP(), deviceID)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
				"method":              method,
				"masked_target":       maskedTarget,
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds, "method": method, "masked_target": maskedTarget})
}

func (s *Server) handleSendSMSCode(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req smsCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "sms_code",
		Purpose: req.Purpose,
		Target:  req.Phone,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, err := s.services.Auth.SendPublicSMSVerificationCode(req.Phone, req.Purpose)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds})
}

func (s *Server) handleRegister(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !req.AgreementAccepted || !req.PrivacyAccepted {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agreement and privacy policy must be accepted"})
		return
	}

	result, err := s.services.Auth.Register(service.RegisterInput{
		Country:           req.Country,
		Email:             req.Email,
		Code:              req.Code,
		Password:          req.Password,
		AgreementAccepted: req.AgreementAccepted,
		PrivacyAccepted:   req.PrivacyAccepted,
		Role:              domain.RoleUser,
		IP:                c.ClientIP(),
		DeviceID:          deviceID,
		Device:            deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey),
	})
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"created":                       true,
		"user":                          result.User,
		"requires_phone_binding":        result.RequiresPhoneBinding,
		"phone_binding_challenge_token": result.PhoneBindingChallengeToken,
		"phone_binding_reason":          result.PhoneBindingReason,
	})
}

func (s *Server) handleResetPassword(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.User.ResetUserPasswordByEmail(req.Email, req.Code, req.NewPassword, c.ClientIP(), deviceID); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}
