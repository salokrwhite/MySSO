package admin

import (
	"strings"
	"testing"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestResetAdminOwnedAppSecretStoresHashAndReturnsRawSecret(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	svc := New(&deps.Deps{Store: st, Cfg: &cfg}, nil)

	adminUser, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	oldHash, err := security.HashPassword("old-secret")
	if err != nil {
		t.Fatalf("hash old secret: %v", err)
	}
	app, err := st.CreateApp(domain.ClientApp{
		ID:              "app_admin_reset",
		Name:            "Admin App",
		OwnerUserID:     adminUser.ID,
		ClientID:        "client_admin_reset",
		ClientSecret:    oldHash,
		HasClientSecret: true,
		Status:          domain.AppApproved,
		RedirectURIs:    []string{"https://example.com/cb"},
		Scopes:          []string{"openid"},
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	updated, rawSecret, err := svc.ResetAdminOwnedAppSecret(adminUser.ID, app.ID)
	if err != nil {
		t.Fatalf("ResetAdminOwnedAppSecret: %v", err)
	}
	if !strings.HasPrefix(rawSecret, "sec_") {
		t.Fatalf("expected sec_ prefix on raw secret, got %q", rawSecret)
	}
	stored, err := st.GetApp(app.ID)
	if err != nil {
		t.Fatalf("get stored app: %v", err)
	}
	if stored.ClientSecret == rawSecret {
		t.Fatalf("expected hashed secret to be persisted, got plaintext")
	}
	if updated.ClientSecret != stored.ClientSecret {
		t.Fatalf("expected returned app to carry persisted hash")
	}
	if !security.VerifyPassword(rawSecret, stored.ClientSecret) {
		t.Fatalf("expected persisted hash to verify raw returned secret")
	}
}
