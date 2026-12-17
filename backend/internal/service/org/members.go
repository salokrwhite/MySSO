package org

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store"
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
	if len(members) == 0 {
		return members
	}
	userIDs := make([]string, 0, len(members))
	for i := range members {
		userIDs = append(userIDs, members[i].UserID)
	}

	deptMap, err := s.store.ListOrgMemberDepartmentsByUsers(orgID, userIDs)
	if err != nil {
		deptMap = map[string][]string{}
	}
	groupMap, err := s.store.ListUserGroupIDsByOrgUsers(orgID, userIDs)
	if err != nil {
		groupMap = map[string][]string{}
	}
	_, deptByID, _ := s.rbac.ListCachedOrgDepartments(orgID)
	_, roleByID, _, _ := s.rbac.ListCachedOrgRoles(orgID)
	if deptByID == nil {
		deptByID = map[string]domain.OrgDepartment{}
	}
	if roleByID == nil {
		roleByID = map[string]domain.RBACRole{}
	}

	userBindings, _ := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, userIDs)
	userRoleIDs := make(map[string][]string, len(userIDs))
	for _, b := range userBindings {
		userRoleIDs[b.SubjectID] = append(userRoleIDs[b.SubjectID], b.RoleID)
	}

	uniqueGroupIDSet := make(map[string]struct{})
	for _, gids := range groupMap {
		for _, gid := range gids {
			uniqueGroupIDSet[gid] = struct{}{}
		}
	}
	groupRoleIDs := make(map[string][]string)
	if len(uniqueGroupIDSet) > 0 {
		uniqueGroupIDs := make([]string, 0, len(uniqueGroupIDSet))
		for gid := range uniqueGroupIDSet {
			uniqueGroupIDs = append(uniqueGroupIDs, gid)
		}
		groupBindings, _ := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectGroup, uniqueGroupIDs)
		for _, b := range groupBindings {
			groupRoleIDs[b.SubjectID] = append(groupRoleIDs[b.SubjectID], b.RoleID)
		}
	}

	userExpandedDepts := make(map[string][]string, len(userIDs))
	uniqueDeptIDSet := make(map[string]struct{})
	for _, uid := range userIDs {
		depts := deptMap[uid]
		if len(depts) == 0 {
			continue
		}
		expandedSet := make(map[string]struct{}, len(depts)*2)
		for _, deptID := range depts {
			domain.ExpandDepartmentAndAncestors(deptID, deptByID, expandedSet)
			domain.ExpandDepartmentAndAncestors(deptID, deptByID, uniqueDeptIDSet)
		}
		if len(expandedSet) > 0 {
			expanded := make([]string, 0, len(expandedSet))
			for did := range expandedSet {
				expanded = append(expanded, did)
			}
			userExpandedDepts[uid] = expanded
		}
	}

	deptRoleIDs := make(map[string][]string)
	if len(uniqueDeptIDSet) > 0 {
		uniqueDeptIDs := make([]string, 0, len(uniqueDeptIDSet))
		for did := range uniqueDeptIDSet {
			uniqueDeptIDs = append(uniqueDeptIDs, did)
		}
		deptBindings, _ := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectDepartment, uniqueDeptIDs)
		for _, b := range deptBindings {
			deptRoleIDs[b.SubjectID] = append(deptRoleIDs[b.SubjectID], b.RoleID)
		}
	}

	for i := range members {
		uid := members[i].UserID
		deptIDs := deptMap[uid]
		if deptIDs == nil {
			deptIDs = []string{}
		}
		members[i].DepartmentIDs = deptIDs

		roleSet := make(map[string]domain.RBACRole)
		directSet := make(map[string]domain.RBACRole)
		for _, rid := range userRoleIDs[uid] {
			if r, ok := roleByID[rid]; ok {
				roleSet[rid] = r
				directSet[rid] = r
			}
		}
		for _, gid := range groupMap[uid] {
			for _, rid := range groupRoleIDs[gid] {
				if r, ok := roleByID[rid]; ok {
					roleSet[rid] = r
				}
			}
		}
		for _, did := range userExpandedDepts[uid] {
			for _, rid := range deptRoleIDs[did] {
				if r, ok := roleByID[rid]; ok {
					roleSet[rid] = r
				}
			}
		}

		roles := make([]domain.RBACRole, 0, len(roleSet))
		for _, r := range roleSet {
			roles = append(roles, r)
		}
		slices.SortFunc(roles, func(a, b domain.RBACRole) int {
			return strings.Compare(a.Code, b.Code)
		})
		roleIDs := make([]string, 0, len(roles))
		roleNames := make([]string, 0, len(roles))
		for _, r := range roles {
			roleIDs = append(roleIDs, r.ID)
			roleNames = append(roleNames, r.Name)
		}
		members[i].RoleIDs = roleIDs
		members[i].RoleNames = roleNames

		directRoles := make([]domain.RBACRole, 0, len(directSet))
		for _, r := range directSet {
			directRoles = append(directRoles, r)
		}
		slices.SortFunc(directRoles, func(a, b domain.RBACRole) int {
			return strings.Compare(a.Code, b.Code)
		})
		directRoleIDs := make([]string, 0, len(directRoles))
		directRoleNames := make([]string, 0, len(directRoles))
		for _, r := range directRoles {
			directRoleIDs = append(directRoleIDs, r.ID)
			directRoleNames = append(directRoleNames, r.Name)
		}
		members[i].DirectRoleIDs = directRoleIDs
		members[i].DirectRoleNames = directRoleNames
	}
	return members
}

func (s *Service) CountMembers(orgID string) int {
	_, total, err := s.store.ListOrgMembers(orgID, 1, 1, "", "all", "")
	if err != nil {
		return 0
	}
	return total
}

func (s *Service) ListMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	members, total, err := s.store.ListOrgMembers(orgID, page, pageSize, keyword, statusFilter, departmentID, accountTypeFilter...)
	if err != nil {
		return nil, 0, err
	}
	return s.decorateMembers(orgID, members), total, nil
}

func (s *Service) ListMembersForActor(actor rbac.ActorContext, orgID string, page, pageSize int, keyword, statusFilter, departmentID string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if actor.IsOwnerOrSuper {
		return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, departmentID, accountTypeFilter...)
	}
	eff := rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersRead, domain.PermOrgMembersWrite)
	switch eff {
	case domain.RoleDataScopeAll:
		return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, departmentID, accountTypeFilter...)
	case domain.RoleDataScopeDepartmentAndSub:
		_, allowedDepts, err := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if err != nil {
			return nil, 0, err
		}
		if len(allowedDepts) == 0 {
			return s.listSelfMemberOnly(actor.UserID, orgID, page, pageSize, keyword, statusFilter, departmentID, accountTypeFilter...)
		}
		trimmedDept := strings.TrimSpace(departmentID)
		if trimmedDept != "" {
			if _, ok := allowedDepts[trimmedDept]; !ok {
				return []domain.OrgMember{}, 0, nil
			}
			return s.ListMembers(orgID, page, pageSize, keyword, statusFilter, trimmedDept, accountTypeFilter...)
		}
		allowedDeptIDs := make([]string, 0, len(allowedDepts))
		for did := range allowedDepts {
			allowedDeptIDs = append(allowedDeptIDs, did)
		}
		members, total, err := s.store.ListOrgMembersByAllowedDepartments(orgID, allowedDeptIDs, actor.UserID, page, pageSize, keyword, statusFilter, accountTypeFilter...)
		if err != nil {
			return nil, 0, err
		}
		return s.decorateMembers(orgID, members), total, nil
	case domain.RoleDataScopeSelf:
		return s.listSelfMemberOnly(actor.UserID, orgID, page, pageSize, keyword, statusFilter, departmentID, accountTypeFilter...)
	default:
		return []domain.OrgMember{}, 0, nil
	}
}

func (s *Service) listSelfMemberOnly(userID, orgID string, page, pageSize int, keyword, statusFilter, departmentID string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return []domain.OrgMember{}, 0, nil
	}
	if len(accountTypeFilter) > 0 {
		switch acct := strings.ToLower(strings.TrimSpace(accountTypeFilter[0])); acct {
		case string(domain.AccountTypeManaged), string(domain.AccountTypePersonal):
			effAcct := string(member.AccountType)
			if effAcct == "" {
				effAcct = string(domain.AccountTypePersonal)
			}
			if effAcct != acct {
				return []domain.OrgMember{}, 0, nil
			}
		}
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
	rec, err := s.store.GetOrgEmailDomainByOrg(orgID, emailDomain)
	return err == nil && rec.OrgID == orgID && rec.Status == domain.OrgEmailDomainVerified
}

func (s *Service) CreateManagedMemberForActor(actor rbac.ActorContext, orgID, email, displayName, password, employeeNo, title, roleID string, departmentIDs []string, forcePasswordChange ...bool) (domain.OrgMember, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgMember{}, err
	}
	if _, err := s.store.GetOrganization(orgID); err != nil {
		return domain.OrgMember{}, err
	}
	shouldForce := true
	if len(forcePasswordChange) > 0 {
		shouldForce = forcePasswordChange[0]
	}
	return s.createManagedMemberWithPasswordHash(actor, orgID, email, displayName, password, "", employeeNo, title, roleID, departmentIDs, shouldForce)
}

func (s *Service) createManagedMemberWithPasswordHash(actor rbac.ActorContext, orgID, email, displayName, rawPassword, preHashedPassword, employeeNo, title, roleID string, departmentIDs []string, forcePasswordChange bool) (domain.OrgMember, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	displayName = strings.TrimSpace(displayName)
	rawPassword = strings.TrimSpace(rawPassword)
	if email == "" || !strings.Contains(email, "@") {
		return domain.OrgMember{}, fmt.Errorf("valid email is required")
	}
	pwdPolicy := s.getPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(rawPassword, email, pwdPolicy); err != nil {
		return domain.OrgMember{}, err
	}
	emailDomain := domain.ExtractEmailDomain(email)
	if emailDomain == "" {
		return domain.OrgMember{}, fmt.Errorf("valid email is required")
	}
	if verifiedOrg, vErr := s.store.FindActiveOrgByVerifiedEmailDomain(emailDomain); vErr == nil && verifiedOrg.ID != orgID {
		return domain.OrgMember{}, fmt.Errorf("email domain %s is verified and claimed by another organization", emailDomain)
	}
	if !s.isEmailDomainVerifiedForOrg(orgID, email) {
		return domain.OrgMember{}, fmt.Errorf("managed accounts can only be created under verified organization email domains; use invitation instead")
	}
	cleanDepts, err := s.validateOrgDepartmentIDs(orgID, departmentIDs)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if err := s.requireMemberWriteScope(actor, orgID, "", cleanDepts, true); err != nil {
		return domain.OrgMember{}, err
	}
	if err := s.requireDepartmentsRolesAssignable(actor, orgID, cleanDepts); err != nil {
		return domain.OrgMember{}, err
	}
	resolvedRoleID, err := s.resolveAssignableMemberRoleID(actor, orgID, roleID)
	if err != nil {
		return domain.OrgMember{}, err
	}
	if _, err := s.store.FindUserByEmail(email); err == nil {
		return domain.OrgMember{}, fmt.Errorf("email already registered; use invitation instead")
	}
	hashed := preHashedPassword
	if hashed == "" {
		var hErr error
		hashed, hErr = security.HashPassword(rawPassword)
		if hErr != nil {
			return domain.OrgMember{}, hErr
		}
	}
	now := time.Now().UTC()
	user := domain.User{
		ID:                "usr_" + uuid.NewString(),
		Email:             email,
		EmailVerified:     true,
		EmailUnverified:   false,
		DisplayName:       displayName,
		Password:          hashed,
		PasswordChangedAt: &now,
		Role:              domain.RoleUser,
		AccountType:       domain.AccountTypeManaged,
		HomeOrgID:         orgID,
		Status:            domain.UserActive,
		AuthVersion:       1,
		CreatedAt:         now,
	}
	if err := s.store.CreateUser(user); err != nil {
		return domain.OrgMember{}, err
	}
	passwordpolicy.RecordPasswordHistory(s.store, user.ID, hashed, pwdPolicy.HistoryCount)
	if forcePasswordChange {
		s.setUserForcePasswordChange(user.ID, true)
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
		_ = s.store.DeleteUser(user.ID)
		return domain.OrgMember{}, err
	}
	if resolvedRoleID != "" {
		if _, err := s.rbac.BindRole(rbac.SystemActor(), domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, user.ID, resolvedRoleID); err != nil {
			_ = s.store.DeleteOrgMember(orgID, user.ID)
			_ = s.store.DeleteUser(user.ID)
			return domain.OrgMember{}, err
		}
	}
	if len(cleanDepts) > 0 {
		if err := s.store.ReplaceOrgMemberDepartments(orgID, user.ID, cleanDepts, cleanDepts[0], now); err != nil {
			_ = s.store.DeleteOrgMember(orgID, user.ID)
			_ = s.store.DeleteUser(user.ID)
			return domain.OrgMember{}, err
		}
		member.DepartmentIDs = cleanDepts
	}
	return member, nil
}

func (s *Service) isOrgOwner(orgID, userID string) bool {
	if s.rbac != nil {
		return s.rbac.IsOrgOwner(orgID, userID)
	}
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
	if err := s.requireActorCanManageTargetMember(actor, orgID, userID); err != nil {
		return domain.OrgMember{}, err
	}
	if status == domain.OrgMemberSuspended && s.isOrgOwner(orgID, userID) {
		return domain.OrgMember{}, fmt.Errorf("organization owner cannot be suspended")
	}

	if !actor.IsOwnerOrSuper && rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersWrite) == domain.RoleDataScopeDepartmentAndSub {
		_, allowedDepts, scopeErr := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if scopeErr != nil {
			return domain.OrgMember{}, scopeErr
		}
		_, outOfScopeDepts, splitErr := s.splitTargetMemberDepartmentsByScope(orgID, userID, allowedDepts)
		if splitErr != nil {
			return domain.OrgMember{}, splitErr
		}
		if status == domain.OrgMemberSuspended && len(outOfScopeDepts) > 0 {
			return domain.OrgMember{}, fmt.Errorf("forbidden: cannot suspend a member who also belongs to departments outside operator scope")
		}
		if departmentIDs != nil && len(outOfScopeDepts) > 0 {
			cleanDepts = dedupeStrings(append(cleanDepts, outOfScopeDepts...))
		}
	}

	if departmentIDs != nil && !actor.IsOwnerOrSuper {
		currentDepts, _ := s.store.ListOrgMemberDepartments(orgID, userID)
		currSet := make(map[string]struct{}, len(currentDepts))
		for _, md := range currentDepts {
			currSet[md.DepartmentID] = struct{}{}
		}
		nextSet := make(map[string]struct{}, len(cleanDepts))
		for _, id := range cleanDepts {
			nextSet[id] = struct{}{}
		}
		changedDepts := make([]string, 0)
		for id := range nextSet {
			if _, existed := currSet[id]; !existed {
				changedDepts = append(changedDepts, id)
			}
		}
		for id := range currSet {
			if _, kept := nextSet[id]; !kept {
				changedDepts = append(changedDepts, id)
			}
		}
		if len(changedDepts) > 0 {
			if err := s.requireDepartmentsRolesAssignable(actor, orgID, changedDepts); err != nil {
				return domain.OrgMember{}, err
			}
		}
	}

	shouldUpdateRoles := false
	if roleIDs != nil {
		directBindings, _ := s.store.ListRoleBindingsBySubjects(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, []string{userID})
		directRoleIDs := make([]string, 0, len(directBindings))
		for _, b := range directBindings {
			directRoleIDs = append(directRoleIDs, b.RoleID)
		}
		if !equalStringSet(roleIDs, directRoleIDs) {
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
		s.revokeOrgAppAccessForUser(orgID, userID, now)
	}

	var loadedUserEmail string
	if user, uErr := s.store.GetUser(userID); uErr == nil {
		loadedUserEmail = user.Email
		if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
			if member.Status == domain.OrgMemberSuspended && user.Status == domain.UserActive {
				user.Status = domain.UserFrozen
				user.FreezeSource = domain.FreezeSourceOrg
				user.FreezeReason = "Suspended by organization administrator"
				user.AuthVersion++
				_ = s.store.UpdateUserAndInvalidateAuth(user)
				runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
			} else if member.Status == domain.OrgMemberActive && user.Status == domain.UserFrozen && user.FreezeSource != domain.FreezeSourcePlatform {
				user.Status = domain.UserActive
				user.FreezeSource = ""
				user.FreezeReason = ""
				_ = s.store.UpdateUser(user)
			}
		}
	}

	if member.Status == domain.OrgMemberSuspended {
		s.revokePendingInvitationsForEmails(orgID, member.Email, loadedUserEmail)
	}

	if departmentIDs != nil {
		primary := ""
		if len(cleanDepts) > 0 {
			primary = cleanDepts[0]
		}
		if err := s.store.ReplaceOrgMemberDepartments(orgID, userID, cleanDepts, primary, now); err != nil {
			return domain.OrgMember{}, err
		}
		s.rbac.InvalidateUserCache(userID)
		runtimekv.Default().PublishInvalidation("rbac_org", orgID)
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	return s.store.GetOrgMember(orgID, userID)
}

func (s *Service) ResetManagedMemberPasswordForActor(actor rbac.ActorContext, orgID, userID, newPassword string, forcePasswordChange ...bool) error {
	newPassword = strings.TrimSpace(newPassword)
	if _, err := s.store.GetOrgMember(orgID, userID); err != nil {
		return err
	}
	if err := s.requireMemberWriteScope(actor, orgID, userID, nil, false); err != nil {
		return err
	}
	if err := s.requireActorCanManageTargetMember(actor, orgID, userID); err != nil {
		return err
	}
	user, err := s.store.GetUser(userID)
	if err != nil {
		return err
	}
	if user.AccountType != domain.AccountTypeManaged || user.HomeOrgID != orgID {
		return fmt.Errorf("only enterprise-managed accounts belonging to this organization can have their password reset")
	}
	pwdPolicy := s.getPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(newPassword, user.Email, pwdPolicy); err != nil {
		return err
	}
	hashed, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user.Password = hashed
	user.PasswordChangedAt = &now
	user.AuthVersion++
	if err := s.store.UpdateUserAndInvalidateAuth(user); err != nil {
		return err
	}
	passwordpolicy.RecordPasswordHistory(s.store, user.ID, hashed, pwdPolicy.HistoryCount)
	shouldForce := true
	if len(forcePasswordChange) > 0 {
		shouldForce = forcePasswordChange[0]
	}
	s.setUserForcePasswordChange(user.ID, shouldForce)
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
	return nil
}

func (s *Service) setUserForcePasswordChange(userID string, enabled bool) {
	policy, err := s.store.GetUserSecurityPolicy(userID)
	if err != nil {
		if err != store.ErrNotFound {
			return
		}
		now := time.Now().UTC()
		policy = domain.UserSecurityPolicy{
			UserID:          userID,
			LoginStepUpMode: domain.LoginStepUpModeNone,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
	}
	if policy.ForcePasswordChangeNextLogin == enabled {
		return
	}
	policy.ForcePasswordChangeNextLogin = enabled
	policy.UpdatedAt = time.Now().UTC()
	_ = s.store.UpsertUserSecurityPolicy(policy)
}

func (s *Service) RemoveMemberForActor(actor rbac.ActorContext, orgID, userID string) error {
	member, err := s.store.GetOrgMember(orgID, userID)
	if err != nil {
		return err
	}
	if err := s.requireMemberWriteScope(actor, orgID, userID, nil, false); err != nil {
		return err
	}
	if err := s.requireActorCanManageTargetMember(actor, orgID, userID); err != nil {
		return err
	}
	if s.isOrgOwner(orgID, userID) {
		return fmt.Errorf("organization owner cannot be removed")
	}
	if !actor.IsOwnerOrSuper && rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgMembersWrite) == domain.RoleDataScopeDepartmentAndSub {
		_, allowedDepts, scopeErr := s.ResolveActorAllowedDepartments(orgID, actor.UserID)
		if scopeErr != nil {
			return scopeErr
		}
		_, outOfScopeDepts, splitErr := s.splitTargetMemberDepartmentsByScope(orgID, userID, allowedDepts)
		if splitErr != nil {
			return splitErr
		}
		if len(outOfScopeDepts) > 0 {
			return fmt.Errorf("forbidden: cannot remove a member who also belongs to departments outside operator scope")
		}
	}

	return s.offboardOrgMember(orgID, userID, member, true)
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
	return s.offboardOrgMember(orgID, userID, member, false)
}

func (s *Service) offboardOrgMember(orgID, userID string, member domain.OrgMember, freezeManagedAndRevokeInvites bool) error {
	if err := s.store.DeleteOrgMember(orgID, userID); err != nil {
		return err
	}
	_ = s.store.DeleteOrgResourceDelegationsByUser(orgID, userID)
	_ = s.store.ReplaceRoleBindingsBySubject(domain.RoleScopeOrg, orgID, domain.RoleSubjectUser, userID, nil)
	for _, app := range s.store.ListAppsByOrg(orgID) {
		if bindings, bErr := s.store.ListAppRoleBindings(app.ID); bErr == nil {
			for _, b := range bindings {
				if b.SubjectType == domain.AppRoleSubjectUser && b.SubjectID == userID {
					_ = s.store.DeleteAppRoleBinding(app.ID, b.ID)
				}
			}
		}
	}
	now := time.Now().UTC()
	s.revokeOrgAppAccessForUser(orgID, userID, now)
	if freezeManagedAndRevokeInvites {
		var removedUserEmail string
		if user, err := s.store.GetUser(userID); err == nil {
			removedUserEmail = user.Email
			if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID == orgID {
				user.Status = domain.UserFrozen
				if user.FreezeSource != domain.FreezeSourcePlatform {
					user.FreezeSource = domain.FreezeSourceOrg
				}
				user.FreezeReason = "Offboarded from organization"
				user.AuthVersion++
				_ = s.store.UpdateUserAndInvalidateAuth(user)
				runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
			}
		}
		s.revokePendingInvitationsForEmails(orgID, member.Email, removedUserEmail)
	}
	s.rbac.InvalidateUserCache(userID)
	runtimekv.Default().PublishInvalidation("rbac_org", orgID)
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	return nil
}

func (s *Service) revokePendingInvitationsForEmails(orgID string, emails ...string) {
	seen := make(map[string]struct{}, len(emails))
	for _, raw := range emails {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		_ = s.store.RevokePendingOrgInvitationsByEmail(orgID, trimmed)
	}
}

type ManagedEmailCheckResult struct {
	Exists         bool   `json:"exists"`
	IsMember       bool   `json:"is_member"`
	DomainVerified bool   `json:"domain_verified"`
	AccountType    string `json:"account_type,omitempty"`
}

func (s *Service) CheckManagedMemberEmail(orgID, email string) (ManagedEmailCheckResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return ManagedEmailCheckResult{}, fmt.Errorf("valid email is required")
	}
	domainVerified := s.isEmailDomainVerifiedForOrg(orgID, email)
	user, err := s.store.FindUserByEmail(email)
	if err != nil {
		return ManagedEmailCheckResult{Exists: false, IsMember: false, DomainVerified: domainVerified}, nil
	}
	isMember := false
	if _, mErr := s.store.GetOrgMember(orgID, user.ID); mErr == nil {
		isMember = true
	}
	return ManagedEmailCheckResult{
		Exists:         true,
		IsMember:       isMember,
		DomainVerified: domainVerified,
		AccountType:    string(user.AccountType),
	}, nil
}

func (s *Service) revokeOrgAppAccessForUser(orgID, userID string, now time.Time) {
	_ = s.store.ClearSessionsActiveOrgByUser(userID, orgID)
	_ = s.store.RevokeRefreshTokensByUserAndOrg(userID, orgID)
	apps := s.store.ListAppsByOrg(orgID)
	if len(apps) > 0 {
		appIDs := make([]string, 0, len(apps))
		clientIDs := make([]string, 0, len(apps))
		for _, app := range apps {
			appIDs = append(appIDs, app.ID)
			clientIDs = append(clientIDs, app.ClientID)
		}
		_ = s.store.BatchBumpAppUsersAccessVersion(appIDs, []string{userID}, now)
		_ = s.store.BatchRevokeRefreshTokensForClientsAndUsers(clientIDs, []string{userID})
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
}
