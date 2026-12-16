package org_test

import (
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrgLoginPolicyPlatformValidationAndSessionSwitchEnforcement(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	var adminUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			adminUser = u
			break
		}
	}

	orgItem, err := orgSvc.CreateOrganization(adminUser.ID, "Secure Corp", "secure-corp", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}

	// Platform disables QR login and Passkey login.
	if err := st.UpsertSettings(map[string]string{
		"enable_password_login":   "true",
		"enable_magic_link_login": "true",
		"enable_passkey_login":    "false",
		"enable_qr_login":         "false",
	}); err != nil {
		t.Fatalf("set platform settings: %v", err)
	}

	// 1. Enabling QR login while disabled platform-wide MUST be rejected.
	enableQR := orgItem.Settings
	enableQR.EnableQRLogin = true
	if _, err := orgSvc.UpdateOrganization(orgItem.ID, "", "", "", "", &enableQR, ""); err == nil || !strings.Contains(err.Error(), "disabled by platform settings") {
		t.Fatalf("expected enabling qr login when platform disabled to fail, got: %v", err)
	}

	// 2. Disabling both password and magic link (leaving only passkey) MUST be rejected to prevent managed-user cold-start lockout.
	onlyPasskey := orgItem.Settings
	onlyPasskey.EnablePasswordLogin = false
	onlyPasskey.EnableMagicLinkLogin = false
	onlyPasskey.EnablePasskeyLogin = true
	if _, err := orgSvc.UpdateOrganization(orgItem.ID, "", "", "", "", &onlyPasskey, ""); err == nil {
		t.Fatalf("expected disabling both password and magic link to be rejected")
	}

	// 3. Disabling password login while keeping magic link active succeeds.
	magicOnly := orgItem.Settings
	magicOnly.EnablePasswordLogin = false
	magicOnly.EnableMagicLinkLogin = true
	magicOnly.EnablePasskeyLogin = false
	updatedOrg, err := orgSvc.UpdateOrganization(orgItem.ID, "", "", "", "", &magicOnly, "")
	if err != nil {
		t.Fatalf("expected magic-link-only org settings to succeed, got: %v", err)
	}

	// 4. Personal org member with a password session MUST be blocked from switching into magic-link-only org.
	now := time.Now().UTC()
	pwdSession := domain.Session{
		Token:           "sess-pwd-1",
		UserID:          adminUser.ID,
		ACR:             "urn:mysso:acr:password+mfa",
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(time.Hour),
	}
	if err := st.CreateSession(pwdSession); err != nil {
		t.Fatalf("save pwd session: %v", err)
	}
	if _, err := orgSvc.SwitchActiveIdentity(pwdSession.Token, adminUser, updatedOrg.ID); err == nil || !strings.Contains(err.Error(), "not allowed by organization policy") {
		t.Fatalf("expected password session switch into magic-only org to be rejected, got: %v", err)
	}

	// 5. Personal org member with an email-otp session MUST also be blocked.
	otpSession := domain.Session{
		Token:           "sess-otp-1",
		UserID:          adminUser.ID,
		ACR:             "urn:mysso:acr:email-otp",
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(time.Hour),
	}
	if err := st.CreateSession(otpSession); err != nil {
		t.Fatalf("save otp session: %v", err)
	}
	if _, err := orgSvc.SwitchActiveIdentity(otpSession.Token, adminUser, updatedOrg.ID); err == nil || !strings.Contains(err.Error(), "not allowed by organization policy") {
		t.Fatalf("expected email-otp session switch to be rejected, got: %v", err)
	}

	// 6. Personal org member with a magic-link session MUST succeed.
	magicSession := domain.Session{
		Token:           "sess-magic-1",
		UserID:          adminUser.ID,
		ACR:             "urn:mysso:acr:magic-link",
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(time.Hour),
	}
	if err := st.CreateSession(magicSession); err != nil {
		t.Fatalf("save magic session: %v", err)
	}
	if _, err := orgSvc.SwitchActiveIdentity(magicSession.Token, adminUser, updatedOrg.ID); err != nil {
		t.Fatalf("expected magic-link session switch to succeed, got: %v", err)
	}

	// 7. Turning RequireMFA from false -> true MUST revoke existing org refresh tokens.
	rt := domain.RefreshToken{
		Token:     "rt_org_single_factor",
		UserID:    adminUser.ID,
		ClientID:  "test-client",
		OrgID:     updatedOrg.ID,
		Scopes:    []string{"openid"},
		AuthTime:  now,
		ACR:       "urn:mysso:acr:magic-link",
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedAt: now,
	}
	if err := st.SaveRefreshToken(rt); err != nil {
		t.Fatalf("save refresh token: %v", err)
	}
	enableMFA := updatedOrg.Settings
	enableMFA.RequireMFA = true
	if _, err := orgSvc.UpdateOrganization(updatedOrg.ID, "", "", "", "", &enableMFA, ""); err != nil {
		t.Fatalf("enable require_mfa: %v", err)
	}
	loadedRT, err := st.GetRefreshToken(rt.Token)
	if err != nil {
		t.Fatalf("load refresh token: %v", err)
	}
	if !loadedRT.Revoked {
		t.Fatalf("expected existing org refresh token to be revoked when RequireMFA is turned on")
	}
}
