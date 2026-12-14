package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
)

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
	if len(redirectURIs) == 0 {
		return domain.ClientApp{}, "", fmt.Errorf("at least one redirect_uri is required")
	}
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile", "email"}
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
		IconURL:                strings.TrimSpace(iconURL),
		OwnerUserID:            actorUserID,
		OrgID:                  orgID,
		ClientID:               "client_" + generateSecureToken(12),
		ClientSecret:           hashedSecret,
		HasClientSecret:        true,
		RedirectURIs:           redirectURIs,
		PostLogoutRedirectURIs: postLogoutURIs,
		FrontChannelLogoutURI:  strings.TrimSpace(frontChannelLogoutURI),
		AllowGetSessionLogout:  allowGetLogout,
		Scopes:                 scopes,
		Status:                 domain.AppPending,
		AccessScope:            domain.NormalizeAppAccessScope(accessScope),
		Description:            strings.TrimSpace(description),
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	created := s.store.CreateApp(app)
	return created, rawSecret, nil
}

func (s *Service) UpdateOrgApp(orgID, appID, name, description, iconURL string, redirectURIs, postLogoutURIs []string, frontChannelLogoutURI string, allowGetLogout bool, scopes []string, accessScope string) (domain.ClientApp, error) {
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return domain.ClientApp{}, fmt.Errorf("application not found in organization")
	}
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.Description = strings.TrimSpace(description)
	existing.IconURL = strings.TrimSpace(iconURL)
	if len(redirectURIs) > 0 {
		existing.RedirectURIs = redirectURIs
	}
	if postLogoutURIs != nil {
		existing.PostLogoutRedirectURIs = postLogoutURIs
	}
	existing.FrontChannelLogoutURI = strings.TrimSpace(frontChannelLogoutURI)
	existing.AllowGetSessionLogout = allowGetLogout
	if len(scopes) > 0 {
		existing.Scopes = scopes
	}
	if strings.TrimSpace(accessScope) != "" {
		existing.AccessScope = domain.NormalizeAppAccessScope(accessScope)
	}
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateApp(existing); err != nil {
		return domain.ClientApp{}, err
	}
	return existing, nil
}

func (s *Service) ResetOrgAppSecret(orgID, appID string) (string, error) {
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return "", fmt.Errorf("application not found in organization")
	}
	rawSecret := "sec_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	hashedSecret, err := security.HashPassword(rawSecret)
	if err != nil {
		return "", err
	}
	existing.ClientSecret = hashedSecret
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateApp(existing); err != nil {
		return "", err
	}
	return rawSecret, nil
}

func (s *Service) DeleteOrgApp(orgID, appID string) error {
	existing, err := s.store.GetApp(appID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("application not found in organization")
	}
	return s.store.DeleteApp(appID)
}

func (s *Service) ReplaceOrgAppGroupBindings(orgID, appID string, groupIDs []string, accessScope string) error {
	app, err := s.store.GetApp(appID)
	if err != nil || app.OrgID != orgID {
		return fmt.Errorf("application not found in organization")
	}
	if err := s.store.ReplaceAppGroupBindings(appID, groupIDs, time.Now().UTC()); err != nil {
		return err
	}
	if strings.TrimSpace(accessScope) != "" {
		app.AccessScope = domain.NormalizeAppAccessScope(accessScope)
		app.UpdatedAt = time.Now().UTC()
		if err := s.store.UpdateApp(app); err != nil {
			return err
		}
	} else if len(groupIDs) > 0 && app.AccessScope != domain.AppAccessScopeRestrictedGroups {
		app.AccessScope = domain.AppAccessScopeRestrictedGroups
		app.UpdatedAt = time.Now().UTC()
		if err := s.store.UpdateApp(app); err != nil {
			return err
		}
	}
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
