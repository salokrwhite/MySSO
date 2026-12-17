package authutil

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"

	"mysso/backend/internal/domain"
)

func ParseScope(scope string) []string {
	if strings.TrimSpace(scope) == "" {
		return []string{"openid"}
	}
	return strings.Fields(scope)
}

func Contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func ContainsAll(source []string, target []string) bool {
	set := map[string]struct{}{}
	for _, item := range source {
		set[item] = struct{}{}
	}
	for _, item := range target {
		if _, ok := set[item]; !ok {
			return false
		}
	}
	return true
}

func DerivePKCEChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func EffectiveUserMFAEnabled(user domain.User) bool {
	if !user.MFAEnabled {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(user.MFAMethod), "totp") && strings.TrimSpace(user.MFASecret) == "" {
		return false
	}
	return true
}

func EffectiveUserMFAMethod(user domain.User) string {
	if !EffectiveUserMFAEnabled(user) {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(user.MFAMethod))
}

func AllowsAuthenticatedAccess(user domain.User) bool {
	return user.Status == domain.UserActive
}

func GenerateNumericCode(length int) (string, error) {
	if length <= 0 {
		return "", nil
	}
	var builder strings.Builder
	builder.Grow(length)
	const digits = "0123456789"
	buf := make([]byte, length*2)
	for builder.Len() < length {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, value := range buf {
			if value < 250 {
				builder.WriteByte(digits[int(value)%10])
				if builder.Len() == length {
					break
				}
			}
		}
	}
	return builder.String(), nil
}

func HashValue(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}

func UniqueNonEmptyStrings(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(values))
	items := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		items = append(items, trimmed)
	}
	return items
}

func FallbackSetting(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func FallbackBoolSetting(value string, fallback bool) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
