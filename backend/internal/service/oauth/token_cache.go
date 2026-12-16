package oauth

import (
	"container/list"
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
	gatewayTokenCacheShardCount  = 64
	gatewayTokenCacheMaxPerShard = 4096
)

type GatewayTokenValidation struct {
	Claims        map[string]any
	OrgAuthorized bool
	OrgRoleCodes  []string
}

type tokenAuthSnapshot struct {
	key           string
	loadedAt      time.Time
	valid         bool
	orgAuthorized bool
	orgRoleCodes  []string
	userID        string
	clientID      string
	orgIDs        []string
}

type tokenCacheShard struct {
	mu       sync.Mutex
	ll       *list.List
	items    map[string]*list.Element
	byUser   map[string]map[string]struct{}
	byClient map[string]map[string]struct{}
	byOrg    map[string]map[string]struct{}
	sf       runtimekv.SingleFlight[tokenAuthSnapshot]
}

type gatewayTokenAuthCache struct {
	shards [gatewayTokenCacheShardCount]tokenCacheShard
}

func newGatewayTokenAuthCache() *gatewayTokenAuthCache {
	c := &gatewayTokenAuthCache{}
	for i := range c.shards {
		c.shards[i].resetLocked()
	}
	runtimekv.Default().SubscribeInvalidation("gateway_user", func(key string) {
		c.invalidateByUser(key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_app", func(key string) {
		c.invalidateByClient(key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(key string) {
		c.invalidateByOrg(key)
	})
	runtimekv.Default().SubscribeInvalidation("rbac_org", func(key string) {
		c.invalidateByOrg(key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		c.clearAll()
	})
	return c
}

func (sh *tokenCacheShard) resetLocked() {
	sh.ll = list.New()
	sh.items = make(map[string]*list.Element)
	sh.byUser = make(map[string]map[string]struct{})
	sh.byClient = make(map[string]map[string]struct{})
	sh.byOrg = make(map[string]map[string]struct{})
}

func addSecondaryIndex(idx map[string]map[string]struct{}, field, cacheKey string) {
	if field == "" {
		return
	}
	set, ok := idx[field]
	if !ok {
		set = make(map[string]struct{}, 2)
		idx[field] = set
	}
	set[cacheKey] = struct{}{}
}

func removeSecondaryIndex(idx map[string]map[string]struct{}, field, cacheKey string) {
	if field == "" {
		return
	}
	set, ok := idx[field]
	if !ok {
		return
	}
	delete(set, cacheKey)
	if len(set) == 0 {
		delete(idx, field)
	}
}

func (sh *tokenCacheShard) removeElementLocked(el *list.Element) {
	if el == nil {
		return
	}
	sh.ll.Remove(el)
	snap := el.Value.(tokenAuthSnapshot)
	delete(sh.items, snap.key)
	removeSecondaryIndex(sh.byUser, snap.userID, snap.key)
	removeSecondaryIndex(sh.byClient, snap.clientID, snap.key)
	for _, oid := range snap.orgIDs {
		removeSecondaryIndex(sh.byOrg, oid, snap.key)
	}
}

func (c *gatewayTokenAuthCache) shardFor(key string) *tokenCacheShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &c.shards[h.Sum32()%gatewayTokenCacheShardCount]
}

func (c *gatewayTokenAuthCache) get(key string, now time.Time) (tokenAuthSnapshot, bool) {
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	el, ok := sh.items[key]
	if !ok {
		return tokenAuthSnapshot{}, false
	}
	snap := el.Value.(tokenAuthSnapshot)
	if now.Sub(snap.loadedAt) >= gatewayTokenSnapshotTTL {
		sh.removeElementLocked(el)
		return tokenAuthSnapshot{}, false
	}
	sh.ll.MoveToFront(el)
	return snap, true
}

func (c *gatewayTokenAuthCache) put(key string, snap tokenAuthSnapshot) {
	snap.key = key
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if existing, ok := sh.items[key]; ok {
		sh.removeElementLocked(existing)
	}
	for sh.ll.Len() >= gatewayTokenCacheMaxPerShard {
		back := sh.ll.Back()
		if back == nil {
			break
		}
		sh.removeElementLocked(back)
	}
	el := sh.ll.PushFront(snap)
	sh.items[key] = el
	addSecondaryIndex(sh.byUser, snap.userID, key)
	addSecondaryIndex(sh.byClient, snap.clientID, key)
	for _, oid := range snap.orgIDs {
		addSecondaryIndex(sh.byOrg, oid, key)
	}
}

func (c *gatewayTokenAuthCache) invalidateByUser(userID string) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		if keys, ok := sh.byUser[userID]; ok {
			keyList := make([]string, 0, len(keys))
			for k := range keys {
				keyList = append(keyList, k)
			}
			for _, k := range keyList {
				if el, exists := sh.items[k]; exists {
					sh.removeElementLocked(el)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *gatewayTokenAuthCache) invalidateByClient(clientID string) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		if keys, ok := sh.byClient[clientID]; ok {
			keyList := make([]string, 0, len(keys))
			for k := range keys {
				keyList = append(keyList, k)
			}
			for _, k := range keyList {
				if el, exists := sh.items[k]; exists {
					sh.removeElementLocked(el)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *gatewayTokenAuthCache) invalidateByOrg(orgID string) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		if keys, ok := sh.byOrg[orgID]; ok {
			keyList := make([]string, 0, len(keys))
			for k := range keys {
				keyList = append(keyList, k)
			}
			for _, k := range keyList {
				if el, exists := sh.items[k]; exists {
					sh.removeElementLocked(el)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *gatewayTokenAuthCache) clearAll() {
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		sh.resetLocked()
		sh.mu.Unlock()
	}
}

func collectUniqueOrgs(candidates ...string) []string {
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		trimmed := strings.TrimSpace(c)
		if trimmed == "" {
			continue
		}
		dup := false
		for _, existing := range out {
			if existing == trimmed {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, trimmed)
		}
	}
	return out
}

// ValidateSelfAppM2MToken validates a client_credentials bearer token when an application
// queries its own downstream endpoints (such as /api/app/users/:userId/permissions).
// Unlike ValidateAccessTokenForGateway("", ...) which restricts org apps to platform-scoped
// API resources, this allows both platform and org-scoped apps to authenticate for themselves.
func (s *OAuthService) ValidateSelfAppM2MToken(accessToken string) (string, error) {
	claims, err := s.deps.JWT.Parse(strings.TrimSpace(accessToken))
	if err != nil {
		return "", fmt.Errorf("invalid token")
	}
	if !strings.EqualFold(claimString(claims["token_use"]), "client_credentials") &&
		!strings.EqualFold(claimString(claims["gty"]), "client_credentials") {
		return "", fmt.Errorf("client_credentials token is required")
	}
	clientID := strings.TrimSpace(claimString(claims["azp"]))
	if clientID == "" {
		clientID = strings.TrimSpace(claimString(claims["client_id"]))
	}
	appEpoch := claimInt(claims["app_epoch"])
	if clientID == "" || appEpoch <= 0 {
		return "", fmt.Errorf("invalid token")
	}
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil || app.Status != domain.AppApproved {
		return "", fmt.Errorf("invalid token")
	}
	if app.AccessEpoch > 0 && app.AccessEpoch != appEpoch {
		return "", fmt.Errorf("invalid token")
	}
	if appOrgID := strings.TrimSpace(app.OrgID); appOrgID != "" {
		org, oErr := s.deps.Store.GetOrganization(appOrgID)
		if oErr != nil || org.Status != domain.OrgStatusActive {
			return "", fmt.Errorf("invalid token")
		}
	}
	return app.ClientID, nil
}

// ValidateAccessTokenForGateway validates an access token and optional target organization authorization
// using a 64-shard O(1) LRU + per-shard SingleFlight 10s snapshot cache.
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
	tokenUse := strings.ToLower(strings.TrimSpace(claimString(claims["token_use"])))
	if tokenUse == "client_credentials" || strings.EqualFold(strings.TrimSpace(claimString(claims["gty"])), "client_credentials") {
		appEpoch := claimInt(claims["app_epoch"])
		if clientID == "" || appEpoch <= 0 {
			return GatewayTokenValidation{}, fmt.Errorf("invalid token")
		}
		if targetOrgID != "" && tokenOrgID != "" && tokenOrgID != targetOrgID {
			return GatewayTokenValidation{
				Claims:        claims,
				OrgAuthorized: false,
			}, nil
		}
		tokenAud := strings.TrimSpace(claimString(claims["aud"]))
		cacheKey := fmt.Sprintf("m2m|%s|%s|%s|%s|%d", targetOrgID, tokenOrgID, clientID, tokenAud, appEpoch)
		now := time.Now().UTC()
		if s.authCache != nil {
			if snap, ok := s.authCache.get(cacheKey, now); ok {
				if !snap.valid {
					return GatewayTokenValidation{}, fmt.Errorf("invalid token")
				}
				return GatewayTokenValidation{
					Claims:        claims,
					OrgAuthorized: snap.orgAuthorized,
				}, nil
			}
		}
		m2mLoader := func() (tokenAuthSnapshot, error) {
			loadTime := time.Now().UTC()
			base := tokenAuthSnapshot{
				loadedAt: loadTime,
				clientID: clientID,
				orgIDs:   collectUniqueOrgs(targetOrgID, tokenOrgID),
			}
			app, aErr := s.deps.Store.FindAppByClientID(clientID)
			if aErr != nil || app.Status != domain.AppApproved || !app.SupportsGrantType("client_credentials") {
				return base, nil
			}
			expectedEpoch := app.AccessEpoch
			if expectedEpoch < 1 {
				expectedEpoch = 1
			}
			if appEpoch != expectedEpoch {
				return base, nil
			}
			appOrgID := strings.TrimSpace(app.OrgID)
			base.orgIDs = collectUniqueOrgs(targetOrgID, tokenOrgID, appOrgID)
			if appOrgID != "" {
				orgItem, oErr := s.deps.Store.GetOrganization(appOrgID)
				if oErr != nil || orgItem.Status != domain.OrgStatusActive {
					return base, nil
				}
			}
			// Re-verify audience against live app.AllowedAudiences and enabled api_resources
			// so disabling/deleting an API resource or unbinding it immediately revokes active M2M tokens.
			defaultAud := strings.TrimSpace(s.deps.Cfg.OIDC.DefaultAudience)
			isPlatformAPIResource := false
			if tokenAud != "" && tokenAud != defaultAud {
				audAllowed := false
				for _, a := range app.AllowedAudiences {
					if strings.TrimSpace(a) == tokenAud {
						audAllowed = true
						break
					}
				}
				if !audAllowed {
					return base, nil
				}
				res, rErr := s.deps.Store.FindAPIResourceByIdentifier(tokenAud)
				if rErr != nil || !res.Enabled {
					return base, nil
				}
				if res.OrgID != "" && res.OrgID != appOrgID {
					return base, nil
				}
				isPlatformAPIResource = res.OrgID == ""
			} else if len(app.AllowedAudiences) > 0 {
				// App is restricted to explicit audiences; reject default-audience tokens.
				return base, nil
			}
			// On platform gateway (targetOrgID == ""), an org-scoped M2M app may only authenticate
			// if it explicitly targets an enabled platform-scoped API resource (res.OrgID == "").
			if targetOrgID == "" && appOrgID != "" && !isPlatformAPIResource {
				return base, nil
			}
			base.valid = true
			if targetOrgID == "" || appOrgID == targetOrgID {
				base.orgAuthorized = true
			}
			return base, nil
		}
		var snap tokenAuthSnapshot
		if s.authCache != nil {
			sh := s.authCache.shardFor(cacheKey)
			snap, err = sh.sf.Do(cacheKey, func() (tokenAuthSnapshot, error) {
				loaded, lErr := m2mLoader()
				if lErr == nil {
					s.authCache.put(cacheKey, loaded)
				}
				return loaded, lErr
			})
		} else {
			snap, err = m2mLoader()
		}
		if err != nil || !snap.valid {
			return GatewayTokenValidation{}, fmt.Errorf("invalid token")
		}
		return GatewayTokenValidation{
			Claims:        claims,
			OrgAuthorized: snap.orgAuthorized,
		}, nil
	}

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

	cacheKey := fmt.Sprintf("%s|%s|%s|%s|%d|%d", targetOrgID, tokenOrgID, clientID, userID, authVer, appVer)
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
			orgIDs:   collectUniqueOrgs(targetOrgID, tokenOrgID),
		}

		user, err := s.deps.Store.GetUser(userID)
		if err != nil || !authutil.AllowsAuthenticatedAccess(user) || !tokenVersionMatchesUser(claims, user) {
			return base, nil
		}
		app, err := s.deps.Store.FindAppByClientID(clientID)
		if err != nil || app.Status != domain.AppApproved {
			return base, nil
		}
		base.orgIDs = collectUniqueOrgs(targetOrgID, tokenOrgID, app.OrgID, user.HomeOrgID)

		if appVer != s.accessControl.GetCurrentLoadedAppAccessVersion(app, user.ID) {
			return base, nil
		}
		accessStatus, _, _, _, accessErr := s.accessControl.EvaluateLoadedUserAppAccess(app, user, loadTime)
		if accessErr != nil || accessStatus != accesscontrol.ConsentAccessStatusNormal {
			return base, nil
		}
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
		sh := s.authCache.shardFor(cacheKey)
		snap, err = sh.sf.Do(cacheKey, func() (tokenAuthSnapshot, error) {
			loaded, lErr := loader()
			if lErr == nil {
				s.authCache.put(cacheKey, loaded)
			}
			return loaded, lErr
		})
		if err != nil {
			return GatewayTokenValidation{}, err
		}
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
