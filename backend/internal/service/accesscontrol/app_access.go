package accesscontrol

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"sort"
	"strings"
	"time"
)

func (s *Service) ListAppAccessViews(ownerUserID string) ([]AppAccessView, error) {
	apps := s.deps.Store.ListAppsByOwner(ownerUserID)
	items := make([]AppAccessView, 0, len(apps))
	for _, app := range apps {
		bindings, err := s.deps.Store.ListAppGroupBindings(app.ID)
		if err != nil {
			return nil, err
		}
		groupIDs := make([]string, 0, len(bindings))
		for _, binding := range bindings {
			groupIDs = append(groupIDs, binding.GroupID)
		}
		sort.Strings(groupIDs)
		items = append(items, AppAccessView{
			AppID:         app.ID,
			ClientID:      app.ClientID,
			Name:          app.Name,
			Status:        string(app.Status),
			BoundGroupIDs: groupIDs,
		})
	}
	return items, nil
}

func (s *Service) UpdateAppBindings(ownerUserID, actorID, appID string, groupIDs []string) error {
	app, err := s.assertDeveloperOwnsApp(ownerUserID, appID)
	if err != nil {
		return err
	}
	if err := s.assertDeveloperOwnsGroups(ownerUserID, groupIDs); err != nil {
		return err
	}
	now := time.Now().UTC()
	if err := s.deps.Store.ReplaceAppGroupBindings(appID, groupIDs, now); err != nil {
		return err
	}
	_ = s.deps.Store.BumpAppsAccessEpoch([]string{appID}, now)
	managedUserIDs, err := s.listManagedUserIDsForApp(ownerUserID, appID)
	if err != nil {
		return err
	}
	if len(managedUserIDs) > 0 {
		_ = s.deps.Store.BatchRevokeRefreshTokensForClientsAndUsers([]string{app.ClientID}, managedUserIDs)
	}
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.app.group_bindings.update", "app", appID, appID, "", "", map[string]any{
		"group_ids": groupIDs,
		"client_id": app.ClientID,
	})
	return nil
}

func (s *Service) BanAppUser(ownerUserID, actorID, appID, userID, reason string, expiresAt *time.Time) (domain.AppUserBan, error) {
	app, err := s.assertDeveloperOwnsApp(ownerUserID, appID)
	if err != nil {
		return domain.AppUserBan{}, err
	}
	if err := s.ensureManagedUserVisible(ownerUserID, userID); err != nil {
		return domain.AppUserBan{}, err
	}
	now := time.Now().UTC()
	ban := domain.AppUserBan{
		ID:        uuid.NewString(),
		AppID:     appID,
		UserID:    userID,
		Reason:    strings.TrimSpace(reason),
		ExpiresAt: expiresAt,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.deps.Store.CreateOrUpdateAppUserBan(ban); err != nil {
		return domain.AppUserBan{}, err
	}
	if _, err := s.deps.Store.BumpAppUserAccessVersion(appID, userID, now); err != nil {
		return domain.AppUserBan{}, err
	}
	if err := s.deps.Store.RevokeRefreshTokensByUserClient(userID, app.ClientID); err != nil {
		return domain.AppUserBan{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.app.user_ban.create", "ban", ban.ID, appID, userID, "", map[string]any{
		"reason":     ban.Reason,
		"expires_at": ban.ExpiresAt,
		"client_id":  app.ClientID,
	})
	return ban, nil
}

func (s *Service) UnbanAppUser(ownerUserID, actorID, appID, userID string) error {
	app, err := s.assertDeveloperOwnsApp(ownerUserID, appID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if err := s.deps.Store.DeleteAppUserBan(appID, userID); err != nil {
		return err
	}
	if _, err := s.deps.Store.BumpAppUserAccessVersion(appID, userID, now); err != nil {
		return err
	}
	if err := s.deps.Store.RevokeRefreshTokensByUserClient(userID, app.ClientID); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.app.user_ban.delete", "ban", appID+":"+userID, appID, userID, "", map[string]any{
		"client_id": app.ClientID,
	})
	return nil
}

func (s *Service) ListDeveloperAccessLogs(ownerUserID string) ([]domain.DeveloperAccessLog, error) {
	return s.deps.Store.ListDeveloperAccessLogs(ownerUserID, false)
}

func (s *Service) ListDeveloperAccessLogsPaginated(ownerUserID string, page, pageSize int) (DeveloperAccessLogListResult, error) {
	page, pageSize = normalizeAccessLogPagination(page, pageSize)
	items, total, err := s.deps.Store.ListDeveloperAccessLogsPaginated(ownerUserID, false, page, pageSize)
	if err != nil {
		return DeveloperAccessLogListResult{}, err
	}
	return DeveloperAccessLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) ListAllDeveloperAccessLogs() ([]domain.DeveloperAccessLog, error) {
	return s.deps.Store.ListAllDeveloperAccessLogs(true)
}

func (s *Service) ListAllDeveloperAccessLogsPaginated(page, pageSize int) (DeveloperAccessLogListResult, error) {
	page, pageSize = normalizeAccessLogPagination(page, pageSize)
	items, total, err := s.deps.Store.ListAllDeveloperAccessLogsPaginated(true, page, pageSize)
	if err != nil {
		return DeveloperAccessLogListResult{}, err
	}
	return DeveloperAccessLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) SoftDeleteDeveloperAccessLogs(ownerUserID string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no access logs selected")
	}
	return s.deps.Store.SoftDeleteDeveloperAccessLogs(ownerUserID, ids, time.Now().UTC())
}

func (s *Service) HardDeleteDeveloperAccessLogs(ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no access logs selected")
	}
	return s.deps.Store.HardDeleteDeveloperAccessLogs(ids)
}

func (s *Service) recordDeveloperAccessLog(ownerUserID, actorID, action, targetType, targetID, appID, userID, groupID string, detail map[string]any) {
	_ = s.deps.Store.AppendDeveloperAccessLog(domain.DeveloperAccessLog{
		ID:          uuid.NewString(),
		OwnerUserID: ownerUserID,
		ActorID:     actorID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		AppID:       appID,
		UserID:      userID,
		GroupID:     groupID,
		Detail:      detail,
		CreatedAt:   time.Now().UTC(),
	})
	s.audit.Record(actorID, domain.RoleDeveloper, action, targetID, detail)
}

func maskEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return ""
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	name := parts[0]
	if len(name) <= 2 {
		return name[:1] + "***@" + parts[1]
	}
	return name[:1] + strings.Repeat("*", len(name)-2) + name[len(name)-1:] + "@" + parts[1]
}

func maskPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}
