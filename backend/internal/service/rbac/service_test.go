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

	// Bind super admin to adminUser, then verify removing the last super admin is blocked.
	superRole, err := st.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		t.Fatalf("super admin role not found: %v", err)
	}
	binding, err := rbacSvc.BindRole(domain.RoleScopePlatform, "", domain.RoleSubjectUser, adminUser.ID, superRole.ID)
	if err != nil {
		t.Fatalf("bind super admin failed: %v", err)
	}
	if err := rbacSvc.UnbindRole(domain.RoleScopePlatform, "", binding.ID); err == nil {
		t.Fatalf("expected error when removing last super admin")
	}

	// Create organization & department hierarchy: Root -> Engineering -> Backend.
	createdOrg, err := orgSvc.CreateOrganization(adminUser.ID, "Acme Corp", "acme-corp", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org failed: %v", err)
	}
	rootDept, err := orgSvc.CreateDepartment(createdOrg.ID, "", "Headquarters", 1)
	if err != nil {
		t.Fatalf("create root dept failed: %v", err)
	}
	engDept, err := orgSvc.CreateDepartment(createdOrg.ID, rootDept.ID, "Engineering", 2)
	if err != nil {
		t.Fatalf("create child dept failed: %v", err)
	}

	// Cycle detection: cannot move rootDept under engDept.
	if _, err := orgSvc.UpdateDepartment(createdOrg.ID, rootDept.ID, engDept.ID, "Headquarters", 1); err == nil {
		t.Fatalf("expected cycle detection error when moving department into descendant")
	}

	// Invite normalUser, accept, assign to engDept, and bind custom role to rootDept (ancestor!).
	inv, err := orgSvc.InviteMember(createdOrg.ID, adminUser.ID, normalUser.Email, "", engDept.ID)
	if err != nil {
		t.Fatalf("invite member failed: %v", err)
	}
	if _, err := orgSvc.AcceptInvitation(inv.Token, normalUser); err != nil {
		t.Fatalf("accept invitation failed: %v", err)
	}

	customRole, err := rbacSvc.CreateRole(domain.RoleScopeOrg, createdOrg.ID, "dept_auditor", "Dept Auditor", "", domain.RoleDataScopeAll, []string{domain.PermOrgAuditRead})
	if err != nil {
		t.Fatalf("create custom org role failed: %v", err)
	}
	if _, err := rbacSvc.BindRole(domain.RoleScopeOrg, createdOrg.ID, domain.RoleSubjectDepartment, rootDept.ID, customRole.ID); err != nil {
		t.Fatalf("bind role to ancestor dept failed: %v", err)
	}

	// Create custom group, add normalUser, bind app-read role to group.
	grp := domain.DeveloperGroup{
		ID:          "grp_beta",
		OwnerUserID: adminUser.ID,
		OrgID:       createdOrg.ID,
		Name:        "Beta Team",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	_ = st.CreateDeveloperGroup(grp)
	_ = st.AddDeveloperGroupMember(grp.ID, normalUser.ID)

	groupRole, err := rbacSvc.CreateRole(domain.RoleScopeOrg, createdOrg.ID, "app_viewer", "App Viewer", "", domain.RoleDataScopeAll, []string{domain.PermOrgAppsRead})
	if err != nil {
		t.Fatalf("create group role failed: %v", err)
	}
	if _, err := rbacSvc.BindRole(domain.RoleScopeOrg, createdOrg.ID, domain.RoleSubjectGroup, grp.ID, groupRole.ID); err != nil {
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

	// Verify managed employee account has ONLY org identity (no personal identity) and freezes on offboard.
	managed, err := orgSvc.CreateManagedMember(createdOrg.ID, "emp1@acme.com", "Alice", "Password123!", "E001", "Engineer", "", []string{engDept.ID})
	if err != nil {
		t.Fatalf("create managed member failed: %v", err)
	}
	managedUser, _ := st.GetUser(managed.UserID)
	managedIdentities, _, _ := orgSvc.BuildUserIdentities(managedUser)
	if len(managedIdentities) != 1 || managedIdentities[0].Type != "org" {
		t.Fatalf("expected exactly 1 org identity for managed user, got %+v", managedIdentities)
	}
	if err := orgSvc.RemoveMember(createdOrg.ID, managed.UserID); err != nil {
		t.Fatalf("remove managed member failed: %v", err)
	}
	offboardedUser, _ := st.GetUser(managed.UserID)
	if offboardedUser.Status != domain.UserFrozen {
		t.Fatalf("expected managed user to be frozen upon offboarding, got %s", offboardedUser.Status)
	}
}
