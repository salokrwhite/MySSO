package org

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrgCreationPermissionMatchesSingleAndBatchResolution(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)
	now := time.Now().UTC()

	if err := st.CreateRole(domain.RBACRole{
		ID:    "role_reviewer_org_test",
		Scope: domain.RoleScopePlatform,
		Code:  domain.RoleCodePlatformAppReviewer,
		Name:  "Reviewer",
		Permissions: []string{
			domain.PermPlatformAppsRead,
			domain.PermPlatformAppsReview,
		},
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	legacyRoleAdmin := domain.User{
		ID:        "u_org_perm_reviewer",
		Email:     "perm-reviewer@example.com",
		Role:      domain.RoleAdmin,
		Status:    domain.UserActive,
		CreatedAt: now,
	}
	if err := st.CreateUser(legacyRoleAdmin); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_org_perm_reviewer",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   legacyRoleAdmin.ID,
		RoleID:      "role_reviewer_org_test",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateRoleBinding: %v", err)
	}
	if orgSvc.CanUserCreateOrganization(legacyRoleAdmin) {
		t.Fatalf("expected RoleAdmin with only reviewer binding to be denied org creation")
	}

	seededAdmin, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	batch := orgSvc.CanUsersCreateOrganization([]domain.User{legacyRoleAdmin, seededAdmin})
	if batch[legacyRoleAdmin.ID] {
		t.Fatalf("expected batch resolution to deny reviewer-only legacy RoleAdmin")
	}
	if !batch[seededAdmin.ID] {
		t.Fatalf("expected batch resolution to allow effective super admin")
	}
	if orgSvc.CanUserCreateOrganization(seededAdmin) != batch[seededAdmin.ID] {
		t.Fatalf("expected batch and single resolution to agree for seeded admin")
	}
}
