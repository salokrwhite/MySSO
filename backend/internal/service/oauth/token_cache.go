package oauth

import (
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/common/authutil"
)

const (
	gatewayTokenSnapshotTTL      = 10 * time.Second
	gatewayTokenCacheShardCount  = 16
	gatewayTokenCacheMaxPerShard = 1024
)

type GatewayTokenValidation struct {
	Claims       map[string]any
	OrgAuthorized bool
	OrgRoleCodes []string
}

type tokenAuthSnapshot struct {
	loadedAt      time.Time
	valid         bool
	orgAuthorized bool
	orgRoleCodes  []string
	userID        string
	clientID      string
	orgID         string
}

type tokenCacheShard struct {
	mu      sync.RWMutex
	entries map[string]tokenAuthSnapshot
}

type inFlightCall struct {
	wg  sync.WaitGroup
	val tokenAuthSnapshot
	err error
}

type gatewayTokenAuthCache struct {
	shards   [gatewayTokenCacheShardCount]tokenCacheShard
	flightMu sync.Mutex
	inFlight map[string]*inFlightCall
}

func newGatewayTokenAuthCache() *gatewayTokenAuthCache {
	c := &gatewayTokenAuthCache{
		inFlight: make(map[string]*inFlightCall),
	}
	for i := range c.shards {
		c.shards[i].entries = make(map[string]tokenAuthSnapshot)
	}
	runtimekv.Default().SubscribeInvalidation("gateway_user", func(key string) {
		c.invalidateByField(key, "", "")
	})
	runtimekv.Default().SubscribeInvalidation("gateway_app", func(key string) {
		c.invalidateByField("", key, "")
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(key string) {
		c.invalidateByField("", "", key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		c.clearAll()
	})
	return c
}

func (c *gatewayTokenAuthCache) shardFor(key string) *tokenCacheShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &c.shards[h.Sum32()%gatewayTokenCacheShardCount]
}

func (c *gatewayTokenAuthCache) get(key string, now time.Time) (tokenAuthSnapshot, bool) {
	sh := c.shardFor(key)
	sh.mu.RLock()
	entry, ok := sh.entries[key]
	sh.mu.RUnlock()
	if !ok || now.Sub(entry.loadedAt) >= gatewayTokenSnapshotTTL {
		return tokenAuthSnapshot{}, false
	}
	return entry, true
}

func (c *gatewayTokenAuthCache) put(key string, snap tokenAuthSnapshot) {
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if len(sh.entries) >= gatewayTokenCacheMaxPerShard {
		now := snap.loadedAt
		evicted := 0
		for k, v := range sh.entries {
			if now.Sub(v.loadedAt) >= gatewayTokenSnapshotTTL {
				delete(sh.entries, k)
				evicted++
			}
		}
		if len(sh.entries) >= gatewayTokenCacheMaxPerShard {
			// Evict oldest arbitrary entry to stay strictly bounded.
			var oldestKey string
			var oldestAt time.Time
			for k, v := range sh.entries {
				if oldestKey == "" || v.loadedAt.Before(oldestAt) {
					oldestKey = k
					oldestAt = v.loadedAt
				}
			}
			if oldestKey != "" {
				delete(sh.entries, oldestKey)
			}
		}
	}
	sh.entries[key] = snap
}

func (c *gatewayTokenAuthCache) invalidateByField(userID, clientID, orgID string) {
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		for k, v := range sh.entries {
			if (userID != "" && v.userID == userID) ||
				(clientID != "" && v.clientID == clientID) ||
				(orgID != "" && v.orgID == orgID) {
				delete(sh.entries, k)
			}
		}
		sh.mu.Unlock()
	}
}

func (c *gatewayTokenAuthCache) clearAll() {
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		sh.entries = make(map[string]tokenAuthSnapshot)
		sh.mu.Unlock()
	}
}

func (c *gatewayTokenAuthCache) doSingleFlight(key string, fn func() (tokenAuthSnapshot, error)) (tokenAuthSnapshot, error) {
	c.flightMu.Lock()
	if call, exists := c.inFlight[key]; exists {
		c.flightMu.Unlock()
		call.wg.Wait()
		return call.val, call.err
	}
	call := &inFlightCall{}
	call.wg.Add(1)
	c.inFlight[key] = call
	c.flightMu.Unlock()

	call.val, call.err = fn()
	call.wg.Done()

	c.flightMu.Lock()
	delete(c.inFlight, key)
	c.flightMu.Unlock()
	return call.val, call.err
}

// ValidateAccessTokenForGateway validates an access token and optional target organization authorization
// using a singleflight-coalesced 10s snapshot cache (0 SQL on warm cache; deduplicated entity load on miss).
func (s *OAuthService) ValidateAccessTokenForGateway(accessToken, targetOrgID string) (GatewayTokenValidation, error) {
	claims, err := s.deps.JWT.Parse(accessToken)
	if err != nil {
		return GatewayTokenValidation{}, err
	}
	userID := strings.TrimSpace(claimString(claims["sub"]))
	clientID := strings.TrimSpace(claimString(claims["azp"]))
	if clientID == "" {
		clientID = strings.TrimSpace(claimString(claims["client_id"]))
	}
	tokenOrgID := strings.TrimSpace(claimString(claims["org_id"]))
	targetOrgID = strings.TrimSpace(targetOrgID)
	authVer := claimInt(claims["ver"])
	appVer := claimInt(claims["app_ver"])

	if userID == "" || clientID == "" || authVer <= 0 || appVer <= 0 {
		return GatewayTokenValidation{}, fmt.Errorf("invalid token")
	}
	if targetOrgID != "" && tokenOrgID != "" && tokenOrgID != targetOrgID {
		return GatewayTokenValidation{
			Claims:        claims,
			OrgAuthorized: false,
		}, nil
	}

	effectiveCacheOrg := targetOrgID
	if effectiveCacheOrg == "" {
		effectiveCacheOrg = tokenOrgID
	}
	cacheKey := fmt.Sprintf("%s|%s|%s|%d|%d", targetOrgID, clientID, userID, authVer, appVer)
	now := time.Now().UTC()

	if s.authCache != nil {
		if snap, ok := s.authCache.get(cacheKey, now); ok {
			if !snap.valid {
				return GatewayTokenValidation{}, fmt.Errorf("invalid token")
			}
			return GatewayTokenValidation{
				Claims:        claims,
				OrgAuthorized: snap.orgAuthorized,
				OrgRoleCodes:  append([]string{}, snap.orgRoleCodes...),
			}, nil
		}
	}

	loader := func() (tokenAuthSnapshot, error) {
		loadTime := time.Now().UTC()
		base := tokenAuthSnapshot{
			loadedAt: loadTime,
			userID:   userID,
			clientID: clientID,
			orgID:    effectiveCacheOrg,
		}

		user, err := s.deps.Store.GetUser(userID)
		if err != nil || !authutil.AllowsAuthenticatedAccess(user) || !tokenVersionMatchesUser(claims, user) {
			return base, nil
		}
		app, err := s.deps.Store.FindAppByClientID(clientID)
		if err != nil || app.Status != domain.AppApproved {
			return base, nil
		}
		if appVer != s.accessControl.GetCurrentAppAccessVersion(app.ID, user.ID) {
			return base, nil
		}
		accessStatus, _, _, _, accessErr := s.accessControl.EvaluateLoadedUserAppAccess(app, user, loadTime)
		if accessErr != nil || accessStatus != accesscontrol.ConsentAccessStatusNormal {
			return base, nil
		}
		// If token carries an org_id claim, that org and membership must still be active.
		if tokenOrgID != "" {
			tOrg, oErr := s.deps.Store.GetOrganization(tokenOrgID)
			if oErr != nil || tOrg.Status != domain.OrgStatusActive {
				return base, nil
			}
			tMem, mErr := s.deps.Store.GetOrgMember(tokenOrgID, user.ID)
			if mErr != nil || tMem.Status != domain.OrgMemberActive {
				return base, nil
			}
		}

		base.valid = true
		if targetOrgID == "" {
			base.orgAuthorized = true
			return base, nil
		}

		// Target organization gateway authorization
		if strings.TrimSpace(app.OrgID) != targetOrgID {
			base.orgAuthorized = false
			return base, nil
		}
		if tokenOrgID == "" {
			tOrg, oErr := s.deps.Store.GetOrganization(targetOrgID)
			if oErr != nil || tOrg.Status != domain.OrgStatusActive {
				base.orgAuthorized = false
				return base, nil
			}
			tMem, mErr := s.deps.Store.GetOrgMember(targetOrgID, user.ID)
			if mErr != nil || tMem.Status != domain.OrgMemberActive {
				base.orgAuthorized = false
				return base, nil
			}
		}
		base.orgAuthorized = true
		if s.rbac != nil {
			roles, _ := s.rbac.ResolveOrgRolesAndPermissions(targetOrgID, user.ID)
			codes := make([]string, 0, len(roles))
			for _, r := range roles {
				if strings.TrimSpace(r.Code) != "" {
					codes = append(codes, r.Code)
				}
			}
			base.orgRoleCodes = codes
		}
		return base, nil
	}

	var snap tokenAuthSnapshot
	if s.authCache != nil {
		snap, err = s.authCache.doSingleFlight(cacheKey, loader)
		if err != nil {
			return GatewayTokenValidation{}, err
		}
		s.authCache.put(cacheKey, snap)
	} else {
		snap, err = loader()
		if err != nil {
			return GatewayTokenValidation{}, err
		}
	}

	if !snap.valid {
		return GatewayTokenValidation{}, fmt.Errorf("invalid token")
	}
	return GatewayTokenValidation{
		Claims:        claims,
		OrgAuthorized: snap.orgAuthorized,
		OrgRoleCodes:  append([]string{}, snap.orgRoleCodes...),
	}, nil
}
