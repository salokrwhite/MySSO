package admin

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/store"
	"strings"
	"time"
)

func (s *AdminService) hasAnotherActiveSuperAdmin(excludeUserID string) bool {
	ok, err := s.deps.Store.HasOtherActivePlatformAdmin(excludeUserID)
	return err == nil && ok
}

func (s *AdminService) syncPlatformSuperAdminBinding(adminID, userID string, shouldHoldSuperAdmin bool) error {
	superRole, err := s.deps.Store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin)
	if err != nil {
		return err
	}
	bindings, err := s.deps.Store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{userID})
	if err != nil {
		return err
	}
	var existingSuperBindingID string
	for _, b := range bindings {
		if b.RoleID == superRole.ID {
			existingSuperBindingID = b.ID
			break
		}
	}
	if shouldHoldSuperAdmin && existingSuperBindingID == "" {
		binding := domain.RoleBinding{
			ID:          "rb_" + uuid.NewString(),
			Scope:       domain.RoleScopePlatform,
			OrgID:       "",
			SubjectType: domain.RoleSubjectUser,
			SubjectID:   userID,
			RoleID:      superRole.ID,
			RoleCode:    superRole.Code,
			RoleName:    superRole.Name,
			CreatedAt:   time.Now().UTC(),
		}
		if err := s.deps.Store.CreateRoleBinding(binding); err != nil {
			return err
		}
		runtimekv.Default().PublishInvalidation("rbac_platform", "")
		s.audit.Record(adminID, domain.RoleAdmin, "admin.role_binding.create", binding.ID, map[string]any{
			"user_id": userID,
			"role_id": superRole.ID,
		})
	} else if !shouldHoldSuperAdmin && existingSuperBindingID != "" {
		if err := s.deps.Store.DeleteRoleBindingProtected(existingSuperBindingID, true); err != nil {
			return err
		}
		runtimekv.Default().PublishInvalidation("rbac_platform", "")
		s.audit.Record(adminID, domain.RoleAdmin, "admin.role_binding.delete", existingSuperBindingID, map[string]any{
			"user_id": userID,
			"role_id": superRole.ID,
		})
	}
	return nil
}
func (s *AdminService) isProtectedPlatformAdminAccount(target domain.User) bool {
	if target.Role == domain.RoleAdmin {
		return true
	}
	bindings, err := s.deps.Store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{target.ID})
	return err == nil && len(bindings) > 0
}

func (s *AdminService) UpdateUserAnnouncementWithActor(adminID string, actorIsSuperAdmin bool, userID string, enabled bool, content string) error {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return err
	}
	if !actorIsSuperAdmin && s.isProtectedPlatformAdminAccount(user) {
		return fmt.Errorf("forbidden: only super administrators can modify administrator announcements")
	}
	content = strings.TrimSpace(content)
	if enabled && content == "" {
		return fmt.Errorf("announcement content is required")
	}
	if err := s.deps.Store.UpdateUserAnnouncement(userID, enabled, content); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user.announcement.update", userID, map[string]any{
		"email":   user.Email,
		"enabled": enabled,
		"content": content,
	})
	return nil
}

func (s *AdminService) CreateUser(adminID string, input CreateUserInput) (domain.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	displayName := strings.TrimSpace(input.DisplayName)
	password := strings.TrimSpace(input.Password)
	country := strings.ToUpper(strings.TrimSpace(input.Country))
	if country == "" {
		country = "CN"
	}
	if email == "" || password == "" {
		return domain.User{}, fmt.Errorf("email and password are required")
	}
	if input.Role != domain.RoleAdmin && input.Role != domain.RoleDeveloper && input.Role != domain.RoleUser {
		return domain.User{}, fmt.Errorf("unsupported role")
	}
	if input.Role == domain.RoleAdmin && !input.ActorIsSuperAdmin {
		return domain.User{}, fmt.Errorf("forbidden: only super administrators can create admin accounts")
	}
	pwdPolicy := s.getPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(password, email, pwdPolicy); err != nil {
		return domain.User{}, err
	}
	if input.Status != domain.UserActive && input.Status != domain.UserFrozen {
		return domain.User{}, fmt.Errorf("unsupported status")
	}
	if _, err := s.deps.Store.FindUserByEmail(email); err == nil {
		return domain.User{}, fmt.Errorf("user already exists")
	}
	if displayName == "" {
		displayName = deriveAdminDisplayName(email)
	}
	freezeReason := normalizeFreezeReason(input.FreezeReason)

	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}

	now := time.Now().UTC()
	freezeSource := ""
	if input.Status == domain.UserFrozen {
		freezeSource = domain.FreezeSourcePlatform
	}
	user := domain.User{
		ID:                uuid.NewString(),
		Country:           country,
		Email:             email,
		EmailVerified:     true,
		DisplayName:       displayName,
		Password:          passwordHash,
		PasswordChangedAt: &now,
		Role:              input.Role,
		Status:            input.Status,
		FreezeReason:      freezeReason,
		FreezeSource:      freezeSource,
		MFAEnabled:        false,
		MFAMethod:         "",
		MFASecret:         "",
		CreatedAt:         now,
	}
	if err := s.deps.Store.CreateUser(user); err != nil {
		return domain.User{}, err
	}
	if user.Role == domain.RoleAdmin {
		if err := s.syncPlatformSuperAdminBinding(adminID, user.ID, true); err != nil {
			if rollbackErr := s.deps.Store.DeleteUser(user.ID); rollbackErr != nil {
				return domain.User{}, fmt.Errorf("%w; rollback failed: %v", err, rollbackErr)
			}
			return domain.User{}, err
		}
	}
	passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, passwordHash, pwdPolicy.HistoryCount)
	if input.ForcePasswordChange {
		policy := auth.DefaultUserSecurityPolicy(user.ID)
		policy.ForcePasswordChangeNextLogin = true
		_ = s.deps.Store.UpsertUserSecurityPolicy(policy)
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user.create", user.ID, map[string]any{
		"email":         user.Email,
		"display_name":  user.DisplayName,
		"role":          user.Role,
		"status":        user.Status,
		"freeze_reason": user.FreezeReason,
	})
	return user, nil
}

func (s *AdminService) UpdateUser(adminID, userID string, input UpdateUserInput) (domain.User, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	displayName := strings.TrimSpace(input.DisplayName)
	phone := strings.TrimSpace(input.Phone)
	password := strings.TrimSpace(input.Password)
	country := strings.ToUpper(strings.TrimSpace(input.Country))
	gender := strings.TrimSpace(user.Gender)

	if input.Gender != nil {
		gender = strings.TrimSpace(*input.Gender)
	}

	if email == "" {
		return domain.User{}, fmt.Errorf("email is required")
	}
	if displayName == "" {
		displayName = deriveAdminDisplayName(email)
	}
	if country == "" {
		country = "CN"
	}
	freezeReason := normalizeFreezeReason(input.FreezeReason)
	if input.Role != domain.RoleAdmin && input.Role != domain.RoleDeveloper && input.Role != domain.RoleUser {
		return domain.User{}, fmt.Errorf("unsupported role")
	}
	if input.Status != domain.UserActive && input.Status != domain.UserFrozen && input.Status != domain.UserPending {
		return domain.User{}, fmt.Errorf("unsupported status")
	}
	if existingUser, err := s.deps.Store.FindUserByEmail(email); err == nil && existingUser.ID != user.ID {
		return domain.User{}, fmt.Errorf("user already exists")
	}
	if phone != "" {
		if existingUser, err := s.deps.Store.FindUserByPhone(phone); err == nil && existingUser.ID != user.ID {
			return domain.User{}, fmt.Errorf("phone already bound")
		}
	}
	var pwdPolicy passwordpolicy.Policy
	if password != "" {
		pwdPolicy = s.getPasswordPolicy()
		if err := passwordpolicy.ValidatePassword(password, email, pwdPolicy); err != nil {
			return domain.User{}, err
		}
	}
	if !input.ActorIsSuperAdmin {
		if s.isProtectedPlatformAdminAccount(user) {
			return domain.User{}, fmt.Errorf("forbidden: only super administrators can modify administrator accounts")
		}
		if input.Role == domain.RoleAdmin {
			return domain.User{}, fmt.Errorf("forbidden: only super administrators can assign admin role")
		}
	}
	if s.isPlatformSuperAdminUser(user) {
		removingAdminRole := user.Role == domain.RoleAdmin && input.Role != domain.RoleAdmin
		losingSuperAdmin := removingAdminRole || input.Status != domain.UserActive
		if losingSuperAdmin {
			if adminID == user.ID {
				return domain.User{}, fmt.Errorf("cannot demote or freeze your own administrator account")
			}
			if !s.hasAnotherActiveSuperAdmin(user.ID) {
				return domain.User{}, fmt.Errorf("cannot demote or freeze the last active super administrator")
			}
		}
	}

	before := user
	user.Email = email
	user.DisplayName = displayName
	user.Phone = phone
	user.Role = input.Role
	user.Status = input.Status
	user.FreezeReason = freezeReason
	user.Country = country
	user.Gender = gender
	if user.Status == domain.UserFrozen {
		user.FreezeSource = domain.FreezeSourcePlatform
	} else {
		user.FreezeReason = ""
		user.FreezeSource = ""
	}
	passwordUpdated := false
	if password != "" {
		passwordHash, hashErr := security.HashPassword(password)
		if hashErr != nil {
			return domain.User{}, hashErr
		}
		now := time.Now().UTC()
		user.Password = passwordHash
		user.PasswordChangedAt = &now
		passwordUpdated = true
	}

	if input.CanCreateOrg != nil && user.AccountType != domain.AccountTypeManaged {
		user.CanCreateOrg = *input.CanCreateOrg
	}

	requiresAuthInvalidation := passwordUpdated ||
		before.Role != user.Role ||
		!strings.EqualFold(strings.TrimSpace(before.Email), strings.TrimSpace(user.Email)) ||
		strings.TrimSpace(before.Phone) != strings.TrimSpace(user.Phone) ||
		(user.Status != domain.UserActive && before.Status != user.Status)
	if requiresAuthInvalidation {
		user.AuthVersion++
		err = s.deps.Store.UpdateUserAndInvalidateAuth(user)
	} else {
		err = s.deps.Store.UpdateUser(user)
	}
	if err != nil {
		return domain.User{}, err
	}
	if before.Role != user.Role && (before.Role == domain.RoleAdmin || user.Role == domain.RoleAdmin) {
		if syncErr := s.syncPlatformSuperAdminBinding(adminID, user.ID, user.Role == domain.RoleAdmin); syncErr != nil {
			restore := before
			if requiresAuthInvalidation {
				restore.AuthVersion = user.AuthVersion
			}
			var rollbackErr error
			if requiresAuthInvalidation {
				rollbackErr = s.deps.Store.UpdateUserAndInvalidateAuth(restore)
			} else {
				rollbackErr = s.deps.Store.UpdateUser(restore)
			}
			if rollbackErr != nil {
				return domain.User{}, fmt.Errorf("%w; rollback failed: %v", syncErr, rollbackErr)
			}
			return domain.User{}, syncErr
		}
	}
	if passwordUpdated {
		passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, user.Password, pwdPolicy.HistoryCount)
		if input.ForcePasswordChange {
			policy, pErr := s.deps.Store.GetUserSecurityPolicy(user.ID)
			if pErr != nil {
				policy = auth.DefaultUserSecurityPolicy(user.ID)
			}
			policy.ForcePasswordChangeNextLogin = true
			policy.UpdatedAt = time.Now().UTC()
			_ = s.deps.Store.UpsertUserSecurityPolicy(policy)
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	if requiresAuthInvalidation {
		runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user.update", user.ID, map[string]any{
		"changes": map[string]any{
			"email":          [2]string{before.Email, user.Email},
			"display_name":   [2]string{before.DisplayName, user.DisplayName},
			"phone":          [2]string{before.Phone, user.Phone},
			"role":           [2]domain.Role{before.Role, user.Role},
			"status":         [2]domain.UserStatus{before.Status, user.Status},
			"freeze_reason":  [2]string{before.FreezeReason, user.FreezeReason},
			"country":        [2]string{before.Country, user.Country},
			"gender":         [2]string{before.Gender, user.Gender},
			"can_create_org": [2]bool{before.CanCreateOrg, user.CanCreateOrg},
			"password":       passwordUpdated,
		},
	})
	return user, nil
}

func (s *AdminService) FreezeUserWithActor(adminID string, actorIsSuperAdmin bool, userID string, frozen bool, reason string) (domain.User, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	if !actorIsSuperAdmin && s.isProtectedPlatformAdminAccount(user) {
		return domain.User{}, fmt.Errorf("forbidden: only super administrators can modify administrator accounts")
	}
	if s.isPlatformSuperAdminUser(user) {
		if adminID == user.ID {
			return domain.User{}, fmt.Errorf("cannot freeze your own administrator account")
		}
		if frozen && !s.hasAnotherActiveSuperAdmin(user.ID) {
			return domain.User{}, fmt.Errorf("cannot freeze the last active super administrator")
		}
	}
	beforeStatus := user.Status
	beforeReason := user.FreezeReason
	if frozen {
		user.Status = domain.UserFrozen
		user.FreezeSource = domain.FreezeSourcePlatform
		user.FreezeReason = normalizeFreezeReason(reason)
	} else {
		user.Status = domain.UserActive
		user.FreezeSource = ""
		user.FreezeReason = ""
	}
	requiresAuthInvalidation := user.Status != domain.UserActive && beforeStatus != user.Status
	if requiresAuthInvalidation {
		user.AuthVersion++
		err = s.deps.Store.UpdateUserAndInvalidateAuth(user)
	} else {
		err = s.deps.Store.UpdateUser(user)
	}
	if err != nil {
		return domain.User{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	if requiresAuthInvalidation {
		runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	}
	action := "admin.user.unfreeze"
	if frozen {
		action = "admin.user.freeze"
	}
	s.audit.Record(adminID, domain.RoleAdmin, action, user.ID, map[string]any{
		"status_before": beforeStatus,
		"status_after":  user.Status,
		"reason_before": beforeReason,
		"reason_after":  user.FreezeReason,
	})
	return user, nil
}

func (s *AdminService) BatchFreezeUsersWithActor(adminID string, actorIsSuperAdmin bool, userIDs []string, frozen bool, reason string) error {
	if len(userIDs) == 0 {
		return fmt.Errorf("no users selected")
	}
	for _, userID := range userIDs {
		if _, err := s.FreezeUserWithActor(adminID, actorIsSuperAdmin, userID, frozen, reason); err != nil {
			return err
		}
	}
	return nil
}

func normalizeFreezeReason(value string) string {
	value = strings.TrimSpace(value)
	if len([]rune(value)) > 500 {
		value = string([]rune(value)[:500])
	}
	return value
}

func (s *AdminService) DeleteUsersWithActor(adminID string, actorIsSuperAdmin bool, userIDs []string) error {
	if len(userIDs) == 0 {
		return fmt.Errorf("no users selected")
	}
	for _, userID := range userIDs {
		user, err := s.deps.Store.GetUser(userID)
		if err != nil {
			return err
		}
		if !actorIsSuperAdmin && s.isProtectedPlatformAdminAccount(user) {
			return fmt.Errorf("forbidden: only super administrators can delete administrator accounts")
		}
		if s.isProtectedPlatformAdminAccount(user) {
			if adminID == user.ID {
				return fmt.Errorf("cannot delete your own administrator account")
			}
			if s.isPlatformSuperAdminUser(user) && !s.hasAnotherActiveSuperAdmin(user.ID) {
				return fmt.Errorf("cannot delete the last active super administrator")
			}
		}
		if orgs, orgErr := s.deps.Store.ListAllOrganizationsByUser(userID); orgErr == nil {
			for _, o := range orgs {
				if o.OwnerUserID == userID {
					return fmt.Errorf("cannot delete user %s while they still own organization %s", user.Email, o.Name)
				}
			}
		}
		if err := s.deps.Store.DeleteUser(userID); err != nil {
			return err
		}
		runtimekv.Default().PublishInvalidation("gateway_user", userID)
		runtimekv.Default().PublishUserEvent(userID, "auth_invalidated", nil)
		s.audit.Record(adminID, domain.RoleAdmin, "admin.user.delete", userID, map[string]any{"email": user.Email})
	}
	return nil
}

func (s *AdminService) ListUsersPaginated(page, pageSize int, emailKeyword, statusFilter, userID, accountTypeFilter string) (UserListResult, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListUsersPaginated(page, pageSize, emailKeyword, statusFilter, userID, accountTypeFilter)
	if err != nil {
		return UserListResult{}, err
	}
	return UserListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

type AdminUserBatchMeta struct {
	PasskeyCount         int
	AuthorizedApps       []AdminAuthorizedApp
	AnnouncementEnabled  bool
	AnnouncementContent  string
	SecurityPolicy       UserSecurityPolicyView
	ManagedOrgName       string
	ManagedOrgSlug       string
	ManagedOrgOwnerID    string
	ManagedOrgOwnerName  string
	ManagedOrgOwnerEmail string
}

func (s *AdminService) BatchLoadUserMeta(users []domain.User) (map[string]AdminUserBatchMeta, error) {
	out := make(map[string]AdminUserBatchMeta, len(users))
	if len(users) == 0 {
		return out, nil
	}
	userIDs := make([]string, 0, len(users))
	managedOrgIDs := make([]string, 0)
	for _, u := range users {
		userIDs = append(userIDs, u.ID)
		if u.AccountType == domain.AccountTypeManaged && strings.TrimSpace(u.HomeOrgID) != "" {
			managedOrgIDs = append(managedOrgIDs, strings.TrimSpace(u.HomeOrgID))
		}
	}
	passkeyCounts, err := s.deps.Store.CountPasskeysByUsers(userIDs)
	if err != nil {
		return nil, err
	}
	consentsByUser, err := s.deps.Store.ListConsentsByUsers(userIDs)
	if err != nil {
		return nil, err
	}
	orgsByID := make(map[string]domain.Organization)
	ownersByID := make(map[string]domain.User)
	if len(managedOrgIDs) > 0 {
		orgsByID, err = s.deps.Store.GetOrganizationsByIDs(managedOrgIDs)
		if err != nil {
			return nil, err
		}
		ownerIDs := make([]string, 0, len(orgsByID))
		for _, orgItem := range orgsByID {
			if oid := strings.TrimSpace(orgItem.OwnerUserID); oid != "" {
				ownerIDs = append(ownerIDs, oid)
			}
		}
		if len(ownerIDs) > 0 {
			ownersByID, err = s.deps.Store.GetUsersByIDs(ownerIDs)
			if err != nil {
				return nil, err
			}
		}
	}
	totpEnabled := s.isTOTPMFAEnabled()
	phoneEnabled := s.isPhoneVerificationEnabled()
	for _, u := range users {
		consents := consentsByUser[u.ID]
		apps := make([]AdminAuthorizedApp, 0, len(consents))
		seenClients := make(map[string]int, len(consents))
		for _, c := range consents {
			if !c.RevokedAt.IsZero() {
				continue
			}
			if idx, exists := seenClients[c.ClientID]; exists {
				// Merge any distinct scopes into the newest active record for this client_id.
				existing := &apps[idx]
				scopeSet := make(map[string]struct{}, len(existing.Scopes))
				for _, sc := range existing.Scopes {
					scopeSet[sc] = struct{}{}
				}
				for _, sc := range c.Scopes {
					if _, ok := scopeSet[sc]; !ok {
						existing.Scopes = append(existing.Scopes, sc)
						scopeSet[sc] = struct{}{}
					}
				}
				continue
			}
			seenClients[c.ClientID] = len(apps)
			apps = append(apps, AdminAuthorizedApp{
				ID:        c.ID,
				ClientID:  c.ClientID,
				AppName:   c.AppName,
				IconURL:   c.IconURL,
				Scopes:    c.Scopes,
				CreatedAt: c.CreatedAt,
			})
		}
		var policy domain.UserSecurityPolicy
		if u.SecurityPolicy != nil {
			policy = *u.SecurityPolicy
		} else {
			policy = auth.DefaultUserSecurityPolicy(u.ID)
		}
		if policy.LoginStepUpMode == "" {
			policy.LoginStepUpMode = domain.LoginStepUpModeNone
		}
		var managedOrgName, managedOrgSlug, managedOrgOwnerID, managedOrgOwnerName, managedOrgOwnerEmail string
		if u.AccountType == domain.AccountTypeManaged && strings.TrimSpace(u.HomeOrgID) != "" {
			if orgItem, ok := orgsByID[strings.TrimSpace(u.HomeOrgID)]; ok {
				managedOrgName = orgItem.Name
				managedOrgSlug = orgItem.Slug
				managedOrgOwnerID = strings.TrimSpace(orgItem.OwnerUserID)
				if owner, okOwner := ownersByID[managedOrgOwnerID]; okOwner {
					managedOrgOwnerName = strings.TrimSpace(owner.DisplayName)
					managedOrgOwnerEmail = strings.TrimSpace(owner.Email)
				}
			}
		}
		out[u.ID] = AdminUserBatchMeta{
			PasskeyCount:         passkeyCounts[u.ID],
			AuthorizedApps:       apps,
			AnnouncementEnabled:  u.AnnouncementEnabled,
			AnnouncementContent:  strings.TrimSpace(u.AnnouncementContent),
			ManagedOrgName:       managedOrgName,
			ManagedOrgSlug:       managedOrgSlug,
			ManagedOrgOwnerID:    managedOrgOwnerID,
			ManagedOrgOwnerName:  managedOrgOwnerName,
			ManagedOrgOwnerEmail: managedOrgOwnerEmail,
			SecurityPolicy:       s.buildUserSecurityPolicyView(u, policy, totpEnabled, phoneEnabled),
		}
	}
	return out, nil
}

func (s *AdminService) ListUserOperationLogs(userID string, page, pageSize int) (UserOperationLogListResult, error) {
	if _, err := s.deps.Store.GetUser(userID); err != nil {
		return UserOperationLogListResult{}, err
	}
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListUserOperationLogs(userID, page, pageSize)
	if err != nil {
		return UserOperationLogListResult{}, err
	}
	return UserOperationLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *AdminService) DeleteUserOperationLogsWithActor(adminID string, actorIsSuperAdmin bool, userID string, deleteAll bool, startAt, endAt *time.Time) (int64, error) {
	targetUser, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return 0, err
	}
	if !actorIsSuperAdmin && s.isProtectedPlatformAdminAccount(targetUser) {
		return 0, fmt.Errorf("forbidden: only super administrators can delete administrator operation logs")
	}
	if !deleteAll && startAt == nil && endAt == nil {
		return 0, fmt.Errorf("delete range is required")
	}
	if deleteAll {
		startAt = nil
		endAt = nil
	}
	if startAt != nil && endAt != nil && startAt.After(*endAt) {
		return 0, fmt.Errorf("start time must be before end time")
	}
	deleted, err := s.deps.Store.DeleteUserOperationLogs(userID, startAt, endAt)
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user_operation_log.delete", userID, map[string]any{
		"delete_all": deleteAll,
		"deleted":    deleted,
		"start_at":   startAt,
		"end_at":     endAt,
	})
	return deleted, nil
}

func (s *AdminService) buildUserSecurityPolicyView(user domain.User, policy domain.UserSecurityPolicy, totpEnabled, phoneEnabled bool) UserSecurityPolicyView {
	return UserSecurityPolicyView{
		ForcePhoneBindingNextLogin:   policy.ForcePhoneBindingNextLogin,
		ForceMFAEnrollmentNextLogin:  policy.ForceMFAEnrollmentNextLogin,
		ForcePasswordChangeNextLogin: policy.ForcePasswordChangeNextLogin,
		LoginStepUpMode:              string(policy.LoginStepUpMode),
		HasEmail:                     strings.TrimSpace(user.Email) != "",
		HasPhone:                     strings.TrimSpace(user.Phone) != "",
		PhoneVerificationEnabled:     phoneEnabled,
		MFAEnabled:                   authutil.EffectiveUserMFAEnabled(user),
		MFAMethod:                    authutil.EffectiveUserMFAMethod(user),
		AvailableMFAMethods:          auth.AvailableMFAEnrollmentMethods(user, totpEnabled, phoneEnabled),
	}
}

func (s *AdminService) GetUserSecurityPolicy(userID string) (UserSecurityPolicyView, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return UserSecurityPolicyView{}, err
	}
	policy, err := s.deps.Store.GetUserSecurityPolicy(userID)
	if err != nil {
		if err != store.ErrNotFound {
			return UserSecurityPolicyView{}, err
		}
		policy = auth.DefaultUserSecurityPolicy(userID)
	}
	return s.buildUserSecurityPolicyView(user, policy, s.isTOTPMFAEnabled(), s.isPhoneVerificationEnabled()), nil
}

func (s *AdminService) isTOTPMFAEnabled() bool {
	if s.settings != nil {
		return s.settings.IsTOTPMFAEnabled()
	}
	values, err := s.deps.Store.GetSettings("enable_totp_mfa")
	if err != nil {
		return true
	}
	return authutil.FallbackBoolSetting(values["enable_totp_mfa"], true)
}

func (s *AdminService) isPhoneVerificationEnabled() bool {
	if s.settings != nil {
		return s.settings.IsPhoneVerificationEnabled()
	}
	values, err := s.deps.Store.GetSettings("enable_phone_verification", "sms_provider")
	if err != nil {
		return false
	}
	provider := strings.ToLower(strings.TrimSpace(values["sms_provider"]))
	if provider == "" || provider == "disabled" {
		return false
	}
	return authutil.FallbackBoolSetting(values["enable_phone_verification"], false)
}

func (s *AdminService) UpdateUserSecurityPolicy(adminID, userID string, input UpdateUserSecurityPolicyInput) (UserSecurityPolicyView, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return UserSecurityPolicyView{}, err
	}
	if !input.ActorIsSuperAdmin && s.isProtectedPlatformAdminAccount(user) {
		return UserSecurityPolicyView{}, fmt.Errorf("forbidden: only super administrators can modify administrator security policy")
	}
	switch input.LoginStepUpMode {
	case "", domain.LoginStepUpModeNone:
		input.LoginStepUpMode = domain.LoginStepUpModeNone
	case domain.LoginStepUpModeEmail, domain.LoginStepUpModeSMS, domain.LoginStepUpModeEmailAndSMS:
	default:
		return UserSecurityPolicyView{}, fmt.Errorf("unsupported login step-up mode")
	}
	current, err := s.deps.Store.GetUserSecurityPolicy(userID)
	if err != nil {
		if err != store.ErrNotFound {
			return UserSecurityPolicyView{}, err
		}
		current = auth.DefaultUserSecurityPolicy(userID)
	}
	phoneEnabled := s.isPhoneVerificationEnabled()
	if !phoneEnabled {
		if input.ForcePhoneBindingNextLogin && !current.ForcePhoneBindingNextLogin {
			return UserSecurityPolicyView{}, fmt.Errorf("phone verification is disabled")
		}
		if (input.LoginStepUpMode == domain.LoginStepUpModeSMS || input.LoginStepUpMode == domain.LoginStepUpModeEmailAndSMS) &&
			input.LoginStepUpMode != current.LoginStepUpMode {
			return UserSecurityPolicyView{}, fmt.Errorf("phone verification is disabled")
		}
	} else if input.LoginStepUpMode == domain.LoginStepUpModeSMS &&
		strings.TrimSpace(user.Phone) == "" &&
		!input.ForcePhoneBindingNextLogin {
		return UserSecurityPolicyView{}, fmt.Errorf("cannot require sms-only login verification for a user without a bound phone unless phone binding is also required")
	}
	current.ForcePhoneBindingNextLogin = input.ForcePhoneBindingNextLogin
	current.ForceMFAEnrollmentNextLogin = input.ForceMFAEnrollmentNextLogin
	current.ForcePasswordChangeNextLogin = input.ForcePasswordChangeNextLogin
	current.LoginStepUpMode = input.LoginStepUpMode
	current.UpdatedAt = time.Now().UTC()
	if err := s.deps.Store.UpsertUserSecurityPolicy(current); err != nil {
		return UserSecurityPolicyView{}, err
	}
	detail := map[string]any{
		"force_phone_binding_next_login":   current.ForcePhoneBindingNextLogin,
		"force_mfa_enrollment_next_login":  current.ForceMFAEnrollmentNextLogin,
		"force_password_change_next_login": current.ForcePasswordChangeNextLogin,
		"login_step_up_mode":               current.LoginStepUpMode,
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user.security_policy.update", userID, detail)
	s.deps.AppendUserOperationLog(userID, "admin.user.security_policy.update", userID, detail)
	return s.buildUserSecurityPolicyView(user, current, s.isTOTPMFAEnabled(), phoneEnabled), nil
}

// DisableUserMFA allows an administrator to disable a user's 2FA/MFA (e.g. lost authenticator device).
// Administrators can only disable MFA and can never enable MFA on behalf of a user.
func (s *AdminService) DisableUserMFA(adminID string, actorIsSuperAdmin bool, userID string, requireReenrollNextLogin ...bool) (UserSecurityPolicyView, error) {
	user, err := s.deps.Store.GetUser(strings.TrimSpace(userID))
	if err != nil {
		return UserSecurityPolicyView{}, err
	}
	if strings.TrimSpace(adminID) == user.ID {
		return UserSecurityPolicyView{}, fmt.Errorf("cannot disable your own mfa from admin panel; use account security settings instead")
	}
	if !actorIsSuperAdmin && s.isProtectedPlatformAdminAccount(user) {
		return UserSecurityPolicyView{}, fmt.Errorf("forbidden: only super administrators can modify administrator security policy")
	}
	if !user.MFAEnabled && strings.TrimSpace(user.MFAMethod) == "" && strings.TrimSpace(user.MFASecret) == "" && len(user.MFARecoveryCodeHashes) == 0 {
		return UserSecurityPolicyView{}, fmt.Errorf("mfa is not enabled")
	}
	previousMethod := strings.TrimSpace(user.MFAMethod)
	user.MFAEnabled = false
	user.MFAMethod = ""
	user.MFASecret = ""
	user.MFARecoveryCodeHashes = nil
	user.MFARecoveryCodesRemaining = 0
	user.TOTPLastStep = 0
	user.AuthVersion++
	if err := s.deps.Store.UpdateUserAndInvalidateAuth(user); err != nil {
		return UserSecurityPolicyView{}, err
	}
	requireReenroll := len(requireReenrollNextLogin) > 0 && requireReenrollNextLogin[0]
	if requireReenroll {
		now := time.Now().UTC()
		policy, pErr := s.deps.Store.GetUserSecurityPolicy(user.ID)
		if pErr != nil {
			policy = domain.UserSecurityPolicy{
				UserID:          user.ID,
				LoginStepUpMode: domain.LoginStepUpModeNone,
				CreatedAt:       now,
			}
		}
		policy.ForceMFAEnrollmentNextLogin = true
		policy.UpdatedAt = now
		_ = s.deps.Store.UpsertUserSecurityPolicy(policy)
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	detail := map[string]any{
		"previous_method":             previousMethod,
		"mfa_enabled":                 false,
		"require_reenroll_next_login": requireReenroll,
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user.mfa.disable", user.ID, detail)
	s.deps.AppendUserOperationLog(user.ID, "admin.user.mfa.disable", user.ID, detail)
	return s.GetUserSecurityPolicy(user.ID)
}
