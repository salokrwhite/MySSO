package auth_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/deps"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	userservice "mysso/backend/internal/service/user"
	"mysso/backend/internal/store/memory"
)

func extractMagicTokenFromBody(t *testing.T, body string) string {
	t.Helper()
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "/login/magic?") {
			parsed, err := url.Parse(line)
			if err != nil {
				t.Fatalf("parse magic link url %q: %v", line, err)
			}
			tok := parsed.Query().Get("magic_token")
			if tok != "" {
				return tok
			}
		}
	}
	t.Fatalf("magic_token not found in email body:\n%s", body)
	return ""
}

func TestMagicLinkAndTOTPEndToEnd(t *testing.T) {
	st := memory.NewStore()
	_ = st.UpsertSettings(map[string]string{
		"smtp_verification_code_cooldown_seconds": "0",
		"enable_magic_link_login":                 "true",
		"magic_link_ttl_minutes":                  "10",
		"enable_totp_mfa":                         "true",
		"frontend_base_url":                       "https://account.example.com",
	})

	mailer := &captureMailer{}
	cfg := config.Config{
		HTTP: config.HTTPConfig{
			FrontendBase:       "https://account.example.com",
			DeviceCookieSecret: "test-secret-material-for-totp-box",
		},
		OIDC: config.OIDCConfig{
			FirstPartyClientSecret: "test-fp-secret",
		},
	}
	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
		Mail:  mailer,
		SMS:   &captureSMSSender{},
	}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	userSvc := userservice.New(d, auditSvc, settingsSvc)
	authSvc := auth.New(d, auditSvc, settingsSvc, userSvc)

	// 1. Anti-enumeration: non-existent email returns synthetic poll_token & verify_code without sending mail,
	// and polling it remains indistinguishable "pending".
	unknownRes, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:     "nobody@example.com",
		IP:        "127.0.0.1",
		DeviceID:  "dev-unknown",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0) Chrome/120.0",
	})
	if err != nil {
		t.Fatalf("SendMagicLink unknown email failed: %v", err)
	}
	if mailer.lastTo != "" {
		t.Fatalf("expected no email sent for unknown address, got %s", mailer.lastTo)
	}
	if unknownRes.PollToken == "" || len(unknownRes.VerifyCode) != 7 {
		t.Fatalf("expected synthetic poll_token and 7-digit verify_code for anti-enumeration, got %+v", unknownRes)
	}
	unknownPoll, err := authSvc.PollMagicLinkWithRisk(unknownRes.PollToken, "127.0.0.1", "dev-unknown", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || unknownPoll.Status != "pending" {
		t.Fatalf("expected synthetic poll token to report pending, got status=%q err=%v", unknownPoll.Status, err)
	}
	// Anti-enumeration device binding: polling a synthetic token with wrong device_id must fail identically to a real token.
	if _, err := authSvc.PollMagicLinkWithRisk(unknownRes.PollToken, "127.0.0.1", "dev-other", riskservice.ClientInfo{ClientType: "web"}); err == nil {
		t.Fatalf("expected mismatched device_id on synthetic poll token to fail identically")
	}

	// 2. Origin-bound approval flow: Browser A sends -> Browser B inspects & approves -> Browser A polls & claims session!
	sendRes, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:     "user@example.com",
		Locale:    "en-US",
		OIDCQuery: "client_id=Cloudreve&state=abc123&evil_param=dropme",
		IP:        "203.0.113.10",
		DeviceID:  "dev-browser-A",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/125.0.0.0 Safari/537.36",
	})
	if err != nil {
		t.Fatalf("SendMagicLink valid user failed: %v", err)
	}
	if mailer.lastTo != "user@example.com" {
		t.Fatalf("expected email to user@example.com, got %s", mailer.lastTo)
	}
	if strings.Contains(mailer.lastBody, "evil_param") {
		t.Fatalf("unexpected unsanitized query param in magic link body: %s", mailer.lastBody)
	}
	if !strings.Contains(mailer.lastBody, "203.0.113.10") || !strings.Contains(mailer.lastBody, sendRes.VerifyCode) {
		t.Fatalf("expected requesting IP and 7-digit verify code in magic link email body, got:\n%s", mailer.lastBody)
	}
	rawToken := extractMagicTokenFromBody(t, mailer.lastBody)

	// Check send log redaction
	sendLogs, _, _ := st.ListEmailSendLogsPaginated(1, 50, "")
	if len(sendLogs) == 0 || strings.Contains(sendLogs[0].Content, rawToken) || !strings.Contains(sendLogs[0].Content, "magic_token=******") {
		t.Fatalf("expected magic_token to be redacted in email send logs, got: %+v", sendLogs)
	}

	// Polling before approval must return pending; polling with wrong device cookie must be rejected.
	prePoll, err := authSvc.PollMagicLinkWithRisk(sendRes.PollToken, "203.0.113.10", "dev-browser-A", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || prePoll.Status != "pending" {
		t.Fatalf("expected pending before approval, got status=%q err=%v", prePoll.Status, err)
	}
	if _, err := authSvc.PollMagicLinkWithRisk(sendRes.PollToken, "198.51.100.77", "dev-attacker-browser", riskservice.ClientInfo{ClientType: "web"}); err == nil {
		t.Fatalf("expected mismatched device_id poll to be rejected")
	}

	// Browser B (phone on different IP) inspects token read-only without consuming.
	inspectRes, err := authSvc.InspectMagicLink(rawToken, "198.51.100.22", "dev-phone-B")
	if err != nil {
		t.Fatalf("InspectMagicLink failed: %v", err)
	}
	if inspectRes.Status != "pending" || inspectRes.VerifyCode != sendRes.VerifyCode || inspectRes.RequestIP != "203.0.113.10" || inspectRes.RequestDevice != "Chrome / Windows" {
		t.Fatalf("unexpected inspect payload: %+v", inspectRes)
	}

	// Browser B approves; second approval attempt must fail.
	if err := authSvc.ApproveMagicLink(rawToken, "198.51.100.22", "dev-phone-B"); err != nil {
		t.Fatalf("ApproveMagicLink failed: %v", err)
	}
	if err := authSvc.ApproveMagicLink(rawToken, "198.51.100.22", "dev-phone-B"); err == nil {
		t.Fatalf("expected second ApproveMagicLink to fail")
	}

	// Browser A claims session on next poll; stolen device still blocked even after approval!
	if _, err := authSvc.PollMagicLinkWithRisk(sendRes.PollToken, "198.51.100.77", "dev-attacker-browser", riskservice.ClientInfo{ClientType: "web"}); err == nil {
		t.Fatalf("expected mismatched device_id claim after approval to be rejected")
	}
	pollRes, err := authSvc.PollMagicLinkWithRisk(sendRes.PollToken, "203.0.113.10", "dev-browser-A", riskservice.ClientInfo{ClientType: "web"})
	if err != nil {
		t.Fatalf("PollMagicLinkWithRisk failed: %v", err)
	}
	if pollRes.Status != "completed" || pollRes.Login == nil || pollRes.Login.Session.Token == "" || pollRes.Login.Session.ACR != "urn:mysso:acr:magic-link" {
		t.Fatalf("unexpected magic link poll completion: %+v", pollRes)
	}
	if !strings.Contains(pollRes.Login.OIDCQuery, "client_id=Cloudreve") || strings.Contains(pollRes.Login.OIDCQuery, "evil_param") {
		t.Fatalf("unexpected returned OIDCQuery: %q", pollRes.Login.OIDCQuery)
	}
	// Second poll after consumption must return expired (single-use atomic claim).
	secondPoll, err := authSvc.PollMagicLinkWithRisk(sendRes.PollToken, "203.0.113.10", "dev-browser-A", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || secondPoll.Status != "expired" || secondPoll.Login != nil {
		t.Fatalf("expected second poll after claim to return expired, got %+v err=%v", secondPoll, err)
	}

	// 2b. Reject flow: Browser B rejects -> Browser A immediately sees "rejected" and cannot claim.
	mailer.lastBody = ""
	rejSend, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:    "user@example.com",
		IP:       "203.0.113.10",
		DeviceID: "dev-browser-A",
	})
	if err != nil {
		t.Fatalf("SendMagicLink for reject flow failed: %v", err)
	}
	rejToken := extractMagicTokenFromBody(t, mailer.lastBody)
	if err := authSvc.RejectMagicLink(rejToken, "198.51.100.22", "dev-phone-B"); err != nil {
		t.Fatalf("RejectMagicLink failed: %v", err)
	}
	rejPoll, err := authSvc.PollMagicLinkWithRisk(rejSend.PollToken, "203.0.113.10", "dev-browser-A", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || rejPoll.Status != "rejected" || rejPoll.Login != nil {
		t.Fatalf("expected rejected status on Browser A poll, got %+v err=%v", rejPoll, err)
	}

	// 3. Admin account TOTP 2FA enrollment + recovery codes + TOTP replay protection + Origin-bound Magic Link + TOTP 2-stage login!
	adminUser, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail admin: %v", err)
	}
	setupPayload, err := userSvc.BeginTOTPSetup(adminUser.ID, "Password123!", "127.0.0.1", "dev-admin")
	if err != nil {
		t.Fatalf("BeginTOTPSetup for admin failed: %v", err)
	}
	firstTOTP, _, err := crypto.GenerateTOTPCodeAt(setupPayload.Secret, time.Now().UTC())
	if err != nil {
		t.Fatalf("GenerateTOTPCodeAt: %v", err)
	}
	updatedAdmin, recoveryCodes, err := userSvc.UpdateUserMFAWithTOTP(
		adminUser.ID,
		true,
		"totp",
		"Password123!",
		"",
		firstTOTP,
		setupPayload.SetupToken,
		"127.0.0.1",
		"dev-admin",
	)
	if err != nil {
		t.Fatalf("UpdateUserMFAWithTOTP for admin failed: %v", err)
	}
	if !updatedAdmin.MFAEnabled || updatedAdmin.MFAMethod != "totp" || len(recoveryCodes) != 8 || updatedAdmin.MFARecoveryCodesRemaining != 8 {
		t.Fatalf("unexpected admin TOTP state: mfa=%v method=%s codes=%d rem=%d", updatedAdmin.MFAEnabled, updatedAdmin.MFAMethod, len(recoveryCodes), updatedAdmin.MFARecoveryCodesRemaining)
	}
	if !strings.HasPrefix(updatedAdmin.MFASecret, "enc:v1:") {
		t.Fatalf("expected encrypted MFASecret, got %q", updatedAdmin.MFASecret)
	}

	// Magic Link approval for TOTP-protected admin must require TOTP second factor in Browser A.
	mailer.lastBody = ""
	adminSend, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:    "admin@example.com",
		IP:       "127.0.0.1",
		DeviceID: "dev-admin",
	})
	if err != nil {
		t.Fatalf("SendMagicLink admin: %v", err)
	}
	adminMagicToken := extractMagicTokenFromBody(t, mailer.lastBody)
	if err := authSvc.ApproveMagicLink(adminMagicToken, "198.51.100.5", "dev-admin-phone"); err != nil {
		t.Fatalf("ApproveMagicLink admin: %v", err)
	}
	adminPoll, err := authSvc.PollMagicLinkWithRisk(adminSend.PollToken, "127.0.0.1", "dev-admin", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || adminPoll.Status != "completed" || adminPoll.Login == nil {
		t.Fatalf("PollMagicLinkWithRisk admin: %+v err=%v", adminPoll, err)
	}
	mfaStepRes := *adminPoll.Login
	if !mfaStepRes.RequiresMFA || mfaStepRes.MFAMethod != "totp" || mfaStepRes.ChallengeToken == "" {
		t.Fatalf("expected TOTP MFA challenge after magic link, got %+v", mfaStepRes)
	}

	// Replaying the exact same 30s TOTP step used during enrollment must be rejected!
	if _, err := authSvc.CompletePasswordLoginMFA(mfaStepRes.ChallengeToken, firstTOTP, "127.0.0.1", "dev-admin"); err == nil {
		t.Fatalf("expected replayed TOTP step to be rejected")
	}

	// Using a backup recovery code must succeed once, grant urn:mysso:acr:magic-link+mfa, and decrement remaining codes to 7.
	finalRes, err := authSvc.CompletePasswordLoginMFA(mfaStepRes.ChallengeToken, recoveryCodes[0], "127.0.0.1", "dev-admin")
	if err != nil {
		t.Fatalf("CompletePasswordLoginMFA with recovery code failed: %v", err)
	}
	if finalRes.Session.Token == "" || finalRes.Session.ACR != "urn:mysso:acr:magic-link+mfa" {
		t.Fatalf("unexpected final session after magic-link+totp recovery code: %+v", finalRes.Session)
	}
	reloadedAdmin, _ := st.GetUser(adminUser.ID)
	if reloadedAdmin.MFARecoveryCodesRemaining != 7 {
		t.Fatalf("expected 7 remaining recovery codes, got %d", reloadedAdmin.MFARecoveryCodesRemaining)
	}

	// 4. Managed org account blocked from platform magic link, allowed via org magic link.
	orgPass, _ := security.HashPassword("Password123!")
	org := domain.Organization{
		ID:       "org-magic-1",
		Slug:     "acme",
		Name:     "Acme Corp",
		Status:   domain.OrgStatusActive,
		Settings: domain.DefaultOrgSettings(),
	}
	_ = st.CreateOrganization(org)
	managedUser := domain.User{
		ID:            "managed-u-1",
		Email:         "bob@acme.test",
		EmailVerified: true,
		DisplayName:   "Bob",
		Password:      orgPass,
		Role:          domain.RoleUser,
		AccountType:   domain.AccountTypeManaged,
		HomeOrgID:     org.ID,
		Status:        domain.UserActive,
		CreatedAt:     time.Now().UTC(),
	}
	_ = st.CreateUser(managedUser)
	_ = st.UpsertOrgMember(domain.OrgMember{
		ID:       "mem-1",
		OrgID:    org.ID,
		UserID:   managedUser.ID,
		Status:   domain.OrgMemberActive,
		JoinedAt: time.Now().UTC(),
	})

	mailer.lastTo = ""
	if _, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:    "bob@acme.test",
		IP:       "127.0.0.1",
		DeviceID: "dev-bob",
	}); err != nil {
		t.Fatalf("platform SendMagicLink for managed user returned error: %v", err)
	}
	if mailer.lastTo != "" {
		t.Fatalf("expected platform magic link to silently skip managed user")
	}

	orgSend, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:    "bob@acme.test",
		OrgMode:  "slug",
		OrgSlug:  "acme",
		IP:       "127.0.0.1",
		DeviceID: "dev-bob",
	})
	if err != nil {
		t.Fatalf("org SendMagicLink for managed user failed: %v", err)
	}
	orgToken := extractMagicTokenFromBody(t, mailer.lastBody)
	if err := authSvc.ApproveMagicLink(orgToken, "198.51.100.8", "dev-bob-phone"); err != nil {
		t.Fatalf("ApproveMagicLink org failed: %v", err)
	}
	orgPoll, err := authSvc.PollMagicLinkWithRisk(orgSend.PollToken, "127.0.0.1", "dev-bob", riskservice.ClientInfo{ClientType: "web"})
	if err != nil || orgPoll.Status != "completed" || orgPoll.Login == nil {
		t.Fatalf("PollMagicLinkWithRisk org failed: %+v err=%v", orgPoll, err)
	}
	if orgPoll.Login.Session.ActiveOrgID != org.ID || orgPoll.Login.TargetOrg == nil || orgPoll.Login.TargetOrg.ID != org.ID {
		t.Fatalf("expected active org %s on session, got %+v", org.ID, orgPoll.Login)
	}

	// 5. Security Regression: Consuming a recovery code in UpdateUserPassword must not be resurrected by InvalidateAuthForSecurityEvent.
	if err := userSvc.UpdateUserPassword(adminUser.ID, "Password123!", "NewPassword456!", "127.0.0.1", "dev-admin", recoveryCodes[1]); err != nil {
		t.Fatalf("UpdateUserPassword with recoveryCodes[1] failed: %v", err)
	}
	reloadedAdminAfterPwd, _ := st.GetUser(adminUser.ID)
	if reloadedAdminAfterPwd.MFARecoveryCodesRemaining != 6 {
		t.Fatalf("expected 6 remaining recovery codes after password update, got %d", reloadedAdminAfterPwd.MFARecoveryCodesRemaining)
	}
	if err := userSvc.UpdateUserPassword(adminUser.ID, "NewPassword456!", "AnotherPassword789!", "127.0.0.1", "dev-admin", recoveryCodes[1]); err == nil {
		t.Fatalf("expected replayed recoveryCodes[1] to be rejected after UpdateUserPassword")
	}

	// 6. Security Regression: Delegated non-super-admin cannot hijack SMTP/SMS delivery endpoints.
	sysSettings, err := settingsSvc.GetSystemSettings()
	if err != nil {
		t.Fatalf("GetSystemSettings failed: %v", err)
	}
	hijacked := sysSettings
	hijacked.SMTPHost = "attacker-smtp.evil.example"
	if err := settingsSvc.UpdateSystemSettingsWithPrivilege(hijacked, false); !errors.Is(err, appurl.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when non-super-admin modifies SMTPHost, got: %v", err)
	}

	// 7. Security Regression: Daily email quota shared symmetrically without account enumeration leak on SendMagicLink.
	quotaSettings := sysSettings
	quotaSettings.EmailVerificationCodeDailyLimit = 1
	if err := settingsSvc.UpdateSystemSettingsWithPrivilege(quotaSettings, true); err != nil {
		t.Fatalf("UpdateSystemSettingsWithPrivilege for daily quota failed: %v", err)
	}
	d.Mail = mailer
	mailer.lastTo = ""
	if _, err := authSvc.SendMagicLink(auth.SendMagicLinkInput{
		Email:    "user@example.com",
		IP:       "127.0.0.1",
		DeviceID: "dev-browser-A",
	}); err != nil {
		t.Fatalf("expected SendMagicLink on quota-exhausted account to return nil (anti-enumeration), got: %v", err)
	}
	if mailer.lastTo != "" {
		t.Fatalf("expected no email sent when daily quota is exhausted, got %s", mailer.lastTo)
	}
	if _, err := authSvc.SendEmailVerificationCode("user@example.com", "login", "zh-CN"); err == nil {
		t.Fatalf("expected SendEmailVerificationCode to enforce shared daily limit after magic link send")
	}
}
