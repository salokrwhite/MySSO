package rbac

import (
	"hash/fnv"
	"slices"
	"sync"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	rbacCacheTTL        = 15 * time.Second
	rbacPermCacheShards = 32
)

type cachedOrgRoles struct {
	loadedAt time.Time
	list     []domain.RBACRole
	byID     map[string]domain.RBACRole
	byCode   map[string]domain.RBACRole
}

type cachedOrgDepts struct {
	loadedAt time.Time
	list     []domain.OrgDepartment
	byID     map[string]domain.OrgDepartment
}

type cachedPlatformPerm struct {
	loadedAt time.Time
	roles    []domain.RBACRole
	perms    []string
}

type cachedOrgPerm struct {
	loadedAt time.Time
	orgID    string
	userID   string
	roles    []domain.RBACRole
	perms    []string
	scopeMap map[string]domain.RoleDataScope
}

type orgPermShard struct {
	mu      sync.RWMutex
	entries map[string]cachedOrgPerm
}

type rbacCache struct {
	platMu        sync.RWMutex
	platLoadedAt  time.Time
	platRolesByID map[string]domain.RBACRole
	platPerms     map[string]cachedPlatformPerm

	orgMetaMu sync.RWMutex
	orgRoles  map[string]cachedOrgRoles
	orgDepts  map[string]cachedOrgDepts

	orgPermShards [rbacPermCacheShards]orgPermShard
}

func newRBACCache() *rbacCache {
	c := &rbacCache{
		platPerms: make(map[string]cachedPlatformPerm),
		orgRoles:  make(map[string]cachedOrgRoles),
		orgDepts:  make(map[string]cachedOrgDepts),
	}
	for i := range c.orgPermShards {
		c.orgPermShards[i].entries = make(map[string]cachedOrgPerm)
	}
	runtimekv.Default().SubscribeInvalidation("rbac_platform", func(_ string) {
		c.invalidatePlatform()
	})
	runtimekv.Default().SubscribeInvalidation("rbac_org", func(orgID string) {
		c.invalidateOrg(orgID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(orgID string) {
		c.invalidateOrg(orgID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_user", func(userID string) {
		c.invalidateUser(userID)
	})
	return c
}

func (c *rbacCache) permShardFor(key string) *orgPermShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &c.orgPermShards[h.Sum32()%rbacPermCacheShards]
}

func (c *rbacCache) invalidatePlatform() {
	c.platMu.Lock()
	c.platLoadedAt = time.Time{}
	c.platRolesByID = nil
	c.platPerms = make(map[string]cachedPlatformPerm)
	c.platMu.Unlock()
}

func (c *rbacCache) invalidateOrg(orgID string) {
	c.orgMetaMu.Lock()
	if orgID == "" {
		c.orgRoles = make(map[string]cachedOrgRoles)
		c.orgDepts = make(map[string]cachedOrgDepts)
	} else {
		delete(c.orgRoles, orgID)
		delete(c.orgDepts, orgID)
	}
	c.orgMetaMu.Unlock()

	for i := range c.orgPermShards {
		sh := &c.orgPermShards[i]
		sh.mu.Lock()
		if orgID == "" {
			sh.entries = make(map[string]cachedOrgPerm)
		} else {
			for k, v := range sh.entries {
				if v.orgID == orgID {
					delete(sh.entries, k)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *rbacCache) invalidateUser(userID string) {
	if userID == "" {
		return
	}
	c.platMu.Lock()
	delete(c.platPerms, userID)
	c.platMu.Unlock()

	for i := range c.orgPermShards {
		sh := &c.orgPermShards[i]
		sh.mu.Lock()
		for k, v := range sh.entries {
			if v.userID == userID {
				delete(sh.entries, k)
			}
		}
		sh.mu.Unlock()
	}
}

func cloneRoles(in []domain.RBACRole) []domain.RBACRole {
	if len(in) == 0 {
		return []domain.RBACRole{}
	}
	out := make([]domain.RBACRole, len(in))
	for i := range in {
		out[i] = in[i]
		out[i].Permissions = slices.Clone(in[i].Permissions)
	}
	return out
}

func cloneScopeMap(in map[string]domain.RoleDataScope) map[string]domain.RoleDataScope {
	out := make(map[string]domain.RoleDataScope, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (s *Service) InvalidateOrgCache(orgID string) {
	if s.cache != nil {
		s.cache.invalidateOrg(orgID)
	}
}

func (s *Service) InvalidatePlatformCache() {
	if s.cache != nil {
		s.cache.invalidatePlatform()
	}
}

func (s *Service) InvalidateUserCache(userID string) {
	if s.cache != nil {
		s.cache.invalidateUser(userID)
	}
}

func (s *Service) ListCachedOrgDepartments(orgID string) ([]domain.OrgDepartment, map[string]domain.OrgDepartment, error) {
	now := time.Now().UTC()
	if s.cache != nil {
		s.cache.orgMetaMu.RLock()
		snap, ok := s.cache.orgDepts[orgID]
		s.cache.orgMetaMu.RUnlock()
		if ok && now.Sub(snap.loadedAt) < rbacCacheTTL {
			return slices.Clone(snap.list), snap.byID, nil
		}
	}
	depts, err := s.store.ListOrgDepartments(orgID)
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[string]domain.OrgDepartment, len(depts))
	for _, d := range depts {
		byID[d.ID] = d
	}
	if s.cache != nil {
		s.cache.orgMetaMu.Lock()
		s.cache.orgDepts[orgID] = cachedOrgDepts{
			loadedAt: now,
			list:     slices.Clone(depts),
			byID:     byID,
		}
		s.cache.orgMetaMu.Unlock()
	}
	return depts, byID, nil
}

func (s *Service) ListCachedOrgRoles(orgID string) ([]domain.RBACRole, map[string]domain.RBACRole, map[string]domain.RBACRole, error) {
	now := time.Now().UTC()
	if s.cache != nil {
		s.cache.orgMetaMu.RLock()
		snap, ok := s.cache.orgRoles[orgID]
		s.cache.orgMetaMu.RUnlock()
		if ok && now.Sub(snap.loadedAt) < rbacCacheTTL {
			return cloneRoles(snap.list), snap.byID, snap.byCode, nil
		}
	}
	roles, err := s.store.ListRoles(domain.RoleScopeOrg, orgID)
	if err != nil {
		return nil, nil, nil, err
	}
	byID := make(map[string]domain.RBACRole, len(roles))
	byCode := make(map[string]domain.RBACRole, len(roles))
	filtered := make([]domain.RBACRole, 0, len(roles))
	for _, r := range roles {
		if r.Scope == domain.RoleScopeOrg && r.OrgID == orgID {
			filtered = append(filtered, r)
			byID[r.ID] = r
			byCode[r.Code] = r
		}
	}
	if s.cache != nil {
		s.cache.orgMetaMu.Lock()
		s.cache.orgRoles[orgID] = cachedOrgRoles{
			loadedAt: now,
			list:     cloneRoles(filtered),
			byID:     byID,
			byCode:   byCode,
		}
		s.cache.orgMetaMu.Unlock()
	}
	return filtered, byID, byCode, nil
}
