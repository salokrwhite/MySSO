package rbac_test

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestRBACInheritanceAndProtection(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	if err := rbacSvc.EnsureBuiltinPlatformRoles(); err != nil {
		t.Fatalf("seed platform roles failed: %v", err)
	}

	users := st.ListUsers()
	if len(users) < 2 {
		t.Fatalf("expected seeded users in memory store")
	}
	var adminUser, normalUser domain.User
	for _, u := range users {
		if u.Role == domain.RoleAdmin {
			adminUser = u
		} else if u.Role == domain.RoleUser {
			normalUser = u
		}
	}

	// Verify removing the last super admin (and self-unbinding super admin even when a second super admin exists) is blocked.
	superRole, err := st.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		t.Fatalf("super admin role not found: %v", err)
	}
	superActor := rbacSvc.BuildPlatformActor(adminUser)
	platBindings, _ := st.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{adminUser.ID})
	var adminSuperBindingID string
	for _, b := range platBindings {
		if b.RoleID == superRole.ID {
			adminSuperBindingID = b.ID
			break
		}
	}
	if adminSuperBindingID == "" {
		b, bindErr := rbacSvc.BindRole(rbac.SystemActor(), domain.RoleScopePlatform, "", domain.RoleSubjectUser, adminUser.ID, superRole.ID)
		if bindErr != nil {
			t.Fatalf("bind super admin failed: %v", bindErr)
		}
		adminSuperBindingID = b.ID
	}
	if err := rbacSvc.UnbindRole(superActor, domain.RoleScopePlatform, "", adminSuperBindingID); err == nil {
		t.Fatalf("expected error when removing own / last super admin role")
	}
	secondAdmin := domain.User{
		ID:          "usr_second_super",
		Email:       "super2@example.com",
		DisplayName: "Second Super",
		Role:        domain.RoleAdmin,
		Status:      domain.UserActive,
		CreatedAt:   time.Now().UTC(),
	}
	_ = st.CreateUser(secondAdmin)
	secondBinding, err := rbacSvc.BindRole(superActor, domain.RoleScopePlatform, "", domain.RoleSubjectUser, secondAdmin.ID, superRole.ID)
	if err != nil {
		t.Fatalf("bind second super admin failed: %v", err)
	}
	// Self-unbinding MUST STILL be rejected even when 2 super admins exist!
	if err := rbacSvc.UnbindRole(superActor, domain.RoleScopePlatform, "", adminSuperBindingID); err == nil {
		t.Fatalf("expected self-unbinding super admin role to be blocked even with multiple super admins")
	}
	if err := rbacSvc.ReplaceSubjectRoles(superActor, domain.RoleScopePlatform, "", domain.RoleSubjectUser, adminUser.ID, []string{}); err == nil {
		t.Fatalf("expected self-replacing super admin role to empty to be blocked")
	}
	// Admin A CAN unbind Admin B's super admin role (leaving Admin A active).
	if err := rbacSvc.UnbindRole(superActor, domain.RoleScopePlatform, "", secondBinding.ID); err != nil {
		t.Fatalf("expected unbinding peer super admin to succeed while one active super admin remains: %v", err)
	}

	// Create organization & department hierarchy: Root -> Engineering -> Backend.
	createdOrg, err := orgSvc.CreateOrganization(adminUser.ID, "Acme Corp", "acme-corp", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org failed: %v", err)
	}
	rootDept, err := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), createdOrg.ID, "", "Headquarters", 1)
	if err != nil {
		t.Fatalf("create root dept failed: %v", err)
	}
	engDept, err := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), createdOrg.ID, rootDept.ID, "Engineering", 2)
	if err != nil {
		t.Fatalf("create child dept failed: %v", err)
	}

	// Cycle detection: cannot move rootDept under engDept.
	if _, err := orgSvc.UpdateDepartmentForActor(rbac.SystemActor(), createdOrg.ID, rootDept.ID, engDept.ID, "Headquarters", 1); err == nil {
		t.Fatalf("expected cycle detection error when moving department into descendant")
	}

	// Invite normalUser, accept, assign to engDept, and bind custom role to rootDept (ancestor!).
	inv, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), createdOrg.ID, adminUser.ID, normalUser.Email, "", engDept.ID)
	if err != nil {
		t.Fatalf("invite member failed: %v", err)
	}
	if _, err := orgSvc.AcceptInvitation(inv.Token, normalUser); err != nil {
		t.Fatalf("accept invitation failed: %v", err)
	}

	ownerActor := rbacSvc.BuildOrgActor(createdOrg, adminUser.ID)
	customRole, err := rbacSvc.CreateRole(ownerActor, domain.RoleScopeOrg, createdOrg.ID, "dept_auditor", "Dept Auditor", "", domain.RoleDataScopeAll, []string{domain.PermOrgAuditRead})
	if err != nil {
		t.Fatalf("create custom org role failed: %v", err)
	}
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, createdOrg.ID, domain.RoleSubjectDepartment, rootDept.ID, customRole.ID); err != nil {
		t.Fatalf("bind role to ancestor dept failed: %v", err)
	}

	// Create custom group, add normalUser, bind app-read role to group.
	grp := domain.OrgGroup{
		ID:          "grp_beta",
		OwnerUserID: adminUser.ID,
		OrgID:       createdOrg.ID,
		Name:        "Beta Team",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	_ = st.CreateOrgGroup(grp)
	_, _ = st.BatchAddOrgGroupMembers(grp.ID, []string{normalUser.ID}, time.Now().UTC())

	groupRole, err := rbacSvc.CreateRole(ownerActor, domain.RoleScopeOrg, createdOrg.ID, "app_viewer", "App Viewer", "", domain.RoleDataScopeAll, []string{domain.PermOrgAppsRead})
	if err != nil {
		t.Fatalf("create group role failed: %v", err)
	}
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, createdOrg.ID, domain.RoleSubjectGroup, grp.ID, groupRole.ID); err != nil {
		t.Fatalf("bind role to group failed: %v", err)
	}

	// Verify normalUser inherits both ancestor department permission AND group permission.
	_, perms := rbacSvc.ResolveOrgRolesAndPermissions(createdOrg.ID, normalUser.ID)
	if !rbac.HasPermission(perms, domain.PermOrgAuditRead) {
		t.Fatalf("expected normalUser to inherit %s from ancestor department, got %v", domain.PermOrgAuditRead, perms)
	}
	if !rbac.HasPermission(perms, domain.PermOrgAppsRead) {
		t.Fatalf("expected normalUser to inherit %s from custom group, got %v", domain.PermOrgAppsRead, perms)
	}

	// Verify multi-identity resolution for normalUser (personal + Acme Corp).
	identities, _, _ := orgSvc.BuildUserIdentities(normalUser)
	if len(identities) != 2 {
		t.Fatalf("expected 2 identities (personal + org) for invited personal user, got %d", len(identities))
	}

	// Verify managed employee account on DNS-verified domain has ONLY org identity (no personal identity) and freezes on offboard.
	if _, err := orgSvc.AdminReplaceOrgEmailDomains(createdOrg.ID, []string{"acme.com"}, false); err != nil {
		t.Fatalf("verify acme.com failed: %v", err)
	}
	managed, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), createdOrg.ID, "emp1@acme.com", "Alice", "Password123!", "E001", "Engineer", "", []string{engDept.ID})
	if err != nil {
		t.Fatalf("create managed member failed: %v", err)
	}
	managedUser, _ := st.GetUser(managed.UserID)
	managedIdentities, _, _ := orgSvc.BuildUserIdentities(managedUser)
	if len(managedIdentities) != 1 || managedIdentities[0].Type != "org" {
		t.Fatalf("expected exactly 1 org identity for managed user, got %+v", managedIdentities)
	}
	if err := orgSvc.RemoveMemberForActor(rbac.SystemActor(), createdOrg.ID, managed.UserID); err != nil {
		t.Fatalf("remove managed member failed: %v", err)
	}
	offboardedUser, _ := st.GetUser(managed.UserID)
	if offboardedUser.Status != domain.UserFrozen {
		t.Fatalf("expected managed user to be frozen upon offboarding, got %s", offboardedUser.Status)
	}
}

func TestRBACPrivilegeAttenuationBuiltinImmutabilityAndOwnerProtection(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	if err := rbacSvc.EnsureBuiltinPlatformRoles(); err != nil {
		t.Fatalf("seed platform roles failed: %v", err)
	}

	var ownerUser, subAdminUser, otherUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
		} else if u.Role == domain.RoleUser {
			subAdminUser = u
		}
	}
	otherUser = domain.User{
		ID:          "usr_other_org",
		Email:       "other@outside.com",
		DisplayName: "Other",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
	}
	_ = st.CreateUser(otherUser)

	orgA, err := orgSvc.CreateOrganization(ownerUser.ID, "Org Alpha", "org-alpha", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA failed: %v", err)
	}
	orgB, err := orgSvc.CreateOrganization(ownerUser.ID, "Org Beta", "org-beta", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgB failed: %v", err)
	}

	// Add subAdminUser to Org Alpha and grant ONLY roles:read + roles:write + members:read
	inv, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgA.ID, ownerUser.ID, subAdminUser.Email, "", "")
	if err != nil {
		t.Fatalf("invite subAdminUser: %v", err)
	}
	if _, err := orgSvc.AcceptInvitation(inv.Token, subAdminUser); err != nil {
		t.Fatalf("accept invitation: %v", err)
	}

	ownerActor := rbacSvc.BuildOrgActor(orgA, ownerUser.ID)
	limitedRoleManager, err := rbacSvc.CreateRole(
		ownerActor,
		domain.RoleScopeOrg,
		orgA.ID,
		"limited_role_mgr",
		"Limited Role Manager",
		"",
		domain.RoleDataScopeAll,
		[]string{domain.PermOrgRolesRead, domain.PermOrgRolesWrite, domain.PermOrgMembersRead},
	)
	if err != nil {
		t.Fatalf("create limited_role_mgr: %v", err)
	}
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectUser, subAdminUser.ID, limitedRoleManager.ID); err != nil {
		t.Fatalf("bind limited_role_mgr: %v", err)
	}

	subActor := rbacSvc.BuildOrgActor(orgA, subAdminUser.ID)

	// 1. Privilege attenuation: subAdminUser MUST NOT create a role with org:* or org.apps:write
	if _, err := rbacSvc.CreateRole(
		subActor,
		domain.RoleScopeOrg,
		orgA.ID,
		"escalated_wildcard",
		"Escalated Wildcard",
		"",
		domain.RoleDataScopeAll,
		[]string{domain.PermOrgWildcard},
	); err == nil {
		t.Fatalf("expected privilege attenuation error when granting org:* without owner privilege")
	}
	if _, err := rbacSvc.CreateRole(
		subActor,
		domain.RoleScopeOrg,
		orgA.ID,
		"escalated_apps",
		"Escalated Apps",
		"",
		domain.RoleDataScopeAll,
		[]string{domain.PermOrgAppsWrite},
	); err == nil {
		t.Fatalf("expected privilege attenuation error when granting org.apps:write not held by actor")
	}

	// 2. Privilege attenuation on BindRole: subAdminUser MUST NOT bind builtin owner role to themselves
	ownerRole, err := st.FindRoleByCode(domain.RoleScopeOrg, orgA.ID, domain.RoleCodeOrgOwner)
	if err != nil {
		t.Fatalf("find owner role: %v", err)
	}
	if _, err := rbacSvc.BindRole(subActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectUser, subAdminUser.ID, ownerRole.ID); err == nil {
		t.Fatalf("expected privilege attenuation error when binding owner role without holding org:*")
	}

	// 3. Builtin role immutability: even owner MUST NOT mutate or delete builtin roles
	if _, err := rbacSvc.UpdateRole(ownerActor, domain.RoleScopeOrg, orgA.ID, ownerRole.ID, "Tampered", "", domain.RoleDataScopeAll, []string{domain.PermOrgOverviewRead}); err == nil {
		t.Fatalf("expected builtin role update to be rejected")
	}
	if err := rbacSvc.DeleteRole(ownerActor, domain.RoleScopeOrg, orgA.ID, ownerRole.ID); err == nil {
		t.Fatalf("expected builtin role deletion to be rejected")
	}

	// 4. Cross-org subject binding prevention: cannot bind non-member or Org B department into Org A
	deptB, err := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgB.ID, "", "Beta Dept", 1)
	if err != nil {
		t.Fatalf("create deptB: %v", err)
	}
	subsetRole, err := rbacSvc.CreateRole(subActor, domain.RoleScopeOrg, orgA.ID, "member_viewer", "Member Viewer", "", domain.RoleDataScopeAll, []string{domain.PermOrgMembersRead})
	if err != nil {
		t.Fatalf("create subsetRole: %v", err)
	}
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectUser, otherUser.ID, subsetRole.ID); err == nil {
		t.Fatalf("expected binding non-member user to org role to fail")
	}
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectDepartment, deptB.ID, subsetRole.ID); err == nil {
		t.Fatalf("expected binding Org B department to Org A role to fail")
	}

	// 5. Primary OwnerUserID protection: even if owner binds a second owner, second owner CANNOT unbind primary owner's owner role
	if _, err := rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgA.ID, domain.RoleSubjectUser, subAdminUser.ID, ownerRole.ID); err != nil {
		t.Fatalf("owner binding second owner failed: %v", err)
	}
	secondOwnerActor := rbacSvc.BuildOrgActor(orgA, subAdminUser.ID)
	bindings, _ := st.ListRoleBindings(domain.RoleScopeOrg, orgA.ID)
	var primaryOwnerBindingID string
	for _, b := range bindings {
		if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == ownerUser.ID && b.RoleID == ownerRole.ID {
			primaryOwnerBindingID = b.ID
			break
		}
	}
	if primaryOwnerBindingID == "" {
		t.Fatalf("primary owner binding not found")
	}
	if err := rbacSvc.UnbindRole(secondOwnerActor, domain.RoleScopeOrg, orgA.ID, primaryOwnerBindingID); err == nil {
		t.Fatalf("expected primary organization OwnerUserID unbind to be blocked")
	}
}
