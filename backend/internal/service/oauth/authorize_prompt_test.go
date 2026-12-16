package oauth_test

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/oauth"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestAuthorizePromptConsentForcesReconfirmation(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	cfg.OIDC.AuthorizationCodeTTL = 5 * time.Minute
	now := time.Now().UTC()

	user := domain.User{
		ID:            "user-prompt-consent",
		Email:         "consent@example.com",
		EmailVerified: true,
		Role:          domain.RoleUser,
		Status:        domain.UserActive,
		AccountType:   domain.AccountTypePersonal,
		CreatedAt:     now,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	app, err := st.CreateApp(domain.ClientApp{
		ID:           "app-prompt-consent",
		Name:         "Third Party App",
		ClientID:     "client-prompt-consent",
		RedirectURIs: []string{"https://app.example.com/callback"},
		Scopes:       []string{"openid", "profile", "email"},
		Status:       domain.AppApproved,
		AccessScope:  domain.AppAccessScopeAllUsers,
		CreatedAt:    now,
	})
	if err != nil {
		t.Fatalf("CreateApp: %v", err)
	}

	// Pre-grant active consent covering openid + profile.
	if err := st.SaveConsent(domain.Consent{
		ID:        "consent-existing",
		UserID:    user.ID,
		ClientID:  app.ClientID,
		Scopes:    []string{"openid", "profile"},
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("SaveConsent: %v", err)
	}

	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
	}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	acSvc := accesscontrol.New(d)
	oauthSvc := oauth.New(d, auditSvc, settingsSvc, acSvc)

	session := domain.Session{
		Token:           "sess-prompt-consent",
		UserID:          user.ID,
		Role:            user.Role,
		AuthenticatedAt: now,
		ACR:             "urn:mysso:acr:pwd",
		ExpiresAt:       now.Add(time.Hour),
	}

	// 1. Without prompt=consent, existing consent allows silent authorization (consentAccepted=false).
	code, err := oauthSvc.GenerateAuthorizationCodeWithPromptContext(
		session, app.ClientID, app.RedirectURIs[0], "code", "openid profile",
		"state1", "", "", "", "", "", "", false, time.Time{},
	)
	if err != nil || code == "" {
		t.Fatalf("expected silent auth without prompt=consent to succeed, got code=%q err=%v", code, err)
	}

	// 2. With prompt=consent and consentAccepted=false, must require consent even though consent exists.
	_, err = oauthSvc.GenerateAuthorizationCodeWithPromptContext(
		session, app.ClientID, app.RedirectURIs[0], "code", "openid profile",
		"state2", "", "", "", "consent", "", "", false, time.Time{},
	)
	if err == nil || err.Error() != "consent_required" {
		t.Fatalf("expected consent_required for prompt=consent with consentAccepted=false, got err=%v", err)
	}

	// 3. With prompt=consent and consentAccepted=true, must succeed.
	code, err = oauthSvc.GenerateAuthorizationCodeWithPromptContext(
		session, app.ClientID, app.RedirectURIs[0], "code", "openid profile",
		"state3", "", "", "", "consent", "", "", true, time.Time{},
	)
	if err != nil || code == "" {
		t.Fatalf("expected prompt=consent with consentAccepted=true to succeed, got code=%q err=%v", code, err)
	}

	// 4. Combining prompt=none with prompt=consent must be rejected per OIDC Core 3.1.2.1.
	_, err = oauthSvc.GenerateAuthorizationCodeWithPromptContext(
		session, app.ClientID, app.RedirectURIs[0], "code", "openid profile",
		"state4", "", "", "", "none consent", "", "", true, time.Time{},
	)
	if err == nil || err.Error() != "prompt none must not be combined with other values" {
		t.Fatalf("expected invalid prompt combination error, got err=%v", err)
	}
}
