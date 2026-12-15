package runtimekv

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"regexp"
	"runtime"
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

const (
	circuitFailThreshold = 5
	circuitFailWindow    = 2 * time.Second
	circuitOpenDuration  = 5 * time.Second
)

type activeRedisState struct {
	cfg            config.RedisConfig
	keyPrefix      string
	client         *redis.Client
	cancelSub      context.CancelFunc
	consecFails    atomic.Int32
	firstFailNano  atomic.Int64
	openUntilNano  atomic.Int64
}

func (st *activeRedisState) isCircuitOpen() bool {
	openUntil := st.openUntilNano.Load()
	return openUntil > 0 && time.Now().UnixNano() < openUntil
}

func (st *activeRedisState) recordRedisResult(err error) {
	if err == nil || errors.Is(err, redis.Nil) {
		if st.consecFails.Load() > 0 {
			st.consecFails.Store(0)
		}
		return
	}
	nowNano := time.Now().UnixNano()
	prevFirst := st.firstFailNano.Load()
	if prevFirst == 0 || nowNano-prevFirst > int64(circuitFailWindow) {
		st.firstFailNano.Store(nowNano)
		st.consecFails.Store(1)
		return
	}
	if st.consecFails.Add(1) >= circuitFailThreshold {
		st.openUntilNano.Store(nowNano + int64(circuitOpenDuration))
		st.consecFails.Store(0)
	}
}

type Manager struct {
	nodeID      string
	mem         *shardedMemoryStore
	eph         *shardedEphemeralStore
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
		eph:       newShardedEphemeralStore(),
		invalSubs: make(map[string][]func(key string)),
	}
}

func (m *Manager) usableRedisState() *activeRedisState {
	st := m.redisState.Load()
	if st == nil || st.isCircuitOpen() {
		return nil
	}
	return st
}

func SanitizeKeyPrefix(raw string) string {
	trimmed := strings.Trim(strings.TrimSpace(raw), ":")
	if trimmed == "" || !validRedisKeyPrefixPattern.MatchString(trimmed) {
		return "mysso"
	}
	return trimmed
}

func isForbiddenMetadataOrSpecialIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	// Alibaba Cloud metadata IP 100.100.100.200
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] == 100 && ip4[2] == 100 && ip4[3] == 200 {
		return true
	}
	return false
}

// ValidateRedisAddr strictly validates host:port format and blocks control chars, URLs, paths, cloud metadata IPs, or invalid ports.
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
	if parsedIP := net.ParseIP(host); parsedIP != nil && isForbiddenMetadataOrSpecialIP(parsedIP) {
		return "", fmt.Errorf("redis host IP is not permitted")
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || port < 1 || port > 65535 {
		return "", fmt.Errorf("redis port must be between 1 and 65535")
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

func validateRedisDBIndex(dbIdx int) error {
	if dbIdx < 0 || dbIdx > 15 {
		return fmt.Errorf("redis db index must be between 0 and 15")
	}
	return nil
}

func safeRedisDialer(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("no IP addresses resolved")
	}
	dialer := &net.Dialer{Timeout: 2 * time.Second}
	var lastErr error
	for _, ipAddr := range ips {
		if isForbiddenMetadataOrSpecialIP(ipAddr.IP) {
			return nil, fmt.Errorf("redis target resolved to forbidden address")
		}
		conn, dErr := dialer.DialContext(ctx, network, net.JoinHostPort(ipAddr.IP.String(), port))
		if dErr == nil {
			return conn, nil
		}
		lastErr = dErr
	}
	return nil, lastErr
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
	poolSize := runtime.GOMAXPROCS(0) * 16
	if poolSize < 64 {
		poolSize = 64
	}
	opts := &redis.Options{
		Addr:            addr,
		Username:        strings.TrimSpace(cfg.Username),
		Password:        cfg.Password,
		DB:              cfg.DB,
		Dialer:          safeRedisDialer,
		DialTimeout:     2 * time.Second,
		ReadTimeout:     300 * time.Millisecond,
		WriteTimeout:    300 * time.Millisecond,
		PoolSize:        poolSize,
		MinIdleConns:    8,
		ConnMaxIdleTime: 2 * time.Minute,
		MaxRetries:      0,
	}
	if cfg.TLSEnabled {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
		opts.Dialer = func(ctx context.Context, network, dialAddr string) (net.Conn, error) {
			rawConn, dErr := safeRedisDialer(ctx, network, dialAddr)
			if dErr != nil {
				return nil, dErr
			}
			tlsConn := tls.Client(rawConn, &tls.Config{
				MinVersion: tls.VersionTLS12,
				ServerName: host,
			})
			if hErr := tlsConn.HandshakeContext(ctx); hErr != nil {
				_ = rawConn.Close()
				return nil, hErr
			}
			return tlsConn, nil
		}
		// TLS is already wrapped by custom Dialer so DNS resolution is validated pre-connect.
		opts.TLSConfig = nil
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
	case strings.Contains(msg, "forbidden address"):
		return fmt.Errorf("redis host address is not permitted")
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
	opts.ReadTimeout = 3 * time.Second
	opts.WriteTimeout = 3 * time.Second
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

func redisConfigEqual(a, b config.RedisConfig) bool {
	return a.Enabled == b.Enabled &&
		strings.TrimSpace(a.Addr) == strings.TrimSpace(b.Addr) &&
		strings.TrimSpace(a.Username) == strings.TrimSpace(b.Username) &&
		a.Password == b.Password &&
		a.DB == b.DB &&
		a.TLSEnabled == b.TLSEnabled &&
		SanitizeKeyPrefix(a.KeyPrefix) == SanitizeKeyPrefix(b.KeyPrefix)
}

// Reconfigure atomically applies a new Redis configuration (or disables Redis and falls back to sharded memory).
// When switching from an existing active Redis instance, it publishes a system_settings invalidation on the retiring
// client first so sibling nodes subscribed to the previous Redis server/prefix are notified immediately.
func (m *Manager) Reconfigure(cfg config.RedisConfig) error {
	m.reconfigMu.Lock()
	defer m.reconfigMu.Unlock()

	current := m.redisState.Load()
	if !cfg.Enabled || strings.TrimSpace(cfg.Addr) == "" {
		if current == nil {
			return nil
		}
		m.publishInvalidationOnState(current, "system_settings", "all")
		old := m.redisState.Swap(nil)
		m.retireState(old)
		return nil
	}
	if current != nil && redisConfigEqual(current.cfg, cfg) {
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

	if current != nil {
		m.publishInvalidationOnState(current, "system_settings", "all")
	}

	subCtx, subCancel := context.WithCancel(context.Background())
	next := &activeRedisState{
		cfg:       cfg,
		keyPrefix: prefix,
		client:    client,
		cancelSub: subCancel,
	}
	old := m.redisState.Swap(next)
	go m.runInvalPubSubLoop(subCtx, client, prefix)
	go m.runUserPubSubLoop(subCtx, client, prefix)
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
