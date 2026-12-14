package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
)

func (s *Service) GetMember(orgID, userID string) (domain.OrgMember, error) {
	return s.store.GetOrgMember(orgID, userID)
}

func (s *Service) FindUserIDByEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return ""
	}
	u, err := s.store.FindUserByEmail(email)
	if err != nil {
		return ""
	}
	return u.ID
}

func (s *Service) GetActiveMember(orgID, userID string) (domain.OrgMember, error) {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if member.Status != domain.OrgMemberActive {
		return domain.OrgMember{}, fmt.Errorf("organization membership is suspended")
	}
	return member, nil
}

func (s *Service) ListMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error) {
	members, total, err := s.store.ListOrgMembers(orgID, page, pageSize, keyword, statusFilter, departmentID)
	if err != nil {
		return nil, 0, err
	}
	for i := range members {
		depts, _ := s.store.ListOrgMemberDepartments(orgID, members[i].UserID)
		deptIDs := make([]string, 0, len(depts))
		for _, d := range depts {
			deptIDs = append(deptIDs, d.DepartmentID)
		}
		members[i].DepartmentIDs = deptIDs
		roles, _ := s.rbac.ResolveOrgRolesAndPermissions(orgID, members[i].UserID)
		roleIDs := make([]string, 0, len(roles))
		roleNames := make([]string, 0, len(roles))
		for _, r := range roles {
			roleIDs = append(roleIDs, r.ID)
			roleNames = append(roleNames, r.Name)
		}
		members[i].RoleIDs = roleIDs
		members[i].RoleNames = roleNames
	}
	return members, total, nil
}

func (s *Service) CreateManagedMember(orgID, email, displayName, password, employeeNo, title, roleID string, departmentIDs []string) (domain.OrgMember, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgMember{}, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	displayName = strings.TrimSpace(displayName)
	if email == "" || !strings.Contains(email, "@") {
		return domain.OrgMember{}, fmt.Errorf("valid email is required")
	}
	if len(password) < 8 {
		return domain.OrgMember{}, fmt.Errorf("password must be at least 8 characters")
	}
	if _, err := s.store.GetOrganization(orgID); err != nil {
		return domain.OrgMember{}, err
	}
	if _, err := s.store.FindUserByEmail(email); err == nil {
		return domain.OrgMember{}, fmt.Errorf("email already registered; use invitation instead")
	}
	hashed, err := security.HashPassword(password)
	if err != nil {
		return domain.OrgMember{}, err
	}
	now := time.Now().UTC()
	user := domain.User{
		ID:          "usr_" + uuid.NewString(),
		Email:       email,
		DisplayName: displayName,
		Password:    hashed,
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   orgID,
		Status:      domain.UserActive,
		AuthVersion: 1,
		CreatedAt:   now,
	}
	if err := s.store.CreateUser(user); err != nil {
		return domain.OrgMember{}, err
	}
	member := domain.OrgMember{
		ID:          "om_" + uuid.NewString(),
		OrgID:       orgID,
		UserID:      user.ID,
		Status:      domain.OrgMemberActive,
		EmployeeNo:  strings.TrimSpace(employeeNo),
		Title:       strings.TrimSpace(title),
		JoinedAt:    now,
		UpdatedAt:   now,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		AccountType: user.AccountType,
		UserStatus:  user.Status,
	}
	if err := s.store.UpsertOrgMember(member); err != nil {
		return domain.OrgMember{}, err
	}
	if roleID == "" {
		_, memberRoleID, _ := s.rbac.EnsureBuiltinOrgRoles(orgID)
		roleID = memberRoleID
	}
	if roleID != "" {
		_, _ = s.rbac.BindRole(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, user.ID, roleID)
	}
	if len(departmentIDs) > 0 {
		_ = s.store.ReplaceOrgMemberDepartments(orgID, user.ID, departmentIDs, departmentIDs[0], now)
		member.DepartmentIDs = departmentIDs
	}
	return member, nil
}

func (s *Service) isOrgOwner(orgID, userID string) bool {
	if orgItem, err := s.store.GetOrganization(orgID); err == nil && orgItem.OwnerUserID == userID {
		return true
	}
	if ownerRole, err := s.store.FindRoleByCode(domain.RoleScopeOrg, orgID, domain.RoleCodeOrgOwner); err == nil {
		bindings, _ := s.store.ListRoleBindingsByRole(ownerRole.ID)
		for _, b := range bindings {
			if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
				return true
			}
		}
	}
	return false
}

func (s *Service) UpdateMember(orgID, userID string, status domain.OrgMemberStatus, employeeNo, title string, departmentIDs []string, roleIDs []string) (domain.OrgMember, error) {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if status == domain.OrgMemberSuspended && s.isOrgOwner(orgID, userID) {
		return domain.OrgMember{}, fmt.Errorf("organization owner cannot be suspended")
	}
	if status == domain.OrgMemberActive || status == domain.OrgMemberSuspended {
		member.Status = status
	}
	member.EmployeeNo = strings.TrimSpace(employeeNo)
	member.Title = strings.TrimSpace(title)
	now := time.Now().UTC()
	member.UpdatedAt = now
	if err := s.store.UpsertOrgMember(member); err != nil {
		return domain.OrgMember{}, err
	}

	if member.Status == domain.OrgMemberSuspended {
		for _, app := range s.store.ListAppsByOrg(orgID) {
			_, _ = s.store.BumpAppUserAccessVersion(app.ID, userID, now)
			_ = s.store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
		}
	}

	if user, uErr := s.store.GetUser(userID); uErr == nil && user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
		if member.Status == domain.OrgMemberSuspended && user.Status == domain.UserActive {
			user.Status = domain.UserFrozen
			user.FreezeReason = "Suspended by organization administrator"
			user.AuthVersion++
			_ = s.store.UpdateUserAndInvalidateAuth(user)
		} else if member.Status == domain.OrgMemberActive && user.Status == domain.UserFrozen {
			user.Status = domain.UserActive
			user.FreezeReason = ""
			_ = s.store.UpdateUser(user)
		}
	}

	if departmentIDs != nil {
		primary := ""
		if len(departmentIDs) > 0 {
			primary = departmentIDs[0]
		}
		if err := s.store.ReplaceOrgMemberDepartments(orgID, userID, departmentIDs, primary, time.Now().UTC()); err != nil {
			return domain.OrgMember{}, err
		}
	}
	if roleIDs != nil {
		if err := s.rbac.ReplaceSubjectRoles(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, userID, roleIDs); err != nil {
			return domain.OrgMember{}, err
		}
	}
	return s.store.GetOrgMember(orgID, userID)
}

func (s *Service) ResetManagedMemberPassword(orgID, userID, newPassword string) error {
	if len(newPassword) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	user, err := s.store.GetUser(userID)
	if err != nil {
		return err
	}
	if user.AccountType != domain.AccountTypeManaged || user.HomeOrgID != orgID {
		return fmt.Errorf("only enterprise-managed accounts belonging to this organization can have their password reset")
	}
	hashed, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	user.Password = hashed
	user.AuthVersion++
	return s.store.UpdateUserAndInvalidateAuth(user)
}

func (s *Service) RemoveMember(orgID, userID string) error {
	if orgItem, err := s.store.GetOrganization(orgID); err == nil && orgItem.OwnerUserID == userID {
		return fmt.Errorf("organization owner cannot be removed")
	}
	if ownerRole, err := s.store.FindRoleByCode(domain.RoleScopeOrg, orgID, domain.RoleCodeOrgOwner); err == nil {
		bindings, _ := s.store.ListRoleBindingsByRole(ownerRole.ID)
		for _, b := range bindings {
			if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
				return fmt.Errorf("organization owner cannot be removed")
			}
		}
	}

	if err := s.store.DeleteOrgMember(orgID, userID); err != nil {
		return err
	}
	if user, err := s.store.GetUser(userID); err == nil && user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
		user.Status = domain.UserFrozen
		user.FreezeReason = "Offboarded from organization"
		user.AuthVersion++
		_ = s.store.UpdateUserAndInvalidateAuth(user)
	}
	return nil
}

func (s *Service) LeaveOrganization(orgID, userID string) error {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return fmt.Errorf("organization not found")
	}
	if orgItem.OwnerUserID == userID {
		return fmt.Errorf("organization owner cannot leave; please delete the organization first")
	}
	if ownerRole, err := s.store.FindRoleByCode(domain.RoleScopeOrg, orgID, domain.RoleCodeOrgOwner); err == nil {
		bindings, _ := s.store.ListRoleBindingsByRole(ownerRole.ID)
		for _, b := range bindings {
			if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
				return fmt.Errorf("organization owner cannot leave; please delete the organization first")
			}
		}
	}
	if _, err := s.store.GetOrgMember(orgID, userID); err != nil {
		return fmt.Errorf("you are not a member of this organization")
	}
	if err := s.store.DeleteOrgMember(orgID, userID); err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, app := range s.store.ListAppsByOrg(orgID) {
		_, _ = s.store.BumpAppUserAccessVersion(app.ID, userID, now)
		_ = s.store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
	}
	return nil
}

type ManagedEmailCheckResult struct {
	Exists      bool   `json:"exists"`
	IsMember    bool   `json:"is_member"`
	AccountType string `json:"account_type,omitempty"`
}

func (s *Service) CheckManagedMemberEmail(orgID, email string) (ManagedEmailCheckResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return ManagedEmailCheckResult{}, fmt.Errorf("valid email is required")
	}
	user, err := s.store.FindUserByEmail(email)
	if err != nil {
		return ManagedEmailCheckResult{Exists: false, IsMember: false}, nil
	}
	isMember := false
	if _, mErr := s.store.GetOrgMember(orgID, user.ID); mErr == nil {
		isMember = true
	}
	return ManagedEmailCheckResult{
		Exists:      true,
		IsMember:    isMember,
		AccountType: string(user.AccountType),
	}, nil
}
