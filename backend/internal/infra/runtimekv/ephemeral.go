package runtimekv

import (
	"container/list"
	"context"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	numEphemeralShards     = 64
	maxNoncesPerShard      = 4096 // 64 * 4096 = 262,144 nonces locally, O(1) LRU-evicted (never global fail-closed)
	maxEphemeralPerShard   = 1024 // 64 * 1024 = 65,536 ephemeral items (captcha / logout bridge)
	redisHotOpTimeout      = 250 * time.Millisecond
)

var luaReleaseLease = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`)

var luaGetAndDel = redis.NewScript(`
local val = redis.call("GET", KEYS[1])
if val then
    redis.call("DEL", KEYS[1])
end
return val
`)

type nonceItem struct {
	key       string
	expiresAt time.Time
	elem      *list.Element
}

type blobItem struct {
	key       string
	data      []byte
	expiresAt time.Time
	elem      *list.Element
}

type ephemeralShard struct {
	mu        sync.Mutex
	nonces    map[string]*nonceItem
	nonceLRU  *list.List
	blobs     map[string]*blobItem
	blobLRU   *list.List
	leases    map[string]*nonceItem
}

type shardedEphemeralStore struct {
	shards [numEphemeralShards]ephemeralShard
}

func newShardedEphemeralStore() *shardedEphemeralStore {
	s := &shardedEphemeralStore{}
	for i := range s.shards {
		s.shards[i] = ephemeralShard{
			nonces:   make(map[string]*nonceItem),
			nonceLRU: list.New(),
			blobs:    make(map[string]*blobItem),
			blobLRU:  list.New(),
			leases:   make(map[string]*nonceItem),
		}
	}
	return s
}

func (s *shardedEphemeralStore) shardFor(key string) *ephemeralShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &s.shards[h.Sum32()%numEphemeralShards]
}

func (s *shardedEphemeralStore) markNonceIfNew(composite string, ttl time.Duration, now time.Time) bool {
	sh := s.shardFor(composite)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if existing, ok := sh.nonces[composite]; ok {
		if existing.expiresAt.After(now) {
			return false
		}
		sh.nonceLRU.Remove(existing.elem)
		delete(sh.nonces, composite)
	}
	// Opportunistically reap a few expired entries from the tail, then evict oldest LRU if full.
	for i := 0; i < 4 && sh.nonceLRU.Len() > 0; i++ {
		back := sh.nonceLRU.Back()
		item := back.Value.(*nonceItem)
		if !item.expiresAt.After(now) {
			sh.nonceLRU.Remove(back)
			delete(sh.nonces, item.key)
		} else {
			break
		}
	}
	if len(sh.nonces) >= maxNoncesPerShard && sh.nonceLRU.Len() > 0 {
		back := sh.nonceLRU.Back()
		item := back.Value.(*nonceItem)
		sh.nonceLRU.Remove(back)
		delete(sh.nonces, item.key)
	}
	it := &nonceItem{
		key:       composite,
		expiresAt: now.Add(ttl),
	}
	it.elem = sh.nonceLRU.PushFront(it)
	sh.nonces[composite] = it
	return true
}

func (s *shardedEphemeralStore) setBlob(composite string, data []byte, ttl time.Duration, now time.Time) {
	sh := s.shardFor(composite)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	copied := append([]byte(nil), data...)
	if existing, ok := sh.blobs[composite]; ok {
		existing.data = copied
		existing.expiresAt = now.Add(ttl)
		sh.blobLRU.MoveToFront(existing.elem)
		return
	}
	for i := 0; i < 4 && sh.blobLRU.Len() > 0; i++ {
		back := sh.blobLRU.Back()
		item := back.Value.(*blobItem)
		if !item.expiresAt.After(now) {
			sh.blobLRU.Remove(back)
			delete(sh.blobs, item.key)
		} else {
			break
		}
	}
	if len(sh.blobs) >= maxEphemeralPerShard && sh.blobLRU.Len() > 0 {
		back := sh.blobLRU.Back()
		item := back.Value.(*blobItem)
		sh.blobLRU.Remove(back)
		delete(sh.blobs, item.key)
	}
	it := &blobItem{
		key:       composite,
		data:      copied,
		expiresAt: now.Add(ttl),
	}
	it.elem = sh.blobLRU.PushFront(it)
	sh.blobs[composite] = it
}

func (s *shardedEphemeralStore) getBlob(composite string, deleteOnHit bool, now time.Time) ([]byte, bool) {
	sh := s.shardFor(composite)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	existing, ok := sh.blobs[composite]
	if !ok {
		return nil, false
	}
	if !existing.expiresAt.After(now) {
		sh.blobLRU.Remove(existing.elem)
		delete(sh.blobs, composite)
		return nil, false
	}
	out := append([]byte(nil), existing.data...)
	if deleteOnHit {
		sh.blobLRU.Remove(existing.elem)
		delete(sh.blobs, composite)
	} else {
		sh.blobLRU.MoveToFront(existing.elem)
	}
	return out, true
}

func (s *shardedEphemeralStore) deleteBlob(composite string) {
	sh := s.shardFor(composite)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if existing, ok := sh.blobs[composite]; ok {
		sh.blobLRU.Remove(existing.elem)
		delete(sh.blobs, composite)
	}
}

func (s *shardedEphemeralStore) tryAcquireLease(name, token string, ttl time.Duration, now time.Time) bool {
	sh := s.shardFor(name)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if existing, ok := sh.leases[name]; ok && existing.expiresAt.After(now) {
		return false
	}
	sh.leases[name] = &nonceItem{
		key:       token,
		expiresAt: now.Add(ttl),
	}
	return true
}

func (s *shardedEphemeralStore) releaseLease(name, token string) {
	sh := s.shardFor(name)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if existing, ok := sh.leases[name]; ok && existing.key == token {
		delete(sh.leases, name)
	}
}

// MarkNonceIfNew atomically records a replay-protection nonce across the cluster (Redis SET NX PX)
// with bounded sharded O(1) LRU fallback that never triggers a global fail-closed outage.
func (m *Manager) MarkNonceIfNew(namespace, key string, ttl time.Duration) bool {
	namespace = strings.TrimSpace(namespace)
	key = strings.TrimSpace(key)
	if key == "" || ttl <= 0 {
		return true
	}
	composite := namespace + ":" + key
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:nc:%s", st.keyPrefix, composite)
		ok, err := st.client.SetNX(ctx, rKey, "1", ttl).Result()
		cancel()
		st.recordRedisResult(err)
		if err == nil {
			if ok {
				_ = m.eph.markNonceIfNew(composite, ttl, time.Now())
			}
			return ok
		}
	}
	return m.eph.markNonceIfNew(composite, ttl, time.Now())
}

func (m *Manager) SetEphemeral(namespace, key string, payload []byte, ttl time.Duration) {
	namespace = strings.TrimSpace(namespace)
	key = strings.TrimSpace(key)
	if key == "" || ttl <= 0 {
		return
	}
	composite := namespace + ":" + key
	m.eph.setBlob(composite, payload, ttl, time.Now())
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:ep:%s", st.keyPrefix, composite)
		err := st.client.Set(ctx, rKey, payload, ttl).Err()
		cancel()
		st.recordRedisResult(err)
	}
}

func (m *Manager) GetEphemeral(namespace, key string) ([]byte, bool) {
	namespace = strings.TrimSpace(namespace)
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, false
	}
	composite := namespace + ":" + key
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:ep:%s", st.keyPrefix, composite)
		raw, err := st.client.Get(ctx, rKey).Bytes()
		cancel()
		if err == nil {
			st.recordRedisResult(nil)
			return raw, true
		}
		if err == redis.Nil {
			st.recordRedisResult(nil)
			return nil, false
		}
		st.recordRedisResult(err)
	}
	return m.eph.getBlob(composite, false, time.Now())
}

func (m *Manager) GetAndDeleteEphemeral(namespace, key string) ([]byte, bool) {
	namespace = strings.TrimSpace(namespace)
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, false
	}
	composite := namespace + ":" + key
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:ep:%s", st.keyPrefix, composite)
		res, err := luaGetAndDel.Run(ctx, st.client, []string{rKey}).Result()
		cancel()
		if err == nil {
			st.recordRedisResult(nil)
			m.eph.deleteBlob(composite)
			if sVal, ok := res.(string); ok {
				return []byte(sVal), true
			}
			return nil, false
		}
		if err == redis.Nil {
			st.recordRedisResult(nil)
			m.eph.deleteBlob(composite)
			return nil, false
		}
		st.recordRedisResult(err)
	}
	return m.eph.getBlob(composite, true, time.Now())
}

func (m *Manager) DeleteEphemeral(namespace, key string) {
	namespace = strings.TrimSpace(namespace)
	key = strings.TrimSpace(key)
	if key == "" {
		return
	}
	composite := namespace + ":" + key
	m.eph.deleteBlob(composite)
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:ep:%s", st.keyPrefix, composite)
		err := st.client.Del(ctx, rKey).Err()
		cancel()
		st.recordRedisResult(err)
	}
}

// TryAcquireLease acquires a distributed short-lived leader lease (e.g. background DB cleanup).
func (m *Manager) TryAcquireLease(name string, ttl time.Duration) (func(), bool) {
	name = strings.TrimSpace(name)
	if name == "" || ttl <= 0 {
		return func() {}, true
	}
	leaseToken := m.nodeID + ":" + uuid.NewString()
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:lease:%s", st.keyPrefix, name)
		ok, err := st.client.SetNX(ctx, rKey, leaseToken, ttl).Result()
		cancel()
		st.recordRedisResult(err)
		if err == nil {
			if !ok {
				return nil, false
			}
			return func() {
				rCtx, rCancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
				_ = luaReleaseLease.Run(rCtx, st.client, []string{rKey}, leaseToken).Err()
				rCancel()
			}, true
		}
	}
	if !m.eph.tryAcquireLease(name, leaseToken, ttl, time.Now()) {
		return nil, false
	}
	return func() {
		m.eph.releaseLease(name, leaseToken)
	}, true
}
