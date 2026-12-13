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

	// Default allow when no policy matches
	decision := svc.EvaluateGatewayRequest("GET", "/api/unmatched/route", map[string]any{"sub": "u1"})
	if !decision.Allowed || decision.Matched {
		t.Fatalf("expected default allow, got %+v", decision)
	}

	// Switch to default deny (whitelist mode) + set shared secret
	cfg, err := svc.UpdateGatewayConfig("admin-1", true, "top-secret-key", false)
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

	if svc.VerifyGatewaySecret("wrong") {
		t.Fatalf("expected wrong secret to fail")
	}
	if !svc.VerifyGatewaySecret("top-secret-key") {
		t.Fatalf("expected valid secret to pass")
	}

	// Clear secret
	cfg, err = svc.UpdateGatewayConfig("admin-1", false, "", true)
	if err != nil {
		t.Fatalf("clear gateway secret: %v", err)
	}
	if cfg.SharedSecretConfigured || cfg.DefaultDeny {
		t.Fatalf("expected cleared secret and default_deny=false, got %+v", cfg)
	}
	if !svc.VerifyGatewaySecret("") {
		t.Fatalf("expected empty secret to pass when unconfigured")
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
