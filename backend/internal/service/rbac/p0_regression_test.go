package rbac

import (
	"slices"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store/memory"
)

func TestBindPlatformSuperAdminPreservesUserMFA(t *testing.T) {
	st := memory.NewStore()
	svc := NewService(st)
	if err := svc.EnsureBuiltinPlatformRoles(); err != nil {
		t.Fatalf("EnsureBuiltinPlatformRoles: %v", err)
	}
	superRole, err := st.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		t.Fatalf("find super role: %v", err)
	}

	u := domain.User{
		ID:                    "u_mfa_candidate",
		Email:                 "mfa_admin@example.com",
		Role:                  domain.RoleUser,
		Status:                domain.UserActive,
		MFAEnabled:            true,
		MFAMethod:             "totp",
		MFASecret:             "enc:v1:dummysecret",
		MFARecoveryCodeHashes: []string{"hash1"},
		CreatedAt:             time.Now().UTC(),
	}
	if err := st.CreateUser(u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if _, err := svc.BindRole(SystemActor(), domain.RoleScopePlatform, "", domain.RoleSubjectUser, u.ID, superRole.ID); err != nil {
		t.Fatalf("BindRole super admin: %v", err)
	}

	updated, err := st.GetUser(u.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if updated.Role != domain.RoleAdmin {
		t.Fatalf("expected role=%s, got %s", domain.RoleAdmin, updated.Role)
	}
	if !updated.MFAEnabled || updated.MFAMethod != "totp" || updated.MFASecret != "enc:v1:dummysecret" {
		t.Fatalf("expected user MFA to be preserved on super-admin promotion, got enabled=%v method=%q secret=%q",
			updated.MFAEnabled, updated.MFAMethod, updated.MFASecret)
	}
}

func TestSecondaryOrgOwnerGetsFullPermissionFallbackInResolver(t *testing.T) {
	st := memory.NewStore()
	svc := NewService(st)
	now := time.Now().UTC()

	org := domain.Organization{
		ID:          "org_co_owner",
		Slug:        "org-co-owner",
		Name:        "Co Owner Org",
		OwnerUserID: "u_primary_founder",
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := st.CreateOrganization(org); err != nil {
		t.Fatalf("create org: %v", err)
	}

	// Simulate an older DB org_owner role row whose stored Permissions slice became stale/incomplete.
	staleOwnerRole := domain.RBACRole{
		ID:          "role_stale_owner",
		Scope:       domain.RoleScopeOrg,
		OrgID:       org.ID,
		Code:        domain.RoleCodeOrgOwner,
		Name:        "Organization Owner",
		IsBuiltin:   true,
		DataScope:   domain.RoleDataScopeDepartmentAndSub,
		Permissions: []string{domain.PermOrgOverviewRead},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := st.CreateRole(staleOwnerRole); err != nil {
		t.Fatalf("create stale owner role: %v", err)
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_co_owner",
		Scope:       domain.RoleScopeOrg,
		OrgID:       org.ID,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   "u_co_owner",
		RoleID:      staleOwnerRole.ID,
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("bind co-owner: %v", err)
	}

	_, perms, scopeMap := svc.ResolveOrgPermissionsWithScope(org.ID, "u_co_owner")
	if !slices.Contains(perms, domain.PermOrgWildcard) {
		t.Fatalf("expected co-owner perms to include %s, got %v", domain.PermOrgWildcard, perms)
	}
	for _, code := range AllOrgPermissionCodes() {
		if !slices.Contains(perms, code) {
			t.Fatalf("expected co-owner perms to include %s", code)
		}
		if scopeMap[code] != domain.RoleDataScopeAll {
			t.Fatalf("expected co-owner scope for %s to be all, got %s", code, scopeMap[code])
		}
	}
}

func TestDeleteOrganizationAndResourcesCascadeCleanAPIResourcesAndDelegations(t *testing.T) {
	st := memory.NewStore()
	now := time.Now().UTC()

	org := domain.Organization{
		ID:          "org_cascade",
		Slug:        "org-cascade",
		Name:        "Org Cascade",
		OwnerUserID: "u_owner",
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	_ = st.CreateOrganization(org)
	_, _ = st.CreateApp(domain.ClientApp{
		ID:          "app_c1",
		OrgID:       org.ID,
		OwnerUserID: "u_owner",
		ClientID:    "cid_c1",
		Name:        "App C1",
		Status:      domain.AppApproved,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	_ = st.CreateOrgGroup(domain.OrgGroup{
		ID:          "grp_c1",
		OrgID:       org.ID,
		OwnerUserID: "u_owner",
		Name:        "Grp C1",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	_ = st.UpsertOrgResourceDelegation(domain.OrgResourceDelegation{
		ID:              "del_app",
		OrgID:           org.ID,
		ResourceType:    domain.OrgResourceTypeApp,
		ResourceID:      "app_c1",
		UserID:          "u_delegate",
		PermissionLevel: domain.OrgDelegationLevelManage,
	})
	_ = st.UpsertOrgResourceDelegation(domain.OrgResourceDelegation{
		ID:              "del_grp",
		OrgID:           org.ID,
		ResourceType:    domain.OrgResourceTypeGroup,
		ResourceID:      "grp_c1",
		UserID:          "u_delegate",
		PermissionLevel: domain.OrgDelegationLevelManage,
	})
	_ = st.UpsertAPIResource(domain.APIResource{
		ID:         "apires_org_1",
		OrgID:      org.ID,
		Identifier: "https://api.cascade-test.example",
		Name:       "Org API",
		Enabled:    true,
	})
	_ = st.UpsertAPIResource(domain.APIResource{
		ID:         "apires_platform_1",
		OrgID:      "",
		Identifier: "https://api.platform.example",
		Name:       "Platform API",
		Enabled:    true,
	})

	// Deleting app & group cleans their respective delegations
	if err := st.DeleteApp("app_c1"); err != nil {
		t.Fatalf("DeleteApp: %v", err)
	}
	if dels, _ := st.ListOrgResourceDelegations(org.ID, domain.OrgResourceTypeApp, "app_c1"); len(dels) != 0 {
		t.Fatalf("expected app delegations cleaned after DeleteApp, got %d", len(dels))
	}
	if err := st.DeleteOrgGroup("grp_c1"); err != nil {
		t.Fatalf("DeleteOrgGroup: %v", err)
	}
	if dels, _ := st.ListOrgResourceDelegations(org.ID, domain.OrgResourceTypeGroup, "grp_c1"); len(dels) != 0 {
		t.Fatalf("expected group delegations cleaned after DeleteOrgGroup, got %d", len(dels))
	}

	// Re-add an org delegation and verify DeleteOrganization releases org APIResource identifier while preserving platform APIResource.
	_ = st.UpsertOrgResourceDelegation(domain.OrgResourceDelegation{
		ID:              "del_org_residual",
		OrgID:           org.ID,
		ResourceType:    domain.OrgResourceTypeApp,
		ResourceID:      "app_residual",
		UserID:          "u_delegate",
		PermissionLevel: domain.OrgDelegationLevelManage,
	})
	if err := st.DeleteOrganization(org.ID); err != nil {
		t.Fatalf("DeleteOrganization: %v", err)
	}
	if _, err := st.FindAPIResourceByIdentifier("https://api.cascade-test.example"); err == nil {
		t.Fatalf("expected deleted org's APIResource identifier to be released")
	}
	if _, err := st.FindAPIResourceByIdentifier("https://api.platform.example"); err != nil {
		t.Fatalf("expected platform APIResource to remain intact, got err: %v", err)
	}
	if dels, _ := st.ListUserOrgResourceDelegations(org.ID, "u_delegate"); len(dels) != 0 {
		t.Fatalf("expected org delegations cleaned after DeleteOrganization, got %d", len(dels))
	}
}
