package oauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"mysso/backend/internal/infra/runtimekv"
)

const (
	clientSecretCacheShards      = 64
	clientSecretCacheMaxPerShard = 256
	clientSecretCacheTTL         = 60 * time.Second
)

type cachedClientSecret struct {
	storedHash     string
	providedSHA256 [32]byte
	expiresAt      int64
}

type clientSecretShard struct {
	mu      sync.RWMutex
	entries map[string]cachedClientSecret
}

type clientSecretVerifyCache struct {
	shards [clientSecretCacheShards]clientSecretShard
}

func newClientSecretVerifyCache() *clientSecretVerifyCache {
	c := &clientSecretVerifyCache{}
	for i := range c.shards {
		c.shards[i].entries = make(map[string]cachedClientSecret)
	}
	runtimekv.Default().SubscribeInvalidation("gateway_app", func(clientID string) {
		c.invalidate(clientID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		c.clearAll()
	})
	return c
}

func (c *clientSecretVerifyCache) shardFor(clientID string) *clientSecretShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(clientID))
	return &c.shards[h.Sum32()%clientSecretCacheShards]
}

func (c *clientSecretVerifyCache) verify(clientID, providedSecret, storedSecret string) bool {
	clientID = strings.TrimSpace(clientID)
	providedSecret = strings.TrimSpace(providedSecret)
	storedSecret = strings.TrimSpace(storedSecret)
	if clientID == "" || providedSecret == "" || storedSecret == "" {
		return false
	}
	providedDigest := sha256.Sum256([]byte(providedSecret))
	nowNano := time.Now().UTC().UnixNano()

	if c != nil {
		sh := c.shardFor(clientID)
		sh.mu.RLock()
		entry, ok := sh.entries[clientID]
		sh.mu.RUnlock()
		if ok && nowNano < entry.expiresAt && entry.storedHash == storedSecret {
			if subtle.ConstantTimeCompare(entry.providedSHA256[:], providedDigest[:]) == 1 {
				return true
			}
		}
	}

	if !matchesClientSecret(providedSecret, storedSecret) {
		return false
	}

	if c != nil {
		sh := c.shardFor(clientID)
		sh.mu.Lock()
		if len(sh.entries) >= clientSecretCacheMaxPerShard {
			for k, v := range sh.entries {
				if nowNano >= v.expiresAt {
					delete(sh.entries, k)
				}
			}
			if len(sh.entries) >= clientSecretCacheMaxPerShard {
				for k := range sh.entries {
					delete(sh.entries, k)
					break
				}
			}
		}
		sh.entries[clientID] = cachedClientSecret{
			storedHash:     storedSecret,
			providedSHA256: providedDigest,
			expiresAt:      nowNano + int64(clientSecretCacheTTL),
		}
		sh.mu.Unlock()
	}
	return true
}

func (c *clientSecretVerifyCache) invalidate(clientID string) {
	clientID = strings.TrimSpace(clientID)
	if c == nil || clientID == "" {
		return
	}
	sh := c.shardFor(clientID)
	sh.mu.Lock()
	delete(sh.entries, clientID)
	sh.mu.Unlock()
}

func (c *clientSecretVerifyCache) clearAll() {
	if c == nil {
		return
	}
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		sh.entries = make(map[string]cachedClientSecret)
		sh.mu.Unlock()
	}
}
