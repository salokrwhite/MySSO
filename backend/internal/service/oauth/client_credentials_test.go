package oauth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/admin"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/oauth"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestClientCredentialsAndGatewayM2MPolicyEnforcement(t *testing.T) {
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
	cfg.OIDC.DefaultAudience = "mysso-api"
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
	adminSvc := admin.New(d, auditSvc)
	oauthSvc := oauth.New(d, auditSvc, settingsSvc, acSvc)
	oauthSvc.SetRBACService(rbacSvc)

	var ownerUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
			break
		}
	}

	orgA, err := orgSvc.CreateOrganization(ownerUser.ID, "M2M Org A", "m2m-org-a", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	orgB, err := orgSvc.CreateOrganization(ownerUser.ID, "M2M Org B", "m2m-org-b", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgB: %v", err)
	}

	// Register orgA API resource and orgB API resource.
	resA, err := adminSvc.UpsertAPIResource(ownerUser.ID, domain.RoleAdmin, admin.UpsertAPIResourceInput{
		OrgID:      orgA.ID,
		Identifier: "https://api.example.com/orders",
		Name:       "Orders API",
		Scopes:     []string{"gateway.read", "orders.write"},
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create resA: %v", err)
	}
	_, err = adminSvc.UpsertAPIResource(ownerUser.ID, domain.RoleAdmin, admin.UpsertAPIResourceInput{
		OrgID:      orgB.ID,
		Identifier: "https://api.example.com/orgb-secret",
		Name:       "OrgB Secret API",
		Scopes:     []string{"gateway.read"},
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create resB: %v", err)
	}

	// Create M2M-only app in orgA (no redirect_uris, no openid scope).
	rawSecret := "sec_m2m_test_secret_123456"
	hashedSecret, _ := security.HashPassword(rawSecret)
	m2mApp, err := st.CreateApp(domain.ClientApp{
		ID:               "app_m2m_a",
		Name:             "Orders Sync Worker",
		OwnerUserID:      ownerUser.ID,
		OrgID:            orgA.ID,
		ClientID:         "client_m2m_a",
		ClientSecret:     hashedSecret,
		HasClientSecret:  true,
		Scopes:           []string{"gateway.read"},
		GrantTypes:       []string{"client_credentials"},
		AllowedAudiences: []string{resA.Identifier},
		Status:           domain.AppApproved,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create m2m app: %v", err)
	}

	// 1. Wrong secret rejected.
	if _, err := oauthSvc.ExchangeClientCredentialsWithContext(m2mApp.ClientID, "wrong_secret", "gateway.read", resA.Identifier, "127.0.0.1"); err == nil {
		t.Fatalf("expected wrong client secret to fail")
	}

	// 2. Unbound / cross-org audience rejected.
	if _, err := oauthSvc.ExchangeClientCredentialsWithContext(m2mApp.ClientID, rawSecret, "gateway.read", "https://api.example.com/orgb-secret", "127.0.0.1"); err == nil {
		t.Fatalf("expected unbound cross-org audience to fail")
	}

	// 3. Valid M2M exchange succeeds.
	tokenResp, err := oauthSvc.ExchangeClientCredentialsWithContext(m2mApp.ClientID, rawSecret, "gateway.read", resA.Identifier, "127.0.0.1")
	if err != nil {
		t.Fatalf("expected valid client_credentials exchange to succeed, got: %v", err)
	}
	accessToken, _ := tokenResp["access_token"].(string)
	if accessToken == "" {
		t.Fatalf("expected non-empty access_token")
	}

	// 4. UserInfo must reject M2M tokens.
	if _, err := oauthSvc.UserInfo(accessToken); err == nil {
		t.Fatalf("expected UserInfo to reject client_credentials token")
	}

	// 5. Gateway token validation succeeds for orgA and rejects orgB.
	valA, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgA.ID)
	if err != nil || !valA.OrgAuthorized {
		t.Fatalf("expected M2M token valid for orgA, got err=%v auth=%v", err, valA.OrgAuthorized)
	}
	if valB, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgB.ID); err == nil && valB.OrgAuthorized {
		t.Fatalf("expected M2M token rejected for orgB")
	}

	// 6. Gateway policy enforcement: allowed_token_types & required_audience.
	_, err = adminSvc.UpsertGatewayPolicyForOrg(orgA.ID, ownerUser.ID, domain.GatewayPolicy{
		Name:              "Orders M2M Only",
		Method:            "POST",
		Path:              "/api/orders/sync",
		Scopes:            []string{"gateway.read"},
		RequiredAudience:  resA.Identifier,
		AllowedTokenTypes: "client_credentials",
		Enabled:           true,
	})
	if err != nil {
		t.Fatalf("upsert m2m policy: %v", err)
	}
	_, err = adminSvc.UpsertGatewayPolicyForOrg(orgA.ID, ownerUser.ID, domain.GatewayPolicy{
		Name:              "User Profile Only",
		Method:            "GET",
		Path:              "/api/user/profile",
		AllowedTokenTypes: "user",
		Enabled:           true,
	})
	if err != nil {
		t.Fatalf("upsert user-only policy: %v", err)
	}

	decM2M := adminSvc.EvaluateGatewayRequestForOrg(orgA.ID, "POST", "/api/orders/sync", valA.Claims)
	if !decM2M.Allowed {
		t.Fatalf("expected M2M token allowed on M2M policy, got reason=%s", decM2M.Reason)
	}

	decUserOnly := adminSvc.EvaluateGatewayRequestForOrg(orgA.ID, "GET", "/api/user/profile", valA.Claims)
	if decUserOnly.Allowed || !strings.Contains(decUserOnly.Reason, "token type") {
		t.Fatalf("expected M2M token rejected on user-only policy, got allowed=%v reason=%s", decUserOnly.Allowed, decUserOnly.Reason)
	}

	// 7. Bumping app epoch + publishing invalidation immediately invalidates M2M token at gateway.
	_ = st.BumpAppsAccessEpoch([]string{m2mApp.ID}, time.Now().UTC().Add(time.Second))
	runtimekv.Default().PublishInvalidation("gateway_app", m2mApp.ClientID)
	if _, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgA.ID); err == nil {
		t.Fatalf("expected M2M token invalidated after app epoch bump")
	}
}
