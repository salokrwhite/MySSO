package org

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/apps"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/scopeutil"
	"mysso/backend/internal/service/rbac"
)

func (s *Service) validateOrgRequestedScopes(scopes []string, requireOpenID bool) ([]string, error) {
	if len(scopes) == 0 {
		if requireOpenID {
			scopes = []string{"openid", "profile", "email"}
		} else {
			return []string{}, nil
		}
	}
	normalized := scopeutil.NormalizeScopeList(scopes)
	if len(normalized) == 0 {
		if requireOpenID {
			return nil, fmt.Errorf("at least one scope is required")
		}
		return []string{}, nil
	}
	definitions := scopeutil.ListScopeDefinitionsWithFallback(s.store)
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
		if !definition.DeveloperSelectable {
			return nil, fmt.Errorf("scope %s is restricted by administrator", item)
		}
	}
	if requireOpenID && !authutil.Contains(normalized, "openid") {
		return nil, fmt.Errorf("openid scope is required")
	}
	return normalized, nil
}

func normalizeOrgAppAccessScope(raw string, defaultScope domain.AppAccessScope) domain.AppAccessScope {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultScope
	}
	return domain.NormalizeAppAccessScope(trimmed)
}

func appAccessScopeBreadth(scope domain.AppAccessScope) int {
	switch domain.NormalizeAppAccessScope(string(scope)) {
	case domain.AppAccessScopeRestrictedGroups:
		return 1
	case domain.AppAccessScopeOrgMembers:
		return 2
	default:
		return 3
	}
}

func equalOrderedStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i]) != strings.TrimSpace(b[i]) {
			return false
		}
	}
	return true
}

func (s *Service) bumpAndRevokeTokensForApp(app domain.ClientApp) {
	now := time.Now().UTC()
	_ = s.store.BumpAppsAccessEpoch([]string{app.ID}, now)
	consents, err := s.store.ListConsentsByClientID(app.ClientID, true)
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
			_ = s.store.BatchRevokeRefreshTokensForClientsAndUsers([]string{app.ClientID}, userIDs)
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
}

func (s *Service) ListOrgApps(orgID string) []domain.ClientApp {
	return s.store.ListAppsByOrg(orgID)
}

func (s *Service) ListOrgAppsForActor(actor rbac.ActorContext, orgID string) []domain.ClientApp {
	all := s.store.ListAppsByOrg(orgID)
	if actor.IsOwnerOrSuper || (rbac.HasPermission(actor.Perms, domain.PermOrgAppsRead) && rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgAppsRead) == domain.RoleDataScopeAll) {
		return all
	}
	filtered := make([]domain.ClientApp, 0, len(all))
	for _, app := range all {
		if actor.HasDelegatedResource(domain.OrgResourceTypeApp, app.ID, domain.OrgDelegationLevelRead) {
			filtered = append(filtered, app)
		}
	}
	return filtered
}

func (s *Service) CreateOrgApp(orgID, actorUserID, name, description, iconURL string, redirectURIs, postLogoutURIs []string, frontChannelLogoutURI string, allowGetLogout bool, scopes []string, accessScope string, grantTypes, allowedAudiences []string) (domain.ClientApp, string, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.ClientApp{}, "", err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.ClientApp{}, "", fmt.Errorf("application name is required")
	}
	scopedIconPrefix := "app-icon-" + appurl.UploadOwnerScopeToken(orgID) + "__"
	safeIconURL, err := appurl.ValidateSafeImageAssetURLForOwner(iconURL, scopedIconPrefix)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	normGrantTypes, err := appurl.NormalizeAppGrantTypes(grantTypes)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	requireOpenID := slices.Contains(normGrantTypes, "authorization_code")
	validatedScopes, err := s.validateOrgRequestedScopes(scopes, requireOpenID)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	normAudiences, err := apps.ValidateAllowedAudiences(s.store, orgID, allowedAudiences)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	normRedirectURIs, normPostLogoutURIs, normFrontChannelURI, err := appurl.NormalizeAppOAuthURLs(
		redirectURIs,
		postLogoutURIs,
		frontChannelLogoutURI,
	)
	if err != nil {
		return domain.ClientApp{}, "", err
	}

	rawSecret := "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	hashedSecret, err := security.HashPassword(rawSecret)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	now := time.Now().UTC()
	app := domain.ClientApp{
		ID:                     "app_" + uuid.NewString(),
		Name:                   name,
		IconURL:                safeIconURL,
		OwnerUserID:            actorUserID,
		OrgID:                  orgID,
		ClientID:               "client_" + generateSecureToken(12),
		ClientSecret:           hashedSecret,
		HasClientSecret:        true,
		RedirectURIs:           normRedirectURIs,
		PostLogoutRedirectURIs: normPostLogoutURIs,
		FrontChannelLogoutURI:  strings.TrimSpace(normFrontChannelURI),
		AllowGetSessionLogout:  allowGetLogout,
		Scopes:                 validatedScopes,
		GrantTypes:             normGrantTypes,
		AllowedAudiences:       normAudiences,
		Status:                 domain.AppPending,
		AccessScope:            normalizeOrgAppAccessScope(accessScope, domain.AppAccessScopeOrgMembers),
		Description:            strings.TrimSpace(description),
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	created, err := s.store.CreateApp(app)
	if err != nil {
		return domain.ClientApp{}, "", err
	}
	return created, rawSecret, nil
}

func (s *Service) UpdateOrgApp(orgID, appID, name, description, iconURL string, redirectURIs, postLogoutURIs []string, frontChannelLogoutURI string, allowGetLogout bool, scopes []string, accessScope string, grantTypes, allowedAudiences []string) (domain.ClientApp, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.ClientApp{}, err
	}
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return domain.ClientApp{}, fmt.Errorf("application not found in organization")
	}
	scopedIconPrefix := "app-icon-" + appurl.UploadOwnerScopeToken(orgID) + "__"
	safeIconURL := existing.IconURL
	if strings.TrimSpace(iconURL) != strings.TrimSpace(existing.IconURL) {
		var iErr error
		safeIconURL, iErr = appurl.ValidateSafeImageAssetURLForOwner(iconURL, scopedIconPrefix)
		if iErr != nil {
			return domain.ClientApp{}, iErr
		}
	}

	targetGrantTypes := existing.EffectiveGrantTypes()
	if grantTypes != nil {
		targetGrantTypes, err = appurl.NormalizeAppGrantTypes(grantTypes)
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	targetAudiences := existing.AllowedAudiences
	if allowedAudiences != nil {
		targetAudiences, err = apps.ValidateAllowedAudiences(s.store, orgID, allowedAudiences)
		if err != nil {
			return domain.ClientApp{}, err
		}
	}
	requireOpenID := slices.Contains(targetGrantTypes, "authorization_code")

	targetRedirectURIs := existing.RedirectURIs
	if redirectURIs != nil {
		if len(redirectURIs) > 0 || !requireOpenID {
			targetRedirectURIs = redirectURIs
		}
	}
	targetPostLogoutURIs := existing.PostLogoutRedirectURIs
	if postLogoutURIs != nil {
		targetPostLogoutURIs = postLogoutURIs
	}
	normRedirectURIs, normPostLogoutURIs, normFrontChannelURI, err := appurl.NormalizeAppOAuthURLs(
		targetRedirectURIs,
		targetPostLogoutURIs,
		frontChannelLogoutURI,
	)
	if err != nil {
		return domain.ClientApp{}, err
	}

	targetScopes := existing.Scopes
	if scopes != nil {
		if len(scopes) > 0 || !requireOpenID {
			targetScopes, err = s.validateOrgRequestedScopes(scopes, requireOpenID)
			if err != nil {
				return domain.ClientApp{}, err
			}
		}
	}

	prevAccessScope := normalizeOrgAppAccessScope(string(existing.AccessScope), domain.AppAccessScopeOrgMembers)
	nextAccessScope := prevAccessScope
	if strings.TrimSpace(accessScope) != "" {
		nextAccessScope = domain.NormalizeAppAccessScope(accessScope)
	}

	prevScopesSorted := slices.Clone(existing.Scopes)
	nextScopesSorted := slices.Clone(targetScopes)
	slices.Sort(prevScopesSorted)
	slices.Sort(nextScopesSorted)
	prevGrantsSorted := slices.Clone(existing.EffectiveGrantTypes())
	nextGrantsSorted := slices.Clone(targetGrantTypes)
	slices.Sort(prevGrantsSorted)
	slices.Sort(nextGrantsSorted)
	prevAudSorted := slices.Clone(existing.AllowedAudiences)
	nextAudSorted := slices.Clone(targetAudiences)
	slices.Sort(prevAudSorted)
	slices.Sort(nextAudSorted)

	sensitiveChanged := !equalOrderedStrings(existing.RedirectURIs, normRedirectURIs) ||
		!equalOrderedStrings(existing.PostLogoutRedirectURIs, normPostLogoutURIs) ||
		strings.TrimSpace(existing.FrontChannelLogoutURI) != strings.TrimSpace(normFrontChannelURI) ||
		(allowGetLogout && !existing.AllowGetSessionLogout) ||
		!equalOrderedStrings(prevScopesSorted, nextScopesSorted) ||
		!equalOrderedStrings(prevGrantsSorted, nextGrantsSorted) ||
		!equalOrderedStrings(prevAudSorted, nextAudSorted) ||
		appAccessScopeBreadth(nextAccessScope) > appAccessScopeBreadth(prevAccessScope)

	scopeTightened := appAccessScopeBreadth(nextAccessScope) < appAccessScopeBreadth(prevAccessScope)

	appurl.RemoveReplacedUploadedFileWithPrefix(existing.IconURL, safeIconURL, scopedIconPrefix)
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.Description = strings.TrimSpace(description)
	existing.IconURL = safeIconURL
	existing.RedirectURIs = normRedirectURIs
	existing.PostLogoutRedirectURIs = normPostLogoutURIs
	existing.FrontChannelLogoutURI = strings.TrimSpace(normFrontChannelURI)
	existing.AllowGetSessionLogout = allowGetLogout
	existing.Scopes = targetScopes
	existing.GrantTypes = targetGrantTypes
	existing.AllowedAudiences = targetAudiences
	existing.AccessScope = nextAccessScope
	if sensitiveChanged && existing.Status == domain.AppApproved {
		existing.Status = domain.AppPending
		existing.ReviewComment = ""
	}
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateApp(existing); err != nil {
		return domain.ClientApp{}, err
	}
	if scopeTightened || sensitiveChanged {
		s.bumpAndRevokeTokensForApp(existing)
	} else {
		runtimekv.Default().PublishInvalidation("gateway_app", existing.ClientID)
	}
	return existing, nil
}

func (s *Service) ResetOrgAppSecret(orgID, appID string) (string, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return "", err
	}
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return "", fmt.Errorf("application not found in organization")
	}
	if existing.Status != domain.AppApproved {
		return "", appurl.ErrAppSecretRequiresApproval
	}
	rawSecret := "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	hashedSecret, err := security.HashPassword(rawSecret)
	if err != nil {
		return "", err
	}
	existing.ClientSecret = hashedSecret
	existing.HasClientSecret = true
	now := time.Now().UTC()
	existing.UpdatedAt = now
	if err := s.store.UpdateApp(existing); err != nil {
		return "", err
	}
	_ = s.store.BumpAppsAccessEpoch([]string{existing.ID}, now)
	runtimekv.Default().PublishInvalidation("gateway_app", existing.ClientID)
	return rawSecret, nil
}

func (s *Service) DeleteOrgApp(orgID, appID string) error {
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("application not found in organization")
	}
	iconToDelete := existing.IconURL
	if err := s.store.DeleteApp(appID); err != nil {
		return err
	}
	_ = s.store.DeleteOrgResourceDelegationsByResource(orgID, domain.OrgResourceTypeApp, appID)
	runtimekv.Default().PublishInvalidation("gateway_app", existing.ClientID)
	deletePrefix := "app-icon-" + appurl.UploadOwnerScopeToken(orgID) + "__"
	appurl.RemoveReplacedUploadedFileWithPrefix(iconToDelete, "", deletePrefix)
	return nil
}

func (s *Service) ReplaceOrgAppGroupBindings(orgID, appID string, groupIDs []string, accessScope string) error {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return err
	}
	app, err := s.store.GetApp(appID)
	if err != nil || app.OrgID != orgID {
		return fmt.Errorf("application not found in organization")
	}
	cleanGroupIDs := make([]string, 0, len(groupIDs))
	seen := make(map[string]struct{}, len(groupIDs))
	for _, rawID := range groupIDs {
		gid := strings.TrimSpace(rawID)
		if gid == "" {
			continue
		}
		if _, dup := seen[gid]; dup {
			continue
		}
		grp, gErr := s.store.GetOrgGroup(gid)
		if gErr != nil || grp.OrgID != orgID {
			return fmt.Errorf("group %s does not belong to this organization", gid)
		}
		seen[gid] = struct{}{}
		cleanGroupIDs = append(cleanGroupIDs, gid)
	}
	prevScope := normalizeOrgAppAccessScope(string(app.AccessScope), domain.AppAccessScopeOrgMembers)
	nextScope := prevScope
	if strings.TrimSpace(accessScope) != "" {
		nextScope = domain.NormalizeAppAccessScope(accessScope)
	} else if len(cleanGroupIDs) > 0 && app.AccessScope != domain.AppAccessScopeRestrictedGroups {
		nextScope = domain.AppAccessScopeRestrictedGroups
	}
	if appAccessScopeBreadth(nextScope) > appAccessScopeBreadth(prevScope) && app.Status == domain.AppApproved {
		app.Status = domain.AppPending
		app.ReviewComment = ""
	}
	if err := s.store.ReplaceAppGroupBindings(appID, cleanGroupIDs, time.Now().UTC()); err != nil {
		return err
	}
	if nextScope != app.AccessScope || app.Status == domain.AppPending {
		app.AccessScope = nextScope
		app.UpdatedAt = time.Now().UTC()
		if err := s.store.UpdateApp(app); err != nil {
			return err
		}
	}
	s.bumpAndRevokeTokensForApp(app)
	return nil
}

func (s *Service) ListOrgAppGroupBindings(orgID, appID string) ([]domain.AppGroupBinding, domain.AppAccessScope, error) {
	app, err := s.store.GetApp(appID)
	if err != nil || app.OrgID != orgID {
		return nil, "", fmt.Errorf("application not found in organization")
	}
	bindings, err := s.store.ListAppGroupBindings(appID)
	if err != nil {
		return nil, "", err
	}
	return bindings, domain.NormalizeAppAccessScope(string(app.AccessScope)), nil
}
