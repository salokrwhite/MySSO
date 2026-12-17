package http

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/service"
)

func newCaptchaProof(ticket, answer, challenge, sign string) captchaProof {
	return captchaProof{
		Ticket:    ticket,
		Answer:    answer,
		Challenge: challenge,
		Sign:      sign,
	}
}

func (p captchaProof) hasAny() bool {
	return p.Answer != "" || p.Ticket != "" || p.Challenge != "" || p.Sign != ""
}

func (s *Server) preparePasswordLoginCaptcha(c *gin.Context, targetEmail string, proof captchaProof) (service.PasswordLoginRiskOptions, func() error) {
	riskOptions := service.PasswordLoginRiskOptions{}
	mfaCaptchaSatisfied := false
	if proof.hasAny() {
		settings := s.services.Settings.GetCaptchaSettings()
		if settings.Enabled {
			riskChallengeReq, riskOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_risk",
				Purpose: "risk_login",
				Target:  targetEmail,
			})
			if riskOK && s.captchaService.Verify(proof.Ticket, proof.Answer, proof.Challenge, proof.Sign, riskChallengeReq) {
				riskOptions.CaptchaSatisfied = true
			}
			mfaChallengeReq, mfaOK := s.buildCaptchaChallengeRequest(c, captchaContext{
				Flow:    "password_login_mfa",
				Purpose: "mfa_login",
				Target:  targetEmail,
			})
			mfaCaptchaSatisfied = mfaOK && s.captchaService.Verify(proof.Ticket, proof.Answer, proof.Challenge, proof.Sign, mfaChallengeReq)
		}
	}
	verifyMFACaptcha := func() error {
		settings := s.services.Settings.GetCaptchaSettings()
		if !settings.Enabled {
			return nil
		}
		if !mfaCaptchaSatisfied {
			return &service.CaptchaRequiredError{
				Flow:    "password_login_mfa",
				Purpose: "mfa_login",
			}
		}
		return nil
	}
	return riskOptions, verifyMFACaptcha
}

func writePasswordLoginError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrCaptchaRequired) {
		flow := "password_login_mfa"
		purpose := "mfa_login"
		var captchaErr *service.CaptchaRequiredError
		if errors.As(err, &captchaErr) {
			if strings.TrimSpace(captchaErr.Flow) != "" {
				flow = strings.TrimSpace(captchaErr.Flow)
			}
			if strings.TrimSpace(captchaErr.Purpose) != "" {
				purpose = strings.TrimSpace(captchaErr.Purpose)
			}
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error":            "captcha is invalid or expired",
			"captcha_required": true,
			"captcha_flow":     flow,
			"captcha_purpose":  purpose,
		})
		return
	}
	if writeSecurityFlowError(c, err) {
		return
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
}

func writeCooldownError(c *gin.Context, err error, cooldownSeconds int, extra gin.H) bool {
	var cooldownErr *service.VerificationCooldownError
	if !errors.As(err, &cooldownErr) {
		return false
	}
	payload := gin.H{
		"error":               err.Error(),
		"retry_after_seconds": cooldownErr.RetryAfterSeconds,
		"cooldown_seconds":    cooldownSeconds,
	}
	for k, v := range extra {
		payload[k] = v
	}
	c.JSON(http.StatusTooManyRequests, payload)
	return true
}

func extractBearerToken(c *gin.Context) (string, bool) {
	raw := strings.TrimSpace(c.GetHeader("Authorization"))
	if !strings.HasPrefix(raw, "Bearer ") {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(raw, "Bearer "))
	if token == "" {
		return "", false
	}
	return token, true
}

func decodeBasicAuthHeader(rawHeader string) (clientID, clientSecret, errMessage string, ok bool) {
	trimmed := strings.TrimSpace(rawHeader)
	if !strings.HasPrefix(trimmed, "Basic ") {
		return "", "", "", false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(trimmed, "Basic ")))
	if err != nil {
		return "", "", "invalid basic authorization header", true
	}
	parts := strings.SplitN(string(raw), ":", 2)
	if len(parts) != 2 {
		return "", "", "invalid basic credentials", true
	}
	return parts[0], parts[1], "", true
}
