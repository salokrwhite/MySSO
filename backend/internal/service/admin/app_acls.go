package admin

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/apps"
)

type AdminAppUserACLItem = apps.UserACLItem

func (s *AdminService) isPlatformSuperAdminUser(user domain.User) bool {
	superRole, err := s.deps.Store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err == nil {
		bindings, bErr := s.deps.Store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{user.ID})
		if bErr == nil {
			for _, b := range bindings {
				if b.RoleID == superRole.ID {
					return true
				}
			}
		}
	}
	if user.Role != domain.RoleAdmin {
		return false
	}
	allBindings, allErr := s.deps.Store.ListRoleBindings(domain.RoleScopePlatform, "")
	return allErr == nil && len(allBindings) == 0
}

func (s *AdminService) ListAppUserACLs(appID string) ([]AdminAppUserACLItem, error) {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return nil, err
	}
	return apps.ListUserACLItems(s.deps.Store, app.ID)
}

func (s *AdminService) UpsertAppUserACL(adminID string, actorIsSuperAdmin bool, appID, identifier string, effect domain.AppUserACLEffect, reason string, expiresAt *time.Time) (AdminAppUserACLItem, error) {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return AdminAppUserACLItem{}, err
	}
	if apps.IsProtectedFirstPartyApp(s.deps, app) {
		return AdminAppUserACLItem{}, fmt.Errorf("first-party built-in application user ACLs cannot be modified")
	}
	now := time.Now().UTC()
	normalizedReason, err := apps.ValidateUserACLInput(effect, reason, expiresAt, now)
	if err != nil {
		return AdminAppUserACLItem{}, err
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
	if effect == domain.AppUserACLEffectDeny && !actorIsSuperAdmin && s.isPlatformSuperAdminUser(targetUser) {
		return AdminAppUserACLItem{}, fmt.Errorf("forbidden: only super administrators can deny application access for a super administrator")
	}
	item, err := apps.ApplyUserACLUpsert(s.deps.Store, app, targetUser, adminID, effect, normalizedReason, expiresAt, now)
	if err != nil {
		return AdminAppUserACLItem{}, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.user_acl.upsert", app.ID, map[string]any{
		"user_id":    targetUser.ID,
		"effect":     string(effect),
		"reason":     normalizedReason,
		"expires_at": expiresAt,
	})
	return item, nil
}

func (s *AdminService) DeleteAppUserACL(adminID, appID, targetUserID string) error {
	app, err := s.deps.Store.GetApp(strings.TrimSpace(appID))
	if err != nil {
		return err
	}
	if apps.IsProtectedFirstPartyApp(s.deps, app) {
		return fmt.Errorf("first-party built-in application user ACLs cannot be modified")
	}
	uid, err := apps.ApplyUserACLDelete(s.deps.Store, app, targetUserID, time.Now().UTC())
	if err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app.user_acl.delete", app.ID, map[string]any{
		"user_id": uid,
	})
	return nil
}
