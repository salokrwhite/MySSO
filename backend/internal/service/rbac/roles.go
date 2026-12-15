package rbac

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/store"
)

func isReservedBuiltinRoleCode(scope domain.RoleScope, code string) bool {
	code = strings.ToLower(strings.TrimSpace(code))
	if scope == domain.RoleScopePlatform {
		switch code {
		case domain.RoleCodePlatformSuperAdmin,
			domain.RoleCodePlatformSecurityAdmin,
			domain.RoleCodePlatformAppReviewer,
			domain.RoleCodePlatformUserOperator:
			return true
		}
		return false
	}
	switch code {
	case domain.RoleCodeOrgOwner,
		domain.RoleCodeOrgAdmin,
		domain.RoleCodeOrgDeveloper,
		domain.RoleCodeOrgMember:
		return true
	}
	return false
}

func validateTargetPermissionsForActor(actor ActorContext, scope domain.RoleScope, targetDataScope domain.RoleDataScope, perms []string) error {
	normalizedScope, err := NormalizeDataScope(targetDataScope)
	if err != nil {
		return err
	}
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == "*" || p == domain.PermPlatformWildcard || p == domain.PermOrgWildcard {
			if !actor.IsOwnerOrSuper {
				return fmt.Errorf("forbidden: wildcard permission requires owner or super administrator privilege")
			}
			continue
		}
		if !HasPermission(actor.Perms, p) {
			return fmt.Errorf("forbidden: cannot grant or manage permission %s not held by operator", p)
		}
		if scope == domain.RoleScopeOrg && !actor.IsOwnerOrSuper {
			actorScope := EffectiveScopeFor(actor.ScopeMap, p)
			if DataScopeRank(actorScope) < DataScopeRank(normalizedScope) {
				return fmt.Errorf("forbidden: cannot grant broader data_scope (%s) than operator holds for %s", normalizedScope, p)
			}
		}
	}
	return nil
}

func (s *Service) validateSubjectBelongsToScope(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string) error {
	subjectID = strings.TrimSpace(subjectID)
	if subjectID == "" {
		return fmt.Errorf("subject_id is required")
	}
	if scope == domain.RoleScopePlatform {
		if subjectType != domain.RoleSubjectUser {
			return fmt.Errorf("platform role bindings only support user subjects")
		}
		u, err := s.store.GetUser(subjectID)
		if err != nil {
			return fmt.Errorf("target user not found")
		}
		if u.AccountType == domain.AccountTypeManaged {
			return fmt.Errorf("managed organization account cannot be bound to platform administrator roles")
		}
		return nil
	}
	switch subjectType {
	case domain.RoleSubjectUser:
		if _, err := s.store.GetOrgMember(orgID, subjectID); err != nil {
			return fmt.Errorf("target user is not a member of this organization")
		}
		return nil
	case domain.RoleSubjectGroup:
		g, err := s.store.GetDeveloperGroup(subjectID)
		if err != nil || g.OrgID != orgID {
			return fmt.Errorf("target group does not belong to this organization")
		}
		return nil
	case domain.RoleSubjectDepartment:
		d, err := s.store.GetOrgDepartment(subjectID)
		if err != nil || d.OrgID != orgID {
			return fmt.Errorf("target department does not belong to this organization")
		}
		return nil
	default:
		return fmt.Errorf("unsupported subject_type")
	}
}

func (s *Service) ListRoles(scope domain.RoleScope, orgID string) ([]domain.RBACRole, error) {
	return s.store.ListRoles(scope, orgID)
}

func (s *Service) CreateRole(actor ActorContext, scope domain.RoleScope, orgID, code, name, description string, dataScope domain.RoleDataScope, permissions []string) (domain.RBACRole, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return domain.RBACRole{}, fmt.Errorf("role code and name are required")
	}
	if isReservedBuiltinRoleCode(scope, code) {
		return domain.RBACRole{}, fmt.Errorf("role code %s is reserved for builtin roles", code)
	}
	normalizedDataScope, err := NormalizeDataScope(dataScope)
	if err != nil {
		return domain.RBACRole{}, err
	}
	if scope == domain.RoleScopePlatform {
		normalizedDataScope = domain.RoleDataScopeAll
	}
	normalizedPerms := normalizePermissions(scope, permissions)
	if err := validateTargetPermissionsForActor(actor, scope, normalizedDataScope, normalizedPerms); err != nil {
		return domain.RBACRole{}, err
	}
	now := time.Now().UTC()
	role := domain.RBACRole{
		ID:          "role_" + uuid.NewString(),
		Scope:       scope,
		OrgID:       orgID,
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(description),
		IsBuiltin:   false,
		DataScope:   normalizedDataScope,
		Permissions: normalizedPerms,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRole(role); err != nil {
		return domain.RBACRole{}, err
	}
	s.publishRoleMutationInvalidation(scope, orgID)
	return role, nil
}

func (s *Service) UpdateRole(actor ActorContext, scope domain.RoleScope, orgID, roleID, name, description string, dataScope domain.RoleDataScope, permissions []string) (domain.RBACRole, error) {
	existing, err := s.store.GetRole(roleID)
	if err != nil {
		return domain.RBACRole{}, err
	}
	if existing.Scope != scope || existing.OrgID != orgID {
		return domain.RBACRole{}, fmt.Errorf("role not found in this scope")
	}
	if existing.IsBuiltin || existing.Code == domain.RoleCodePlatformSuperAdmin || existing.Code == domain.RoleCodeOrgOwner {
		return domain.RBACRole{}, fmt.Errorf("cannot modify builtin role")
	}
	if err := validateTargetPermissionsForActor(actor, scope, existing.DataScope, existing.Permissions); err != nil {
		return domain.RBACRole{}, err
	}
	normalizedDataScope := existing.DataScope
	if strings.TrimSpace(string(dataScope)) != "" {
		normalizedDataScope, err = NormalizeDataScope(dataScope)
		if err != nil {
			return domain.RBACRole{}, err
		}
	} else if DataScopeRank(normalizedDataScope) == 0 {
		normalizedDataScope = domain.RoleDataScopeAll
	}
	if scope == domain.RoleScopePlatform {
		normalizedDataScope = domain.RoleDataScopeAll
	}
	normalizedPerms := normalizePermissions(scope, permissions)
	if err := validateTargetPermissionsForActor(actor, scope, normalizedDataScope, normalizedPerms); err != nil {
		return domain.RBACRole{}, err
	}
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.Description = strings.TrimSpace(description)
	existing.DataScope = normalizedDataScope
	existing.Permissions = normalizedPerms
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateRole(existing); err != nil {
		return domain.RBACRole{}, err
	}
	s.publishRoleMutationInvalidation(scope, orgID)
	return existing, nil
}

func (s *Service) DeleteRole(actor ActorContext, scope domain.RoleScope, orgID, roleID string) error {
	existing, err := s.store.GetRole(roleID)
	if err != nil {
		return err
	}
	if existing.Scope != scope || existing.OrgID != orgID {
		return fmt.Errorf("role not found in this scope")
	}
	if existing.IsBuiltin {
		return fmt.Errorf("cannot delete builtin role")
	}
	if err := validateTargetPermissionsForActor(actor, scope, existing.DataScope, existing.Permissions); err != nil {
		return err
	}
	if err := s.store.DeleteRole(roleID); err != nil {
		return err
	}
	s.publishRoleMutationInvalidation(scope, orgID)
	return nil
}

func (s *Service) publishRoleMutationInvalidation(scope domain.RoleScope, orgID string) {
	if scope == domain.RoleScopeOrg {
		s.InvalidateOrgCache(orgID)
		runtimekv.Default().PublishInvalidation("rbac_org", orgID)
		runtimekv.Default().PublishInvalidation("gateway_org", orgID)
		return
	}
	s.InvalidatePlatformCache()
	runtimekv.Default().PublishInvalidation("rbac_platform", "")
	runtimekv.Default().PublishInvalidation("gateway_all", "")
}

func (s *Service) publishBindingMutationInvalidation(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string) {
	if scope == domain.RoleScopeOrg {
		s.InvalidateOrgCache(orgID)
		runtimekv.Default().PublishInvalidation("rbac_org", orgID)
		if subjectType == domain.RoleSubjectUser && subjectID != "" {
			runtimekv.Default().PublishInvalidation("gateway_user", subjectID)
		} else {
			runtimekv.Default().PublishInvalidation("gateway_org", orgID)
		}
		return
	}
	s.InvalidatePlatformCache()
	runtimekv.Default().PublishInvalidation("rbac_platform", "")
	if subjectType == domain.RoleSubjectUser && subjectID != "" {
		runtimekv.Default().PublishInvalidation("gateway_user", subjectID)
	}
}

func (s *Service) ListBindings(scope domain.RoleScope, orgID string) ([]domain.RoleBinding, error) {
	bindings, err := s.store.ListRoleBindings(scope, orgID)
	if err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return bindings, nil
	}

	userIDs := make([]string, 0)
	hasGroups := false
	hasDepts := false
	for _, b := range bindings {
		switch b.SubjectType {
		case domain.RoleSubjectUser:
			userIDs = append(userIDs, b.SubjectID)
		case domain.RoleSubjectGroup:
			hasGroups = true
		case domain.RoleSubjectDepartment:
			hasDepts = true
		}
	}

	usersMap, _ := s.store.GetUsersByIDs(userIDs)
	orgMemberSet := map[string]struct{}{}
	if scope == domain.RoleScopeOrg && len(userIDs) > 0 {
		if validMembers, fErr := s.store.FilterOrgMemberUserIDs(orgID, userIDs); fErr == nil {
			for _, uid := range validMembers {
				orgMemberSet[uid] = struct{}{}
			}
		}
	}
	groupNames := map[string]string{}
	if hasGroups && scope == domain.RoleScopeOrg {
		if groups, gErr := s.store.ListDeveloperGroupsByOrg(orgID); gErr == nil {
			for _, g := range groups {
				groupNames[g.ID] = g.Name
			}
		}
	}
	deptNames := map[string]string{}
	if hasDepts && scope == domain.RoleScopeOrg {
		if depts, dErr := s.store.ListOrgDepartments(orgID); dErr == nil {
			for _, d := range depts {
				deptNames[d.ID] = d.Name
			}
		}
	}

	for i := range bindings {
		switch bindings[i].SubjectType {
		case domain.RoleSubjectUser:
			if scope == domain.RoleScopeOrg {
				if _, isMember := orgMemberSet[bindings[i].SubjectID]; !isMember {
					continue
				}
			}
			if u, ok := usersMap[bindings[i].SubjectID]; ok {
				if strings.TrimSpace(u.DisplayName) != "" {
					bindings[i].SubjectName = fmt.Sprintf("%s (%s)", u.DisplayName, u.Email)
				} else {
					bindings[i].SubjectName = u.Email
				}
			}
		case domain.RoleSubjectGroup:
			if name, ok := groupNames[bindings[i].SubjectID]; ok {
				bindings[i].SubjectName = name
			} else if scope != domain.RoleScopeOrg {
				if g, gErr := s.store.GetDeveloperGroup(bindings[i].SubjectID); gErr == nil {
					bindings[i].SubjectName = g.Name
				}
			}
		case domain.RoleSubjectDepartment:
			if name, ok := deptNames[bindings[i].SubjectID]; ok {
				bindings[i].SubjectName = name
			}
		}
	}
	return bindings, nil
}

func (s *Service) validateRoleAssignableByActor(actor ActorContext, scope domain.RoleScope, role domain.RBACRole) error {
	if role.Code == domain.RoleCodePlatformSuperAdmin || role.Code == domain.RoleCodeOrgOwner {
		if !actor.IsOwnerOrSuper {
			return fmt.Errorf("forbidden: only owner or super administrator can assign or revoke %s", role.Code)
		}
	}
	return validateTargetPermissionsForActor(actor, scope, role.DataScope, role.Permissions)
}

func (s *Service) ValidateRoleAssignable(actor ActorContext, scope domain.RoleScope, orgID, roleID string) (domain.RBACRole, error) {
	role, err := s.store.GetRole(strings.TrimSpace(roleID))
	if err != nil {
		return domain.RBACRole{}, err
	}
	if role.Scope != scope || role.OrgID != orgID {
		return domain.RBACRole{}, fmt.Errorf("role does not belong to target scope")
	}
	if err := s.validateRoleAssignableByActor(actor, scope, role); err != nil {
		return domain.RBACRole{}, err
	}
	return role, nil
}

func (s *Service) syncUserLegacyAdminRole(userID string) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return
	}
	superRole, err := s.store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		return
	}
	bindings, err := s.store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{userID})
	if err != nil {
		return
	}
	hasSuper := false
	for _, b := range bindings {
		if b.RoleID == superRole.ID {
			hasSuper = true
			break
		}
	}
	user, err := s.store.GetUser(userID)
	if err != nil {
		return
	}
	if hasSuper && user.Role != domain.RoleAdmin {
		user.Role = domain.RoleAdmin
		user.MFAEnabled = false
		user.MFAMethod = ""
		user.MFASecret = ""
		user.AuthVersion++
		_ = s.store.UpdateUserAndInvalidateAuth(user)
		runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
	} else if !hasSuper && user.Role == domain.RoleAdmin {
		user.Role = domain.RoleUser
		user.AuthVersion++
		_ = s.store.UpdateUserAndInvalidateAuth(user)
		runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
	}
}

func (s *Service) BindRole(actor ActorContext, scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID, roleID string) (domain.RoleBinding, error) {
	subjectID = strings.TrimSpace(subjectID)
	if !actor.IsOwnerOrSuper && subjectType == domain.RoleSubjectUser && actor.UserID != "" && actor.UserID == subjectID {
		return domain.RoleBinding{}, fmt.Errorf("forbidden: cannot modify your own role bindings")
	}
	role, err := s.store.GetRole(roleID)
	if err != nil {
		return domain.RoleBinding{}, err
	}
	if role.Scope != scope || role.OrgID != orgID {
		return domain.RoleBinding{}, fmt.Errorf("role does not belong to target scope")
	}
	if err := s.validateRoleAssignableByActor(actor, scope, role); err != nil {
		return domain.RoleBinding{}, err
	}
	if err := s.validateSubjectBelongsToScope(scope, orgID, subjectType, subjectID); err != nil {
		return domain.RoleBinding{}, err
	}
	binding := domain.RoleBinding{
		ID:          "rb_" + uuid.NewString(),
		Scope:       scope,
		OrgID:       orgID,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		RoleID:      roleID,
		RoleCode:    role.Code,
		RoleName:    role.Name,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.store.CreateRoleBinding(binding); err != nil {
		return domain.RoleBinding{}, err
	}
	if scope == domain.RoleScopePlatform && subjectType == domain.RoleSubjectUser {
		s.syncUserLegacyAdminRole(subjectID)
	}
	s.publishBindingMutationInvalidation(scope, orgID, subjectType, subjectID)
	return binding, nil
}

func (s *Service) UnbindRole(actor ActorContext, scope domain.RoleScope, orgID, bindingID string) error {
	bindings, err := s.store.ListRoleBindings(scope, orgID)
	if err != nil {
		return err
	}
	var target *domain.RoleBinding
	for i := range bindings {
		if bindings[i].ID == bindingID {
			target = &bindings[i]
			break
		}
	}
	if target == nil {
		return store.ErrNotFound
	}
	isSelfUser := target.SubjectType == domain.RoleSubjectUser && actor.UserID != "" && actor.UserID != "system" && actor.UserID == target.SubjectID
	if !actor.IsOwnerOrSuper && isSelfUser {
		return fmt.Errorf("forbidden: cannot modify your own role bindings")
	}
	if role, rErr := s.store.GetRole(target.RoleID); rErr == nil {
		if err := s.validateRoleAssignableByActor(actor, scope, role); err != nil {
			return err
		}
		if target.RoleCode == "" {
			target.RoleCode = role.Code
		}
	} else if target.RoleCode == domain.RoleCodePlatformSuperAdmin || target.RoleCode == domain.RoleCodeOrgOwner {
		if !actor.IsOwnerOrSuper {
			return fmt.Errorf("forbidden: only owner or super administrator can revoke %s", target.RoleCode)
		}
	}
	if isSelfUser && (target.RoleCode == domain.RoleCodePlatformSuperAdmin || target.RoleCode == domain.RoleCodeOrgOwner) {
		return fmt.Errorf("cannot remove super administrator or organization owner role from your own account")
	}
	if scope == domain.RoleScopeOrg && target.RoleCode == domain.RoleCodeOrgOwner && target.SubjectType == domain.RoleSubjectUser {
		if org, orgErr := s.store.GetOrganization(orgID); orgErr == nil && org.OwnerUserID == target.SubjectID {
			return fmt.Errorf("cannot remove organization owner role from primary organization owner")
		}
	}
	protectLastSuperOrOwner := target.RoleCode == domain.RoleCodePlatformSuperAdmin || target.RoleCode == domain.RoleCodeOrgOwner
	if err := s.store.DeleteRoleBindingProtected(bindingID, protectLastSuperOrOwner); err != nil {
		return err
	}
	if scope == domain.RoleScopePlatform && target.SubjectType == domain.RoleSubjectUser {
		s.syncUserLegacyAdminRole(target.SubjectID)
	}
	s.publishBindingMutationInvalidation(scope, orgID, target.SubjectType, target.SubjectID)
	return nil
}

func (s *Service) ReplaceSubjectRoles(actor ActorContext, scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, roleIDs []string) error {
	subjectID = strings.TrimSpace(subjectID)
	if err := s.validateSubjectBelongsToScope(scope, orgID, subjectType, subjectID); err != nil {
		return err
	}
	isSelfUser := subjectType == domain.RoleSubjectUser && actor.UserID != "" && actor.UserID != "system" && actor.UserID == subjectID
	if !actor.IsOwnerOrSuper && isSelfUser {
		return fmt.Errorf("forbidden: cannot modify your own role bindings")
	}

	currentBindings, err := s.store.ListRoleBindingsBySubjects(scope, orgID, subjectType, []string{subjectID})
	if err != nil {
		return err
	}
	currentRoleSet := make(map[string]struct{}, len(currentBindings))
	for _, b := range currentBindings {
		currentRoleSet[b.RoleID] = struct{}{}
	}

	cleanRoleIDs := make([]string, 0, len(roleIDs))
	targetRoleSet := make(map[string]struct{}, len(roleIDs))
	for _, rawID := range roleIDs {
		rid := strings.TrimSpace(rawID)
		if rid == "" {
			continue
		}
		if _, dup := targetRoleSet[rid]; dup {
			continue
		}
		targetRoleSet[rid] = struct{}{}
		cleanRoleIDs = append(cleanRoleIDs, rid)
	}
	loadedTargetRoles, _ := s.store.GetRolesByIDs(cleanRoleIDs)
	targetRoles := make([]domain.RBACRole, 0, len(cleanRoleIDs))
	for _, rid := range cleanRoleIDs {
		role, ok := loadedTargetRoles[rid]
		if !ok || role.Scope != scope || role.OrgID != orgID {
			return fmt.Errorf("role %s does not belong to target scope", rid)
		}
		targetRoles = append(targetRoles, role)
	}

	// Privilege attenuation on added roles
	for _, role := range targetRoles {
		if _, alreadyBound := currentRoleSet[role.ID]; !alreadyBound {
			if err := s.validateRoleAssignableByActor(actor, scope, role); err != nil {
				return err
			}
		}
	}
	// Privilege attenuation on removed roles
	removedRoleIDs := make([]string, 0)
	for _, b := range currentBindings {
		if _, kept := targetRoleSet[b.RoleID]; !kept {
			removedRoleIDs = append(removedRoleIDs, b.RoleID)
		}
	}
	if len(removedRoleIDs) > 0 {
		loadedRemovedRoles, _ := s.store.GetRolesByIDs(removedRoleIDs)
		for _, rid := range removedRoleIDs {
			if role, ok := loadedRemovedRoles[rid]; ok {
				if err := s.validateRoleAssignableByActor(actor, scope, role); err != nil {
					return err
				}
			}
		}
	}

	protectedCode := domain.RoleCodeOrgOwner
	if scope == domain.RoleScopePlatform {
		protectedCode = domain.RoleCodePlatformSuperAdmin
	}
	if protectedRole, err := s.store.FindRoleByCode(scope, orgID, protectedCode); err == nil {
		keepingProtected := slices.Contains(cleanRoleIDs, protectedRole.ID)
		_, hadProtected := currentRoleSet[protectedRole.ID]
		if isSelfUser && hadProtected && !keepingProtected {
			return fmt.Errorf("cannot remove super administrator or organization owner role from your own account")
		}
		if scope == domain.RoleScopeOrg && subjectType == domain.RoleSubjectUser && !keepingProtected {
			if org, orgErr := s.store.GetOrganization(orgID); orgErr == nil && org.OwnerUserID == subjectID {
				return fmt.Errorf("cannot remove organization owner role from primary organization owner")
			}
		}
	}

	now := time.Now().UTC()
	nextBindings := make([]domain.RoleBinding, 0, len(targetRoles))
	existingIDByRole := make(map[string]domain.RoleBinding, len(currentBindings))
	for _, b := range currentBindings {
		existingIDByRole[b.RoleID] = b
	}
	for _, role := range targetRoles {
		if prev, ok := existingIDByRole[role.ID]; ok {
			nextBindings = append(nextBindings, prev)
			continue
		}
		nextBindings = append(nextBindings, domain.RoleBinding{
			ID:          "rb_" + uuid.NewString(),
			Scope:       scope,
			OrgID:       orgID,
			SubjectType: subjectType,
			SubjectID:   subjectID,
			RoleID:      role.ID,
			RoleCode:    role.Code,
			RoleName:    role.Name,
			CreatedAt:   now,
		})
	}
	if err := s.store.ReplaceRoleBindingsBySubjectProtected(scope, orgID, subjectType, subjectID, nextBindings, true); err != nil {
		return err
	}
	if scope == domain.RoleScopePlatform && subjectType == domain.RoleSubjectUser {
		s.syncUserLegacyAdminRole(subjectID)
	}
	s.publishBindingMutationInvalidation(scope, orgID, subjectType, subjectID)
	return nil
}
