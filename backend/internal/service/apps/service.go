package apps

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/appurl"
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

type DeveloperAnalyticsSummary struct {
	AuthorizationSuccessRate int `json:"authorization_success_rate"`
	ActiveIntegrationRate    int `json:"active_integration_rate"`
	NeedsAttentionRate       int `json:"needs_attention_rate"`
}

type DeveloperAnalyticsAppItem struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Status             string `json:"status"`
	AuthorizationCount int    `json:"authorization_count"`
	TokenExchangeCount int    `json:"token_exchange_count"`
	ActiveUserCount    int    `json:"active_user_count"`
	SuccessRate        int    `json:"success_rate"`
}

type DeveloperAnalyticsResult struct {
	Summary DeveloperAnalyticsSummary   `json:"summary"`
	Apps    []DeveloperAnalyticsAppItem `json:"apps"`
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

func (s *AppsService) CreateDeveloperApp(
	ownerID,
	name,
	iconURL,
	description,
	frontChannelLogoutURI string,
	allowGetSessionLogout bool,
	redirectURIs,
	postLogoutRedirectURIs,
	scopes []string,
) (domain.ClientApp, error) {
	scopedIconPrefix := "app-icon-" + appurl.UploadOwnerScopeToken(ownerID) + "__"
	safeIconURL, err := appurl.ValidateSafeImageAssetURLForOwner(iconURL, scopedIconPrefix)
	if err != nil {
		return domain.ClientApp{}, err
	}
	scopes, err = s.ValidateRequestedScopes(scopes, true)
	if err != nil {
		return domain.ClientApp{}, err
	}
	redirectURIs, postLogoutRedirectURIs, frontChannelLogoutURI, err = appurl.NormalizeAppOAuthURLs(
		redirectURIs,
		postLogoutRedirectURIs,
		frontChannelLogoutURI,
	)
	if err != nil {
		return domain.ClientApp{}, err
	}
	now := time.Now().UTC()
	app := domain.ClientApp{
		ID:                     uuid.NewString(),
		Name:                   strings.TrimSpace(name),
		IconURL:                safeIconURL,
		OwnerUserID:            ownerID,
		ClientID:               "app_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
		ClientSecret:           "",
		RedirectURIs:           redirectURIs,
		PostLogoutRedirectURIs: postLogoutRedirectURIs,
		FrontChannelLogoutURI:  strings.TrimSpace(frontChannelLogoutURI),
		AllowGetSessionLogout:  allowGetSessionLogout,
		Scopes:                 scopes,
		Status:                 domain.AppPending,
		Description:            strings.TrimSpace(description),
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	app, err = s.deps.Store.CreateApp(app)
	if err != nil {
		return domain.ClientApp{}, err
	}
	s.audit.Record(ownerID, domain.RoleDeveloper, "developer.app.create", app.ID, appurl.BuildAppCreateAuditDetail(app))
	return app, nil
}

func (s *AppsService) UpdateDeveloperApp(
	actorID,
	appID,
	name,
	iconURL,
	description,
	frontChannelLogoutURI string,
	allowGetSessionLogout bool,
	redirectURIs,
	postLogoutRedirectURIs,
	scopes []string,
) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OwnerUserID != actorID || IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, appurl.ErrForbidden
	}
	scopedIconPrefix := "app-icon-" + appurl.UploadOwnerScopeToken(actorID) + "__"
	safeIconURL := app.IconURL
	if strings.TrimSpace(iconURL) != strings.TrimSpace(app.IconURL) {
		safeIconURL, err = appurl.ValidateSafeImageAssetURLForOwner(iconURL, scopedIconPrefix)
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	scopes, err = s.ValidateRequestedScopes(scopes, true)
	if err != nil {
		return domain.ClientApp{}, err
	}
	redirectURIs, postLogoutRedirectURIs, frontChannelLogoutURI, err = appurl.NormalizeAppOAuthURLs(
		redirectURIs,
		postLogoutRedirectURIs,
		frontChannelLogoutURI,
	)
	if err != nil {
		return domain.ClientApp{}, err
	}
	before := app
	appurl.RemoveReplacedUploadedFileWithPrefix(app.IconURL, safeIconURL, scopedIconPrefix)
	app.Name = strings.TrimSpace(name)
	app.IconURL = safeIconURL
	app.Description = strings.TrimSpace(description)
	app.RedirectURIs = redirectURIs
	app.PostLogoutRedirectURIs = postLogoutRedirectURIs
	app.FrontChannelLogoutURI = strings.TrimSpace(frontChannelLogoutURI)
	app.AllowGetSessionLogout = allowGetSessionLogout
	app.Scopes = scopes
	app.Status = domain.AppPending
	app.ReviewComment = ""
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	BumpAndRevokeTokensForApp(s.deps.Store, app)
	s.audit.Record(actorID, domain.RoleDeveloper, "developer.app.update", app.ID, map[string]any{
		"changes": appurl.BuildAppChangeDetails(before, app),
	})
	return app, nil
}

func (s *AppsService) ResetAppSecret(actorID, appID string) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OwnerUserID != actorID || IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, appurl.ErrForbidden
	}
	if app.Status != domain.AppApproved {
		return domain.ClientApp{}, appurl.ErrAppSecretRequiresApproval
	}
	action := "developer.app.reset_secret"
	if !app.HasClientSecret {
		action = "developer.app.create_secret"
	}
	app.ClientSecret = "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	app.HasClientSecret = true
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(actorID, domain.RoleDeveloper, action, app.ID, nil)
	return app, nil
}

func (s *AppsService) DeleteDeveloperApp(actorID, appID string) error {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return err
	}
	if app.OwnerUserID != actorID || IsProtectedFirstPartyApp(s.deps, app) {
		return appurl.ErrForbidden
	}
	scopedIconPrefix := "app-icon-" + appurl.UploadOwnerScopeToken(actorID) + "__"
	appurl.RemoveReplacedUploadedFileWithPrefix(app.IconURL, "", scopedIconPrefix)
	if err := s.deps.Store.DeleteApp(appID); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(actorID, domain.RoleDeveloper, "developer.app.delete", appID, map[string]any{
		"name":      app.Name,
		"client_id": app.ClientID,
	})
	return nil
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

func (s *AppsService) ListDeveloperApps(ownerID string) []domain.ClientApp {
	return s.deps.Store.ListAppsByOwner(ownerID)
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

func (s *AppsService) developerVisibleAppIDs(ownerID string) []string {
	apps := s.deps.Store.ListAppsByOwner(ownerID)
	ids := make([]string, 0, len(apps))
	for _, app := range apps {
		if strings.TrimSpace(app.ID) != "" {
			ids = append(ids, app.ID)
		}
	}
	return ids
}

func (s *AppsService) ListDeveloperAuditLogsPaginated(ownerID string, page, pageSize int) ([]domain.AuditLog, int, int, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 200
	}
	if pageSize > 200 {
		pageSize = 200
	}
	items, total, err := s.deps.Store.ListDeveloperAuditLogsPaginated(ownerID, s.developerVisibleAppIDs(ownerID), page, pageSize)
	if err != nil {
		return nil, 0, page, pageSize, err
	}
	return items, total, page, pageSize, nil
}

func (s *AppsService) ListDeveloperAuditLogs(ownerID string) []domain.AuditLog {
	items, _, _, _, err := s.ListDeveloperAuditLogsPaginated(ownerID, 1, 200)
	if err != nil {
		return []domain.AuditLog{}
	}
	return items
}

func (s *AppsService) DeleteDeveloperAuditLogs(ownerID string, logIDs []string) error {
	if len(logIDs) == 0 {
		return fmt.Errorf("no audit logs selected")
	}
	seen := make(map[string]struct{}, len(logIDs))
	cleanIDs := make([]string, 0, len(logIDs))
	for _, raw := range logIDs {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		cleanIDs = append(cleanIDs, id)
	}
	if len(cleanIDs) == 0 {
		return fmt.Errorf("no audit logs selected")
	}
	deletable, err := s.deps.Store.FilterDeletableDeveloperAuditLogIDs(ownerID, s.developerVisibleAppIDs(ownerID), cleanIDs)
	if err != nil {
		return err
	}
	if len(deletable) != len(cleanIDs) {
		return appurl.ErrForbidden
	}
	return s.deps.Store.DeleteAuditLogs(deletable)
}

func (s *AppsService) GetDeveloperAnalytics(ownerID string) DeveloperAnalyticsResult {
	apps := s.deps.Store.ListAppsByOwner(ownerID)
	if len(apps) == 0 {
		return DeveloperAnalyticsResult{
			Summary: DeveloperAnalyticsSummary{},
			Apps:    []DeveloperAnalyticsAppItem{},
		}
	}

	clientIDs := make([]string, 0, len(apps))
	for _, app := range apps {
		if strings.TrimSpace(app.ClientID) != "" {
			clientIDs = append(clientIDs, app.ClientID)
		}
	}
	metricsByClientID, err := s.deps.Store.AggregateDeveloperOAuthMetrics(clientIDs)
	if err != nil {
		metricsByClientID = map[string]domain.AppOAuthMetrics{}
	}

	items := make([]DeveloperAnalyticsAppItem, 0, len(apps))
	totalAuthorizeCount := 0
	totalTokenCount := 0
	activeApprovedApps := 0
	needsAttentionApps := 0
	approvedApps := 0

	for _, app := range apps {
		metrics := metricsByClientID[app.ClientID]
		successRate := 0
		if metrics.AuthorizeCount > 0 {
			successRate = int(float64(metrics.TokenCount) / float64(metrics.AuthorizeCount) * 100)
		}
		if successRate > 100 {
			successRate = 100
		}

		if app.Status == domain.AppApproved {
			approvedApps++
			if metrics.AuthorizeCount > 0 || metrics.TokenCount > 0 {
				activeApprovedApps++
			}
		}
		if app.Status != domain.AppApproved || (metrics.AuthorizeCount > 0 && successRate < 60) {
			needsAttentionApps++
		}

		totalAuthorizeCount += metrics.AuthorizeCount
		totalTokenCount += metrics.TokenCount
		items = append(items, DeveloperAnalyticsAppItem{
			ID:                 app.ID,
			Name:               app.Name,
			Status:             string(app.Status),
			AuthorizationCount: metrics.AuthorizeCount,
			TokenExchangeCount: metrics.TokenCount,
			ActiveUserCount:    metrics.ActiveUsers,
			SuccessRate:        successRate,
		})
	}

	sort.Slice(items, func(left, right int) bool {
		if items[left].AuthorizationCount == items[right].AuthorizationCount {
			return items[left].Name < items[right].Name
		}
		return items[left].AuthorizationCount > items[right].AuthorizationCount
	})

	successRate := 0
	if totalAuthorizeCount > 0 {
		successRate = int(float64(totalTokenCount) / float64(totalAuthorizeCount) * 100)
		if successRate > 100 {
			successRate = 100
		}
	}

	activeIntegrationRate := 0
	if approvedApps > 0 {
		activeIntegrationRate = int(float64(activeApprovedApps) / float64(approvedApps) * 100)
	}

	needsAttentionRate := int(float64(needsAttentionApps) / float64(len(apps)) * 100)

	return DeveloperAnalyticsResult{
		Summary: DeveloperAnalyticsSummary{
			AuthorizationSuccessRate: successRate,
			ActiveIntegrationRate:    activeIntegrationRate,
			NeedsAttentionRate:       needsAttentionRate,
		},
		Apps: items,
	}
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
