package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store"
)

func (s *Service) InviteMember(orgID, inviterUserID, email, roleID, departmentID string) (domain.OrgInvitation, error) {
	return s.InviteMemberForActor(rbac.SystemActor(), orgID, inviterUserID, email, roleID, departmentID)
}

func (s *Service) InviteMemberForActor(actor rbac.ActorContext, orgID, inviterUserID, email, roleID, departmentID string) (domain.OrgInvitation, error) {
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
	departmentID = strings.TrimSpace(departmentID)
	var targetDepts []string
	if departmentID != "" {
		validDepts, dErr := s.validateOrgDepartmentIDs(orgID, []string{departmentID})
		if dErr != nil {
			return domain.OrgInvitation{}, dErr
		}
		targetDepts = validDepts
	}
	if err := s.requireMemberWriteScope(actor, orgID, "", targetDepts, true); err != nil {
		return domain.OrgInvitation{}, err
	}
	if err := s.requireDepartmentsRolesAssignable(actor, orgID, targetDepts); err != nil {
		return domain.OrgInvitation{}, err
	}
	resolvedRoleID, err := s.resolveAssignableMemberRoleID(actor, orgID, roleID)
	if err != nil {
		return domain.OrgInvitation{}, err
	}
	return s.createValidatedOrgInvitation(org, inviterUserID, email, resolvedRoleID, departmentID)
}

func (s *Service) createValidatedOrgInvitation(org domain.Organization, inviterUserID, email, resolvedRoleID, departmentID string) (domain.OrgInvitation, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return domain.OrgInvitation{}, fmt.Errorf("valid email is required")
	}
	existingUser, findErr := s.store.FindUserByEmail(email)
	if findErr != nil {
		return domain.OrgInvitation{}, fmt.Errorf("user with this email does not exist")
	}
	if existingUser.AccountType == domain.AccountTypeManaged && existingUser.HomeOrgID != org.ID {
		return domain.OrgInvitation{}, fmt.Errorf("managed account belonging to another organization cannot be invited")
	}
	if _, mErr := s.store.GetOrgMember(org.ID, existingUser.ID); mErr == nil {
		return domain.OrgInvitation{}, fmt.Errorf("user is already a member of this organization")
	}

	_ = s.store.RevokePendingOrgInvitationsByEmail(org.ID, email)

	now := time.Now().UTC()
	inv := domain.OrgInvitation{
		ID:            "inv_" + uuid.NewString(),
		OrgID:         org.ID,
		OrgName:       org.Name,
		OrgSlug:       org.Slug,
		OrgLogoURL:    org.LogoURL,
		Email:         email,
		InviterUserID: inviterUserID,
		RoleID:        resolvedRoleID,
		DepartmentID:  departmentID,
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

func (s *Service) ListInvitationsByOrgPaged(orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	return s.store.ListOrgInvitationsByOrgPaged(orgID, page, pageSize)
}

func (s *Service) ListInvitationsByOrgPagedForActor(actor rbac.ActorContext, orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	maskTokens := func(items []domain.OrgInvitation) []domain.OrgInvitation {
		for i := range items {
			items[i].Token = ""
		}
		return items
	}
	if actor.IsOwnerOrSuper || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersRead, domain.PermOrgMembersWrite) == domain.RoleDataScopeAll {
		items, total, err := s.store.ListOrgInvitationsByOrgPaged(orgID, page, pageSize)
		if err != nil {
			return nil, 0, err
		}
		return maskTokens(items), total, nil
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersRead, domain.PermOrgMembersWrite)
	if eff != domain.RoleDataScopeDepartmentAndSub {
		return []domain.OrgInvitation{}, 0, nil
	}
	_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
	if err != nil {
		return nil, 0, err
	}
	if len(allowedDepts) == 0 {
		return []domain.OrgInvitation{}, 0, nil
	}
	allowedDeptIDs := make([]string, 0, len(allowedDepts))
	for did := range allowedDepts {
		allowedDeptIDs = append(allowedDeptIDs, did)
	}
	items, total, err := s.store.ListOrgInvitationsByOrgScopedPaged(orgID, allowedDeptIDs, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return maskTokens(items), total, nil
}

func (s *Service) ListPendingInvitationsForUser(email string) ([]domain.OrgInvitation, error) {
	return s.store.ListPendingOrgInvitationsByEmail(email)
}

func (s *Service) RevokeInvitation(orgID, invID string) error {
	return s.RevokeInvitationForActor(rbac.SystemActor(), orgID, invID)
}

func (s *Service) RevokeInvitationForActor(actor rbac.ActorContext, orgID, invID string) error {
	inv, err := s.store.GetOrgInvitationByID(strings.TrimSpace(invID))
	if err != nil || inv.OrgID != orgID {
		return store.ErrNotFound
	}
	if err := s.requireMemberWriteScope(actor, orgID, "", []string{inv.DepartmentID}, true); err != nil {
		return err
	}
	return s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationRevoked, nil)
}

func (s *Service) DeleteInvitation(orgID, invID string) error {
	return s.DeleteInvitationForActor(rbac.SystemActor(), orgID, invID)
}

func (s *Service) DeleteInvitationForActor(actor rbac.ActorContext, orgID, invID string) error {
	inv, err := s.store.GetOrgInvitationByID(strings.TrimSpace(invID))
	if err != nil || inv.OrgID != orgID {
		return store.ErrNotFound
	}
	if err := s.requireMemberWriteScope(actor, orgID, "", []string{inv.DepartmentID}, true); err != nil {
		return err
	}
	return s.store.DeleteOrgInvitation(orgID, inv.ID)
}

func (s *Service) BatchDeleteInvitations(orgID string, ids []string) (int64, error) {
	return s.BatchDeleteInvitationsForActor(rbac.SystemActor(), orgID, ids)
}

func (s *Service) BatchDeleteInvitationsForActor(actor rbac.ActorContext, orgID string, ids []string) (int64, error) {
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
	if !actor.IsOwnerOrSuper && rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersWrite) != domain.RoleDataScopeAll {
		for _, id := range cleaned {
			inv, err := s.store.GetOrgInvitationByID(id)
			if err != nil || inv.OrgID != orgID {
				return 0, store.ErrNotFound
			}
			if err := s.requireMemberWriteScope(actor, orgID, "", []string{inv.DepartmentID}, true); err != nil {
				return 0, err
			}
		}
	}
	return s.store.BatchDeleteOrgInvitations(orgID, cleaned)
}

func (s *Service) AcceptInvitation(token string, user domain.User) (domain.Organization, error) {
	inv, err := s.store.GetOrgInvitationByToken(strings.TrimSpace(token))
	if err != nil {
		return domain.Organization{}, fmt.Errorf("invitation not found")
	}
	return s.acceptLoadedInvitation(inv, user)
}

func (s *Service) AcceptInvitationByID(invitationID string, user domain.User) (domain.Organization, error) {
	inv, err := s.store.GetOrgInvitationByID(strings.TrimSpace(invitationID))
	if err != nil {
		return domain.Organization{}, fmt.Errorf("invitation not found")
	}
	return s.acceptLoadedInvitation(inv, user)
}

func (s *Service) acceptLoadedInvitation(inv domain.OrgInvitation, user domain.User) (domain.Organization, error) {
	if inv.Status != domain.OrgInvitationPending {
		return domain.Organization{}, fmt.Errorf("invitation is no longer pending")
	}
	now := time.Now().UTC()
	if now.After(inv.ExpiresAt) {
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
	if org.DeletionScheduledAt != nil {
		return domain.Organization{}, fmt.Errorf("organization is scheduled for deletion")
	}

	member := domain.OrgMember{
		ID:        "om_" + uuid.NewString(),
		OrgID:     org.ID,
		UserID:    user.ID,
		Status:    domain.OrgMemberActive,
		JoinedAt:  now,
		UpdatedAt: now,
	}
	roleID := strings.TrimSpace(inv.RoleID)
	if roleID == "" {
		_, memberRoleID, _ := s.rbac.EnsureBuiltinOrgRoles(org.ID)
		roleID = memberRoleID
	}
	var bindingPtr *domain.RoleBinding
	if roleID != "" {
		if role, rErr := s.store.GetRole(roleID); rErr == nil && role.Scope == domain.RoleScopeOrg && role.OrgID == org.ID {
			bindingPtr = &domain.RoleBinding{
				ID:          "rb_" + uuid.NewString(),
				Scope:       domain.RoleScopeOrg,
				OrgID:       org.ID,
				SubjectType: domain.RoleSubjectUser,
				SubjectID:   user.ID,
				RoleID:      role.ID,
				RoleCode:    role.Code,
				RoleName:    role.Name,
				CreatedAt:   now,
			}
		}
	}
	if err := s.store.AcceptOrgInvitationAtomic(inv.ID, org.ID, user.Email, member, bindingPtr, inv.DepartmentID, now); err != nil {
		return domain.Organization{}, fmt.Errorf("invitation is no longer available")
	}
	s.rbac.InvalidateUserCache(user.ID)
	runtimekv.Default().PublishInvalidation("rbac_org", org.ID)
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	return org, nil
}

func (s *Service) DeclineInvitation(token string, user domain.User) error {
	inv, err := s.store.GetOrgInvitationByToken(strings.TrimSpace(token))
	if err != nil {
		return fmt.Errorf("invitation not found")
	}
	return s.declineLoadedInvitation(inv, user)
}

func (s *Service) DeclineInvitationByID(invitationID string, user domain.User) error {
	inv, err := s.store.GetOrgInvitationByID(strings.TrimSpace(invitationID))
	if err != nil {
		return fmt.Errorf("invitation not found")
	}
	return s.declineLoadedInvitation(inv, user)
}

func (s *Service) declineLoadedInvitation(inv domain.OrgInvitation, user domain.User) error {
	if strings.ToLower(strings.TrimSpace(user.Email)) != strings.ToLower(strings.TrimSpace(inv.Email)) {
		return fmt.Errorf("invitation email does not match current account")
	}
	if inv.Status != domain.OrgInvitationPending {
		return fmt.Errorf("invitation is no longer pending")
	}
	return s.store.UpdateOrgInvitationStatus(inv.ID, domain.OrgInvitationRevoked, nil)
}
