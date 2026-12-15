package auth_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	userservice "mysso/backend/internal/service/user"
	"mysso/backend/internal/store/memory"
)

type captureMailer struct {
	mu       sync.Mutex
	lastTo   string
	lastBody string
}

func (m *captureMailer) Send(to, _, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastTo = to
	m.lastBody = body
	return nil
}

func (m *captureMailer) Enabled() bool { return true }

type captureSMSSender struct {
	mu        sync.Mutex
	lastPhone string
	lastCode  string
}

func (s *captureSMSSender) Send(phone, _, _ string, opts notify.SendOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastPhone = phone
	s.lastCode = opts.Code
	return nil
}

func (s *captureSMSSender) Enabled() bool { return true }

func extractSixDigitCode(text string) string {
	for _, token := range strings.FieldsFunc(text, func(r rune) bool {
		return r < '0' || r > '9'
	}) {
		if len(token) == 6 {
			return token
		}
	}
	return ""
}

func TestPasswordlessEmailAndSMSOTPLoginAlwaysEnforcesSecondStageMFA(t *testing.T) {
	st := memory.NewStore()
	mailer := &captureMailer{}
	smsSender := &captureSMSSender{}
	cfg := config.Default()
	_ = st.UpsertSettings(map[string]string{
		"enable_email_otp_login":                  "true",
		"enable_phone_verification":               "true",
		"sms_provider":                            "smsbao",
		"smtp_verification_code_cooldown_seconds": "0",
	})

	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
		Mail:  mailer,
		SMS:   smsSender,
	}
	settingsSvc := settings.New(d)
	authSvc := auth.New(d, audit.New(d), settingsSvc, nil)

	hashed, _ := security.HashPassword("StrongPass123!")
	now := time.Now().UTC()
	user := domain.User{
		ID:            "usr_mfa_otp",
		Email:         "alice@example.com",
		EmailVerified: true,
		Phone:         "13800138001",
		DisplayName:   "Alice",
		Password:      hashed,
		Role:          domain.RoleUser,
		Status:        domain.UserActive,
		MFAEnabled:    true,
		MFAMethod:     "email",
		AuthVersion:   1,
		CreatedAt:     now,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	// Case 1: Same-channel Email OTP login with Email MFA enabled MUST still issue 2nd-stage mfa_login challenge.
	_ = st.SaveEmailVerificationCode(domain.EmailVerificationCode{
		ID:        "evc_login_1",
		Email:     user.Email,
		Purpose:   "login",
		Code:      "111222",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	})
	res1, err := authSvc.LoginWithOTPWithRisk(user.Email, "111222", "198.51.100.10", "dev_1", riskservice.ClientInfo{})
	if err != nil {
		t.Fatalf("email otp login stage 1 failed: %v", err)
	}
	if !res1.RequiresMFA || res1.ChallengeToken == "" || res1.Session.Token != "" {
		t.Fatalf("expected same-channel email OTP login to require 2nd-stage MFA challenge, got %+v", res1)
	}
	mfaEmailCode := extractSixDigitCode(mailer.lastBody)
	if mfaEmailCode == "" {
		t.Fatalf("expected 2nd-stage MFA email code to be sent, body=%q", mailer.lastBody)
	}
	completed1, err := authSvc.CompletePasswordLoginMFA(res1.ChallengeToken, mfaEmailCode, "198.51.100.10", "dev_1")
	if err != nil {
		t.Fatalf("complete email MFA after email OTP login failed: %v", err)
	}
	if completed1.Session.Token == "" || !authutil.IsMultiFactorOrPasskeyACR(completed1.Session.ACR) {
		t.Fatalf("expected multi-factor ACR session after MFA completion, got token=%q acr=%q", completed1.Session.Token, completed1.Session.ACR)
	}

	// Case 2: Same-channel SMS OTP login with SMS MFA enabled MUST also issue 2nd-stage mfa_login challenge.
	user.MFAMethod = "sms"
	_ = st.UpdateUser(user)
	_ = st.SaveSMSVerificationCode(domain.SMSVerificationCode{
		ID:        "svc_login_1",
		Phone:     user.Phone,
		Purpose:   "login",
		Code:      "333444",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	})
	res2, err := authSvc.LoginWithPhoneOTPWithRisk(user.Phone, "333444", "198.51.100.11", "dev_2", riskservice.ClientInfo{})
	if err != nil {
		t.Fatalf("sms otp login stage 1 failed: %v", err)
	}
	if !res2.RequiresMFA || res2.ChallengeToken == "" || res2.Session.Token != "" {
		t.Fatalf("expected same-channel SMS OTP login to require 2nd-stage MFA challenge, got %+v", res2)
	}
	if smsSender.lastCode == "" {
		t.Fatalf("expected 2nd-stage MFA SMS code to be sent")
	}
	completed2, err := authSvc.CompletePasswordLoginMFA(res2.ChallengeToken, smsSender.lastCode, "198.51.100.11", "dev_2")
	if err != nil {
		t.Fatalf("complete SMS MFA after SMS OTP login failed: %v", err)
	}
	if completed2.Session.Token == "" || !authutil.IsMultiFactorOrPasskeyACR(completed2.Session.ACR) {
		t.Fatalf("expected multi-factor ACR session after SMS MFA completion, got token=%q acr=%q", completed2.Session.Token, completed2.Session.ACR)
	}
}

func TestPasskeyMFAExemptionAndAuthInvalidationPreservesPasskeys(t *testing.T) {
	st := memory.NewStore()
	now := time.Now().UTC()
	user := domain.User{
		ID:            "usr_passkey_only",
		Email:         "passkey@example.com",
		EmailVerified: true,
		DisplayName:   "Passkey User",
		Role:          domain.RoleUser,
		Status:        domain.UserActive,
		MFAEnabled:    false,
		AuthVersion:   1,
		CreatedAt:     now,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := st.CreatePasskey(domain.Passkey{
		ID:             "pk_1",
		UserID:         user.ID,
		Name:           "YubiKey",
		CredentialID:   "cred_abc",
		CredentialJSON: `{"id":"cred_abc"}`,
		CreatedAt:      now,
		UpdatedAt:      now,
	}); err != nil {
		t.Fatalf("create passkey: %v", err)
	}

	// Passkey login (urn:mysso:acr:passkey) satisfies Org RequireMFA without Email/SMS MFA enabled
	if !authutil.SessionSatisfiesOrgMFA(st, user, "urn:mysso:acr:passkey") {
		t.Fatalf("expected Passkey session ACR to satisfy Org RequireMFA")
	}
	// Single-factor OTP session on the same user MUST NOT satisfy Org RequireMFA
	if authutil.SessionSatisfiesOrgMFA(st, user, "urn:mysso:acr:otp") {
		t.Fatalf("expected single-factor OTP session ACR NOT to satisfy Org RequireMFA")
	}

	// Auth invalidation (e.g. password reset) MUST preserve registered Passkeys while revoking sessions
	_ = st.CreateSession(domain.Session{
		Token:           "sess_1",
		UserID:          user.ID,
		ACR:             "urn:mysso:acr:passkey",
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(time.Hour),
	})
	user.AuthVersion++
	if err := st.UpdateUserAndInvalidateAuth(user); err != nil {
		t.Fatalf("UpdateUserAndInvalidateAuth: %v", err)
	}
	if _, sErr := st.GetSession("sess_1"); sErr == nil {
		t.Fatalf("expected session to be invalidated")
	}
	passkeys, err := st.ListPasskeysByUser(user.ID)
	if err != nil || len(passkeys) != 1 {
		t.Fatalf("expected Passkey credential to be preserved across UpdateUserAndInvalidateAuth, got len=%d err=%v", len(passkeys), err)
	}
}

func TestSSRFAndSendLogOTPRedactionGuards(t *testing.T) {
	unsafeTargets := []string{
		"http://127.0.0.1:8080/sms",
		"http://localhost/sms",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/internal",
		"https://192.168.1.10/api",
	}
	for _, u := range unsafeTargets {
		if _, err := notify.ValidateSafeSMSAPIBase(u); err == nil {
			t.Fatalf("expected ValidateSafeSMSAPIBase to block unsafe target %q", u)
		}
	}

	masked := deps.RedactVerificationCodes("Your MySSO login code is 849201, valid for 10 minutes.")
	if strings.Contains(masked, "849201") || !strings.Contains(masked, "******") {
		t.Fatalf("expected 6-digit OTP to be redacted in send log content, got %q", masked)
	}
}

func TestUnifiedPhoneVerificationMasterSwitchAndEmailFallback(t *testing.T) {
	st := memory.NewStore()
	_ = st.UpsertSettings(map[string]string{
		"smtp_verification_code_cooldown_seconds": "0",
		"enable_phone_verification":               "false",
		"sms_provider":                            "disabled",
	})

	mailer := &captureMailer{}
	smsSender := &captureSMSSender{}
	cfg := config.Config{
		OIDC: config.OIDCConfig{
			FirstPartyClientSecret: "test-fp-secret",
		},
	}
	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
		Mail:  mailer,
		SMS:   smsSender,
	}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	userSvc := userservice.New(d, auditSvc, settingsSvc)
	authSvc := auth.New(d, auditSvc, settingsSvc, userSvc)

	// 1. Enabling phone verification when sms_provider is disabled must be rejected.
	sys, err := settingsSvc.GetSystemSettings()
	if err != nil {
		t.Fatalf("GetSystemSettings: %v", err)
	}
	sys.SMSProvider = "disabled"
	sys.EnablePhoneVerification = true
	if err := settingsSvc.UpdateSystemSettingsWithPrivilege(sys, true); err == nil {
		t.Fatalf("expected enabling phone verification without SMS provider to fail")
	}
	// Re-attach mock senders after settings check.
	d.Mail = mailer
	d.SMS = smsSender

	// 2. Legacy user with MFAMethod == "sms" automatically degrades to email MFA when phone verification is disabled.
	passHash, _ := security.HashPassword("Password123!")
	user := domain.User{
		ID:            "u_legacy_sms_mfa",
		Email:         "legacy-sms@example.com",
		EmailVerified: true,
		Phone:         "13800138999",
		Password:      passHash,
		Role:          domain.RoleUser,
		AccountType:   domain.AccountTypePersonal,
		Status:        domain.UserActive,
		MFAEnabled:    true,
		MFAMethod:     "sms",
		CreatedAt:     time.Now().UTC(),
	}
	_ = st.CreateUser(user)

	loginRes, err := authSvc.StartPasswordLoginWithRisk(user.Email, "Password123!", "198.51.100.30", "dev-1", nil, riskservice.ClientInfo{}, auth.PasswordLoginRiskOptions{})
	if err != nil {
		t.Fatalf("login for legacy SMS MFA user failed: %v", err)
	}
	if !loginRes.RequiresMFA || loginRes.MFAMethod != "email" {
		t.Fatalf("expected legacy SMS MFA user to degrade to email MFA, got method=%q requiresMFA=%v", loginRes.MFAMethod, loginRes.RequiresMFA)
	}
	if smsSender.lastPhone != "" || mailer.lastTo != user.Email {
		t.Fatalf("expected email code sent and zero SMS sent; sms=%q mail=%q", smsSender.lastPhone, mailer.lastTo)
	}

	// 3. AvailableMFAEnrollmentMethods excludes "sms" when phone verification is disabled.
	methods := auth.AvailableMFAEnrollmentMethods(user, true, false)
	for _, m := range methods {
		if m == "sms" {
			t.Fatalf("expected sms to be excluded from AvailableMFAEnrollmentMethods when disabled, got %v", methods)
		}
	}

	// 4. Account deletion check requires NO phone code when phone verification is disabled, even with bound phone + legacy sms MFA.
	delCheck, err := userSvc.CheckUserDeletion(user.ID)
	if err != nil {
		t.Fatalf("CheckUserDeletion: %v", err)
	}
	if delCheck.RequirePhoneCode {
		t.Fatalf("expected RequirePhoneCode=false when phone verification is disabled")
	}

	// 5. Sending SMS verification code for delete_account or enabling sms MFA is rejected.
	if _, err := userSvc.SendPhoneVerificationCode(user.ID, user.Phone, "delete_account"); err == nil {
		t.Fatalf("expected SendPhoneVerificationCode(delete_account) to be rejected when disabled")
	}
	if _, _, err := userSvc.SendCurrentMFACode(user.ID, "Password123!", "198.51.100.30", "dev-1", "sms"); err == nil {
		t.Fatalf("expected explicit sms MFA target send to be rejected when disabled")
	}
	// Sending current MFA code (no requestedMethod) for legacy sms MFA user degrades cleanly to email.
	if _, method, err := userSvc.SendCurrentMFACode(user.ID, "Password123!", "198.51.100.30", "dev-1"); err != nil || method != "email" {
		t.Fatalf("expected SendCurrentMFACode to degrade to email, got method=%q err=%v", method, err)
	}
}
