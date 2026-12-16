package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

type OrgResourceDelegateView struct {
	ID              string                    `json:"id"`
	OrgID           string                    `json:"org_id"`
	ResourceType    domain.OrgResourceType    `json:"resource_type"`
	ResourceID      string                    `json:"resource_id"`
	UserID          string                    `json:"user_id"`
	PermissionLevel domain.OrgDelegationLevel `json:"permission_level"`
	CreatedBy       string                    `json:"created_by"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
	UserEmail       string                    `json:"user_email,omitempty"`
	UserDisplayName string                    `json:"user_display_name,omitempty"`
}

func (s *Service) verifyOrgResourceOwnership(orgID string, resourceType domain.OrgResourceType, resourceID string) error {
	orgID = strings.TrimSpace(orgID)
	resourceID = strings.TrimSpace(resourceID)
	if orgID == "" || resourceID == "" {
		return fmt.Errorf("organization id and resource id are required")
	}
	switch resourceType {
	case domain.OrgResourceTypeApp:
		app, err := s.store.GetApp(resourceID)
		if err != nil || app.OrgID != orgID {
			return fmt.Errorf("application not found in organization")
		}
		return nil
	case domain.OrgResourceTypeGroup:
		grp, err := s.store.GetOrgGroup(resourceID)
		if err != nil || grp.OrgID != orgID {
			return fmt.Errorf("group not found in organization")
		}
		return nil
	default:
		return fmt.Errorf("unsupported resource type")
	}
}

func normalizeDelegationLevel(raw domain.OrgDelegationLevel) (domain.OrgDelegationLevel, error) {
	v := domain.OrgDelegationLevel(strings.ToLower(strings.TrimSpace(string(raw))))
	switch v {
	case "", domain.OrgDelegationLevelManage:
		return domain.OrgDelegationLevelManage, nil
	case domain.OrgDelegationLevelRead:
		return domain.OrgDelegationLevelRead, nil
	default:
		return "", fmt.Errorf("unsupported delegation level; must be read or manage")
	}
}

func (s *Service) ListResourceDelegates(orgID string, resourceType domain.OrgResourceType, resourceID string) ([]OrgResourceDelegateView, error) {
	if err := s.verifyOrgResourceOwnership(orgID, resourceType, resourceID); err != nil {
		return nil, err
	}
	items, err := s.store.ListOrgResourceDelegations(orgID, resourceType, resourceID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(items))
	for _, it := range items {
		if strings.TrimSpace(it.UserID) != "" {
			userIDs = append(userIDs, it.UserID)
		}
	}
	userMap := map[string]domain.User{}
	if len(userIDs) > 0 {
		if fetched, uErr := s.store.GetUsersByIDs(dedupeStrings(userIDs)); uErr == nil {
			userMap = fetched
		}
	}
	out := make([]OrgResourceDelegateView, 0, len(items))
	for _, it := range items {
		u := userMap[it.UserID]
		out = append(out, OrgResourceDelegateView{
			ID:              it.ID,
			OrgID:           it.OrgID,
			ResourceType:    it.ResourceType,
			ResourceID:      it.ResourceID,
			UserID:          it.UserID,
			PermissionLevel: it.PermissionLevel,
			CreatedBy:       it.CreatedBy,
			CreatedAt:       it.CreatedAt,
			UpdatedAt:       it.UpdatedAt,
			UserEmail:       u.Email,
			UserDisplayName: u.DisplayName,
		})
	}
	return out, nil
}

func (s *Service) UpsertResourceDelegate(orgID, actorUserID string, resourceType domain.OrgResourceType, resourceID, targetUserID string, level domain.OrgDelegationLevel) (domain.OrgResourceDelegation, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgResourceDelegation{}, err
	}
	if err := s.verifyOrgResourceOwnership(orgID, resourceType, resourceID); err != nil {
		return domain.OrgResourceDelegation{}, err
	}
	normLevel, err := normalizeDelegationLevel(level)
	if err != nil {
		return domain.OrgResourceDelegation{}, err
	}
	targetUserID = strings.TrimSpace(targetUserID)
	if targetUserID == "" {
		return domain.OrgResourceDelegation{}, fmt.Errorf("user_id is required")
	}
	if _, err := s.GetActiveMember(orgID, targetUserID); err != nil {
		return domain.OrgResourceDelegation{}, fmt.Errorf("target user is not an active member of this organization")
	}
	now := time.Now().UTC()
	item := domain.OrgResourceDelegation{
		ID:              "del_" + uuid.NewString(),
		OrgID:           strings.TrimSpace(orgID),
		ResourceType:    resourceType,
		ResourceID:      strings.TrimSpace(resourceID),
		UserID:          targetUserID,
		PermissionLevel: normLevel,
		CreatedBy:       strings.TrimSpace(actorUserID),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.store.UpsertOrgResourceDelegation(item); err != nil {
		return domain.OrgResourceDelegation{}, err
	}
	s.rbac.InvalidateOrgCache(orgID)
	runtimekv.Default().PublishInvalidation("rbac_org", orgID)
	return item, nil
}

func (s *Service) DeleteResourceDelegate(orgID string, resourceType domain.OrgResourceType, resourceID, targetUserID string) error {
	if err := s.verifyOrgResourceOwnership(orgID, resourceType, resourceID); err != nil {
		return err
	}
	targetUserID = strings.TrimSpace(targetUserID)
	if targetUserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if err := s.store.DeleteOrgResourceDelegation(orgID, resourceType, resourceID, targetUserID); err != nil {
		return err
	}
	s.rbac.InvalidateOrgCache(orgID)
	runtimekv.Default().PublishInvalidation("rbac_org", orgID)
	return nil
}
