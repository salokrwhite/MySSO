package org

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/apps"
)

type AppUserACLItem = apps.UserACLItem

func (s *Service) getOwnedOrgApp(orgID, appID string) (domain.ClientApp, error) {
	app, err := s.store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OrgID != strings.TrimSpace(orgID) {
		return domain.ClientApp{}, fmt.Errorf("application does not belong to this organization")
	}
	return app, nil
}

func (s *Service) ListOrgAppUserACLs(orgID, appID string) ([]AppUserACLItem, error) {
	app, err := s.getOwnedOrgApp(orgID, appID)
	if err != nil {
		return nil, err
	}
	return apps.ListUserACLItems(s.store, app.ID)
}

func (s *Service) UpsertOrgAppUserACL(orgID, appID, actorUserID, identifier string, effect domain.AppUserACLEffect, reason string, expiresAt *time.Time) (AppUserACLItem, error) {
	app, err := s.getOwnedOrgApp(orgID, appID)
	if err != nil {
		return AppUserACLItem{}, err
	}
	now := time.Now().UTC()
	normalizedReason, err := apps.ValidateUserACLInput(effect, reason, expiresAt, now)
	if err != nil {
		return AppUserACLItem{}, err
	}
	targetUser, err := s.resolveOrgMemberByIdentifier(orgID, identifier)
	if err != nil {
		return AppUserACLItem{}, err
	}
	if effect == domain.AppUserACLEffectDeny {
		if orgItem, orgErr := s.store.GetOrganization(strings.TrimSpace(orgID)); orgErr == nil {
			if targetUser.ID == orgItem.OwnerUserID || (s.rbac != nil && s.rbac.BuildOrgActor(orgItem, targetUser.ID).IsOwnerOrSuper) {
				return AppUserACLItem{}, fmt.Errorf("forbidden: cannot deny application access for an organization owner")
			}
		}
	}
	item, err := apps.ApplyUserACLUpsert(s.store, app, targetUser, actorUserID, effect, normalizedReason, expiresAt, now)
	if err != nil {
		return AppUserACLItem{}, err
	}
	s.RecordOrgAppUserAuditLog(orgID, app.OwnerUserID, actorUserID, "org.app.user_acl.upsert", "app_user_acl", targetUser.ID, app.ID, targetUser.ID, map[string]any{
		"effect":     string(effect),
		"reason":     normalizedReason,
		"expires_at": expiresAt,
	}, now)
	return item, nil
}

func (s *Service) DeleteOrgAppUserACL(orgID, appID, actorUserID, targetUserID string) error {
	app, err := s.getOwnedOrgApp(orgID, appID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	uid, err := apps.ApplyUserACLDelete(s.store, app, targetUserID, now)
	if err != nil {
		return err
	}
	s.RecordOrgAppUserAuditLog(orgID, app.OwnerUserID, actorUserID, "org.app.user_acl.delete", "app_user_acl", uid, app.ID, uid, nil, now)
	return nil
}

func (s *Service) resolveOrgMemberByIdentifier(orgID, identifier string) (domain.User, error) {
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" {
		return domain.User{}, fmt.Errorf("user email or user_id is required")
	}
	var candidate domain.User
	var err error
	if strings.Contains(trimmed, "@") {
		candidate, err = s.store.FindUserByEmail(strings.ToLower(trimmed))
	} else {
		candidate, err = s.store.GetUser(trimmed)
	}
	if err != nil || candidate.ID == "" {
		return domain.User{}, fmt.Errorf("member not found in this organization")
	}
	if _, mErr := s.store.GetOrgMember(strings.TrimSpace(orgID), candidate.ID); mErr != nil {
		return domain.User{}, fmt.Errorf("member not found in this organization")
	}
	return candidate, nil
}
