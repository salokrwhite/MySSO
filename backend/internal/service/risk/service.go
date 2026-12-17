package risk

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store"
)

const (
	ipBlacklistCacheTTL = 30 * time.Second
	riskConfigCacheTTL  = 10 * time.Second
)

type cachedRiskConfig struct {
	cfg       Config
	expiresAt int64
}

type cachedCIDREntry struct {
	network *net.IPNet
	entry   domain.IPBlacklistEntry
}

type ipBlacklistSnapshot struct {
	loadedAt time.Time
	exact    map[string]domain.IPBlacklistEntry
	cidrs    []cachedCIDREntry
}

type Service struct {
	deps           *deps.Deps
	blacklistMu    sync.RWMutex
	blacklistCache *ipBlacklistSnapshot
	blacklistSF    runtimekv.SingleFlight[*ipBlacklistSnapshot]
	configCache    atomic.Pointer[cachedRiskConfig]
}

func New(dependencies *deps.Deps) *Service {
	svc := &Service{deps: dependencies}
	runtimekv.Default().SubscribeInvalidation("system_settings", func(_ string) {
		svc.configCache.Store(nil)
	})
	runtimekv.Default().SubscribeInvalidation("risk_config", func(_ string) {
		svc.configCache.Store(nil)
	})
	runtimekv.Default().SubscribeInvalidation("risk_ip_blacklist", func(_ string) {
		svc.invalidateIPBlacklistCache()
	})
	return svc
}

func (s *Service) AssessLogin(params LoginParams) (Assessment, error) {
	now := params.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	cfg := s.Config()
	if !cfg.Enabled {
		return Assessment{Score: 0, Level: LevelLow, Action: ActionAllow}, nil
	}
	if cfg.EnableIPBlacklist {
		if entry, ok, err := s.IsIPBlacklisted(params.IP, now); err != nil {
			return Assessment{}, err
		} else if ok {
			return Assessment{
				Score:   100,
				Level:   LevelCritical,
				Action:  ActionBlock,
				Message: "IP address is blocked",
				Signals: []domain.RiskSignal{{Category: "ip", Name: "ip_blacklisted", Weight: 100, Detail: entry.Reason}},
			}, nil
		}
	}
	isTrustedIP := trustedIP(params.IP, cfg.TrustedIPs)

	score := 0
	signals := make([]domain.RiskSignal, 0, len(params.Client.Signals)+4)
	location := s.lookupIPLocation(params.IP)
	deviceProfile := domain.DeviceProfile{}
	hasDeviceProfile := false
	fingerprint := strings.TrimSpace(params.Client.Fingerprint)
	if cfg.EnableDeviceCheck && fingerprint != "" && validFingerprint(fingerprint) {
		profile, err := s.deps.Store.GetDeviceProfile(params.UserID, fingerprint)
		if err != nil && err != store.ErrNotFound {
			return Assessment{}, err
		}
		if err == nil {
			deviceProfile = profile
			hasDeviceProfile = true
		}
	}
	mitigationActive := false
	trustedDeviceActive := false
	unverifiedClientFingerprint := strings.HasPrefix(fingerprint, "unverified:") ||
		(!strings.EqualFold(normalizeClientType(params.Client.ClientType), "web") && strings.TrimSpace(params.DeviceKeyID) == "")
	if cfg.EnableRiskMitigation {
		if !unverifiedClientFingerprint && hasDeviceProfile && deviceProfile.TrustedUntil != nil && deviceProfile.TrustedUntil.After(now) {
			trustedDeviceActive = true
			mitigationActive = true
			signals = append(signals, domain.RiskSignal{Category: "trust", Name: "trusted_device", Detail: deviceProfile.TrustedUntil.Format(time.RFC3339)})
		}
		if !unverifiedClientFingerprint && hasDeviceProfile && deviceProfile.MitigatedUntil != nil && deviceProfile.MitigatedUntil.After(now) {
			mitigationActive = true
			signals = append(signals, domain.RiskSignal{Category: "trust", Name: "risk_mitigated_device", Detail: deviceProfile.MitigatedUntil.Format(time.RFC3339)})
		}
		if until, err := s.deps.Store.GetUserRiskFalsePositiveUntil(params.UserID, now); err != nil {
			return Assessment{}, err
		} else if until != nil {
			mitigationActive = true
			signals = append(signals, domain.RiskSignal{Category: "trust", Name: "false_positive_marked", Detail: until.Format(time.RFC3339)})
		}
	}
	if isTrustedIP {
		signals = append(signals, domain.RiskSignal{Category: "ip", Name: "trusted_ip", Detail: params.IP})
	}
	for _, signal := range params.Client.Signals {
		weight := clientSignalWeight(signal)
		if weight <= 0 {
			continue
		}
		score += weight
		signals = append(signals, domain.RiskSignal{Category: "client", Name: signal, Weight: weight})
	}

	if cfg.EnableDeviceCheck {
		if fingerprint == "" {
			score += 15
			signals = append(signals, domain.RiskSignal{Category: "device", Name: "missing_device_fingerprint", Weight: 15})
		} else if !validFingerprint(fingerprint) {
			score += 15
			signals = append(signals, domain.RiskSignal{Category: "device", Name: "invalid_device_fingerprint", Weight: 15})
		} else {
			if !hasDeviceProfile {
				weight := discountedWeight(10, cfg.NewDeviceDiscount, mitigationActive)
				score += weight
				signals = append(signals, domain.RiskSignal{Category: "device", Name: "new_device", Weight: 10})
			}
			deviceCount, err := s.deps.Store.CountUserDevicesSince(params.UserID, now.Add(-24*time.Hour))
			if err != nil {
				return Assessment{}, err
			}
			if deviceCount >= 3 {
				score += 15
				signals = append(signals, domain.RiskSignal{Category: "device", Name: "frequent_device_switch", Weight: 15})
			}
		}
	}

	var recentLogins []domain.LoginHistory
	if (cfg.EnableGeoCheck || cfg.EnableBehaviorCheck) && strings.TrimSpace(params.UserID) != "" {
		if history, err := s.deps.Store.ListRecentSuccessfulLogins(params.UserID, now.AddDate(0, 0, -30), 50); err == nil {
			recentLogins = history
		}
	}

	if cfg.EnableGeoCheck {
		if location.Country != "" || location.Region != "" || location.City != "" || location.CountryCode != "" {
			signals = append(signals, domain.RiskSignal{Category: "geo", Name: "ip_location", Detail: formatLocation(location)})
		}
		if matched := matchHighRiskLocation(location, cfg.HighRiskCountries); matched != "" && !isTrustedIP {
			weight := discountedWeight(30, cfg.HighRiskGeoDiscount, mitigationActive)
			score += weight
			signals = append(signals, domain.RiskSignal{Category: "geo", Name: "high_risk_location", Weight: weight, Detail: matched})
		}
		if matchedISP := matchDatacenterISP(location.ISP); matchedISP != "" && !isTrustedIP {
			weight := discountedWeight(18, cfg.HighRiskGeoDiscount, mitigationActive)
			score += weight
			signals = append(signals, domain.RiskSignal{Category: "geo", Name: "datacenter_ip", Weight: weight, Detail: location.ISP})
		}
		var last domain.LoginHistory
		hasLast := false
		if len(recentLogins) > 0 {
			last = recentLogins[0]
			hasLast = true
		} else if history, err := s.deps.Store.GetLastLoginHistory(params.UserID); err == nil {
			last = history
			hasLast = true
		} else if err != store.ErrNotFound {
			return Assessment{}, err
		}
		if hasLast && last.IPAddress != "" && last.IPAddress != params.IP && now.Sub(last.CreatedAt) < 2*time.Hour && !isTrustedIP {
			if isCountryChanged(last, location) {
				weight := discountedWeight(25, cfg.IPChangeDiscount, mitigationActive)
				score += weight
				signals = append(signals, domain.RiskSignal{Category: "geo", Name: "impossible_travel", Weight: weight, Detail: formatHistoryLocation(last) + " -> " + formatLocation(location)})
			} else if isRegionOrCityChanged(last, location) {
				weight := discountedWeight(12, cfg.IPChangeDiscount, mitigationActive)
				score += weight
				signals = append(signals, domain.RiskSignal{Category: "geo", Name: "ip_changed_quickly", Weight: weight, Detail: last.IPAddress + " -> " + params.IP})
			} else if !hasGeoDetail(last) && !hasLocationDetail(location) {
				weight := discountedWeight(6, cfg.IPChangeDiscount, mitigationActive)
				score += weight
				signals = append(signals, domain.RiskSignal{Category: "geo", Name: "ip_changed_quickly", Weight: weight, Detail: last.IPAddress + " -> " + params.IP})
			}
		}
		if !isTrustedIP && isUnfamiliarLocation(recentLogins, location) {
			weight := discountedWeight(10, cfg.IPChangeDiscount, mitigationActive)
			score += weight
			signals = append(signals, domain.RiskSignal{Category: "geo", Name: "unfamiliar_location", Weight: weight, Detail: formatLocation(location)})
		}
	}

	if cfg.EnableBehaviorCheck {
		if isUnusualLoginHour(recentLogins, now) {
			score += 5
			signals = append(signals, domain.RiskSignal{Category: "behavior", Name: "unusual_time", Weight: 5})
		}
	}

	if mitigationActive {
		score -= cfg.MitigationScoreDiscount
		signals = append(signals, domain.RiskSignal{Category: "trust", Name: "risk_mitigation_discount", Weight: -cfg.MitigationScoreDiscount})
	}
	if trustedDeviceActive {
		score -= cfg.TrustedDeviceScoreDiscount
		signals = append(signals, domain.RiskSignal{Category: "trust", Name: "trusted_device_discount", Weight: -cfg.TrustedDeviceScoreDiscount})
	}
	score = clamp(score, 0, 100)
	effectiveCfg := applyThresholdJitter(cfg)
	level := levelForScore(score, effectiveCfg)
	action := actionForLevel(score, level, effectiveCfg)
	return Assessment{Score: score, Level: level, Action: action, Message: messageForAction(action), Signals: signals, IPLocation: location}, nil
}

func (s *Service) EnforceSecurityOperation(user domain.User, ip, deviceID, operation string) error {
	if s == nil || user.Role == domain.RoleAdmin {
		return nil
	}
	assessment, err := s.AssessSecurityOperation(user, ip, deviceID, operation)
	if err != nil {
		return err
	}
	if assessment.Action != ActionAllow {
		s.RecordLogin(user.ID, ip, "", ClientInfo{ClientType: "web", Fingerprint: strings.TrimSpace(deviceID), Signals: []string{operation}}, assessment, false)
		return fmt.Errorf("access_denied")
	}
	return nil
}

func (s *Service) AssessSecurityOperation(user domain.User, ip, deviceID, operation string) (Assessment, error) {
	if user.Role == domain.RoleAdmin {
		return Assessment{Score: 0, Level: LevelLow, Action: ActionAllow}, nil
	}
	return s.AssessLogin(LoginParams{
		UserID: user.ID,
		IP:     ip,
		Client: ClientInfo{
			Fingerprint: strings.TrimSpace(deviceID),
			ClientType:  "web",
			Signals:     []string{strings.TrimSpace(operation)},
		},
	})
}

func (s *Service) RecordLogin(userID, ip, deviceKeyID string, client ClientInfo, assessment Assessment, success bool) {
	if s == nil || s.deps == nil || s.deps.Store == nil {
		return
	}
	now := time.Now().UTC()
	eventType := "login"
	if !success {
		eventType = "login_failed"
	}
	ev := domain.RiskEvent{
		ID:                uuid.NewString(),
		UserID:            userID,
		EventType:         eventType,
		RiskScore:         assessment.Score,
		RiskLevel:         assessment.Level,
		ActionTaken:       assessment.Action,
		IPAddress:         strings.TrimSpace(ip),
		IPCountry:         assessment.IPLocation.Country,
		IPRegion:          assessment.IPLocation.Region,
		IPCity:            assessment.IPLocation.City,
		DeviceFingerprint: strings.TrimSpace(client.Fingerprint),
		DeviceKeyID:       strings.TrimSpace(deviceKeyID),
		ClientType:        normalizeClientType(client.ClientType),
		UserAgent:         strings.TrimSpace(client.UserAgent),
		Signals:           assessment.Signals,
		CreatedAt:         now,
	}
	hist := domain.LoginHistory{
		ID:                uuid.NewString(),
		UserID:            userID,
		IPAddress:         strings.TrimSpace(ip),
		IPCountry:         assessment.IPLocation.Country,
		IPRegion:          assessment.IPLocation.Region,
		IPCity:            assessment.IPLocation.City,
		DeviceFingerprint: strings.TrimSpace(client.Fingerprint),
		DeviceKeyID:       strings.TrimSpace(deviceKeyID),
		ClientType:        normalizeClientType(client.ClientType),
		RiskScore:         assessment.Score,
		RiskLevel:         assessment.Level,
		Success:           success,
		CreatedAt:         now,
	}
	var devPtr *domain.DeviceProfile
	if success && strings.TrimSpace(client.Fingerprint) != "" {
		dp := domain.DeviceProfile{
			ID:                uuid.NewString(),
			UserID:            userID,
			DeviceFingerprint: strings.TrimSpace(client.Fingerprint),
			DeviceKeyID:       strings.TrimSpace(deviceKeyID),
			ClientType:        normalizeClientType(client.ClientType),
			FirstIP:           strings.TrimSpace(ip),
			LastIP:            strings.TrimSpace(ip),
			FirstSeenAt:       now,
			LastSeenAt:        now,
			LastRiskScore:     assessment.Score,
			LastRiskLevel:     assessment.Level,
		}
		devPtr = &dp
	}
	s.deps.EnqueueAsyncTelemetry(func() {
		_ = s.deps.Store.InsertRiskEvent(ev)
		_ = s.deps.Store.InsertLoginHistory(hist)
		if devPtr != nil {
			_ = s.deps.Store.UpsertDeviceProfile(*devPtr)
		}
	})
}

func (s *Service) RecordFailedAttemptForUser(userID, identifier, ip, deviceID, kind, reason string) {
	if s == nil || s.deps == nil || s.deps.Store == nil {
		return
	}
	hash := authutil.HashValue(identifier)
	location := s.lookupIPLocation(ip)
	ev := domain.RiskEvent{
		ID:             uuid.NewString(),
		UserID:         strings.TrimSpace(userID),
		EventType:      "login_failed",
		IdentifierHash: hash,
		FailureReason:  strings.TrimSpace(reason),
		RiskScore:      0,
		RiskLevel:      LevelLow,
		ActionTaken:    "logged",
		IPAddress:      strings.TrimSpace(ip),
		IPCountry:      location.Country,
		IPRegion:       location.Region,
		IPCity:         location.City,
		ClientType:     "unknown",
		Signals: []domain.RiskSignal{
			{Category: "auth", Name: strings.TrimSpace(kind), Detail: hash},
			{Category: "auth", Name: "failure_reason", Detail: strings.TrimSpace(reason)},
			{Category: "auth", Name: "device_hash", Detail: authutil.HashValue(deviceID)},
		},
		CreatedAt: time.Now().UTC(),
	}
	s.deps.EnqueueAsyncTelemetry(func() {
		_ = s.deps.Store.InsertRiskEvent(ev)
	})
}

func (s *Service) CheckAttempt(identifier, ip string) error {
	cfg := s.Config()
	if !cfg.Enabled {
		return nil
	}
	now := time.Now().UTC()
	if cfg.EnableIPBlacklist {
		if entry, ok, err := s.IsIPBlacklisted(ip, now); err != nil {
			return err
		} else if ok {
			return fmt.Errorf("ip blocked: %s", entry.Reason)
		}
	}
	maxFailed := cfg.MaxFailedLogins
	if maxFailed <= 0 {
		maxFailed = 5
	}
	lockoutMinutes := cfg.LockoutMinutes
	if lockoutMinutes <= 0 {
		lockoutMinutes = 15
	}
	window := time.Duration(lockoutMinutes) * time.Minute
	identifierHash := authutil.HashValue(identifier)
	trimmedIP := strings.TrimSpace(ip)

	keys := make([]string, 0, 2)
	identIdx := -1
	ipIdx := -1
	if identifierHash != "" {
		identIdx = len(keys)
		keys = append(keys, "ident:"+identifierHash)
	}
	if trimmedIP != "" {
		ipIdx = len(keys)
		keys = append(keys, "ip:"+trimmedIP)
	}
	if len(keys) == 0 {
		return nil
	}
	counts := runtimekv.Default().CountFailuresMulti(keys, window)
	if identIdx >= 0 && identIdx < len(counts) && counts[identIdx] >= maxFailed {
		return fmt.Errorf("too many failed attempts, please try again later")
	}
	if ipIdx >= 0 && ipIdx < len(counts) {
		ipMaxFailed := maxFailed * 3
		if ipMaxFailed < 15 {
			ipMaxFailed = 15
		}
		if counts[ipIdx] >= ipMaxFailed {
			return fmt.Errorf("too many failed attempts, please try again later")
		}
	}
	return nil
}

func (s *Service) Config() Config {
	nowNano := time.Now().UTC().UnixNano()
	if cached := s.configCache.Load(); cached != nil && nowNano < cached.expiresAt {
		return cached.cfg
	}
	values, err := s.deps.Store.GetSettings(
		"risk_control_enabled",
		"risk_medium_threshold",
		"risk_high_threshold",
		"risk_critical_threshold",
		"risk_auto_block_threshold",
		"risk_max_failed_logins",
		"risk_lockout_minutes",
		"risk_enable_geo_check",
		"risk_enable_device_check",
		"risk_enable_behavior_check",
		"risk_enable_ip_blacklist",
		"risk_enable_mitigation",
		"risk_allow_block_step_up",
		"risk_trusted_device_days",
		"risk_mitigation_hours",
		"risk_high_risk_countries",
		"risk_trusted_ips",
	)
	if err != nil {
		values = map[string]string{}
	}
	cfg := Config{
		Enabled:                    parseBool(values["risk_control_enabled"], false),
		MediumThreshold:            parseInt(values["risk_medium_threshold"], 30),
		HighThreshold:              parseInt(values["risk_high_threshold"], 60),
		CriticalThreshold:          parseInt(values["risk_critical_threshold"], 80),
		AutoBlockThreshold:         parseInt(values["risk_auto_block_threshold"], 90),
		MaxFailedLogins:            parseInt(values["risk_max_failed_logins"], 5),
		LockoutMinutes:             parseInt(values["risk_lockout_minutes"], 15),
		ScoreWindowDays:            30,
		FailedLoginScoreWeight:     5,
		FailedLoginScoreCap:        30,
		EnableGeoCheck:             parseBool(values["risk_enable_geo_check"], true),
		EnableDeviceCheck:          parseBool(values["risk_enable_device_check"], true),
		EnableBehaviorCheck:        parseBool(values["risk_enable_behavior_check"], true),
		EnableIPBlacklist:          parseBool(values["risk_enable_ip_blacklist"], true),
		EnableRiskMitigation:       parseBool(values["risk_enable_mitigation"], true),
		AllowBlockStepUp:           parseBool(values["risk_allow_block_step_up"], true),
		TrustedDeviceDays:          parseInt(values["risk_trusted_device_days"], 30),
		MitigationHours:            parseInt(values["risk_mitigation_hours"], 72),
		TrustedDeviceScoreDiscount: 20,
		MitigationScoreDiscount:    15,
		HighRiskGeoDiscount:        20,
		NewDeviceDiscount:          10,
		IPChangeDiscount:           8,
		HighRiskCountries:          parseJSONList(values["risk_high_risk_countries"]),
		TrustedIPs:                 parseJSONList(values["risk_trusted_ips"]),
	}
	s.configCache.Store(&cachedRiskConfig{
		cfg:       cfg,
		expiresAt: nowNano + int64(riskConfigCacheTTL),
	})
	return cfg
}

func (s *Service) FailureBackoffDelay(identifier, ip string) time.Duration {
	cfg := s.Config()
	if !cfg.Enabled {
		return 0
	}
	count := authutil.DefaultAttemptLimiter.MaxFailureCount(identifier, ip)
	switch {
	case count <= 1:
		return 0
	case count == 2:
		return 50 * time.Millisecond
	case count == 3:
		return 120 * time.Millisecond
	default:
		return 250 * time.Millisecond
	}
}

func (s *Service) Stats() (map[string]any, error) {
	levels, err := s.deps.Store.CountRiskEventsByLevel(time.Now().UTC().Add(-24 * time.Hour))
	if err != nil {
		return nil, err
	}
	total24h := 0
	for _, count := range levels {
		total24h += count
	}
	blacklist, err := s.deps.Store.ListIPBlacklist()
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"levels_24h":         levels,
		"total_24h":          total24h,
		"ip_blacklist_count": len(blacklist),
		"config":             s.Config(),
	}, nil
}

func (s *Service) ListRiskEvents(page, pageSize int, userID, eventType, level string) ([]domain.RiskEvent, int, error) {
	return s.deps.Store.ListRiskEvents(page, pageSize, userID, eventType, level)
}

func (s *Service) ListRiskAccountSummaries(page, pageSize int, userID, level string) ([]domain.RiskAccountSummary, int, error) {
	cfg := s.Config()
	return s.deps.Store.ListRiskAccountSummaries(
		page,
		pageSize,
		userID,
		level,
		cfg.MediumThreshold,
		cfg.HighThreshold,
		cfg.CriticalThreshold,
		cfg.ScoreWindowDays,
		cfg.FailedLoginScoreWeight,
		cfg.FailedLoginScoreCap,
	)
}

func (s *Service) RecordRefreshTokenReuse(userID, clientID, ip, userAgent string) {
	if s == nil || s.deps == nil || s.deps.Store == nil {
		return
	}
	now := time.Now().UTC()
	location := s.lookupIPLocation(ip)
	ev := domain.RiskEvent{
		ID:          uuid.NewString(),
		UserID:      strings.TrimSpace(userID),
		EventType:   "refresh_token_reuse",
		RiskScore:   90,
		RiskLevel:   LevelCritical,
		ActionTaken: ActionBlock,
		IPAddress:   strings.TrimSpace(ip),
		IPCountry:   location.Country,
		IPRegion:    location.Region,
		IPCity:      location.City,
		ClientType:  "oauth",
		UserAgent:   strings.TrimSpace(userAgent),
		Signals: []domain.RiskSignal{
			{Category: "oauth", Name: "refresh_token_reuse", Weight: 90, Detail: strings.TrimSpace(clientID)},
		},
		CreatedAt: now,
	}
	s.deps.EnqueueAsyncTelemetry(func() {
		_ = s.deps.Store.InsertRiskEvent(ev)
	})
}

func (s *Service) DeleteRiskEvents(deleteAll bool, startAt, endAt *time.Time) (int64, error) {
	if deleteAll {
		return 0, fmt.Errorf("deleting all risk events is disabled; only logs older than 7 days can be cleaned")
	}
	if startAt == nil || endAt == nil {
		return 0, fmt.Errorf("start_at and end_at are required")
	}
	if endAt.Before(*startAt) {
		return 0, fmt.Errorf("end_at must be after start_at")
	}
	cutoff := time.Now().UTC().Add(-7 * 24 * time.Hour)
	if endAt.After(cutoff) {
		return 0, fmt.Errorf("only risk events older than 7 days can be deleted")
	}
	return s.deps.Store.DeleteRiskEvents(startAt, endAt)
}

func (s *Service) ListIPBlacklist() ([]domain.IPBlacklistEntry, error) {
	return s.deps.Store.ListIPBlacklist()
}

func (s *Service) TrustDeviceAfterVerification(userID, fingerprint, reason string) error {
	cfg := s.Config()
	if !cfg.Enabled || !cfg.EnableRiskMitigation {
		return nil
	}
	fingerprint = strings.TrimSpace(fingerprint)
	if !validFingerprint(fingerprint) {
		return nil
	}
	now := time.Now().UTC()
	var trustedUntil *time.Time
	if cfg.TrustedDeviceDays > 0 {
		t := now.Add(time.Duration(cfg.TrustedDeviceDays) * 24 * time.Hour)
		trustedUntil = &t
	}
	var mitigatedUntil *time.Time
	if cfg.MitigationHours > 0 {
		t := now.Add(time.Duration(cfg.MitigationHours) * time.Hour)
		mitigatedUntil = &t
	}
	if trustedUntil == nil && mitigatedUntil == nil {
		return nil
	}
	return s.deps.Store.TrustDevice(strings.TrimSpace(userID), fingerprint, strings.TrimSpace(reason), "system", trustedUntil, mitigatedUntil)
}

func (s *Service) ClearUserRiskProfile(userID string) (*time.Time, error) {
	if err := s.ValidateUserRiskTarget(userID); err != nil {
		return nil, err
	}
	userID = strings.TrimSpace(userID)
	if err := s.deps.Store.ClearUserRiskProfile(userID); err != nil {
		return nil, err
	}
	cfg := s.Config()
	if !cfg.Enabled || !cfg.EnableRiskMitigation {
		return nil, nil
	}
	hours := cfg.MitigationHours
	if hours <= 0 {
		return nil, nil
	}
	hours = clamp(hours, 1, 8760)
	mitigatedUntil := time.Now().UTC().Add(time.Duration(hours) * time.Hour)
	if err := s.deps.Store.SetUserRiskFalsePositive(userID, "admin_clear_profile", mitigatedUntil); err != nil {
		return nil, err
	}
	return &mitigatedUntil, nil
}

func (s *Service) MarkUserRiskFalsePositive(userID, note string, hours int) error {
	if err := s.ValidateUserRiskTarget(userID); err != nil {
		return err
	}
	if hours <= 0 {
		hours = s.Config().MitigationHours
	}
	if hours <= 0 {
		hours = 72
	}
	hours = clamp(hours, 1, 8760)
	return s.deps.Store.SetUserRiskFalsePositive(strings.TrimSpace(userID), strings.TrimSpace(note), time.Now().UTC().Add(time.Duration(hours)*time.Hour))
}

func (s *Service) ValidateUserRiskTarget(userID string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return fmt.Errorf("user_id is required")
	}
	if _, err := s.deps.Store.GetUser(userID); err != nil {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *Service) AddIPBlacklist(entry domain.IPBlacklistEntry) error {
	ip := strings.TrimSpace(entry.IPAddress)
	if !validIPOrCIDR(ip) {
		return fmt.Errorf("ip address must be a valid IP or CIDR")
	}
	entry.IPAddress = ip
	if err := s.deps.Store.AddIPBlacklist(entry); err != nil {
		return err
	}
	s.invalidateIPBlacklistCache()
	runtimekv.Default().PublishInvalidation("risk_ip_blacklist", "all")
	return nil
}

func (s *Service) RemoveIPBlacklist(ip string) error {
	if err := s.deps.Store.RemoveIPBlacklist(ip); err != nil {
		return err
	}
	s.invalidateIPBlacklistCache()
	runtimekv.Default().PublishInvalidation("risk_ip_blacklist", "all")
	return nil
}

func (s *Service) invalidateIPBlacklistCache() {
	s.blacklistMu.Lock()
	s.blacklistCache = nil
	s.blacklistMu.Unlock()
}

func (s *Service) getIPBlacklistSnapshot(now time.Time) (*ipBlacklistSnapshot, error) {
	s.blacklistMu.RLock()
	cached := s.blacklistCache
	s.blacklistMu.RUnlock()
	if cached != nil && now.Sub(cached.loadedAt) < ipBlacklistCacheTTL {
		return cached, nil
	}

	snap, err := s.blacklistSF.Do("ip_blacklist", func() (*ipBlacklistSnapshot, error) {
		loadTime := time.Now().UTC()
		s.blacklistMu.RLock()
		cur := s.blacklistCache
		s.blacklistMu.RUnlock()
		if cur != nil && loadTime.Sub(cur.loadedAt) < ipBlacklistCacheTTL {
			return cur, nil
		}
		items, err := s.deps.Store.ListIPBlacklist()
		if err != nil {
			return nil, err
		}
		snapshot := &ipBlacklistSnapshot{
			loadedAt: loadTime,
			exact:    make(map[string]domain.IPBlacklistEntry, len(items)),
			cidrs:    make([]cachedCIDREntry, 0),
		}
		for _, item := range items {
			if item.ExpiresAt != nil && !item.ExpiresAt.After(loadTime) {
				continue
			}
			raw := strings.TrimSpace(item.IPAddress)
			if strings.Contains(raw, "/") {
				if _, network, err := net.ParseCIDR(raw); err == nil && network != nil {
					snapshot.cidrs = append(snapshot.cidrs, cachedCIDREntry{network: network, entry: item})
				}
				continue
			}
			if parsed := net.ParseIP(raw); parsed != nil {
				snapshot.exact[parsed.String()] = item
			} else if raw != "" {
				snapshot.exact[raw] = item
			}
		}
		s.blacklistMu.Lock()
		s.blacklistCache = snapshot
		s.blacklistMu.Unlock()
		return snapshot, nil
	})
	return snap, err
}

func (s *Service) IsIPBlacklisted(ip string, now time.Time) (domain.IPBlacklistEntry, bool, error) {
	trimmed, parsed := normalizeIP(ip)
	if trimmed == "" {
		return domain.IPBlacklistEntry{}, false, nil
	}
	snapshot, err := s.getIPBlacklistSnapshot(now)
	if err != nil {
		return domain.IPBlacklistEntry{}, false, err
	}
	lookupKey := trimmed
	if parsed != nil {
		lookupKey = parsed.String()
	}
	if entry, ok := snapshot.exact[lookupKey]; ok {
		if entry.ExpiresAt == nil || entry.ExpiresAt.After(now) {
			return entry, true, nil
		}
	}
	if parsed == nil {
		return domain.IPBlacklistEntry{}, false, nil
	}
	for _, item := range snapshot.cidrs {
		if item.entry.ExpiresAt != nil && !item.entry.ExpiresAt.After(now) {
			continue
		}
		if item.network.Contains(parsed) {
			return item.entry, true, nil
		}
	}
	return domain.IPBlacklistEntry{}, false, nil
}

func (s *Service) lookupIPLocation(ip string) IPLocation {
	if s == nil || s.deps == nil || s.deps.GeoIP == nil {
		return IPLocation{}
	}
	loc, ok := s.deps.GeoIP.Lookup(ip)
	if !ok {
		return IPLocation{}
	}
	return IPLocation{
		Country:     strings.TrimSpace(loc.Country),
		Region:      strings.TrimSpace(loc.Region),
		City:        strings.TrimSpace(loc.City),
		ISP:         strings.TrimSpace(loc.ISP),
		CountryCode: strings.ToUpper(strings.TrimSpace(loc.CountryCode)),
	}
}

func matchHighRiskLocation(location IPLocation, rules []string) string {
	fields := []string{
		strings.ToUpper(location.CountryCode),
		location.Country,
		location.Region,
		location.City,
		formatLocation(location),
	}
	for _, rule := range rules {
		rawRule := strings.TrimSpace(rule)
		if rawRule == "" {
			continue
		}
		upperRule := strings.ToUpper(rawRule)
		for _, field := range fields {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			if strings.EqualFold(field, rawRule) || strings.Contains(strings.ToUpper(field), upperRule) {
				return rawRule
			}
		}
	}
	return ""
}

func formatLocation(location IPLocation) string {
	parts := make([]string, 0, 4)
	for _, part := range []string{location.Country, location.Region, location.City, location.ISP} {
		part = strings.TrimSpace(part)
		if part != "" {
			parts = append(parts, part)
		}
	}
	if location.CountryCode != "" {
		parts = append(parts, strings.ToUpper(location.CountryCode))
	}
	return strings.Join(parts, "|")
}

func IsKnownClientSignal(signal string) bool {
	return clientSignalWeight(signal) > 0
}

func clientSignalWeight(signal string) int {
	switch strings.TrimSpace(signal) {
	case "root_detected", "debugger_attached":
		return 25
	case "emulator_detected":
		return 20
	case "package_mismatch", "signature_mismatch":
		return 30
	case "unknown_installer", "native_lib_missing", "native_lib_unexpected_path":
		return 15
	case "vpn_active", "proxy_set", "selinux_permissive", "mock_location":
		return 10
	case "dev_mode_on", "usb_debug_on", "custom_rom":
		return 5
	default:
		return 0
	}
}

func levelForScore(score int, cfg Config) string {
	switch {
	case score >= cfg.CriticalThreshold:
		return LevelCritical
	case score >= cfg.HighThreshold:
		return LevelHigh
	case score >= cfg.MediumThreshold:
		return LevelMedium
	default:
		return LevelLow
	}
}

func actionForLevel(score int, level string, cfg Config) string {
	if score >= cfg.AutoBlockThreshold || level == LevelCritical {
		return ActionBlock
	}
	if level == LevelHigh {
		return ActionStepUp
	}
	if level == LevelMedium {
		return ActionCaptcha
	}
	return ActionAllow
}

func messageForAction(action string) string {
	switch action {
	case ActionBlock:
		return "Access denied due to account risk"
	case ActionStepUp:
		return "Additional verification is required"
	case ActionCaptcha:
		return "Additional verification is required"
	default:
		return ""
	}
}

func discountedWeight(weight, discount int, active bool) int {
	if !active || discount <= 0 {
		return weight
	}
	return clamp(weight-discount, 0, weight)
}

func validFingerprint(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 16 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == ':' {
			continue
		}
		return false
	}
	return true
}

func normalizeIP(raw string) (string, net.IP) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = strings.TrimSpace(host)
	}
	return trimmed, net.ParseIP(trimmed)
}

func validIPOrCIDR(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if net.ParseIP(value) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(value)
	return err == nil
}

func trustedIP(ip string, trusted []string) bool {
	_, parsed := normalizeIP(ip)
	if parsed == nil {
		return false
	}
	for _, item := range trusted {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, cidr, err := net.ParseCIDR(item); err == nil && cidr.Contains(parsed) {
			return true
		}
		if _, target := normalizeIP(item); target != nil && target.Equal(parsed) {
			return true
		}
	}
	return false
}

func parseBool(raw string, fallback bool) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func parseInt(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func parseJSONList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err == nil {
		out := make([]string, 0, len(items))
		for _, item := range items {
			if item = strings.TrimSpace(item); item != "" {
				out = append(out, item)
			}
		}
		return out
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' || r == ';' })
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func clamp(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func localHour(t time.Time) int {
	return t.In(time.FixedZone("UTC+8", 8*60*60)).Hour()
}

var datacenterISPKeywords = []string{
	"阿里云", "腾讯云", "华为云", "百度云", "金山云", "天翼云", "移动云", "联通云", "火山引擎", "青云", "ucloud",
	"amazon", "aws", "google", "microsoft", "azure", "cloudflare", "digitalocean", "linode", "akamai", "vultr",
	"ovh", "hetzner", "choopa", "leaseweb", "rackspace", "oracle", "ibm cloud", "alibaba", "tencent", "huawei",
	"数据中心", "机房", "idc", "datacenter", "data center", "hosting", "cloud", "vps", "proxy", "vpn", "tor",
}

func matchDatacenterISP(isp string) string {
	lower := strings.ToLower(strings.TrimSpace(isp))
	if lower == "" || lower == "0" || lower == "内网ip" {
		return ""
	}
	for _, keyword := range datacenterISPKeywords {
		if strings.Contains(lower, keyword) {
			return keyword
		}
	}
	return ""
}

func hasLocationDetail(loc IPLocation) bool {
	return strings.TrimSpace(loc.Country) != "" || strings.TrimSpace(loc.Region) != "" || strings.TrimSpace(loc.City) != ""
}

func hasGeoDetail(h domain.LoginHistory) bool {
	return strings.TrimSpace(h.IPCountry) != "" || strings.TrimSpace(h.IPRegion) != "" || strings.TrimSpace(h.IPCity) != ""
}

func isCountryChanged(last domain.LoginHistory, current IPLocation) bool {
	c1 := strings.TrimSpace(last.IPCountry)
	c2 := strings.TrimSpace(current.Country)
	return c1 != "" && c2 != "" && !strings.EqualFold(c1, c2)
}

func isRegionOrCityChanged(last domain.LoginHistory, current IPLocation) bool {
	r1, r2 := strings.TrimSpace(last.IPRegion), strings.TrimSpace(current.Region)
	if r1 != "" && r2 != "" && !strings.EqualFold(r1, r2) {
		return true
	}
	city1, city2 := strings.TrimSpace(last.IPCity), strings.TrimSpace(current.City)
	return city1 != "" && city2 != "" && !strings.EqualFold(city1, city2)
}

func formatHistoryLocation(h domain.LoginHistory) string {
	parts := make([]string, 0, 3)
	for _, p := range []string{h.IPCountry, h.IPRegion, h.IPCity} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "|")
}

func isUnfamiliarLocation(history []domain.LoginHistory, current IPLocation) bool {
	curCity := strings.TrimSpace(current.City)
	curRegion := strings.TrimSpace(current.Region)
	curCountry := strings.TrimSpace(current.Country)
	if curCity == "" && curRegion == "" && curCountry == "" {
		return false
	}
	knownWithGeo := 0
	for _, item := range history {
		if !hasGeoDetail(item) {
			continue
		}
		knownWithGeo++
		if curCity != "" && strings.EqualFold(strings.TrimSpace(item.IPCity), curCity) {
			return false
		}
		if curCity == "" && curRegion != "" && strings.EqualFold(strings.TrimSpace(item.IPRegion), curRegion) {
			return false
		}
	}
	return knownWithGeo >= 3
}

func isUnusualLoginHour(history []domain.LoginHistory, now time.Time) bool {
	hour := localHour(now)
	if len(history) < 5 {
		return hour >= 2 && hour < 5
	}
	if hour >= 6 {
		return false
	}
	for _, item := range history {
		h := localHour(item.CreatedAt)
		diff := hour - h
		if diff < 0 {
			diff = -diff
		}
		if diff <= 1 || diff >= 23 {
			return false
		}
	}
	return true
}

func applyThresholdJitter(cfg Config) Config {
	out := cfg
	const maxJitter = 3
	jitter := func(v int) int {
		if v <= maxJitter || v >= 100-maxJitter {
			return v
		}
		n, err := rand.Int(rand.Reader, big.NewInt(maxJitter*2+1))
		if err != nil {
			return v
		}
		return clamp(v+int(n.Int64())-maxJitter, 1, 99)
	}
	out.MediumThreshold = jitter(cfg.MediumThreshold)
	out.HighThreshold = jitter(cfg.HighThreshold)
	out.CriticalThreshold = jitter(cfg.CriticalThreshold)
	out.AutoBlockThreshold = jitter(cfg.AutoBlockThreshold)
	if out.HighThreshold <= out.MediumThreshold {
		out.HighThreshold = clamp(out.MediumThreshold+1, 1, 99)
	}
	if out.CriticalThreshold <= out.HighThreshold {
		out.CriticalThreshold = clamp(out.HighThreshold+1, 1, 99)
	}
	if out.AutoBlockThreshold < out.CriticalThreshold {
		out.AutoBlockThreshold = out.CriticalThreshold
	}
	return out
}
