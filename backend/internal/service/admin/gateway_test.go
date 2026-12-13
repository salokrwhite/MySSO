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
