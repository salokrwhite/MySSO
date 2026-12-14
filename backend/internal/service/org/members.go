package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/rbac"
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

func (s *Service) decorateMembers(orgID string, members []domain.OrgMember) []domain.OrgMember {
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
	return members
}

func (s *Service) ListMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error) {
	members, total, err := s.store.ListOrgMembers(orgID, page, pageSize, keyword, statusFilter, departmentID)
	if err != nil {
		return nil, 0, err
	}
	return s.decorateMembers(orgID, members), total, nil
}

func (s *Service) ListMembersForActor(actor rbac.ActorContext, orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if actor.IsOwnerOrSuper {
		return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, departmentID)
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersRead, domain.PermOrgMembersWrite)
	switch eff {
	case domain.RoleDataScopeAll:
		return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, departmentID)
	case domain.RoleDataScopeDepartmentAndSub:
		_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return nil, 0, err
		}
		if len(allowedDepts) == 0 {
			return s.listSelfMemberOnly(actor.UserID, orgID, page, pageSize, keyword, statusFilter, departmentID)
		}
		trimmedDept := strings.TrimSpace(departmentID)
		if trimmedDept != "" {
			if _, ok := allowedDepts[trimmedDept]; !ok {
				return []domain.OrgMember{}, 0, nil
			}
			return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, trimmedDept)
		}
		allMembers, _, err := s.store.ListOrgMembers(orgID, 1, 100000, keyword, statusFilter, "")
		if err != nil {
			return nil, 0, err
		}
		filtered := make([]domain.OrgMember, 0)
		for _, m := range allMembers {
			if m.UserID == actor.UserID {
				filtered = append(filtered, m)
				continue
			}
			depts, _ := s.store.ListOrgMemberDepartments(orgID, m.UserID)
			for _, md := range depts {
				if _, ok := allowedDepts[md.DepartmentID]; ok {
					filtered = append(filtered, m)
					break
				}
			}
		}
		total := len(filtered)
		start := (page - 1) * pageSize
		if start >= total {
			return []domain.OrgMember{}, total, nil
		}
		end := start + pageSize
		if end > total {
			end = total
		}
		return s.decorateMembers(orgID, filtered[start:end]), total, nil
	case domain.RoleDataScopeSelf:
		return s.listSelfMemberOnly(actor.UserID, orgID, page, pageSize, keyword, statusFilter, departmentID)
	default:
		return []domain.OrgMember{}, 0, nil
	}
}

func (s *Service) listSelfMemberOnly(userID, orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error) {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return []domain.OrgMember{}, 0, nil
	}
	if st := strings.TrimSpace(statusFilter); st != "" && st != "all" && string(member.Status) != st {
		return []domain.OrgMember{}, 0, nil
	}
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		if !strings.Contains(strings.ToLower(member.Email), kw) &&
			!strings.Contains(strings.ToLower(member.DisplayName), kw) &&
			!strings.Contains(strings.ToLower(member.EmployeeNo), kw) {
			return []domain.OrgMember{}, 0, nil
		}
	}
	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		depts, _ := s.store.ListOrgMemberDepartments(orgID, userID)
		matched := false
		for _, md := range depts {
			if md.DepartmentID == deptID {
				matched = true
				break
			}
		}
		if !matched {
			return []domain.OrgMember{}, 0, nil
		}
	}
	if page > 1 {
		return []domain.OrgMember{}, 1, nil
	}
	return s.decorateMembers(orgID, []domain.OrgMember{member}), 1, nil
}

func (s *Service) isEmailDomainVerifiedForOrg(orgID, email string) bool {
	emailDomain := domain.ExtractEmailDomain(email)
	if emailDomain == "" {
		return false
	}
	rec, err := s.store.GetOrgEmailDomain(emailDomain)
	return err == nil && rec.OrgID == orgID && rec.Status == domain.OrgEmailDomainVerified
}

func (s *Service) CreateManagedMember(orgID, email, displayName, password, employeeNo, title, roleID string, departmentIDs []string) (domain.OrgMember, error) {
	return s.CreateManagedMemberForActor(rbac.SystemActor(), orgID, email, displayName, password, employeeNo, title, roleID, departmentIDs)
}

func (s *Service) CreateManagedMemberForActor(actor rbac.ActorContext, orgID, email, displayName, password, employeeNo, title, roleID string, departmentIDs []string) (domain.OrgMember, error) {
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
	cleanDepts, err := s.validateOrgDepartmentIDs(orgID, departmentIDs)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if err := s.requireMemberWriteScope(actor, orgID, "", cleanDepts, true); err != nil {
		return domain.OrgMember{}, err
	}
	resolvedRoleID, err := s.resolveAssignableMemberRoleID(actor, orgID, roleID)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if _, err := s.store.FindUserByEmail(email); err == nil {
		return domain.OrgMember{}, fmt.Errorf("email already registered; use invitation instead")
	}
	hashed, err := security.HashPassword(password)
	if err != nil {
		return domain.OrgMember{}, err
	}
	emailVerified := s.isEmailDomainVerifiedForOrg(orgID, email)
	now := time.Now().UTC()
	user := domain.User{
		ID:              "usr_" + uuid.NewString(),
		Email:           email,
		EmailVerified:   emailVerified,
		EmailUnverified: !emailVerified,
		DisplayName:     displayName,
		Password:        hashed,
		Role:            domain.RoleUser,
		AccountType:     domain.AccountTypeManaged,
		HomeOrgID:       orgID,
		Status:          domain.UserActive,
		AuthVersion:     1,
		CreatedAt:       now,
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
	if resolvedRoleID != "" {
		_, _ = s.rbac.BindRole(rbac.SystemActor(), domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, user.ID, resolvedRoleID)
	}
	if len(cleanDepts) > 0 {
		if err := s.store.ReplaceOrgMemberDepartments(orgID, user.ID, cleanDepts, cleanDepts[0], now); err != nil {
			return domain.OrgMember{}, err
		}
		member.DepartmentIDs = cleanDepts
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
	return s.UpdateMemberForActor(rbac.SystemActor(), orgID, userID, status, employeeNo, title, departmentIDs, roleIDs)
}

func (s *Service) UpdateMemberForActor(actor rbac.ActorContext, orgID, userID string, status domain.OrgMemberStatus, employeeNo, title string, departmentIDs []string, roleIDs []string) (domain.OrgMember, error) {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return domain.OrgMember{}, err
	}
	var cleanDepts []string
	if departmentIDs != nil {
		cleanDepts, err = s.validateOrgDepartmentIDs(orgID, departmentIDs)
		if err != nil {
			return domain.OrgMember{}, err
		}
	}
	if err := s.requireMemberWriteScope(actor, orgID, userID, cleanDepts, false); err != nil {
		return domain.OrgMember{}, err
	}
	if status == domain.OrgMemberSuspended && s.isOrgOwner(orgID, userID) {
		return domain.OrgMember{}, fmt.Errorf("organization owner cannot be suspended")
	}

	shouldUpdateRoles := false
	if roleIDs != nil {
		directBindings, _ := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, []string{userID})
		directRoleIDs := make([]string, 0, len(directBindings))
		for _, b := range directBindings {
			directRoleIDs = append(directRoleIDs, b.RoleID)
		}
		resolvedRoles, _ := s.rbac.ResolveOrgRolesAndPermissions(orgID, userID)
		resolvedRoleIDs := make([]string, 0, len(resolvedRoles))
		for _, r := range resolvedRoles {
			resolvedRoleIDs = append(resolvedRoleIDs, r.ID)
		}
		if !equalStringSet(roleIDs, directRoleIDs) && !equalStringSet(roleIDs, resolvedRoleIDs) {
			shouldUpdateRoles = true
			if !actor.IsOwnerOrSuper {
				if !rbac.HasPermission(actor.Perms, domain.PermOrgRolesWrite) || rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgRolesWrite) != domain.RoleDataScopeAll {
					return domain.OrgMember{}, fmt.Errorf("forbidden: changing member roles requires org.roles:write with full organization scope")
				}
			}
		}
	}

	if shouldUpdateRoles {
		if err := s.rbac.ReplaceSubjectRoles(actor, domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, userID, roleIDs); err != nil {
			return domain.OrgMember{}, err
		}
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
		_ = s.store.ClearSessionsActiveOrgByUser(userID, orgID)
		for _, app := range s.store.ListAppsByOrg(orgID) {
			_, _ = s.store.BumpAppUserAccessVersion(app.ID, userID, now)
			_ = s.store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
		}
	}

	if user, uErr := s.store.GetUser(userID); uErr == nil && user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
		if member.Status == domain.OrgMemberSuspended && user.Status == domain.UserActive {
			user.Status = domain.UserFrozen
			user.FreezeSource = domain.FreezeSourceOrg
			user.FreezeReason = "Suspended by organization administrator"
			user.AuthVersion++
			_ = s.store.UpdateUserAndInvalidateAuth(user)
		} else if member.Status == domain.OrgMemberActive && user.Status == domain.UserFrozen && user.FreezeSource != domain.FreezeSourcePlatform {
			user.Status = domain.UserActive
			user.FreezeSource = ""
			user.FreezeReason = ""
			_ = s.store.UpdateUser(user)
		}
	}

	if departmentIDs != nil {
		primary := ""
		if len(cleanDepts) > 0 {
			primary = cleanDepts[0]
		}
		if err := s.store.ReplaceOrgMemberDepartments(orgID, userID, cleanDepts, primary, now); err != nil {
			return domain.OrgMember{}, err
		}
	}
	return s.store.GetOrgMember(orgID, userID)
}

func (s *Service) ResetManagedMemberPassword(orgID, userID, newPassword string) error {
	return s.ResetManagedMemberPasswordForActor(rbac.SystemActor(), orgID, userID, newPassword)
}

func (s *Service) ResetManagedMemberPasswordForActor(actor rbac.ActorContext, orgID, userID, newPassword string) error {
	if len(newPassword) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if _, err := s.store.GetOrgMember(orgID, userID); err != nil {
		return err
	}
	if err := s.requireMemberWriteScope(actor, orgID, userID, nil, false); err != nil {
		return err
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
	return s.RemoveMemberForActor(rbac.SystemActor(), orgID, userID)
}

func (s *Service) RemoveMemberForActor(actor rbac.ActorContext, orgID, userID string) error {
	if _, err := s.store.GetOrgMember(orgID, userID); err != nil {
		return err
	}
	if err := s.requireMemberWriteScope(actor, orgID, userID, nil, false); err != nil {
		return err
	}
	if s.isOrgOwner(orgID, userID) {
		return fmt.Errorf("organization owner cannot be removed")
	}

	if err := s.store.DeleteOrgMember(orgID, userID); err != nil {
		return err
	}
	now := time.Now().UTC()
	_ = s.store.ClearSessionsActiveOrgByUser(userID, orgID)
	for _, app := range s.store.ListAppsByOrg(orgID) {
		_, _ = s.store.BumpAppUserAccessVersion(app.ID, userID, now)
		_ = s.store.RevokeRefreshTokensByUserClient(userID, app.ClientID)
	}
	if user, err := s.store.GetUser(userID); err == nil && user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
		user.Status = domain.UserFrozen
		if user.FreezeSource != domain.FreezeSourcePlatform {
			user.FreezeSource = domain.FreezeSourceOrg
		}
		user.FreezeReason = "Offboarded from organization"
		user.AuthVersion++
		_ = s.store.UpdateUserAndInvalidateAuth(user)
	}
	return nil
}

func (s *Service) LeaveOrganization(orgID, userID string) error {
	if _, err := s.store.GetOrganization(orgID); err != nil {
		return fmt.Errorf("organization not found")
	}
	if s.isOrgOwner(orgID, userID) {
		return fmt.Errorf("organization owner cannot leave; please delete the organization first")
	}
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return fmt.Errorf("you are not a member of this organization")
	}
	if member.Status == domain.OrgMemberSuspended {
		return fmt.Errorf("suspended members cannot leave the organization")
	}
	if user, uErr := s.store.GetUser(userID); uErr == nil && user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
		return fmt.Errorf("managed enterprise account cannot leave its home organization")
	}
	if err := s.store.DeleteOrgMember(orgID, userID); err != nil {
		return err
	}
	now := time.Now().UTC()
	_ = s.store.ClearSessionsActiveOrgByUser(userID, orgID)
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
