package appauthz

import (
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/admin"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func boolPtr(v bool) *bool { return &v }

func setupTestEnv(t *testing.T) (*Service, *memory.MemoryStore, domain.Organization, domain.ClientApp, domain.User) {
	t.Helper()
	st := memory.NewStore()
	ac := accesscontrol.New(&deps.Deps{Store: st})
	rbacSvc := rbac.NewService(st)
	svc := New(st, ac, rbacSvc)

	now := time.Now().UTC()
	owner := domain.User{
		ID:          "user-owner",
		Email:       "owner@example.com",
		DisplayName: "Owner",
		Role:        domain.RoleUser,
		Status:      "active",
		CreatedAt:   now,
	}
	if err := st.CreateUser(owner); err != nil {
		t.Fatalf("create owner: %v", err)
	}

	org := domain.Organization{
		ID:          "org-1",
		Name:        "Acme Corp",
		Slug:        "acme",
		OwnerUserID: owner.ID,
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := st.CreateOrganization(org); err != nil {
		t.Fatalf("create org: %v", err)
	}
	if err := st.UpsertOrgMember(domain.OrgMember{
		ID:        "mem-owner",
		OrgID:     org.ID,
		UserID:    owner.ID,
		Status:    domain.OrgMemberActive,
		JoinedAt:  now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("create owner member: %v", err)
	}

	app, err := st.CreateApp(domain.ClientApp{
		ID:          "app-1",
		ClientID:    "client-app-1",
		Name:        "Order Portal",
		OrgID:       org.ID,
		OwnerUserID: owner.ID,
		Status:      domain.AppApproved,
		AccessScope: domain.AppAccessScopeAllUsers,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}
	return svc, st, org, app, owner
}

func TestResourceTreeCRUDAndCycleDetection(t *testing.T) {
	svc, _, org, app, _ := setupTestEnv(t)

	root, err := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		Code:      "order",
		Name:      "Order Module",
		Type:      domain.AppResourceTypeMenu,
		Path:      "/orders",
		SortOrder: 1,
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create root resource: %v", err)
	}

	child, err := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		ParentID:   root.ID,
		Code:       "order:list",
		Name:       "Order List",
		Type:       domain.AppResourceTypeAPI,
		Path:       "/api/orders",
		HTTPMethod: "GET",
		SortOrder:  1,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create child resource: %v", err)
	}

	// Duplicate code should fail
	if _, err := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		Code:    "order:list",
		Name:    "Dup",
		Type:    domain.AppResourceTypeAPI,
		Enabled: true,
	}); err == nil {
		t.Fatalf("expected duplicate resource code error")
	}

	// Cycle detection: root cannot become child of its descendant
	if _, err := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		ID:       root.ID,
		ParentID: child.ID,
		Code:     root.Code,
		Name:     root.Name,
		Type:     root.Type,
		Enabled:  true,
	}); err == nil {
		t.Fatalf("expected cycle detection error")
	}

	items, tree, err := svc.ListResources(org.ID, app.ID)
	if err != nil {
		t.Fatalf("list resources: %v", err)
	}
	if len(items) != 2 || len(tree) != 1 || len(tree[0].Children) != 1 {
		t.Fatalf("unexpected tree structure: items=%d tree=%d", len(items), len(tree))
	}

	// Deleting root while child exists should be rejected
	if err := svc.DeleteResource(org.ID, app.ID, root.ID); err == nil {
		t.Fatalf("expected error when deleting parent with child resources")
	}
	// Deleting child then root succeeds
	if err := svc.DeleteResource(org.ID, app.ID, child.ID); err != nil {
		t.Fatalf("delete child: %v", err)
	}
	if err := svc.DeleteResource(org.ID, app.ID, root.ID); err != nil {
		t.Fatalf("delete root: %v", err)
	}
	items, _, err = svc.ListResources(org.ID, app.ID)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 resources after deleting child and root, got %d", len(items))
	}
}

func TestRoleAssignmentCrossAppIsolationAndResolution(t *testing.T) {
	svc, st, org, app, owner := setupTestEnv(t)
	now := time.Now().UTC()

	// Create second app in same org for cross-app isolation test
	otherApp, _ := st.CreateApp(domain.ClientApp{
		ID:          "app-2",
		ClientID:    "client-app-2",
		Name:        "Other App",
		OrgID:       org.ID,
		OwnerUserID: owner.ID,
		Status:      domain.AppApproved,
		AccessScope: domain.AppAccessScopeAllUsers,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	otherRes, err := svc.UpsertResource(org.ID, otherApp.ID, UpsertResourceInput{
		Code:    "other:read",
		Name:    "Other Read",
		Type:    domain.AppResourceTypeAPI,
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("create other resource: %v", err)
	}

	// Create resources for app-1
	resMenu, _ := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		Code:    "order:menu",
		Name:    "Orders",
		Type:    domain.AppResourceTypeMenu,
		Enabled: true,
	})
	resApprove, _ := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		ParentID: resMenu.ID,
		Code:     "order:approve",
		Name:     "Approve",
		Type:     domain.AppResourceTypeButton,
		Enabled:  true,
	})
	resExport, _ := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		ParentID: resMenu.ID,
		Code:     "order:export",
		Name:     "Export",
		Type:     domain.AppResourceTypeAPI,
		Enabled:  true,
	})
	resDisabled, _ := svc.UpsertResource(org.ID, app.ID, UpsertResourceInput{
		Code:    "order:disabled",
		Name:    "Disabled",
		Type:    domain.AppResourceTypeAPI,
		Enabled: false,
	})

	roleUser, _ := svc.UpsertRole(org.ID, app.ID, UpsertRoleInput{Code: "r_user", Name: "User Role", Enabled: true})
	roleGroup, _ := svc.UpsertRole(org.ID, app.ID, UpsertRoleInput{Code: "r_group", Name: "Group Role", Enabled: true})
	roleDept, _ := svc.UpsertRole(org.ID, app.ID, UpsertRoleInput{Code: "r_dept", Name: "Dept Role", Enabled: true})

	// Cross-app resource assignment must fail
	if _, err := svc.ReplaceRoleResources(org.ID, app.ID, roleUser.ID, []string{otherRes.ID}); err == nil {
		t.Fatalf("expected cross-app resource assignment to fail")
	}

	if _, err := svc.ReplaceRoleResources(org.ID, app.ID, roleUser.ID, []string{resMenu.ID, resDisabled.ID}); err != nil {
		t.Fatalf("assign roleUser: %v", err)
	}
	if _, err := svc.ReplaceRoleResources(org.ID, app.ID, roleGroup.ID, []string{resApprove.ID}); err != nil {
		t.Fatalf("assign roleGroup: %v", err)
	}
	if _, err := svc.ReplaceRoleResources(org.ID, app.ID, roleDept.ID, []string{resExport.ID}); err != nil {
		t.Fatalf("assign roleDept: %v", err)
	}

	// Create target user, group, and parent/child departments
	targetUser := domain.User{
		ID:          "user-alice",
		Email:       "alice@example.com",
		DisplayName: "Alice",
		Role:        domain.RoleUser,
		Status:      "active",
		CreatedAt:   now,
	}
	_ = st.CreateUser(targetUser)

	parentDept := domain.OrgDepartment{
		ID:        "dept-root",
		OrgID:     org.ID,
		Name:      "Engineering",
		Path:      "/dept-root/",
		CreatedAt: now,
		UpdatedAt: now,
	}
	childDept := domain.OrgDepartment{
		ID:        "dept-sub",
		OrgID:     org.ID,
		ParentID:  parentDept.ID,
		Name:      "Backend",
		Path:      "/dept-root/dept-sub/",
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = st.CreateOrgDepartment(parentDept)
	_ = st.CreateOrgDepartment(childDept)
	_ = st.UpsertOrgMember(domain.OrgMember{
		ID:            "mem-alice",
		OrgID:         org.ID,
		UserID:        targetUser.ID,
		DepartmentIDs: []string{childDept.ID},
		Status:        domain.OrgMemberActive,
		JoinedAt:      now,
		UpdatedAt:     now,
	})
	_ = st.ReplaceOrgMemberDepartments(org.ID, targetUser.ID, []string{childDept.ID}, childDept.ID, now)

	group := domain.OrgGroup{
		ID:          "grp-1",
		OrgID:       org.ID,
		OwnerUserID: owner.ID,
		Name:        "Approvers",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	_ = st.CreateOrgGroup(group)
	_, _ = st.BatchAddOrgGroupMembers(group.ID, []string{targetUser.ID}, now)

	// Bind user, group, and parent department (include_sub_departments=true)
	if _, err := svc.CreateRoleBinding(org.ID, app.ID, owner.ID, CreateBindingInput{
		RoleID:      roleUser.ID,
		SubjectType: domain.AppRoleSubjectUser,
		SubjectID:   targetUser.ID,
	}); err != nil {
		t.Fatalf("bind user: %v", err)
	}
	if _, err := svc.CreateRoleBinding(org.ID, app.ID, owner.ID, CreateBindingInput{
		RoleID:      roleGroup.ID,
		SubjectType: domain.AppRoleSubjectGroup,
		SubjectID:   group.ID,
	}); err != nil {
		t.Fatalf("bind group: %v", err)
	}
	deptBinding, err := svc.CreateRoleBinding(org.ID, app.ID, owner.ID, CreateBindingInput{
		RoleID:                roleDept.ID,
		SubjectType:           domain.AppRoleSubjectDepartment,
		SubjectID:             parentDept.ID,
		IncludeSubDepartments: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("bind dept: %v", err)
	}

	// Resolve effective permissions
	res, err := svc.ResolveUserAppPermissions(app, targetUser.ID)
	if err != nil {
		t.Fatalf("resolve permissions: %v", err)
	}
	if len(res.Roles) != 3 {
		t.Fatalf("expected 3 roles, got %v", res.Roles)
	}
	// Disabled resource must NOT be included
	if len(res.Permissions) != 3 {
		t.Fatalf("expected 3 enabled permissions (menu, approve, export), got %v", res.Permissions)
	}

	// Replace department binding with include_sub_departments=false -> should lose order:export
	_ = svc.DeleteRoleBinding(org.ID, app.ID, deptBinding.ID)
	_, err = svc.CreateRoleBinding(org.ID, app.ID, owner.ID, CreateBindingInput{
		RoleID:                roleDept.ID,
		SubjectType:           domain.AppRoleSubjectDepartment,
		SubjectID:             parentDept.ID,
		IncludeSubDepartments: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("rebind dept without sub: %v", err)
	}
	res, err = svc.ResolveUserAppPermissions(app, targetUser.ID)
	if err != nil {
		t.Fatalf("resolve after sub-dept false: %v", err)
	}
	if len(res.Roles) != 2 || len(res.Permissions) != 2 {
		t.Fatalf("expected 2 roles & 2 permissions without sub-dept, got roles=%v perms=%v", res.Roles, res.Permissions)
	}

	// Deny user on app via ACL -> ResolveUserAppPermissions must deny
	_ = st.UpsertAppUserACL(domain.AppUserACL{
		AppID:     app.ID,
		UserID:    targetUser.ID,
		Effect:    domain.AppUserACLEffectDeny,
		Reason:    "policy violation",
		UpdatedAt: now,
	})
	svc.invalidateUser(targetUser.ID)
	if _, err := svc.ResolveUserAppPermissions(app, targetUser.ID); err == nil {
		t.Fatalf("expected ACL-denied user to be rejected")
	}
}

func TestGatewayRequiredAppPermissionsEnforcement(t *testing.T) {
	_, st, org, _, owner := setupTestEnv(t)
	adminSvc := admin.New(&deps.Deps{Store: st}, nil)

	policy, err := adminSvc.UpsertGatewayPolicyForOrg(org.ID, owner.ID, domain.GatewayPolicy{
		Name:                   "Approve Order API",
		Method:                 "POST",
		Path:                   "/api/orders/*",
		RequiredAppPermissions: []string{"order:approve"},
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	if len(policy.RequiredAppPermissions) != 1 || policy.RequiredAppPermissions[0] != "order:approve" {
		t.Fatalf("unexpected required_app_permissions: %v", policy.RequiredAppPermissions)
	}

	// Missing required permission -> deny
	decision := adminSvc.EvaluateGatewayRequestForOrg(
		org.ID, "POST", "/api/orders/123", map[string]any{
			"scope":           "openid",
			"token_use":       "user",
			"app_permissions": []string{"order:list"},
		},
	)
	if decision.Allowed || !strings.Contains(decision.Reason, "missing required app permission") {
		t.Fatalf("expected missing required app permission, got %+v", decision)
	}

	// Present required permission -> allow
	decision = adminSvc.EvaluateGatewayRequestForOrg(
		org.ID, "POST", "/api/orders/123", map[string]any{
			"scope":           "openid",
			"token_use":       "user",
			"app_permissions": []string{"order:list", "order:approve"},
		},
	)
	if !decision.Allowed {
		t.Fatalf("expected allowed decision, got %+v", decision)
	}
}
