package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/rbac"
)

func (s *Service) invalidateOrgDepartmentCache(orgID string) {
	s.rbac.InvalidateOrgCache(orgID)
	runtimekv.Default().PublishInvalidation("rbac_org", orgID)
	runtimekv.Default().PublishInvalidation("gateway_org", orgID)
}

func (s *Service) ListDepartments(orgID string) ([]domain.OrgDepartment, error) {
	all, _, err := s.rbac.ListCachedOrgDepartments(orgID)
	return all, err
}

func (s *Service) ListDepartmentsForActor(actor rbac.ActorContext, orgID string) ([]domain.OrgDepartment, error) {
	all, _, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return nil, err
	}
	if actor.IsOwnerOrSuper {
		return all, nil
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgDepartmentsRead, domain.PermOrgDepartmentsWrite)
	switch eff {
	case domain.RoleDataScopeAll:
		return all, nil
	case domain.RoleDataScopeDepartmentAndSub:
		_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return nil, err
		}
		return filterDepartmentsByIDSet(all, allowedDepts), nil
	case domain.RoleDataScopeSelf:
		directDepts, _, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return nil, err
		}
		return filterDepartmentsByIDSet(all, directDepts), nil
	default:
		return []domain.OrgDepartment{}, nil
	}
}

func filterDepartmentsByIDSet(all []domain.OrgDepartment, allowed map[string]struct{}) []domain.OrgDepartment {
	filtered := make([]domain.OrgDepartment, 0, len(allowed))
	for _, d := range all {
		if _, ok := allowed[d.ID]; ok {
			filtered = append(filtered, d)
		}
	}
	return filtered
}

func (s *Service) checkDepartmentWriteScope(
	actor rbac.ActorContext,
	orgID string,
	checkDeptSub func(directDepts, allowedDepts map[string]struct{}) error,
) error {
	if actor.IsOwnerOrSuper {
		return nil
	}
	switch rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgDepartmentsWrite) {
	case domain.RoleDataScopeAll:
		return nil
	case domain.RoleDataScopeDepartmentAndSub:
		directDepts, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return err
		}
		return checkDeptSub(directDepts, allowedDepts)
	default:
		return fmt.Errorf("forbidden: insufficient data scope for department management")
	}
}

func (s *Service) CreateDepartmentForActor(actor rbac.ActorContext, orgID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgDepartment{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.OrgDepartment{}, fmt.Errorf("department name is required")
	}
	parentID = strings.TrimSpace(parentID)

	if err := s.checkDepartmentWriteScope(actor, orgID, func(_, allowedDepts map[string]struct{}) error {
		if parentID == "" {
			return fmt.Errorf("forbidden: cannot create root department with department_and_sub scope")
		}
		if _, ok := allowedDepts[parentID]; !ok {
			return fmt.Errorf("forbidden: parent department is outside operator department scope")
		}
		return nil
	}); err != nil {
		return domain.OrgDepartment{}, err
	}

	deptID := "dept_" + uuid.NewString()
	path := "/" + deptID
	if parentID != "" {
		parent, err := s.store.GetOrgDepartment(parentID)
		if err != nil || parent.OrgID != orgID {
			return domain.OrgDepartment{}, fmt.Errorf("parent department not found")
		}
		path = parent.Path + "/" + deptID
	}
	now := time.Now().UTC()
	dept := domain.OrgDepartment{
		ID:        deptID,
		OrgID:     orgID,
		ParentID:  parentID,
		Path:      path,
		Name:      name,
		SortOrder: sortOrder,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateOrgDepartment(dept); err != nil {
		return domain.OrgDepartment{}, err
	}
	s.invalidateOrgDepartmentCache(orgID)
	return dept, nil
}

func (s *Service) UpdateDepartmentForActor(actor rbac.ActorContext, orgID, deptID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgDepartment{}, err
	}
	existing, err := s.store.GetOrgDepartment(deptID)
	if err != nil || existing.OrgID != orgID {
		return domain.OrgDepartment{}, fmt.Errorf("department not found")
	}
	parentID = strings.TrimSpace(parentID)

	if err := s.checkDepartmentWriteScope(actor, orgID, func(directDepts, allowedDepts map[string]struct{}) error {
		if _, ok := allowedDepts[existing.ID]; !ok {
			return fmt.Errorf("forbidden: department is outside operator department scope")
		}
		if parentID != existing.ParentID {
			if _, isRoot := directDepts[existing.ID]; isRoot {
				return fmt.Errorf("forbidden: cannot move operator root department")
			}
			if parentID == "" {
				return fmt.Errorf("forbidden: cannot move department to root with department_and_sub scope")
			}
			if _, ok := allowedDepts[parentID]; !ok {
				return fmt.Errorf("forbidden: target parent department is outside operator department scope")
			}
		}
		return nil
	}); err != nil {
		return domain.OrgDepartment{}, err
	}

	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.SortOrder = sortOrder
	parentChanged := parentID != existing.ParentID
	if parentChanged && !actor.IsOwnerOrSuper {
		if err := s.requireSubtreeDepartmentRolesAssignable(actor, orgID, existing.ID); err != nil {
			return domain.OrgDepartment{}, err
		}
		if existing.ParentID != "" {
			if err := s.requireDepartmentsRolesAssignable(actor, orgID, []string{existing.ParentID}); err != nil {
				return domain.OrgDepartment{}, err
			}
		}
		if parentID != "" {
			if err := s.requireDepartmentsRolesAssignable(actor, orgID, []string{parentID}); err != nil {
				return domain.OrgDepartment{}, err
			}
		}
	}
	if !parentChanged {
		existing.UpdatedAt = time.Now().UTC()
		if err := s.store.UpdateOrgDepartment(existing); err != nil {
			return domain.OrgDepartment{}, err
		}
		s.invalidateOrgDepartmentCache(orgID)
		return existing, nil
	}
	oldPath := existing.Path
	newPath := "/" + existing.ID
	if parentID != "" {
		if parentID == existing.ID {
			return domain.OrgDepartment{}, fmt.Errorf("department cannot be its own parent")
		}
		parent, pErr := s.store.GetOrgDepartment(parentID)
		if pErr != nil || parent.OrgID != orgID {
			return domain.OrgDepartment{}, fmt.Errorf("parent department not found")
		}
		if parent.Path == oldPath || strings.HasPrefix(parent.Path, oldPath+"/") {
			return domain.OrgDepartment{}, fmt.Errorf("cannot move department into its own descendant")
		}
		newPath = parent.Path + "/" + existing.ID
	}
	existing.ParentID = parentID
	existing.Path = newPath
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.MoveOrgDepartmentAtomic(existing, oldPath, newPath); err != nil {
		return domain.OrgDepartment{}, err
	}
	s.invalidateOrgDepartmentCache(orgID)
	return existing, nil
}

func (s *Service) DeleteDepartmentForActor(actor rbac.ActorContext, orgID, deptID string) error {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return err
	}
	if err := s.checkDepartmentWriteScope(actor, orgID, func(directDepts, allowedDepts map[string]struct{}) error {
		if _, ok := allowedDepts[deptID]; !ok {
			return fmt.Errorf("forbidden: department is outside operator department scope")
		}
		if _, isRoot := directDepts[deptID]; isRoot {
			return fmt.Errorf("forbidden: cannot delete operator root department")
		}
		return nil
	}); err != nil {
		return err
	}

	if err := s.requireSubtreeDepartmentRolesAssignable(actor, orgID, deptID); err != nil {
		return err
	}
	all, _, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return err
	}
	for _, d := range all {
		if d.ParentID == deptID {
			return fmt.Errorf("cannot delete department that still has child departments")
		}
	}
	if err := s.store.DeleteOrgDepartment(orgID, deptID); err != nil {
		return err
	}
	_ = s.store.DeleteAppRoleBindingsBySubject(domain.AppRoleSubjectDepartment, deptID)
	s.invalidateOrgDepartmentCache(orgID)
	return nil
}
