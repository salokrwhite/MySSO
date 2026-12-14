package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *Service) InviteMember(orgID, inviterUserID, email, roleID, departmentID string) (domain.OrgInvitation, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgInvitation{}, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return domain.OrgInvitation{}, fmt.Errorf("valid email is required")
	}
	org, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.OrgInvitation{}, err
	}
	existingUser, findErr := s.store.FindUserByEmail(email)
	if findErr != nil {
		return domain.OrgInvitation{}, fmt.Errorf("user with this email does not exist")
	}
	if existingUser.AccountType == domain.AccountTypeManaged && existingUser.HomeOrgID != orgID {
		return domain.OrgInvitation{}, fmt.Errorf("managed account belonging to another organization cannot be invited")
	}
	if _, mErr := s.store.GetOrgMember(orgID, existingUser.ID); mErr == nil {
		return domain.OrgInvitation{}, fmt.Errorf("user is already a member of this organization")
	}
	if roleID == "" {
		_, memberRoleID, _ := s.rbac.EnsureBuiltinOrgRoles(orgID)
		roleID = memberRoleID
	}
	now := time.Now().UTC()
	inv := domain.OrgInvitation{
		ID:            "inv_" + uuid.NewString(),
		OrgID:         orgID,
		OrgName:       org.Name,
		OrgSlug:       org.Slug,
		OrgLogoURL:    org.LogoURL,
		Email:         email,
		InviterUserID: inviterUserID,
		RoleID:        roleID,
		DepartmentID:  strings.TrimSpace(departmentID),
		Token:         generateSecureToken(24),
		Status:        domain.OrgInvitationPending,
		ExpiresAt:     now.Add(7 * 24 * time.Hour),
		CreatedAt:     now,
	}
	if err := s.store.CreateOrgInvitation(inv); err != nil {
		return domain.OrgInvitation{}, err
	}
	return inv, nil
}

func (s *Service) ListInvitationsByOrg(orgID string) ([]domain.OrgInvitation, error) {
	return s.store.ListOrgInvitationsByOrg(orgID)
}

func (s *Service) ListInvitationsByOrgPaged(orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	return s.store.ListOrgInvitationsByOrgPaged(orgID, page, pageSize)
}

func (s *Service) ListPendingInvitationsForUser(email string) ([]domain.OrgInvitation, error) {
	return s.store.ListPendingOrgInvitationsByEmail(email)
}

func (s *Service) RevokeInvitation(orgID, invID string) error {
	invitations, err := s.store.ListOrgInvitationsByOrg(orgID)
	if err != nil {
		return err
	}
	for _, inv := range invitations {
		if inv.ID == invID {
			return s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationRevoked, nil)
		}
	}
	return store.ErrNotFound
}

func (s *Service) DeleteInvitation(orgID, invID string) error {
	return s.store.DeleteOrgInvitation(orgID, strings.TrimSpace(invID))
}

func (s *Service) BatchDeleteInvitations(orgID string, ids []string) (int64, error) {
	seen := make(map[string]struct{}, len(ids))
	cleaned := make([]string, 0, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		cleaned = append(cleaned, id)
	}
	if len(cleaned) == 0 {
		return 0, fmt.Errorf("at least one invitation id is required")
	}
	if len(cleaned) > 200 {
		return 0, fmt.Errorf("at most 200 invitations can be deleted at once")
	}
	return s.store.BatchDeleteOrgInvitations(orgID, cleaned)
}

func (s *Service) AcceptInvitation(token string, user domain.User) (domain.Organization, error) {
	inv, err := s.store.GetOrgInvitationByToken(strings.TrimSpace(token))
	if err != nil {
		return domain.Organization{}, fmt.Errorf("invitation not found")
	}
	if inv.Status != domain.OrgInvitationPending {
		return domain.Organization{}, fmt.Errorf("invitation is no longer pending")
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		_ = s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationExpired, nil)
		return domain.Organization{}, fmt.Errorf("invitation expired")
	}
	if strings.ToLower(strings.TrimSpace(user.Email)) != strings.ToLower(strings.TrimSpace(inv.Email)) {
		return domain.Organization{}, fmt.Errorf("invitation email does not match current account")
	}
	if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID != inv.OrgID {
		return domain.Organization{}, fmt.Errorf("managed account cannot join another organization")
	}

	org, err := s.store.GetOrganization(inv.OrgID)
	if err != nil || org.Status != domain.OrgStatusActive {
		return domain.Organization{}, fmt.Errorf("organization is not active")
	}

	now := time.Now().UTC()
	member := domain.OrgMember{
		ID:        "om_" + uuid.NewString(),
		OrgID:     org.ID,
		UserID:    user.ID,
		Status:    domain.OrgMemberActive,
		JoinedAt:  now,
		UpdatedAt: now,
	}
	if err := s.store.UpsertOrgMember(member); err != nil {
		return domain.Organization{}, err
	}
	roleID := inv.RoleID
	if roleID == "" {
		_, memberRoleID, _ := s.rbac.EnsureBuiltinOrgRoles(org.ID)
		roleID = memberRoleID
	}
	if roleID != "" {
		_, _ = s.rbac.BindRole(domain.RoleScopeOrg, org.ID, domain.RoleSubjectUser, user.ID, roleID)
	}
	if inv.DepartmentID != "" {
		_ = s.store.ReplaceOrgMemberDepartments(org.ID, user.ID, []string{inv.DepartmentID}, inv.DepartmentID, now)
	}
	if err := s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationAccepted, &now); err != nil {
		return domain.Organization{}, err
	}
	return org, nil
}

func (s *Service) DeclineInvitation(token string, user domain.User) error {
	inv, err := s.store.GetOrgInvitationByToken(strings.TrimSpace(token))
	if err != nil {
		return fmt.Errorf("invitation not found")
	}
	if strings.ToLower(strings.TrimSpace(user.Email)) != strings.ToLower(strings.TrimSpace(inv.Email)) {
		return fmt.Errorf("invitation email does not match current account")
	}
	return s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationRevoked, nil)
}
