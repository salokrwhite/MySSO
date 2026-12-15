package rbac

import (
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *Service) ResolvePlatformRolesAndPermissions(user domain.User) ([]domain.RBACRole, []string) {
	now := time.Now().UTC()
	if s.cache != nil && user.ID != "" {
		s.cache.platMu.RLock()
		cached, ok := s.cache.platPerms[user.ID]
		s.cache.platMu.RUnlock()
		if ok && now.Sub(cached.loadedAt) < rbacCacheTTL {
			return cloneRoles(cached.roles), slices.Clone(cached.perms)
		}
	}

	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{user.ID})
	if err != nil {
		bindings = nil
	}
	roleIDs := make([]string, 0, len(bindings))
	for _, b := range bindings {
		roleIDs = append(roleIDs, b.RoleID)
	}
	loadedRoles, _ := s.store.GetRolesByIDs(roleIDs)
	rolesMap := map[string]domain.RBACRole{}
	permSet := map[string]struct{}{}
	for _, b := range bindings {
		r, ok := loadedRoles[b.RoleID]
		if !ok || r.Scope != domain.RoleScopePlatform {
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
		// Bootstrap fallback ONLY when zero platform role_bindings exist in the store.
		if allPlatformBindings, allErr := s.store.ListRoleBindings(domain.RoleScopePlatform, ""); allErr == nil && len(allPlatformBindings) == 0 {
			permSet[domain.PermPlatformWildcard] = struct{}{}
			for _, code := range AllPlatformPermissionCodes() {
				permSet[code] = struct{}{}
			}
			if superRole, err := s.store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin); err == nil {
				rolesMap[superRole.ID] = superRole
			}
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

	if s.cache != nil && user.ID != "" {
		s.cache.platMu.Lock()
		s.cache.platPerms[user.ID] = cachedPlatformPerm{
			loadedAt: now,
			roles:    cloneRoles(roles),
			perms:    slices.Clone(perms),
		}
		s.cache.platMu.Unlock()
	}
	return roles, perms
}

func (s *Service) ResolveOrgRolesAndPermissions(orgID, userID string) ([]domain.RBACRole, []string) {
	roles, perms, _ := s.ResolveOrgPermissionsWithScope(orgID, userID)
	return roles, perms
}
