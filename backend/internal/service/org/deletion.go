package org

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

const OrgDeletionCoolingOffPeriod = 7 * 24 * time.Hour

type OrgDeletionCheck struct {
	CanDelete           bool       `json:"can_delete"`
	IsOwner             bool       `json:"is_owner"`
	AppCount            int        `json:"app_count"`
	OtherMemberCount    int        `json:"other_member_count"`
	DeletionRequestedAt *time.Time `json:"deletion_requested_at,omitempty"`
	DeletionScheduledAt *time.Time `json:"deletion_scheduled_at,omitempty"`
}

func (s *Service) GetOrganizationDeletionCheck(orgID, actorUserID string) (OrgDeletionCheck, error) {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return OrgDeletionCheck{}, err
	}
	return s.evaluateOrganizationDeletionCheck(orgItem, actorUserID)
}

func (s *Service) evaluateOrganizationDeletionCheck(orgItem domain.Organization, actorUserID string) (OrgDeletionCheck, error) {
	apps := s.store.ListAppsByOrg(orgItem.ID)
	_, totalMembers, err := s.store.ListOrgMembers(orgItem.ID, 1, 1, "", "", "")
	if err != nil {
		return OrgDeletionCheck{}, err
	}
	otherCount := totalMembers
	if ownerID := strings.TrimSpace(orgItem.OwnerUserID); ownerID != "" && totalMembers > 0 {
		matched, filterErr := s.store.FilterOrgMemberUserIDs(orgItem.ID, []string{ownerID})
		if filterErr != nil {
			return OrgDeletionCheck{}, filterErr
		}
		if len(matched) > 0 {
			otherCount = totalMembers - 1
		}
	}
	if otherCount < 0 {
		otherCount = 0
	}

	isOwner := strings.TrimSpace(actorUserID) != "" && orgItem.OwnerUserID == actorUserID
	canDelete := isOwner && len(apps) == 0 && otherCount == 0 && orgItem.DeletionScheduledAt == nil

	return OrgDeletionCheck{
		CanDelete:           canDelete,
		IsOwner:             isOwner,
		AppCount:            len(apps),
		OtherMemberCount:    otherCount,
		DeletionRequestedAt: orgItem.DeletionRequestedAt,
		DeletionScheduledAt: orgItem.DeletionScheduledAt,
	}, nil
}

func (s *Service) RequestOrganizationDeletion(orgID, actorUserID, confirmName string) (domain.Organization, error) {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	if orgItem.OwnerUserID != actorUserID {
		return domain.Organization{}, fmt.Errorf("only organization owner can delete organization")
	}
	if orgItem.DeletionScheduledAt != nil {
		return domain.Organization{}, fmt.Errorf("organization deletion is already scheduled")
	}

	trimmedConfirm := strings.TrimSpace(confirmName)
	if trimmedConfirm == "" ||
		(!strings.EqualFold(trimmedConfirm, strings.TrimSpace(orgItem.Name)) &&
			!strings.EqualFold(trimmedConfirm, strings.TrimSpace(orgItem.Slug))) {
		return domain.Organization{}, fmt.Errorf("organization confirmation name does not match")
	}

	check, err := s.evaluateOrganizationDeletionCheck(orgItem, actorUserID)
	if err != nil {
		return domain.Organization{}, err
	}
	if check.AppCount > 0 {
		return domain.Organization{}, fmt.Errorf("cannot delete organization while applications still exist")
	}
	if check.OtherMemberCount > 0 {
		return domain.Organization{}, fmt.Errorf("cannot delete organization while other members still exist")
	}

	now := time.Now().UTC()
	scheduled := now.Add(OrgDeletionCoolingOffPeriod)
	orgItem.DeletionRequestedAt = &now
	orgItem.DeletionScheduledAt = &scheduled
	orgItem.UpdatedAt = now
	if err := s.store.UpdateOrganization(orgItem); err != nil {
		return domain.Organization{}, err
	}
	_ = s.store.RevokePendingOrgInvitationsByOrg(orgID)
	return orgItem, nil
}

func (s *Service) CancelOrganizationDeletion(orgID, actorUserID string) (domain.Organization, error) {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	if orgItem.OwnerUserID != actorUserID {
		return domain.Organization{}, fmt.Errorf("only organization owner can delete organization")
	}
	if orgItem.DeletionScheduledAt == nil {
		return domain.Organization{}, fmt.Errorf("organization is not scheduled for deletion")
	}
	orgItem.DeletionRequestedAt = nil
	orgItem.DeletionScheduledAt = nil
	orgItem.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateOrganization(orgItem); err != nil {
		return domain.Organization{}, err
	}
	_ = s.store.RevokePendingOrgInvitationsByOrg(orgID)
	return orgItem, nil
}

func (s *Service) CleanupExpiredDeletionRequests() error {
	now := time.Now().UTC()
	orgs, err := s.store.ListOrganizationsScheduledForDeletion(now)
	if err != nil {
		return err
	}
	for _, orgItem := range orgs {
		check, chkErr := s.evaluateOrganizationDeletionCheck(orgItem, orgItem.OwnerUserID)
		if chkErr != nil || check.AppCount > 0 || check.OtherMemberCount > 0 {
			continue
		}
		_ = s.DeleteOrganization(orgItem.ID)
	}
	return nil
}

func (s *Service) ensureNotScheduledForDeletion(orgID string) error {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return err
	}
	if orgItem.DeletionScheduledAt != nil {
		return fmt.Errorf("organization is scheduled for deletion")
	}
	return nil
}
