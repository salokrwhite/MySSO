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
		filtered := make([]domain.OrgDepartment, 0, len(allowedDepts))
		for _, d := range all {
			if _, ok := allowedDepts[d.ID]; ok {
				filtered = append(filtered, d)
			}
		}
		return filtered, nil
	case domain.RoleDataScopeSelf:
		directDepts, _, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return nil, err
		}
		filtered := make([]domain.OrgDepartment, 0, len(directDepts))
		for _, d := range all {
			if _, ok := directDepts[d.ID]; ok {
				filtered = append(filtered, d)
			}
		}
		return filtered, nil
	default:
		return []domain.OrgDepartment{}, nil
	}
}

func (s *Service) CreateDepartment(orgID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	return s.CreateDepartmentForActor(rbac.SystemActor(), orgID, parentID, name, sortOrder)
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

	if !actor.IsOwnerOrSuper {
		eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgDepartmentsWrite)
		switch eff {
		case domain.RoleDataScopeAll:
		case domain.RoleDataScopeDepartmentAndSub:
			_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
			if err != nil {
				return domain.OrgDepartment{}, err
			}
			if parentID == "" {
				return domain.OrgDepartment{}, fmt.Errorf("forbidden: cannot create root department with department_and_sub scope")
			}
			if _, ok := allowedDepts[parentID]; !ok {
				return domain.OrgDepartment{}, fmt.Errorf("forbidden: parent department is outside operator department scope")
			}
		default:
			return domain.OrgDepartment{}, fmt.Errorf("forbidden: insufficient data scope for department management")
		}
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

func (s *Service) UpdateDepartment(orgID, deptID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	return s.UpdateDepartmentForActor(rbac.SystemActor(), orgID, deptID, parentID, name, sortOrder)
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

	if !actor.IsOwnerOrSuper {
		eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgDepartmentsWrite)
		switch eff {
		case domain.RoleDataScopeAll:
		case domain.RoleDataScopeDepartmentAndSub:
			directDepts, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
			if err != nil {
				return domain.OrgDepartment{}, err
			}
			if _, ok := allowedDepts[existing.ID]; !ok {
				return domain.OrgDepartment{}, fmt.Errorf("forbidden: department is outside operator department scope")
			}
			if parentID != existing.ParentID {
				if _, isRoot := directDepts[existing.ID]; isRoot {
					return domain.OrgDepartment{}, fmt.Errorf("forbidden: cannot move operator root department")
				}
				if parentID == "" {
					return domain.OrgDepartment{}, fmt.Errorf("forbidden: cannot move department to root with department_and_sub scope")
				}
				if _, ok := allowedDepts[parentID]; !ok {
					return domain.OrgDepartment{}, fmt.Errorf("forbidden: target parent department is outside operator department scope")
				}
			}
		default:
			return domain.OrgDepartment{}, fmt.Errorf("forbidden: insufficient data scope for department management")
		}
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

func (s *Service) DeleteDepartment(orgID, deptID string) error {
	return s.DeleteDepartmentForActor(rbac.SystemActor(), orgID, deptID)
}

func (s *Service) DeleteDepartmentForActor(actor rbac.ActorContext, orgID, deptID string) error {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return err
	}
	if !actor.IsOwnerOrSuper {
		eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgDepartmentsWrite)
		switch eff {
		case domain.RoleDataScopeAll:
		case domain.RoleDataScopeDepartmentAndSub:
			directDepts, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
			if err != nil {
				return err
			}
			if _, ok := allowedDepts[deptID]; !ok {
				return fmt.Errorf("forbidden: department is outside operator department scope")
			}
			if _, isRoot := directDepts[deptID]; isRoot {
				return fmt.Errorf("forbidden: cannot delete operator root department")
			}
		default:
			return fmt.Errorf("forbidden: insufficient data scope for department management")
		}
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
	s.invalidateOrgDepartmentCache(orgID)
	return nil
}
