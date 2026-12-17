package memory

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func appUserKey(appID, userID string) string {
	return strings.TrimSpace(appID) + ":" + strings.TrimSpace(userID)
}

func (s *MemoryStore) ListOrgGroups(ownerUserID string) ([]domain.OrgGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.OrgGroup, 0)
	for _, group := range s.developerGroups {
		if group.OwnerUserID == ownerUserID {
			items = append(items, group)
		}
	}
	slices.SortFunc(items, func(a, b domain.OrgGroup) int {
		return strings.Compare(a.Name, b.Name)
	})
	return items, nil
}

func (s *MemoryStore) GetOrgGroup(id string) (domain.OrgGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	group, ok := s.developerGroups[id]
	if !ok {
		return domain.OrgGroup{}, ErrNotFound
	}
	return group, nil
}

func (s *MemoryStore) CreateOrgGroup(group domain.OrgGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.developerGroups {
		if existing.OrgID != "" && existing.OrgID == group.OrgID && strings.EqualFold(existing.Name, group.Name) {
			return fmt.Errorf("group name already exists")
		}
		if existing.OrgID == "" && group.OrgID == "" && existing.OwnerUserID == group.OwnerUserID && strings.EqualFold(existing.Name, group.Name) {
			return fmt.Errorf("group name already exists")
		}
	}
	s.developerGroups[group.ID] = group
	if _, ok := s.developerGroupMembers[group.ID]; !ok {
		s.developerGroupMembers[group.ID] = map[string]time.Time{}
	}
	return nil
}

func (s *MemoryStore) UpdateOrgGroup(group domain.OrgGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.developerGroups[group.ID]; !ok {
		return ErrNotFound
	}
	for id, existing := range s.developerGroups {
		if id == group.ID {
			continue
		}
		if existing.OrgID != "" && existing.OrgID == group.OrgID && strings.EqualFold(existing.Name, group.Name) {
			return fmt.Errorf("group name already exists")
		}
		if existing.OrgID == "" && group.OrgID == "" && existing.OwnerUserID == group.OwnerUserID && strings.EqualFold(existing.Name, group.Name) {
			return fmt.Errorf("group name already exists")
		}
	}
	s.developerGroups[group.ID] = group
	return nil
}

func (s *MemoryStore) DeleteOrgGroup(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.developerGroups, id)
	delete(s.developerGroupMembers, id)
	for appID, bindings := range s.appGroupBindings {
		delete(bindings, id)
		if len(bindings) == 0 {
			delete(s.appGroupBindings, appID)
		}
	}
	for dk, d := range s.orgDelegations {
		if d.ResourceType == domain.OrgResourceTypeGroup && d.ResourceID == id {
			delete(s.orgDelegations, dk)
		}
	}
	for bk, b := range s.roleBindings {
		if b.SubjectType == domain.RoleSubjectGroup && b.SubjectID == id {
			delete(s.roleBindings, bk)
		}
	}
	for bk, b := range s.appRoleBindings {
		if b.SubjectType == domain.AppRoleSubjectGroup && b.SubjectID == id {
			delete(s.appRoleBindings, bk)
		}
	}
	return nil
}

func (s *MemoryStore) ListOrgGroupMembers(groupID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := s.developerGroupMembers[groupID]
	items := make([]string, 0, len(set))
	for userID := range set {
		items = append(items, userID)
	}
	slices.Sort(items)
	return items, nil
}

func (s *MemoryStore) ListUserGroupsByOwner(ownerUserID, userID string) ([]domain.OrgGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.OrgGroup, 0)
	for groupID, group := range s.developerGroups {
		if group.OwnerUserID != ownerUserID {
			continue
		}
		if members, ok := s.developerGroupMembers[groupID]; ok {
			if _, ok := members[userID]; ok {
				items = append(items, group)
			}
		}
	}
	slices.SortFunc(items, func(a, b domain.OrgGroup) int {
		return strings.Compare(a.Name, b.Name)
	})
	return items, nil
}

func (s *MemoryStore) ListAppGroupBindings(appID string) ([]domain.AppGroupBinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	app, appExists := s.apps[appID]
	bindings := s.appGroupBindings[appID]
	items := make([]domain.AppGroupBinding, 0, len(bindings))
	for _, binding := range bindings {
		group, ok := s.developerGroups[binding.GroupID]
		if !ok {
			continue
		}
		if appExists {
			if app.OrgID != "" && group.OrgID != app.OrgID {
				continue
			}
			if app.OrgID == "" && (group.OrgID != "" || group.OwnerUserID != app.OwnerUserID) {
				continue
			}
		}
		binding.GroupName = group.Name
		items = append(items, binding)
	}
	slices.SortFunc(items, func(a, b domain.AppGroupBinding) int {
		return strings.Compare(a.GroupName, b.GroupName)
	})
	return items, nil
}

func (s *MemoryStore) ReplaceAppGroupBindings(appID string, groupIDs []string, createdAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	app, ok := s.apps[appID]
	if !ok {
		return ErrNotFound
	}
	next := map[string]domain.AppGroupBinding{}
	for _, groupID := range groupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" {
			continue
		}
		group, exists := s.developerGroups[groupID]
		if !exists {
			return fmt.Errorf("group not found")
		}
		if app.OrgID != "" {
			if group.OrgID != app.OrgID {
				return fmt.Errorf("group does not belong to organization")
			}
		} else {
			if group.OrgID != "" || group.OwnerUserID != app.OwnerUserID {
				return fmt.Errorf("group does not belong to owner")
			}
		}
		next[groupID] = domain.AppGroupBinding{
			AppID:     appID,
			GroupID:   groupID,
			CreatedAt: createdAt,
		}
	}
	s.appGroupBindings[appID] = next
	return nil
}

func (s *MemoryStore) ListAppIDsByGroup(groupID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]string, 0)
	for appID, bindings := range s.appGroupBindings {
		if _, ok := bindings[groupID]; ok {
			items = append(items, appID)
		}
	}
	slices.Sort(items)
	return items, nil
}

func (s *MemoryStore) GetActiveAppUserBan(appID, userID string, now time.Time) (domain.AppUserBan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ban, ok := s.appUserBans[appUserKey(appID, userID)]
	if !ok {
		return domain.AppUserBan{}, ErrNotFound
	}
	if ban.ExpiresAt != nil && ban.ExpiresAt.Before(now) {
		return domain.AppUserBan{}, ErrNotFound
	}
	return ban, nil
}

func (s *MemoryStore) ListAppUserACLs(appID string) ([]domain.AppUserACL, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.AppUserACL, 0)
	for _, acl := range s.appUserACLs {
		if acl.AppID == appID {
			items = append(items, acl)
		}
	}
	slices.SortFunc(items, func(a, b domain.AppUserACL) int {
		if b.UpdatedAt.After(a.UpdatedAt) {
			return 1
		}
		if a.UpdatedAt.After(b.UpdatedAt) {
			return -1
		}
		return strings.Compare(a.UserID, b.UserID)
	})
	return items, nil
}

func (s *MemoryStore) GetActiveAppUserACL(appID, userID string, now time.Time) (domain.AppUserACL, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	acl, ok := s.appUserACLs[appUserKey(appID, userID)]
	if !ok || acl.Effect == "" {
		return domain.AppUserACL{}, ErrNotFound
	}
	if acl.ExpiresAt != nil && !acl.ExpiresAt.After(now) {
		return domain.AppUserACL{}, ErrNotFound
	}
	return acl, nil
}

func (s *MemoryStore) UpsertAppUserACL(acl domain.AppUserACL) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := acl.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	acl.UpdatedAt = now
	key := appUserKey(acl.AppID, acl.UserID)
	s.appUserACLs[key] = acl
	if acl.Effect == domain.AppUserACLEffectDeny {
		s.appUserBans[key] = domain.AppUserBan{
			ID:        "acl_deny",
			AppID:     acl.AppID,
			UserID:    acl.UserID,
			Reason:    acl.Reason,
			ExpiresAt: acl.ExpiresAt,
			CreatedAt: now,
			UpdatedAt: now,
		}
	} else {
		delete(s.appUserBans, key)
	}
	ver := s.appUserAccessVersions[key]
	if ver.Version <= 1 {
		ver = domain.AppUserAccessVersion{AppID: acl.AppID, UserID: acl.UserID, Version: 2, UpdatedAt: now}
	} else {
		ver.Version++
		ver.UpdatedAt = now
	}
	s.appUserAccessVersions[key] = ver
	return nil
}

func (s *MemoryStore) DeleteAppUserACL(appID, userID string, updatedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	key := appUserKey(appID, userID)
	delete(s.appUserACLs, key)
	delete(s.appUserBans, key)
	ver := s.appUserAccessVersions[key]
	if ver.Version <= 1 {
		ver = domain.AppUserAccessVersion{AppID: appID, UserID: userID, Version: 2, UpdatedAt: updatedAt}
	} else {
		ver.Version++
		ver.UpdatedAt = updatedAt
	}
	s.appUserAccessVersions[key] = ver
	return nil
}

func (s *MemoryStore) GetAppUserAccessVersion(appID, userID string) (domain.AppUserAccessVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.appUserAccessVersions[appUserKey(appID, userID)]
	if !ok {
		return domain.AppUserAccessVersion{}, ErrNotFound
	}
	return item, nil
}

func (s *MemoryStore) BumpAppUserAccessVersion(appID, userID string, updatedAt time.Time) (domain.AppUserAccessVersion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := appUserKey(appID, userID)
	item, ok := s.appUserAccessVersions[key]
	if !ok {
		item = domain.AppUserAccessVersion{
			AppID:   appID,
			UserID:  userID,
			Version: 2,
		}
	} else {
		item.Version++
	}
	item.UpdatedAt = updatedAt
	s.appUserAccessVersions[key] = item
	return item, nil
}

func (s *MemoryStore) BatchBumpAppUsersAccessVersion(appIDs, userIDs []string, updatedAt time.Time) error {
	for _, appID := range appIDs {
		for _, userID := range userIDs {
			if _, err := s.BumpAppUserAccessVersion(appID, userID, updatedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *MemoryStore) AppendOrgAccessLog(log domain.OrgAccessLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.developerAccessLogs = append([]domain.OrgAccessLog{log}, s.developerAccessLogs...)
	return nil
}

func (s *MemoryStore) ListAllOrgAccessLogsPaginated(includeDeleted bool, page, pageSize int) ([]domain.OrgAccessLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	items := make([]domain.OrgAccessLog, 0, len(s.developerAccessLogs))
	for _, log := range s.developerAccessLogs {
		if !includeDeleted && log.DeletedAt != nil {
			continue
		}
		items = append(items, log)
	}
	slices.SortFunc(items, func(a, b domain.OrgAccessLog) int {
		if b.CreatedAt.After(a.CreatedAt) {
			return 1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return -1
		}
		return 0
	})
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgAccessLog{}, total, nil
	}
	if start < 0 {
		start = 0
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return append([]domain.OrgAccessLog{}, items[start:end]...), total, nil
}

func (s *MemoryStore) HardDeleteOrgAccessLogs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idSet := map[string]struct{}{}
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	filtered := s.developerAccessLogs[:0]
	for _, log := range s.developerAccessLogs {
		if _, ok := idSet[log.ID]; ok {
			continue
		}
		filtered = append(filtered, log)
	}
	s.developerAccessLogs = filtered
	return nil
}
