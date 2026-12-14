package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

const maxGroupResolveIdentifiers = 1000

type OrgGroupWithStats struct {
	domain.DeveloperGroup
	MemberCount   int `json:"member_count"`
	ManagedCount  int `json:"managed_count"`
	PersonalCount int `json:"personal_count"`
}

func (s *Service) ListOrgGroups(orgID string) ([]domain.DeveloperGroup, error) {
	return s.store.ListDeveloperGroupsByOrg(orgID)
}

func (s *Service) ListOrgGroupsWithStats(orgID string) ([]OrgGroupWithStats, error) {
	groups, err := s.store.ListDeveloperGroupsByOrg(orgID)
	if err != nil {
		return nil, err
	}
	statsMap, err := s.store.CountDeveloperGroupMembersByOrg(orgID)
	if err != nil {
		return nil, err
	}
	out := make([]OrgGroupWithStats, 0, len(groups))
	for _, g := range groups {
		st := statsMap[g.ID]
		out = append(out, OrgGroupWithStats{
			DeveloperGroup: g,
			MemberCount:    st.MemberCount,
			ManagedCount:   st.ManagedCount,
			PersonalCount:  st.PersonalCount,
		})
	}
	return out, nil
}

func (s *Service) CreateOrgGroup(orgID, actorUserID, name, description string) (domain.DeveloperGroup, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.DeveloperGroup{}, fmt.Errorf("group name is required")
	}
	now := time.Now().UTC()
	grp := domain.DeveloperGroup{
		ID:          "grp_" + uuid.NewString(),
		OwnerUserID: actorUserID,
		OrgID:       orgID,
		Name:        name,
		Description: strings.TrimSpace(description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateDeveloperGroup(grp); err != nil {
		return domain.DeveloperGroup{}, err
	}
	return grp, nil
}

func (s *Service) UpdateOrgGroup(orgID, groupID, name, description string) (domain.DeveloperGroup, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return domain.DeveloperGroup{}, fmt.Errorf("group not found in organization")
	}
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.Description = strings.TrimSpace(description)
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateDeveloperGroup(existing); err != nil {
		return domain.DeveloperGroup{}, err
	}
	return existing, nil
}

func (s *Service) bumpAndRevokeTokensForGroupUsers(orgID, groupID string, userIDs []string) {
	if len(userIDs) == 0 {
		return
	}
	appIDs, err := s.store.ListAppIDsByGroup(groupID)
	if err != nil || len(appIDs) == 0 {
		return
	}
	now := time.Now().UTC()
	for _, appID := range appIDs {
		app, appErr := s.store.GetApp(appID)
		if appErr != nil || app.OrgID != orgID {
			continue
		}
		for _, uid := range userIDs {
			uid = strings.TrimSpace(uid)
			if uid == "" {
				continue
			}
			_, _ = s.store.BumpAppUserAccessVersion(app.ID, uid, now)
			_ = s.store.RevokeRefreshTokensByUserClient(uid, app.ClientID)
		}
	}
}

func (s *Service) DeleteOrgGroup(orgID, groupID string) error {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("group not found in organization")
	}
	members, _ := s.store.ListDeveloperGroupMembers(groupID)
	appIDs, _ := s.store.ListAppIDsByGroup(groupID)
	if err := s.store.DeleteDeveloperGroup(groupID); err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, appID := range appIDs {
		app, appErr := s.store.GetApp(appID)
		if appErr != nil || app.OrgID != orgID {
			continue
		}
		for _, uid := range members {
			_, _ = s.store.BumpAppUserAccessVersion(app.ID, uid, now)
			_ = s.store.RevokeRefreshTokensByUserClient(uid, app.ClientID)
		}
	}
	return nil
}

func (s *Service) ListOrgGroupMembers(orgID, groupID string) ([]string, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return nil, fmt.Errorf("group not found in organization")
	}
	return s.store.ListDeveloperGroupMembers(groupID)
}

func (s *Service) ListOrgGroupMembersPage(orgID, groupID string, filter domain.OrgGroupMemberFilter) ([]domain.OrgGroupMemberItem, int, domain.OrgGroupMemberSummary, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return nil, 0, domain.OrgGroupMemberSummary{}, fmt.Errorf("group not found in organization")
	}
	items, total, summary, err := s.store.ListOrgGroupMembersPage(orgID, groupID, filter)
	if err != nil {
		return nil, 0, domain.OrgGroupMemberSummary{}, err
	}
	for i := range items {
		depts, _ := s.store.ListOrgMemberDepartments(orgID, items[i].UserID)
		deptIDs := make([]string, 0, len(depts))
		for _, d := range depts {
			deptIDs = append(deptIDs, d.DepartmentID)
		}
		items[i].DepartmentIDs = deptIDs
	}
	return items, total, summary, nil
}

func dedupeStrings(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func (s *Service) BatchAddOrgGroupMembers(orgID, groupID string, userIDs []string, departmentID string, includeSubDepts bool) (int, int, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return 0, 0, fmt.Errorf("group not found in organization")
	}
	candidates := dedupeStrings(userIDs)
	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		deptUsers, err := s.store.ListOrgMemberUserIDsByDepartment(orgID, deptID, includeSubDepts)
		if err != nil {
			return 0, 0, err
		}
		candidates = dedupeStrings(append(candidates, deptUsers...))
	}
	if len(candidates) == 0 {
		return 0, 0, nil
	}
	validIDs, err := s.store.FilterOrgMemberUserIDs(orgID, candidates)
	if err != nil {
		return 0, 0, err
	}
	if len(validIDs) == 0 {
		return 0, len(candidates), nil
	}
	added, err := s.store.BatchAddDeveloperGroupMembers(groupID, validIDs, time.Now().UTC())
	if err != nil {
		return 0, 0, err
	}
	skipped := len(candidates) - added
	if skipped < 0 {
		skipped = 0
	}
	return added, skipped, nil
}

func (s *Service) BatchRemoveOrgGroupMembers(orgID, groupID string, userIDs []string, removeSuspended bool) (int, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return 0, fmt.Errorf("group not found in organization")
	}
	if removeSuspended {
		beforeMembers, _ := s.store.ListDeveloperGroupMembers(groupID)
		removedCount, err := s.store.RemoveSuspendedOrgGroupMembers(orgID, groupID)
		if err != nil {
			return 0, err
		}
		if removedCount > 0 && len(beforeMembers) > 0 {
			s.bumpAndRevokeTokensForGroupUsers(orgID, groupID, beforeMembers)
		}
		return removedCount, nil
	}
	cleaned := dedupeStrings(userIDs)
	if len(cleaned) == 0 {
		return 0, nil
	}
	removedCount, err := s.store.BatchRemoveDeveloperGroupMembers(groupID, cleaned)
	if err != nil {
		return 0, err
	}
	if removedCount > 0 {
		s.bumpAndRevokeTokensForGroupUsers(orgID, groupID, cleaned)
	}
	return removedCount, nil
}

func (s *Service) BatchTransferOrgGroupMembers(orgID, sourceGroupID, targetGroupID string, userIDs []string, mode string) (int, int, int, error) {
	sourceGroupID = strings.TrimSpace(sourceGroupID)
	targetGroupID = strings.TrimSpace(targetGroupID)
	if targetGroupID == "" {
		return 0, 0, 0, fmt.Errorf("target_group_id is required")
	}
	if sourceGroupID == targetGroupID {
		return 0, 0, 0, fmt.Errorf("target group must be different from source group")
	}
	src, err := s.store.GetDeveloperGroup(sourceGroupID)
	if err != nil || src.OrgID != orgID {
		return 0, 0, 0, fmt.Errorf("source group not found in organization")
	}
	dst, err := s.store.GetDeveloperGroup(targetGroupID)
	if err != nil || dst.OrgID != orgID {
		return 0, 0, 0, fmt.Errorf("target group not found in organization")
	}
	cleaned := dedupeStrings(userIDs)
	if len(cleaned) == 0 {
		return 0, 0, 0, nil
	}
	validIDs, err := s.store.FilterOrgMemberUserIDs(orgID, cleaned)
	if err != nil {
		return 0, 0, 0, err
	}
	if len(validIDs) == 0 {
		return 0, len(cleaned), 0, nil
	}
	added, err := s.store.BatchAddDeveloperGroupMembers(targetGroupID, validIDs, time.Now().UTC())
	if err != nil {
		return 0, 0, 0, err
	}
	skipped := len(validIDs) - added
	if skipped < 0 {
		skipped = 0
	}
	removed := 0
	if strings.ToLower(strings.TrimSpace(mode)) != "copy" {
		removed, err = s.store.BatchRemoveDeveloperGroupMembers(sourceGroupID, validIDs)
		if err != nil {
			return added, skipped, 0, err
		}
		if removed > 0 {
			s.bumpAndRevokeTokensForGroupUsers(orgID, sourceGroupID, validIDs)
		}
	}
	return added, skipped, removed, nil
}

func (s *Service) CheckOrgGroupMembership(orgID, groupID string, userIDs []string) ([]string, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return nil, fmt.Errorf("group not found in organization")
	}
	cleaned := dedupeStrings(userIDs)
	if len(cleaned) == 0 {
		return []string{}, nil
	}
	present, err := s.store.ListExistingGroupMemberIDs(groupID, cleaned)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(present))
	for _, uid := range cleaned {
		if present[uid] {
			out = append(out, uid)
		}
	}
	return out, nil
}

func (s *Service) ResolveOrgGroupMemberIdentifiers(orgID, groupID string, identifiers []string) ([]domain.OrgGroupResolveItem, []string, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return nil, nil, fmt.Errorf("group not found in organization")
	}
	cleaned := dedupeStrings(identifiers)
	if len(cleaned) > maxGroupResolveIdentifiers {
		return nil, nil, fmt.Errorf("at most %d identifiers per request", maxGroupResolveIdentifiers)
	}
	if len(cleaned) == 0 {
		return []domain.OrgGroupResolveItem{}, []string{}, nil
	}
	members, err := s.store.FindOrgMembersByIdentifiers(orgID, cleaned)
	if err != nil {
		return nil, nil, err
	}
	userIDs := make([]string, 0, len(members))
	byEmail := make(map[string]domain.OrgMember, len(members))
	byEmpNo := make(map[string]domain.OrgMember, len(members))
	for _, m := range members {
		userIDs = append(userIDs, m.UserID)
		if m.Email != "" {
			byEmail[strings.ToLower(m.Email)] = m
		}
		if m.EmployeeNo != "" {
			byEmpNo[strings.ToLower(m.EmployeeNo)] = m
		}
	}
	inGroup, err := s.store.ListExistingGroupMemberIDs(groupID, userIDs)
	if err != nil {
		return nil, nil, err
	}

	matched := make([]domain.OrgGroupResolveItem, 0, len(members))
	notFound := make([]string, 0)
	seenUsers := make(map[string]struct{}, len(members))
	for _, raw := range cleaned {
		key := strings.ToLower(raw)
		m, ok := byEmail[key]
		if !ok {
			m, ok = byEmpNo[key]
		}
		if !ok {
			notFound = append(notFound, raw)
			continue
		}
		if _, dup := seenUsers[m.UserID]; dup {
			continue
		}
		seenUsers[m.UserID] = struct{}{}
		matched = append(matched, domain.OrgGroupResolveItem{
			Identifier:     raw,
			Member:         m,
			AlreadyInGroup: inGroup[m.UserID],
		})
	}
	return matched, notFound, nil
}

func (s *Service) ReplaceOrgGroupMembers(orgID, groupID string, userIDs []string) error {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("group not found in organization")
	}
	current, err := s.store.ListDeveloperGroupMembers(groupID)
	if err != nil {
		return err
	}
	cleaned := dedupeStrings(userIDs)
	validTarget, err := s.store.FilterOrgMemberUserIDs(orgID, cleaned)
	if err != nil {
		return err
	}
	targetSet := make(map[string]struct{}, len(validTarget))
	for _, uid := range validTarget {
		targetSet[uid] = struct{}{}
	}
	toRemove := make([]string, 0)
	for _, uid := range current {
		if _, keep := targetSet[uid]; !keep {
			toRemove = append(toRemove, uid)
		}
	}
	if _, err := s.store.BatchRemoveDeveloperGroupMembers(groupID, toRemove); err != nil {
		return err
	}
	if len(toRemove) > 0 {
		s.bumpAndRevokeTokensForGroupUsers(orgID, groupID, toRemove)
	}
	if _, err := s.store.BatchAddDeveloperGroupMembers(groupID, validTarget, time.Now().UTC()); err != nil {
		return err
	}
	return nil
}

func (s *Service) ListOrgAccessLogs(orgID string, page, pageSize int) ([]domain.DeveloperAccessLog, int, error) {
	return s.store.ListDeveloperAccessLogsByOrgPaginated(orgID, false, page, pageSize)
}

func (s *Service) ListOrgManagedUsers(orgID string, page, pageSize int, appID, emailKeyword string, groupIDs []string) ([]domain.DeveloperManagedUser, int, error) {
	trimmedAppID := strings.TrimSpace(appID)
	if trimmedAppID != "" {
		app, err := s.store.GetApp(trimmedAppID)
		if err != nil || app.OrgID != orgID {
			return []domain.DeveloperManagedUser{}, 0, nil
		}
	}
	cleanGroups := make([]string, 0, len(groupIDs))
	for _, rawGID := range groupIDs {
		gid := strings.TrimSpace(rawGID)
		if gid == "" {
			continue
		}
		grp, gErr := s.store.GetDeveloperGroup(gid)
		if gErr != nil || grp.OrgID != orgID {
			return []domain.DeveloperManagedUser{}, 0, nil
		}
		cleanGroups = append(cleanGroups, gid)
	}
	return s.store.ListManagedUsersByOrgPaginated(orgID, page, pageSize, trimmedAppID, emailKeyword, cleanGroups, time.Now().UTC())
}
