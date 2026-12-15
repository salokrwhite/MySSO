package runtimekv

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var luaFixedWindowAllow = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
local limit = tonumber(ARGV[1])
if current > limit then
    local pttl = redis.call("PTTL", KEYS[1])
    if pttl < 1000 then
        pttl = tonumber(ARGV[2])
    end
    return {0, pttl}
end
return {1, 0}
`)

var luaIncrementFailure = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return current
`)

var luaIncrementFailuresMulti = redis.NewScript(`
local ttl = ARGV[1]
local res = {}
for i = 1, #KEYS do
    local current = redis.call("INCR", KEYS[i])
    if current == 1 then
        redis.call("PEXPIRE", KEYS[i], ttl)
    end
    res[i] = current
end
return res
`)

var luaReserveCooldown = redis.NewScript(`
local ok = redis.call("SET", KEYS[1], "1", "PX", ARGV[1], "NX")
if ok then
    return {1, 0}
end
local pttl = redis.call("PTTL", KEYS[1])
if pttl < 1000 then
    pttl = 1000
end
return {0, pttl}
`)

var luaIncrementQuota = redis.NewScript(`
local current = tonumber(redis.call("GET", KEYS[1]) or "0")
local limit = tonumber(ARGV[1])
if current >= limit then
    return 0
end
local nextVal = redis.call("INCR", KEYS[1])
if nextVal == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
if nextVal > limit then
    return 0
end
return 1
`)

func (m *Manager) AllowRateLimit(bucket, key string, limit int, window time.Duration) (bool, time.Duration) {
	bucket = strings.TrimSpace(bucket)
	key = strings.TrimSpace(key)
	if key == "" || limit <= 0 || window <= 0 {
		return true, 0
	}
	composite := bucket + ":" + key
	if st := m.usableRedisState(); st != nil {
		// L1 protection: if this single node alone already recorded >= limit hits in the sliding window,
		// reject locally in O(1) without hitting Redis under DDoS, and keep local fallback warm!
		localAllowed, localRetry := m.mem.allowSliding(composite, limit, window, time.Now())
		if !localAllowed {
			return false, localRetry
		}
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:rl:%s", st.keyPrefix, composite)
		res, err := luaFixedWindowAllow.Run(ctx, st.client, []string{rKey}, limit, window.Milliseconds()).Int64Slice()
		cancel()
		st.recordRedisResult(err)
		if err == nil && len(res) == 2 {
			if res[0] == 1 {
				return true, 0
			}
			retry := time.Duration(res[1]) * time.Millisecond
			if retry < time.Second {
				retry = time.Second
			}
			return false, retry
		}
		return localAllowed, localRetry
	}
	return m.mem.allowSliding(composite, limit, window, time.Now())
}

func (m *Manager) RecordFailure(key string, window time.Duration) int {
	counts := m.RecordFailuresMulti([]string{key}, window)
	if len(counts) == 0 {
		return 0
	}
	return counts[0]
}

// RecordFailuresMulti atomically increments multiple failure keys in 1 Redis Lua RTT (cutting 3 RTTs to 1).
func (m *Manager) RecordFailuresMulti(keys []string, window time.Duration) []int {
	out := make([]int, len(keys))
	if len(keys) == 0 || window <= 0 {
		return out
	}
	now := time.Now()
	validIdx := make([]int, 0, len(keys))
	rKeys := make([]string, 0, len(keys))
	st := m.usableRedisState()

	for i, raw := range keys {
		k := strings.TrimSpace(raw)
		if k == "" {
			continue
		}
		out[i] = m.mem.incrementFailure("fail:"+k, window, now)
		if st != nil {
			validIdx = append(validIdx, i)
			rKeys = append(rKeys, fmt.Sprintf("%s:af:%s", st.keyPrefix, k))
		}
	}
	if st != nil && len(rKeys) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		vals, err := luaIncrementFailuresMulti.Run(ctx, st.client, rKeys, window.Milliseconds()).Int64Slice()
		cancel()
		st.recordRedisResult(err)
		if err == nil && len(vals) == len(validIdx) {
			for j, idx := range validIdx {
				out[idx] = int(vals[j])
			}
		}
	}
	return out
}

func (m *Manager) CountFailures(key string, window time.Duration) int {
	counts := m.CountFailuresMulti([]string{key}, window)
	if len(counts) == 0 {
		return 0
	}
	return counts[0]
}

// CountFailuresMulti reads multiple failure keys in 1 Redis MGET RTT (cutting 3 RTTs to 1).
func (m *Manager) CountFailuresMulti(keys []string, window time.Duration) []int {
	out := make([]int, len(keys))
	if len(keys) == 0 || window <= 0 {
		return out
	}
	st := m.usableRedisState()
	if st != nil {
		validIdx := make([]int, 0, len(keys))
		rKeys := make([]string, 0, len(keys))
		for i, raw := range keys {
			k := strings.TrimSpace(raw)
			if k == "" {
				continue
			}
			validIdx = append(validIdx, i)
			rKeys = append(rKeys, fmt.Sprintf("%s:af:%s", st.keyPrefix, k))
		}
		if len(rKeys) > 0 {
			ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
			vals, err := st.client.MGet(ctx, rKeys...).Result()
			cancel()
			st.recordRedisResult(err)
			if err == nil && len(vals) == len(validIdx) {
				for j, idx := range validIdx {
					switch v := vals[j].(type) {
					case string:
						if parsed, pErr := strconv.Atoi(v); pErr == nil {
							out[idx] = parsed
						}
					case int64:
						out[idx] = int(v)
					}
				}
				return out
			}
		}
	}
	now := time.Now()
	for i, raw := range keys {
		k := strings.TrimSpace(raw)
		if k != "" {
			out[i] = m.mem.countFailures("fail:"+k, window, now)
		}
	}
	return out
}

func (m *Manager) ResetFailures(keys ...string) {
	validKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		m.mem.deleteRateKey("fail:" + k)
		validKeys = append(validKeys, k)
	}
	if len(validKeys) == 0 {
		return
	}
	if st := m.usableRedisState(); st != nil {
		rKeys := make([]string, 0, len(validKeys))
		for _, k := range validKeys {
			rKeys = append(rKeys, fmt.Sprintf("%s:af:%s", st.keyPrefix, k))
		}
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		err := st.client.Del(ctx, rKeys...).Err()
		cancel()
		st.recordRedisResult(err)
	}
}

// ReserveCooldown atomically acquires a send cooldown before dispatching SMTP/SMS so concurrent requests cannot race past cooldown.
func (m *Manager) ReserveCooldown(key string, cooldownSeconds int) (bool, int) {
	key = strings.TrimSpace(key)
	if key == "" || cooldownSeconds <= 0 {
		return true, 0
	}
	ttl := time.Duration(cooldownSeconds) * time.Second
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:cd:%s", st.keyPrefix, key)
		res, err := luaReserveCooldown.Run(ctx, st.client, []string{rKey}, ttl.Milliseconds()).Int64Slice()
		cancel()
		st.recordRedisResult(err)
		if err == nil && len(res) == 2 {
			if res[0] == 1 {
				m.mem.markCooldown(key, ttl, time.Now())
				return true, 0
			}
			rem := int((res[1] + 999) / 1000)
			if rem < 1 {
				rem = 1
			}
			return false, rem
		}
	}
	return m.mem.reserveCooldown(key, ttl, time.Now())
}

func (m *Manager) MarkCooldown(key string, cooldownSeconds int) {
	key = strings.TrimSpace(key)
	if key == "" || cooldownSeconds <= 0 {
		return
	}
	ttl := time.Duration(cooldownSeconds) * time.Second
	m.mem.markCooldown(key, ttl, time.Now())
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:cd:%s", st.keyPrefix, key)
		err := st.client.Set(ctx, rKey, "1", ttl).Err()
		cancel()
		st.recordRedisResult(err)
	}
}

func (m *Manager) ClearCooldown(key string) {
	key = strings.TrimSpace(key)
	if key == "" {
		return
	}
	m.mem.clearCooldown(key)
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:cd:%s", st.keyPrefix, key)
		err := st.client.Del(ctx, rKey).Err()
		cancel()
		st.recordRedisResult(err)
	}
}

func (m *Manager) RemainingCooldownSeconds(key string) int {
	key = strings.TrimSpace(key)
	if key == "" {
		return 0
	}
	if st := m.usableRedisState(); st != nil {
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:cd:%s", st.keyPrefix, key)
		pttl, err := st.client.PTTL(ctx, rKey).Result()
		cancel()
		st.recordRedisResult(err)
		if err == nil {
			if pttl <= 0 {
				return 0
			}
			rem := int((pttl.Milliseconds() + 999) / 1000)
			if rem < 1 {
				rem = 1
			}
			return rem
		}
	}
	return m.mem.remainingCooldownSeconds(key, time.Now())
}

func (m *Manager) AllowDailyQuota(key string, limit int, ttl time.Duration) (bool, bool) {
	key = strings.TrimSpace(key)
	if key == "" || limit <= 0 || ttl <= 0 {
		return true, false
	}
	if st := m.usableRedisState(); st != nil {
		localAllowed := m.mem.incrementQuota(key, limit, ttl, time.Now())
		if !localAllowed {
			return false, true
		}
		ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
		rKey := fmt.Sprintf("%s:dq:%s", st.keyPrefix, key)
		allowed, err := luaIncrementQuota.Run(ctx, st.client, []string{rKey}, limit, ttl.Milliseconds()).Int()
		cancel()
		st.recordRedisResult(err)
		if err == nil {
			return allowed == 1, true
		}
		return localAllowed, false
	}
	return m.mem.incrementQuota(key, limit, ttl, time.Now()), false
}
