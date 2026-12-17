package admin

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestIsPlatformSuperAdminUserUsesEffectiveBindings(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	svc := New(&deps.Deps{Store: st, Cfg: &cfg}, nil)
	now := time.Now().UTC()

	if err := st.CreateRole(domain.RBACRole{
		ID:        "role_reviewer_r3",
		Scope:     domain.RoleScopePlatform,
		Code:      domain.RoleCodePlatformAppReviewer,
		Name:      "Reviewer",
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateRole: %v", err)
	}

	seededAdmin, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	if !svc.isPlatformSuperAdminUser(seededAdmin) {
		t.Fatalf("expected seeded admin with super binding to be super admin")
	}

	legacyRoleAdmin := domain.User{
		ID:        "u_legacy_reviewer",
		Email:     "legacy-reviewer@example.com",
		Role:      domain.RoleAdmin,
		Status:    domain.UserActive,
		CreatedAt: now,
	}
	if err := st.CreateUser(legacyRoleAdmin); err != nil {
		t.Fatalf("CreateUser legacy: %v", err)
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_reviewer_r3",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   legacyRoleAdmin.ID,
		RoleID:      "role_reviewer_r3",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateRoleBinding: %v", err)
	}
	if svc.isPlatformSuperAdminUser(legacyRoleAdmin) {
		t.Fatalf("expected legacy RoleAdmin with only reviewer binding not to be effective super admin")
	}

	bindingSuper := domain.User{
		ID:        "u_binding_super",
		Email:     "binding-super@example.com",
		Role:      domain.RoleUser,
		Status:    domain.UserActive,
		CreatedAt: now,
	}
	if err := st.CreateUser(bindingSuper); err != nil {
		t.Fatalf("CreateUser binding super: %v", err)
	}
	superRole, err := st.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		t.Fatalf("find super role: %v", err)
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_super_r3",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   bindingSuper.ID,
		RoleID:      superRole.ID,
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("Create super binding: %v", err)
	}
	if !svc.isPlatformSuperAdminUser(bindingSuper) {
		t.Fatalf("expected RoleUser with super binding to be effective super admin")
	}
}
