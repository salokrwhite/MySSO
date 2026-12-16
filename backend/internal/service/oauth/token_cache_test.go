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
	"mysso/backend/internal/infra/runtimekv"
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

func TestGatewayTokenCacheOrgIsolationLiveRoleDemotionAndAppEpochInvalidation(t *testing.T) {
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
	oauthSvc := oauth.New(d, auditSvc, settingsSvc, acSvc)
	oauthSvc.SetRBACService(rbacSvc)

	var ownerUser, memberUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
		} else if u.Role == domain.RoleUser {
			memberUser = u
		}
	}

	orgA, err := orgSvc.CreateOrganization(ownerUser.ID, "Gateway Org A", "gw-org-a", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	inv, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgA.ID, ownerUser.ID, memberUser.Email, "", "")
	if err != nil {
		t.Fatalf("invite memberUser: %v", err)
	}
	if _, err := orgSvc.AcceptInvitation(inv.Token, memberUser); err != nil {
		t.Fatalf("accept invitation: %v", err)
	}

	// Bind org_admin role to memberUser
	adminRole, err := st.FindRoleByCode(domain.RoleScopeOrg, orgA.ID, domain.RoleCodeOrgAdmin)
	if err != nil {
		t.Fatalf("find org_admin: %v", err)
	}
	ownerActor := rbacSvc.BuildOrgActor(orgA, ownerUser.ID)
	adminBinding, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectUser, memberUser.ID, adminRole.ID)
	if err != nil {
		t.Fatalf("bind org_admin: %v", err)
	}

	rawSecret := "sec_gateway_test_secret_123456"
	hashedSecret, _ := security.HashPassword(rawSecret)
	app, err := st.CreateApp(domain.ClientApp{
		ID:              "app_gw_1",
		Name:            "Org A Gateway App",
		OwnerUserID:     ownerUser.ID,
		OrgID:           orgA.ID,
		ClientID:        "client_gw_1",
		ClientSecret:    hashedSecret,
		HasClientSecret: true,
		RedirectURIs:    []string{"https://app.orga.io/cb"},
		Scopes:          []string{"openid", "roles"},
		Status:          domain.AppApproved,
		AccessScope:     domain.AppAccessScopeOrgMembers,
		AccessEpoch:     1,
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	// Issue authorization code with "roles" scope ONLY (without "org" scope) to verify org_id is still attached!
	now := time.Now().UTC()
	sess := domain.Session{
		Token:           "sess_gw_1",
		UserID:          memberUser.ID,
		Role:            memberUser.Role,
		ActiveOrgID:     orgA.ID,
		AuthenticatedAt: now,
		ACR:             "urn:mysso:acr:password",
		ExpiresAt:       now.Add(time.Hour),
	}
	_ = st.CreateSession(sess)
	_ = st.SaveConsent(domain.Consent{
		ID:        "con_gw_1",
		UserID:    memberUser.ID,
		ClientID:  app.ClientID,
		AppName:   app.Name,
		Scopes:    []string{"openid", "roles"},
		CreatedAt: now,
	})

	code, err := oauthSvc.GenerateAuthorizationCodeWithPromptContext(
		sess,
		app.ClientID,
		"https://app.orga.io/cb",
		"code",
		"openid roles",
		"st1",
		"n1",
		"",
		"",
		"",
		"",
		"",
		true,
		time.Time{},
	)
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}
	tokResp, err := oauthSvc.ExchangeAuthorizationCode(app.ClientID, rawSecret, code, "https://app.orga.io/cb", "")
	if err != nil {
		t.Fatalf("exchange code: %v", err)
	}
	accessToken, _ := tokResp["access_token"].(string)
	if accessToken == "" {
		t.Fatalf("expected non-empty access_token")
	}

	// 1. ValidateAccessTokenForGateway succeeds, includes org_id claim even when only "roles" scope was requested, and returns org_admin.
	v1, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgA.ID)
	if err != nil || !v1.OrgAuthorized {
		t.Fatalf("validate token 1 failed: err=%v auth=%v", err, v1.OrgAuthorized)
	}
	if v1.Claims["org_id"] != orgA.ID {
		t.Fatalf("expected org_id=%s in access token claims when roles scope requested, got %v", orgA.ID, v1.Claims["org_id"])
	}
	hasAdmin := false
	for _, c := range v1.OrgRoleCodes {
		if c == domain.RoleCodeOrgAdmin {
			hasAdmin = true
		}
	}
	if !hasAdmin {
		t.Fatalf("expected live OrgRoleCodes to contain org_admin, got %v", v1.OrgRoleCodes)
	}

	// 1b. Cross-tenant isolation: Org A token MUST NOT be authorized for Org B gateway even if user is also an Org B member.
	orgB, err := orgSvc.CreateOrganization(ownerUser.ID, "Gateway Org B", "gw-org-b", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgB: %v", err)
	}
	_ = st.UpsertOrgMember(domain.OrgMember{ID: "m_orgb_1", OrgID: orgB.ID, UserID: memberUser.ID, Status: domain.OrgMemberActive})
	vCross, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgB.ID)
	if err == nil && vCross.OrgAuthorized {
		t.Fatalf("expected orgA token to be rejected by orgB gateway")
	}

	// 2. Unbind org_admin -> gateway validation cache MUST immediately evict and return live roles WITHOUT org_admin!
	if err := rbacSvc.UnbindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, adminBinding.ID); err != nil {
		t.Fatalf("unbind org_admin: %v", err)
	}
	v2, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgA.ID)
	if err != nil || !v2.OrgAuthorized {
		t.Fatalf("validate token 2 failed: err=%v", err)
	}
	for _, c := range v2.OrgRoleCodes {
		if c == domain.RoleCodeOrgAdmin {
			t.Fatalf("expected demoted user's live OrgRoleCodes NOT to contain org_admin, got %v", v2.OrgRoleCodes)
		}
	}

	// 3. Confidential client introspection works on warm secret cache and fails immediately on wrong secret.
	intro1, err := oauthSvc.IntrospectWithIP(app.ClientID, rawSecret, accessToken, "")
	if err != nil || intro1["active"] != true {
		t.Fatalf("expected active introspection, got err=%v res=%v", err, intro1)
	}
	if _, err := oauthSvc.IntrospectWithIP(app.ClientID, "wrong_secret", accessToken, ""); err == nil {
		t.Fatalf("expected wrong client_secret to fail introspection")
	}

	// 4. Bumping app AccessEpoch in O(1) + gateway_app invalidation immediately invalidates existing accessToken!
	if err := st.BumpAppsAccessEpoch([]string{app.ID}, time.Now().UTC()); err != nil {
		t.Fatalf("bump app access epoch: %v", err)
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)

	if _, err := oauthSvc.ValidateAccessTokenForGateway(accessToken, orgA.ID); err == nil {
		t.Fatalf("expected accessToken with pre-epoch app_ver to be rejected immediately after BumpAppsAccessEpoch")
	}
	intro2, err := oauthSvc.IntrospectWithIP(app.ClientID, rawSecret, accessToken, "")
	if err != nil || intro2["active"] != false {
		t.Fatalf("expected introspection active=false after BumpAppsAccessEpoch, got err=%v res=%v", err, intro2)
	}
}
