package auth

import (
	"container/list"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	sessionCacheShardCount  = 32
	sessionCacheMaxPerShard = 1024
	sessionCacheTTL         = 5 * time.Second
)

type cachedSessionEntry struct {
	token    string
	loadedAt time.Time
	user     domain.User
	session  domain.Session
}

type sessionCacheShard struct {
	mu     sync.Mutex
	ll     *list.List
	items  map[string]*list.Element
	byUser map[string]map[string]struct{}
	byOrg  map[string]map[string]struct{}
	sf     runtimekv.SingleFlight[cachedSessionEntry]
}

type sessionAuthCache struct {
	shards [sessionCacheShardCount]sessionCacheShard
}

func newSessionAuthCache() *sessionAuthCache {
	c := &sessionAuthCache{}
	for i := range c.shards {
		c.shards[i].resetLocked()
	}
	runtimekv.Default().SubscribeInvalidation("session_token", func(token string) {
		c.invalidateToken(token)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_user", func(userID string) {
		c.invalidateUser(userID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(orgID string) {
		c.invalidateOrg(orgID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		c.clearAll()
	})
	return c
}

func (sh *sessionCacheShard) resetLocked() {
	sh.ll = list.New()
	sh.items = make(map[string]*list.Element)
	sh.byUser = make(map[string]map[string]struct{})
	sh.byOrg = make(map[string]map[string]struct{})
}

func addSessIndex(idx map[string]map[string]struct{}, key, token string) {
	if key == "" {
		return
	}
	set, ok := idx[key]
	if !ok {
		set = make(map[string]struct{}, 2)
		idx[key] = set
	}
	set[token] = struct{}{}
}

func removeSessIndex(idx map[string]map[string]struct{}, key, token string) {
	if key == "" {
		return
	}
	set, ok := idx[key]
	if !ok {
		return
	}
	delete(set, token)
	if len(set) == 0 {
		delete(idx, key)
	}
}

func (sh *sessionCacheShard) removeElementLocked(el *list.Element) {
	if el == nil {
		return
	}
	sh.ll.Remove(el)
	entry := el.Value.(cachedSessionEntry)
	delete(sh.items, entry.token)
	removeSessIndex(sh.byUser, entry.user.ID, entry.token)
	removeSessIndex(sh.byOrg, strings.TrimSpace(entry.session.ActiveOrgID), entry.token)
	removeSessIndex(sh.byOrg, strings.TrimSpace(entry.user.HomeOrgID), entry.token)
}

func (c *sessionAuthCache) shardFor(token string) *sessionCacheShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(token))
	return &c.shards[h.Sum32()%sessionCacheShardCount]
}

func (c *sessionAuthCache) get(token string, now time.Time) (domain.User, domain.Session, bool) {
	token = strings.TrimSpace(token)
	if c == nil || token == "" {
		return domain.User{}, domain.Session{}, false
	}
	sh := c.shardFor(token)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	el, ok := sh.items[token]
	if !ok {
		return domain.User{}, domain.Session{}, false
	}
	entry := el.Value.(cachedSessionEntry)
	if now.Sub(entry.loadedAt) >= sessionCacheTTL || entry.session.ExpiresAt.Before(now) {
		sh.removeElementLocked(el)
		return domain.User{}, domain.Session{}, false
	}
	sh.ll.MoveToFront(el)
	return entry.user, entry.session, true
}

func (c *sessionAuthCache) put(token string, user domain.User, session domain.Session, now time.Time) {
	token = strings.TrimSpace(token)
	if c == nil || token == "" {
		return
	}
	sh := c.shardFor(token)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if existing, ok := sh.items[token]; ok {
		sh.removeElementLocked(existing)
	}
	for sh.ll.Len() >= sessionCacheMaxPerShard {
		back := sh.ll.Back()
		if back == nil {
			break
		}
		sh.removeElementLocked(back)
	}
	entry := cachedSessionEntry{
		token:    token,
		loadedAt: now,
		user:     user,
		session:  session,
	}
	el := sh.ll.PushFront(entry)
	sh.items[token] = el
	addSessIndex(sh.byUser, user.ID, token)
	addSessIndex(sh.byOrg, strings.TrimSpace(session.ActiveOrgID), token)
	addSessIndex(sh.byOrg, strings.TrimSpace(user.HomeOrgID), token)
}

func (c *sessionAuthCache) invalidateToken(token string) {
	token = strings.TrimSpace(token)
	if c == nil || token == "" {
		return
	}
	sh := c.shardFor(token)
	sh.mu.Lock()
	if el, ok := sh.items[token]; ok {
		sh.removeElementLocked(el)
	}
	sh.mu.Unlock()
}

func (c *sessionAuthCache) invalidateUser(userID string) {
	userID = strings.TrimSpace(userID)
	if c == nil || userID == "" {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		if tokens, ok := sh.byUser[userID]; ok {
			listTokens := make([]string, 0, len(tokens))
			for t := range tokens {
				listTokens = append(listTokens, t)
			}
			for _, t := range listTokens {
				if el, exists := sh.items[t]; exists {
					sh.removeElementLocked(el)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *sessionAuthCache) invalidateOrg(orgID string) {
	orgID = strings.TrimSpace(orgID)
	if c == nil || orgID == "" {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		if tokens, ok := sh.byOrg[orgID]; ok {
			listTokens := make([]string, 0, len(tokens))
			for t := range tokens {
				listTokens = append(listTokens, t)
			}
			for _, t := range listTokens {
				if el, exists := sh.items[t]; exists {
					sh.removeElementLocked(el)
				}
			}
		}
		sh.mu.Unlock()
	}
}

func (c *sessionAuthCache) clearAll() {
	if c == nil {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		sh.resetLocked()
		sh.mu.Unlock()
	}
}
