package settings

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/deps"
)

const (
	systemSettingsCacheTTL       = 10 * time.Second
	clusterRuntimePollInterval   = 15 * time.Second
)

func New(dependencies *deps.Deps) *Service {
	svc := &SettingsService{deps: dependencies}
	runtimekv.Default().SubscribeInvalidation("system_settings", func(_ string) {
		svc.InvalidateCache()
		svc.syncRuntimeFromStoreIfChanged()
	})
	svc.startBackgroundClusterSync()
	return svc
}

func (s *SettingsService) loadCachedBundle() (*cachedSystemSettings, error) {
	if cached := s.cache.Load(); cached != nil && time.Since(cached.loadedAt) < systemSettingsCacheTTL {
		return cached, nil
	}
	return s.loadSF.Do("system_settings", func() (*cachedSystemSettings, error) {
		if cached := s.cache.Load(); cached != nil && time.Since(cached.loadedAt) < systemSettingsCacheTTL {
			return cached, nil
		}
		bundle, err := s.loadSystemSettingsBundleFromStore()
		if err != nil {
			return nil, err
		}
		s.cache.Store(bundle)
		return bundle, nil
	})
}

// GetSystemSettingsReadOnly returns an immutable cached pointer without slice deep-copy allocations on hot paths.
func (s *SettingsService) GetSystemSettingsReadOnly() (*SystemSettings, error) {
	bundle, err := s.loadCachedBundle()
	if err != nil {
		return nil, err
	}
	return &bundle.value, nil
}

func (s *SettingsService) GetSystemSettings() (SystemSettings, error) {
	bundle, err := s.loadCachedBundle()
	if err != nil {
		return SystemSettings{}, err
	}
	return cloneSystemSettings(bundle.value), nil
}

func (s *SettingsService) GetFirstPartyClientCredentials() (string, string, string, error) {
	bundle, err := s.loadCachedBundle()
	if err != nil {
		return "", "", "", err
	}
	return bundle.value.OIDCFirstPartyClientID, bundle.rawFirstPartySecret, bundle.value.OIDCFirstPartyScope, nil
}

func (s *SettingsService) ValidateRegistrationCountry(rawCountry string) (string, error) {
	country := strings.ToUpper(strings.TrimSpace(rawCountry))
	if len(country) != 2 || country[0] < 'A' || country[0] > 'Z' || country[1] < 'A' || country[1] > 'Z' {
		return "", fmt.Errorf("valid two-letter country code is required")
	}
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return country, nil
	}
	if len(sys.AllowedCountries) > 0 {
		matched := false
		for _, item := range sys.AllowedCountries {
			if strings.EqualFold(item, country) {
				matched = true
				break
			}
		}
		if !matched {
			return "", fmt.Errorf("registration is not available in selected country")
		}
	}
	return country, nil
}

var DefaultUserNotificationTypes = []string{
	"org_invitation_received",
	"org_member_removed",
	"org_member_suspended",
	"org_member_enabled",
	"org_creation_approved",
	"org_creation_rejected",
}

func (s *Service) IsUserNotificationEnabled(notifType string) bool {
	sys, err := s.GetSystemSettingsReadOnly()
	if err != nil {
		return true
	}
	if !sys.UserNotificationEnabled {
		return false
	}
	target := strings.TrimSpace(notifType)
	for _, item := range sys.UserNotificationEnabledTypes {
		if item == target {
			return true
		}
	}
	return false
}
