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

	// Secure by default: uninitialized gateway defaults to default_deny=true and fail-closed secret
	decision := svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if decision.Allowed || decision.Matched {
		t.Fatalf("expected secure default deny on uninitialized gateway, got %+v", decision)
	}
	if ok, configured := svc.VerifyGatewaySecretWithStatus(""); ok || configured {
		t.Fatalf("expected unconfigured gateway secret to fail closed (ok=false, configured=false)")
	}
	if _, err := svc.UpdateGatewayConfig("admin-1", false, ""); err == nil {
		t.Fatalf("expected saving gateway config without initial shared secret to fail")
	}
	if _, err := svc.UpdateGatewayConfig("admin-1", false, "short-secret"); err == nil {
		t.Fatalf("expected <16 char shared secret to be rejected")
	}

	// Explicitly allow unmatched routes when admin saves default_deny=false with >=16 char secret
	const validSecret = "top-secret-gateway-key-1234"
	cfg, err := svc.UpdateGatewayConfigWithMode("", "admin-1", false, "nginx", validSecret)
	if err != nil {
		t.Fatalf("update gateway config to allow: %v", err)
	}
	if cfg.DefaultDeny || !cfg.SharedSecretConfigured || cfg.ProxyMode != GatewayProxyModeNginx {
		t.Fatalf("expected default_deny=false, secret configured, proxy_mode=nginx, got %+v", cfg)
	}
	decision = svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if !decision.Allowed || decision.Matched {
		t.Fatalf("expected allow after explicit default_deny=false, got %+v", decision)
	}

	// Switch back to default deny (whitelist mode) + proxy_mode=traefik_caddy without re-entering secret
	cfg, err = svc.UpdateGatewayConfigWithMode("", "admin-1", true, "traefik_caddy", "")
	if err != nil {
		t.Fatalf("update gateway config preserving secret: %v", err)
	}
	if !cfg.DefaultDeny || !cfg.SharedSecretConfigured || cfg.ProxyMode != GatewayProxyModeTraefikCaddy {
		t.Fatalf("unexpected gateway config: %+v", cfg)
	}

	decision = svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if decision.Allowed || decision.Matched {
		t.Fatalf("expected default deny, got %+v", decision)
	}

	if ok, configured := svc.VerifyGatewaySecretWithStatus("wrong"); ok || !configured {
		t.Fatalf("expected wrong secret to fail with configured=true")
	}
	if ok, configured := svc.VerifyGatewaySecretWithStatus(validSecret); !ok || !configured {
		t.Fatalf("expected valid secret to pass with configured=true")
	}

	// Strict ProxyMode header isolation (prevent X-Original-* vs X-Forwarded-* cross-header spoofing)
	if _, _, err := ExtractForwardedTarget("nginx", "GET", "", "POST", "/api/admin/users", "GET"); err == nil {
		t.Fatalf("expected nginx mode without X-Original-URI to fail even when X-Forwarded-Uri is spoofed")
	}
	if m, u, err := ExtractForwardedTarget("nginx", "DELETE", "/api/orders/1", "GET", "/api/public", "GET"); err != nil || m != "DELETE" || u != "/api/orders/1" {
		t.Fatalf("unexpected nginx target extraction: m=%s u=%s err=%v", m, u, err)
	}
	if _, _, err := ExtractForwardedTarget("traefik_caddy", "POST", "/api/public", "GET", "", "GET"); err == nil {
		t.Fatalf("expected traefik_caddy mode without X-Forwarded-Uri to fail even when X-Original-URI is spoofed")
	}
	if m, u, err := ExtractForwardedTarget("traefik_caddy", "GET", "/api/public", "PUT", "/api/orders/2", "GET"); err != nil || m != "PUT" || u != "/api/orders/2" {
		t.Fatalf("unexpected traefik_caddy target extraction: m=%s u=%s err=%v", m, u, err)
	}
}

func TestGatewaySecretRotationAndHashAtRest(t *testing.T) {
	st := memory.NewStore()
	svc := New(&deps.Deps{Store: st}, nil)

	// Generate initial random secret via CSPRNG
	cfg1, secret1, err := svc.RotateGatewaySecretForOrg("", "admin-1")
	if err != nil {
		t.Fatalf("first rotate gateway secret: %v", err)
	}
	if !cfg1.SharedSecretConfigured || len(secret1) < 32 {
		t.Fatalf("expected >=32 char generated secret and configured=true, got cfg=%+v len=%d", cfg1, len(secret1))
	}
	// Stored value in settings must be a SHA-256 digest, never plaintext
	stored, _ := st.GetSettings(settingGatewaySharedSecret)
	if stored[settingGatewaySharedSecret] == secret1 || stored[settingGatewaySharedSecret] == "" {
		t.Fatalf("expected hashed secret at rest, got %q", stored[settingGatewaySharedSecret])
	}
	if ok, configured := svc.VerifyGatewaySecretWithStatus(secret1); !ok || !configured {
		t.Fatalf("expected generated secret1 to verify")
	}

	// Rotate again: secret1 must be immediately invalidated, only secret2 works
	_, secret2, err := svc.RotateGatewaySecretForOrg("", "admin-1")
	if err != nil {
		t.Fatalf("second rotate gateway secret: %v", err)
	}
	if secret2 == secret1 {
		t.Fatalf("expected distinct secret on rotation")
	}
	if ok, configured := svc.VerifyGatewaySecretWithStatus(secret1); ok || !configured {
		t.Fatalf("expected previous secret1 to be immediately revoked after rotation")
	}
	if ok, configured := svc.VerifyGatewaySecretWithStatus(secret2); !ok || !configured {
		t.Fatalf("expected new secret2 to verify")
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
	if _, err := svc.UpdateGatewayConfigForOrg("org-a", "user-a", true, "secret-org-a-12345678"); err != nil {
		t.Fatalf("update org-a config: %v", err)
	}
	if _, err := svc.UpdateGatewayConfigForOrg("org-b", "user-b", false, "secret-org-b-12345678"); err != nil {
		t.Fatalf("update org-b config: %v", err)
	}
	if !svc.VerifyGatewaySecretForOrg("org-a", "secret-org-a-12345678") || svc.VerifyGatewaySecretForOrg("org-a", "secret-org-b-12345678") {
		t.Fatalf("org-a secret isolation failed")
	}
	if !svc.VerifyGatewaySecretForOrg("org-b", "secret-org-b-12345678") || svc.VerifyGatewaySecretForOrg("org-b", "secret-org-a-12345678") {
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
	_, _ = svc.UpdateGatewayConfigForOrg("org-b", "u-shared", false, "secret-org-b-12345678")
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

	// Matrix parameter (;) and double URL encoding (%252f / %2e) MUST be rejected outright even when default_deny=false
	for _, malicious := range []string{
		"/api/public/..;/admin/users",
		"/api/admin;v=1/users",
		"/api/admin%252fusers",
		"/api/public/%2e%2e/admin/users",
	} {
		dec := svc.EvaluateGatewayRequestForOrg("org-b", "GET", malicious, map[string]any{"scope": "admin.full"})
		if dec.Allowed {
			t.Fatalf("expected malicious path %q to be rejected, got %+v", malicious, dec)
		}
	}
}
