package apps

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/scopeutil"
	"mysso/backend/internal/store"
)

type AppsService struct {
	deps  *deps.Deps
	audit *audit.Service
}

type Service = AppsService

func New(dependencies *deps.Deps, auditService *audit.Service) *Service {
	return &AppsService{deps: dependencies, audit: auditService}
}

func IsProtectedFirstPartyApp(d *deps.Deps, app domain.ClientApp) bool {
	if strings.TrimSpace(app.OwnerUserID) == appdefaults.FirstPartyClientOwnerID {
		return true
	}
	clientID := strings.TrimSpace(app.ClientID)
	if clientID == "" {
		return false
	}
	if d != nil && d.Cfg != nil && clientID == strings.TrimSpace(d.Cfg.OIDC.FirstPartyClientID) {
		return true
	}
	if d != nil && d.Store != nil {
		if vals, err := d.Store.GetSettings("oidc_first_party_client_id"); err == nil {
			if configured := strings.TrimSpace(vals["oidc_first_party_client_id"]); configured != "" && clientID == configured {
				return true
			}
		}
	}
	return false
}

func BumpAndRevokeTokensForApp(st store.Store, app domain.ClientApp) {
	if st == nil || strings.TrimSpace(app.ClientID) == "" {
		return
	}
	now := time.Now().UTC()
	_ = st.BumpAppsAccessEpoch([]string{app.ID}, now)
	consents, err := st.ListConsentsByClientID(app.ClientID, true)
	if err == nil && len(consents) > 0 {
		seen := make(map[string]struct{}, len(consents))
		userIDs := make([]string, 0, len(consents))
		for _, c := range consents {
			uid := strings.TrimSpace(c.UserID)
			if uid == "" {
				continue
			}
			if _, dup := seen[uid]; dup {
				continue
			}
			seen[uid] = struct{}{}
			userIDs = append(userIDs, uid)
		}
		if len(userIDs) > 0 {
			_ = st.BatchRevokeRefreshTokensForClientsAndUsers([]string{app.ClientID}, userIDs)
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
}

func (s *AppsService) ReviewApp(adminID, appID string, approved bool, comment string) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, fmt.Errorf("built-in first-party application cannot be modified here")
	}
	if approved {
		app.Status = domain.AppApproved
	} else {
		app.Status = domain.AppRejected
	}
	app.ReviewComment = comment
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	if !approved {
		BumpAndRevokeTokensForApp(s.deps.Store, app)
	} else {
		runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	}
	action := "admin.app.reject"
	if approved {
		action = "admin.app.approve"
	}
	s.audit.Record(adminID, domain.RoleAdmin, action, app.ID, map[string]any{"comment": comment})
	return app, nil
}

func (s *AppsService) GetAppByClientID(clientID string) (domain.ClientApp, error) {
	return s.deps.Store.FindAppByClientID(strings.TrimSpace(clientID))
}

func (s *AppsService) ListDeveloperSelectableScopes() []domain.ScopeDefinition {
	items := scopeutil.ListScopeDefinitionsWithFallback(s.deps.Store)
	filtered := make([]domain.ScopeDefinition, 0, len(items))
	for _, item := range items {
		if item.Enabled && item.DeveloperSelectable {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (s *AppsService) ListEnabledScopes() []domain.ScopeDefinition {
	items := scopeutil.ListScopeDefinitionsWithFallback(s.deps.Store)
	filtered := make([]domain.ScopeDefinition, 0, len(items))
	for _, item := range items {
		if item.Enabled {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (s *AppsService) ValidateRequestedScopes(scopes []string, developerOnly bool) ([]string, error) {
	normalized := scopeutil.NormalizeScopeList(scopes)
	if len(normalized) == 0 {
		return nil, fmt.Errorf("at least one scope is required")
	}
	definitions := scopeutil.ListScopeDefinitionsWithFallback(s.deps.Store)
	scopeMap := make(map[string]domain.ScopeDefinition, len(definitions))
	for _, item := range definitions {
		scopeMap[item.Key] = item
	}
	for _, item := range normalized {
		definition, ok := scopeMap[item]
		if !ok {
			return nil, fmt.Errorf("scope %s is not defined", item)
		}
		if !definition.Enabled {
			return nil, fmt.Errorf("scope %s is disabled", item)
		}
		if developerOnly && !definition.DeveloperSelectable {
			return nil, fmt.Errorf("scope %s is restricted by administrator", item)
		}
	}
	if !authutil.Contains(normalized, "openid") {
		return nil, fmt.Errorf("openid scope is required")
	}
	return normalized, nil
}
