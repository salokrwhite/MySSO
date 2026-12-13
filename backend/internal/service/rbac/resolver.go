package rbac

import (
	"slices"
	"strings"

	"mysso/backend/internal/domain"
)

func (s *Service) ResolvePlatformRolesAndPermissions(user domain.User) ([]domain.RBACRole, []string) {
	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{user.ID})
	if err != nil {
		bindings = nil
	}
	rolesMap := map[string]domain.RBACRole{}
	permSet := map[string]struct{}{}
	for _, b := range bindings {
		r, getErr := s.store.GetRole(b.RoleID)
		if getErr != nil {
			continue
		}
		rolesMap[r.ID] = r
		for _, p := range r.Permissions {
			if p == domain.PermPlatformWildcard {
				permSet[p] = struct{}{}
				for _, code := range AllPlatformPermissionCodes() {
					permSet[code] = struct{}{}
				}
			} else {
				permSet[p] = struct{}{}
			}
		}
	}
	if len(rolesMap) == 0 && user.Role == domain.RoleAdmin {
		permSet[domain.PermPlatformWildcard] = struct{}{}
		for _, code := range AllPlatformPermissionCodes() {
			permSet[code] = struct{}{}
		}
		if superRole, err := s.store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin); err == nil {
			rolesMap[superRole.ID] = superRole
		}
	}

	roles := make([]domain.RBACRole, 0, len(rolesMap))
	for _, r := range rolesMap {
		roles = append(roles, r)
	}
	slices.SortFunc(roles, func(a, b domain.RBACRole) int {
		return strings.Compare(a.Code, b.Code)
	})
	perms := make([]string, 0, len(permSet))
	for p := range permSet {
		perms = append(perms, p)
	}
	slices.Sort(perms)
	return roles, perms
}

func (s *Service) ResolveOrgRolesAndPermissions(orgID, userID string) ([]domain.RBACRole, []string) {
	roleIDs := map[string]struct{}{}

	if userBindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, []string{userID}); err == nil {
		for _, b := range userBindings {
			roleIDs[b.RoleID] = struct{}{}
		}
	}

	if groups, err := s.store.ListUserGroupsByOrg(orgID, userID); err == nil && len(groups) > 0 {
		groupIDs := make([]string, 0, len(groups))
		for _, g := range groups {
			groupIDs = append(groupIDs, g.ID)
		}
		if groupBindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectGroup, groupIDs); err == nil {
			for _, b := range groupBindings {
				roleIDs[b.RoleID] = struct{}{}
			}
		}
	}

	if memberDepts, err := s.store.ListOrgMemberDepartments(orgID, userID); err == nil && len(memberDepts) > 0 {
		deptIDSet := map[string]struct{}{}
		allDepts, _ := s.store.ListOrgDepartments(orgID)
		deptByID := map[string]domain.OrgDepartment{}
		for _, d := range allDepts {
			deptByID[d.ID] = d
		}
		for _, md := range memberDepts {
			deptIDSet[md.DepartmentID] = struct{}{}
			if d, ok := deptByID[md.DepartmentID]; ok && d.Path != "" {
				for _, seg := range strings.Split(strings.Trim(d.Path, "/"), "/") {
					if seg != "" {
						deptIDSet[seg] = struct{}{}
					}
				}
			}
		}
		deptIDs := make([]string, 0, len(deptIDSet))
		for id := range deptIDSet {
			deptIDs = append(deptIDs, id)
		}
		if deptBindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectDepartment, deptIDs); err == nil {
			for _, b := range deptBindings {
				roleIDs[b.RoleID] = struct{}{}
			}
		}
	}

	roles := make([]domain.RBACRole, 0, len(roleIDs))
	permSet := map[string]struct{}{}
	for rid := range roleIDs {
		r, err := s.store.GetRole(rid)
		if err != nil {
			continue
		}
		roles = append(roles, r)
		for _, p := range r.Permissions {
			if p == domain.PermOrgWildcard {
				permSet[p] = struct{}{}
				for _, code := range AllOrgPermissionCodes() {
					permSet[code] = struct{}{}
				}
			} else {
				permSet[p] = struct{}{}
			}
		}
	}
	slices.SortFunc(roles, func(a, b domain.RBACRole) int {
		return strings.Compare(a.Code, b.Code)
	})
	perms := make([]string, 0, len(permSet))
	for p := range permSet {
		perms = append(perms, p)
	}
	slices.Sort(perms)
	return roles, perms
}
