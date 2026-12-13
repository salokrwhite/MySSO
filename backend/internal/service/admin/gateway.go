package admin

import (
	"crypto/subtle"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/scopeutil"
)

const (
	settingGatewayDefaultDeny  = "gateway_default_deny"
	settingGatewaySharedSecret = "gateway_shared_secret"
	gatewayCacheTTL            = 30 * time.Second
)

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
	DefaultDeny            bool `json:"default_deny"`
	SharedSecretConfigured bool `json:"shared_secret_configured"`
}

type GatewayDecision struct {
	Allowed    bool   `json:"allowed"`
	Matched    bool   `json:"matched"`
	PolicyID   string `json:"policy_id,omitempty"`
	PolicyName string `json:"policy_name,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

type gatewayRuntimeCache struct {
	mu           sync.RWMutex
	loadedAt     time.Time
	policies     []domain.GatewayPolicy
	defaultDeny  bool
	sharedSecret string
}

func (s *AdminService) InvalidateGatewayCache() {
	s.gateway.mu.Lock()
	s.gateway.loadedAt = time.Time{}
	s.gateway.mu.Unlock()
}

func (s *AdminService) loadGatewaySnapshot() ([]domain.GatewayPolicy, bool, string) {
	now := time.Now()
	s.gateway.mu.RLock()
	if !s.gateway.loadedAt.IsZero() && now.Sub(s.gateway.loadedAt) < gatewayCacheTTL {
		policies := s.gateway.policies
		defaultDeny := s.gateway.defaultDeny
		sharedSecret := s.gateway.sharedSecret
		s.gateway.mu.RUnlock()
		return policies, defaultDeny, sharedSecret
	}
	s.gateway.mu.RUnlock()

	policies := s.deps.Store.ListPolicies()
	settings, _ := s.deps.Store.GetSettings(settingGatewayDefaultDeny, settingGatewaySharedSecret)
	defaultDeny := strings.EqualFold(strings.TrimSpace(settings[settingGatewayDefaultDeny]), "true")
	sharedSecret := strings.TrimSpace(settings[settingGatewaySharedSecret])

	s.gateway.mu.Lock()
	s.gateway.policies = policies
	s.gateway.defaultDeny = defaultDeny
	s.gateway.sharedSecret = sharedSecret
	s.gateway.loadedAt = now
	s.gateway.mu.Unlock()

	return policies, defaultDeny, sharedSecret
}

func (s *AdminService) GetGatewayConfig() GatewayConfig {
	_, defaultDeny, sharedSecret := s.loadGatewaySnapshot()
	return GatewayConfig{
		DefaultDeny:            defaultDeny,
		SharedSecretConfigured: sharedSecret != "",
	}
}

func (s *AdminService) UpdateGatewayConfig(adminID string, defaultDeny bool, sharedSecret string, clearSecret bool) (GatewayConfig, error) {
	updates := map[string]string{
		settingGatewayDefaultDeny: fmt.Sprintf("%t", defaultDeny),
	}
	if clearSecret {
		updates[settingGatewaySharedSecret] = ""
	} else if trimmed := strings.TrimSpace(sharedSecret); trimmed != "" {
		updates[settingGatewaySharedSecret] = trimmed
	}
	if err := s.deps.Store.UpsertSettings(updates); err != nil {
		return GatewayConfig{}, err
	}
	s.InvalidateGatewayCache()
	if s.audit != nil {
		s.audit.Record(adminID, domain.RoleAdmin, "admin.gateway_config.update", "gateway_config", map[string]any{
			"default_deny":         defaultDeny,
			"shared_secret_update": clearSecret || strings.TrimSpace(sharedSecret) != "",
			"shared_secret_clear":  clearSecret,
		})
	}
	return s.GetGatewayConfig(), nil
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
	policy, err := normalizeGatewayPolicy(input)
	if err != nil {
		return domain.GatewayPolicy{}, err
	}
	if err := s.deps.Store.UpsertPolicy(policy); err != nil {
		return domain.GatewayPolicy{}, err
	}
	s.InvalidateGatewayCache()
	if s.audit != nil {
		s.audit.Record(adminID, domain.RoleAdmin, "admin.gateway_policy.upsert", policy.ID, map[string]any{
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
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("policy id is required")
	}
	if err := s.deps.Store.DeletePolicy(trimmedID); err != nil {
		return err
	}
	s.InvalidateGatewayCache()
	if s.audit != nil {
		s.audit.Record(adminID, domain.RoleAdmin, "admin.gateway_policy.delete", trimmedID, nil)
	}
	return nil
}

func (s *AdminService) VerifyGatewaySecret(provided string) bool {
	_, _, expected := s.loadGatewaySnapshot()
	if expected == "" {
		return true
	}
	trimmed := strings.TrimSpace(provided)
	if len(trimmed) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(trimmed), []byte(expected)) == 1
}

func normalizeRequestPath(rawPath string) string {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return "/"
	}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Path != "" {
		trimmed = parsed.Path
	} else if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	if len(trimmed) > 1 && strings.HasSuffix(trimmed, "/") {
		trimmed = strings.TrimRight(trimmed, "/")
		if trimmed == "" {
			return "/"
		}
	}
	return trimmed
}

// matchPolicyPath returns (matched, specificityScore).
// Higher score wins: exact match (10000+len) > prefix wildcard (1000+prefixLen) > segment wildcard (100+len).
func matchPolicyPath(pattern, reqPath string) (bool, int) {
	p := normalizeRequestPath(pattern)
	if !strings.Contains(p, "*") {
		if p == reqPath {
			return true, 10000 + len(p)
		}
		return false, 0
	}
	if strings.HasSuffix(p, "/*") && !strings.Contains(strings.TrimSuffix(p, "/*"), "*") {
		prefix := strings.TrimSuffix(p, "/*")
		if prefix == "" {
			return true, 1000
		}
		if reqPath == prefix || strings.HasPrefix(reqPath, prefix+"/") {
			return true, 1000 + len(prefix)
		}
		return false, 0
	}
	// Segment wildcard matching (e.g. /api/*/items)
	pSegs := strings.Split(strings.Trim(p, "/"), "/")
	rSegs := strings.Split(strings.Trim(reqPath, "/"), "/")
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

func (s *AdminService) MatchGatewayPolicy(method, rawPath string) (*domain.GatewayPolicy, bool) {
	policies, _, _ := s.loadGatewaySnapshot()
	return matchGatewayPolicyFromList(policies, method, rawPath)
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
	policies, defaultDeny, _ := s.loadGatewaySnapshot()
	policy, matched := matchGatewayPolicyFromList(policies, method, rawPath)
	if !matched {
		if defaultDeny {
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
