package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

func (s *Server) handleOrgOverview(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	perms := c.MustGet("org_permissions").([]string)
	_, totalMembers, _ := s.services.Org.ListMembers(orgItem.ID, 1, 1, "", "all", "")
	depts, _ := s.services.Org.ListDepartments(orgItem.ID)
	groups, _ := s.services.Org.ListOrgGroups(orgItem.ID)
	apps := s.services.Org.ListOrgApps(orgItem.ID)
	roles, _ := s.services.RBAC.ListRoles(domain.RoleScopeOrg, orgItem.ID)

	c.JSON(http.StatusOK, gin.H{
		"organization": orgItem,
		"permissions":  perms,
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
		Name        string              `json:"name"`
		Slug        string              `json:"slug"`
		Description string              `json:"description"`
		LogoURL     string              `json:"logo_url"`
		Settings    *domain.OrgSettings `json:"settings"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := s.services.Org.UpdateOrganization(orgItem.ID, req.Name, req.Slug, req.Description, req.LogoURL, req.Settings, "")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(user.ID, user.Role, "org.settings.update", orgItem.ID, map[string]any{"name": updated.Name})
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.settings.update", "organization", orgItem.ID, map[string]any{
		"name": updated.Name,
		"slug": updated.Slug,
	})
	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleOrgListApps(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	c.JSON(http.StatusOK, gin.H{"items": s.services.Org.ListOrgApps(orgItem.ID)})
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
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, rawSecret, err := s.services.Org.CreateOrgApp(orgItem.ID, user.ID, req.Name, req.Description, req.IconURL, req.RedirectURIs, req.PostLogoutRedirectURIs, req.FrontChannelLogoutURI, req.AllowGetSessionLogout, req.Scopes)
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
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Org.UpdateOrgApp(orgItem.ID, c.Param("appId"), req.Name, req.Description, req.IconURL, req.RedirectURIs, req.PostLogoutRedirectURIs, req.FrontChannelLogoutURI, req.AllowGetSessionLogout, req.Scopes)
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
	items, err := s.services.Org.ListOrgGroups(orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	type groupWithMembers struct {
		domain.DeveloperGroup
		MemberIDs []string `json:"member_ids"`
	}
	out := make([]groupWithMembers, 0, len(items))
	for _, g := range items {
		memberIDs, _ := s.services.Org.ListOrgGroupMembers(orgItem.ID, g.ID)
		if memberIDs == nil {
			memberIDs = []string{}
		}
		out = append(out, groupWithMembers{DeveloperGroup: g, MemberIDs: memberIDs})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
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
	if err := s.services.Org.ReplaceOrgGroupMembers(orgItem.ID, groupID, req.UserIDs); err != nil {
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
	if err := s.services.Org.DeleteOrgGroup(orgItem.ID, groupID); err != nil {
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
		GroupIDs []string `json:"group_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Org.ReplaceOrgAppGroupBindings(orgItem.ID, appID, req.GroupIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.app.access_groups.update", "app", appID, map[string]any{"count": len(req.GroupIDs)})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListAppAccessGroups(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListOrgAppGroupBindings(orgItem.ID, c.Param("appId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgListAccessLogs(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListOrgAccessLogViews(orgItem.ID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleOrgListManagedUsers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	groupIDs := []string{}
	if raw := strings.TrimSpace(c.Query("group_ids")); raw != "" {
		groupIDs = strings.Split(raw, ",")
	}
	items, total, err := s.services.Org.ListOrgManagedUsers(orgItem.ID, page, pageSize, c.Query("app_id"), c.Query("email"), groupIDs)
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
