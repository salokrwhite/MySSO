package auth

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestSessionLifecycleAndOrgRevocationBoundary(t *testing.T) {
	mem := memory.NewStore()
	d := &deps.Deps{Store: mem, Cfg: &config.Config{}}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	authSvc := New(d, auditSvc, settingsSvc, nil)
	now := time.Now().UTC()

	org := domain.Organization{
		ID:          "org_sess_1",
		Slug:        "org-sess-1",
		Name:        "Org Sess 1",
		OwnerUserID: "u_owner",
		Status:      domain.OrgStatusActive,
		Settings:    domain.DefaultOrgSettings(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := mem.CreateOrganization(org); err != nil {
		t.Fatalf("create org: %v", err)
	}

	managedUser := domain.User{
		ID:          "u_managed",
		Email:       "managed@org.test",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   org.ID,
		CreatedAt:   now,
	}
	personalUser := domain.User{
		ID:          "u_personal",
		Email:       "personal@example.com",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypePersonal,
		CreatedAt:   now,
	}
	adminUser := domain.User{
		ID:          "u_super_admin",
		Email:       "super@example.com",
		Role:        domain.RoleAdmin,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypePersonal,
		CreatedAt:   now,
	}
	for _, u := range []domain.User{managedUser, personalUser, adminUser} {
		if err := mem.CreateUser(u); err != nil {
			t.Fatalf("create user %s: %v", u.ID, err)
		}
	}

	// 1. FIFO concurrent session eviction
	s1 := domain.Session{Token: "tok_1", UserID: personalUser.ID, Role: domain.RoleUser, AuthenticatedAt: now.Add(-3 * time.Minute), ExpiresAt: now.Add(time.Hour)}
	s2 := domain.Session{Token: "tok_2", UserID: personalUser.ID, Role: domain.RoleUser, AuthenticatedAt: now.Add(-2 * time.Minute), ExpiresAt: now.Add(time.Hour)}
	s3 := domain.Session{Token: "tok_3", UserID: personalUser.ID, Role: domain.RoleUser, AuthenticatedAt: now.Add(-1 * time.Minute), ExpiresAt: now.Add(time.Hour)}
	for _, s := range []domain.Session{s1, s2, s3} {
		_ = mem.CreateSession(s)
	}
	enforceMaxConcurrentSessions(authSvc, personalUser.ID, s3.Token, 2, now)
	if _, err := mem.GetSession("tok_1"); err == nil {
		t.Fatalf("expected oldest session tok_1 to be evicted by FIFO limit")
	}
	if _, err := mem.GetSession("tok_2"); err != nil {
		t.Fatalf("expected tok_2 to remain active")
	}

	// 2. Managed vs Personal org session revocation boundary
	ms := domain.Session{Token: "tok_managed", UserID: managedUser.ID, Role: domain.RoleUser, ActiveOrgID: org.ID, AuthenticatedAt: now, ExpiresAt: now.Add(time.Hour)}
	ps := domain.Session{Token: "tok_personal_org", UserID: personalUser.ID, Role: domain.RoleUser, ActiveOrgID: org.ID, AuthenticatedAt: now, ExpiresAt: now.Add(time.Hour)}
	_ = mem.CreateSession(ms)
	_ = mem.CreateSession(ps)

	action, err := authSvc.RevokeOrgSession(org, "u_owner", true, nil, true, domain.DeriveSessionID(ms.Token))
	if err != nil || action != "session_revoked" {
		t.Fatalf("expected managed user session_revoked, got action=%q err=%v", action, err)
	}
	if _, err := mem.GetSession(ms.Token); err == nil {
		t.Fatalf("expected managed session to be deleted")
	}

	action, err = authSvc.RevokeOrgSession(org, "u_owner", true, nil, true, domain.DeriveSessionID(ps.Token))
	if err != nil || action != "org_context_cleared" {
		t.Fatalf("expected personal user org_context_cleared, got action=%q err=%v", action, err)
	}
	reloadedPS, err := mem.GetSession(ps.Token)
	if err != nil || reloadedPS.ActiveOrgID != "" {
		t.Fatalf("expected personal session to remain alive with cleared active_org_id, got err=%v active_org_id=%q", err, reloadedPS.ActiveOrgID)
	}

	// 3. Non-super-admin cannot revoke super-admin session
	as := domain.Session{Token: "tok_admin", UserID: adminUser.ID, Role: domain.RoleAdmin, AuthenticatedAt: now, ExpiresAt: now.Add(time.Hour)}
	_ = mem.CreateSession(as)
	if err := authSvc.RevokeAdminSession("u_operator", false, domain.DeriveSessionID(as.Token)); err == nil {
		t.Fatalf("expected non-super-admin revoking super-admin session to fail")
	}
}
