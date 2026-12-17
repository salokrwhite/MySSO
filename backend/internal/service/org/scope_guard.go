package org

import (
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

func (s *Service) ResolveActorAllowedDepartments(orgID, actorUserID string) (map[string]struct{}, map[string]struct{}, error) {
	memberDepts, err := s.store.ListOrgMemberDepartments(orgID, actorUserID)
	if err != nil {
		return nil, nil, err
	}
	directIDs := make(map[string]struct{}, len(memberDepts))
	if len(memberDepts) == 0 {
		return directIDs, map[string]struct{}{}, nil
	}
	allDepts, deptByID, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return nil, nil, err
	}
	directPaths := make([]string, 0, len(memberDepts))
	for _, md := range memberDepts {
		d, ok := deptByID[md.DepartmentID]
		if !ok {
			continue
		}
		directIDs[d.ID] = struct{}{}
		if strings.TrimSpace(d.Path) != "" {
			directPaths = append(directPaths, d.Path)
		}
	}
	subtreeIDs := make(map[string]struct{}, len(directIDs))
	for id := range directIDs {
		subtreeIDs[id] = struct{}{}
	}
	for _, d := range allDepts {
		if _, ok := subtreeIDs[d.ID]; ok {
			continue
		}
		for _, p := range directPaths {
			if strings.HasPrefix(d.Path, p+"/") {
				subtreeIDs[d.ID] = struct{}{}
				break
			}
		}
	}
	return directIDs, subtreeIDs, nil
}

func (s *Service) ResolveActorAllowedUserIDs(actor rbac.ActorContext, orgID, perm string) (bool, map[string]bool, error) {
	if actor.IsOwnerOrSuper {
		return true, nil, nil
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, perm)
	switch eff {
	case domain.RoleDataScopeAll:
		return true, nil, nil
	case domain.RoleDataScopeSelf:
		return false, map[string]bool{actor.UserID: true}, nil
	case domain.RoleDataScopeDepartmentAndSub:
		directDepts, _, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return false, nil, err
		}
		allowed := map[string]bool{actor.UserID: true}
		for deptID := range directDepts {
			uids, uErr := s.store.ListOrgMemberUserIDsByDepartment(orgID, deptID, true)
			if uErr != nil {
				return false, nil, uErr
			}
			for _, uid := range uids {
				allowed[uid] = true
			}
		}
		return false, allowed, nil
	default:
		return false, map[string]bool{}, nil
	}
}

func (s *Service) ResolveActorDepartmentSessionScope(actor rbac.ActorContext, orgID, perm string) (scopeAll bool, allowedDepartmentIDs []string, includeSelfUserID string, err error) {
	if actor.IsOwnerOrSuper {
		return true, nil, "", nil
	}
	switch rbac.EffectiveScopeFor(actor.ScopeMap, perm) {
	case domain.RoleDataScopeAll:
		return true, nil, "", nil
	case domain.RoleDataScopeSelf:
		return false, nil, actor.UserID, nil
	case domain.RoleDataScopeDepartmentAndSub:
		_, subtreeDepts, dErr := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if dErr != nil {
			return false, nil, "", dErr
		}
		deptIDs := make([]string, 0, len(subtreeDepts))
		for did := range subtreeDepts {
			deptIDs = append(deptIDs, did)
		}
		return false, deptIDs, actor.UserID, nil
	default:
		return false, nil, "", nil
	}
}

func (s *Service) IsTargetUserInActorScope(actor rbac.ActorContext, orgID, perm, targetUserID string) (bool, error) {
	if actor.IsOwnerOrSuper {
		return true, nil
	}
	targetUserID = strings.TrimSpace(targetUserID)
	if targetUserID == "" {
		return false, nil
	}
	switch rbac.EffectiveScopeFor(actor.ScopeMap, perm) {
	case domain.RoleDataScopeAll:
		return true, nil
	case domain.RoleDataScopeSelf:
		return targetUserID == actor.UserID, nil
	case domain.RoleDataScopeDepartmentAndSub:
		if targetUserID == actor.UserID {
			return true, nil
		}
		_, subtreeDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return false, err
		}
		if len(subtreeDepts) == 0 {
			return false, nil
		}
		targetDepts, err := s.store.ListOrgMemberDepartments(orgID, targetUserID)
		if err != nil {
			return false, err
		}
		for _, md := range targetDepts {
			if _, ok := subtreeDepts[md.DepartmentID]; ok {
				return true, nil
			}
		}
		return false, nil
	default:
		return false, nil
	}
}

func (s *Service) validateOrgDepartmentIDs(orgID string, departmentIDs []string) ([]string, error) {
	if len(departmentIDs) == 0 {
		return []string{}, nil
	}
	_, validSet, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(departmentIDs))
	clean := make([]string, 0, len(departmentIDs))
	for _, raw := range departmentIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, ok := validSet[trimmed]; !ok {
			return nil, fmt.Errorf("department %s does not belong to this organization", trimmed)
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		clean = append(clean, trimmed)
	}
	return clean, nil
}

func (s *Service) requireMemberWriteScope(actor rbac.ActorContext, orgID, targetUserID string, targetDepartmentIDs []string, requireNonEmptyTargetDepts bool) error {
	if actor.IsOwnerOrSuper {
		return nil
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersWrite)
	switch eff {
	case domain.RoleDataScopeAll:
		return nil
	case domain.RoleDataScopeDepartmentAndSub:
		_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return err
		}
		if len(allowedDepts) == 0 {
			return fmt.Errorf("forbidden: operator is not assigned to any department")
		}
		if strings.TrimSpace(targetUserID) != "" {
			targetDepts, err := s.store.ListOrgMemberDepartments(orgID, targetUserID)
			if err != nil {
				return err
			}
			inScope := false
			for _, md := range targetDepts {
				if _, ok := allowedDepts[md.DepartmentID]; ok {
					inScope = true
					break
				}
			}
			if !inScope {
				return fmt.Errorf("forbidden: target member is outside operator department scope")
			}
		}
		if targetDepartmentIDs != nil || requireNonEmptyTargetDepts {
			nonEmptyCount := 0
			for _, raw := range targetDepartmentIDs {
				deptID := strings.TrimSpace(raw)
				if deptID == "" {
					continue
				}
				nonEmptyCount++
				if _, ok := allowedDepts[deptID]; !ok {
					return fmt.Errorf("forbidden: target department is outside operator department scope")
				}
			}
			if nonEmptyCount == 0 {
				return fmt.Errorf("forbidden: department assignment within operator department scope is required")
			}
		}
		return nil
	default:
		return fmt.Errorf("forbidden: insufficient data scope for member management")
	}
}

func (s *Service) resolveAssignableMemberRoleID(actor rbac.ActorContext, orgID, requestedRoleID string) (string, error) {
	_, defaultMemberRoleID, err := s.rbac.EnsureBuiltinOrgRoles(orgID)
	if err != nil {
		return "", err
	}
	roleID := strings.TrimSpace(requestedRoleID)
	if roleID == "" || roleID == defaultMemberRoleID {
		return defaultMemberRoleID, nil
	}
	if !actor.IsOwnerOrSuper {
		if !rbac.HasPermission(actor.Perms, domain.PermOrgRolesWrite) || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgRolesWrite) != domain.RoleDataScopeAll {
			return "", fmt.Errorf("forbidden: assigning non-default roles requires org.roles:write with full organization scope")
		}
	}
	if _, err := s.rbac.ValidateRoleAssignable(actor, domain.RoleScopeOrg, orgID, roleID); err != nil {
		return "", err
	}
	return roleID, nil
}

func equalStringSet(a, b []string) bool {
	setA := make(map[string]struct{}, len(a))
	for _, item := range a {
		if t := strings.TrimSpace(item); t != "" {
			setA[t] = struct{}{}
		}
	}
	setB := make(map[string]struct{}, len(b))
	for _, item := range b {
		if t := strings.TrimSpace(item); t != "" {
			setB[t] = struct{}{}
		}
	}
	if len(setA) != len(setB) {
		return false
	}
	for k := range setA {
		if _, ok := setB[k]; !ok {
			return false
		}
	}
	return true
}
