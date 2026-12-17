package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service"
)

func (s *Server) handleUsers(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	emailKeyword := strings.TrimSpace(c.Query("email_keyword"))
	statusFilter := strings.TrimSpace(c.Query("status"))
	userID := strings.TrimSpace(c.Query("user_id"))
	accountTypeFilter := strings.TrimSpace(c.Query("account_type"))

	result, err := s.services.Admin.ListUsersPaginated(page, pageSize, emailKeyword, statusFilter, userID, accountTypeFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	users := result.Items
	metaMap, err := s.services.Admin.BatchLoadUserMeta(users)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	canCreateOrgMap := s.services.Org.CanUsersCreateOrganization(users)

	items := make([]gin.H, 0, len(users))
	for _, user := range users {
		meta := metaMap[user.ID]
		authorizedApps := make([]gin.H, 0, len(meta.AuthorizedApps))
		for _, consent := range meta.AuthorizedApps {
			authorizedApps = append(authorizedApps, gin.H{
				"id":         consent.ID,
				"client_id":  consent.ClientID,
				"app_name":   consent.AppName,
				"icon_url":   consent.IconURL,
				"scopes":     consent.Scopes,
				"created_at": consent.CreatedAt,
				"revoked_at": consent.RevokedAt,
			})
		}
		items = append(items, gin.H{
			"id":                            user.ID,
			"country":                       user.Country,
			"preferred_locale":              user.PreferredLocale,
			"email":                         user.Email,
			"display_name":                  user.DisplayName,
			"phone":                         user.Phone,
			"last_device_ip":                user.LastDeviceIP,
			"gender":                        user.Gender,
			"role":                          user.Role,
			"account_type":                  user.AccountType,
			"is_managed_account":            user.AccountType == domain.AccountTypeManaged,
			"home_org_id":                   user.HomeOrgID,
			"managed_org_name":              meta.ManagedOrgName,
			"managed_org_slug":              meta.ManagedOrgSlug,
			"managed_org_owner_id":          meta.ManagedOrgOwnerID,
			"managed_org_owner_name":        meta.ManagedOrgOwnerName,
			"managed_org_owner_email":       meta.ManagedOrgOwnerEmail,
			"can_create_org":                canCreateOrgMap[user.ID],
			"status":                        user.Status,
			"freeze_reason":                 user.FreezeReason,
			"mfa_enabled":                   user.MFAEnabled,
			"passkey_count":                 meta.PasskeyCount,
			"passkey_enabled":               meta.PasskeyCount > 0,
			"authorized_app_count":          len(meta.AuthorizedApps),
			"authorized_apps":               authorizedApps,
			"created_at":                    user.CreatedAt,
			"deletion_requested_at":         user.DeletionRequestedAt,
			"deletion_scheduled_at":         user.DeletionScheduledAt,
			"personal_announcement_enabled": meta.AnnouncementEnabled,
			"personal_announcement_content": meta.AnnouncementContent,
			"security_policy":               meta.SecurityPolicy,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func (s *Server) handleAdminDashboardSummary(c *gin.Context) {
	result, err := s.services.Admin.GetDashboardSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total_users":   result.TotalUsers,
			"active_users":  result.ActiveUsers,
			"pending_apps":  result.PendingApps,
			"approved_apps": result.ApprovedApps,
			"audit_logs":    result.AuditLogs,
			"policies":      result.Policies,
		},
	})
}

func (s *Server) handleCreateUser(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req createAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := s.services.Admin.CreateUser(admin.ID, service.CreateUserInput{
		Email:               req.Email,
		DisplayName:         req.DisplayName,
		Password:            req.Password,
		ForcePasswordChange: req.ForcePasswordChange,
		Role:                domain.Role(req.Role),
		Status:              domain.UserStatus(req.Status),
		FreezeReason:        req.FreezeReason,
		Country:             req.Country,
		ActorIsSuperAdmin:   actor.IsOwnerOrSuper,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (s *Server) handleUpdateUser(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req updateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := s.services.Admin.UpdateUser(admin.ID, c.Param("id"), service.UpdateUserInput{
		Email:               req.Email,
		DisplayName:         req.DisplayName,
		Phone:               req.Phone,
		Password:            req.Password,
		ForcePasswordChange: req.ForcePasswordChange,
		Role:                domain.Role(req.Role),
		Status:              domain.UserStatus(req.Status),
		FreezeReason:        req.FreezeReason,
		Country:             req.Country,
		Gender:              req.Gender,
		CanCreateOrg:        req.CanCreateOrg,
		ActorIsSuperAdmin:   actor.IsOwnerOrSuper,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (s *Server) handleFreezeUser(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req freezeUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := s.services.Admin.FreezeUserWithActor(admin.ID, actor.IsOwnerOrSuper, c.Param("id"), req.Frozen, req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (s *Server) handleBatchFreezeUsers(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req batchFreezeUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.BatchFreezeUsersWithActor(admin.ID, actor.IsOwnerOrSuper, req.UserIDs, req.Frozen, req.Reason); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (s *Server) handleBatchDeleteUsers(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req batchUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteUsersWithActor(admin.ID, actor.IsOwnerOrSuper, req.UserIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleUpdateUserAnnouncement(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req updateUserAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.UpdateUserAnnouncementWithActor(admin.ID, actor.IsOwnerOrSuper, c.Param("id"), req.Enabled, req.Content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (s *Server) handleGetUserSecurityPolicy(c *gin.Context) {
	result, err := s.services.Admin.GetUserSecurityPolicy(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleUpdateUserSecurityPolicy(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req updateUserSecurityPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Admin.UpdateUserSecurityPolicy(admin.ID, c.Param("id"), service.UpdateUserSecurityPolicyInput{
		ForcePhoneBindingNextLogin:   req.ForcePhoneBindingNextLogin,
		ForceMFAEnrollmentNextLogin:  req.ForceMFAEnrollmentNextLogin,
		ForcePasswordChangeNextLogin: req.ForcePasswordChangeNextLogin,
		LoginStepUpMode:              domain.LoginStepUpMode(req.LoginStepUpMode),
		ActorIsSuperAdmin:            actor.IsOwnerOrSuper,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleDisableUserMFA(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req struct {
		RequireReenrollNextLogin bool `json:"require_reenroll_next_login"`
	}
	_ = c.ShouldBindJSON(&req)
	result, err := s.services.Admin.DisableUserMFA(admin.ID, actor.IsOwnerOrSuper, c.Param("id"), req.RequireReenrollNextLogin)
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(err.Error())), "forbidden:") {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func parseOptionalRFC3339(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (s *Server) handleUserOperationLogs(c *gin.Context) {
	page, _ := strconv.Atoi(strings.TrimSpace(c.Query("page")))
	pageSize, _ := strconv.Atoi(strings.TrimSpace(c.Query("page_size")))
	result, err := s.services.Admin.ListUserOperationLogs(c.Param("id"), page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     result.Items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func (s *Server) handleDeleteUserOperationLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	actor := s.currentPlatformActor(c)
	var req deleteUserOperationLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	startAt, err := parseOptionalRFC3339(req.StartAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_at"})
		return
	}
	endAt, err := parseOptionalRFC3339(req.EndAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_at"})
		return
	}
	deleted, err := s.services.Admin.DeleteUserOperationLogsWithActor(admin.ID, actor.IsOwnerOrSuper, c.Param("id"), req.DeleteAll, startAt, endAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleReviewApp(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req reviewAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Apps.ReviewApp(admin.ID, c.Param("id"), req.Approved, req.Comment)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, app)
}

func (s *Server) handleAdminApps(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	page, _ := strconv.Atoi(strings.TrimSpace(c.Query("page")))
	pageSize, _ := strconv.Atoi(strings.TrimSpace(c.Query("page_size")))
	statusFilter := strings.TrimSpace(c.Query("status"))
	nameKeyword := strings.TrimSpace(c.Query("name_keyword"))
	ownerType := strings.TrimSpace(c.Query("owner_type"))
	if ownerType == "" {
		ownerType = strings.TrimSpace(c.Query("category"))
	}
	result, err := s.services.Admin.ListAppsPaginated(page, pageSize, statusFilter, nameKeyword, ownerType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	orgIDs := make([]string, 0, len(result.Items))
	for _, app := range result.Items {
		if strings.TrimSpace(app.OrgID) != "" {
			orgIDs = append(orgIDs, app.OrgID)
		}
	}
	orgNames := s.services.Admin.ResolveOrgNames(orgIDs)
	items := make([]gin.H, 0, len(result.Items))
	for _, app := range result.Items {
		item := s.adminAppResponse(app, admin.ID, false)
		if name := orgNames[strings.TrimSpace(app.OrgID)]; name != "" {
			item["org_name"] = name
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func (s *Server) adminAppResponse(app domain.ClientApp, adminID string, includeClientSecret bool) gin.H {
	return adminAppResponse(app, adminID, s.services.Admin.AppOwnerIsAdmin(app), includeClientSecret)
}

func adminAppResponse(app domain.ClientApp, adminID string, ownerIsAdmin bool, includeClientSecret bool) gin.H {
	response := gin.H{
		"id":                        app.ID,
		"name":                      app.Name,
		"icon_url":                  app.IconURL,
		"owner_user_id":             app.OwnerUserID,
		"org_id":                    app.OrgID,
		"admin_owned":               app.OwnerUserID == adminID,
		"admin_created":             ownerIsAdmin,
		"client_id":                 app.ClientID,
		"has_client_secret":         app.HasClientSecret,
		"redirect_uris":             app.RedirectURIs,
		"post_logout_redirect_uris": app.PostLogoutRedirectURIs,
		"frontchannel_logout_uri":   app.FrontChannelLogoutURI,
		"allow_get_session_logout":  app.AllowGetSessionLogout,
		"scopes":                    app.Scopes,
		"grant_types":               app.EffectiveGrantTypes(),
		"allowed_audiences":         app.AllowedAudiences,
		"status":                    app.Status,
		"access_scope":              domain.NormalizeAppAccessScope(string(app.AccessScope)),
		"description":               app.Description,
		"created_at":                app.CreatedAt,
		"updated_at":                app.UpdatedAt,
		"review_comment":            app.ReviewComment,
	}
	if includeClientSecret && strings.TrimSpace(app.ClientSecret) != "" {
		response["client_secret"] = app.ClientSecret
	}
	return response
}

func (s *Server) handleAdminGetAppAccessControl(c *gin.Context) {
	view, err := s.services.Admin.GetAppAccessControl(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, view)
}

func (s *Server) handleAdminUpdateAppAccessControl(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req struct {
		AccessScope string   `json:"access_scope"`
		GroupIDs    []string `json:"group_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	view, err := s.services.Admin.UpdateAppAccessControl(admin.ID, c.Param("id"), req.AccessScope, req.GroupIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, view)
}

func (s *Server) handleCreateAdminApp(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req createAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Admin.CreateApp(
		admin.ID,
		req.Name,
		req.IconURL,
		req.Description,
		req.FrontChannelLogoutURI,
		req.AllowGetSessionLogout,
		req.RedirectURIs,
		req.PostLogoutRedirectURIs,
		req.Scopes,
		req.GrantTypes,
		req.AllowedAudiences,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.adminAppResponse(app, admin.ID, false))
}

func (s *Server) handleUpdateAdminApp(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req createAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Admin.UpdateApp(
		admin.ID,
		c.Param("id"),
		req.Name,
		req.IconURL,
		req.Description,
		req.FrontChannelLogoutURI,
		req.AllowGetSessionLogout,
		req.RedirectURIs,
		req.PostLogoutRedirectURIs,
		req.Scopes,
		req.GrantTypes,
		req.AllowedAudiences,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.adminAppResponse(app, admin.ID, false))
}

func (s *Server) handleResetAdminAppSecret(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	app, err := s.services.Admin.ResetAdminOwnedAppSecret(admin.ID, c.Param("id"))
	if err != nil {
		if err == service.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.adminAppResponse(app, admin.ID, true))
}

func (s *Server) handleSetAdminAppDisabled(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req setAppDisabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Admin.SetAdminOwnedAppDisabled(admin.ID, c.Param("id"), req.Disabled)
	if err != nil {
		if err == service.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.adminAppResponse(app, admin.ID, false))
}

func (s *Server) handleUploadAdminAppIcon(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "app_icon_upload:"+admin.ID, 20, 10*time.Minute) {
		return
	}
	url, err := s.storeUploadedImage(c, "file", "app-icons", "app-icon-admin__")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing icon file"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: url}})
}

func (s *Server) handleDeleteApp(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	if err := s.services.Admin.DeleteApp(admin.ID, c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleBatchDeleteApps(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchAppsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteApps(admin.ID, req.AppIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleAuditLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	result, err := s.services.Admin.ListAuditLogsPaginated(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     result.Items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func (s *Server) handleAppAuditLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 200)
	res, err := s.services.Admin.ListAppAuditLogsPaginated(c.Param("id"), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     res.Items,
		"total":     res.Total,
		"page":      res.Page,
		"page_size": res.PageSize,
	})
}

func (s *Server) handleDeleteAppAuditLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req deleteAppAuditLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	startAt, err := parseOptionalRFC3339(req.StartAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_at"})
		return
	}
	endAt, err := parseOptionalRFC3339(req.EndAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_at"})
		return
	}
	deleted, err := s.services.Admin.DeleteAppAuditLogs(admin.ID, c.Param("id"), startAt, endAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleEmailSendLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	keyword := strings.TrimSpace(c.Query("keyword"))
	items, total, curPage, curSize, err := s.services.Admin.ListEmailSendLogsPaginated(page, pageSize, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": curPage, "page_size": curSize})
}

func (s *Server) handlePhoneSendLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	keyword := strings.TrimSpace(c.Query("keyword"))
	items, total, curPage, curSize, err := s.services.Admin.ListPhoneSendLogsPaginated(page, pageSize, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": curPage, "page_size": curSize})
}

func (s *Server) handleBatchDeleteEmailSendLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchLogIDsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteEmailSendLogs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleBatchDeletePhoneSendLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchLogIDsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeletePhoneSendLogs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleBatchDeleteAuditLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchLogIDsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteAuditLogs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleGatewayPolicies(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": s.services.Admin.ListGatewayPolicies()})
}

func (s *Server) handleAdminScopes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": s.services.Admin.ListScopes()})
}

func (s *Server) handleUpsertScope(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req upsertScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := c.Param("key")
	if key == "" {
		key = req.Key
	}
	scope, err := s.services.Admin.UpsertScope(admin.ID, domain.ScopeDefinition{
		Key:                 key,
		DisplayName:         req.DisplayName,
		Description:         req.Description,
		Enabled:             req.Enabled,
		DeveloperSelectable: req.DeveloperSelectable,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scope)
}

func (s *Server) handleDeleteScope(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	if err := s.services.Admin.DeleteScope(admin.ID, c.Param("key")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
