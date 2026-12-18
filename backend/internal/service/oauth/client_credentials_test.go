package oauth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/oauth"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestOrgM2MOmittedScopeIntersectionAndIntrospect(t *testing.T) {
	st := memory.NewStore()
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privKey),
	})
	cfg := config.Default()
	cfg.OIDC.Issuer = "http://localhost:8080"
	cfg.OIDC.DefaultAudience = "mysso-resource"
	cfg.OIDC.AccessTokenTTL = 15 * time.Minute
	jwtMgr, err := crypto.NewJWTManager(cfg.OIDC.Issuer, "test-kid", string(privPEM), "", nil, nil)
	if err != nil {
		t.Fatalf("new jwt manager: %v", err)
	}

	d := &deps.Deps{
		Cfg:   &cfg,
		Store: st,
		JWT:   jwtMgr,
	}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	acSvc := accesscontrol.New(d)
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)
	oauthSvc := oauth.New(d, auditSvc, settingsSvc, acSvc)
	oauthSvc.SetRBACService(rbacSvc)

	var ownerUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
			break
		}
	}
	orgA, err := orgSvc.CreateOrganization(ownerUser.ID, "M2M Org", "m2m-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}

	const apiIdentifier = "https://api.m2m-org.example/orders"
	if err := st.UpsertAPIResource(domain.APIResource{
		ID:         "res_orders_1",
		OrgID:      orgA.ID,
		Identifier: apiIdentifier,
		Name:       "Orders API",
		Scopes:     []string{"orders:read", "orders:write"},
		Enabled:    true,
	}); err != nil {
		t.Fatalf("upsert api resource: %v", err)
	}

	rawSecret := "sec_m2m_test_secret_1234567890ab"
	hashedSecret, err := security.HashPassword(rawSecret)
	if err != nil {
		t.Fatalf("hash secret: %v", err)
	}
	if _, err := st.CreateApp(domain.ClientApp{
		ID:               "app_m2m_1",
		Name:             "Pure M2M Org App",
		OwnerUserID:      ownerUser.ID,
		OrgID:            orgA.ID,
		ClientID:         "client_m2m_1",
		ClientSecret:     hashedSecret,
		HasClientSecret:  true,
		GrantTypes:       []string{"client_credentials"},
		AllowedAudiences: []string{apiIdentifier},
		Scopes:           []string{"orders:read", "orders:write", "extra:unused"},
		Status:           domain.AppApproved,
		AccessScope:      domain.AppAccessScopeOrgMembers,
		AccessEpoch:      1,
	}); err != nil {
		t.Fatalf("create m2m app: %v", err)
	}

	otherSecret := "sec_other_client_secret_12345678"
	otherHash, _ := security.HashPassword(otherSecret)
	if _, err := st.CreateApp(domain.ClientApp{
		ID:              "app_m2m_other",
		Name:            "Other Org App",
		OwnerUserID:     ownerUser.ID,
		OrgID:           orgA.ID,
		ClientID:        "client_m2m_other",
		ClientSecret:    otherHash,
		HasClientSecret: true,
		GrantTypes:      []string{"client_credentials"},
		Scopes:          []string{"orders:read"},
		Status:          domain.AppApproved,
		AccessScope:     domain.AppAccessScopeOrgMembers,
		AccessEpoch:     1,
	}); err != nil {
		t.Fatalf("create other app: %v", err)
	}

	// 1. Omitted scope must NOT default to "openid"; it must grant app.Scopes ∩ apiResource.Scopes.
	tokRes, err := oauthSvc.ExchangeClientCredentialsWithContext("client_m2m_1", rawSecret, "", apiIdentifier, "127.0.0.1")
	if err != nil {
		t.Fatalf("ExchangeClientCredentials with empty scope failed: %v", err)
	}
	if gotScope, _ := tokRes["scope"].(string); gotScope != "orders:read orders:write" {
		t.Fatalf("expected intersection scope %q, got %q", "orders:read orders:write", gotScope)
	}
	if gotAud, _ := tokRes["audience"].(string); gotAud != apiIdentifier {
		t.Fatalf("expected audience %q, got %q", apiIdentifier, gotAud)
	}
	accessToken, _ := tokRes["access_token"].(string)
	if accessToken == "" {
		t.Fatalf("expected non-empty access_token")
	}

	// 2. Introspecting the org-scoped M2M token with its owning org app must return active: true.
	intro, err := oauthSvc.IntrospectWithIP("client_m2m_1", rawSecret, accessToken, "127.0.0.1")
	if err != nil {
		t.Fatalf("IntrospectWithIP failed: %v", err)
	}
	if active, _ := intro["active"].(bool); !active {
		t.Fatalf("expected active=true for owning org M2M client, got: %+v", intro)
	}
	if tokenUse, _ := intro["token_use"].(string); tokenUse != "client_credentials" {
		t.Fatalf("expected token_use=client_credentials, got %q", tokenUse)
	}
	if aud, _ := intro["aud"].(string); aud != apiIdentifier {
		t.Fatalf("expected aud=%q, got %q", apiIdentifier, aud)
	}

	// 3. Cross-client introspection must remain rejected (active: false).
	otherIntro, err := oauthSvc.IntrospectWithIP("client_m2m_other", otherSecret, accessToken, "127.0.0.1")
	if err != nil {
		t.Fatalf("cross-client IntrospectWithIP unexpected err: %v", err)
	}
	if active, _ := otherIntro["active"].(bool); active {
		t.Fatalf("expected active=false for cross-client introspection, got: %+v", otherIntro)
	}
}
