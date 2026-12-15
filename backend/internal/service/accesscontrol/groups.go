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

func (s *Service) ListDeveloperGroups(ownerUserID string) ([]DeveloperGroupView, error) {
	groups, err := s.deps.Store.ListDeveloperGroups(ownerUserID)
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return []DeveloperGroupView{}, nil
	}
	memberCounts, err := s.deps.Store.CountDeveloperGroupMembersByOwner(ownerUserID)
	if err != nil {
		return nil, err
	}
	groupIDs := make([]string, 0, len(groups))
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID)
	}
	appsByGroup, err := s.deps.Store.ListAppIDsByGroups(groupIDs)
	if err != nil {
		return nil, err
	}
	items := make([]DeveloperGroupView, 0, len(groups))
	for _, group := range groups {
		appIDs := appsByGroup[group.ID]
		if appIDs == nil {
			appIDs = []string{}
		}
		items = append(items, DeveloperGroupView{
			DeveloperGroup: group,
			MemberCount:    memberCounts[group.ID],
			BoundAppIDs:    appIDs,
			BoundAppCount:  len(appIDs),
		})
	}
	return items, nil
}

func (s *Service) CreateDeveloperGroup(ownerUserID, actorID, name, description string) (domain.DeveloperGroup, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return domain.DeveloperGroup{}, fmt.Errorf("group name is required")
	}
	now := time.Now().UTC()
	group := domain.DeveloperGroup{
		ID:          uuid.NewString(),
		OwnerUserID: ownerUserID,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.deps.Store.CreateDeveloperGroup(group); err != nil {
		return domain.DeveloperGroup{}, err
	}
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.group.create", "group", group.ID, "", "", group.ID, map[string]any{
		"name":        group.Name,
		"description": group.Description,
	})
	return group, nil
}

func (s *Service) UpdateDeveloperGroup(ownerUserID, actorID, groupID, name, description string) (domain.DeveloperGroup, error) {
	group, err := s.deps.Store.GetDeveloperGroup(groupID)
	if err != nil {
		return domain.DeveloperGroup{}, err
	}
	if group.OwnerUserID != ownerUserID {
		return domain.DeveloperGroup{}, fmt.Errorf("forbidden")
	}
	group.Name = strings.TrimSpace(name)
	group.Description = strings.TrimSpace(description)
	group.UpdatedAt = time.Now().UTC()
	if group.Name == "" {
		return domain.DeveloperGroup{}, fmt.Errorf("group name is required")
	}
	if err := s.deps.Store.UpdateDeveloperGroup(group); err != nil {
		return domain.DeveloperGroup{}, err
	}
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.group.update", "group", group.ID, "", "", group.ID, map[string]any{
		"name":        group.Name,
		"description": group.Description,
	})
	return group, nil
}

func (s *Service) DeleteDeveloperGroup(ownerUserID, actorID, groupID string) error {
	group, err := s.deps.Store.GetDeveloperGroup(groupID)
	if err != nil {
		return err
	}
	if group.OwnerUserID != ownerUserID {
		return fmt.Errorf("forbidden")
	}
	appIDs, _ := s.deps.Store.ListAppIDsByGroup(groupID)
	if err := s.deps.Store.DeleteDeveloperGroup(groupID); err != nil {
		return err
	}
	if len(appIDs) > 0 {
		_ = s.deps.Store.BumpAppsAccessEpoch(appIDs, time.Now().UTC())
		for _, appID := range appIDs {
			if app, aErr := s.deps.Store.GetApp(appID); aErr == nil && app.ClientID != "" {
				runtimekv.Default().PublishInvalidation("gateway_app", app.ClientID)
			}
		}
	}
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.group.delete", "group", groupID, "", "", groupID, map[string]any{
		"name": group.Name,
	})
	return nil
}

func (s *Service) ListManagedUsers(ownerUserID string) ([]domain.DeveloperManagedUser, error) {
	summaries, apps, err := s.buildManagedUserSummaries(ownerUserID, "")
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	items := make([]domain.DeveloperManagedUser, 0, len(summaries))
	for _, summary := range summaries {
		account, err := s.deps.Store.GetUser(summary.UserID)
		if err != nil {
			continue
		}
		item := domain.DeveloperManagedUser{
			UserID:           account.ID,
			DisplayName:      strings.TrimSpace(account.DisplayName),
			MaskedEmail:      strings.TrimSpace(account.Email),
			MaskedPhone:      maskPhone(account.Phone),
			LastAuthorizedAt: summary.LastAuthorizedAt,
			AuthorizedApps:   summary.AuthorizedApps,
			GroupIDs:         []string{},
			GroupNames:       []string{},
			AppBans:          []domain.AppUserBan{},
		}
		groups, err := s.deps.Store.ListUserGroupsByOwner(ownerUserID, summary.UserID)
		if err != nil {
			return nil, err
		}
		for _, group := range groups {
			item.GroupIDs = append(item.GroupIDs, group.ID)
			item.GroupNames = append(item.GroupNames, group.Name)
		}
		sort.Strings(item.GroupNames)
		for _, app := range apps {
			if ban, err := s.deps.Store.GetActiveAppUserBan(app.ID, summary.UserID, now); err == nil {
				item.AppBans = append(item.AppBans, ban)
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func normalizeManagedUserPagination(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	switch pageSize {
	case 10, 20, 50, 100:
	default:
		pageSize = 10
	}
	return page, pageSize
}

func normalizeAccessLogPagination(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	switch pageSize {
	case 10, 20, 50, 100:
	default:
		pageSize = 10
	}
	return page, pageSize
}

func (s *Service) buildManagedUserSummaries(ownerUserID, appID string) ([]managedUserSummary, []domain.ClientApp, error) {
	apps := s.deps.Store.ListAppsByOwner(ownerUserID)
	relevantApps := apps
	if strings.TrimSpace(appID) != "" {
		app, err := s.assertDeveloperOwnsApp(ownerUserID, appID)
		if err != nil {
			return nil, nil, err
		}
		relevantApps = []domain.ClientApp{app}
	}

	userByID := map[string]*managedUserSummary{}
	for _, app := range relevantApps {
		consents, err := s.deps.Store.ListConsentsByClientID(app.ClientID, true)
		if err != nil {
			return nil, nil, err
		}
		for _, consent := range consents {
			user, ok := userByID[consent.UserID]
			if !ok {
				user = &managedUserSummary{UserID: consent.UserID}
				userByID[consent.UserID] = user
			}
			if consent.CreatedAt.After(user.LastAuthorizedAt) {
				user.LastAuthorizedAt = consent.CreatedAt
			}
			updated := false
			for index := range user.AuthorizedApps {
				if user.AuthorizedApps[index].AppID == app.ID {
					if consent.CreatedAt.After(user.AuthorizedApps[index].LastAuthorizedAt) {
						user.AuthorizedApps[index].LastAuthorizedAt = consent.CreatedAt
					}
					updated = true
					break
				}
			}
			if !updated {
				user.AuthorizedApps = append(user.AuthorizedApps, domain.DeveloperManagedUserAuthorizedApp{
					AppID:            app.ID,
					ClientID:         app.ClientID,
					AppName:          app.Name,
					LastAuthorizedAt: consent.CreatedAt,
				})
			}
		}
	}

	items := make([]managedUserSummary, 0, len(userByID))
	for _, item := range userByID {
		sort.Slice(item.AuthorizedApps, func(i, j int) bool {
			return item.AuthorizedApps[i].LastAuthorizedAt.After(item.AuthorizedApps[j].LastAuthorizedAt)
		})
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].LastAuthorizedAt.After(items[j].LastAuthorizedAt)
	})
	return items, apps, nil
}

func (s *Service) ListManagedUsersPaginated(ownerUserID string, page, pageSize int, appID, emailKeyword string, groupIDs []string) (ManagedUserListResult, error) {
	page, pageSize = normalizeManagedUserPagination(page, pageSize)
	if err := s.assertDeveloperOwnsGroups(ownerUserID, groupIDs); err != nil {
		return ManagedUserListResult{}, err
	}
	items, total, err := s.deps.Store.ListManagedUsersPaginated(
		ownerUserID,
		page,
		pageSize,
		strings.TrimSpace(appID),
		strings.TrimSpace(emailKeyword),
		groupIDs,
		time.Now().UTC(),
	)
	if err != nil {
		return ManagedUserListResult{}, err
	}
	return ManagedUserListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) ensureManagedUserVisible(ownerUserID, userID string) error {
	visible, err := s.deps.Store.HasManagedUser(ownerUserID, strings.TrimSpace(userID))
	if err != nil {
		return err
	}
	if visible {
		return nil
	}
	return fmt.Errorf("managed user not found")
}

func (s *Service) UpdateManagedUserGroups(ownerUserID, actorID, userID string, groupIDs []string) error {
	if err := s.ensureManagedUserVisible(ownerUserID, userID); err != nil {
		return err
	}
	if err := s.assertDeveloperOwnsGroups(ownerUserID, groupIDs); err != nil {
		return err
	}
	groups, err := s.deps.Store.ListDeveloperGroups(ownerUserID)
	if err != nil {
		return err
	}
	selected := map[string]struct{}{}
	for _, groupID := range groupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID != "" {
			selected[groupID] = struct{}{}
		}
	}
	affectedAppIDs := map[string]struct{}{}
	for _, group := range groups {
		appIDs, err := s.deps.Store.ListAppIDsByGroup(group.ID)
		if err != nil {
			return err
		}
		for _, appID := range appIDs {
			affectedAppIDs[appID] = struct{}{}
		}
		members, err := s.deps.Store.ListDeveloperGroupMembers(group.ID)
		if err != nil {
			return err
		}
		inGroup := false
		for _, memberID := range members {
			if memberID == userID {
				inGroup = true
				break
			}
		}
		_, shouldBeInGroup := selected[group.ID]
		if shouldBeInGroup && !inGroup {
			if err := s.deps.Store.AddDeveloperGroupMember(group.ID, userID); err != nil {
				return err
			}
		}
		if !shouldBeInGroup && inGroup {
			if err := s.deps.Store.RemoveDeveloperGroupMember(group.ID, userID); err != nil {
				return err
			}
		}
	}
	now := time.Now().UTC()
	for appID := range affectedAppIDs {
		if _, err := s.deps.Store.BumpAppUserAccessVersion(appID, userID, now); err != nil {
			return err
		}
		app, err := s.deps.Store.GetApp(appID)
		if err == nil {
			_ = s.deps.Store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.user.groups.update", "user", userID, "", userID, "", map[string]any{
		"group_ids": groupIDs,
	})
	return nil
}

func (s *Service) BatchUpdateManagedUserGroups(ownerUserID, actorID string, userIDs, groupIDs []string, mode string) error {
	if len(userIDs) == 0 {
		return fmt.Errorf("no managed users selected")
	}
	mode = strings.TrimSpace(strings.ToLower(mode))
	if mode == "" {
		mode = "replace"
	}
	if mode != "append" && mode != "replace" && mode != "remove" {
		return fmt.Errorf("invalid batch update mode")
	}
	normalizedUserIDs := make([]string, 0, len(userIDs))
	userSet := make(map[string]struct{}, len(userIDs))
	for _, userID := range userIDs {
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		if _, exists := userSet[userID]; exists {
			continue
		}
		userSet[userID] = struct{}{}
		normalizedUserIDs = append(normalizedUserIDs, userID)
	}
	if len(normalizedUserIDs) == 0 {
		return fmt.Errorf("no managed users selected")
	}
	for _, userID := range normalizedUserIDs {
		if err := s.ensureManagedUserVisible(ownerUserID, userID); err != nil {
			return err
		}
	}
	if err := s.assertDeveloperOwnsGroups(ownerUserID, groupIDs); err != nil {
		return err
	}
	groups, err := s.deps.Store.ListDeveloperGroups(ownerUserID)
	if err != nil {
		return err
	}
	groupByID := make(map[string]domain.DeveloperGroup, len(groups))
	for _, group := range groups {
		groupByID[group.ID] = group
	}
	selectedGroupIDs := make([]string, 0, len(groupIDs))
	selectedGroupSet := map[string]struct{}{}
	for _, groupID := range groupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" {
			continue
		}
		if _, exists := selectedGroupSet[groupID]; exists {
			continue
		}
		selectedGroupSet[groupID] = struct{}{}
		selectedGroupIDs = append(selectedGroupIDs, groupID)
	}

	affectedAppIDs := map[string]struct{}{}
	groupsToUpdate := groups
	if mode == "append" || mode == "remove" {
		groupsToUpdate = make([]domain.DeveloperGroup, 0, len(selectedGroupIDs))
		for _, groupID := range selectedGroupIDs {
			if group, ok := groupByID[groupID]; ok {
				groupsToUpdate = append(groupsToUpdate, group)
			}
		}
	}
	for _, group := range groupsToUpdate {
		appIDs, err := s.deps.Store.ListAppIDsByGroup(group.ID)
		if err != nil {
			return err
		}
		for _, appID := range appIDs {
			affectedAppIDs[appID] = struct{}{}
		}
		members, err := s.deps.Store.ListDeveloperGroupMembers(group.ID)
		if err != nil {
			return err
		}
		memberSet := make(map[string]struct{}, len(members))
		for _, memberID := range members {
			memberSet[memberID] = struct{}{}
		}
		_, selected := selectedGroupSet[group.ID]
		for _, userID := range normalizedUserIDs {
			_, inGroup := memberSet[userID]
			if mode != "remove" && selected && !inGroup {
				if err := s.deps.Store.AddDeveloperGroupMember(group.ID, userID); err != nil {
					return err
				}
				continue
			}
			if mode == "remove" && selected && inGroup {
				if err := s.deps.Store.RemoveDeveloperGroupMember(group.ID, userID); err != nil {
					return err
				}
				continue
			}
			if mode == "replace" && !selected && inGroup {
				if err := s.deps.Store.RemoveDeveloperGroupMember(group.ID, userID); err != nil {
					return err
				}
			}
		}
	}
	now := time.Now().UTC()
	for appID := range affectedAppIDs {
		app, err := s.deps.Store.GetApp(appID)
		for _, userID := range normalizedUserIDs {
			if _, bumpErr := s.deps.Store.BumpAppUserAccessVersion(appID, userID, now); bumpErr != nil {
				return bumpErr
			}
			if err == nil {
				_ = s.deps.Store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
			}
		}
	}
	for _, userID := range normalizedUserIDs {
		runtimekv.Default().PublishInvalidation("gateway_user", userID)
	}
	s.recordDeveloperAccessLog(ownerUserID, actorID, "developer.user.groups.batch_update", "user_batch", "", "", "", "", map[string]any{
		"user_ids":   normalizedUserIDs,
		"group_ids":  selectedGroupIDs,
		"user_count": len(normalizedUserIDs),
		"mode":       mode,
	})
	return nil
}

func (s *Service) listManagedUserIDsForApp(ownerUserID, appID string) ([]string, error) {
	app, err := s.assertDeveloperOwnsApp(ownerUserID, appID)
	if err != nil {
		return nil, err
	}
	consents, err := s.deps.Store.ListConsentsByClientID(app.ClientID, true)
	if err != nil {
		return nil, err
	}
	userSet := make(map[string]struct{}, len(consents))
	for _, consent := range consents {
		userID := strings.TrimSpace(consent.UserID)
		if userID == "" {
			continue
		}
		userSet[userID] = struct{}{}
	}
	items := make([]string, 0, len(userSet))
	for userID := range userSet {
		items = append(items, userID)
	}
	sort.Strings(items)
	return items, nil
}
