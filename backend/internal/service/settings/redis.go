package settings

import (
	"context"
	"fmt"
	"strings"

	"mysso/backend/internal/config"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
)

type TestRedisInput struct {
	Addr          string
	Username      string
	Password      string
	ClearPassword bool
	DB            int
	TLSEnabled    bool
	KeyPrefix     string
}

func (s *SettingsService) InvalidateCache() {
	s.cache.Store(nil)
}

func cloneSystemSettings(in SystemSettings) SystemSettings {
	out := in
	if in.OrgBlockedEmailDomains != nil {
		out.OrgBlockedEmailDomains = append([]string{}, in.OrgBlockedEmailDomains...)
	}
	if in.AllowedCountries != nil {
		out.AllowedCountries = append([]string{}, in.AllowedCountries...)
	}
	if in.UserNotificationEnabledTypes != nil {
		out.UserNotificationEnabledTypes = append([]string{}, in.UserNotificationEnabledTypes...)
	}
	out.RedisRuntimeActive = runtimekv.Default().IsRedisActive()
	return out
}

func (s *SettingsService) TestRedisConnection(input TestRedisInput) (int64, error) {
	addr, err := runtimekv.ValidateRedisAddr(input.Addr)
	if err != nil {
		return 0, err
	}
	if input.DB < 0 || input.DB > 15 {
		return 0, fmt.Errorf("redis db index must be between 0 and 15")
	}

	password := input.Password
	if password == "" && !input.ClearPassword {
		baseRedisCfg := s.deps.GetRedisConfig()
		secretVals, getErr := s.deps.Store.GetSettings("redis_addr", "redis_username", "redis_password", "redis_tls_enabled")
		if getErr == nil {
			savedAddr := strings.TrimSpace(authutil.FallbackSetting(secretVals["redis_addr"], baseRedisCfg.Addr))
			savedUser := strings.TrimSpace(authutil.FallbackSetting(secretVals["redis_username"], baseRedisCfg.Username))
			savedPass := authutil.FallbackSetting(secretVals["redis_password"], baseRedisCfg.Password)
			savedTLS := authutil.FallbackBoolSetting(secretVals["redis_tls_enabled"], baseRedisCfg.TLSEnabled)
			if savedPass != "" {
				// Prevent stored-secret exfiltration to a new host/username or plaintext TLS downgrade.
				if !strings.EqualFold(addr, savedAddr) || strings.TrimSpace(input.Username) != savedUser || (savedTLS && !input.TLSEnabled) {
					return 0, fmt.Errorf("changing Redis address, username, or disabling TLS requires entering the Redis password to test")
				}
				password = savedPass
			}
		}
	}

	latency, err := runtimekv.TestConnection(context.Background(), config.RedisConfig{
		Enabled:    true,
		Addr:       addr,
		Username:   strings.TrimSpace(input.Username),
		Password:   password,
		DB:         input.DB,
		TLSEnabled: input.TLSEnabled,
		KeyPrefix:  runtimekv.SanitizeKeyPrefix(input.KeyPrefix),
	})
	if err != nil {
		return 0, err
	}
	ms := latency.Milliseconds()
	if ms < 1 {
		ms = 1
	}
	return ms, nil
}
