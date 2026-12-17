package memory

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
)

func TestListOrgMemberUserIDsByDepartmentIncludeSubAndGroupMembersPageOrder(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC().Truncate(time.Second)

	orgID := "org_dept_test"
	if err := s.CreateOrganization(domain.Organization{
		ID:          orgID,
		Slug:        "dept-test",
		Name:        "Dept Test Org",
		OwnerUserID: "owner_1",
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("create org: %v", err)
	}

	depts := []domain.OrgDepartment{
		{ID: "d_root", OrgID: orgID, ParentID: "", Name: "Engineering", CreatedAt: now, UpdatedAt: now},
		{ID: "d_child", OrgID: orgID, ParentID: "d_root", Name: "Backend", CreatedAt: now, UpdatedAt: now},
		{ID: "d_grand", OrgID: orgID, ParentID: "d_child", Name: "Auth", CreatedAt: now, UpdatedAt: now},
		{ID: "d_other", OrgID: orgID, ParentID: "", Name: "Sales", CreatedAt: now, UpdatedAt: now},
	}
	for _, d := range depts {
		if err := s.CreateOrgDepartment(d); err != nil {
			t.Fatalf("create dept %s: %v", d.ID, err)
		}
	}

	for i, uid := range []string{"u_root", "u_child", "u_grand", "u_other"} {
		if err := s.CreateUser(domain.User{
			ID:        uid,
			Email:     fmt.Sprintf("%s@example.com", uid),
			Role:      domain.RoleUser,
			Status:    domain.UserActive,
			CreatedAt: now.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("create user %s: %v", uid, err)
		}
		if err := s.UpsertOrgMember(domain.OrgMember{
			ID:       "om_" + uid,
			OrgID:    orgID,
			UserID:   uid,
			Status:   domain.OrgMemberActive,
			JoinedAt: now,
		}); err != nil {
			t.Fatalf("upsert member %s: %v", uid, err)
		}
	}

	// Bind u_grand to BOTH d_root and d_grand to verify deduplication.
	_ = s.ReplaceOrgMemberDepartments(orgID, "u_root", []string{"d_root"}, "d_root", now)
	_ = s.ReplaceOrgMemberDepartments(orgID, "u_child", []string{"d_child"}, "d_child", now)
	_ = s.ReplaceOrgMemberDepartments(orgID, "u_grand", []string{"d_grand", "d_root"}, "d_grand", now)
	_ = s.ReplaceOrgMemberDepartments(orgID, "u_other", []string{"d_other"}, "d_other", now)

	direct, err := s.ListOrgMemberUserIDsByDepartment(orgID, "d_root", false)
	if err != nil {
		t.Fatalf("ListOrgMemberUserIDsByDepartment(includeSub=false): %v", err)
	}
	sort.Strings(direct)
	if strings.Join(direct, ",") != "u_grand,u_root" {
		t.Fatalf("unexpected direct department members: %v", direct)
	}

	recursive, err := s.ListOrgMemberUserIDsByDepartment(orgID, "d_root", true)
	if err != nil {
		t.Fatalf("ListOrgMemberUserIDsByDepartment(includeSub=true): %v", err)
	}
	sort.Strings(recursive)
	if strings.Join(recursive, ",") != "u_child,u_grand,u_root" {
		t.Fatalf("unexpected recursive department members: %v", recursive)
	}

	emptyCrossOrg, err := s.ListOrgMemberUserIDsByDepartment("other_org", "d_root", true)
	if err != nil || len(emptyCrossOrg) != 0 {
		t.Fatalf("expected empty slice for cross-org department lookup, got %v err=%v", emptyCrossOrg, err)
	}

	// Verify ListOrgGroupMembersPage AddedAt tracking and ORDER BY AddedAt DESC, UserID ASC.
	groupID := "grp_1"
	if err := s.CreateOrgGroup(domain.OrgGroup{
		ID:          groupID,
		OrgID:       orgID,
		OwnerUserID: "owner_1",
		Name:        "Core Team",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("create org group: %v", err)
	}
	t1 := now.Add(10 * time.Minute)
	t2 := now.Add(20 * time.Minute)
	_, _ = s.BatchAddOrgGroupMembers(groupID, []string{"u_other", "u_child"}, t1)
	_, _ = s.BatchAddOrgGroupMembers(groupID, []string{"u_root"}, t2)

	pageItems, total, _, err := s.ListOrgGroupMembersPage(orgID, groupID, domain.OrgGroupMemberFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListOrgGroupMembersPage: %v", err)
	}
	if total != 3 || len(pageItems) != 3 {
		t.Fatalf("expected 3 items, got total=%d len=%d", total, len(pageItems))
	}
	if pageItems[0].UserID != "u_root" || !pageItems[0].AddedAt.Equal(t2) {
		t.Fatalf("expected u_root first with AddedAt=%v, got %+v", t2, pageItems[0])
	}
	if pageItems[1].UserID != "u_child" || pageItems[2].UserID != "u_other" {
		t.Fatalf("expected tie-break UserID ASC [u_child, u_other], got [%s, %s]", pageItems[1].UserID, pageItems[2].UserID)
	}
}

func TestUserSecurityPolicyHydrationAndUpdateUserPreservesAvatarAndAnnouncement(t *testing.T) {
	s := NewStore()
	createdAt := time.Date(2026, 1, 15, 8, 30, 0, 0, time.UTC)

	uid := "u_policy_avatar"
	if err := s.CreateUser(domain.User{
		ID:          uid,
		Email:       "pol@example.com",
		Phone:       "+8613800001111",
		DisplayName: "Policy User",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   createdAt,
	}); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := s.UpsertUserSecurityPolicy(domain.UserSecurityPolicy{
		UserID:          uid,
		LoginStepUpMode: domain.LoginStepUpModeEmail,
	}); err != nil {
		t.Fatalf("upsert security policy: %v", err)
	}
	if err := s.UpdateUserAvatar(uid, "/uploads/avatars/pol.png"); err != nil {
		t.Fatalf("update avatar: %v", err)
	}
	if err := s.UpdateUserAnnouncement(uid, true, "Maintenance tonight"); err != nil {
		t.Fatalf("update announcement: %v", err)
	}

	checkHydrated := func(label string, u domain.User) {
		t.Helper()
		if u.SecurityPolicy == nil || u.SecurityPolicy.LoginStepUpMode != domain.LoginStepUpModeEmail {
			t.Fatalf("%s: expected SecurityPolicy attached with mode=email, got %+v", label, u.SecurityPolicy)
		}
	}

	uByID, err := s.GetUser(uid)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	checkHydrated("GetUser", uByID)

	uByEmail, err := s.FindUserByEmail("pol@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail: %v", err)
	}
	checkHydrated("FindUserByEmail", uByEmail)

	uByPhone, err := s.FindUserByPhone("+8613800001111")
	if err != nil {
		t.Fatalf("FindUserByPhone: %v", err)
	}
	checkHydrated("FindUserByPhone", uByPhone)

	byIDs, err := s.GetUsersByIDs([]string{uid})
	if err != nil {
		t.Fatalf("GetUsersByIDs: %v", err)
	}
	checkHydrated("GetUsersByIDs", byIDs[uid])

	paged, _, err := s.ListUsersPaginated(1, 50, "pol@example.com", "", "", "")
	if err != nil || len(paged) != 1 {
		t.Fatalf("ListUsersPaginated: len=%d err=%v", len(paged), err)
	}
	checkHydrated("ListUsersPaginated", paged[0])

	foundInList := false
	for _, item := range s.ListUsers() {
		if item.ID == uid {
			foundInList = true
			checkHydrated("ListUsers", item)
		}
	}
	if !foundInList {
		t.Fatalf("user not found in ListUsers")
	}

	// UpdateUser & UpdateUserAndInvalidateAuth with zeroed AvatarURL / Announcement / CreatedAt / AccountType
	updatePayload := domain.User{
		ID:          uid,
		Email:       "pol-updated@example.com",
		Phone:       "+8613800001111",
		DisplayName: "Policy User Updated",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
	}
	if err := s.UpdateUser(updatePayload); err != nil {
		t.Fatalf("UpdateUser: %v", err)
	}
	afterUpdate, _ := s.GetUser(uid)
	if afterUpdate.AvatarURL != "/uploads/avatars/pol.png" ||
		!afterUpdate.AnnouncementEnabled ||
		afterUpdate.AnnouncementContent != "Maintenance tonight" ||
		!afterUpdate.CreatedAt.Equal(createdAt) ||
		afterUpdate.AccountType != domain.AccountTypePersonal {
		t.Fatalf("UpdateUser overwrote preserved columns: %+v", afterUpdate)
	}

	updatePayload.DisplayName = "Policy User Invalidated"
	if err := s.UpdateUserAndInvalidateAuth(updatePayload); err != nil {
		t.Fatalf("UpdateUserAndInvalidateAuth: %v", err)
	}
	afterInvalidate, _ := s.GetUser(uid)
	if afterInvalidate.AvatarURL != "/uploads/avatars/pol.png" ||
		!afterInvalidate.AnnouncementEnabled ||
		afterInvalidate.AnnouncementContent != "Maintenance tonight" ||
		!afterInvalidate.CreatedAt.Equal(createdAt) ||
		afterInvalidate.AccountType != domain.AccountTypePersonal {
		t.Fatalf("UpdateUserAndInvalidateAuth overwrote preserved columns: %+v", afterInvalidate)
	}
}

func TestDeleteUserProtectsLastSuperAdminAndOrgOwnerAndCascadesAllState(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()

	adminUser, err := s.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("find default admin: %v", err)
	}

	// 1. Last active platform super admin cannot be deleted.
	if err := s.DeleteUser(adminUser.ID); err == nil || !strings.Contains(err.Error(), "last active platform super administrator") {
		t.Fatalf("expected last super admin deletion error, got: %v", err)
	}

	// 2. Organization owner cannot be deleted, and no data is mutated on failure.
	ownerID := "u_org_owner"
	_ = s.CreateUser(domain.User{
		ID:        ownerID,
		Email:     "owner@example.com",
		Role:      domain.RoleDeveloper,
		Status:    domain.UserActive,
		CreatedAt: now,
	})
	_ = s.CreateOrganization(domain.Organization{
		ID:          "org_owned",
		Slug:        "org-owned",
		Name:        "Owned Org",
		OwnerUserID: ownerID,
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err := s.DeleteUser(ownerID); err == nil || !strings.Contains(err.Error(), "still owns organizations") {
		t.Fatalf("expected org owner deletion block, got: %v", err)
	}
	if _, err := s.GetUser(ownerID); err != nil {
		t.Fatalf("org owner should remain intact after rejected delete: %v", err)
	}

	// 3. Cascade cleanup for a regular user while preserving platform auditLogs and org audit logs.
	victimID := "u_victim"
	victimEmail := "Victim@Example.com"
	_ = s.CreateUser(domain.User{
		ID:        victimID,
		Email:     victimEmail,
		Role:      domain.RoleDeveloper,
		Status:    domain.UserActive,
		CreatedAt: now,
	})
	_ = s.CreateUserNotification(domain.UserNotification{
		ID:        "notif_1",
		UserID:    victimID,
		Type:      "security_alert",
		Title:     "Test",
		CreatedAt: now,
	})
	_ = s.AppendUserPasswordHistory(domain.UserPasswordHistory{
		ID:           "ph_1",
		UserID:       victimID,
		PasswordHash: "hash",
		CreatedAt:    now,
	})
	_ = s.CreateOrgInvitation(domain.OrgInvitation{
		ID:        "inv_victim",
		OrgID:     "org_owned",
		Email:     "victim@example.com",
		Token:     "tok_inv_victim",
		Status:    domain.OrgInvitationPending,
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedAt: now,
	})
	_ = s.CreateOrgGroup(domain.OrgGroup{
		ID:          "grp_third_party",
		OrgID:       "org_owned",
		OwnerUserID: ownerID,
		Name:        "Shared Group",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	_, _ = s.BatchAddOrgGroupMembers("grp_third_party", []string{victimID, ownerID}, now)

	// Access state on a third-party app (not owned by victim).
	thirdPartyApp, _ := s.CreateApp(domain.ClientApp{
		ID:          "app_third_party",
		OwnerUserID: ownerID,
		ClientID:    "cid_third_party",
		Name:        "Third Party App",
		Status:      domain.AppApproved,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	_ = s.UpsertAppUserACL(domain.AppUserACL{
		AppID:     thirdPartyApp.ID,
		UserID:    victimID,
		Effect:    domain.AppUserACLEffectDeny,
		Reason:    "banned",
		UpdatedAt: now,
	})

	// Personal workspace access log vs org access log vs platform audit log.
	_ = s.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          "log_personal",
		OwnerUserID: victimID,
		OrgID:       "",
		ActorID:     victimID,
		Action:      "group.create",
		CreatedAt:   now,
	})
	_ = s.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          "log_org",
		OwnerUserID: victimID,
		OrgID:       "org_owned",
		ActorID:     victimID,
		Action:      "org.app.update",
		CreatedAt:   now,
	})
	s.AppendAudit(domain.AuditLog{
		ID:        "audit_keep",
		ActorID:   victimID,
		ActorRole: domain.RoleDeveloper,
		Action:    "user.login",
		TargetID:  victimID,
		CreatedAt: now,
	})

	s.mu.Lock()
	s.deviceProfiles["dp_victim"] = domain.DeviceProfile{ID: "dp_victim", UserID: victimID}
	s.loginHistory = append(s.loginHistory, domain.LoginHistory{ID: "lh_victim", UserID: victimID, CreatedAt: now})
	s.mu.Unlock()

	if err := s.DeleteUser(victimID); err != nil {
		t.Fatalf("DeleteUser(victim): %v", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, n := range s.userNotifications {
		if n.UserID == victimID {
			t.Fatalf("expected userNotifications cleaned for deleted user")
		}
	}
	if _, exists := s.deviceProfiles["dp_victim"]; exists {
		t.Fatalf("expected deviceProfiles cleaned for deleted user")
	}
	for _, h := range s.loginHistory {
		if h.UserID == victimID {
			t.Fatalf("expected loginHistory cleaned for deleted user")
		}
	}
	if _, exists := s.userPasswordHistories[victimID]; exists {
		t.Fatalf("expected userPasswordHistories cleaned for deleted user")
	}
	if _, exists := s.orgInvitations["tok_inv_victim"]; exists {
		t.Fatalf("expected orgInvitations matching user email cleaned")
	}
	if _, exists := s.developerGroupMembers["grp_third_party"][victimID]; exists {
		t.Fatalf("expected victim removed from third-party developerGroupMembers")
	}
	if _, exists := s.appUserACLs[appUserKey(thirdPartyApp.ID, victimID)]; exists {
		t.Fatalf("expected third-party appUserACLs cleaned for deleted user")
	}
	if _, exists := s.appUserBans[appUserKey(thirdPartyApp.ID, victimID)]; exists {
		t.Fatalf("expected third-party appUserBans cleaned for deleted user")
	}
	if _, exists := s.appUserAccessVersions[appUserKey(thirdPartyApp.ID, victimID)]; exists {
		t.Fatalf("expected third-party appUserAccessVersions cleaned for deleted user")
	}
	hasPersonalLog := false
	hasOrgLog := false
	for _, l := range s.developerAccessLogs {
		if l.ID == "log_personal" {
			hasPersonalLog = true
		}
		if l.ID == "log_org" {
			hasOrgLog = true
		}
	}
	if hasPersonalLog || !hasOrgLog {
		t.Fatalf("expected personal log deleted and org log kept, got hasPersonal=%v hasOrg=%v", hasPersonalLog, hasOrgLog)
	}
	if len(s.auditLogs) != 1 || s.auditLogs[0].ID != "audit_keep" {
		t.Fatalf("expected platform auditLogs preserved on user deletion, got %+v", s.auditLogs)
	}
}

func TestDeleteOrganizationCascadesOrgTokensGroupAppRoleBindingsAndHomeOrgUsers(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()

	orgID := "org_del"
	_ = s.CreateOrganization(domain.Organization{
		ID:          orgID,
		Slug:        "org-del",
		Name:        "Delete Org",
		OwnerUserID: "u_owner",
		Status:      domain.OrgStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	// Managed user vs personal user with HomeOrgID == orgID.
	_ = s.CreateUser(domain.User{
		ID:          "u_managed",
		Email:       "managed@org.example",
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   orgID,
		Status:      domain.UserActive,
		CreatedAt:   now,
	})
	_ = s.CreateUser(domain.User{
		ID:          "u_personal_home",
		Email:       "personal@org.example",
		Role:        domain.RoleUser,
		AccountType: domain.AccountTypePersonal,
		HomeOrgID:   orgID,
		Status:      domain.UserActive,
		CreatedAt:   now,
	})

	// Cross-app authCode and refreshToken carrying OrgID == orgID on first-party client, plus personal refreshToken for managed user.
	_ = s.SaveAuthorizationCode(domain.AuthorizationCode{
		Code:      "code_org_ctx",
		UserID:    "u_personal_home",
		OrgID:     orgID,
		ClientID:  "first_party_portal",
		ExpiresAt: now.Add(5 * time.Minute),
	})
	_ = s.SaveRefreshToken(domain.RefreshToken{
		Token:     "rt_org_ctx",
		UserID:    "u_personal_home",
		OrgID:     orgID,
		ClientID:  "first_party_portal",
		CreatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
	})
	_ = s.SaveRefreshToken(domain.RefreshToken{
		Token:     "rt_managed_other_ctx",
		UserID:    "u_managed",
		OrgID:     "",
		ClientID:  "first_party_portal",
		CreatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
	})

	// Org group bound to a cross-app role binding.
	_ = s.CreateOrgGroup(domain.OrgGroup{
		ID:          "grp_org_del",
		OrgID:       orgID,
		OwnerUserID: "u_owner",
		Name:        "Org Group",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	_ = s.CreateAppRoleBinding(domain.AppRoleBinding{
		ID:          "arb_grp_org",
		AppID:       "external_app",
		RoleID:      "arole_1",
		SubjectType: domain.AppRoleSubjectGroup,
		SubjectID:   "grp_org_del",
		CreatedAt:   now,
	})

	if err := s.DeleteOrganization(orgID); err != nil {
		t.Fatalf("DeleteOrganization: %v", err)
	}

	s.mu.RLock()
	_, hasOrgCode := s.authCodes["code_org_ctx"]
	_, hasOrgRT := s.refreshTokens["rt_org_ctx"]
	managedOtherRT, hasManagedOtherRT := s.refreshTokens["rt_managed_other_ctx"]
	_, hasGroupARB := s.appRoleBindings["arb_grp_org"]
	s.mu.RUnlock()

	if hasOrgCode {
		t.Fatalf("expected authCode with OrgID physically deleted")
	}
	if hasOrgRT {
		t.Fatalf("expected refreshToken with OrgID physically deleted")
	}
	if !hasManagedOtherRT || !managedOtherRT.Revoked || managedOtherRT.RevokedAt == nil {
		t.Fatalf("expected managed user's non-org refreshToken to remain and be marked revoked, got %+v", managedOtherRT)
	}
	if hasGroupARB {
		t.Fatalf("expected appRoleBinding referencing deleted org group to be deleted")
	}

	managedUser, _ := s.GetUser("u_managed")
	if managedUser.Status != domain.UserFrozen ||
		managedUser.FreezeSource != domain.FreezeSourceOrg ||
		managedUser.FreezeReason != "Organization deleted" {
		t.Fatalf("unexpected managed user freeze state after org delete: %+v", managedUser)
	}

	personalUser, _ := s.GetUser("u_personal_home")
	if personalUser.HomeOrgID != "" || personalUser.Status != domain.UserActive {
		t.Fatalf("expected non-managed user's HomeOrgID cleared without freezing, got %+v", personalUser)
	}

	// Verify ListAllOrgAccessLogsPaginated sorts by CreatedAt DESC regardless of insertion order.
	_ = s.AppendOrgAccessLog(domain.OrgAccessLog{ID: "oal_older", OrgID: "org_2", CreatedAt: now.Add(-10 * time.Minute)})
	_ = s.AppendOrgAccessLog(domain.OrgAccessLog{ID: "oal_newer", OrgID: "org_2", CreatedAt: now})
	// Insert out-of-order oldest last so prepend puts oldest at index 0 before sorting.
	_ = s.AppendOrgAccessLog(domain.OrgAccessLog{ID: "oal_oldest", OrgID: "org_2", CreatedAt: now.Add(-30 * time.Minute)})
	logs, total, err := s.ListAllOrgAccessLogsPaginated(true, 1, 10)
	if err != nil || total != 3 {
		t.Fatalf("ListAllOrgAccessLogsPaginated: total=%d err=%v", total, err)
	}
	if logs[0].ID != "oal_newer" || logs[1].ID != "oal_older" || logs[2].ID != "oal_oldest" {
		t.Fatalf("expected CreatedAt DESC order, got [%s, %s, %s]", logs[0].ID, logs[1].ID, logs[2].ID)
	}
}

func TestCleanupRuntimeDataAlignsWithMySQLWindows(t *testing.T) {
	s := NewStore()
	cutoff := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	recentConsumed := cutoff.Add(10 * time.Minute)
	oldConsumed := cutoff.Add(-10 * time.Minute)

	s.mu.Lock()
	s.authChallenges["ch_recent_consumed"] = domain.AuthChallenge{
		Token:      "ch_recent_consumed",
		ExpiresAt:  cutoff.Add(1 * time.Hour),
		ConsumedAt: &recentConsumed,
	}
	s.authChallenges["ch_old_consumed"] = domain.AuthChallenge{
		Token:      "ch_old_consumed",
		ExpiresAt:  cutoff.Add(1 * time.Hour),
		ConsumedAt: &oldConsumed,
	}
	s.orgEmailDomains["org1::old-pending.example"] = domain.OrgEmailDomain{
		OrgID:     "org1",
		Domain:    "old-pending.example",
		Status:    domain.OrgEmailDomainPending,
		CreatedAt: cutoff.Add(-73 * time.Hour),
	}
	s.orgEmailDomains["org1::fresh-pending.example"] = domain.OrgEmailDomain{
		OrgID:     "org1",
		Domain:    "fresh-pending.example",
		Status:    domain.OrgEmailDomainPending,
		CreatedAt: cutoff.Add(-24 * time.Hour),
	}
	s.orgEmailDomains["org1::old-verified.example"] = domain.OrgEmailDomain{
		OrgID:     "org1",
		Domain:    "old-verified.example",
		Status:    domain.OrgEmailDomainVerified,
		CreatedAt: cutoff.Add(-200 * time.Hour),
	}
	s.orgInvitations["inv_old_pending"] = domain.OrgInvitation{
		ID:        "inv_old_pending",
		Token:     "inv_old_pending",
		Status:    domain.OrgInvitationPending,
		ExpiresAt: cutoff.Add(-8 * 24 * time.Hour),
	}
	s.orgInvitations["inv_recent_pending"] = domain.OrgInvitation{
		ID:        "inv_recent_pending",
		Token:     "inv_recent_pending",
		Status:    domain.OrgInvitationPending,
		ExpiresAt: cutoff.Add(-2 * 24 * time.Hour),
	}
	s.loginHistory = []domain.LoginHistory{
		{ID: "lh_old", UserID: "u1", CreatedAt: cutoff.Add(-40 * 24 * time.Hour)},
		{ID: "lh_new", UserID: "u1", CreatedAt: cutoff.Add(-5 * 24 * time.Hour)},
	}
	s.mu.Unlock()

	if err := s.CleanupRuntimeData(CleanupPlan{
		ExpiredBefore:      cutoff,
		LoginHistoryBefore: cutoff.Add(-30 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("CleanupRuntimeData: %v", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.authChallenges["ch_recent_consumed"]; !ok {
		t.Fatalf("expected authChallenge consumed AFTER ExpiredBefore to be retained")
	}
	if _, ok := s.authChallenges["ch_old_consumed"]; ok {
		t.Fatalf("expected authChallenge consumed BEFORE ExpiredBefore to be deleted")
	}
	if _, ok := s.orgEmailDomains["org1::old-pending.example"]; ok {
		t.Fatalf("expected pending domain older than 72h before ExpiredBefore to be deleted")
	}
	if _, ok := s.orgEmailDomains["org1::fresh-pending.example"]; !ok {
		t.Fatalf("expected recent pending domain to be retained")
	}
	if _, ok := s.orgEmailDomains["org1::old-verified.example"]; !ok {
		t.Fatalf("expected verified domain to be retained")
	}
	if _, ok := s.orgInvitations["inv_old_pending"]; ok {
		t.Fatalf("expected pending invitation expired >7d before ExpiredBefore to be deleted")
	}
	if _, ok := s.orgInvitations["inv_recent_pending"]; !ok {
		t.Fatalf("expected pending invitation within 7d window to be retained")
	}
	if len(s.loginHistory) != 1 || s.loginHistory[0].ID != "lh_new" {
		t.Fatalf("expected only lh_new retained after LoginHistoryBefore cleanup, got %+v", s.loginHistory)
	}
}

func TestAdminLogsSearchPrefixAndExtraColumns(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()

	uid := "user_exact_42"
	_ = s.CreateUser(domain.User{
		ID:        uid,
		Email:     "alice.wonder@corp.test",
		Role:      domain.RoleUser,
		Status:    domain.UserActive,
		CreatedAt: now,
	})
	s.AppendUserOperationLog(domain.UserOperationLog{
		ID:        "uol_1",
		UserID:    uid,
		Action:    "profile.update",
		TargetID:  "target_special_99",
		CreatedAt: now,
	})
	_ = s.CreateUserNotification(domain.UserNotification{
		ID:        "un_1",
		UserID:    uid,
		OrgName:   "Acme",
		Type:      "org_member_invited",
		CreatedAt: now,
	})
	s.mu.Lock()
	s.loginHistory = append(s.loginHistory, domain.LoginHistory{
		ID:        "lh_1",
		UserID:    uid,
		IPAddress: "203.0.113.10",
		IPCity:    "Shanghai",
		Success:   true,
		CreatedAt: now,
	})
	s.mu.Unlock()

	// Email prefix matches; mid-email substring ("wonder") and partial userID ("exact_42") must NOT match user dimension.
	if items, total, _ := s.ListAllUserOperationLogsPaginated(1, 20, "alice.w", ""); total != 1 || len(items) != 1 {
		t.Fatalf("expected email prefix 'alice.w' to match operation log, got total=%d", total)
	}
	if _, total, _ := s.ListAllUserOperationLogsPaginated(1, 20, "wonder", ""); total != 0 {
		t.Fatalf("expected non-prefix email substring 'wonder' NOT to match operation log, got total=%d", total)
	}
	if _, total, _ := s.ListAllUserOperationLogsPaginated(1, 20, "exact_42", ""); total != 0 {
		t.Fatalf("expected partial userID 'exact_42' NOT to match operation log, got total=%d", total)
	}
	if _, total, _ := s.ListAllUserOperationLogsPaginated(1, 20, "USER_EXACT_42", ""); total != 1 {
		t.Fatalf("expected exact case-insensitive userID to match, got total=%d", total)
	}
	if _, total, _ := s.ListAllUserOperationLogsPaginated(1, 20, "special_99", ""); total != 1 {
		t.Fatalf("expected TargetID substring 'special_99' to match operation log, got total=%d", total)
	}
	if _, total, _ := s.ListAllLoginHistoryPaginated(1, 20, "shanghai", ""); total != 1 {
		t.Fatalf("expected IPCity substring 'shanghai' to match login history, got total=%d", total)
	}
	if _, total, _ := s.ListAllUserNotificationsPaginated(1, 20, "member_invited", "", ""); total != 1 {
		t.Fatalf("expected Type substring 'member_invited' to match notifications, got total=%d", total)
	}
}

func TestAppRoleResourceMapOAuthIdempotencyAndOrdering(t *testing.T) {
	s := NewStore()
	base := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	// 1. ListAppRoleResourceMapByApp omits roles with zero resources.
	_ = s.CreateAppRole(domain.AppRole{ID: "ar_empty", AppID: "app_1", Code: "empty", Name: "Empty", CreatedAt: base})
	_ = s.CreateAppRole(domain.AppRole{ID: "ar_full", AppID: "app_1", Code: "full", Name: "Full", CreatedAt: base})
	_ = s.ReplaceAppRoleResources("ar_full", []string{"res_b", "res_a"}, base)

	resMap, err := s.ListAppRoleResourceMapByApp("app_1")
	if err != nil {
		t.Fatalf("ListAppRoleResourceMapByApp: %v", err)
	}
	if _, exists := resMap["ar_empty"]; exists {
		t.Fatalf("expected role with 0 resources omitted from map, got %+v", resMap)
	}
	if strings.Join(resMap["ar_full"], ",") != "res_a,res_b" {
		t.Fatalf("unexpected resources for ar_full: %v", resMap["ar_full"])
	}

	// 2. RevokeConsent and RevokeRefreshToken are idempotent on missing records.
	if err := s.RevokeConsent("non_existent_consent"); err != nil {
		t.Fatalf("expected RevokeConsent on missing ID to return nil, got %v", err)
	}
	if err := s.RevokeRefreshToken("non_existent_rt"); err != nil {
		t.Fatalf("expected RevokeRefreshToken on missing token to return nil, got %v", err)
	}

	// 3. Consents, passkeys, passkey usage logs (limit 1000), and role bindings are sorted by CreatedAt DESC.
	_ = s.SaveConsent(domain.Consent{ID: "c_old", UserID: "u_sort", ClientID: "cid_sort", CreatedAt: base})
	_ = s.SaveConsent(domain.Consent{ID: "c_new", UserID: "u_sort", ClientID: "cid_sort", CreatedAt: base.Add(time.Minute)})

	byUser := s.ListConsentsByUser("u_sort")
	if len(byUser) != 2 || byUser[0].ID != "c_new" {
		t.Fatalf("expected ListConsentsByUser CreatedAt DESC, got %+v", byUser)
	}
	byUsers, _ := s.ListConsentsByUsers([]string{"u_sort"})
	if len(byUsers["u_sort"]) != 2 || byUsers["u_sort"][0].ID != "c_new" {
		t.Fatalf("expected ListConsentsByUsers CreatedAt DESC, got %+v", byUsers["u_sort"])
	}
	byClient, _ := s.ListConsentsByClientID("cid_sort", false)
	if len(byClient) != 2 || byClient[0].ID != "c_new" {
		t.Fatalf("expected ListConsentsByClientID CreatedAt DESC, got %+v", byClient)
	}

	_ = s.CreatePasskey(domain.Passkey{ID: "pk_old", UserID: "u_sort", CredentialID: "cred_old", CreatedAt: base})
	_ = s.CreatePasskey(domain.Passkey{ID: "pk_new", UserID: "u_sort", CredentialID: "cred_new", CreatedAt: base.Add(time.Minute)})
	pks, _ := s.ListPasskeysByUser("u_sort")
	if len(pks) != 2 || pks[0].ID != "pk_new" {
		t.Fatalf("expected ListPasskeysByUser CreatedAt DESC, got %+v", pks)
	}

	for i := 0; i < 1005; i++ {
		_ = s.AppendPasskeyUsageLog(domain.PasskeyUsageLog{
			ID:        fmt.Sprintf("pul_%04d", i),
			UserID:    "u_sort",
			CreatedAt: base.Add(time.Duration(i) * time.Second),
		})
	}
	usageLogs := s.ListPasskeyUsageLogsByUser("u_sort")
	if len(usageLogs) != 1000 || usageLogs[0].ID != "pul_1004" || usageLogs[999].ID != "pul_0005" {
		t.Fatalf("expected ListPasskeyUsageLogsByUser capped at 1000 DESC [pul_1004..pul_0005], got len=%d first=%s last=%s", len(usageLogs), usageLogs[0].ID, usageLogs[len(usageLogs)-1].ID)
	}

	_ = s.CreateRole(domain.RBACRole{ID: "r_sort", Scope: domain.RoleScopeOrg, OrgID: "org_sort", Code: "member", Name: "Member", CreatedAt: base})
	_ = s.CreateRoleBinding(domain.RoleBinding{ID: "rb_old", Scope: domain.RoleScopeOrg, OrgID: "org_sort", SubjectType: domain.RoleSubjectUser, SubjectID: "u1", RoleID: "r_sort", CreatedAt: base})
	_ = s.CreateRoleBinding(domain.RoleBinding{ID: "rb_new", Scope: domain.RoleScopeOrg, OrgID: "org_sort", SubjectType: domain.RoleSubjectUser, SubjectID: "u2", RoleID: "r_sort", CreatedAt: base.Add(time.Minute)})

	rbs, _ := s.ListRoleBindings(domain.RoleScopeOrg, "org_sort")
	if len(rbs) != 2 || rbs[0].ID != "rb_new" {
		t.Fatalf("expected ListRoleBindings CreatedAt DESC, got %+v", rbs)
	}
	rbsByRole, _ := s.ListRoleBindingsByRole("r_sort")
	if len(rbsByRole) != 2 || rbsByRole[0].ID != "rb_new" {
		t.Fatalf("expected ListRoleBindingsByRole CreatedAt DESC, got %+v", rbsByRole)
	}
}

func TestDeleteUserDoesNotTreatDelegatedReviewerRoleAdminAsSubstituteSuperAdmin(t *testing.T) {
	s := NewStore()
	now := time.Now().UTC()

	if err := s.CreateRole(domain.RBACRole{
		ID:        "role_reviewer",
		Scope:     domain.RoleScopePlatform,
		Code:      domain.RoleCodePlatformAppReviewer,
		Name:      "Reviewer",
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateRole(reviewer): %v", err)
	}

	// u_super holds platform_super_admin binding (with RoleUser).
	if err := s.CreateUser(domain.User{
		ID:        "u_super",
		Email:     "super@example.com",
		Role:      domain.RoleUser,
		Status:    domain.UserActive,
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateUser(u_super): %v", err)
	}
	if err := s.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_super",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   "u_super",
		RoleID:      "role_platform_super_admin",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateRoleBinding(rb_super): %v", err)
	}

	// Remove the seeded admin@example.com now that u_super is active, leaving u_super as the sole super-admin.
	seededAdmin, err := s.FindUserByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail(admin@example.com): %v", err)
	}
	if err := s.DeleteUser(seededAdmin.ID); err != nil {
		t.Fatalf("DeleteUser(seededAdmin): %v", err)
	}

	// u_delegated has legacy RoleAdmin column, but under active platform RBAC bindings only holds reviewer role.
	if err := s.CreateUser(domain.User{
		ID:        "u_delegated",
		Email:     "reviewer@example.com",
		Role:      domain.RoleAdmin,
		Status:    domain.UserActive,
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateUser(u_delegated): %v", err)
	}
	if err := s.CreateRoleBinding(domain.RoleBinding{
		ID:          "rb_reviewer",
		Scope:       domain.RoleScopePlatform,
		SubjectType: domain.RoleSubjectUser,
		SubjectID:   "u_delegated",
		RoleID:      "role_reviewer",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("CreateRoleBinding(rb_reviewer): %v", err)
	}

	if err := s.DeleteUser("u_super"); err == nil {
		t.Fatalf("expected DeleteUser(u_super) to be blocked because u_delegated is not an effective platform_super_admin")
	}
	if err := s.DeleteUser("u_delegated"); err != nil {
		t.Fatalf("expected DeleteUser(u_delegated) to succeed while u_super remains active: %v", err)
	}
}
