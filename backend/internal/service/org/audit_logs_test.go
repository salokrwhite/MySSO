package org

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrgAuditLogRecordingAndIsolation(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)

	now := time.Now().UTC()
	actor := domain.User{
		ID:          "user_actor",
		Email:       "actor@example.com",
		DisplayName: "Alice Admin",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	if err := st.CreateUser(actor); err != nil {
		t.Fatalf("create actor: %v", err)
	}

	orgSvc.RecordOrgAuditLog("org_1", actor.ID, "org.app.create", "app", "app_1", map[string]any{"name": "Portal"})
	orgSvc.RecordOrgAuditLog("org_1", actor.ID, "org.settings.update", "organization", "org_1", map[string]any{"name": "Org One"})
	orgSvc.RecordOrgAuditLog("org_2", actor.ID, "org.group.create", "group", "grp_2", map[string]any{"name": "Other Org Group"})

	views1, total1, err := orgSvc.ListOrgAccessLogViews("org_1", 1, 10)
	if err != nil {
		t.Fatalf("list org_1 logs: %v", err)
	}
	if total1 != 2 || len(views1) != 2 {
		t.Fatalf("expected 2 logs for org_1, got total=%d len=%d", total1, len(views1))
	}
	if views1[0].ActorName != "Alice Admin" || views1[0].ActorEmail != "actor@example.com" {
		t.Fatalf("expected actor enrichment, got name=%q email=%q", views1[0].ActorName, views1[0].ActorEmail)
	}

	views2, total2, err := orgSvc.ListOrgAccessLogViews("org_2", 1, 10)
	if err != nil {
		t.Fatalf("list org_2 logs: %v", err)
	}
	if total2 != 1 || len(views2) != 1 || views2[0].Action != "org.group.create" {
		t.Fatalf("expected 1 isolated log for org_2, got total=%d views=%+v", total2, views2)
	}

	filteredByKw, filteredTotal, err := orgSvc.ListOrgAccessLogViews("org_1", 1, 10, "app_1")
	if err != nil {
		t.Fatalf("filter org_1 logs by keyword: %v", err)
	}
	if filteredTotal != 1 || len(filteredByKw) != 1 || filteredByKw[0].TargetID != "app_1" {
		t.Fatalf("expected 1 keyword-matched log, got total=%d views=%+v", filteredTotal, filteredByKw)
	}

	filteredByTarget, targetTotal, err := orgSvc.ListOrgAccessLogViews("org_1", 1, 10, "", "organization")
	if err != nil {
		t.Fatalf("filter org_1 logs by target_type: %v", err)
	}
	if targetTotal != 1 || len(filteredByTarget) != 1 || filteredByTarget[0].TargetType != "organization" {
		t.Fatalf("expected 1 target-matched log, got total=%d views=%+v", targetTotal, filteredByTarget)
	}
}

func TestOrgMemberAccountTypeFilterAndDelegationSummaries(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)
	now := time.Now().UTC()

	orgItem := domain.Organization{
		ID:          "org_test",
		Slug:        "test-org",
		Name:        "Test Org",
		OrgType:     domain.OrgTypeEnterprise,
		Status:      domain.OrgStatusActive,
		OwnerUserID: "u_owner",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := st.CreateOrganization(orgItem); err != nil {
		t.Fatalf("create org: %v", err)
	}
	personalUser := domain.User{
		ID:          "u_personal",
		Email:       "personal@example.com",
		DisplayName: "Personal User",
		AccountType: domain.AccountTypePersonal,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	managedUser := domain.User{
		ID:          "u_managed",
		Email:       "managed@test-org.local",
		DisplayName: "Managed User",
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   orgItem.ID,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	for _, u := range []domain.User{personalUser, managedUser} {
		if err := st.CreateUser(u); err != nil {
			t.Fatalf("create user %s: %v", u.ID, err)
		}
		if err := st.UpsertOrgMember(domain.OrgMember{
			ID:        "m_" + u.ID,
			OrgID:     orgItem.ID,
			UserID:    u.ID,
			Status:    domain.OrgMemberActive,
			JoinedAt:  now,
			UpdatedAt: now,
		}); err != nil {
			t.Fatalf("upsert member %s: %v", u.ID, err)
		}
	}

	managedOnly, managedTotal, err := orgSvc.ListMembers(orgItem.ID, 1, 20, "", "all", "", "managed")
	if err != nil {
		t.Fatalf("list managed members: %v", err)
	}
	if managedTotal != 1 || len(managedOnly) != 1 || managedOnly[0].UserID != managedUser.ID {
		t.Fatalf("expected 1 managed member, got total=%d items=%+v", managedTotal, managedOnly)
	}

	personalOnly, personalTotal, err := orgSvc.ListMembers(orgItem.ID, 1, 20, "", "all", "", "personal")
	if err != nil {
		t.Fatalf("list personal members: %v", err)
	}
	if personalTotal != 1 || len(personalOnly) != 1 || personalOnly[0].UserID != personalUser.ID {
		t.Fatalf("expected 1 personal member, got total=%d items=%+v", personalTotal, personalOnly)
	}

	if err := st.UpsertOrgResourceDelegation(domain.OrgResourceDelegation{
		ID:              "del_1",
		OrgID:           orgItem.ID,
		ResourceType:    domain.OrgResourceTypeApp,
		ResourceID:      "app_1",
		UserID:          personalUser.ID,
		PermissionLevel: domain.OrgDelegationLevelManage,
		CreatedAt:       now,
		UpdatedAt:       now,
	}); err != nil {
		t.Fatalf("upsert delegation: %v", err)
	}

	identities, _, summaries := orgSvc.BuildUserIdentities(personalUser)
	if len(summaries) != 1 || !summaries[0].HasDelegatedApps || summaries[0].HasDelegatedGroups {
		t.Fatalf("unexpected delegation summary flags: %+v", summaries)
	}
	foundOrgIdentity := false
	for _, idOpt := range identities {
		if idOpt.Type == "org" && idOpt.OrgID == orgItem.ID {
			foundOrgIdentity = true
			if !idOpt.HasDelegatedApps || idOpt.HasDelegatedGroups {
				t.Fatalf("unexpected identity delegation flags: %+v", idOpt)
			}
		}
	}
	if !foundOrgIdentity {
		t.Fatalf("expected org identity option in %+v", identities)
	}
}
