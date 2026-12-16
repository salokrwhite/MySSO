package auth_test

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/passwordpolicy"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func newTestAuthService(t *testing.T) (*memory.MemoryStore, *auth.Service) {
	t.Helper()
	st := memory.NewStore()
	cfg := &config.Config{}
	d := &deps.Deps{Store: st, Cfg: cfg}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	authSvc := auth.New(d, auditSvc, settingsSvc, nil)
	return st, authSvc
}

func TestForcedPasswordChangeLoginFlow(t *testing.T) {
	st, authSvc := newTestAuthService(t)

	initialPwd := "InitPass123!"
	hash, _ := security.HashPassword(initialPwd)
	now := time.Now().UTC()
	user := domain.User{
		ID:                "usr_force_pwd",
		Email:             "forcepwd@example.com",
		EmailVerified:     true,
		DisplayName:       "Force Pwd",
		Password:          hash,
		PasswordChangedAt: &now,
		Role:              domain.RoleUser,
		AccountType:       domain.AccountTypePersonal,
		Status:            domain.UserActive,
		AuthVersion:       1,
		CreatedAt:         now,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := st.UpsertUserSecurityPolicy(domain.UserSecurityPolicy{
		UserID:                       user.ID,
		ForcePasswordChangeNextLogin: true,
		LoginStepUpMode:              domain.LoginStepUpModeNone,
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}

	// 1. Password login must intercept and NOT issue a session
	res, err := authSvc.StartPasswordLoginWithRisk(user.Email, initialPwd, "127.0.0.1", "dev1", nil, riskservice.ClientInfo{}, auth.PasswordLoginRiskOptions{})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if !res.RequiresPasswordChange || res.PasswordChangeChallengeToken == "" || res.PasswordChangeReason != "forced" {
		t.Fatalf("expected forced password change challenge, got %+v", res)
	}
	if res.Session.Token != "" {
		t.Fatalf("must not issue session before password change")
	}

	// 2. Inspect challenge info
	info, err := authSvc.GetPasswordChangeChallengeInfo(res.PasswordChangeChallengeToken)
	if err != nil {
		t.Fatalf("get info: %v", err)
	}
	if info.Reason != "forced" || info.MaskedEmail == "" {
		t.Fatalf("unexpected challenge info: %+v", info)
	}

	// 3. Reusing current password must fail
	if _, err := authSvc.CompletePasswordChangeChallenge(res.PasswordChangeChallengeToken, initialPwd, "127.0.0.1", "dev1"); err == nil {
		t.Fatalf("expected reusing current password to fail")
	}

	// 4. Setting a new password succeeds, clears policy, issues session
	newPwd := "NewStrongPass456!"
	completeRes, err := authSvc.CompletePasswordChangeChallenge(res.PasswordChangeChallengeToken, newPwd, "127.0.0.1", "dev1")
	if err != nil {
		t.Fatalf("complete password change: %v", err)
	}
	if completeRes.Session.Token == "" || completeRes.RequiresPasswordChange {
		t.Fatalf("expected valid session after password change, got %+v", completeRes)
	}

	// 5. Replaying consumed challenge token must fail
	if _, err := authSvc.CompletePasswordChangeChallenge(res.PasswordChangeChallengeToken, "AnotherPass789!", "127.0.0.1", "dev1"); err == nil {
		t.Fatalf("expected replayed challenge token to fail")
	}

	// 6. Policy flag must be cleared
	pol, err := st.GetUserSecurityPolicy(user.ID)
	if err != nil || pol.ForcePasswordChangeNextLogin {
		t.Fatalf("expected ForcePasswordChangeNextLogin cleared, got %+v err=%v", pol, err)
	}
}

func TestPasswordExpirationAndPasswordlessBypass(t *testing.T) {
	st, authSvc := newTestAuthService(t)

	if err := st.UpsertSettings(map[string]string{
		"password_max_age_days": "30",
	}); err != nil {
		t.Fatalf("upsert settings: %v", err)
	}

	pwd := "OldPassword123!"
	hash, _ := security.HashPassword(pwd)
	expiredAt := time.Now().UTC().Add(-40 * 24 * time.Hour)
	user := domain.User{
		ID:                "usr_exp_pwd",
		Email:             "expired@example.com",
		EmailVerified:     true,
		DisplayName:       "Expired User",
		Password:          hash,
		PasswordChangedAt: &expiredAt,
		Role:              domain.RoleUser,
		AccountType:       domain.AccountTypePersonal,
		Status:            domain.UserActive,
		AuthVersion:       1,
		CreatedAt:         expiredAt,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	passwordpolicy.RecordPasswordHistory(st, user.ID, hash, 3)

	// Password login -> intercepted as expired
	res, err := authSvc.StartPasswordLoginWithRisk(user.Email, pwd, "127.0.0.1", "dev1", nil, riskservice.ClientInfo{}, auth.PasswordLoginRiskOptions{})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if !res.RequiresPasswordChange || res.PasswordChangeReason != "expired" || res.PasswordMaxAgeDays != 30 {
		t.Fatalf("expected expired password change challenge, got %+v", res)
	}

	// Passwordless login (e.g. passkey) -> NOT blocked by password expiration
	passkeyRes, err := authSvc.ContinuePostAuthenticationWithOrgAndRisk(user, "127.0.0.1", "passkey", "urn:mysso:acr:passkey", "", false, riskservice.ClientInfo{})
	if err != nil {
		t.Fatalf("passkey post-auth failed: %v", err)
	}
	if passkeyRes.RequiresPasswordChange || passkeyRes.Session.Token == "" {
		t.Fatalf("expected passwordless login to succeed without password change, got %+v", passkeyRes)
	}
}

func TestSMSOnlyStepUpFallsBackToEmailWhenNoPhoneBound(t *testing.T) {
	st, authSvc := newTestAuthService(t)
	if err := st.UpsertSettings(map[string]string{
		"enable_phone_verification": "true",
		"sms_provider":              "aliyun",
	}); err != nil {
		t.Fatalf("upsert settings: %v", err)
	}

	pwd := "StrongPass123!"
	hash, _ := security.HashPassword(pwd)
	now := time.Now().UTC()
	user := domain.User{
		ID:                "usr_sms_fallback",
		Email:             "nophone@example.com",
		EmailVerified:     true,
		Phone:             "",
		DisplayName:       "No Phone",
		Password:          hash,
		PasswordChangedAt: &now,
		Role:              domain.RoleUser,
		AccountType:       domain.AccountTypePersonal,
		Status:            domain.UserActive,
		AuthVersion:       1,
		CreatedAt:         now,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := st.UpsertUserSecurityPolicy(domain.UserSecurityPolicy{
		UserID:          user.ID,
		LoginStepUpMode: domain.LoginStepUpModeSMS,
		CreatedAt:       now,
		UpdatedAt:       now,
	}); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}

	res, err := authSvc.StartPasswordLoginWithRisk(user.Email, pwd, "127.0.0.1", "dev1", nil, riskservice.ClientInfo{}, auth.PasswordLoginRiskOptions{})
	if err != nil {
		t.Fatalf("expected graceful fallback to email step-up, got error: %v", err)
	}
	if !res.RequiresStepUpVerification || res.StepUpMode != string(domain.LoginStepUpModeEmail) {
		t.Fatalf("expected email step-up fallback, got %+v", res)
	}
}
