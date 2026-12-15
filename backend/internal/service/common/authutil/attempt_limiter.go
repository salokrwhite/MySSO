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
	kv := runtimekv.Default()
	if pairKey != "" && kv.CountFailures(pairKey, defaultAttemptWindow) >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && kv.CountFailures(idKey, defaultAttemptWindow) >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && kv.CountFailures(ipKey, defaultAttemptWindow) >= defaultMaxIPFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	return nil
}

func (l *AttemptLimiter) RecordFailure(identifier, ip string) error {
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)
	kv := runtimekv.Default()
	var pairCount, idCount, ipCount int
	if pairKey != "" {
		pairCount = kv.RecordFailure(pairKey, defaultAttemptWindow)
	}
	if idKey != "" {
		idCount = kv.RecordFailure(idKey, defaultAttemptWindow)
	}
	if ipKey != "" {
		ipCount = kv.RecordFailure(ipKey, defaultAttemptWindow)
	}
	if pairKey != "" && pairCount >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && idCount >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && ipCount >= defaultMaxIPFails {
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
	if !SupportsUserMFA(user) {
		return true
	}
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
	if !SupportsUserMFA(user) {
		return true
	}
	if !UserHasMFAOrPasskey(dataStore, user) {
		return false
	}
	if strings.TrimSpace(sessionACR) == "" {
		return true
	}
	return IsMultiFactorOrPasskeyACR(sessionACR)
}
