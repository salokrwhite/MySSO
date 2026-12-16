package org

import (
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

// requireGroupRoleBindingsAssignable ensures that when a group carries RBAC RoleSubjectGroup bindings,
// only an operator with org.roles:write (full org scope) who satisfies privilege attenuation for every
// role bound to that group can mutate its members or delete the group.
func (s *Service) requireGroupRoleBindingsAssignable(actor rbac.ActorContext, orgID, groupID string) error {
	if actor.IsOwnerOrSuper {
		return nil
	}
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return nil
	}
	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectGroup, []string{groupID})
	if err != nil {
		return err
	}
	if len(bindings) == 0 {
		return nil
	}
	if !rbac.HasPermission(actor.Perms, domain.PermOrgRolesWrite) || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgRolesWrite) != domain.RoleDataScopeAll {
		return fmt.Errorf("forbidden: modifying a role-bound group requires org.roles:write with full organization scope")
	}
	for _, b := range bindings {
		if _, err := s.rbac.ValidateRoleAssignable(actor, domain.RoleScopeOrg, orgID, b.RoleID); err != nil {
			return err
		}
	}
	return nil
}

// requireDepartmentsRolesAssignable ensures that assigning or moving departments whose own node or ancestor
// chain carries RBAC RoleSubjectDepartment bindings obeys privilege attenuation for the operator.
func (s *Service) requireDepartmentsRolesAssignable(actor rbac.ActorContext, orgID string, departmentIDs []string) error {
	if actor.IsOwnerOrSuper || len(departmentIDs) == 0 {
		return nil
	}
	_, deptByID, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return err
	}
	ancestorSet := make(map[string]struct{}, len(departmentIDs)*2)
	for _, rawID := range departmentIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			continue
		}
		d, ok := deptByID[id]
		if !ok {
			continue
		}
		ancestorSet[d.ID] = struct{}{}
		for _, seg := range strings.Split(strings.Trim(d.Path, "/"), "/") {
			if seg != "" {
				if _, exists := deptByID[seg]; exists {
					ancestorSet[seg] = struct{}{}
				}
			}
		}
	}
	if len(ancestorSet) == 0 {
		return nil
	}
	checkIDs := make([]string, 0, len(ancestorSet))
	for id := range ancestorSet {
		checkIDs = append(checkIDs, id)
	}
	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectDepartment, checkIDs)
	if err != nil {
		return err
	}
	if len(bindings) == 0 {
		return nil
	}
	if !rbac.HasPermission(actor.Perms, domain.PermOrgRolesWrite) || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgRolesWrite) != domain.RoleDataScopeAll {
		return fmt.Errorf("forbidden: assigning or moving departments with inherited RBAC roles requires org.roles:write with full organization scope")
	}
	for _, b := range bindings {
		if _, err := s.rbac.ValidateRoleAssignable(actor, domain.RoleScopeOrg, orgID, b.RoleID); err != nil {
			return err
		}
	}
	return nil
}

// requireSubtreeDepartmentRolesAssignable checks RBAC roles bound directly to deptID or any descendant in its subtree
// when reparenting or deleting a department.
func (s *Service) requireSubtreeDepartmentRolesAssignable(actor rbac.ActorContext, orgID, deptID string) error {
	if actor.IsOwnerOrSuper {
		return nil
	}
	allDepts, deptByID, err := s.rbac.ListCachedOrgDepartments(orgID)
	if err != nil {
		return err
	}
	var rootPath string
	if d, ok := deptByID[deptID]; ok {
		rootPath = d.Path
	}
	subtreeIDs := []string{deptID}
	if rootPath != "" {
		for _, d := range allDepts {
			if d.ID != deptID && strings.HasPrefix(d.Path, rootPath+"/") {
				subtreeIDs = append(subtreeIDs, d.ID)
			}
		}
	}
	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectDepartment, subtreeIDs)
	if err != nil {
		return err
	}
	if len(bindings) == 0 {
		return nil
	}
	if !rbac.HasPermission(actor.Perms, domain.PermOrgRolesWrite) || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgRolesWrite) != domain.RoleDataScopeAll {
		return fmt.Errorf("forbidden: moving or deleting a role-bound department requires org.roles:write with full organization scope")
	}
	for _, b := range bindings {
		if _, err := s.rbac.ValidateRoleAssignable(actor, domain.RoleScopeOrg, orgID, b.RoleID); err != nil {
			return err
		}
	}
	return nil
}

// requireActorCanManageTargetMember prevents horizontal/vertical privilege escalation where an operator
// with org.members:write resets the password of, suspends, edits, or removes a member holding privileges
// or data scopes that exceed the operator's own effective org privileges.
func (s *Service) requireActorCanManageTargetMember(actor rbac.ActorContext, orgID, targetUserID string) error {
	if actor.IsOwnerOrSuper {
		return nil
	}
	if s.isOrgOwner(orgID, targetUserID) {
		return fmt.Errorf("forbidden: only organization owner can manage owner account")
	}
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return err
	}
	targetActor := s.rbac.BuildOrgActor(orgItem, targetUserID)
	if targetActor.IsOwnerOrSuper {
		return fmt.Errorf("forbidden: target member holds higher organization privileges than operator")
	}
	for _, perm := range targetActor.Perms {
		if !rbac.HasPermission(actor.Perms, perm) {
			return fmt.Errorf("forbidden: target member holds permission %s not held by operator", perm)
		}
		actorScopeRank := rbac.DataScopeRank(rbac.EffectiveScopeFor(actor.ScopeMap, perm))
		targetScopeRank := rbac.DataScopeRank(rbac.EffectiveScopeFor(targetActor.ScopeMap, perm))
		if actorScopeRank < targetScopeRank {
			return fmt.Errorf("forbidden: target member holds broader data scope for %s than operator", perm)
		}
	}
	// Also prevent takeover of resource delegates (apps / groups) whose delegated privileges exceed operator's.
	for appID, targetLevel := range targetActor.DelegatedApps {
		requiredOrgPerm := domain.PermOrgAppsRead
		if targetLevel == domain.OrgDelegationLevelManage {
			requiredOrgPerm = domain.PermOrgAppsWrite
		}
		hasFullOrgPerm := rbac.HasPermission(actor.Perms, requiredOrgPerm) &&
			rbac.EffectiveScopeFor(actor.ScopeMap, requiredOrgPerm) == domain.RoleDataScopeAll
		if !hasFullOrgPerm && !actor.HasDelegatedResource(domain.OrgResourceTypeApp, appID, targetLevel) {
			return fmt.Errorf("forbidden: target member holds delegated app permission not held by operator")
		}
	}
	for groupID, targetLevel := range targetActor.DelegatedGroups {
		requiredOrgPerm := domain.PermOrgGroupsRead
		if targetLevel == domain.OrgDelegationLevelManage {
			requiredOrgPerm = domain.PermOrgGroupsWrite
		}
		hasFullOrgPerm := rbac.HasPermission(actor.Perms, requiredOrgPerm) &&
			rbac.EffectiveScopeFor(actor.ScopeMap, requiredOrgPerm) == domain.RoleDataScopeAll
		if !hasFullOrgPerm && !actor.HasDelegatedResource(domain.OrgResourceTypeGroup, groupID, targetLevel) {
			return fmt.Errorf("forbidden: target member holds delegated group permission not held by operator")
		}
	}
	return nil
}

// splitTargetMemberDepartmentsByScope partitions targetUserID's existing departments in orgID into
// (inScopeDeptIDs, outOfScopeDeptIDs) relative to allowedDepts.
func (s *Service) splitTargetMemberDepartmentsByScope(orgID, targetUserID string, allowedDepts map[string]struct{}) ([]string, []string, error) {
	current, err := s.store.ListOrgMemberDepartments(orgID, targetUserID)
	if err != nil {
		return nil, nil, err
	}
	inScope := make([]string, 0, len(current))
	outOfScope := make([]string, 0)
	for _, md := range current {
		if _, ok := allowedDepts[md.DepartmentID]; ok {
			inScope = append(inScope, md.DepartmentID)
		} else {
			outOfScope = append(outOfScope, md.DepartmentID)
		}
	}
	return inScope, outOfScope, nil
}
