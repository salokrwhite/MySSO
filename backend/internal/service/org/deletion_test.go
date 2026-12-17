package org

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrganizationDeletionCoolingOffAndIsolation(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)

	now := time.Now().UTC()
	owner := domain.User{
		ID:          "user_owner",
		Email:       "owner@example.com",
		DisplayName: "Owner",
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypePersonal,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	member := domain.User{
		ID:          "user_member",
		Email:       "member@example.com",
		DisplayName: "Member",
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypePersonal,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	if err := st.CreateUser(owner); err != nil {
		t.Fatalf("create owner: %v", err)
	}
	if err := st.CreateUser(member); err != nil {
		t.Fatalf("create member: %v", err)
	}

	orgA, err := orgSvc.CreateOrganization(owner.ID, "Alpha Org", "alpha-org", "to be deleted", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	orgB, err := orgSvc.CreateOrganization(owner.ID, "Beta Org", "beta-org", "must remain intact", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgB: %v", err)
	}

	// Populate orgA & orgB & platform resources
	appA, _, err := orgSvc.CreateOrgApp(orgA.ID, owner.ID, "App A", "", "", []string{"https://a.example.com/cb"}, nil, "", false, []string{"openid"}, "", nil, nil)
	if err != nil {
		t.Fatalf("create appA: %v", err)
	}
	appB, _, err := orgSvc.CreateOrgApp(orgB.ID, owner.ID, "App B", "", "", []string{"https://b.example.com/cb"}, nil, "", false, []string{"openid"}, "", nil, nil)
	if err != nil {
		t.Fatalf("create appB: %v", err)
	}
	if _, err := orgSvc.CreateOrgGroup(orgA.ID, owner.ID, "Group A", ""); err != nil {
		t.Fatalf("create groupA: %v", err)
	}
	if _, err := orgSvc.CreateOrgGroup(orgB.ID, owner.ID, "Group B", ""); err != nil {
		t.Fatalf("create groupB: %v", err)
	}
	if _, err := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgA.ID, "", "Dept A", 1); err != nil {
		t.Fatalf("create deptA: %v", err)
	}
	if _, err := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgB.ID, "", "Dept B", 1); err != nil {
		t.Fatalf("create deptB: %v", err)
	}
	if err := st.UpsertOrgMember(domain.OrgMember{
		ID:        "om_member_a",
		OrgID:     orgA.ID,
		UserID:    member.ID,
		Status:    domain.OrgMemberActive,
		JoinedAt:  now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("add member to orgA: %v", err)
	}
	if err := st.UpsertPolicy(domain.GatewayPolicy{
		ID:        "pol_a",
		OrgID:     orgA.ID,
		Name:      "Policy A",
		Method:    "GET",
		Path:      "/a/*",
		Enabled:   true,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert policy A: %v", err)
	}
	if err := st.UpsertPolicy(domain.GatewayPolicy{
		ID:        "pol_b",
		OrgID:     orgB.ID,
		Name:      "Policy B",
		Method:    "GET",
		Path:      "/b/*",
		Enabled:   true,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert policy B: %v", err)
	}
	if err := st.UpsertPolicy(domain.GatewayPolicy{
		ID:        "pol_platform",
		OrgID:     "",
		Name:      "Platform Policy",
		Method:    "GET",
		Path:      "/platform/*",
		Enabled:   true,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert platform policy: %v", err)
	}
	if err := st.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          "log_a",
		OwnerUserID: owner.ID,
		OrgID:       orgA.ID,
		ActorID:     owner.ID,
		Action:      "test",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("append log A: %v", err)
	}
	if err := st.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          "log_b",
		OwnerUserID: owner.ID,
		OrgID:       orgB.ID,
		ActorID:     owner.ID,
		Action:      "test",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("append log B: %v", err)
	}
	_ = st.UpsertSettings(map[string]string{
		"org_gateway_default_deny:" + orgA.ID: "true",
		"org_gateway_default_deny:" + orgB.ID: "true",
	})

	// 1. Non-owner cannot request deletion
	if _, err := orgSvc.RequestOrganizationDeletion(orgA.ID, member.ID, orgA.Name); err == nil || !strings.Contains(err.Error(), "only organization owner") {
		t.Fatalf("expected non-owner rejection, got: %v", err)
	}

	// 2. Owner cannot request deletion while apps still exist
	if _, err := orgSvc.RequestOrganizationDeletion(orgA.ID, owner.ID, orgA.Name); err == nil || !strings.Contains(err.Error(), "applications still exist") {
		t.Fatalf("expected app existence rejection, got: %v", err)
	}

	// Delete appA, still blocked by other member
	if err := orgSvc.DeleteOrgApp(orgA.ID, appA.ID); err != nil {
		t.Fatalf("delete appA: %v", err)
	}
	if _, err := orgSvc.RequestOrganizationDeletion(orgA.ID, owner.ID, orgA.Name); err == nil || !strings.Contains(err.Error(), "other members still exist") {
		t.Fatalf("expected other members rejection, got: %v", err)
	}

	// Remove other member -> now deletion request succeeds
	if err := orgSvc.RemoveMemberForActor(rbac.SystemActor(), orgA.ID, member.ID); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	scheduledOrg, err := orgSvc.RequestOrganizationDeletion(orgA.ID, owner.ID, orgA.Name)
	if err != nil {
		t.Fatalf("request deletion failed: %v", err)
	}
	if scheduledOrg.DeletionScheduledAt == nil || scheduledOrg.DeletionRequestedAt == nil {
		t.Fatalf("expected deletion timestamps to be set")
	}
	if diff := scheduledOrg.DeletionScheduledAt.Sub(*scheduledOrg.DeletionRequestedAt); diff != OrgDeletionCoolingOffPeriod {
		t.Fatalf("expected 7-day cooling-off period, got %v", diff)
	}

	// 3. During cooling-off period, creating apps or inviting members is blocked
	if _, _, err := orgSvc.CreateOrgApp(orgA.ID, owner.ID, "Blocked App", "", "", []string{"https://x.com/cb"}, nil, "", false, []string{"openid"}, "", nil, nil); err == nil || !strings.Contains(err.Error(), "scheduled for deletion") {
		t.Fatalf("expected app creation blocked during cooling-off, got: %v", err)
	}
	if _, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgA.ID, owner.ID, member.Email, "", ""); err == nil || !strings.Contains(err.Error(), "scheduled for deletion") {
		t.Fatalf("expected invite blocked during cooling-off, got: %v", err)
	}

	// 4. Cancel deletion restores normal state
	cancelledOrg, err := orgSvc.CancelOrganizationDeletion(orgA.ID, owner.ID)
	if err != nil {
		t.Fatalf("cancel deletion failed: %v", err)
	}
	if cancelledOrg.DeletionScheduledAt != nil {
		t.Fatalf("expected deletion_scheduled_at cleared")
	}

	// 5. Re-request deletion and simulate 7 days elapsed -> CleanupExpiredDeletionRequests purges orgA only
	scheduledOrg, err = orgSvc.RequestOrganizationDeletion(orgA.ID, owner.ID, orgA.Slug)
	if err != nil {
		t.Fatalf("re-request deletion failed: %v", err)
	}
	past := time.Now().UTC().Add(-time.Minute)
	scheduledOrg.DeletionScheduledAt = &past
	if err := st.UpdateOrganization(scheduledOrg); err != nil {
		t.Fatalf("backdate deletion_scheduled_at: %v", err)
	}

	if err := orgSvc.CleanupExpiredDeletionRequests(); err != nil {
		t.Fatalf("cleanup expired org deletions: %v", err)
	}

	// Verify orgA and all its resources are completely deleted
	if _, err := st.GetOrganization(orgA.ID); err == nil {
		t.Fatalf("expected orgA to be deleted")
	}
	if groupsA, _ := st.ListOrgGroupsByOrg(orgA.ID); len(groupsA) != 0 {
		t.Fatalf("expected orgA groups deleted, got %d", len(groupsA))
	}
	if deptsA, _ := st.ListOrgDepartments(orgA.ID); len(deptsA) != 0 {
		t.Fatalf("expected orgA departments deleted, got %d", len(deptsA))
	}
	if polsA := st.ListPoliciesByOrg(orgA.ID); len(polsA) != 0 {
		t.Fatalf("expected orgA gateway policies deleted, got %d", len(polsA))
	}
	if sA, _ := st.GetSettings("org_gateway_default_deny:" + orgA.ID); sA["org_gateway_default_deny:"+orgA.ID] != "" {
		t.Fatalf("expected orgA gateway setting deleted")
	}
	if logsA, totalA, _ := st.ListOrgAccessLogsByOrgPaginated(orgA.ID, true, 1, 20); len(logsA) != 0 || totalA != 0 {
		t.Fatalf("expected orgA logs deleted, got %d", totalA)
	}

	// Verify orgB, platform policy, and owner/member personal users are 100% untouched!
	if _, err := st.GetOrganization(orgB.ID); err != nil {
		t.Fatalf("orgB must remain intact: %v", err)
	}
	if _, err := st.GetApp(appB.ID); err != nil {
		t.Fatalf("orgB app must remain intact: %v", err)
	}
	if groupsB, _ := st.ListOrgGroupsByOrg(orgB.ID); len(groupsB) != 1 {
		t.Fatalf("orgB groups must remain intact, got %d", len(groupsB))
	}
	if deptsB, _ := st.ListOrgDepartments(orgB.ID); len(deptsB) != 1 {
		t.Fatalf("orgB departments must remain intact, got %d", len(deptsB))
	}
	if polsB := st.ListPoliciesByOrg(orgB.ID); len(polsB) != 1 {
		t.Fatalf("orgB gateway policy must remain intact, got %d", len(polsB))
	}
	foundPlatformPolicy := false
	for _, p := range st.ListPoliciesByOrg("") {
		if p.ID == "pol_platform" {
			foundPlatformPolicy = true
		}
	}
	if !foundPlatformPolicy {
		t.Fatalf("platform gateway policy must remain intact")
	}
	if sB, _ := st.GetSettings("org_gateway_default_deny:" + orgB.ID); sB["org_gateway_default_deny:"+orgB.ID] != "true" {
		t.Fatalf("orgB gateway setting must remain intact")
	}
	if _, totalB, _ := st.ListOrgAccessLogsByOrgPaginated(orgB.ID, true, 1, 20); totalB != 1 {
		t.Fatalf("orgB logs must remain intact, got %d", totalB)
	}
	if _, err := st.GetUser(owner.ID); err != nil {
		t.Fatalf("owner personal account must remain intact: %v", err)
	}
	if _, err := st.GetUser(member.ID); err != nil {
		t.Fatalf("member personal account must remain intact: %v", err)
	}
}

func TestGetOrganizationDeletionCheckExceeding1000MembersExactCount(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)

	baseTime := time.Now().UTC().Add(-48 * time.Hour)
	owner := domain.User{
		ID:          "owner_large",
		Email:       "owner_large@example.com",
		DisplayName: "Large Org Owner",
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypePersonal,
		Status:      domain.UserActive,
		CreatedAt:   baseTime,
	}
	if err := st.CreateUser(owner); err != nil {
		t.Fatalf("create owner: %v", err)
	}
	orgItem, err := orgSvc.CreateOrganization(owner.ID, "Large Org", "large-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	// Ensure owner has the earliest JoinedAt so DESC pagination places owner past page 1 (>1000).
	if err := st.UpsertOrgMember(domain.OrgMember{
		ID:        "om_owner_large",
		OrgID:     orgItem.ID,
		UserID:    owner.ID,
		Status:    domain.OrgMemberActive,
		JoinedAt:  baseTime,
		UpdatedAt: baseTime,
	}); err != nil {
		t.Fatalf("upsert owner member: %v", err)
	}

	const otherMembers = 1004
	for i := 0; i < otherMembers; i++ {
		uid := fmt.Sprintf("member_%04d", i)
		joined := baseTime.Add(time.Duration(i+1) * time.Second)
		if err := st.CreateUser(domain.User{
			ID:          uid,
			Email:       fmt.Sprintf("m%04d@example.com", i),
			DisplayName: uid,
			Role:        domain.RoleUser,
			AccountType: domain.AccountTypePersonal,
			Status:      domain.UserActive,
			CreatedAt:   joined,
		}); err != nil {
			t.Fatalf("create user %s: %v", uid, err)
		}
		if err := st.UpsertOrgMember(domain.OrgMember{
			ID:        "om_" + uid,
			OrgID:     orgItem.ID,
			UserID:    uid,
			Status:    domain.OrgMemberActive,
			JoinedAt:  joined,
			UpdatedAt: joined,
		}); err != nil {
			t.Fatalf("upsert member %s: %v", uid, err)
		}
	}

	check, err := orgSvc.GetOrganizationDeletionCheck(orgItem.ID, owner.ID)
	if err != nil {
		t.Fatalf("GetOrganizationDeletionCheck failed: %v", err)
	}
	if check.OtherMemberCount != otherMembers {
		t.Fatalf("expected exact OtherMemberCount=%d (excluding owner), got %d", otherMembers, check.OtherMemberCount)
	}
	if check.CanDelete {
		t.Fatalf("expected CanDelete=false while %d other members exist", otherMembers)
	}
}
