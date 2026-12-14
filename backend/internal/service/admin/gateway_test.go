package admin

import (
	"testing"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func newTestAdminService() *AdminService {
	st := memory.NewStore()
	return New(&deps.Deps{Store: st}, nil)
}

func TestGatewayPolicyMatchingPriority(t *testing.T) {
	svc := newTestAdminService()

	_, err := svc.UpsertGatewayPolicy("admin-1", domain.GatewayPolicy{
		ID:      "p-prefix",
		Name:    "Orders Prefix",
		Method:  "ANY",
		Path:    "/api/orders/*",
		Scopes:  []string{"orders.read"},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert prefix policy: %v", err)
	}
	_, err = svc.UpsertGatewayPolicy("admin-1", domain.GatewayPolicy{
		ID:      "p-exact",
		Name:    "Orders Export Exact",
		Method:  "POST",
		Path:    "/api/orders/export",
		Scopes:  []string{"orders.export"},
		Claims:  []string{"role=admin"},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert exact policy: %v", err)
	}

	// Exact path + exact method wins over prefix wildcard
	decision := svc.EvaluateGatewayRequest("POST", "/api/orders/export?format=csv", map[string]any{
		"sub":   "u1",
		"scope": "openid orders.read",
		"role":  "user",
	})
	if decision.Allowed || decision.PolicyID != "p-exact" {
		t.Fatalf("expected p-exact deny, got %+v", decision)
	}

	// Satisfies exact policy scopes and claim
	decision = svc.EvaluateGatewayRequest("POST", "/api/orders/export", map[string]any{
		"sub":   "u1",
		"scope": "openid orders.export",
		"role":  "admin",
	})
	if !decision.Allowed || decision.PolicyID != "p-exact" {
		t.Fatalf("expected p-exact allow, got %+v", decision)
	}

	// Prefix wildcard matches nested route
	decision = svc.EvaluateGatewayRequest("GET", "/api/orders/123/items", map[string]any{
		"sub":   "u1",
		"scope": "orders.read",
	})
	if !decision.Allowed || decision.PolicyID != "p-prefix" {
		t.Fatalf("expected p-prefix allow, got %+v", decision)
	}
}

func TestGatewayDefaultDenyAndSecret(t *testing.T) {
	svc := newTestAdminService()

	// Secure by default: uninitialized gateway defaults to default_deny=true
	decision := svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if decision.Allowed || decision.Matched {
		t.Fatalf("expected secure default deny on uninitialized gateway, got %+v", decision)
	}

	// Explicitly allow unmatched routes when admin saves default_deny=false
	cfg, err := svc.UpdateGatewayConfig("admin-1", false, "", false)
	if err != nil {
		t.Fatalf("update gateway config to allow: %v", err)
	}
	if cfg.DefaultDeny {
		t.Fatalf("expected default_deny=false after update, got %+v", cfg)
	}
	decision = svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if !decision.Allowed || decision.Matched {
		t.Fatalf("expected allow after explicit default_deny=false, got %+v", decision)
	}

	// Switch back to default deny (whitelist mode) + set shared secret
	cfg, err = svc.UpdateGatewayConfig("admin-1", true, "top-secret-key", false)
	if err != nil {
		t.Fatalf("update gateway config: %v", err)
	}
	if !cfg.DefaultDeny || !cfg.SharedSecretConfigured {
		t.Fatalf("unexpected gateway config: %+v", cfg)
	}

	decision = svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if decision.Allowed || decision.Matched {
		t.Fatalf("expected default deny, got %+v", decision)
	}

	if ok, auth := svc.VerifyGatewaySecretWithStatus("wrong"); ok || auth {
		t.Fatalf("expected wrong secret to fail")
	}
	if ok, auth := svc.VerifyGatewaySecretWithStatus("top-secret-key"); !ok || !auth {
		t.Fatalf("expected valid secret to pass with secretAuthenticated=true")
	}

	// Clear secret
	cfg, err = svc.UpdateGatewayConfig("admin-1", false, "", true)
	if err != nil {
		t.Fatalf("clear gateway secret: %v", err)
	}
	if cfg.SharedSecretConfigured || cfg.DefaultDeny {
		t.Fatalf("expected cleared secret and default_deny=false, got %+v", cfg)
	}
	if ok, auth := svc.VerifyGatewaySecretWithStatus(""); !ok || auth {
		t.Fatalf("expected empty secret to pass with secretAuthenticated=false when unconfigured")
	}
}

func TestGatewayOrgMultiTenantIsolation(t *testing.T) {
	svc := newTestAdminService()

	_, err := svc.UpsertGatewayPolicyForOrg("org-a", "user-a", domain.GatewayPolicy{
		ID:      "p-org-a",
		Name:    "Org A Orders",
		Method:  "GET",
		Path:    "/api/orders/*",
		Scopes:  []string{"orders.a"},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert org-a policy: %v", err)
	}
	_, err = svc.UpsertGatewayPolicyForOrg("org-b", "user-b", domain.GatewayPolicy{
		ID:      "p-org-b",
		Name:    "Org B Orders",
		Method:  "GET",
		Path:    "/api/orders/*",
		Scopes:  []string{"orders.b"},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert org-b policy: %v", err)
	}

	// Independent secrets & default-deny modes
	if _, err := svc.UpdateGatewayConfigForOrg("org-a", "user-a", true, "secret-a", false); err != nil {
		t.Fatalf("update org-a config: %v", err)
	}
	if _, err := svc.UpdateGatewayConfigForOrg("org-b", "user-b", false, "secret-b", false); err != nil {
		t.Fatalf("update org-b config: %v", err)
	}
	if !svc.VerifyGatewaySecretForOrg("org-a", "secret-a") || svc.VerifyGatewaySecretForOrg("org-a", "secret-b") {
		t.Fatalf("org-a secret isolation failed")
	}
	if !svc.VerifyGatewaySecretForOrg("org-b", "secret-b") || svc.VerifyGatewaySecretForOrg("org-b", "secret-a") {
		t.Fatalf("org-b secret isolation failed")
	}

	// Same path /api/orders/1 evaluates against each org's own policy
	decA := svc.EvaluateGatewayRequestForOrg("org-a", "GET", "/api/orders/1", map[string]any{"scope": "orders.b"})
	if decA.Allowed || decA.PolicyID != "p-org-a" {
		t.Fatalf("expected org-a deny for orders.b scope, got %+v", decA)
	}
	decB := svc.EvaluateGatewayRequestForOrg("org-b", "GET", "/api/orders/1", map[string]any{"scope": "orders.b"})
	if !decB.Allowed || decB.PolicyID != "p-org-b" {
		t.Fatalf("expected org-b allow for orders.b scope, got %+v", decB)
	}

	// Cross-tenant delete must fail
	if err := svc.DeleteGatewayPolicyForOrg("org-b", "user-b", "p-org-a"); err == nil {
		t.Fatalf("expected cross-tenant delete to fail")
	}
}

func TestGatewayCrossTenantTokenIsolationAndPathNormalization(t *testing.T) {
	st := memory.NewStore()
	svc := New(&deps.Deps{Store: st}, nil)

	_ = st.CreateOrganization(domain.Organization{ID: "org-a", Name: "Org A", Slug: "org-a", Status: domain.OrgStatusActive})
	_ = st.CreateOrganization(domain.Organization{ID: "org-b", Name: "Org B", Slug: "org-b", Status: domain.OrgStatusActive})
	_ = st.UpsertOrgMember(domain.OrgMember{ID: "m-1", OrgID: "org-a", UserID: "u-shared", Status: domain.OrgMemberActive})
	_ = st.UpsertOrgMember(domain.OrgMember{ID: "m-2", OrgID: "org-b", UserID: "u-shared", Status: domain.OrgMemberActive})
	_, _ = st.CreateApp(domain.ClientApp{ID: "app-a", ClientID: "client-a", OrgID: "org-a", Status: domain.AppApproved})
	_, _ = st.CreateApp(domain.ClientApp{ID: "app-b", ClientID: "client-b", OrgID: "org-b", Status: domain.AppApproved})
	_, _ = st.CreateApp(domain.ClientApp{ID: "app-b-pending", ClientID: "client-b-pending", OrgID: "org-b", Status: domain.AppPending})

	// Token issued for Org A client MUST NOT pass Org B gateway even if u-shared is an active member of Org B
	if svc.IsTokenAuthorizedForOrg("org-b", "u-shared", "client-a", map[string]any{"org_id": "org-a"}) {
		t.Fatalf("expected token from client-a to be rejected by org-b gateway")
	}
	// Token issued for Org B client with conflicting org_id claim MUST NOT pass
	if svc.IsTokenAuthorizedForOrg("org-b", "u-shared", "client-b", map[string]any{"org_id": "org-a"}) {
		t.Fatalf("expected token with mismatched org_id claim to be rejected")
	}
	// Token issued for unapproved Org B client MUST NOT pass
	if svc.IsTokenAuthorizedForOrg("org-b", "u-shared", "client-b-pending", map[string]any{"org_id": "org-b"}) {
		t.Fatalf("expected token from pending app to be rejected")
	}
	// Non-member user with Org B client MUST NOT pass
	if svc.IsTokenAuthorizedForOrg("org-b", "u-outsider", "client-b", map[string]any{"org_id": "org-b"}) {
		t.Fatalf("expected non-member user to be rejected by org-b gateway")
	}
	// Valid Org B client + active Org B member + matching org_id claim passes
	if !svc.IsTokenAuthorizedForOrg("org-b", "u-shared", "client-b", map[string]any{"org_id": "org-b"}) {
		t.Fatalf("expected valid org-b token to pass")
	}

	// Path traversal and encoded-slash bypass tests
	_, _ = svc.UpdateGatewayConfigForOrg("org-b", "u-shared", false, "sec", false)
	_, err := svc.UpsertGatewayPolicyForOrg("org-b", "u-shared", domain.GatewayPolicy{
		ID:      "p-admin",
		Name:    "Protect Admin",
		Method:  "ANY",
		Path:    "/api/admin/*",
		Scopes:  []string{"admin.full"},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert protect admin policy: %v", err)
	}
	_, err = svc.UpsertGatewayPolicyForOrg("org-b", "u-shared", domain.GatewayPolicy{
		ID:      "p-public",
		Name:    "Public Prefix",
		Method:  "ANY",
		Path:    "/api/public/*",
		Scopes:  []string{},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("upsert public policy: %v", err)
	}

	// Traversal /api/public/../admin/users must resolve to /api/admin/users and require admin.full
	decTraversal := svc.EvaluateGatewayRequestForOrg("org-b", "GET", "/api/public/../admin/users", map[string]any{"scope": "openid"})
	if decTraversal.Allowed || decTraversal.PolicyID != "p-admin" {
		t.Fatalf("expected path traversal /api/public/../admin/users to hit p-admin and deny, got %+v", decTraversal)
	}

	// Encoded slash %2f in path must be rejected outright even when default_deny=false
	decEncodedSlash := svc.EvaluateGatewayRequestForOrg("org-b", "GET", "/api/admin%2fusers", map[string]any{"scope": "admin.full"})
	if decEncodedSlash.Allowed {
		t.Fatalf("expected encoded slash %%2f in path to be rejected, got %+v", decEncodedSlash)
	}

	// Encoded slash %2F inside query string MUST still be allowed when path itself is clean
	decCleanQuery := svc.EvaluateGatewayRequestForOrg("org-b", "GET", "/api/public/items?next=%2Fdashboard", map[string]any{"scope": "openid"})
	if !decCleanQuery.Allowed || decCleanQuery.PolicyID != "p-public" {
		t.Fatalf("expected clean path with %%2F in query parameter to pass, got %+v", decCleanQuery)
	}
}
