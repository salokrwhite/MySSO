package memory

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func TestRound3OrganizationAndDepartmentAlignment(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()
	if err := s.CreateOrganization(domain.Organization{
		ID:          "org_owner_only",
		Slug:        "owner-only",
		Name:        "Owner Only",
		OwnerUserID: "u_owner_only",
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}
	if err := s.UpsertOrgMember(domain.OrgMember{
		ID:        "om_1",
		OrgID:     "org_owner_only",
		UserID:    "u_owner_only",
		Status:    domain.OrgMemberActive,
		JoinedAt:  now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("UpsertOrgMember: %v", err)
	}
	orgs, err := s.ListAllOrganizationsByUser("u_owner_only")
	if err != nil {
		t.Fatalf("ListAllOrganizationsByUser: %v", err)
	}
	if len(orgs) != 1 || orgs[0].ID != "org_owner_only" {
		t.Fatalf("expected owner+member org deduped to 1, got %+v", orgs)
	}

	if err := s.CreateOrgDepartment(domain.OrgDepartment{
		ID:        "dept_keep",
		OrgID:     "org_owner_only",
		Name:      "Dept",
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("CreateOrgDepartment: %v", err)
	}
	if err := s.CreateOrgInvitation(domain.OrgInvitation{
		ID:           "inv_keep",
		OrgID:        "org_owner_only",
		Email:        "invitee@example.com",
		Token:        "inv_keep_token",
		DepartmentID: "dept_keep",
		Status:       domain.OrgInvitationPending,
		ExpiresAt:    now.Add(time.Hour),
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("CreateOrgInvitation: %v", err)
	}
	if err := s.DeleteOrgDepartment("org_owner_only", "dept_keep"); err != nil {
		t.Fatalf("DeleteOrgDepartment: %v", err)
	}
	inv, err := s.GetOrgInvitationByID("inv_keep")
	if err != nil {
		t.Fatalf("GetOrgInvitationByID: %v", err)
	}
	if inv.DepartmentID != "" {
		t.Fatalf("expected pending invitation department_id cleared, got %q", inv.DepartmentID)
	}
}

func TestRound3AppLifecycleAlignment(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()
	if _, err := s.CreateApp(domain.ClientApp{
		ID:          "app_r3",
		Name:        "App R3",
		ClientID:    "old_client_r3",
		Status:      domain.AppApproved,
		AccessScope: domain.AppAccessScope("invalid_scope"),
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateApp: %v", err)
	}
	created, err := s.GetApp("app_r3")
	if err != nil {
		t.Fatalf("GetApp: %v", err)
	}
	if created.AccessScope != domain.AppAccessScopeAllUsers {
		t.Fatalf("expected CreateApp to normalize scope to all_users, got %q", created.AccessScope)
	}
	updated := created
	updated.ClientID = "new_client_r3"
	updated.AccessScope = domain.AppAccessScope("invalid_scope")
	if err := s.UpdateApp(updated); err != nil {
		t.Fatalf("UpdateApp: %v", err)
	}
	if _, err := s.FindAppByClientID("old_client_r3"); err == nil {
		t.Fatalf("expected old client_id mapping removed")
	}
	if _, err := s.FindAppByClientID("new_client_r3"); err != nil {
		t.Fatalf("expected new client_id mapping present: %v", err)
	}
	if got, _ := s.GetApp("app_r3"); got.AccessScope != domain.AppAccessScopeAllUsers {
		t.Fatalf("expected UpdateApp to normalize scope to all_users, got %q", got.AccessScope)
	}

	s.AppendAudit(domain.AuditLog{
		ID:        "audit_r3",
		Action:    "test.app.delete",
		TargetID:  "app_r3",
		CreatedAt: now,
	})
	if err := s.DeleteApp("app_r3"); err != nil {
		t.Fatalf("DeleteApp: %v", err)
	}
	_, total, err := s.ListAuditPaginated(1, 10)
	if err != nil {
		t.Fatalf("ListAuditPaginated: %v", err)
	}
	if total != 1 {
		t.Fatalf("expected audit logs preserved on DeleteApp like MySQL, total=%d", total)
	}
}

func TestRound3CleanupUsedAuthorizationCodeGraceWindow(t *testing.T) {
	s := NewStore()
	cutoff := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s.mu.Lock()
	s.authCodes["retained_used"] = domain.AuthorizationCode{Code: "retained_used", Used: true, ExpiresAt: cutoff.Add(30 * time.Hour)}
	s.authCodes["deleted_used"] = domain.AuthorizationCode{Code: "deleted_used", Used: true, ExpiresAt: cutoff.Add(12 * time.Hour)}
	s.authCodes["expired"] = domain.AuthorizationCode{Code: "expired", Used: false, ExpiresAt: cutoff.Add(-time.Minute)}
	s.mu.Unlock()
	if err := s.CleanupRuntimeData(CleanupPlan{ExpiredBefore: cutoff}); err != nil {
		t.Fatalf("CleanupRuntimeData: %v", err)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.authCodes["expired"]; ok {
		t.Fatalf("expected expired code removed")
	}
	if _, ok := s.authCodes["retained_used"]; !ok {
		t.Fatalf("expected used code with expires_at >= cutoff+24h retained")
	}
	if _, ok := s.authCodes["deleted_used"]; ok {
		t.Fatalf("expected used code with expires_at < cutoff+24h removed")
	}
}

func TestRound3MemorySortingAndPaginationAlignment(t *testing.T) {
	s := NewStore()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	// Pending deletion sorted by deletion_scheduled_at ASC with limit applied after sort.
	_ = s.CreateUser(domain.User{ID: "u_del_late", Email: "late@example.com", Status: domain.UserActive, CreatedAt: now})
	_ = s.CreateUser(domain.User{ID: "u_del_early", Email: "early@example.com", Status: domain.UserActive, CreatedAt: now})
	late := now.Add(2 * time.Hour)
	early := now.Add(time.Hour)
	s.mu.Lock()
	u := s.users["u_del_late"]
	u.DeletionScheduledAt = &late
	s.users["u_del_late"] = u
	u = s.users["u_del_early"]
	u.DeletionScheduledAt = &early
	s.users["u_del_early"] = u
	s.mu.Unlock()
	pending, err := s.ListUsersPendingDeletionLimited(now.Add(3*time.Hour), 1)
	if err != nil || len(pending) != 1 || pending[0].ID != "u_del_early" {
		t.Fatalf("expected earliest deletion user first with limit 1, got %+v err=%v", pending, err)
	}

	// Policies sorted by updated_at DESC and default AllowedTokenTypes=any.
	policyNow := time.Now().UTC().Add(time.Hour)
	_ = s.UpsertPolicy(domain.GatewayPolicy{ID: "p_old", Name: "Old", UpdatedAt: policyNow})
	_ = s.UpsertPolicy(domain.GatewayPolicy{ID: "p_new", Name: "New", UpdatedAt: policyNow.Add(time.Minute)})
	policies := s.ListPoliciesByOrg("")
	foundOld, foundNew := -1, -1
	for i, p := range policies {
		if p.ID == "p_old" {
			foundOld = i
		}
		if p.ID == "p_new" {
			foundNew = i
		}
	}
	if foundNew < 0 || foundOld < 0 || foundNew >= foundOld || policies[foundNew].AllowedTokenTypes != "any" {
		t.Fatalf("expected policies sorted desc with default any, got %+v", policies)
	}
	if p, _ := s.GetPolicy("p_old"); p.AllowedTokenTypes != "any" {
		t.Fatalf("expected GetPolicy default AllowedTokenTypes=any, got %q", p.AllowedTokenTypes)
	}

	// Scopes sorted by system DESC then key ASC.
	_ = s.UpsertScope(domain.ScopeDefinition{Key: "b_scope", Enabled: true})
	_ = s.UpsertScope(domain.ScopeDefinition{Key: "a_scope", Enabled: true})
	_ = s.UpsertScope(domain.ScopeDefinition{Key: "z_system", Enabled: true, System: true})
	scopes := s.ListScopes()
	if len(scopes) < 3 {
		t.Fatalf("expected scopes populated")
	}
	for i := 1; i < len(scopes); i++ {
		prev, cur := scopes[i-1], scopes[i]
		if prev.System != cur.System {
			if !prev.System {
				t.Fatalf("expected system scopes before non-system scopes, got %q before %q", prev.Key, cur.Key)
			}
		} else if prev.Key > cur.Key {
			t.Fatalf("expected scopes sorted by key ASC, got %q before %q", prev.Key, cur.Key)
		}
	}

	// Org creation applications sorted by latest application timestamp DESC.
	_ = s.CreateUser(domain.User{ID: "u_org_old", Email: "org-old@example.com", Status: domain.UserActive, CreatedAt: now})
	_ = s.CreateUser(domain.User{ID: "u_org_new", Email: "org-new@example.com", Status: domain.UserActive, CreatedAt: now})
	appOld := &domain.OrgCreationApplication{Status: "pending", SubmittedAt: now}
	appNew := &domain.OrgCreationApplication{Status: "pending", SubmittedAt: now.Add(time.Minute)}
	_ = s.UpdateUserOrgCreationApplication("u_org_old", false, appOld)
	_ = s.UpdateUserOrgCreationApplication("u_org_new", false, appNew)
	apps, _ := s.ListOrgCreationApplications("all")
	if len(apps) < 2 || apps[0].ID != "u_org_new" {
		t.Fatalf("expected newest org creation application first, got %+v", apps)
	}

	// Send log pagination resets oversized pageSize to default 20 like MySQL normalizePage.
	for i := 0; i < 25; i++ {
		s.AppendEmailSendLog(domain.EmailSendLog{ID: "mail_r3_" + time.Duration(i).String(), TargetEmail: "a@example.com", CreatedAt: now.Add(time.Duration(i) * time.Second)})
	}
	items, total, err := s.ListEmailSendLogsPaginated(1, 300, "")
	if err != nil || total != 25 || len(items) != 20 {
		t.Fatalf("expected oversized pageSize reset to default 20, got len=%d total=%d err=%v", len(items), total, err)
	}

	// Risk/invitation limits.
	for i := 0; i < 250; i++ {
		_ = s.InsertRiskEvent(domain.RiskEvent{ID: "re_" + time.Duration(i).String(), UserID: "u1", CreatedAt: now.Add(time.Duration(i) * time.Second)})
	}
	events, _, _ := s.ListRiskEvents(1, 1000, "", "", "")
	if len(events) != 200 {
		t.Fatalf("expected ListRiskEvents pageSize capped at 200, got %d", len(events))
	}
	for i := 0; i < 150; i++ {
		_ = s.CreateOrgInvitation(domain.OrgInvitation{ID: "inv_cap_" + time.Duration(i).String(), OrgID: "org_cap", Email: "x@example.com", Token: "tok_cap_" + time.Duration(i).String(), Status: domain.OrgInvitationPending, CreatedAt: now})
	}
	invs, _, _ := s.ListOrgInvitationsByOrgScopedPaged("org_cap", nil, 1, 1000)
	if len(invs) != 100 {
		t.Fatalf("expected ListOrgInvitationsByOrgScopedPaged pageSize capped at 100, got %d", len(invs))
	}
}

func TestRound3PasskeyDuplicateReturnsSentinel(t *testing.T) {
	s := NewStore()
	if err := s.CreatePasskey(domain.Passkey{ID: "pk_1", UserID: "u1", CredentialID: "cred_dup", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("CreatePasskey first: %v", err)
	}
	err := s.CreatePasskey(domain.Passkey{ID: "pk_2", UserID: "u1", CredentialID: "cred_dup", CreatedAt: time.Now().UTC()})
	if err != store.ErrPasskeyCredentialExists {
		t.Fatalf("expected ErrPasskeyCredentialExists, got %v", err)
	}
}
