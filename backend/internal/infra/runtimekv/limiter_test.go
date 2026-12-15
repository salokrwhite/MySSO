package runtimekv

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestShardedLimiterWindowIsolationAndBoundedEviction(t *testing.T) {
	mgr := NewManager()

	// 1. A 10-minute bucket must not be wiped when a 1-minute bucket runs.
	for i := 0; i < 3; i++ {
		ok, _ := mgr.AllowRateLimit("upload_10m", "user_1", 3, 10*time.Minute)
		if !ok {
			t.Fatalf("expected upload attempt %d to pass", i+1)
		}
	}
	if ok, _ := mgr.AllowRateLimit("upload_10m", "user_1", 3, 10*time.Minute); ok {
		t.Fatalf("expected 4th upload attempt in 10m window to be rate limited")
	}

	// Flood 25,000 random keys into an unrelated bucket (simulating /oauth2/token random client_id attack).
	for i := 0; i < 25000; i++ {
		_, _ = mgr.AllowRateLimit("noisy_bucket", fmt.Sprintf("rand_%d", i), 10, time.Minute)
	}

	// Legitimate new user on auth_login must NOT suffer a global fail-closed 429!
	if ok, _ := mgr.AllowRateLimit("auth_login", "legit_ip_1.2.3.4", 10, time.Minute); !ok {
		t.Fatalf("expected legitimate login IP not to be globally blocked by noisy bucket saturation")
	}
}

func TestAtomicReserveCooldownPreventsConcurrentBypass(t *testing.T) {
	mgr := NewManager()
	var wg sync.WaitGroup
	var winners atomic.Int32

	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, _ := mgr.ReserveCooldown("email:alice@example.com:login", 60)
			if ok {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := winners.Load(); got != 1 {
		t.Fatalf("expected exactly 1 concurrent goroutine to win cooldown reservation, got %d", got)
	}
	if rem := mgr.RemainingCooldownSeconds("email:alice@example.com:login"); rem <= 0 {
		t.Fatalf("expected positive remaining cooldown seconds, got %d", rem)
	}
	mgr.ClearCooldown("email:alice@example.com:login")
	if rem := mgr.RemainingCooldownSeconds("email:alice@example.com:login"); rem != 0 {
		t.Fatalf("expected 0 remaining cooldown after ClearCooldown, got %d", rem)
	}
}

func TestValidateRedisAddrSecurity(t *testing.T) {
	valid := []string{"127.0.0.1:6379", "redis.internal:6380", "[::1]:6379"}
	for _, addr := range valid {
		if _, err := ValidateRedisAddr(addr); err != nil {
			t.Fatalf("expected %q to be valid, got error: %v", addr, err)
		}
	}

	invalid := []string{
		"",
		"http://169.254.169.254/latest/meta-data",
		"redis://127.0.0.1:6379/0",
		"127.0.0.1:6379/api",
		"127.0.0.1:0",
		"127.0.0.1:70000",
		"127.0.0.1:6379\r\nSLAVEOF evil 6379",
	}
	for _, addr := range invalid {
		if _, err := ValidateRedisAddr(addr); err == nil {
			t.Fatalf("expected %q to be rejected", addr)
		}
	}
}
