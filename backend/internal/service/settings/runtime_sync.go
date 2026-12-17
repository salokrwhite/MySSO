package settings

import (
	"log"
	"strings"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/notify"
)

func (s *SettingsService) applyBundleToRuntime(bundle *cachedSystemSettings) error {
	if bundle == nil {
		return nil
	}
	prevFP := s.lastRuntimeFingerprint.Load()
	if prevFP != nil && bundle.runtimeFingerprint != "" && *prevFP == bundle.runtimeFingerprint {
		return nil
	}

	s.runtimeSyncMu.Lock()
	defer s.runtimeSyncMu.Unlock()

	if bundle.seq > 0 && bundle.seq < s.lastAppliedSeq {
		return nil
	}
	if bundle.seq > s.lastAppliedSeq {
		s.lastAppliedSeq = bundle.seq
	}

	prevFP = s.lastRuntimeFingerprint.Load()
	if prevFP != nil && bundle.runtimeFingerprint != "" && *prevFP == bundle.runtimeFingerprint {
		return nil
	}

	sys := bundle.value
	redisFP := bundle.redisFingerprint
	if redisFP == "" {
		redisFP = computeRedisRuntimeFingerprint(sys, bundle.rawRedisPassword)
	}
	deliveryFP := bundle.deliveryFingerprint
	if deliveryFP == "" {
		deliveryFP = computeDeliverySenderFingerprint(sys, bundle.rawSMTPPassword, bundle.rawSMSPassword, bundle.rawAliyunSecret)
	}
	combinedFP := bundle.runtimeFingerprint
	if combinedFP == "" {
		combinedFP = computeRuntimeDeliveryFingerprint(sys, bundle.rawSMTPPassword, bundle.rawSMSPassword, bundle.rawAliyunSecret, bundle.rawRedisPassword)
	}

	nextRedisCfg := config.RedisConfig{
		Enabled:    sys.RedisEnabled,
		Addr:       strings.TrimSpace(sys.RedisAddr),
		Username:   strings.TrimSpace(sys.RedisUsername),
		Password:   bundle.rawRedisPassword,
		DB:         sys.RedisDB,
		TLSEnabled: sys.RedisTLSEnabled,
		KeyPrefix:  sys.RedisKeyPrefix,
	}

	var redisErr error
	prevRedisFP := s.lastRedisFingerprint.Load()
	if prevRedisFP == nil || *prevRedisFP != redisFP {
		s.deps.UpdateRuntimeRedisConfig(nextRedisCfg)
		redisErr = runtimekv.Default().Reconfigure(nextRedisCfg)
		if redisErr == nil {
			rfpCopy := redisFP
			s.lastRedisFingerprint.Store(&rfpCopy)
		} else {
			s.lastRedisFingerprint.Store(nil)
		}
	}

	prevDeliveryFP := s.lastDeliveryFingerprint.Load()
	if prevDeliveryFP == nil || *prevDeliveryFP != deliveryFP {
		nextSMTPCfg := config.SMTPConfig{
			Host:                strings.TrimSpace(sys.SMTPHost),
			Port:                strings.TrimSpace(sys.SMTPPort),
			Username:            strings.TrimSpace(sys.SMTPUsername),
			Password:            bundle.rawSMTPPassword,
			From:                strings.TrimSpace(sys.SMTPFrom),
			ForceSSL:            sys.SMTPForceSSL,
			VerificationCodeTTL: time.Duration(sys.SMTPVerificationCodeTTLMinute) * time.Minute,
		}
		nextSMSCfg := config.SMSConfig{
			Provider:                    strings.TrimSpace(sys.SMSProvider),
			APIBase:                     strings.TrimSpace(sys.SMSAPIBase),
			Username:                    strings.TrimSpace(sys.SMSUsername),
			Password:                    bundle.rawSMSPassword,
			Signature:                   strings.TrimSpace(sys.SMSSignature),
			AliyunAccessKeyID:           strings.TrimSpace(sys.AliyunSMSAccessKeyID),
			AliyunAccessKeySecret:       bundle.rawAliyunSecret,
			AliyunEndpoint:              strings.TrimSpace(sys.AliyunSMSEndpoint),
			AliyunRegionID:              strings.TrimSpace(sys.AliyunSMSRegionID),
			AliyunSignName:              strings.TrimSpace(sys.AliyunSMSSignName),
			AliyunLoginTemplateCode:     strings.TrimSpace(sys.AliyunSMSLoginTemplateCode),
			AliyunRegisterTemplateCode:  strings.TrimSpace(sys.AliyunSMSRegisterTemplateCode),
			AliyunResetTemplateCode:     strings.TrimSpace(sys.AliyunSMSResetTemplateCode),
			AliyunBindPhoneTemplateCode: strings.TrimSpace(sys.AliyunSMSBindPhoneTemplateCode),
			AliyunDeleteTemplateCode:    strings.TrimSpace(sys.AliyunSMSDeleteTemplateCode),
		}

		nextMailer := notify.NewMailer(nextSMTPCfg)
		nextSMSSender := notify.NewSMSSender(nextSMSCfg)
		s.deps.UpdateRuntimeDelivery(nextSMTPCfg, nextSMSCfg, nextRedisCfg, nextMailer, nextSMSSender)
		dfpCopy := deliveryFP
		s.lastDeliveryFingerprint.Store(&dfpCopy)
	}

	if redisErr == nil {
		fpCopy := combinedFP
		s.lastRuntimeFingerprint.Store(&fpCopy)
	} else {
		s.lastRuntimeFingerprint.Store(nil)
	}
	return redisErr
}

func (s *SettingsService) syncRuntimeFromStoreIfChanged() {
	bundle, err := s.loadSystemSettingsBundleFromStore()
	if err != nil {
		return
	}
	s.cache.Store(bundle)
	if err := s.applyBundleToRuntime(bundle); err != nil {
		log.Printf("MySSO cluster runtime sync warning: %v", err)
	}
}

func (s *SettingsService) startBackgroundClusterSync() {
	if s.deps == nil || s.deps.Store == nil {
		return
	}
	// Seed initial fingerprint asynchronously on startup and poll every 15s so multi-instance pods
	// automatically detect live Redis enablement or delivery config changes even when starting from local memory mode.
	go func() {
		ticker := time.NewTicker(clusterRuntimePollInterval)
		defer ticker.Stop()
		for range ticker.C {
			s.syncRuntimeFromStoreIfChanged()
		}
	}()
}
