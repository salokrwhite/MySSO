package runtimekv

import (
	"container/list"
	"hash/fnv"
	"sync"
	"time"
)

const (
	numMemoryShards         = 64
	maxRateKeysPerShard     = 2048 // 64 * 2048 = 131,072 keys total, bounded & LRU-evicted
	maxCooldownKeysPerShard = 1024 // 64 * 1024 = 65,536 keys total
	maxQuotaKeysPerShard    = 1024
)

// slidingWindowEntry approximates a sliding window in O(1) space & time without []time.Time allocations.
type slidingWindowEntry struct {
	key         string
	windowStart time.Time
	window      time.Duration
	prevCount   int
	currCount   int
	expiresAt   time.Time
	elem        *list.Element
}

type cooldownEntry struct {
	key       string
	expiresAt time.Time
	elem      *list.Element
}

type quotaEntry struct {
	key       string
	count     int
	expiresAt time.Time
	elem      *list.Element
}

type memoryShard struct {
	mu        sync.Mutex
	rates     map[string]*slidingWindowEntry
	rateLRU   *list.List
	cooldowns map[string]*cooldownEntry
	coolLRU   *list.List
	quotas    map[string]*quotaEntry
	quotaLRU  *list.List
}

type shardedMemoryStore struct {
	shards [numMemoryShards]memoryShard
}

func newShardedMemoryStore() *shardedMemoryStore {
	s := &shardedMemoryStore{}
	for i := range s.shards {
		s.shards[i] = memoryShard{
			rates:     make(map[string]*slidingWindowEntry),
			rateLRU:   list.New(),
			cooldowns: make(map[string]*cooldownEntry),
			coolLRU:   list.New(),
			quotas:    make(map[string]*quotaEntry),
			quotaLRU:  list.New(),
		}
	}
	return s
}

func (s *shardedMemoryStore) shardFor(key string) *memoryShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &s.shards[h.Sum32()%numMemoryShards]
}

// allowSliding checks and increments a sliding-window counter if under limit.
func (s *shardedMemoryStore) allowSliding(compositeKey string, limit int, window time.Duration, now time.Time) (bool, time.Duration) {
	if compositeKey == "" || limit <= 0 || window <= 0 {
		return true, 0
	}
	sh := s.shardFor(compositeKey)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	entry := sh.getOrAdvanceRateLocked(compositeKey, window, now)
	effective := sh.effectiveCount(entry, window, now)
	if effective >= limit {
		retryAfter := window - now.Sub(entry.windowStart)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		if retryAfter > window {
			retryAfter = window
		}
		return false, retryAfter
	}

	if entry == nil {
		sh.evictRatesIfNeededLocked(now)
		entry = &slidingWindowEntry{
			key:         compositeKey,
			windowStart: now,
			window:      window,
			prevCount:   0,
			currCount:   1,
			expiresAt:   now.Add(2 * window),
		}
		entry.elem = sh.rateLRU.PushFront(entry)
		sh.rates[compositeKey] = entry
		return true, 0
	}

	entry.currCount++
	entry.expiresAt = now.Add(2 * window)
	sh.rateLRU.MoveToFront(entry.elem)
	return true, 0
}

// incrementFailure records a failure unconditionally (even above threshold) and returns the new effective count.
func (s *shardedMemoryStore) incrementFailure(compositeKey string, window time.Duration, now time.Time) int {
	if compositeKey == "" || window <= 0 {
		return 0
	}
	sh := s.shardFor(compositeKey)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	entry := sh.getOrAdvanceRateLocked(compositeKey, window, now)
	if entry == nil {
		sh.evictRatesIfNeededLocked(now)
		entry = &slidingWindowEntry{
			key:         compositeKey,
			windowStart: now,
			window:      window,
			prevCount:   0,
			currCount:   1,
			expiresAt:   now.Add(2 * window),
		}
		entry.elem = sh.rateLRU.PushFront(entry)
		sh.rates[compositeKey] = entry
		return 1
	}
	entry.currCount++
	entry.expiresAt = now.Add(2 * window)
	sh.rateLRU.MoveToFront(entry.elem)
	return sh.effectiveCount(entry, window, now)
}

func (s *shardedMemoryStore) countFailures(compositeKey string, window time.Duration, now time.Time) int {
	if compositeKey == "" || window <= 0 {
		return 0
	}
	sh := s.shardFor(compositeKey)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	entry := sh.getOrAdvanceRateLocked(compositeKey, window, now)
	return sh.effectiveCount(entry, window, now)
}

func (s *shardedMemoryStore) deleteRateKey(compositeKey string) {
	if compositeKey == "" {
		return
	}
	sh := s.shardFor(compositeKey)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if entry, ok := sh.rates[compositeKey]; ok {
		sh.rateLRU.Remove(entry.elem)
		delete(sh.rates, compositeKey)
	}
}

func (sh *memoryShard) getOrAdvanceRateLocked(key string, window time.Duration, now time.Time) *slidingWindowEntry {
	entry, ok := sh.rates[key]
	if !ok {
		return nil
	}
	if !now.Before(entry.expiresAt) {
		sh.rateLRU.Remove(entry.elem)
		delete(sh.rates, key)
		return nil
	}
	if entry.window != window {
		entry.window = window
	}
	elapsed := now.Sub(entry.windowStart)
	if elapsed >= 2*window {
		entry.prevCount = 0
		entry.currCount = 0
		entry.windowStart = now
	} else if elapsed >= window {
		entry.prevCount = entry.currCount
		entry.currCount = 0
		entry.windowStart = entry.windowStart.Add(window)
	}
	return entry
}

func (sh *memoryShard) effectiveCount(entry *slidingWindowEntry, window time.Duration, now time.Time) int {
	if entry == nil || window <= 0 {
		return 0
	}
	elapsed := now.Sub(entry.windowStart)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= window {
		return entry.currCount
	}
	weight := float64(window-elapsed) / float64(window)
	weightedPrev := int(float64(entry.prevCount) * weight)
	return entry.currCount + weightedPrev
}

func (sh *memoryShard) evictRatesIfNeededLocked(now time.Time) {
	// First sweep expired items from the tail of LRU.
	for i := 0; i < 8 && sh.rateLRU.Len() > 0; i++ {
		back := sh.rateLRU.Back()
		if back == nil {
			break
		}
		item := back.Value.(*slidingWindowEntry)
		if !now.Before(item.expiresAt) {
			sh.rateLRU.Remove(back)
			delete(sh.rates, item.key)
		} else {
			break
		}
	}
	for len(sh.rates) >= maxRateKeysPerShard && sh.rateLRU.Len() > 0 {
		back := sh.rateLRU.Back()
		item := back.Value.(*slidingWindowEntry)
		sh.rateLRU.Remove(back)
		delete(sh.rates, item.key)
	}
}

// reserveCooldown atomically checks if cooldown is active; if not, reserves it and returns (true, 0).
func (s *shardedMemoryStore) reserveCooldown(key string, ttl time.Duration, now time.Time) (bool, int) {
	if key == "" || ttl <= 0 {
		return true, 0
	}
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if existing, ok := sh.cooldowns[key]; ok {
		if existing.expiresAt.After(now) {
			rem := int(existing.expiresAt.Sub(now).Seconds())
			if rem < 1 {
				rem = 1
			}
			return false, rem
		}
		sh.coolLRU.Remove(existing.elem)
		delete(sh.cooldowns, key)
	}
	sh.evictCooldownsIfNeededLocked(now)
	entry := &cooldownEntry{
		key:       key,
		expiresAt: now.Add(ttl),
	}
	entry.elem = sh.coolLRU.PushFront(entry)
	sh.cooldowns[key] = entry
	return true, 0
}

func (s *shardedMemoryStore) markCooldown(key string, ttl time.Duration, now time.Time) {
	if key == "" || ttl <= 0 {
		return
	}
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if existing, ok := sh.cooldowns[key]; ok {
		existing.expiresAt = now.Add(ttl)
		sh.coolLRU.MoveToFront(existing.elem)
		return
	}
	sh.evictCooldownsIfNeededLocked(now)
	entry := &cooldownEntry{
		key:       key,
		expiresAt: now.Add(ttl),
	}
	entry.elem = sh.coolLRU.PushFront(entry)
	sh.cooldowns[key] = entry
}

func (s *shardedMemoryStore) remainingCooldownSeconds(key string, now time.Time) int {
	if key == "" {
		return 0
	}
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	existing, ok := sh.cooldowns[key]
	if !ok {
		return 0
	}
	if !existing.expiresAt.After(now) {
		sh.coolLRU.Remove(existing.elem)
		delete(sh.cooldowns, key)
		return 0
	}
	rem := int(existing.expiresAt.Sub(now).Seconds())
	if rem < 1 {
		rem = 1
	}
	return rem
}

func (s *shardedMemoryStore) clearCooldown(key string) {
	if key == "" {
		return
	}
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if existing, ok := sh.cooldowns[key]; ok {
		sh.coolLRU.Remove(existing.elem)
		delete(sh.cooldowns, key)
	}
}

func (sh *memoryShard) evictCooldownsIfNeededLocked(now time.Time) {
	for i := 0; i < 8 && sh.coolLRU.Len() > 0; i++ {
		back := sh.coolLRU.Back()
		item := back.Value.(*cooldownEntry)
		if !item.expiresAt.After(now) {
			sh.coolLRU.Remove(back)
			delete(sh.cooldowns, item.key)
		} else {
			break
		}
	}
	for len(sh.cooldowns) >= maxCooldownKeysPerShard && sh.coolLRU.Len() > 0 {
		back := sh.coolLRU.Back()
		item := back.Value.(*cooldownEntry)
		sh.coolLRU.Remove(back)
		delete(sh.cooldowns, item.key)
	}
}

func (s *shardedMemoryStore) incrementQuota(key string, limit int, ttl time.Duration, now time.Time) bool {
	if key == "" || limit <= 0 || ttl <= 0 {
		return true
	}
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if existing, ok := sh.quotas[key]; ok {
		if existing.expiresAt.After(now) {
			if existing.count >= limit {
				return false
			}
			existing.count++
			sh.quotaLRU.MoveToFront(existing.elem)
			return true
		}
		sh.quotaLRU.Remove(existing.elem)
		delete(sh.quotas, key)
	}
	for len(sh.quotas) >= maxQuotaKeysPerShard && sh.quotaLRU.Len() > 0 {
		back := sh.quotaLRU.Back()
		item := back.Value.(*quotaEntry)
		sh.quotaLRU.Remove(back)
		delete(sh.quotas, item.key)
	}
	entry := &quotaEntry{
		key:       key,
		count:     1,
		expiresAt: now.Add(ttl),
	}
	entry.elem = sh.quotaLRU.PushFront(entry)
	sh.quotas[key] = entry
	return true
}
