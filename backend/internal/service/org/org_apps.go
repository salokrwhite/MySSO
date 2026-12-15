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
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/scopeutil"
)

func (s *Service) validateOrgRequestedScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile", "email"}
	}
	normalized := scopeutil.NormalizeScopeList(scopes)
	if len(normalized) == 0 {
		return nil, fmt.Errorf("at least one scope is required")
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
	if !authutil.Contains(normalized, "openid") {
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

func (s *Service) CreateOrgApp(orgID, actorUserID, name, description, iconURL string, redirectURIs, postLogoutURIs []string, frontChannelLogoutURI string, allowGetLogout bool, scopes []string, accessScope string) (domain.ClientApp, string, error) {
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
	validatedScopes, err := s.validateOrgRequestedScopes(scopes)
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

func (s *Service) UpdateOrgApp(orgID, appID, name, description, iconURL string, redirectURIs, postLogoutURIs []string, frontChannelLogoutURI string, allowGetLogout bool, scopes []string, accessScope string) (domain.ClientApp, error) {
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

	targetRedirectURIs := existing.RedirectURIs
	if len(redirectURIs) > 0 {
		targetRedirectURIs = redirectURIs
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
	if len(scopes) > 0 {
		targetScopes, err = s.validateOrgRequestedScopes(scopes)
		if err != nil {
			return domain.ClientApp{}, err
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

	sensitiveChanged := !equalOrderedStrings(existing.RedirectURIs, normRedirectURIs) ||
		!equalOrderedStrings(existing.PostLogoutRedirectURIs, normPostLogoutURIs) ||
		strings.TrimSpace(existing.FrontChannelLogoutURI) != strings.TrimSpace(normFrontChannelURI) ||
		(allowGetLogout && !existing.AllowGetSessionLogout) ||
		!equalOrderedStrings(prevScopesSorted, nextScopesSorted) ||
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
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateApp(existing); err != nil {
		return "", err
	}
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
		grp, gErr := s.store.GetDeveloperGroup(gid)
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
