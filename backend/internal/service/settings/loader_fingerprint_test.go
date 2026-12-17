package settings

import (
	"testing"

	"mysso/backend/internal/config"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestComputeRuntimeDeliveryFingerprintIncludesAllAliyunTemplateCodes(t *testing.T) {
	base := SystemSettings{
		SMSProvider:                    "aliyun",
		AliyunSMSAccessKeyID:           "LTAI_TEST",
		AliyunSMSEndpoint:              "dysmsapi.aliyuncs.com",
		AliyunSMSRegionID:              "cn-hangzhou",
		AliyunSMSSignName:              "MySSO",
		AliyunSMSLoginTemplateCode:     "SMS_LOGIN_1",
		AliyunSMSRegisterTemplateCode:  "SMS_REG_1",
		AliyunSMSResetTemplateCode:     "SMS_RESET_1",
		AliyunSMSBindPhoneTemplateCode: "SMS_BIND_1",
		AliyunSMSDeleteTemplateCode:    "SMS_DEL_1",
	}
	baseFP := computeRuntimeDeliveryFingerprint(base, "smtp_pw", "sms_pw", "aliyun_sk", "redis_pw")

	cases := []struct {
		name   string
		mutate func(s *SystemSettings)
	}{
		{"login_template", func(s *SystemSettings) { s.AliyunSMSLoginTemplateCode = "SMS_LOGIN_2" }},
		{"register_template", func(s *SystemSettings) { s.AliyunSMSRegisterTemplateCode = "SMS_REG_2" }},
		{"reset_template", func(s *SystemSettings) { s.AliyunSMSResetTemplateCode = "SMS_RESET_2" }},
		{"bind_phone_template", func(s *SystemSettings) { s.AliyunSMSBindPhoneTemplateCode = "SMS_BIND_2" }},
		{"delete_template", func(s *SystemSettings) { s.AliyunSMSDeleteTemplateCode = "SMS_DEL_2" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			next := base
			tc.mutate(&next)
			nextFP := computeRuntimeDeliveryFingerprint(next, "smtp_pw", "sms_pw", "aliyun_sk", "redis_pw")
			if nextFP == baseFP {
				t.Fatalf("expected fingerprint to change when %s changed, both were %s", tc.name, baseFP)
			}
		})
	}
}

func TestApplyBundleToRuntimeDoesNotLockFingerprintOnRedisFailure(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Config{}
	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
	}
	d.InitAtomicRuntime()
	svc := &SettingsService{deps: d}

	sys := SystemSettings{
		RedisEnabled: true,
		RedisAddr:    "127.0.0.1:1", // unreachable port
	}
	bundle := &cachedSystemSettings{
		value:              sys,
		runtimeFingerprint: computeRuntimeDeliveryFingerprint(sys, "", "", "", ""),
	}

	err := svc.applyBundleToRuntime(bundle)
	if err == nil {
		t.Fatalf("expected redis reconfigure failure for 127.0.0.1:1")
	}
	if stored := svc.lastRuntimeFingerprint.Load(); stored != nil {
		t.Fatalf("expected lastRuntimeFingerprint to remain nil after Redis error so next tick retries, got %q", *stored)
	}
	if storedDelivery := svc.lastDeliveryFingerprint.Load(); storedDelivery == nil {
		t.Fatalf("expected lastDeliveryFingerprint to be recorded so 15s Redis retries do not rebuild Mailer/SMSSender pools")
	}

	// Simulate out-of-order stale bundle (seq=1) arriving after newer bundle (seq=2) was applied.
	newerBundle := &cachedSystemSettings{
		seq: 2,
		value: SystemSettings{
			RedisEnabled: false,
			SMTPHost:     "smtp.new.example.com",
		},
	}
	if err := svc.applyBundleToRuntime(newerBundle); err != nil {
		t.Fatalf("apply newerBundle failed: %v", err)
	}
	staleBundle := &cachedSystemSettings{
		seq: 1,
		value: SystemSettings{
			RedisEnabled: false,
			SMTPHost:     "smtp.stale.example.com",
		},
	}
	if err := svc.applyBundleToRuntime(staleBundle); err != nil {
		t.Fatalf("apply staleBundle failed: %v", err)
	}
	if gotHost := d.Cfg.SMTP.Host; gotHost != "smtp.new.example.com" {
		t.Fatalf("expected stale out-of-order bundle to be ignored, got SMTPHost=%q", gotHost)
	}
}

func TestDeliverySenderFingerprintIgnoresSMSTemplateProviderUIState(t *testing.T) {
	base := SystemSettings{
		SMSProvider:         "aliyun",
		SMSTemplateProvider: "disabled",
		AliyunSMSRegionID:   "cn-hangzhou",
	}
	baseFP := computeDeliverySenderFingerprint(base, "smtp_pw", "sms_pw", "aliyun_sk")
	for _, view := range []string{"aliyun", "smsbao", "disabled"} {
		mutated := base
		mutated.SMSTemplateProvider = view
		if got := computeDeliverySenderFingerprint(mutated, "smtp_pw", "sms_pw", "aliyun_sk"); got != baseFP {
			t.Fatalf("expected delivery fingerprint not to change when only SMSTemplateProvider=%q changed", view)
		}
	}

	if got := normalizeSMSTemplateProvider("  ALIYUN "); got != "aliyun" {
		t.Fatalf("expected normalized 'aliyun', got %q", got)
	}
	if got := normalizeSMSTemplateProvider("smsbao"); got != "smsbao" {
		t.Fatalf("expected normalized 'smsbao', got %q", got)
	}
	if got := normalizeSMSTemplateProvider("unknown_provider"); got != "disabled" {
		t.Fatalf("expected fallback 'disabled', got %q", got)
	}
}

func TestDelegatedSettingsAdminCanSwitchSMSTemplateProviderView(t *testing.T) {
	st := memory.NewStore()
	_ = st.UpsertSettings(map[string]string{
		"oidc_first_party_client_secret": "valid-first-party-secret-123456",
	})
	cfg := config.Config{}
	cfg.OIDC.FirstPartyClientSecret = "valid-first-party-secret-123456"
	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
	}
	d.InitAtomicRuntime()
	svc := &SettingsService{deps: d}

	curr, err := svc.GetSystemSettings()
	if err != nil {
		t.Fatalf("GetSystemSettings failed: %v", err)
	}
	next := curr
	next.SMSProvider = "" // normalized to "disabled", matching current "disabled"
	next.SMSTemplateProvider = "aliyun"
	next.AliyunSMSLoginTemplateCode = "SMS_123456"
	if err := svc.UpdateSystemSettingsWithPrivilege(next, false); err != nil {
		t.Fatalf("expected non-super-admin with settings write privilege to update SMSTemplateProvider view and template codes without 403, got: %v", err)
	}
}
