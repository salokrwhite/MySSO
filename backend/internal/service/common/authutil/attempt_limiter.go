package authutil

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultAttemptWindow        = 15 * time.Minute
	defaultMaxIdentifierFails   = 8
	defaultMaxIPFails           = 40
	defaultAttemptLimiterMaxKey = 20000
)

type AttemptLimiter struct {
	mu        sync.Mutex
	failures  map[string][]time.Time
	cooldowns map[string]time.Time
	lastGC    time.Time
}

func NewAttemptLimiter() *AttemptLimiter {
	return &AttemptLimiter{
		failures:  make(map[string][]time.Time),
		cooldowns: make(map[string]time.Time),
	}
}

var DefaultAttemptLimiter = NewAttemptLimiter()

func (l *AttemptLimiter) gcLocked(now time.Time) {
	cutoff := now.Add(-defaultAttemptWindow)
	for k, tsList := range l.failures {
		idx := 0
		for idx < len(tsList) && tsList[idx].Before(cutoff) {
			idx++
		}
		if idx >= len(tsList) {
			delete(l.failures, k)
		} else if idx > 0 {
			l.failures[k] = append([]time.Time{}, tsList[idx:]...)
		}
	}
	for k, until := range l.cooldowns {
		if !until.After(now) {
			delete(l.cooldowns, k)
		}
	}
	l.lastGC = now
}

func (l *AttemptLimiter) countRecentLocked(key string, cutoff time.Time) int {
	if key == "" {
		return 0
	}
	tsList := l.failures[key]
	if len(tsList) == 0 {
		return 0
	}
	idx := 0
	for idx < len(tsList) && tsList[idx].Before(cutoff) {
		idx++
	}
	if idx > 0 {
		if idx >= len(tsList) {
			delete(l.failures, key)
			return 0
		}
		tsList = append([]time.Time{}, tsList[idx:]...)
		l.failures[key] = tsList
	}
	return len(tsList)
}

func (l *AttemptLimiter) appendFailureLocked(key string, now time.Time) {
	if key == "" {
		return
	}
	if len(l.failures) >= defaultAttemptLimiterMaxKey && l.failures[key] == nil {
		l.gcLocked(now)
		if len(l.failures) >= defaultAttemptLimiterMaxKey {
			return
		}
	}
	l.failures[key] = append(l.failures[key], now)
}

func attemptKeys(identifier, ip string) (idKey, pairKey, ipKey string) {
	normID := strings.ToLower(strings.TrimSpace(identifier))
	normIP := strings.TrimSpace(ip)
	if normID != "" {
		h := HashValue(normID)
		idKey = "id:" + h
		if normIP != "" {
			pairKey = "pair:" + h + ":" + normIP
		}
	}
	if normIP != "" {
		ipKey = "ip:" + normIP
	}
	return idKey, pairKey, ipKey
}

func (l *AttemptLimiter) Check(identifier, ip string) error {
	now := time.Now().UTC()
	cutoff := now.Add(-defaultAttemptWindow)
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)

	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastGC) > defaultAttemptWindow {
		l.gcLocked(now)
	}
	if pairKey != "" && l.countRecentLocked(pairKey, cutoff) >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && l.countRecentLocked(idKey, cutoff) >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && l.countRecentLocked(ipKey, cutoff) >= defaultMaxIPFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	return nil
}

func (l *AttemptLimiter) RecordFailure(identifier, ip string) error {
	now := time.Now().UTC()
	cutoff := now.Add(-defaultAttemptWindow)
	idKey, pairKey, ipKey := attemptKeys(identifier, ip)

	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastGC) > defaultAttemptWindow {
		l.gcLocked(now)
	}
	l.appendFailureLocked(idKey, now)
	l.appendFailureLocked(pairKey, now)
	l.appendFailureLocked(ipKey, now)

	if pairKey != "" && l.countRecentLocked(pairKey, cutoff) >= defaultMaxIdentifierFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if idKey != "" && l.countRecentLocked(idKey, cutoff) >= defaultMaxIdentifierFails*2 {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipKey != "" && l.countRecentLocked(ipKey, cutoff) >= defaultMaxIPFails {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	return nil
}

func (l *AttemptLimiter) Reset(identifier, ip string) {
	idKey, pairKey, _ := attemptKeys(identifier, ip)
	l.mu.Lock()
	defer l.mu.Unlock()
	if pairKey != "" {
		delete(l.failures, pairKey)
	}
	if idKey != "" {
		delete(l.failures, idKey)
	}
}

func (l *AttemptLimiter) RemainingCooldownSeconds(channel, target, purpose string) int {
	key := strings.ToLower(strings.TrimSpace(channel)) + ":" + HashValue(strings.ToLower(strings.TrimSpace(target))) + ":" + strings.ToLower(strings.TrimSpace(purpose))
	now := time.Now().UTC()
	l.mu.Lock()
	defer l.mu.Unlock()
	until, ok := l.cooldowns[key]
	if !ok || !until.After(now) {
		delete(l.cooldowns, key)
		return 0
	}
	rem := int(until.Sub(now).Seconds())
	if rem < 1 {
		rem = 1
	}
	return rem
}

func (l *AttemptLimiter) MarkCooldown(channel, target, purpose string, cooldownSeconds int) {
	if cooldownSeconds <= 0 {
		return
	}
	key := strings.ToLower(strings.TrimSpace(channel)) + ":" + HashValue(strings.ToLower(strings.TrimSpace(target))) + ":" + strings.ToLower(strings.TrimSpace(purpose))
	now := time.Now().UTC()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.cooldowns) >= defaultAttemptLimiterMaxKey {
		l.gcLocked(now)
	}
	l.cooldowns[key] = now.Add(time.Duration(cooldownSeconds) * time.Second)
}
