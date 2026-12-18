package http

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/rbac"
)

type orgSettingsPatchRequest struct {
	RequireMFA                          *bool   `json:"require_mfa"`
	EnablePasswordLogin                 *bool   `json:"enable_password_login"`
	EnableMagicLinkLogin                *bool   `json:"enable_magic_link_login"`
	EnablePasskeyLogin                  *bool   `json:"enable_passkey_login"`
	EnableQRLogin                       *bool   `json:"enable_qr_login"`
	RestrictAppLoginToOrg               *bool   `json:"restrict_app_login_to_org"`
	PasswordMaxAgeDays                  *int    `json:"password_max_age_days"`
	RestrictEmailDomainPlatformRegister *bool   `json:"restrict_email_domain_platform_register"`
	LoginIPAllowlist                    *string `json:"login_ip_allowlist"`
	LoginTimeWindowEnabled              *bool   `json:"login_time_window_enabled"`
	LoginTimeWindowStart                *string `json:"login_time_window_start"`
	LoginTimeWindowEnd                  *string `json:"login_time_window_end"`
	LoginTimeWindowDays                 *string `json:"login_time_window_days"`
	LoginTimeWindowTimezone             *string `json:"login_time_window_timezone"`
}

func mergeOrgSettingsPatch(base domain.OrgSettings, patch *orgSettingsPatchRequest) *domain.OrgSettings {
	if patch == nil {
		return nil
	}
	merged := base
	if patch.RequireMFA != nil {
		merged.RequireMFA = *patch.RequireMFA
	}
	if patch.EnablePasswordLogin != nil {
		merged.EnablePasswordLogin = *patch.EnablePasswordLogin
	}
	if patch.EnableMagicLinkLogin != nil {
		merged.EnableMagicLinkLogin = *patch.EnableMagicLinkLogin
	}
	if patch.EnablePasskeyLogin != nil {
		merged.EnablePasskeyLogin = *patch.EnablePasskeyLogin
	}
	if patch.EnableQRLogin != nil {
		merged.EnableQRLogin = *patch.EnableQRLogin
	}
	if patch.RestrictAppLoginToOrg != nil {
		merged.RestrictAppLoginToOrg = *patch.RestrictAppLoginToOrg
	}
	if patch.PasswordMaxAgeDays != nil {
		merged.PasswordMaxAgeDays = *patch.PasswordMaxAgeDays
	}
	if patch.RestrictEmailDomainPlatformRegister != nil {
		merged.RestrictEmailDomainPlatformRegister = *patch.RestrictEmailDomainPlatformRegister
	}
	if patch.LoginIPAllowlist != nil {
		merged.LoginIPAllowlist = *patch.LoginIPAllowlist
	}
	if patch.LoginTimeWindowEnabled != nil {
		merged.LoginTimeWindowEnabled = *patch.LoginTimeWindowEnabled
	}
	if patch.LoginTimeWindowStart != nil {
		merged.LoginTimeWindowStart = *patch.LoginTimeWindowStart
	}
	if patch.LoginTimeWindowEnd != nil {
		merged.LoginTimeWindowEnd = *patch.LoginTimeWindowEnd
	}
	if patch.LoginTimeWindowDays != nil {
		merged.LoginTimeWindowDays = *patch.LoginTimeWindowDays
	}
	if patch.LoginTimeWindowTimezone != nil {
		merged.LoginTimeWindowTimezone = *patch.LoginTimeWindowTimezone
	}
	return &merged
}

func (s *Server) handleOrgOverview(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	perms := c.MustGet("org_permissions").([]string)
	actor := s.currentOrgActor(c)
	totalMembers := s.services.Org.CountMembers(orgItem.ID)
	depts, _ := s.services.Org.ListDepartments(orgItem.ID)
	groups, _ := s.services.Org.ListOrgGroups(orgItem.ID)
	apps := s.services.Org.ListOrgAppsForActor(actor, orgItem.ID)
	roles, _ := s.services.RBAC.ListRoles(domain.RoleScopeOrg, orgItem.ID)

	c.JSON(http.StatusOK, gin.H{
		"organization":     orgItem,
		"permissions":      perms,
		"delegated_apps":   actor.DelegatedApps,
		"delegated_groups": actor.DelegatedGroups,
		"stats": gin.H{
			"member_count":     totalMembers,
			"department_count": len(depts),
			"group_count":      len(groups),
			"app_count":        len(apps),
			"role_count":       len(roles),
		},
	})
}

func (s *Server) handleOrgUpdateSettings(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Name        string                   `json:"name"`
		Slug        string                   `json:"slug"`
		Description string                   `json:"description"`
		LogoURL     string                   `json:"logo_url"`
		Settings    *orgSettingsPatchRequest `json:"settings"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	mergedSettings := mergeOrgSettingsPatch(orgItem.Settings, req.Settings)
	if mergedSettings != nil && !orgItem.Settings.RequireMFA && mergedSettings.RequireMFA {
		sessionACR := ""
		if sessVal, ok := c.Get("session"); ok {
			if typedSess, valid := sessVal.(domain.Session); valid {
				sessionACR = typedSess.ACR
			}
		}
		if !authutil.SessionSatisfiesOrgMFA(s.services.Passkey, user, sessionACR) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "enable mfa on your own account before requiring mfa for organization members"})
			return
		}
	}
	updated, err := s.services.Org.UpdateOrganization(orgItem.ID, req.Name, req.Slug, req.Description, req.LogoURL, mergedSettings, "")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(user.ID, user.Role, "org.settings.update", orgItem.ID, map[string]any{"name": updated.Name})
	emailDomainsChanged := !stringSlicesEqualFold(orgItem.Settings.AllowedEmailDomains, updated.Settings.AllowedEmailDomains) ||
		orgItem.Settings.RestrictEmailDomainPlatformRegister != updated.Settings.RestrictEmailDomainPlatformRegister
	if emailDomainsChanged {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.email_domains.update", "organization", orgItem.ID, map[string]any{
			"allowed_email_domains":                   updated.Settings.AllowedEmailDomains,
			"restrict_email_domain_platform_register": updated.Settings.RestrictEmailDomainPlatformRegister,
		})
	} else {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.settings.update", "organization", orgItem.ID, map[string]any{
			"name": updated.Name,
			"slug": updated.Slug,
		})
	}
	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleUploadOrgAvatar(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_avatar_upload:"+orgItem.ID, 15, 10*time.Minute) {
		return
	}
	prefix := "org-avatar-" + appurl.UploadOwnerScopeToken(orgItem.ID) + "__"
	logoURL, ok := s.storeUploadedImageOrRespond(c, "file", "org-avatars", prefix, "missing avatar file")
	if !ok {
		return
	}
	targetPath := strings.TrimPrefix(logoURL, "/")
	if _, err := s.services.Org.UpdateOrganizationLogoURL(orgItem.ID, logoURL); err != nil {
		_ = os.Remove(targetPath)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.settings.update", "organization", orgItem.ID, map[string]any{
		"name": orgItem.Name,
	})
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: logoURL}})
}

func (s *Server) handleDeleteOrgAvatar(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if _, err := s.services.Org.UpdateOrganizationLogoURL(orgItem.ID, ""); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.settings.update", "organization", orgItem.ID, map[string]any{
		"name": orgItem.Name,
	})
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: ""}})
}

func stringSlicesEqualFold(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(strings.TrimSpace(a[i]), strings.TrimSpace(b[i])) {
			return false
		}
	}
	return true
}

func (s *Server) handleOrgListApps(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	c.JSON(http.StatusOK, gin.H{"items": s.services.Org.ListOrgAppsForActor(s.currentOrgActor(c), orgItem.ID)})
}

func (s *Server) handleOrgCreateApp(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Name                   string   `json:"name"`
		Description            string   `json:"description"`
		IconURL                string   `json:"icon_url"`
		RedirectURIs           []string `json:"redirect_uris"`
		PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
		FrontChannelLogoutURI  string   `json:"frontchannel_logout_uri"`
		AllowGetSessionLogout  bool     `json:"allow_get_session_logout"`
		Scopes                 []string `json:"scopes"`
		AccessScope            string   `json:"access_scope"`
		GrantTypes             []string `json:"grant_types"`
		AllowedAudiences       []string `json:"allowed_audiences"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, rawSecret, err := s.services.Org.CreateOrgApp(orgItem.ID, user.ID, req.Name, req.Description, req.IconURL, req.RedirectURIs, req.PostLogoutRedirectURIs, req.FrontChannelLogoutURI, req.AllowGetSessionLogout, req.Scopes, req.AccessScope, req.GrantTypes, req.AllowedAudiences)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.create", "app", app.ID, map[string]any{
		"name":      app.Name,
		"client_id": app.ClientID,
	})
	c.JSON(http.StatusCreated, gin.H{"app": app, "client_secret": rawSecret})
}

func (s *Server) handleOrgUpdateApp(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Name                   string   `json:"name"`
		Description            string   `json:"description"`
		IconURL                string   `json:"icon_url"`
		RedirectURIs           []string `json:"redirect_uris"`
		PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
		FrontChannelLogoutURI  string   `json:"frontchannel_logout_uri"`
		AllowGetSessionLogout  bool     `json:"allow_get_session_logout"`
		Scopes                 []string `json:"scopes"`
		AccessScope            string   `json:"access_scope"`
		GrantTypes             []string `json:"grant_types"`
		AllowedAudiences       []string `json:"allowed_audiences"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Org.UpdateOrgApp(orgItem.ID, c.Param("appId"), req.Name, req.Description, req.IconURL, req.RedirectURIs, req.PostLogoutRedirectURIs, req.FrontChannelLogoutURI, req.AllowGetSessionLogout, req.Scopes, req.AccessScope, req.GrantTypes, req.AllowedAudiences)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.update", "app", app.ID, map[string]any{
		"name":      app.Name,
		"client_id": app.ClientID,
	})
	c.JSON(http.StatusOK, gin.H{"app": app})
}

func (s *Server) handleOrgResetAppSecret(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	appID := c.Param("appId")
	rawSecret, err := s.services.Org.ResetOrgAppSecret(orgItem.ID, appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.reset_secret", "app", appID, map[string]any{"app_id": appID})
	c.JSON(http.StatusOK, gin.H{"client_secret": rawSecret})
}

func (s *Server) handleOrgDeleteApp(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	appID := c.Param("appId")
	if err := s.services.Org.DeleteOrgApp(orgItem.ID, appID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.delete", "app", appID, map[string]any{"app_id": appID})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListGroups(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListOrgGroupsWithStatsForActor(s.currentOrgActor(c), orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgListGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	groupID := c.Param("groupId")
	page, pageSize := parsePageParams(c, 20)
	filter := domain.OrgGroupMemberFilter{
		Page:         page,
		PageSize:     pageSize,
		Keyword:      c.Query("keyword"),
		DepartmentID: c.Query("department_id"),
		AccountType:  c.Query("account_type"),
		Status:       c.Query("status"),
	}
	items, total, summary, err := s.services.Org.ListOrgGroupMembersPageForActor(s.currentOrgActor(c), orgItem.ID, groupID, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"summary":   summary,
	})
}

func (s *Server) handleOrgBatchAddGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	var req struct {
		UserIDs               []string `json:"user_ids"`
		DepartmentID          string   `json:"department_id"`
		IncludeSubDepartments bool     `json:"include_sub_departments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	added, skipped, err := s.services.Org.BatchAddOrgGroupMembersForActor(
		s.currentOrgActor(c),
		orgItem.ID,
		groupID,
		req.UserIDs,
		req.DepartmentID,
		req.IncludeSubDepartments,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.members.add", "group", groupID, map[string]any{
		"added":         added,
		"skipped":       skipped,
		"department_id": req.DepartmentID,
	})
	c.JSON(http.StatusOK, gin.H{"added": added, "skipped": skipped})
}

func (s *Server) handleOrgBatchRemoveGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	var req struct {
		UserIDs         []string `json:"user_ids"`
		RemoveSuspended bool     `json:"remove_suspended"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	removed, err := s.services.Org.BatchRemoveOrgGroupMembersForActor(s.currentOrgActor(c), orgItem.ID, groupID, req.UserIDs, req.RemoveSuspended)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.members.remove", "group", groupID, map[string]any{
		"removed":          removed,
		"remove_suspended": req.RemoveSuspended,
	})
	c.JSON(http.StatusOK, gin.H{"removed": removed})
}

func (s *Server) handleOrgBatchTransferGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	var req struct {
		TargetGroupID string   `json:"target_group_id"`
		UserIDs       []string `json:"user_ids"`
		Mode          string   `json:"mode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "copy" {
		mode = "move"
	}
	added, skipped, removed, err := s.services.Org.BatchTransferOrgGroupMembersForActor(
		s.currentOrgActor(c),
		orgItem.ID,
		groupID,
		req.TargetGroupID,
		req.UserIDs,
		mode,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.members.transfer", "group", groupID, map[string]any{
		"target_group_id": req.TargetGroupID,
		"mode":            mode,
		"added":           added,
		"skipped":         skipped,
		"removed":         removed,
	})
	c.JSON(http.StatusOK, gin.H{"added": added, "skipped": skipped, "removed": removed})
}

func (s *Server) handleOrgResolveGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	groupID := c.Param("groupId")
	var req struct {
		Identifiers []string `json:"identifiers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	matched, notFound, err := s.services.Org.ResolveOrgGroupMemberIdentifiersForActor(s.currentOrgActor(c), orgItem.ID, groupID, req.Identifiers)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"matched": matched, "not_found": notFound})
}

func (s *Server) handleOrgCheckGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	groupID := c.Param("groupId")
	var req struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	existing, err := s.services.Org.CheckOrgGroupMembershipForActor(s.currentOrgActor(c), orgItem.ID, groupID, req.UserIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"existing_user_ids": existing})
}

func (s *Server) handleOrgCreateGroup(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	grp, err := s.services.Org.CreateOrgGroup(orgItem.ID, user.ID, req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.create", "group", grp.ID, map[string]any{"name": grp.Name})
	c.JSON(http.StatusCreated, gin.H{"group": grp})
}

func (s *Server) handleOrgUpdateGroup(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	grp, err := s.services.Org.UpdateOrgGroup(orgItem.ID, c.Param("groupId"), req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.update", "group", grp.ID, map[string]any{"name": grp.Name})
	c.JSON(http.StatusOK, gin.H{"group": grp})
}

func (s *Server) handleOrgReplaceGroupMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	var req struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Org.ReplaceOrgGroupMembersForActor(s.currentOrgActor(c), orgItem.ID, groupID, req.UserIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.members.update", "group", groupID, map[string]any{"count": len(req.UserIDs)})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgDeleteGroup(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	if err := s.services.Org.DeleteOrgGroupForActor(s.currentOrgActor(c), orgItem.ID, groupID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.group.delete", "group", groupID, map[string]any{"group_id": groupID})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgUpdateAppAccessGroups(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	appID := c.Param("appId")
	var req struct {
		GroupIDs    []string `json:"group_ids"`
		AccessScope string   `json:"access_scope"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Org.ReplaceOrgAppGroupBindings(orgItem.ID, appID, req.GroupIDs, req.AccessScope); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.access_groups.update", "app", appID, map[string]any{
		"count":        len(req.GroupIDs),
		"access_scope": req.AccessScope,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListAppAccessGroups(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, accessScope, err := s.services.Org.ListOrgAppGroupBindings(orgItem.ID, c.Param("appId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "access_scope": accessScope})
}

func (s *Server) handleOrgListAccessLogs(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListOrgAccessLogViewsForActor(
		s.currentOrgActor(c),
		orgItem.ID,
		page,
		pageSize,
		c.Query("keyword"),
		c.Query("target_type"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleOrgDeletionCheck(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	check, err := s.services.Org.GetOrganizationDeletionCheck(orgItem.ID, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, check)
}

func (s *Server) handleOrgRequestDeletion(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		ConfirmName string `json:"confirm_name"`
	}
	_ = c.ShouldBindJSON(&req)
	updated, err := s.services.Org.RequestOrganizationDeletion(orgItem.ID, user.ID, req.ConfirmName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	detail := map[string]any{"name": updated.Name}
	if updated.DeletionScheduledAt != nil {
		detail["scheduled_at"] = updated.DeletionScheduledAt.Format("2006-01-02 15:04:05 UTC")
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.deletion.request", "organization", orgItem.ID, detail)
	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleOrgCancelDeletion(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	updated, err := s.services.Org.CancelOrganizationDeletion(orgItem.ID, user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.deletion.cancel", "organization", orgItem.ID, map[string]any{"name": updated.Name})
	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleOrgListPermissionCatalog(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": rbac.OrgPermissionCatalog()})
}
