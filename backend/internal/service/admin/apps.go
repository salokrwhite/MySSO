package admin

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/apps"
	"mysso/backend/internal/service/common/appurl"
	"slices"
	"strings"
	"time"
)

func (s *AdminService) AppOwnerIsAdmin(app domain.ClientApp) bool {
	owner, err := s.deps.Store.GetUser(app.OwnerUserID)
	return err == nil && owner.Role == domain.RoleAdmin
}

func (s *AdminService) DeleteApp(adminID, appID string) error {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return err
	}
	if apps.IsProtectedFirstPartyApp(s.deps, app) {
		return fmt.Errorf("built-in first-party application cannot be deleted")
	}
	if err := s.deps.Store.DeleteApp(appID); err != nil {
		return err
	}
	appurl.RemoveReplacedUploadedFileWithPrefix(app.IconURL, "", "app-icon-")
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.delete", appID, map[string]any{
		"name":      app.Name,
		"client_id": app.ClientID,
	})
	return nil
}

func (s *AdminService) CreateApp(
	adminID,
	name,
	iconURL,
	description,
	frontChannelLogoutURI string,
	allowGetSessionLogout bool,
	redirectURIs,
	postLogoutRedirectURIs,
	scopes []string,
) (domain.ClientApp, error) {
	safeIconURL, err := appurl.ValidateSafeImageAssetURLForOwner(iconURL, "app-icon-admin__")
	if err != nil {
		return domain.ClientApp{}, err
	}
	scopes, err = apps.New(s.deps, s.audit).ValidateRequestedScopes(scopes, false)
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
		OwnerUserID:            adminID,
		ClientID:               "app_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
		ClientSecret:           "",
		RedirectURIs:           redirectURIs,
		PostLogoutRedirectURIs: postLogoutRedirectURIs,
		FrontChannelLogoutURI:  strings.TrimSpace(frontChannelLogoutURI),
		AllowGetSessionLogout:  allowGetSessionLogout,
		Scopes:                 scopes,
		Status:                 domain.AppApproved,
		Description:            strings.TrimSpace(description),
		ReviewComment:          "管理员创建",
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	app, err = s.deps.Store.CreateApp(app)
	if err != nil {
		return domain.ClientApp{}, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.create", app.ID, appurl.BuildAppCreateAuditDetail(app))
	return app, nil
}

func (s *AdminService) UpdateApp(
	adminID,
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
	if apps.IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, fmt.Errorf("built-in first-party application cannot be modified here")
	}
	safeIconURL := app.IconURL
	if strings.TrimSpace(iconURL) != strings.TrimSpace(app.IconURL) {
		safeIconURL, err = appurl.ValidateSafeImageAssetURLForOwner(iconURL, "app-icon-admin__")
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	scopes, err = apps.New(s.deps, s.audit).ValidateRequestedScopes(scopes, false)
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
	scopesNarrowed := false
	for _, oldScope := range before.Scopes {
		if !slices.Contains(scopes, oldScope) {
			scopesNarrowed = true
			break
		}
	}
	app.Name = strings.TrimSpace(name)
	deletePrefix := "app-icon-admin__"
	if !strings.Contains(app.IconURL, "__") {
		deletePrefix = "app-icon-"
	}
	appurl.RemoveReplacedUploadedFileWithPrefix(app.IconURL, safeIconURL, deletePrefix)
	app.IconURL = safeIconURL
	app.Description = strings.TrimSpace(description)
	app.RedirectURIs = redirectURIs
	app.PostLogoutRedirectURIs = postLogoutRedirectURIs
	app.FrontChannelLogoutURI = strings.TrimSpace(frontChannelLogoutURI)
	app.AllowGetSessionLogout = allowGetSessionLogout
	app.Scopes = scopes
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	if scopesNarrowed {
		apps.BumpAndRevokeTokensForApp(s.deps.Store, app)
	} else {
		runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.update", app.ID, map[string]any{
		"changes": appurl.BuildAppChangeDetails(before, app),
	})
	return app, nil
}

func (s *AdminService) ResetAdminOwnedAppSecret(adminID, appID string) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OwnerUserID != adminID || apps.IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, appurl.ErrForbidden
	}
	if app.Status != domain.AppApproved {
		return domain.ClientApp{}, appurl.ErrAppSecretRequiresApproval
	}
	action := "admin.app.reset_secret"
	if !app.HasClientSecret {
		action = "admin.app.create_secret"
	}
	app.ClientSecret = "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	app.HasClientSecret = true
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(adminID, domain.RoleAdmin, action, app.ID, nil)
	return app, nil
}

func (s *AdminService) SetAdminOwnedAppDisabled(adminID, appID string, disabled bool) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OwnerUserID != adminID || apps.IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, appurl.ErrForbidden
	}
	before := app
	if disabled {
		app.Status = domain.AppDisabled
	} else {
		app.Status = domain.AppApproved
	}
	app.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, err
	}
	if disabled {
		apps.BumpAndRevokeTokensForApp(s.deps.Store, app)
	} else {
		runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	}
	action := "admin.app.disable"
	if !disabled {
		action = "admin.app.enable"
	}
	s.audit.Record(adminID, domain.RoleAdmin, action, app.ID, map[string]any{
		"changes": appurl.BuildAppChangeDetails(before, app),
	})
	return app, nil
}

func (s *AdminService) DeleteApps(adminID string, appIDs []string) error {
	if len(appIDs) == 0 {
		return fmt.Errorf("no apps selected")
	}
	for _, appID := range appIDs {
		if err := s.DeleteApp(adminID, appID); err != nil {
			return err
		}
	}
	return nil
}

func (s *AdminService) ListAppsPaginated(page, pageSize int, statusFilter, nameKeyword string) (AppListResult, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListAppsPaginated(page, pageSize, statusFilter, nameKeyword)
	if err != nil {
		return AppListResult{}, err
	}
	return AppListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
