package appauthz

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
)

func (s *Service) ResolveUserAppPermissionsByClientID(clientID, userID string) (domain.UserAppPermissionsResult, error) {
	app, err := s.store.FindAppByClientID(strings.TrimSpace(clientID))
	if err != nil {
		return domain.UserAppPermissionsResult{}, fmt.Errorf("application not found")
	}
	return s.ResolveUserAppPermissions(app, userID)
}

func (s *Service) ResolveUserAppPermissionsForScope(orgID, appID, userID string) (domain.UserAppPermissionsResult, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return domain.UserAppPermissionsResult{}, err
	}
	return s.ResolveUserAppPermissions(app, userID)
}

func (s *Service) ResolveUserAppPermissions(app domain.ClientApp, userID string) (domain.UserAppPermissionsResult, error) {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return domain.UserAppPermissionsResult{}, fmt.Errorf("user_id is required")
	}
	if app.Status != domain.AppApproved {
		return domain.UserAppPermissionsResult{}, fmt.Errorf("application is not approved")
	}
	user, uErr := s.store.GetUser(uid)
	if uErr != nil || !authutil.AllowsAuthenticatedAccess(user) {
		return domain.UserAppPermissionsResult{}, fmt.Errorf("user account is not active")
	}
	now := time.Now().UTC()
	if s.ac != nil {
		if err := s.ac.EnsureAppAccessAllowed(app.ClientID, uid, now); err != nil {
			return domain.UserAppPermissionsResult{}, err
		}
	}

	cacheKey := app.ID + "|" + uid
	s.mu.RLock()
	if entry, ok := s.cache[cacheKey]; ok && now.Sub(entry.loadedAt) < appPermCacheTTL {
		s.mu.RUnlock()
		return entry.result, nil
	}
	s.mu.RUnlock()

	result, err := s.sf.Do(cacheKey, func() (domain.UserAppPermissionsResult, error) {
		computed, cErr := s.computeUserAppPermissions(app, uid)
		if cErr != nil {
			return domain.UserAppPermissionsResult{}, cErr
		}
		s.mu.Lock()
		if len(s.cache) >= appPermCacheMaxItems {
			// Evict expired entries first; only reset if still full
			for k, v := range s.cache {
				if now.Sub(v.loadedAt) >= appPermCacheTTL {
					delete(s.cache, k)
				}
			}
			if len(s.cache) >= appPermCacheMaxItems {
				s.cache = make(map[string]cachedAppPerm)
			}
		}
		s.cache[cacheKey] = cachedAppPerm{
			loadedAt: now,
			orgID:    strings.TrimSpace(app.OrgID),
			result:   computed,
		}
		s.mu.Unlock()
		return computed, nil
	})
	if err != nil {
		return domain.UserAppPermissionsResult{}, err
	}
	return result, nil
}

func (s *Service) computeUserAppPermissions(app domain.ClientApp, userID string) (domain.UserAppPermissionsResult, error) {
	empty := domain.UserAppPermissionsResult{
		AppID:        app.ID,
		ClientID:     app.ClientID,
		UserID:       userID,
		Roles:        []domain.AppRoleSummary{},
		Permissions:  []string{},
		ResourceTree: []domain.AppResourceNode{},
	}

	bindings, err := s.store.ListAppRoleBindings(app.ID)
	if err != nil || len(bindings) == 0 {
		return empty, err
	}

	appOrgID := strings.TrimSpace(app.OrgID)
	userGroupSet := map[string]struct{}{}
	directDeptSet := map[string]struct{}{}
	ancestorDeptSet := map[string]struct{}{}

	if appOrgID != "" {
		member, mErr := s.store.GetOrgMember(appOrgID, userID)
		if mErr == nil && member.Status == domain.OrgMemberActive {
			if groups, gErr := s.store.ListUserGroupsByOrg(appOrgID, userID); gErr == nil {
				for _, g := range groups {
					userGroupSet[g.ID] = struct{}{}
				}
			}
			if mDepts, dErr := s.store.ListOrgMemberDepartments(appOrgID, userID); dErr == nil && len(mDepts) > 0 {
				var deptByID map[string]domain.OrgDepartment
				if s.rbac != nil {
					_, deptByID, _ = s.rbac.ListCachedOrgDepartments(appOrgID)
				}
				if deptByID == nil {
					if allDepts, aErr := s.store.ListOrgDepartments(appOrgID); aErr == nil {
						deptByID = make(map[string]domain.OrgDepartment, len(allDepts))
						for _, d := range allDepts {
							deptByID[d.ID] = d
						}
					}
				}
				for _, md := range mDepts {
					directDeptSet[md.DepartmentID] = struct{}{}
					ancestorDeptSet[md.DepartmentID] = struct{}{}
					if d, ok := deptByID[md.DepartmentID]; ok {
						for _, seg := range strings.Split(strings.Trim(d.Path, "/"), "/") {
							if seg != "" {
								ancestorDeptSet[seg] = struct{}{}
							}
						}
					}
				}
			}
		}
	}

	matchedRoleIDs := map[string]struct{}{}
	for _, b := range bindings {
		switch b.SubjectType {
		case domain.AppRoleSubjectUser:
			if b.SubjectID == userID {
				matchedRoleIDs[b.RoleID] = struct{}{}
			}
		case domain.AppRoleSubjectGroup:
			if _, ok := userGroupSet[b.SubjectID]; ok {
				matchedRoleIDs[b.RoleID] = struct{}{}
			}
		case domain.AppRoleSubjectDepartment:
			if b.IncludeSubDepartments {
				if _, ok := ancestorDeptSet[b.SubjectID]; ok {
					matchedRoleIDs[b.RoleID] = struct{}{}
				}
			} else {
				if _, ok := directDeptSet[b.SubjectID]; ok {
					matchedRoleIDs[b.RoleID] = struct{}{}
				}
			}
		}
	}
	if len(matchedRoleIDs) == 0 {
		return empty, nil
	}

	allRoles, err := s.store.ListAppRoles(app.ID)
	if err != nil {
		return empty, err
	}
	roleResMap, err := s.store.ListAppRoleResourceMapByApp(app.ID)
	if err != nil {
		return empty, err
	}
	allResources, err := s.store.ListAppResources(app.ID)
	if err != nil {
		return empty, err
	}

	activeRoles := make([]domain.AppRoleSummary, 0, len(matchedRoleIDs))
	grantedResourceIDs := make(map[string]struct{})
	for _, r := range allRoles {
		if !r.Enabled {
			continue
		}
		if _, matched := matchedRoleIDs[r.ID]; !matched {
			continue
		}
		activeRoles = append(activeRoles, domain.AppRoleSummary{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		})
		for _, resID := range roleResMap[r.ID] {
			grantedResourceIDs[resID] = struct{}{}
		}
	}
	sort.Slice(activeRoles, func(i, j int) bool {
		return activeRoles[i].Code < activeRoles[j].Code
	})

	if len(grantedResourceIDs) == 0 {
		empty.Roles = activeRoles
		return empty, nil
	}

	resByID := make(map[string]domain.AppResource, len(allResources))
	for _, r := range allResources {
		resByID[r.ID] = r
	}

	// Build flat enabled permission codes (only explicitly granted & enabled resources).
	permSet := make(map[string]struct{}, len(grantedResourceIDs))
	treeResourceIDs := make(map[string]struct{}, len(grantedResourceIDs))
	for _, r := range allResources {
		if !r.Enabled {
			continue
		}
		if _, granted := grantedResourceIDs[r.ID]; !granted {
			continue
		}
		permSet[r.Code] = struct{}{}
		treeResourceIDs[r.ID] = struct{}{}
		// Include enabled ancestor containers so the returned resource_tree preserves menu hierarchy.
		curr := r.ParentID
		visited := map[string]struct{}{}
		for curr != "" {
			if _, seen := visited[curr]; seen {
				break
			}
			visited[curr] = struct{}{}
			p, ok := resByID[curr]
			if !ok || !p.Enabled {
				break
			}
			treeResourceIDs[p.ID] = struct{}{}
			curr = p.ParentID
		}
	}

	perms := make([]string, 0, len(permSet))
	for code := range permSet {
		perms = append(perms, code)
	}
	sort.Strings(perms)

	treeItems := make([]domain.AppResource, 0, len(treeResourceIDs))
	for _, r := range allResources {
		if _, ok := treeResourceIDs[r.ID]; ok {
			treeItems = append(treeItems, r)
		}
	}

	return domain.UserAppPermissionsResult{
		AppID:        app.ID,
		ClientID:     app.ClientID,
		UserID:       userID,
		Roles:        activeRoles,
		Permissions:  perms,
		ResourceTree: BuildResourceTree(treeItems),
	}, nil
}
