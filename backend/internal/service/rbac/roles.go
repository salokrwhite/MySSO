package rbac

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *Service) ListRoles(scope domain.RoleScope, orgID string) ([]domain.RBACRole, error) {
	return s.store.ListRoles(scope, orgID)
}

func (s *Service) CreateRole(scope domain.RoleScope, orgID, code, name, description string, dataScope domain.RoleDataScope, permissions []string) (domain.RBACRole, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return domain.RBACRole{}, fmt.Errorf("role code and name are required")
	}
	if dataScope == "" {
		dataScope = domain.RoleDataScopeAll
	}
	now := time.Now().UTC()
	role := domain.RBACRole{
		ID:          "role_" + uuid.NewString(),
		Scope:       scope,
		OrgID:       orgID,
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(description),
		IsBuiltin:   false,
		DataScope:   dataScope,
		Permissions: normalizePermissions(scope, permissions),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRole(role); err != nil {
		return domain.RBACRole{}, err
	}
	return role, nil
}

func (s *Service) UpdateRole(scope domain.RoleScope, orgID, roleID, name, description string, dataScope domain.RoleDataScope, permissions []string) (domain.RBACRole, error) {
	existing, err := s.store.GetRole(roleID)
	if err != nil {
		return domain.RBACRole{}, err
	}
	if existing.Scope != scope || existing.OrgID != orgID {
		return domain.RBACRole{}, fmt.Errorf("role not found in this scope")
	}
	if existing.Code == domain.RoleCodePlatformSuperAdmin || existing.Code == domain.RoleCodeOrgOwner {
		return domain.RBACRole{}, fmt.Errorf("cannot modify super admin or owner role permissions")
	}
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.Description = strings.TrimSpace(description)
	if dataScope != "" {
		existing.DataScope = dataScope
	}
	existing.Permissions = normalizePermissions(scope, permissions)
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateRole(existing); err != nil {
		return domain.RBACRole{}, err
	}
	return existing, nil
}

func (s *Service) DeleteRole(scope domain.RoleScope, orgID, roleID string) error {
	existing, err := s.store.GetRole(roleID)
	if err != nil {
		return err
	}
	if existing.Scope != scope || existing.OrgID != orgID {
		return fmt.Errorf("role not found in this scope")
	}
	if existing.IsBuiltin {
		return fmt.Errorf("cannot delete builtin role")
	}
	return s.store.DeleteRole(roleID)
}

func (s *Service) ListBindings(scope domain.RoleScope, orgID string) ([]domain.RoleBinding, error) {
	bindings, err := s.store.ListRoleBindings(scope, orgID)
	if err != nil {
		return nil, err
	}
	for i := range bindings {
		switch bindings[i].SubjectType {
		case domain.RoleSubjectUser:
			if u, err := s.store.GetUser(bindings[i].SubjectID); err == nil {
				if strings.TrimSpace(u.DisplayName) != "" {
					bindings[i].SubjectName = fmt.Sprintf("%s (%s)", u.DisplayName, u.Email)
				} else {
					bindings[i].SubjectName = u.Email
				}
			}
		case domain.RoleSubjectGroup:
			if g, err := s.store.GetDeveloperGroup(bindings[i].SubjectID); err == nil {
				bindings[i].SubjectName = g.Name
			}
		case domain.RoleSubjectDepartment:
			if d, err := s.store.GetOrgDepartment(bindings[i].SubjectID); err == nil {
				bindings[i].SubjectName = d.Name
			}
		}
	}
	return bindings, nil
}

func (s *Service) BindRole(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID, roleID string) (domain.RoleBinding, error) {
	role, err := s.store.GetRole(roleID)
	if err != nil {
		return domain.RoleBinding{}, err
	}
	if role.Scope != scope || role.OrgID != orgID {
		return domain.RoleBinding{}, fmt.Errorf("role does not belong to target scope")
	}
	if strings.TrimSpace(subjectID) == "" {
		return domain.RoleBinding{}, fmt.Errorf("subject_id is required")
	}
	binding := domain.RoleBinding{
		ID:          "rb_" + uuid.NewString(),
		Scope:       scope,
		OrgID:       orgID,
		SubjectType: subjectType,
		SubjectID:   strings.TrimSpace(subjectID),
		RoleID:      roleID,
		RoleCode:    role.Code,
		RoleName:    role.Name,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.store.CreateRoleBinding(binding); err != nil {
		return domain.RoleBinding{}, err
	}
	return binding, nil
}

func (s *Service) UnbindRole(scope domain.RoleScope, orgID, bindingID string) error {
	bindings, err := s.store.ListRoleBindings(scope, orgID)
	if err != nil {
		return err
	}
	var target *domain.RoleBinding
	for i := range bindings {
		if bindings[i].ID == bindingID {
			target = &bindings[i]
			break
		}
	}
	if target == nil {
		return store.ErrNotFound
	}
	if target.RoleCode == domain.RoleCodePlatformSuperAdmin || target.RoleCode == domain.RoleCodeOrgOwner {
		sameRoleCount := 0
		for _, b := range bindings {
			if b.RoleID == target.RoleID {
				sameRoleCount++
			}
		}
		if sameRoleCount <= 1 {
			return fmt.Errorf("cannot remove the last super administrator or organization owner")
		}
	}
	return s.store.DeleteRoleBinding(bindingID)
}

func (s *Service) ReplaceSubjectRoles(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, roleIDs []string) error {
	protectedCode := domain.RoleCodeOrgOwner
	if scope == domain.RoleScopePlatform {
		protectedCode = domain.RoleCodePlatformSuperAdmin
	}
	if protectedRole, err := s.store.FindRoleByCode(scope, orgID, protectedCode); err == nil {
		keepingProtected := slices.Contains(roleIDs, protectedRole.ID)
		if !keepingProtected {
			allProtected, _ := s.store.ListRoleBindingsByRole(protectedRole.ID)
			otherCount := 0
			for _, b := range allProtected {
				if !(b.SubjectType == subjectType && b.SubjectID == subjectID) {
					otherCount++
				}
			}
			if otherCount == 0 && len(allProtected) > 0 {
				return fmt.Errorf("cannot remove the last super administrator or organization owner")
			}
		}
	}

	if err := s.store.DeleteRoleBindingsBySubject(scope, orgID, subjectType, subjectID); err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		roleID = strings.TrimSpace(roleID)
		if roleID == "" {
			continue
		}
		if _, err := s.BindRole(scope, orgID, subjectType, subjectID, roleID); err != nil {
			return err
		}
	}
	return nil
}
