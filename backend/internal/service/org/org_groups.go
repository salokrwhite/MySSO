package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func (s *Service) ListOrgGroups(orgID string) ([]domain.DeveloperGroup, error) {
	return s.store.ListDeveloperGroupsByOrg(orgID)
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

func (s *Service) DeleteOrgGroup(orgID, groupID string) error {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("group not found in organization")
	}
	return s.store.DeleteDeveloperGroup(groupID)
}

func (s *Service) ListOrgGroupMembers(orgID, groupID string) ([]string, error) {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return nil, fmt.Errorf("group not found in organization")
	}
	return s.store.ListDeveloperGroupMembers(groupID)
}

func (s *Service) ReplaceOrgGroupMembers(orgID, groupID string, userIDs []string) error {
	existing, err := s.store.GetDeveloperGroup(groupID)
	if err != nil || existing.OrgID != orgID {
		return fmt.Errorf("group not found in organization")
	}
	current, _ := s.store.ListDeveloperGroupMembers(groupID)
	targetSet := map[string]struct{}{}
	for _, uid := range userIDs {
		uid = strings.TrimSpace(uid)
		if uid != "" {
			targetSet[uid] = struct{}{}
		}
	}
	for _, uid := range current {
		if _, keep := targetSet[uid]; !keep {
			_ = s.store.RemoveDeveloperGroupMember(groupID, uid)
		}
	}
	for uid := range targetSet {
		_ = s.store.AddDeveloperGroupMember(groupID, uid)
	}
	return nil
}

func (s *Service) ListOrgAccessLogs(orgID string, page, pageSize int) ([]domain.DeveloperAccessLog, int, error) {
	return s.store.ListDeveloperAccessLogsByOrgPaginated(orgID, false, page, pageSize)
}

func (s *Service) ListOrgManagedUsers(orgID string, page, pageSize int, appID, emailKeyword string, groupIDs []string) ([]domain.DeveloperManagedUser, int, error) {
	return s.store.ListManagedUsersByOrgPaginated(orgID, page, pageSize, appID, emailKeyword, groupIDs, time.Now().UTC())
}
