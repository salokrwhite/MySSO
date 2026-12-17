package admin

import (
	"errors"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store"
	"mysso/backend/internal/store/memory"
)

type failingBindingStore struct {
	store.Store
	failCreate bool
	failDelete bool
}

func (s failingBindingStore) CreateRoleBinding(binding domain.RoleBinding) error {
	if s.failCreate {
		return errors.New("simulated create role binding failure")
	}
	return s.Store.CreateRoleBinding(binding)
}

func (s failingBindingStore) DeleteRoleBindingProtected(id string, guardLastActiveOwnerOrSuper bool) error {
	if s.failDelete {
		return errors.New("simulated delete role binding failure")
	}
	return s.Store.DeleteRoleBindingProtected(id, guardLastActiveOwnerOrSuper)
}

func TestCreateUserRollsBackWhenSuperAdminBindingSyncFails(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	adminUser, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	wrapped := failingBindingStore{Store: st, failCreate: true}
	svc := New(&deps.Deps{Store: wrapped, Cfg: &cfg}, nil)

	_, err = svc.CreateUser(adminUser.ID, CreateUserInput{
		Email:             "rollback-admin@example.com",
		DisplayName:       "Rollback Admin",
		Password:          "Str0ng!Pass#99",
		Role:              domain.RoleAdmin,
		Status:            domain.UserActive,
		ActorIsSuperAdmin: true,
	})
	if err == nil {
		t.Fatalf("expected CreateUser to fail when binding sync fails")
	}
	if _, findErr := st.FindUserByEmail("rollback-admin@example.com"); findErr == nil {
		t.Fatalf("expected newly created user to be rolled back")
	}
}

func TestUpdateUserRollsBackWhenSuperAdminBindingSyncFails(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	now := time.Now().UTC()
	adminUser, err := st.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	target := domain.User{
		ID:          "u_role_rollback",
		Email:       "role-rollback@example.com",
		DisplayName: "Before Rollback",
		Country:     "CN",
		Role:        domain.RoleAdmin,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	if err := st.CreateUser(target); err != nil {
		t.Fatalf("create target: %v", err)
	}
	superRole, err := st.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		t.Fatalf("find super role: %v", err)
	}
	if err := st.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_target_rollback",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   target.ID,
		RoleID:      superRole.ID,
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("create target binding: %v", err)
	}
	before, err := st.GetUser(target.ID)
	if err != nil {
		t.Fatalf("get target: %v", err)
	}

	wrapped := failingBindingStore{Store: st, failDelete: true}
	svc := New(&deps.Deps{Store: wrapped, Cfg: &cfg}, nil)
	_, err = svc.UpdateUser(adminUser.ID, target.ID, UpdateUserInput{
		Email:             target.Email,
		DisplayName:       "After Failed Demotion",
		Role:              domain.RoleUser,
		Status:            domain.UserActive,
		ActorIsSuperAdmin: true,
	})
	if err == nil {
		t.Fatalf("expected UpdateUser to fail when binding sync fails")
	}
	restored, err := st.GetUser(target.ID)
	if err != nil {
		t.Fatalf("get restored user: %v", err)
	}
	if restored.Role != domain.RoleAdmin || restored.DisplayName != before.DisplayName {
		t.Fatalf("expected user fields rolled back, got role=%s displayName=%q", restored.Role, restored.DisplayName)
	}
	if restored.AuthVersion <= before.AuthVersion {
		t.Fatalf("expected auth_version to stay incremented after rollback, before=%d after=%d", before.AuthVersion, restored.AuthVersion)
	}
	bindings, err := st.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{target.ID})
	if err != nil || len(bindings) != 1 || bindings[0].ID != "rb_target_rollback" {
		t.Fatalf("expected target super binding preserved, got bindings=%+v err=%v", bindings, err)
	}
}
