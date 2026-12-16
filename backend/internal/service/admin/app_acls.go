package admin

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

type AdminAppUserACLItem struct {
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

func (s *AdminService) ListAppUserACLs(appID string) ([]AdminAppUserACLItem, error) {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	acls, err := s.deps.Store.ListAppUserACLs(app.ID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(acls))
	for _, acl := range acls {
		userIDs = append(userIDs, acl.UserID)
	}
	usersByID, _ := s.deps.Store.GetUsersByIDs(userIDs)
	out := make([]AdminAppUserACLItem, 0, len(acls))
	for _, acl := range acls {
		item := AdminAppUserACLItem{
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

func (s *AdminService) UpsertAppUserACL(adminID, appID, identifier string, effect domain.AppUserACLEffect, reason string, expiresAt *time.Time) (AdminAppUserACLItem, error) {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return AdminAppUserACLItem{}, err
	}
	if effect != domain.AppUserACLEffectAllow && effect != domain.AppUserACLEffectDeny {
		return AdminAppUserACLItem{}, fmt.Errorf("effect must be allow or deny")
	}
	reason = strings.TrimSpace(reason)
	if len(reason) > 500 {
		reason = reason[:500]
	}
	now := time.Now().UTC()
	if expiresAt != nil && !expiresAt.After(now) {
		return AdminAppUserACLItem{}, fmt.Errorf("expires_at must be in the future")
	}
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" {
		return AdminAppUserACLItem{}, fmt.Errorf("user email or user_id is required")
	}
	var targetUser domain.User
	if strings.Contains(trimmed, "@") {
		targetUser, err = s.deps.Store.FindUserByEmail(strings.ToLower(trimmed))
	}
	if targetUser.ID == "" {
		targetUser, err = s.deps.Store.GetUser(trimmed)
	}
	if err != nil || targetUser.ID == "" {
		return AdminAppUserACLItem{}, fmt.Errorf("user not found")
	}
	acl := domain.AppUserACL{
		AppID:     app.ID,
		UserID:    targetUser.ID,
		Effect:    effect,
		Reason:    reason,
		ExpiresAt: expiresAt,
		UpdatedBy: strings.TrimSpace(adminID),
		UpdatedAt: now,
	}
	if err := s.deps.Store.UpsertAppUserACL(acl); err != nil {
		return AdminAppUserACLItem{}, err
	}
	_ = s.deps.Store.RevokeRefreshTokensByUserClient(targetUser.ID, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.user_acl.upsert", app.ID, map[string]any{
		"user_id":    targetUser.ID,
		"effect":     string(effect),
		"reason":     reason,
		"expires_at": expiresAt,
	})
	return AdminAppUserACLItem{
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

func (s *AdminService) DeleteAppUserACL(adminID, appID, targetUserID string) error {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return err
	}
	uid := strings.TrimSpace(targetUserID)
	if uid == "" {
		return fmt.Errorf("user_id is required")
	}
	now := time.Now().UTC()
	if err := s.deps.Store.DeleteAppUserACL(app.ID, uid, now); err != nil {
		return err
	}
	_ = s.deps.Store.RevokeRefreshTokensByUserClient(uid, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.user_acl.delete", app.ID, map[string]any{
		"user_id": uid,
	})
	return nil
}
