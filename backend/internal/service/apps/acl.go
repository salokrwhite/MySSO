package apps

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/store"
)

type UserACLItem struct {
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

func ListUserACLItems(st store.Store, appID string) ([]UserACLItem, error) {
	acls, err := st.ListAppUserACLs(appID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(acls))
	for _, acl := range acls {
		userIDs = append(userIDs, acl.UserID)
	}
	usersByID, _ := st.GetUsersByIDs(userIDs)
	out := make([]UserACLItem, 0, len(acls))
	for _, acl := range acls {
		item := UserACLItem{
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

func ValidateUserACLInput(effect domain.AppUserACLEffect, reason string, expiresAt *time.Time, now time.Time) (string, error) {
	if effect != domain.AppUserACLEffectAllow && effect != domain.AppUserACLEffectDeny {
		return "", fmt.Errorf("effect must be allow or deny")
	}
	reason = strings.TrimSpace(reason)
	if len(reason) > 500 {
		reason = reason[:500]
	}
	if expiresAt != nil && !expiresAt.After(now) {
		return "", fmt.Errorf("expires_at must be in the future")
	}
	return reason, nil
}

func ApplyUserACLUpsert(
	st store.Store,
	app domain.ClientApp,
	targetUser domain.User,
	actorUserID string,
	effect domain.AppUserACLEffect,
	normalizedReason string,
	expiresAt *time.Time,
	now time.Time,
) (UserACLItem, error) {
	acl := domain.AppUserACL{
		AppID:     app.ID,
		UserID:    targetUser.ID,
		Effect:    effect,
		Reason:    normalizedReason,
		ExpiresAt: expiresAt,
		UpdatedBy: strings.TrimSpace(actorUserID),
		UpdatedAt: now,
	}
	if err := st.UpsertAppUserACL(acl); err != nil {
		return UserACLItem{}, err
	}
	_ = st.RevokeRefreshTokensByUserClient(targetUser.ID, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	return UserACLItem{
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

func ApplyUserACLDelete(st store.Store, app domain.ClientApp, targetUserID string, now time.Time) (string, error) {
	uid := strings.TrimSpace(targetUserID)
	if uid == "" {
		return "", fmt.Errorf("user_id is required")
	}
	if err := st.DeleteAppUserACL(app.ID, uid, now); err != nil {
		return "", err
	}
	_ = st.RevokeRefreshTokensByUserClient(uid, app.ClientID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	return uid, nil
}
