package admin

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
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
	if strings.TrimSpace(app.OrgID) != "" {
		_ = s.deps.Store.DeleteOrgResourceDelegationsByResource(strings.TrimSpace(app.OrgID), domain.OrgResourceTypeApp, appID)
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
	scopes,
	grantTypes,
	allowedAudiences []string,
) (domain.ClientApp, error) {
	safeIconURL, err := appurl.ValidateSafeImageAssetURLForOwner(iconURL, "app-icon-admin__")
	if err != nil {
		return domain.ClientApp{}, err
	}
	normGrantTypes, err := appurl.NormalizeAppGrantTypes(grantTypes)
	if err != nil {
		return domain.ClientApp{}, err
	}
	requireOpenID := slices.Contains(normGrantTypes, "authorization_code")
	scopes, err = apps.New(s.deps, s.audit).ValidateRequestedScopesForGrants(scopes, false, requireOpenID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	normAudiences, err := apps.ValidateAllowedAudiences(s.deps.Store, "", allowedAudiences)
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
		GrantTypes:             normGrantTypes,
		AllowedAudiences:       normAudiences,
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
	scopes,
	grantTypes,
	allowedAudiences []string,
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
	targetGrantTypes := app.EffectiveGrantTypes()
	if grantTypes != nil {
		targetGrantTypes, err = appurl.NormalizeAppGrantTypes(grantTypes)
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	targetAudiences := app.AllowedAudiences
	if allowedAudiences != nil {
		targetAudiences, err = apps.ValidateAllowedAudiences(s.deps.Store, app.OrgID, allowedAudiences)
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	requireOpenID := slices.Contains(targetGrantTypes, "authorization_code")
	scopes, err = apps.New(s.deps, s.audit).ValidateRequestedScopesForGrants(scopes, false, requireOpenID)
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
	for _, oldGrant := range before.EffectiveGrantTypes() {
		if !slices.Contains(targetGrantTypes, oldGrant) {
			scopesNarrowed = true
			break
		}
	}
	for _, oldAud := range before.AllowedAudiences {
		if !slices.Contains(targetAudiences, oldAud) {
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
	app.GrantTypes = targetGrantTypes
	app.AllowedAudiences = targetAudiences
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

func (s *AdminService) ResetAdminOwnedAppSecret(adminID, appID string) (domain.ClientApp, string, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	if app.OwnerUserID != adminID || apps.IsProtectedFirstPartyApp(s.deps, app) {
		return domain.ClientApp{}, "", appurl.ErrForbidden
	}
	if app.Status != domain.AppApproved {
		return domain.ClientApp{}, "", appurl.ErrAppSecretRequiresApproval
	}
	action := "admin.app.reset_secret"
	if !app.HasClientSecret {
		action = "admin.app.create_secret"
	}
	rawSecret := "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	hashedSecret, err := security.HashPassword(rawSecret)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	app.ClientSecret = hashedSecret
	app.HasClientSecret = true
	now := time.Now().UTC()
	app.UpdatedAt = now
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return domain.ClientApp{}, "", err
	}
	_ = s.deps.Store.BumpAppsAccessEpoch([]string{app.ID}, now)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(adminID, domain.RoleAdmin, action, app.ID, nil)
	return app, rawSecret, nil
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

func (s *AdminService) ListAppsPaginated(page, pageSize int, statusFilter, nameKeyword, ownerType string) (AppListResult, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListAppsPaginated(page, pageSize, statusFilter, nameKeyword, ownerType)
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

type AdminAppAccessControlView struct {
	AppID           string                `json:"app_id"`
	OrgID           string                `json:"org_id"`
	AccessScope     domain.AppAccessScope `json:"access_scope"`
	BoundGroupIDs   []string              `json:"bound_group_ids"`
	AvailableGroups []domain.OrgGroup     `json:"available_groups"`
}

func (s *AdminService) ResolveOrgNames(orgIDs []string) map[string]string {
	out := make(map[string]string)
	if len(orgIDs) == 0 {
		return out
	}
	orgsByID, err := s.deps.Store.GetOrganizationsByIDs(orgIDs)
	if err != nil {
		return out
	}
	for orgID, org := range orgsByID {
		if strings.TrimSpace(org.Name) != "" {
			out[orgID] = org.Name
		}
	}
	return out
}

func (s *AdminService) GetAppAccessControl(appID string) (AdminAppAccessControlView, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return AdminAppAccessControlView{}, err
	}
	bindings, err := s.deps.Store.ListAppGroupBindings(app.ID)
	if err != nil {
		return AdminAppAccessControlView{}, err
	}
	boundGroupIDs := make([]string, 0, len(bindings))
	for _, b := range bindings {
		if gid := strings.TrimSpace(b.GroupID); gid != "" {
			boundGroupIDs = append(boundGroupIDs, gid)
		}
	}
	slices.Sort(boundGroupIDs)

	var availableGroups []domain.OrgGroup
	if orgID := strings.TrimSpace(app.OrgID); orgID != "" {
		availableGroups, err = s.deps.Store.ListOrgGroupsByOrg(orgID)
		if err != nil {
			return AdminAppAccessControlView{}, err
		}
	} else {
		rawGroups, gErr := s.deps.Store.ListOrgGroups(app.OwnerUserID)
		if gErr != nil {
			return AdminAppAccessControlView{}, gErr
		}
		availableGroups = make([]domain.OrgGroup, 0, len(rawGroups))
		for _, g := range rawGroups {
			if strings.TrimSpace(g.OrgID) == "" {
				availableGroups = append(availableGroups, g)
			}
		}
	}
	if availableGroups == nil {
		availableGroups = []domain.OrgGroup{}
	}
	return AdminAppAccessControlView{
		AppID:           app.ID,
		OrgID:           app.OrgID,
		AccessScope:     domain.NormalizeAppAccessScope(string(app.AccessScope)),
		BoundGroupIDs:   boundGroupIDs,
		AvailableGroups: availableGroups,
	}, nil
}

func (s *AdminService) UpdateAppAccessControl(adminID, appID, accessScope string, groupIDs []string) (AdminAppAccessControlView, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return AdminAppAccessControlView{}, err
	}
	if apps.IsProtectedFirstPartyApp(s.deps, app) {
		return AdminAppAccessControlView{}, fmt.Errorf("built-in first-party application cannot be modified here")
	}
	rawScope := strings.TrimSpace(accessScope)
	var nextScope domain.AppAccessScope
	if rawScope == "" {
		nextScope = domain.NormalizeAppAccessScope(string(app.AccessScope))
	} else {
		switch domain.AppAccessScope(rawScope) {
		case domain.AppAccessScopeAllUsers, domain.AppAccessScopeOrgMembers, domain.AppAccessScopeRestrictedGroups:
			nextScope = domain.AppAccessScope(rawScope)
		default:
			return AdminAppAccessControlView{}, fmt.Errorf("invalid access_scope")
		}
	}
	orgID := strings.TrimSpace(app.OrgID)
	if orgID == "" && nextScope == domain.AppAccessScopeOrgMembers {
		return AdminAppAccessControlView{}, fmt.Errorf("org_members access scope is only valid for organization applications")
	}

	cleanGroupIDs := make([]string, 0)
	if nextScope == domain.AppAccessScopeRestrictedGroups {
		seen := make(map[string]struct{}, len(groupIDs))
		for _, rawID := range groupIDs {
			gid := strings.TrimSpace(rawID)
			if gid == "" {
				continue
			}
			if _, dup := seen[gid]; dup {
				continue
			}
			grp, gErr := s.deps.Store.GetOrgGroup(gid)
			if gErr != nil {
				return AdminAppAccessControlView{}, fmt.Errorf("group %s not found", gid)
			}
			if orgID != "" {
				if strings.TrimSpace(grp.OrgID) != orgID {
					return AdminAppAccessControlView{}, fmt.Errorf("group %s does not belong to this organization", gid)
				}
			} else {
				if strings.TrimSpace(grp.OrgID) != "" || grp.OwnerUserID != app.OwnerUserID {
					return AdminAppAccessControlView{}, fmt.Errorf("group %s does not belong to this application owner", gid)
				}
			}
			seen[gid] = struct{}{}
			cleanGroupIDs = append(cleanGroupIDs, gid)
		}
	}

	now := time.Now().UTC()
	if err := s.deps.Store.ReplaceAppGroupBindings(app.ID, cleanGroupIDs, now); err != nil {
		return AdminAppAccessControlView{}, err
	}
	app.AccessScope = nextScope
	app.UpdatedAt = now
	if err := s.deps.Store.UpdateApp(app); err != nil {
		return AdminAppAccessControlView{}, err
	}
	apps.BumpAndRevokeTokensForApp(s.deps.Store, app)
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.access_control.update", app.ID, map[string]any{
		"client_id":    app.ClientID,
		"org_id":       app.OrgID,
		"access_scope": nextScope,
		"group_ids":    cleanGroupIDs,
	})
	return s.GetAppAccessControl(app.ID)
}
