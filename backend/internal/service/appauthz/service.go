package appauthz

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store"
)

const (
	appPermCacheTTL      = 30 * time.Second
	appPermCacheMaxItems = 8192
)

var validCodePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,127}$`)

type cachedAppPerm struct {
	loadedAt time.Time
	orgID    string
	result   domain.UserAppPermissionsResult
}

type Service struct {
	store store.Store
	ac    *accesscontrol.Service
	rbac  *rbac.Service
	sf    runtimekv.SingleFlight[domain.UserAppPermissionsResult]

	mu    sync.RWMutex
	cache map[string]cachedAppPerm // key: appID + "|" + userID
}

func New(st store.Store, ac *accesscontrol.Service, rbacSvc *rbac.Service) *Service {
	s := &Service{
		store: st,
		ac:    ac,
		rbac:  rbacSvc,
		cache: make(map[string]cachedAppPerm),
	}
	runtimekv.Default().SubscribeInvalidation("app_rbac", func(appID string) {
		s.invalidateApp(appID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_app", func(_ string) {
		s.clearAllCache()
	})
	runtimekv.Default().SubscribeInvalidation("gateway_user", func(userID string) {
		s.invalidateUser(userID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(orgID string) {
		s.invalidateOrg(orgID)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		s.clearAllCache()
	})
	runtimekv.Default().SubscribeInvalidation("rbac_org", func(orgID string) {
		s.invalidateOrg(orgID)
	})
	return s
}

func (s *Service) invalidateApp(appID string) {
	trimmed := strings.TrimSpace(appID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if trimmed == "" {
		s.cache = make(map[string]cachedAppPerm)
		return
	}
	prefix := trimmed + "|"
	for k := range s.cache {
		if strings.HasPrefix(k, prefix) {
			delete(s.cache, k)
		}
	}
}

func (s *Service) invalidateUser(userID string) {
	trimmed := strings.TrimSpace(userID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if trimmed == "" {
		s.cache = make(map[string]cachedAppPerm)
		return
	}
	suffix := "|" + trimmed
	for k := range s.cache {
		if strings.HasSuffix(k, suffix) {
			delete(s.cache, k)
		}
	}
}

func (s *Service) invalidateOrg(orgID string) {
	trimmed := strings.TrimSpace(orgID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if trimmed == "" {
		s.cache = make(map[string]cachedAppPerm)
		return
	}
	for k, v := range s.cache {
		if v.orgID == trimmed {
			delete(s.cache, k)
		}
	}
}

func (s *Service) clearAllCache() {
	s.mu.Lock()
	s.cache = make(map[string]cachedAppPerm)
	s.mu.Unlock()
}

func (s *Service) publishAppInvalidation(appID string) {
	s.invalidateApp(appID)
	runtimekv.Default().PublishInvalidation("app_rbac", strings.TrimSpace(appID))
}

func (s *Service) verifyAppScope(orgID, appID string) (domain.ClientApp, error) {
	app, err := s.store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return domain.ClientApp{}, fmt.Errorf("application not found")
	}
	trimmedOrg := strings.TrimSpace(orgID)
	if trimmedOrg != "" && strings.TrimSpace(app.OrgID) != trimmedOrg {
		return domain.ClientApp{}, fmt.Errorf("application not found in organization")
	}
	return app, nil
}

func dedupeNonEmpty(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, raw := range items {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}
