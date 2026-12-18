package memory

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) hydrateUserLocked(u domain.User) domain.User {
	if u.AccountType == "" {
		u.AccountType = domain.AccountTypePersonal
	}
	if pol, ok := s.userSecurityPolicies[u.ID]; ok {
		polCopy := pol
		polCopy.UserID = u.ID
		if polCopy.LoginStepUpMode == "" {
			polCopy.LoginStepUpMode = domain.LoginStepUpModeNone
		}
		u.SecurityPolicy = &polCopy
	}
	return u
}

func (s *MemoryStore) FindUserByEmail(email string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.usersByEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return domain.User{}, ErrNotFound
	}
	u, exists := s.users[id]
	if !exists {
		return domain.User{}, ErrNotFound
	}
	return s.hydrateUserLocked(u), nil
}

func (s *MemoryStore) CreateUser(user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	emailKey := strings.ToLower(strings.TrimSpace(user.Email))
	if _, exists := s.usersByEmail[emailKey]; exists {
		return errors.New("user already exists")
	}
	if user.AuthVersion < 1 {
		user.AuthVersion = 1
	}
	if user.AccountType == "" {
		user.AccountType = domain.AccountTypePersonal
	}
	if !user.EmailVerified && !user.EmailUnverified && user.AccountType == domain.AccountTypePersonal {
		user.EmailVerified = true
	}
	if user.Status != domain.UserFrozen {
		user.FreezeSource = ""
	}
	user.MFARecoveryCodesRemaining = len(user.MFARecoveryCodeHashes)
	s.users[user.ID] = user
	s.usersByEmail[emailKey] = user.ID
	return nil
}

func (s *MemoryStore) FindUserByPhone(phone string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	target := strings.TrimSpace(phone)
	for _, user := range s.users {
		if strings.TrimSpace(user.Phone) == target && target != "" {
			return s.hydrateUserLocked(user), nil
		}
	}
	return domain.User{}, ErrNotFound
}

func (s *MemoryStore) GetUser(id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return domain.User{}, ErrNotFound
	}
	return s.hydrateUserLocked(user), nil
}

func (s *MemoryStore) ListUsers() []domain.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]domain.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, s.hydrateUserLocked(user))
	}
	sort.Slice(users, func(i, j int) bool {
		return users[i].CreatedAt.After(users[j].CreatedAt)
	})
	return users
}

func (s *MemoryStore) ListOrgCreationApplications(statusFilter string) ([]domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	normalized := strings.ToLower(strings.TrimSpace(statusFilter))
	items := make([]domain.User, 0)
	for _, user := range s.users {
		if user.OrgCreationApplication == nil {
			continue
		}
		if normalized != "" && normalized != "all" && strings.ToLower(user.OrgCreationApplication.Status) != normalized {
			continue
		}
		items = append(items, s.hydrateUserLocked(user))
	}
	sort.SliceStable(items, func(i, j int) bool {
		return orgCreationApplicationTime(items[i]).After(orgCreationApplicationTime(items[j]))
	})
	return items, nil
}

func orgCreationApplicationTime(user domain.User) time.Time {
	if user.OrgCreationApplication == nil {
		return time.Time{}
	}
	if user.OrgCreationApplication.ReviewedAt != nil && !user.OrgCreationApplication.ReviewedAt.IsZero() {
		return *user.OrgCreationApplication.ReviewedAt
	}
	return user.OrgCreationApplication.SubmittedAt
}

func (s *MemoryStore) ListUsersPaginated(page, pageSize int, emailKeyword, statusFilter, userID, accountTypeFilter string) ([]domain.User, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	normalizedKeyword := strings.ToLower(strings.TrimSpace(emailKeyword))
	normalizedStatus := strings.ToLower(strings.TrimSpace(statusFilter))
	normalizedUserID := strings.TrimSpace(userID)
	normalizedAccountType := strings.ToLower(strings.TrimSpace(accountTypeFilter))
	filtered := make([]domain.User, 0, len(s.users))
	for _, user := range s.users {
		if normalizedUserID != "" && user.ID != normalizedUserID {
			continue
		}
		if normalizedKeyword != "" && !strings.Contains(strings.ToLower(user.Email), normalizedKeyword) {
			continue
		}
		if normalizedStatus != "" && normalizedStatus != "all" {
			if normalizedStatus == "deleting" {
				if user.DeletionScheduledAt == nil {
					continue
				}
			} else if string(user.Status) != normalizedStatus || user.DeletionScheduledAt != nil {
				continue
			}
		}
		switch normalizedAccountType {
		case string(domain.AccountTypeManaged):
			if user.AccountType != domain.AccountTypeManaged {
				continue
			}
		case string(domain.AccountTypePersonal):
			if user.AccountType == domain.AccountTypeManaged {
				continue
			}
		}
		filtered = append(filtered, s.hydrateUserLocked(user))
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.User{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := make([]domain.User, end-start)
	copy(items, filtered[start:end])
	return items, total, nil
}

func (s *MemoryStore) CountUsers(statusFilter string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	normalizedStatus := strings.ToLower(strings.TrimSpace(statusFilter))
	if normalizedStatus == "" || normalizedStatus == "all" {
		return len(s.users), nil
	}

	total := 0
	for _, user := range s.users {
		if normalizedStatus == "deleting" {
			if user.DeletionScheduledAt != nil {
				total++
			}
			continue
		}
		if string(user.Status) == normalizedStatus && user.DeletionScheduledAt == nil {
			total++
		}
	}
	return total, nil
}

func (s *MemoryStore) updateUserLocked(user domain.User) (domain.User, error) {
	current, ok := s.users[user.ID]
	if !ok {
		return domain.User{}, ErrNotFound
	}
	emailKey := strings.ToLower(strings.TrimSpace(user.Email))
	if existingID, exists := s.usersByEmail[emailKey]; exists && existingID != user.ID {
		return domain.User{}, errors.New("user already exists")
	}
	if user.AuthVersion < 1 {
		user.AuthVersion = 1
	}
	if user.AccountType == "" {
		user.AccountType = domain.AccountTypePersonal
	}
	if user.Status != domain.UserFrozen {
		user.FreezeSource = ""
	}
	user.AvatarURL = current.AvatarURL
	user.AnnouncementEnabled = current.AnnouncementEnabled
	user.AnnouncementContent = current.AnnouncementContent
	if !current.CreatedAt.IsZero() {
		user.CreatedAt = current.CreatedAt
	}
	user.MFARecoveryCodesRemaining = len(user.MFARecoveryCodeHashes)
	delete(s.usersByEmail, strings.ToLower(strings.TrimSpace(current.Email)))
	s.users[user.ID] = user
	s.usersByEmail[emailKey] = user.ID
	return current, nil
}

func (s *MemoryStore) UpdateUser(user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.updateUserLocked(user)
	return err
}

func (s *MemoryStore) ClaimUserTOTPStep(userID string, step int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(userID) == "" || step <= 0 {
		return false, nil
	}
	u, ok := s.users[userID]
	if !ok {
		return false, ErrNotFound
	}
	if u.TOTPLastStep >= step {
		return false, nil
	}
	u.TOTPLastStep = step
	s.users[userID] = u
	return true, nil
}

func (s *MemoryStore) ConsumeUserMFARecoveryCode(userID, codeHash string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok || len(u.MFARecoveryCodeHashes) == 0 {
		return 0, ErrNotFound
	}
	next := make([]string, 0, len(u.MFARecoveryCodeHashes))
	matched := false
	for _, h := range u.MFARecoveryCodeHashes {
		if !matched && h == codeHash {
			matched = true
			continue
		}
		next = append(next, h)
	}
	if !matched {
		return 0, ErrNotFound
	}
	u.MFARecoveryCodeHashes = next
	u.MFARecoveryCodesRemaining = len(next)
	s.users[userID] = u
	return len(next), nil
}

func (s *MemoryStore) UpdateUserOrgCreationApplication(userID string, canCreateOrg bool, app *domain.OrgCreationApplication) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.users[userID]
	if !ok {
		return ErrNotFound
	}
	current.CanCreateOrg = canCreateOrg
	current.OrgCreationApplication = app
	s.users[userID] = current
	return nil
}

func (s *MemoryStore) GetUsersByIDs(ids []string) (map[string]domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]domain.User, len(ids))
	for _, id := range ids {
		if u, ok := s.users[id]; ok {
			out[id] = s.hydrateUserLocked(u)
		}
	}
	return out, nil
}

func (s *MemoryStore) UpdateUserAvatar(userID, avatarURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return ErrNotFound
	}
	u.AvatarURL = strings.TrimSpace(avatarURL)
	s.users[userID] = u
	return nil
}

func (s *MemoryStore) UpdateUserLastLogin(userID, ip string, loginAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return ErrNotFound
	}
	t := loginAt.UTC()
	u.LastLoginAt = &t
	u.LastDeviceIP = strings.TrimSpace(ip)
	s.users[userID] = u
	return nil
}

func (s *MemoryStore) HasOtherActivePlatformAdmin(excludeUserID string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	hasPlatformBindings := false
	superUserSet := map[string]bool{}
	for _, b := range s.roleBindings {
		if b.Scope == domain.RoleScopePlatform && b.OrgID == "" {
			hasPlatformBindings = true
			if b.SubjectType == domain.RoleSubjectUser {
				if r, ok := s.roles[b.RoleID]; ok && r.Code == domain.RoleCodePlatformSuperAdmin {
					superUserSet[b.SubjectID] = true
				}
			}
		}
	}
	for uid, u := range s.users {
		if uid == excludeUserID || u.Status != domain.UserActive || u.DeletionScheduledAt != nil {
			continue
		}
		if superUserSet[uid] || (!hasPlatformBindings && u.Role == domain.RoleAdmin) {
			return true, nil
		}
	}
	return false, nil
}

func (s *MemoryStore) UpdateUserAnnouncement(userID string, enabled bool, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return ErrNotFound
	}
	u.AnnouncementEnabled = enabled
	u.AnnouncementContent = strings.TrimSpace(content)
	s.users[userID] = u
	return nil
}

func (s *MemoryStore) MarkManagedOrgUsersEmailVerifiedByDomains(orgID string, domains []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	domainSet := make(map[string]struct{}, len(domains))
	for _, d := range domains {
		if norm := strings.ToLower(strings.TrimSpace(d)); norm != "" {
			domainSet[norm] = struct{}{}
		}
	}
	if len(domainSet) == 0 {
		return nil
	}
	for id, u := range s.users {
		if u.AccountType == domain.AccountTypeManaged && u.HomeOrgID == orgID && !u.EmailVerified {
			if _, ok := domainSet[domain.ExtractEmailDomain(u.Email)]; ok {
				u.EmailVerified = true
				s.users[id] = u
			}
		}
	}
	return nil
}

func (s *MemoryStore) UpdateUserAndInvalidateAuth(user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.updateUserLocked(user)
	if err != nil {
		return err
	}

	for token, session := range s.sessions {
		if session.UserID == user.ID {
			delete(s.sessions, token)
		}
	}
	now := time.Now().UTC()
	for tokenValue, token := range s.refreshTokens {
		if token.UserID == user.ID && !token.Revoked {
			token.Revoked = true
			token.RevokedAt = &now
			s.refreshTokens[tokenValue] = token
		}
	}
	for token, challenge := range s.authChallenges {
		if challenge.UserID == user.ID {
			delete(s.authChallenges, token)
		}
	}
	for tokenHash, challenge := range s.magicLinkChallenges {
		if challenge.UserID == user.ID {
			delete(s.magicLinkChallenges, tokenHash)
		}
	}
	for codeValue, code := range s.authCodes {
		if code.UserID == user.ID {
			delete(s.authCodes, codeValue)
		}
	}
	for codeID, code := range s.emailCodes {
		if (strings.TrimSpace(current.Email) != "" && strings.EqualFold(code.Email, current.Email)) ||
			(strings.TrimSpace(user.Email) != "" && strings.EqualFold(code.Email, user.Email)) {
			delete(s.emailCodes, codeID)
		}
	}
	for codeID, code := range s.smsCodes {
		if (strings.TrimSpace(current.Phone) != "" && strings.TrimSpace(code.Phone) == strings.TrimSpace(current.Phone)) ||
			(strings.TrimSpace(user.Phone) != "" && strings.TrimSpace(code.Phone) == strings.TrimSpace(user.Phone)) {
			delete(s.smsCodes, codeID)
		}
	}
	return nil
}

func (s *MemoryStore) hasPlatformSuperAdminBindingLocked(userID string) bool {
	for _, b := range s.roleBindings {
		if b.Scope == domain.RoleScopePlatform && b.OrgID == "" && b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
			if r, ok := s.roles[b.RoleID]; ok && r.Code == domain.RoleCodePlatformSuperAdmin {
				return true
			}
		}
	}
	return false
}

func (s *MemoryStore) hasAnyPlatformRoleBindingsLocked() bool {
	for _, b := range s.roleBindings {
		if b.Scope == domain.RoleScopePlatform && b.OrgID == "" {
			return true
		}
	}
	return false
}

func (s *MemoryStore) isEffectivePlatformSuperAdminLocked(u domain.User, hasPlatformBindings bool) bool {
	if s.hasPlatformSuperAdminBindingLocked(u.ID) {
		return true
	}
	return !hasPlatformBindings && u.Role == domain.RoleAdmin
}

func (s *MemoryStore) DeleteUser(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[id]
	if !ok {
		return ErrNotFound
	}
	hasPlatformBindings := s.hasAnyPlatformRoleBindingsLocked()
	if user.Status == domain.UserActive && s.isEffectivePlatformSuperAdminLocked(user, hasPlatformBindings) {
		hasOtherSuper := false
		for uid, u := range s.users {
			if uid == id || u.Status != domain.UserActive || u.DeletionScheduledAt != nil {
				continue
			}
			if s.isEffectivePlatformSuperAdminLocked(u, hasPlatformBindings) {
				hasOtherSuper = true
				break
			}
		}
		if !hasOtherSuper {
			return fmt.Errorf("cannot delete the last active platform super administrator")
		}
	}
	for _, org := range s.organizations {
		if org.OwnerUserID == id {
			return fmt.Errorf("cannot delete user who still owns organizations")
		}
	}

	delete(s.users, id)
	delete(s.usersByEmail, strings.ToLower(strings.TrimSpace(user.Email)))

	for token, session := range s.sessions {
		if session.UserID == id {
			delete(s.sessions, token)
		}
	}
	if trimmedEmail := strings.TrimSpace(user.Email); trimmedEmail != "" {
		for codeID, code := range s.emailCodes {
			if strings.EqualFold(strings.TrimSpace(code.Email), trimmedEmail) {
				delete(s.emailCodes, codeID)
			}
		}
		for invKey, inv := range s.orgInvitations {
			if strings.EqualFold(strings.TrimSpace(inv.Email), trimmedEmail) {
				delete(s.orgInvitations, invKey)
			}
		}
	}
	if trimmedPhone := strings.TrimSpace(user.Phone); trimmedPhone != "" {
		for codeID, code := range s.smsCodes {
			if strings.TrimSpace(code.Phone) == trimmedPhone {
				delete(s.smsCodes, codeID)
			}
		}
	}
	for token, challenge := range s.authChallenges {
		if challenge.UserID == id {
			delete(s.authChallenges, token)
		}
	}
	for tokenHash, challenge := range s.magicLinkChallenges {
		if challenge.UserID == id {
			delete(s.magicLinkChallenges, tokenHash)
		}
	}
	for passkeyID, passkey := range s.passkeys {
		if passkey.UserID == id {
			delete(s.passkeys, passkeyID)
		}
	}
	filteredPasskeyUsageLogs := s.passkeyUsageLogs[:0]
	for _, log := range s.passkeyUsageLogs {
		if log.UserID == id {
			continue
		}
		filteredPasskeyUsageLogs = append(filteredPasskeyUsageLogs, log)
	}
	s.passkeyUsageLogs = filteredPasskeyUsageLogs
	for codeValue, code := range s.authCodes {
		if code.UserID == id {
			delete(s.authCodes, codeValue)
		}
	}
	for consentID, consent := range s.consents {
		if consent.UserID == id {
			delete(s.consents, consentID)
		}
	}
	for tokenValue, token := range s.refreshTokens {
		if token.UserID == id {
			delete(s.refreshTokens, tokenValue)
		}
	}
	for appID, app := range s.apps {
		if app.OwnerUserID != id {
			continue
		}
		if strings.TrimSpace(app.OrgID) != "" {
			if org, exists := s.organizations[app.OrgID]; exists && org.OwnerUserID != "" && org.OwnerUserID != id {
				app.OwnerUserID = org.OwnerUserID
				s.apps[appID] = app
				continue
			}
		}
		s.deleteAppCascadeLocked(appID, app.ClientID)
	}
	for k, ban := range s.appUserBans {
		if ban.UserID == id {
			delete(s.appUserBans, k)
		}
	}
	for k, acl := range s.appUserACLs {
		if acl.UserID == id {
			delete(s.appUserACLs, k)
		}
	}
	for k, ver := range s.appUserAccessVersions {
		if ver.UserID == id {
			delete(s.appUserAccessVersions, k)
		}
	}
	for groupID, group := range s.developerGroups {
		if group.OwnerUserID != id {
			continue
		}
		if strings.TrimSpace(group.OrgID) != "" {
			if org, exists := s.organizations[group.OrgID]; exists && org.OwnerUserID != "" && org.OwnerUserID != id {
				group.OwnerUserID = org.OwnerUserID
				s.developerGroups[groupID] = group
				continue
			}
		}
		delete(s.developerGroups, groupID)
		delete(s.developerGroupMembers, groupID)
		for appID, bindings := range s.appGroupBindings {
			delete(bindings, groupID)
			if len(bindings) == 0 {
				delete(s.appGroupBindings, appID)
			}
		}
		for bk, b := range s.appRoleBindings {
			if b.SubjectType == domain.AppRoleSubjectGroup && b.SubjectID == groupID {
				delete(s.appRoleBindings, bk)
			}
		}
	}
	for _, membersMap := range s.developerGroupMembers {
		delete(membersMap, id)
	}
	filteredAccessLogs := s.developerAccessLogs[:0]
	for _, log := range s.developerAccessLogs {
		if log.OwnerUserID == id && strings.TrimSpace(log.OrgID) == "" {
			continue
		}
		filteredAccessLogs = append(filteredAccessLogs, log)
	}
	s.developerAccessLogs = filteredAccessLogs
	for k, m := range s.orgMembers {
		if m.UserID == id {
			delete(s.orgMembers, k)
		}
	}
	for k, links := range s.orgMemberDepartments {
		kept := links[:0]
		for _, link := range links {
			if link.UserID != id {
				kept = append(kept, link)
			}
		}
		if len(kept) == 0 {
			delete(s.orgMemberDepartments, k)
		} else {
			s.orgMemberDepartments[k] = kept
		}
	}
	for dk, d := range s.orgDelegations {
		if d.UserID == id {
			delete(s.orgDelegations, dk)
		}
	}
	for bk, b := range s.appRoleBindings {
		if b.SubjectType == domain.AppRoleSubjectUser && b.SubjectID == id {
			delete(s.appRoleBindings, bk)
		}
	}
	for bk, b := range s.roleBindings {
		if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == id {
			delete(s.roleBindings, bk)
		}
	}
	keptAuditLogs := make([]domain.AuditLog, 0, len(s.auditLogs))
	for _, log := range s.auditLogs {
		if log.SubjectUserID != id || log.SubjectUserID == "" {
			keptAuditLogs = append(keptAuditLogs, log)
			continue
		}
		if log.Category == domain.AuditLogCategoryUserOperation {
			continue
		}
		log.SubjectUserID = ""
		log.Scope = domain.AuditLogScopePlatform
		keptAuditLogs = append(keptAuditLogs, log)
	}
	s.auditLogs = keptAuditLogs
	filteredNotifications := s.userNotifications[:0]
	for _, n := range s.userNotifications {
		if n.UserID == id {
			continue
		}
		filteredNotifications = append(filteredNotifications, n)
	}
	s.userNotifications = filteredNotifications
	for k, dp := range s.deviceProfiles {
		if dp.UserID == id {
			delete(s.deviceProfiles, k)
		}
	}
	filteredLoginHistory := s.loginHistory[:0]
	for _, h := range s.loginHistory {
		if h.UserID == id {
			continue
		}
		filteredLoginHistory = append(filteredLoginHistory, h)
	}
	s.loginHistory = filteredLoginHistory
	delete(s.userPasswordHistories, id)
	delete(s.userSecurityPolicies, id)
	return nil
}

func (s *MemoryStore) ListUsersPendingDeletionLimited(before time.Time, limit int) ([]domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.User, 0)
	for _, user := range s.users {
		if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(before) {
			items = append(items, s.hydrateUserLocked(user))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].DeletionScheduledAt == nil || items[j].DeletionScheduledAt == nil {
			return items[i].DeletionScheduledAt != nil
		}
		return items[i].DeletionScheduledAt.Before(*items[j].DeletionScheduledAt)
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}
