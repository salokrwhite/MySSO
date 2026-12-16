package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

type AppUserACLItem struct {
	AppID           string                  `json:"app_id"`
	UserID          string                  `json:"user_id"`
	UserEmail       string                  `json:"user_email,omitempty"`
	UserDisplayName string                  `json:"user_display_name,omitempty"`
	Effect          domain.AppUserACLEffect `json:"effect"`
	Reason          string                  `json:"reason"`
	ExpiresAt       *time.Time              `json:"expires_at,omitempty"`
	UpdatedBy       string                  `json:"updated_by,omitempty"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

func (s *Service) ListOrgAppUserACLs(orgID, appID string) ([]AppUserACLItem, error) {
	app, err := s.store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	if app.OrgID != strings.TrimSpace(orgID) {
		return nil, fmt.Errorf("application does not belong to this organization")
	}
	acls, err := s.store.ListAppUserACLs(app.ID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(acls))
	for _, acl := range acls {
		userIDs = append(userIDs, acl.UserID)
	}
	usersByID, _ := s.store.GetUsersByIDs(userIDs)
	out := make([]AppUserACLItem, 0, len(acls))
	for _, acl := range acls {
		item := AppUserACLItem{
			AppID:     acl.AppID,
			UserID:    acl.UserID,
			Effect:    acl.Effect,
			Reason:    acl.Reason,
			ExpiresAt: acl.ExpiresAt,
			UpdatedBy: acl.UpdatedBy,
			UpdatedAt: acl.UpdatedAt,
		}
		if u, ok := usersByID[acl.UserID]; ok {
			item.UserEmail = u.Email
			item.UserDisplayName = u.DisplayName
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) UpsertOrgAppUserACL(orgID, appID, actorUserID, identifier string, effect domain.AppUserACLEffect, reason string, expiresAt *time.Time) (AppUserACLItem, error) {
	app, err := s.store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return AppUserACLItem{}, err
	}
	if app.OrgID != strings.TrimSpace(orgID) {
		return AppUserACLItem{}, fmt.Errorf("application does not belong to this organization")
	}
	if effect != domain.AppUserACLEffectAllow && effect != domain.AppUserACLEffectDeny {
		return AppUserACLItem{}, fmt.Errorf("effect must be allow or deny")
	}
	reason = strings.TrimSpace(reason)
	if len(reason) > 500 {
		reason = reason[:500]
	}
	now := time.Now().UTC()
	if expiresAt != nil && !expiresAt.After(now) {
		return AppUserACLItem{}, fmt.Errorf("expires_at must be in the future")
	}
	targetUser, err := s.resolveOrgMemberByIdentifier(orgID, identifier)
	if err != nil {
		return AppUserACLItem{}, err
	}
	acl := domain.AppUserACL{
		AppID:     app.ID,
		UserID:    targetUser.ID,
		Effect:    effect,
		Reason:    reason,
		ExpiresAt: expiresAt,
		UpdatedBy: strings.TrimSpace(actorUserID),
		UpdatedAt: now,
	}
	if err := s.store.UpsertAppUserACL(acl); err != nil {
		return AppUserACLItem{}, err
	}
	_ = s.store.RevokeRefreshTokensByUserClient(targetUser.ID, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	_ = s.store.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          uuid.NewString(),
		OwnerUserID: app.OwnerUserID,
		OrgID:       orgID,
		ActorID:     actorUserID,
		Action:      "org.app.user_acl.upsert",
		TargetType:  "app_user_acl",
		TargetID:    targetUser.ID,
		AppID:       app.ID,
		UserID:      targetUser.ID,
		Detail: map[string]any{
			"effect":     string(effect),
			"reason":     reason,
			"expires_at": expiresAt,
		},
		CreatedAt: now,
	})
	return AppUserACLItem{
		AppID:           acl.AppID,
		UserID:          acl.UserID,
		UserEmail:       targetUser.Email,
		UserDisplayName: targetUser.DisplayName,
		Effect:          acl.Effect,
		Reason:          acl.Reason,
		ExpiresAt:       acl.ExpiresAt,
		UpdatedBy:       acl.UpdatedBy,
		UpdatedAt:       acl.UpdatedAt,
	}, nil
}

func (s *Service) DeleteOrgAppUserACL(orgID, appID, actorUserID, targetUserID string) error {
	app, err := s.store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return err
	}
	if app.OrgID != strings.TrimSpace(orgID) {
		return fmt.Errorf("application does not belong to this organization")
	}
	uid := strings.TrimSpace(targetUserID)
	if uid == "" {
		return fmt.Errorf("user_id is required")
	}
	now := time.Now().UTC()
	if err := s.store.DeleteAppUserACL(app.ID, uid, now); err != nil {
		return err
	}
	_ = s.store.RevokeRefreshTokensByUserClient(uid, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	_ = s.store.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          uuid.NewString(),
		OwnerUserID: app.OwnerUserID,
		OrgID:       orgID,
		ActorID:     actorUserID,
		Action:      "org.app.user_acl.delete",
		TargetType:  "app_user_acl",
		TargetID:    uid,
		AppID:       app.ID,
		UserID:      uid,
		CreatedAt:   now,
	})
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
