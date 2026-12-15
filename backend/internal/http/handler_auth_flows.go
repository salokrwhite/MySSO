package http

import (
	"errors"
	"github.com/gin-gonic/gin"
	"mysso/backend/internal/service"
	"net/http"
	"strings"
)

func writeSecurityFlowError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	var cooldownErr *service.VerificationCooldownError
	if errors.As(err, &cooldownErr) {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":               err.Error(),
			"retry_after_seconds": cooldownErr.RetryAfterSeconds,
		})
		return true
	}
	message := strings.TrimSpace(err.Error())
	switch {
	case strings.Contains(message, "access_denied"):
		c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
		return true
	case strings.Contains(message, "too many failed attempts"),
		strings.Contains(message, "temporarily locked"),
		strings.Contains(message, "please wait"):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": message})
		return true
	case strings.Contains(message, "ip blocked"),
		strings.Contains(message, "IP blocked"),
		strings.Contains(message, "blocked by risk control"):
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		return true
	}
	return false
}

func (s *Server) handleSendPhoneBindingCode(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req phoneBindingCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "phone_binding",
		Purpose: "risk_phone_binding",
		Target:  req.ChallengeToken + ":" + req.Phone,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, err := s.services.Auth.SendPhoneBindingVerificationCode(req.ChallengeToken, req.Phone)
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
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds})
}

func (s *Server) handleCompletePhoneBinding(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req completePhoneBindingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.CompletePhoneBinding(req.ChallengeToken, req.Phone, req.Code, c.ClientIP(), deviceID, deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleSendLoginStepUpCode(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req sendLoginStepUpCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "login_step_up",
		Purpose: "login_step_up",
		Target:  req.ChallengeToken + ":" + req.Channel,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, maskedTarget, err := s.services.Auth.SendLoginStepUpCode(req.ChallengeToken, req.Channel)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
				"masked_target":       maskedTarget,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds, "masked_target": maskedTarget})
}

func (s *Server) handleCompleteLoginStepUp(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req completeLoginStepUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.CompleteLoginStepUp(req.ChallengeToken, req.EmailOTP, req.SMSOTP, c.ClientIP(), deviceID, deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if strings.Contains(err.Error(), "access_denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}

func (s *Server) handleSendLoginMFAEnrollmentCode(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req sendLoginMFAEnrollmentCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "login_mfa_enrollment",
		Purpose: "login_mfa_enrollment",
		Target:  req.ChallengeToken + ":" + req.Method,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, maskedTarget, err := s.services.Auth.SendLoginMFAEnrollmentCode(req.ChallengeToken, req.Method)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
				"masked_target":       maskedTarget,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds, "masked_target": maskedTarget})
}

func (s *Server) handleBeginLoginMFAEnrollmentTOTPSetup(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req beginLoginMFAEnrollmentTOTPSetupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	payload, err := s.services.Auth.BeginLoginMFAEnrollmentTOTPSetup(req.ChallengeToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payload})
}

func (s *Server) handleCompleteLoginMFAEnrollment(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	deviceID := s.ensureDeviceIDCookie(c)
	var req completeLoginMFAEnrollmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Auth.CompleteForcedMFAEnrollmentWithTOTP(req.ChallengeToken, req.Method, req.OTP, req.TOTPSetupToken, c.ClientIP(), deviceID, deviceBindingInput(req.DeviceKeyID, req.DevicePublicKey))
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "access_denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "access_denied"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	writeLoginFlowResponse(c, s, result)
}
