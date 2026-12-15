package admin_test

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/admin"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestGatewayCompiledCaseInsensitivePathMatching(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	d := &deps.Deps{Cfg: &cfg, Store: st}
	auditSvc := audit.New(d)
	adminSvc := admin.New(d, auditSvc)

	st.UpsertPolicy(domain.GatewayPolicy{
		ID:        "pol_admin_case",
		Name:      "Admin Prefix Policy",
		Path:      "/api/admin/*",
		Method:    "GET",
		Scopes:    []string{"admin.read"},
		Enabled:   true,
		UpdatedAt: time.Now().UTC(),
	})
	adminSvc.InvalidateGatewayCache()

	// Mixed-case path /api/Admin/Users MUST match /api/admin/* and enforce required scope!
	deny := adminSvc.EvaluateGatewayRequest("GET", "/api/Admin/Users", map[string]any{
		"sub":   "u1",
		"scope": "openid profile",
	})
	if deny.Allowed || !deny.Matched || deny.PolicyID != "pol_admin_case" {
		t.Fatalf("expected mixed-case /api/Admin/Users to match pol_admin_case and deny missing scope, got %+v", deny)
	}

	allow := adminSvc.EvaluateGatewayRequest("GET", "/API/ADMIN/users", map[string]any{
		"sub":   "u1",
		"scope": "openid admin.read",
	})
	if !allow.Allowed || !allow.Matched || allow.PolicyID != "pol_admin_case" {
		t.Fatalf("expected mixed-case /API/ADMIN/users with admin.read to be allowed, got %+v", allow)
	}
}
