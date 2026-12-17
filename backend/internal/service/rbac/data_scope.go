package rbac

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

type ActorContext struct {
	UserID          string
	Perms           []string
	ScopeMap        map[string]domain.RoleDataScope
	IsOwnerOrSuper  bool
	DelegatedApps   map[string]domain.OrgDelegationLevel
	DelegatedGroups map[string]domain.OrgDelegationLevel
}

func delegationLevelRank(level domain.OrgDelegationLevel) int {
	switch level {
	case domain.OrgDelegationLevelRead:
		return 1
	case domain.OrgDelegationLevelManage:
		return 2
	default:
		return 0
	}
}

func (a ActorContext) HasDelegatedResource(resourceType domain.OrgResourceType, resourceID string, minLevel domain.OrgDelegationLevel) bool {
	if a.IsOwnerOrSuper {
		return true
	}
	id := strings.TrimSpace(resourceID)
	if id == "" {
		return false
	}
	var level domain.OrgDelegationLevel
	switch resourceType {
	case domain.OrgResourceTypeApp:
		level = a.DelegatedApps[id]
	case domain.OrgResourceTypeGroup:
		level = a.DelegatedGroups[id]
	default:
		return false
	}
	return delegationLevelRank(level) >= delegationLevelRank(minLevel)
}

func (a ActorContext) HasAnyDelegatedResource(resourceType domain.OrgResourceType, minLevel domain.OrgDelegationLevel) bool {
	if a.IsOwnerOrSuper {
		return true
	}
	var m map[string]domain.OrgDelegationLevel
	switch resourceType {
	case domain.OrgResourceTypeApp:
		m = a.DelegatedApps
	case domain.OrgResourceTypeGroup:
		m = a.DelegatedGroups
	default:
		return false
	}
	reqRank := delegationLevelRank(minLevel)
	for _, lv := range m {
		if delegationLevelRank(lv) >= reqRank {
			return true
		}
	}
	return false
}

func SystemActor() ActorContext {
	scopeMap := map[string]domain.RoleDataScope{
		domain.PermOrgWildcard: domain.RoleDataScopeAll,
	}
	for _, code := range AllOrgPermissionCodes() {
		scopeMap[code] = domain.RoleDataScopeAll
	}
	return ActorContext{
		UserID:         "system",
		Perms:          []string{"*", domain.PermPlatformWildcard, domain.PermOrgWildcard},
		ScopeMap:       scopeMap,
		IsOwnerOrSuper: true,
	}
}

func (s *Service) IsOrgOwner(orgID, userID string) bool {
	orgID = strings.TrimSpace(orgID)
	userID = strings.TrimSpace(userID)
	if s == nil || s.store == nil || orgID == "" || userID == "" {
		return false
	}
	if orgItem, err := s.store.GetOrganization(orgID); err == nil && strings.TrimSpace(orgItem.OwnerUserID) == userID {
		return true
	}
	ownerRole, err := s.store.FindRoleByCode(domain.RoleScopeOrg, orgID, domain.RoleCodeOrgOwner)
	if err != nil {
		return false
	}
	bindings, err := s.store.ListRoleBindingsByRole(ownerRole.ID)
	if err != nil {
		return false
	}
	for _, b := range bindings {
		if b.SubjectType == domain.RoleSubjectUser && strings.TrimSpace(b.SubjectID) == userID {
			return true
		}
	}
	return false
}

func DataScopeRank(scope domain.RoleDataScope) int {
	switch scope {
	case domain.RoleDataScopeSelf:
		return 1
	case domain.RoleDataScopeDepartmentAndSub:
		return 2
	case domain.RoleDataScopeAll:
		return 3
	default:
		return 0
	}
}

func NormalizeDataScope(scope domain.RoleDataScope) (domain.RoleDataScope, error) {
	trimmed := domain.RoleDataScope(strings.TrimSpace(string(scope)))
	switch trimmed {
	case "", domain.RoleDataScopeAll:
		return domain.RoleDataScopeAll, nil
	case domain.RoleDataScopeDepartmentAndSub:
		return domain.RoleDataScopeDepartmentAndSub, nil
	case domain.RoleDataScopeSelf:
		return domain.RoleDataScopeSelf, nil
	default:
		return "", fmt.Errorf("invalid data_scope: %s", scope)
	}
}

func EffectiveScopeFor(scopeMap map[string]domain.RoleDataScope, perms ...string) domain.RoleDataScope {
	if len(scopeMap) == 0 {
		return ""
	}
	best := domain.RoleDataScope("")
	bestRank := 0
	check := func(key string) {
		if sc, ok := scopeMap[key]; ok {
			if r := DataScopeRank(sc); r > bestRank {
				bestRank = r
				best = sc
			}
		}
	}
	check(domain.PermOrgWildcard)
	for _, p := range perms {
		check(strings.TrimSpace(p))
	}
	return best
}

func RequiresFullOrgDataScope(perm string) bool {
	switch strings.TrimSpace(perm) {
	case domain.PermOrgSettingsRead,
		domain.PermOrgSettingsWrite,
		domain.PermOrgRolesRead,
		domain.PermOrgRolesWrite,
		domain.PermOrgAppsRead,
		domain.PermOrgAppsWrite,
		domain.PermOrgAccessRead,
		domain.PermOrgAccessWrite,
		domain.PermOrgAuditRead,
		domain.PermOrgGroupsWrite,
		domain.PermOrgGatewayRead,
		domain.PermOrgGatewayWrite:
		return true
	default:
		return false
	}
}

func (s *Service) BuildPlatformActor(user domain.User) ActorContext {
	roles, perms := s.ResolvePlatformRolesAndPermissions(user)
	isSuper := HasPermission(perms, domain.PermPlatformWildcard)
	for _, r := range roles {
		if r.Code == domain.RoleCodePlatformSuperAdmin {
			isSuper = true
			break
		}
	}
	return ActorContext{
		UserID:         user.ID,
		Perms:          perms,
		IsOwnerOrSuper: isSuper,
	}
}

func ensureFullOrgOwnerPermissions(perms *[]string, scopeMap *map[string]domain.RoleDataScope) {
	if *scopeMap == nil {
		*scopeMap = map[string]domain.RoleDataScope{}
	}
	(*scopeMap)[domain.PermOrgWildcard] = domain.RoleDataScopeAll
	if !slices.Contains(*perms, domain.PermOrgWildcard) {
		*perms = append(*perms, domain.PermOrgWildcard)
	}
	for _, code := range AllOrgPermissionCodes() {
		(*scopeMap)[code] = domain.RoleDataScopeAll
		if !slices.Contains(*perms, code) {
			*perms = append(*perms, code)
		}
	}
	slices.Sort(*perms)
}

func (s *Service) BuildOrgActor(org domain.Organization, userID string) ActorContext {
	roles, perms, scopeMap := s.ResolveOrgPermissionsWithScope(org.ID, userID)
	isOwner := org.OwnerUserID != "" && org.OwnerUserID == userID
	for _, r := range roles {
		if r.Code == domain.RoleCodeOrgOwner {
			isOwner = true
			break
		}
	}
	if isOwner {
		ensureFullOrgOwnerPermissions(&perms, &scopeMap)
	}
	delegatedApps := map[string]domain.OrgDelegationLevel{}
	delegatedGroups := map[string]domain.OrgDelegationLevel{}
	if !isOwner && s.store != nil && org.ID != "" && userID != "" {
		if delegations, err := s.store.ListUserOrgResourceDelegations(org.ID, userID); err == nil {
			for _, d := range delegations {
				switch d.ResourceType {
				case domain.OrgResourceTypeApp:
					if delegationLevelRank(d.PermissionLevel) > delegationLevelRank(delegatedApps[d.ResourceID]) {
						delegatedApps[d.ResourceID] = d.PermissionLevel
					}
				case domain.OrgResourceTypeGroup:
					if delegationLevelRank(d.PermissionLevel) > delegationLevelRank(delegatedGroups[d.ResourceID]) {
						delegatedGroups[d.ResourceID] = d.PermissionLevel
					}
				}
			}
		}
	}
	return ActorContext{
		UserID:          userID,
		Perms:           perms,
		ScopeMap:        scopeMap,
		IsOwnerOrSuper:  isOwner,
		DelegatedApps:   delegatedApps,
		DelegatedGroups: delegatedGroups,
	}
}

func (s *Service) ResolveOrgPermissionsWithScope(orgID, userID string) ([]domain.RBACRole, []string, map[string]domain.RoleDataScope) {
	now := time.Now().UTC()
	cacheKey := orgID + "|" + userID
	if s.cache != nil && orgID != "" && userID != "" {
		sh := s.cache.permShardFor(cacheKey)
		sh.mu.RLock()
		entry, ok := sh.entries[cacheKey]
		sh.mu.RUnlock()
		if ok && now.Sub(entry.loadedAt) < rbacCacheTTL {
			return cloneRoles(entry.roles), slices.Clone(entry.perms), cloneScopeMap(entry.scopeMap)
		}
	}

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
		_, deptByID, _ := s.ListCachedOrgDepartments(orgID)
		for _, md := range memberDepts {
			domain.ExpandDepartmentAndAncestors(md.DepartmentID, deptByID, deptIDSet)
		}
		if len(deptIDSet) > 0 {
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
	}

	roles := make([]domain.RBACRole, 0, len(roleIDs))
	permSet := map[string]struct{}{}
	scopeMap := map[string]domain.RoleDataScope{}
	mergeScope := func(perm string, candidate domain.RoleDataScope) {
		if DataScopeRank(candidate) > DataScopeRank(scopeMap[perm]) {
			scopeMap[perm] = candidate
		}
	}

	_, roleByID, _, rolesErr := s.ListCachedOrgRoles(orgID)
	if rolesErr != nil && len(roleIDs) > 0 {
		ridList := make([]string, 0, len(roleIDs))
		for rid := range roleIDs {
			ridList = append(ridList, rid)
		}
		roleByID, _ = s.store.GetRolesByIDs(ridList)
	}

	for rid := range roleIDs {
		r, ok := roleByID[rid]
		if !ok || r.Scope != domain.RoleScopeOrg || r.OrgID != orgID {
			continue
		}
		roleScope := r.DataScope
		if DataScopeRank(roleScope) == 0 {
			roleScope = domain.RoleDataScopeAll
		}
		r.DataScope = roleScope
		roles = append(roles, r)
		for _, p := range r.Permissions {
			if p == domain.PermOrgWildcard {
				permSet[p] = struct{}{}
				mergeScope(p, roleScope)
				for _, code := range AllOrgPermissionCodes() {
					permSet[code] = struct{}{}
					mergeScope(code, roleScope)
				}
			} else {
				permSet[p] = struct{}{}
				mergeScope(p, roleScope)
			}
		}
	}

	hasOrgOwnerRole := false
	for _, r := range roles {
		if r.Code == domain.RoleCodeOrgOwner {
			hasOrgOwnerRole = true
			break
		}
	}
	isPrimaryOwner := false
	if org, err := s.store.GetOrganization(orgID); err == nil && org.OwnerUserID != "" && org.OwnerUserID == userID {
		isPrimaryOwner = true
	}
	if isPrimaryOwner || hasOrgOwnerRole {
		permSet[domain.PermOrgWildcard] = struct{}{}
		mergeScope(domain.PermOrgWildcard, domain.RoleDataScopeAll)
		for _, code := range AllOrgPermissionCodes() {
			permSet[code] = struct{}{}
			mergeScope(code, domain.RoleDataScopeAll)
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

	if s.cache != nil && orgID != "" && userID != "" {
		sh := s.cache.permShardFor(cacheKey)
		sh.mu.Lock()
		sh.entries[cacheKey] = cachedOrgPerm{
			loadedAt: now,
			orgID:    orgID,
			userID:   userID,
			roles:    cloneRoles(roles),
			perms:    slices.Clone(perms),
			scopeMap: cloneScopeMap(scopeMap),
		}
		sh.mu.Unlock()
	}
	return roles, perms, scopeMap
}
