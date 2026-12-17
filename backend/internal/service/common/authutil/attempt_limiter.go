package authutil

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	defaultAttemptWindow      = 15 * time.Minute
	defaultMaxIdentifierFails = 8
	defaultMaxIPFails         = 40
)

type AttemptLimiter struct{}

func NewAttemptLimiter() *AttemptLimiter {
	return &AttemptLimiter{}
}

var DefaultAttemptLimiter = NewAttemptLimiter()

func attemptKeys(identifier, ip string) (idKey, pairKey, ipKey string) {
	normID := strings.ToLower(strings.TrimSpace(identifier))
	normIP := strings.TrimSpace(ip)
	if normID != "" {
		h := HashValue(normID)
		idKey = "id:" + h
		if normIP != "" {
			pairKey = "pair:" + h + ":" + normIP
		}
	}
	if normIP != "" {
		ipKey = "ip:" + normIP
	}
	return idKey, pairKey, ipKey
}

func cooldownKey(channel, target, purpose string) string {
	return strings.ToLower(strings.TrimSpace(channel)) + ":" + HashValue(strings.ToLower(strings.TrimSpace(target))) + ":" + strings.ToLower(strings.TrimSpace(purpose))
}

func (l *AttemptLimiter) Check(identifier, ip string) error {
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)
	counts := runtimekv.Default().CountFailuresMulti([]string{pairKey, idKey, ipKey}, defaultAttemptWindow)
	if pairKey != "" && counts[0] >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && counts[1] >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && counts[2] >= defaultMaxIPFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	return nil
}

func (l *AttemptLimiter) MaxFailureCount(identifier, ip string) int {
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)
	counts := runtimekv.Default().CountFailuresMulti([]string{pairKey, idKey, ipKey}, defaultAttemptWindow)
	maxCount := counts[0]
	if counts[1] > maxCount {
		maxCount = counts[1]
	}
	if counts[2]/4 > maxCount {
		maxCount = counts[2] / 4
	}
	return maxCount
}

func (l *AttemptLimiter) RecordFailure(identifier, ip string) error {
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)
	counts := runtimekv.Default().RecordFailuresMulti([]string{pairKey, idKey, ipKey}, defaultAttemptWindow)
	if pairKey != "" && counts[0] >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && counts[1] >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && counts[2] >= defaultMaxIPFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	return nil
}

func (l *AttemptLimiter) Reset(identifier, ip string) {
	idKey, pairKey, _ := attemptKeys(identifier, ip)
	keys := make([]string, 0, 2)
	if pairKey != "" {
		keys = append(keys, pairKey)
	}
	if idKey != "" {
		keys = append(keys, idKey)
	}
	if len(keys) > 0 {
		runtimekv.Default().ResetFailures(keys...)
	}
}

func (l *AttemptLimiter) RemainingCooldownSeconds(channel, target, purpose string) int {
	return runtimekv.Default().RemainingCooldownSeconds(cooldownKey(channel, target, purpose))
}

func (l *AttemptLimiter) MarkCooldown(channel, target, purpose string, cooldownSeconds int) {
	if cooldownSeconds <= 0 {
		return
	}
	runtimekv.Default().MarkCooldown(cooldownKey(channel, target, purpose), cooldownSeconds)
}

func (l *AttemptLimiter) ReserveCooldown(channel, target, purpose string, cooldownSeconds int) (bool, int) {
	if cooldownSeconds <= 0 {
		return true, 0
	}
	return runtimekv.Default().ReserveCooldown(cooldownKey(channel, target, purpose), cooldownSeconds)
}

func (l *AttemptLimiter) ClearCooldown(channel, target, purpose string) {
	runtimekv.Default().ClearCooldown(cooldownKey(channel, target, purpose))
}

func IsMultiFactorOrPasskeyACR(acr string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(acr))
	return strings.Contains(trimmed, "+mfa") || strings.Contains(trimmed, "passkey")
}

func UserHasMFAOrPasskey(dataStore interface {
	ListPasskeysByUser(userID string) ([]domain.Passkey, error)
}, user domain.User) bool {
	if EffectiveUserMFAEnabled(user) {
		return true
	}
	if dataStore != nil && strings.TrimSpace(user.ID) != "" {
		if items, err := dataStore.ListPasskeysByUser(user.ID); err == nil && len(items) > 0 {
			return true
		}
	}
	return false
}

func SessionSatisfiesOrgMFA(dataStore interface {
	ListPasskeysByUser(userID string) ([]domain.Passkey, error)
}, user domain.User, sessionACR string) bool {
	if !UserHasMFAOrPasskey(dataStore, user) {
		return false
	}
	if strings.TrimSpace(sessionACR) == "" {
		return false
	}
	return IsMultiFactorOrPasskeyACR(sessionACR)
}

func BaseLoginMethodFromACR(acr string) string {
	trimmed := strings.ToLower(strings.TrimSpace(acr))
	trimmed = strings.TrimSuffix(trimmed, "+mfa")
	return trimmed
}

func LoginMethodFromACR(acr string) string {
	switch BaseLoginMethodFromACR(acr) {
	case "urn:mysso:acr:passkey":
		return "passkey"
	case "urn:mysso:acr:email-otp":
		return "email_otp"
	case "urn:mysso:acr:sms-otp":
		return "sms_otp"
	case "urn:mysso:acr:qr-login":
		return "qr_login"
	case "urn:mysso:acr:magic-link":
		return "magic_link"
	}
	trimmed := strings.ToLower(strings.TrimSpace(acr))
	switch {
	case strings.Contains(trimmed, "passkey"):
		return "passkey"
	case strings.Contains(trimmed, "email-otp"):
		return "email_otp"
	case strings.Contains(trimmed, "sms-otp"):
		return "sms_otp"
	case strings.Contains(trimmed, "qr-login"):
		return "qr_login"
	case strings.Contains(trimmed, "magic-link"):
		return "magic_link"
	default:
		return "password"
	}
}

func SessionSatisfiesOrgLoginPolicy(orgSettings domain.OrgSettings, sessionACR string) (bool, string) {
	base := BaseLoginMethodFromACR(sessionACR)
	switch base {
	case "urn:mysso:acr:password":
		if orgSettings.EnablePasswordLogin {
			return true, ""
		}
	case "urn:mysso:acr:magic-link":
		if orgSettings.EnableMagicLinkLogin {
			return true, ""
		}
	case "urn:mysso:acr:passkey":
		if orgSettings.EnablePasskeyLogin {
			return true, ""
		}
	case "urn:mysso:acr:qr-login":
		if orgSettings.EnableQRLogin {
			return true, ""
		}
	}
	return false, "current login method is not allowed by organization policy"
}
