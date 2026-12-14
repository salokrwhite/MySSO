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
	roles, perms, _ := s.ResolveOrgPermissionsWithScope(orgID, userID)
	return roles, perms
}
