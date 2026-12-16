package org_test

import (
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrgResourceDelegationAndPrivilegeEscalationGuard(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	now := time.Now().UTC()
	owner := domain.User{
		ID:          "u_del_owner",
		Email:       "del-owner@example.com",
		DisplayName: "Owner",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	_ = st.CreateUser(owner)
	delegateUser := domain.User{
		ID:          "u_del_mgr",
		Email:       "del-mgr@example.com",
		DisplayName: "Delegate Manager",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	_ = st.CreateUser(delegateUser)
	targetMember := domain.User{
		ID:          "u_del_target",
		Email:       "del-target@example.com",
		DisplayName: "Target Member",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	_ = st.CreateUser(targetMember)

	orgItem, err := orgSvc.CreateOrganization(owner.ID, "Delegation Org", "del-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	_ = st.UpsertOrgMember(domain.OrgMember{
		ID: "m_mgr", OrgID: orgItem.ID, UserID: delegateUser.ID, Status: domain.OrgMemberActive, JoinedAt: now,
	})
	_ = st.UpsertOrgMember(domain.OrgMember{
		ID: "m_tgt", OrgID: orgItem.ID, UserID: targetMember.ID, Status: domain.OrgMemberActive, JoinedAt: now,
	})

	app1, _, err := orgSvc.CreateOrgApp(orgItem.ID, owner.ID, "App 1", "", "", []string{"https://a1.example.com/cb"}, nil, "", false, []string{"openid"}, "", nil, nil)
	if err != nil {
		t.Fatalf("create app1: %v", err)
	}
	app2, _, err := orgSvc.CreateOrgApp(orgItem.ID, owner.ID, "App 2", "", "", []string{"https://a2.example.com/cb"}, nil, "", false, []string{"openid"}, "", nil, nil)
	if err != nil {
		t.Fatalf("create app2: %v", err)
	}

	groupNormal, err := orgSvc.CreateOrgGroup(orgItem.ID, owner.ID, "Normal Group", "")
	if err != nil {
		t.Fatalf("create groupNormal: %v", err)
	}
	groupOther, err := orgSvc.CreateOrgGroup(orgItem.ID, owner.ID, "Other Group", "")
	if err != nil {
		t.Fatalf("create groupOther: %v", err)
	}
	groupRoleBound, err := orgSvc.CreateOrgGroup(orgItem.ID, owner.ID, "Admin Role Group", "")
	if err != nil {
		t.Fatalf("create groupRoleBound: %v", err)
	}

	// Bind an org admin role to groupRoleBound.
	orgRoles, _ := rbacSvc.ListRoles(domain.RoleScopeOrg, orgItem.ID)
	var orgAdminRoleID string
	for _, r := range orgRoles {
		if r.Code == domain.RoleCodeOrgAdmin {
			orgAdminRoleID = r.ID
			break
		}
	}
	if orgAdminRoleID == "" {
		t.Fatalf("expected org_admin role to exist")
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_grp_admin",
		Scope:       domain.RoleScopeOrg,
		OrgID:       orgItem.ID,
		SubjectType: domain.RoleSubjectGroup,
		SubjectID:   groupRoleBound.ID,
		RoleID:      orgAdminRoleID,
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("bind org_admin role to groupRoleBound: %v", err)
	}

	// Grant delegateUser manage access to app1, groupNormal, and groupRoleBound.
	if _, err := orgSvc.UpsertResourceDelegate(orgItem.ID, owner.ID, domain.OrgResourceTypeApp, app1.ID, delegateUser.ID, domain.OrgDelegationLevelManage); err != nil {
		t.Fatalf("delegate app1: %v", err)
	}
	if _, err := orgSvc.UpsertResourceDelegate(orgItem.ID, owner.ID, domain.OrgResourceTypeGroup, groupNormal.ID, delegateUser.ID, domain.OrgDelegationLevelManage); err != nil {
		t.Fatalf("delegate groupNormal: %v", err)
	}
	if _, err := orgSvc.UpsertResourceDelegate(orgItem.ID, owner.ID, domain.OrgResourceTypeGroup, groupRoleBound.ID, delegateUser.ID, domain.OrgDelegationLevelManage); err != nil {
		t.Fatalf("delegate groupRoleBound: %v", err)
	}

	actor := rbacSvc.BuildOrgActor(orgItem, delegateUser.ID)

	// 1. Actor sees only delegated app1 (not app2).
	visibleApps := orgSvc.ListOrgAppsForActor(actor, orgItem.ID)
	if len(visibleApps) != 1 || visibleApps[0].ID != app1.ID {
		t.Fatalf("expected delegate to see only app1, got %d apps", len(visibleApps))
	}

	// 2. Access logs are filtered to app1 only.
	orgSvc.RecordOrgAuditLog(orgItem.ID, owner.ID, "org.app.update", "app", app1.ID, nil)
	orgSvc.RecordOrgAuditLog(orgItem.ID, owner.ID, "org.app.update", "app", app2.ID, nil)
	orgSvc.RecordOrgAuditLog(orgItem.ID, owner.ID, "org.settings.update", "organization", orgItem.ID, nil)
	logs, total, err := orgSvc.ListOrgAccessLogViewsForActor(actor, orgItem.ID, 1, 20)
	if err != nil || total != 1 || len(logs) != 1 || logs[0].TargetID != app1.ID {
		t.Fatalf("expected only app1 access log, got total=%d len=%d err=%v", total, len(logs), err)
	}

	// 3. Delegate can add members to normal delegated group.
	added, _, err := orgSvc.BatchAddOrgGroupMembersForActor(actor, orgItem.ID, groupNormal.ID, []string{targetMember.ID}, "", false)
	if err != nil || added != 1 {
		t.Fatalf("expected delegate to add member to normal group, got added=%d err=%v", added, err)
	}

	// 4. Cross-group transfer to undelegated groupOther MUST be blocked.
	if _, _, _, err := orgSvc.BatchTransferOrgGroupMembersForActor(actor, orgItem.ID, groupNormal.ID, groupOther.ID, []string{targetMember.ID}, "move"); err == nil || !strings.Contains(err.Error(), "no manage permission on target group") {
		t.Fatalf("expected transfer to undelegated groupOther to fail, got err=%v", err)
	}

	// 5. Privilege-escalation guard: delegate CANNOT mutate members of RBAC role-bound groupRoleBound!
	if _, _, err := orgSvc.BatchAddOrgGroupMembersForActor(actor, orgItem.ID, groupRoleBound.ID, []string{delegateUser.ID}, "", false); err == nil || !strings.Contains(err.Error(), "role-bound group") {
		t.Fatalf("expected privilege escalation via role-bound group to be blocked, got err=%v", err)
	}

	// 6. Cascade cleanup: deleting app1 removes its delegations.
	if err := orgSvc.DeleteOrgApp(orgItem.ID, app1.ID); err != nil {
		t.Fatalf("delete app1: %v", err)
	}
	actorAfterDelete := rbacSvc.BuildOrgActor(orgItem, delegateUser.ID)
	if actorAfterDelete.HasDelegatedResource(domain.OrgResourceTypeApp, app1.ID, domain.OrgDelegationLevelRead) {
		t.Fatalf("expected app1 delegation to be cascade-deleted")
	}
}
