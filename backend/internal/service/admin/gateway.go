package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/scopeutil"
)

const (
	settingGatewayDefaultDeny  = "gateway_default_deny"
	settingGatewaySharedSecret = "gateway_shared_secret"
	settingGatewayProxyMode    = "gateway_proxy_mode"
	gatewayCacheTTL            = 30 * time.Second
	minGatewaySharedSecretLen  = 16
	gatewaySecretHashPrefix    = "sha256:"

	GatewayProxyModeNginx        = "nginx"
	GatewayProxyModeTraefikCaddy = "traefik_caddy"
)

func hashGatewaySharedSecret(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return gatewaySecretHashPrefix + hex.EncodeToString(sum[:])
}

func generateGatewaySharedSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate gateway shared secret: %w", err)
	}
	return "gws_" + base64.RawURLEncoding.EncodeToString(buf), nil
}

var allowedGatewayMethods = map[string]struct{}{
	"ANY":     {},
	"GET":     {},
	"POST":    {},
	"PUT":     {},
	"PATCH":   {},
	"DELETE":  {},
	"HEAD":    {},
	"OPTIONS": {},
}

type GatewayConfig struct {
	DefaultDeny            bool   `json:"default_deny"`
	SharedSecretConfigured bool   `json:"shared_secret_configured"`
	ProxyMode              string `json:"proxy_mode"`
}

type GatewayDecision struct {
	Allowed    bool   `json:"allowed"`
	Matched    bool   `json:"matched"`
	PolicyID   string `json:"policy_id,omitempty"`
	PolicyName string `json:"policy_name,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

type compiledGatewayPolicy struct {
	policy        domain.GatewayPolicy
	method        string
	normLowerPath string
	kind          uint8 // 0=exact, 1=prefix (/*), 2=segment wildcard
	prefix        string
	segments      []string
	exactSegCount int
}

type gatewayCacheEntry struct {
	loadedAt         time.Time
	policies         []domain.GatewayPolicy
	compiledExact    map[string][]compiledGatewayPolicy
	compiledWildcard []compiledGatewayPolicy
	defaultDeny      bool
	sharedSecret     string
	proxyMode        string
	orgActive        bool
}

func compileGatewayPolicies(policies []domain.GatewayPolicy) (map[string][]compiledGatewayPolicy, []compiledGatewayPolicy) {
	exact := make(map[string][]compiledGatewayPolicy, len(policies))
	wildcard := make([]compiledGatewayPolicy, 0, len(policies))
	for _, policy := range policies {
		if !policy.Enabled {
			continue
		}
		pm := strings.ToUpper(strings.TrimSpace(policy.Method))
		if pm == "" {
			pm = "ANY"
		}
		norm := strings.ToLower(normalizeRequestPath(policy.Path))
		cp := compiledGatewayPolicy{
			policy:        policy,
			method:        pm,
			normLowerPath: norm,
		}
		if !strings.Contains(norm, "*") {
			cp.kind = 0
			exact[norm] = append(exact[norm], cp)
			continue
		}
		if strings.HasSuffix(norm, "/*") && !strings.Contains(strings.TrimSuffix(norm, "/*"), "*") {
			cp.kind = 1
			cp.prefix = strings.TrimSuffix(norm, "/*")
			wildcard = append(wildcard, cp)
			continue
		}
		cp.kind = 2
		cp.segments = strings.Split(strings.Trim(norm, "/"), "/")
		for _, seg := range cp.segments {
			if seg != "*" {
				cp.exactSegCount++
			}
		}
		wildcard = append(wildcard, cp)
	}
	return exact, wildcard
}

type gatewayRuntimeCache struct {
	mu      sync.RWMutex
	entries map[string]gatewayCacheEntry
	sf      runtimekv.SingleFlight[gatewayCacheEntry]
}

func NormalizeGatewayProxyMode(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	switch trimmed {
	case "", GatewayProxyModeNginx:
		return GatewayProxyModeNginx, nil
	case GatewayProxyModeTraefikCaddy:
		return GatewayProxyModeTraefikCaddy, nil
	default:
		return "", fmt.Errorf("unsupported gateway proxy_mode; must be nginx or traefik_caddy")
	}
}

func gatewaySettingKeys(orgID string) (defaultDenyKey string, secretKey string, proxyModeKey string) {
	trimmed := strings.TrimSpace(orgID)
	if trimmed == "" {
		return settingGatewayDefaultDeny, settingGatewaySharedSecret, settingGatewayProxyMode
	}
	return "org_gateway_default_deny:" + trimmed, "org_gateway_shared_secret:" + trimmed, "org_gateway_proxy_mode:" + trimmed
}

func (s *AdminService) InvalidateGatewayCache(orgIDs ...string) {
	s.gateway.mu.Lock()
	defer s.gateway.mu.Unlock()
	if s.gateway.entries == nil {
		return
	}
	if len(orgIDs) == 0 {
		s.gateway.entries = map[string]gatewayCacheEntry{}
		return
	}
	for _, orgID := range orgIDs {
		delete(s.gateway.entries, strings.TrimSpace(orgID))
	}
}

func (s *AdminService) loadGatewayEntry(orgID string) gatewayCacheEntry {
	key := strings.TrimSpace(orgID)
	now := time.Now()
	s.gateway.mu.RLock()
	if entry, ok := s.gateway.entries[key]; ok && !entry.loadedAt.IsZero() && now.Sub(entry.loadedAt) < gatewayCacheTTL {
		s.gateway.mu.RUnlock()
		return entry
	}
	s.gateway.mu.RUnlock()

	entry, _ := s.gateway.sf.Do(key, func() (gatewayCacheEntry, error) {
		loadTime := time.Now()
		s.gateway.mu.RLock()
		if cur, ok := s.gateway.entries[key]; ok && !cur.loadedAt.IsZero() && loadTime.Sub(cur.loadedAt) < gatewayCacheTTL {
			s.gateway.mu.RUnlock()
			return cur, nil
		}
		s.gateway.mu.RUnlock()

		orgActive := true
		if key != "" {
			orgItem, err := s.deps.Store.GetOrganization(key)
			orgActive = err == nil && orgItem.Status == domain.OrgStatusActive
		}
		policies := s.deps.Store.ListPoliciesByOrg(key)
		denyKey, secretKey, proxyModeKey := gatewaySettingKeys(key)
		settings, _ := s.deps.Store.GetSettings(denyKey, secretKey, proxyModeKey)
		rawDeny, denyExists := settings[denyKey]
		defaultDeny := true
		if denyExists && strings.TrimSpace(rawDeny) != "" {
			defaultDeny = strings.EqualFold(strings.TrimSpace(rawDeny), "true")
		}
		sharedSecret := strings.TrimSpace(settings[secretKey])
		proxyMode, err := NormalizeGatewayProxyMode(settings[proxyModeKey])
		if err != nil {
			proxyMode = GatewayProxyModeNginx
		}

		compiledExact, compiledWildcard := compileGatewayPolicies(policies)
		loaded := gatewayCacheEntry{
			loadedAt:         loadTime,
			policies:         policies,
			compiledExact:    compiledExact,
			compiledWildcard: compiledWildcard,
			defaultDeny:      defaultDeny,
			sharedSecret:     sharedSecret,
			proxyMode:        proxyMode,
			orgActive:        orgActive,
		}
		s.gateway.mu.Lock()
		if s.gateway.entries == nil {
			s.gateway.entries = map[string]gatewayCacheEntry{}
		}
		s.gateway.entries[key] = loaded
		s.gateway.mu.Unlock()
		return loaded, nil
	})
	return entry
}

func (s *AdminService) loadGatewaySnapshot(orgID string) ([]domain.GatewayPolicy, bool, string) {
	entry := s.loadGatewayEntry(orgID)
	return entry.policies, entry.defaultDeny, entry.sharedSecret
}

func (s *AdminService) IsGatewayOrgActive(orgID string) bool {
	if strings.TrimSpace(orgID) == "" {
		return true
	}
	return s.loadGatewayEntry(orgID).orgActive
}

func (s *AdminService) GetGatewayProxyModeForOrg(orgID string) string {
	return s.loadGatewayEntry(orgID).proxyMode
}

func ExtractForwardedTarget(proxyMode, xOrigMethod, xOrigURI, xFwdMethod, xFwdURI, fallbackMethod string) (string, string, error) {
	mode, err := NormalizeGatewayProxyMode(proxyMode)
	if err != nil {
		return "", "", err
	}
	if mode == GatewayProxyModeTraefikCaddy {
		uri := strings.TrimSpace(xFwdURI)
		if uri == "" {
			return "", "", fmt.Errorf("missing required X-Forwarded-Uri header for traefik_caddy proxy mode")
		}
		method := strings.TrimSpace(xFwdMethod)
		if method == "" {
			method = strings.TrimSpace(fallbackMethod)
		}
		return method, uri, nil
	}
	uri := strings.TrimSpace(xOrigURI)
	if uri == "" {
		return "", "", fmt.Errorf("missing required X-Original-URI header for nginx proxy mode")
	}
	method := strings.TrimSpace(xOrigMethod)
	if method == "" {
		method = strings.TrimSpace(fallbackMethod)
	}
	return method, uri, nil
}

func (s *AdminService) ListGatewayPoliciesByOrg(orgID string) []domain.GatewayPolicy {
	return s.deps.Store.ListPoliciesByOrg(strings.TrimSpace(orgID))
}

func (s *AdminService) GetGatewayConfig() GatewayConfig {
	return s.GetGatewayConfigForOrg("")
}

func (s *AdminService) GetGatewayConfigForOrg(orgID string) GatewayConfig {
	entry := s.loadGatewayEntry(orgID)
	return GatewayConfig{
		DefaultDeny:            entry.defaultDeny,
		SharedSecretConfigured: entry.sharedSecret != "",
		ProxyMode:              entry.proxyMode,
	}
}

func (s *AdminService) UpdateGatewayConfig(adminID string, defaultDeny bool, sharedSecret string) (GatewayConfig, error) {
	return s.UpdateGatewayConfigWithMode("", adminID, defaultDeny, "", sharedSecret)
}

func (s *AdminService) UpdateGatewayConfigForOrg(orgID, actorID string, defaultDeny bool, sharedSecret string) (GatewayConfig, error) {
	return s.UpdateGatewayConfigWithMode(orgID, actorID, defaultDeny, "", sharedSecret)
}

func (s *AdminService) UpdateGatewayConfigWithMode(orgID, actorID string, defaultDeny bool, proxyMode string, sharedSecret string) (GatewayConfig, error) {
	key := strings.TrimSpace(orgID)
	denyKey, secretKey, proxyModeKey := gatewaySettingKeys(key)
	existing := s.loadGatewayEntry(key)
	resolvedMode := existing.proxyMode
	if strings.TrimSpace(proxyMode) != "" {
		var modeErr error
		resolvedMode, modeErr = NormalizeGatewayProxyMode(proxyMode)
		if modeErr != nil {
			return GatewayConfig{}, modeErr
		}
	}
	if resolvedMode == "" {
		resolvedMode = GatewayProxyModeNginx
	}
	trimmedSecret := strings.TrimSpace(sharedSecret)
	if trimmedSecret != "" && len(trimmedSecret) < minGatewaySharedSecretLen {
		return GatewayConfig{}, fmt.Errorf("gateway shared secret must be at least %d characters", minGatewaySharedSecretLen)
	}
	if trimmedSecret == "" && existing.sharedSecret == "" {
		return GatewayConfig{}, fmt.Errorf("gateway shared secret is required (at least %d characters)", minGatewaySharedSecretLen)
	}
	updates := map[string]string{
		denyKey:      fmt.Sprintf("%t", defaultDeny),
		proxyModeKey: resolvedMode,
	}
	if trimmedSecret != "" {
		updates[secretKey] = hashGatewaySharedSecret(trimmedSecret)
	}
	if err := s.deps.Store.UpsertSettings(updates); err != nil {
		return GatewayConfig{}, err
	}
	s.InvalidateGatewayCache(key)
	runtimekv.Default().PublishInvalidation("gateway_cfg", key)
	if s.audit != nil {
		action := "admin.gateway_config.update"
		target := "gateway_config"
		if key != "" {
			action = "org.gateway_config.update"
			target = key
		}
		s.audit.Record(actorID, domain.RoleAdmin, action, target, map[string]any{
			"org_id":               key,
			"default_deny":         defaultDeny,
			"proxy_mode":           resolvedMode,
			"shared_secret_update": trimmedSecret != "",
		})
	}
	return s.GetGatewayConfigForOrg(key), nil
}

// RotateGatewaySecretForOrg generates a cryptographically secure shared secret,
// immediately overwrites (invalidates) any previous secret as a SHA-256 digest,
// purges local and cluster caches, and returns the plaintext secret once.
func (s *AdminService) RotateGatewaySecretForOrg(orgID, actorID string) (GatewayConfig, string, error) {
	key := strings.TrimSpace(orgID)
	rawSecret, err := generateGatewaySharedSecret()
	if err != nil {
		return GatewayConfig{}, "", err
	}
	_, secretKey, proxyModeKey := gatewaySettingKeys(key)
	existing := s.loadGatewayEntry(key)
	resolvedMode := existing.proxyMode
	if resolvedMode == "" {
		resolvedMode = GatewayProxyModeNginx
	}
	updates := map[string]string{
		secretKey:    hashGatewaySharedSecret(rawSecret),
		proxyModeKey: resolvedMode,
	}
	if err := s.deps.Store.UpsertSettings(updates); err != nil {
		return GatewayConfig{}, "", err
	}
	s.InvalidateGatewayCache(key)
	runtimekv.Default().PublishInvalidation("gateway_cfg", key)
	if s.audit != nil {
		action := "admin.gateway_config.rotate_secret"
		target := "gateway_config"
		if key != "" {
			action = "org.gateway_config.rotate_secret"
			target = key
		}
		s.audit.Record(actorID, domain.RoleAdmin, action, target, map[string]any{
			"org_id":     key,
			"proxy_mode": resolvedMode,
			"rotated":    true,
		})
	}
	return s.GetGatewayConfigForOrg(key), rawSecret, nil
}

func normalizeGatewayPolicy(input domain.GatewayPolicy) (domain.GatewayPolicy, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.GatewayPolicy{}, fmt.Errorf("policy name is required")
	}
	rawPath := strings.TrimSpace(input.Path)
	if rawPath == "" || !strings.HasPrefix(rawPath, "/") {
		return domain.GatewayPolicy{}, fmt.Errorf("policy path must start with /")
	}
	if hasMaliciousRawPath(rawPath) || strings.Contains(rawPath, "..") {
		return domain.GatewayPolicy{}, fmt.Errorf("policy path contains invalid traversal or encoded slash characters")
	}
	rawPath = normalizeRequestPath(rawPath)
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if method == "" {
		method = "ANY"
	}
	if _, ok := allowedGatewayMethods[method]; !ok {
		return domain.GatewayPolicy{}, fmt.Errorf("unsupported HTTP method")
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = uuid.NewString()
	}

	scopes := scopeutil.NormalizeScopeList(input.Scopes)
	claims := normalizeClaimRules(input.Claims)

	return domain.GatewayPolicy{
		ID:          id,
		OrgID:       strings.TrimSpace(input.OrgID),
		Name:        name,
		Path:        rawPath,
		Method:      method,
		Scopes:      scopes,
		Claims:      claims,
		Enabled:     input.Enabled,
		Description: strings.TrimSpace(input.Description),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

func normalizeClaimRules(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, raw := range items {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func (s *AdminService) UpsertGatewayPolicy(adminID string, input domain.GatewayPolicy) (domain.GatewayPolicy, error) {
	return s.UpsertGatewayPolicyForOrg("", adminID, input)
}

func (s *AdminService) UpsertGatewayPolicyForOrg(orgID, actorID string, input domain.GatewayPolicy) (domain.GatewayPolicy, error) {
	key := strings.TrimSpace(orgID)
	input.OrgID = key
	if existingID := strings.TrimSpace(input.ID); existingID != "" {
		if existing, err := s.deps.Store.GetPolicy(existingID); err == nil && existing.OrgID != key {
			return domain.GatewayPolicy{}, fmt.Errorf("policy does not belong to target scope")
		}
	}
	policy, err := normalizeGatewayPolicy(input)
	if err != nil {
		return domain.GatewayPolicy{}, err
	}
	if err := s.deps.Store.UpsertPolicy(policy); err != nil {
		return domain.GatewayPolicy{}, err
	}
	s.InvalidateGatewayCache(key)
	runtimekv.Default().PublishInvalidation("gateway_cfg", key)
	if s.audit != nil {
		action := "admin.gateway_policy.upsert"
		if key != "" {
			action = "org.gateway_policy.upsert"
		}
		s.audit.Record(actorID, domain.RoleAdmin, action, policy.ID, map[string]any{
			"org_id":  key,
			"name":    policy.Name,
			"method":  policy.Method,
			"path":    policy.Path,
			"scopes":  policy.Scopes,
			"claims":  policy.Claims,
			"enabled": policy.Enabled,
		})
	}
	return policy, nil
}

func (s *AdminService) DeleteGatewayPolicy(adminID, id string) error {
	return s.DeleteGatewayPolicyForOrg("", adminID, id)
}

func (s *AdminService) DeleteGatewayPolicyForOrg(orgID, actorID, id string) error {
	key := strings.TrimSpace(orgID)
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("policy id is required")
	}
	if err := s.deps.Store.DeletePolicyByOrg(key, trimmedID); err != nil {
		return err
	}
	s.InvalidateGatewayCache(key)
	runtimekv.Default().PublishInvalidation("gateway_cfg", key)
	if s.audit != nil {
		action := "admin.gateway_policy.delete"
		if key != "" {
			action = "org.gateway_policy.delete"
		}
		s.audit.Record(actorID, domain.RoleAdmin, action, trimmedID, map[string]any{"org_id": key})
	}
	return nil
}

func (s *AdminService) VerifyGatewaySecret(provided string) bool {
	return s.VerifyGatewaySecretForOrg("", provided)
}

func (s *AdminService) VerifyGatewaySecretForOrg(orgID, provided string) bool {
	ok, _ := s.VerifyGatewaySecretWithStatusForOrg(orgID, provided)
	return ok
}

func (s *AdminService) VerifyGatewaySecretWithStatus(provided string) (bool, bool) {
	return s.VerifyGatewaySecretWithStatusForOrg("", provided)
}

// VerifyGatewaySecretWithStatusForOrg returns (valid, secretConfigured).
// Fail-closed: when no shared secret is configured, returns (false, false).
// Compares SHA-256 digests in constant time to prevent secret length side-channel leaks.
func (s *AdminService) VerifyGatewaySecretWithStatusForOrg(orgID, provided string) (bool, bool) {
	_, _, expected := s.loadGatewaySnapshot(orgID)
	if expected == "" {
		return false, false
	}
	trimmed := strings.TrimSpace(provided)
	if trimmed == "" {
		return false, true
	}
	providedDigest := sha256.Sum256([]byte(trimmed))
	if strings.HasPrefix(expected, gatewaySecretHashPrefix) {
		expectedDigest, err := hex.DecodeString(strings.TrimPrefix(expected, gatewaySecretHashPrefix))
		if err != nil || len(expectedDigest) != sha256.Size {
			return false, true
		}
		return subtle.ConstantTimeCompare(providedDigest[:], expectedDigest) == 1, true
	}
	expectedDigest := sha256.Sum256([]byte(expected))
	if subtle.ConstantTimeCompare(providedDigest[:], expectedDigest[:]) == 1 {
		return true, true
	}
	return false, true
}

func (s *AdminService) IsTokenAuthorizedForOrg(orgID, userID, clientID string, claims map[string]any) bool {
	trimmedOrg := strings.TrimSpace(orgID)
	if trimmedOrg == "" {
		return true
	}
	orgItem, err := s.deps.Store.GetOrganization(trimmedOrg)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		return false
	}
	trimmedClient := strings.TrimSpace(clientID)
	if trimmedClient == "" {
		return false
	}
	app, err := s.deps.Store.FindAppByClientID(trimmedClient)
	if err != nil || app.OrgID != trimmedOrg || app.Status != domain.AppApproved {
		return false
	}
	if claims != nil {
		if rawTokenOrg, ok := claims["org_id"]; ok && rawTokenOrg != nil {
			if tokenOrg := strings.TrimSpace(fmt.Sprint(rawTokenOrg)); tokenOrg != "" && tokenOrg != trimmedOrg {
				return false
			}
		}
	}
	if trimmedUser := strings.TrimSpace(userID); trimmedUser != "" {
		member, mErr := s.deps.Store.GetOrgMember(trimmedOrg, trimmedUser)
		if mErr != nil || member.Status != domain.OrgMemberActive {
			return false
		}
	}
	return true
}

func extractRawPathBeforeQuery(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		if schemeIdx := strings.Index(trimmed, "://"); schemeIdx >= 0 {
			rest := trimmed[schemeIdx+3:]
			if slashIdx := strings.Index(rest, "/"); slashIdx >= 0 {
				trimmed = rest[slashIdx:]
			} else {
				return "/"
			}
		}
	}
	return trimmed
}

func hasMaliciousRawPath(rawPath string) bool {
	pathPart := extractRawPathBeforeQuery(rawPath)
	if strings.ContainsRune(pathPart, 0) || strings.Contains(pathPart, "\\") || strings.Contains(pathPart, ";") {
		return true
	}
	lower := strings.ToLower(pathPart)
	if strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") || strings.Contains(lower, "%00") || strings.Contains(lower, "%2e") || strings.Contains(lower, "%3b") {
		return true
	}
	unescaped, err := url.PathUnescape(pathPart)
	if err != nil {
		return true
	}
	if strings.ContainsRune(unescaped, 0) || strings.Contains(unescaped, "\\") || strings.Contains(unescaped, ";") || strings.Contains(unescaped, "%") {
		return true
	}
	return false
}

func normalizeRequestPath(rawPath string) string {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return "/"
	}
	pathPart := extractRawPathBeforeQuery(trimmed)
	if unescaped, err := url.PathUnescape(pathPart); err == nil && unescaped != "" {
		trimmed = unescaped
	} else if parsed, err := url.Parse(trimmed); err == nil && parsed.Path != "" {
		trimmed = parsed.Path
	} else {
		trimmed = pathPart
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	cleaned := path.Clean(trimmed)
	if cleaned == "." || cleaned == "" {
		return "/"
	}
	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}
	return cleaned
}

// matchPolicyPath returns (matched, specificityScore) using case-insensitive path matching.
// Higher score wins: exact match (10000+len) > prefix wildcard (1000+prefixLen) > segment wildcard (100+len).
func matchPolicyPath(pattern, reqPath string) (bool, int) {
	p := strings.ToLower(normalizeRequestPath(pattern))
	r := strings.ToLower(reqPath)
	if !strings.Contains(p, "*") {
		if p == r {
			return true, 10000 + len(p)
		}
		return false, 0
	}
	if strings.HasSuffix(p, "/*") && !strings.Contains(strings.TrimSuffix(p, "/*"), "*") {
		prefix := strings.TrimSuffix(p, "/*")
		if prefix == "" {
			return true, 1000
		}
		if r == prefix || strings.HasPrefix(r, prefix+"/") {
			return true, 1000 + len(prefix)
		}
		return false, 0
	}
	// Segment wildcard matching (e.g. /api/*/items)
	pSegs := strings.Split(strings.Trim(p, "/"), "/")
	rSegs := strings.Split(strings.Trim(r, "/"), "/")
	if len(pSegs) != len(rSegs) {
		return false, 0
	}
	exactSegs := 0
	for i := range pSegs {
		if pSegs[i] == "*" {
			continue
		}
		if pSegs[i] != rSegs[i] {
			return false, 0
		}
		exactSegs++
	}
	return true, 100 + exactSegs*10 + len(p)
}

func matchCompiledGatewayPolicy(entry gatewayCacheEntry, method, rawPath string) (*domain.GatewayPolicy, bool) {
	reqMethod := strings.ToUpper(strings.TrimSpace(method))
	if reqMethod == "" {
		reqMethod = "GET"
	}
	reqLowerPath := strings.ToLower(normalizeRequestPath(rawPath))

	var best *domain.GatewayPolicy
	bestScore := -1
	bestMethodExact := false

	consider := func(cp compiledGatewayPolicy, score int) {
		if cp.method != "ANY" && cp.method != reqMethod {
			return
		}
		methodExact := cp.method == reqMethod
		if best == nil || score > bestScore || (score == bestScore && methodExact && !bestMethodExact) {
			copied := cp.policy
			best = &copied
			bestScore = score
			bestMethodExact = methodExact
		}
	}

	if exactList := entry.compiledExact[reqLowerPath]; len(exactList) > 0 {
		exactScore := 10000 + len(reqLowerPath)
		for _, cp := range exactList {
			consider(cp, exactScore)
		}
		if best != nil {
			return best, true
		}
	}

	var reqSegs []string
	for _, cp := range entry.compiledWildcard {
		if cp.method != "ANY" && cp.method != reqMethod {
			continue
		}
		if cp.kind == 1 {
			if cp.prefix == "" {
				consider(cp, 1000)
			} else if reqLowerPath == cp.prefix || strings.HasPrefix(reqLowerPath, cp.prefix+"/") {
				consider(cp, 1000+len(cp.prefix))
			}
			continue
		}
		if reqSegs == nil {
			reqSegs = strings.Split(strings.Trim(reqLowerPath, "/"), "/")
		}
		if len(cp.segments) != len(reqSegs) {
			continue
		}
		matched := true
		for i := range cp.segments {
			if cp.segments[i] == "*" {
				continue
			}
			if cp.segments[i] != reqSegs[i] {
				matched = false
				break
			}
		}
		if matched {
			consider(cp, 100+cp.exactSegCount*10+len(cp.normLowerPath))
		}
	}
	return best, best != nil
}

func matchGatewayPolicyFromList(policies []domain.GatewayPolicy, method, rawPath string) (*domain.GatewayPolicy, bool) {
	reqMethod := strings.ToUpper(strings.TrimSpace(method))
	if reqMethod == "" {
		reqMethod = "GET"
	}
	reqPath := normalizeRequestPath(rawPath)

	var best *domain.GatewayPolicy
	bestScore := -1
	bestMethodExact := false

	for i := range policies {
		policy := policies[i]
		if !policy.Enabled {
			continue
		}
		policyMethod := strings.ToUpper(strings.TrimSpace(policy.Method))
		if policyMethod == "" {
			policyMethod = "ANY"
		}
		if policyMethod != "ANY" && policyMethod != reqMethod {
			continue
		}
		matched, score := matchPolicyPath(policy.Path, reqPath)
		if !matched {
			continue
		}
		methodExact := policyMethod == reqMethod
		if best == nil || score > bestScore || (score == bestScore && methodExact && !bestMethodExact) {
			copied := policy
			best = &copied
			bestScore = score
			bestMethodExact = methodExact
		}
	}
	return best, best != nil
}

func (s *AdminService) EvaluateGatewayRequest(method, rawPath string, claims map[string]any) GatewayDecision {
	return s.EvaluateGatewayRequestForOrg("", method, rawPath, claims)
}

func (s *AdminService) EvaluateGatewayRequestForOrg(orgID, method, rawPath string, claims map[string]any) GatewayDecision {
	if hasMaliciousRawPath(rawPath) {
		return GatewayDecision{
			Allowed: false,
			Matched: false,
			Reason:  "malformed request path",
		}
	}
	entry := s.loadGatewayEntry(orgID)
	policy, matched := matchCompiledGatewayPolicy(entry, method, rawPath)
	if !matched {
		if entry.defaultDeny {
			return GatewayDecision{
				Allowed: false,
				Matched: false,
				Reason:  "no matching gateway policy",
			}
		}
		return GatewayDecision{
			Allowed: true,
			Matched: false,
		}
	}

	tokenScopes := extractTokenScopeSet(claims)
	for _, reqScope := range policy.Scopes {
		if _, ok := tokenScopes[strings.ToLower(strings.TrimSpace(reqScope))]; !ok {
			return GatewayDecision{
				Allowed:    false,
				Matched:    true,
				PolicyID:   policy.ID,
				PolicyName: policy.Name,
				Reason:     fmt.Sprintf("missing required scope: %s", reqScope),
			}
		}
	}

	for _, rule := range policy.Claims {
		if !claimSatisfiesRule(claims, rule) {
			return GatewayDecision{
				Allowed:    false,
				Matched:    true,
				PolicyID:   policy.ID,
				PolicyName: policy.Name,
				Reason:     fmt.Sprintf("claim requirement not satisfied: %s", rule),
			}
		}
	}

	return GatewayDecision{
		Allowed:    true,
		Matched:    true,
		PolicyID:   policy.ID,
		PolicyName: policy.Name,
	}
}

func extractTokenScopeSet(claims map[string]any) map[string]struct{} {
	set := map[string]struct{}{}
	rawScope, _ := claims["scope"].(string)
	for _, item := range strings.Fields(rawScope) {
		set[strings.ToLower(strings.TrimSpace(item))] = struct{}{}
	}
	if arr, ok := claims["scopes"].([]string); ok {
		for _, item := range arr {
			set[strings.ToLower(strings.TrimSpace(item))] = struct{}{}
		}
	}
	if arr, ok := claims["scopes"].([]any); ok {
		for _, item := range arr {
			if s, ok := item.(string); ok {
				set[strings.ToLower(strings.TrimSpace(s))] = struct{}{}
			}
		}
	}
	return set
}

func claimSatisfiesRule(claims map[string]any, rule string) bool {
	trimmed := strings.TrimSpace(rule)
	if trimmed == "" {
		return true
	}
	if idx := strings.Index(trimmed, "="); idx > 0 {
		key := strings.TrimSpace(trimmed[:idx])
		expected := strings.TrimSpace(trimmed[idx+1:])
		val, ok := claims[key]
		if !ok || val == nil {
			return false
		}
		switch typed := val.(type) {
		case string:
			return strings.TrimSpace(typed) == expected
		case []string:
			for _, elem := range typed {
				if strings.TrimSpace(elem) == expected {
					return true
				}
			}
			return false
		case []any:
			for _, elem := range typed {
				if strings.TrimSpace(fmt.Sprint(elem)) == expected {
					return true
				}
			}
			return false
		default:
			return strings.TrimSpace(fmt.Sprint(typed)) == expected
		}
	}

	val, ok := claims[trimmed]
	if !ok || val == nil {
		return false
	}
	switch typed := val.(type) {
	case string:
		return strings.TrimSpace(typed) != ""
	case []string:
		return len(typed) > 0
	case []any:
		return len(typed) > 0
	default:
		return true
	}
}
