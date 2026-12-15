package runtimekv

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"mysso/backend/internal/config"
)

var validRedisKeyPrefixPattern = regexp.MustCompile(`^[a-zA-Z0-9_:-]{1,32}$`)

type activeRedisState struct {
	cfg       config.RedisConfig
	keyPrefix string
	client    *redis.Client
	cancelSub context.CancelFunc
}

type Manager struct {
	nodeID      string
	mem         *shardedMemoryStore
	redisState  atomic.Pointer[activeRedisState]
	reconfigMu  sync.Mutex
	subMu       sync.RWMutex
	invalSubs   map[string][]func(key string)
	userEvtSubs []func(userID, action string, payload []byte)
}

var (
	defaultManagerOnce sync.Once
	defaultManagerInst *Manager
)

func Default() *Manager {
	defaultManagerOnce.Do(func() {
		defaultManagerInst = NewManager()
	})
	return defaultManagerInst
}

func NewManager() *Manager {
	return &Manager{
		nodeID:    uuid.NewString(),
		mem:       newShardedMemoryStore(),
		invalSubs: make(map[string][]func(key string)),
	}
}

func SanitizeKeyPrefix(raw string) string {
	trimmed := strings.Trim(strings.TrimSpace(raw), ":")
	if trimmed == "" || !validRedisKeyPrefixPattern.MatchString(trimmed) {
		return "mysso"
	}
	return trimmed
}

// ValidateRedisAddr strictly validates host:port format and blocks control chars, URLs, paths, or invalid ports.
func ValidateRedisAddr(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("redis address is required (expected host:port)")
	}
	if strings.ContainsAny(trimmed, "\r\n\x00 \t/?#@\\") || strings.Contains(trimmed, "://") {
		return "", fmt.Errorf("redis address must be in host:port format without scheme or path")
	}
	host, portStr, err := net.SplitHostPort(trimmed)
	if err != nil {
		return "", fmt.Errorf("redis address must be a valid host:port")
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return "", fmt.Errorf("redis host is required")
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || port < 1 || port > 65535 {
		return "", fmt.Errorf("redis port must be between 1 and 65535")
	}
	if cfgErr := validateRedisDBIndex(0); cfgErr != nil {
		return "", cfgErr
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

func validateRedisDBIndex(dbIdx int) error {
	if dbIdx < 0 || dbIdx > 15 {
		return fmt.Errorf("redis db index must be between 0 and 15")
	}
	return nil
}

func buildRedisOptions(cfg config.RedisConfig) (*redis.Options, string, error) {
	addr, err := ValidateRedisAddr(cfg.Addr)
	if err != nil {
		return nil, "", err
	}
	if err := validateRedisDBIndex(cfg.DB); err != nil {
		return nil, "", err
	}
	if strings.ContainsAny(cfg.Username+cfg.Password, "\r\n\x00") {
		return nil, "", fmt.Errorf("invalid control character in redis credentials")
	}
	host, _, _ := net.SplitHostPort(addr)
	opts := &redis.Options{
		Addr:            addr,
		Username:        strings.TrimSpace(cfg.Username),
		Password:        cfg.Password,
		DB:              cfg.DB,
		DialTimeout:     3 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		PoolSize:        32,
		MinIdleConns:    4,
		ConnMaxIdleTime: 2 * time.Minute,
		MaxRetries:      1,
	}
	if cfg.TLSEnabled {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
	}
	return opts, SanitizeKeyPrefix(cfg.KeyPrefix), nil
}

// sanitizeRedisError avoids echoing raw upstream socket bytes (preventing cross-protocol SSRF reflection).
func sanitizeRedisError(err error) error {
	if err == nil {
		return nil
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("redis connection timed out")
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "wrongpass") || strings.Contains(msg, "noauth") || strings.Contains(msg, "invalid password") || strings.Contains(msg, "noperm"):
		return fmt.Errorf("redis authentication failed")
	case strings.Contains(msg, "connection refused"):
		return fmt.Errorf("redis connection refused")
	case strings.Contains(msg, "no such host"):
		return fmt.Errorf("redis host could not be resolved")
	case strings.Contains(msg, "tls") || strings.Contains(msg, "certificate"):
		return fmt.Errorf("redis TLS handshake failed")
	case strings.Contains(msg, "err invalid db index") || strings.Contains(msg, "db index is out of range"):
		return fmt.Errorf("redis db index is out of range")
	default:
		return fmt.Errorf("redis connection or protocol check failed")
	}
}

// TestConnection verifies a candidate Redis configuration without mutating active state and never leaks raw responses.
func TestConnection(ctx context.Context, cfg config.RedisConfig) (time.Duration, error) {
	opts, _, err := buildRedisOptions(cfg)
	if err != nil {
		return 0, err
	}
	opts.PoolSize = 2
	opts.MinIdleConns = 0
	client := redis.NewClient(opts)
	defer func() { _ = client.Close() }()

	pingCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	start := time.Now()
	pong, err := client.Ping(pingCtx).Result()
	if err != nil {
		return 0, sanitizeRedisError(err)
	}
	if !strings.EqualFold(strings.TrimSpace(pong), "PONG") {
		return 0, fmt.Errorf("unexpected redis ping response")
	}
	return time.Since(start), nil
}

// Reconfigure atomically applies a new Redis configuration (or disables Redis and falls back to sharded memory).
func (m *Manager) Reconfigure(cfg config.RedisConfig) error {
	m.reconfigMu.Lock()
	defer m.reconfigMu.Unlock()

	if !cfg.Enabled || strings.TrimSpace(cfg.Addr) == "" {
		old := m.redisState.Swap(nil)
		m.retireState(old)
		return nil
	}

	opts, prefix, err := buildRedisOptions(cfg)
	if err != nil {
		return err
	}
	client := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	pong, pingErr := client.Ping(pingCtx).Result()
	cancel()
	if pingErr != nil || !strings.EqualFold(strings.TrimSpace(pong), "PONG") {
		_ = client.Close()
		if pingErr != nil {
			return sanitizeRedisError(pingErr)
		}
		return fmt.Errorf("unexpected redis ping response")
	}

	subCtx, subCancel := context.WithCancel(context.Background())
	next := &activeRedisState{
		cfg:       cfg,
		keyPrefix: prefix,
		client:    client,
		cancelSub: subCancel,
	}
	old := m.redisState.Swap(next)
	go m.runPubSubLoop(subCtx, client, prefix)
	m.retireState(old)
	return nil
}

func (m *Manager) retireState(old *activeRedisState) {
	if old == nil {
		return
	}
	if old.cancelSub != nil {
		old.cancelSub()
	}
	if old.client != nil {
		go func(c *redis.Client) {
			time.Sleep(2 * time.Second)
			_ = c.Close()
		}(old.client)
	}
}

func (m *Manager) IsRedisActive() bool {
	return m.redisState.Load() != nil
}

func (m *Manager) Close() {
	m.reconfigMu.Lock()
	defer m.reconfigMu.Unlock()
	old := m.redisState.Swap(nil)
	if old != nil {
		if old.cancelSub != nil {
			old.cancelSub()
		}
		if old.client != nil {
			_ = old.client.Close()
		}
	}
}
