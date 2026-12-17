package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

type createRBACRoleRequest struct {
	Code        string               `json:"code"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	DataScope   domain.RoleDataScope `json:"data_scope"`
	Permissions []string             `json:"permissions"`
}

type updateRBACRoleRequest struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	DataScope   domain.RoleDataScope `json:"data_scope"`
	Permissions []string             `json:"permissions"`
}

func (s *Server) handleScopedListRoles(c *gin.Context, scope domain.RoleScope, orgID string) {
	items, err := s.services.RBAC.ListRoles(scope, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleScopedListRoleBindings(c *gin.Context, scope domain.RoleScope, orgID string) {
	page, pageSize := parsePageParams(c, 50)
	allItems, err := s.services.RBAC.ListBindings(scope, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	items, total := paginateSlice(allItems, page, pageSize)
	writePagedJSON(c, items, total, page, pageSize)
}

func (s *Server) handleScopedCreateRole(c *gin.Context, actorCtx rbac.ActorContext, scope domain.RoleScope, orgID string, onCreated func(role domain.RBACRole)) {
	var req createRBACRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role, err := s.services.RBAC.CreateRole(actorCtx, scope, orgID, req.Code, req.Name, req.Description, req.DataScope, req.Permissions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if onCreated != nil {
		onCreated(role)
	}
	c.JSON(http.StatusCreated, gin.H{"role": role})
}

func (s *Server) handleScopedUpdateRole(c *gin.Context, actorCtx rbac.ActorContext, scope domain.RoleScope, orgID string, onUpdated func(role domain.RBACRole)) {
	var req updateRBACRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role, err := s.services.RBAC.UpdateRole(actorCtx, scope, orgID, c.Param("roleId"), req.Name, req.Description, req.DataScope, req.Permissions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if onUpdated != nil {
		onUpdated(role)
	}
	c.JSON(http.StatusOK, gin.H{"role": role})
}

func (s *Server) handleScopedDeleteRole(c *gin.Context, actorCtx rbac.ActorContext, scope domain.RoleScope, orgID string, onDeleted func(roleID string)) {
	roleID := c.Param("roleId")
	if err := s.services.RBAC.DeleteRole(actorCtx, scope, orgID, roleID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if onDeleted != nil {
		onDeleted(roleID)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleScopedDeleteRoleBinding(c *gin.Context, actorCtx rbac.ActorContext, scope domain.RoleScope, orgID string, onDeleted func(bindingID string)) {
	bindingID := c.Param("bindingId")
	if err := s.services.RBAC.UnbindRole(actorCtx, scope, orgID, bindingID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if onDeleted != nil {
		onDeleted(bindingID)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- Platform RBAC & Organizations Admin Handlers (/api/admin/roles/*, /api/admin/organizations/*) ---

func (s *Server) handleAdminPermissionCatalog(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": rbac.PlatformPermissionCatalog()})
}

func (s *Server) handleAdminListRoles(c *gin.Context) {
	s.handleScopedListRoles(c, domain.RoleScopePlatform, "")
}

func (s *Server) handleAdminCreateRole(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	s.handleScopedCreateRole(c, s.currentPlatformActor(c), domain.RoleScopePlatform, "", func(role domain.RBACRole) {
		s.services.Audit.Record(actor.ID, actor.Role, "admin.role.create", role.ID, map[string]any{"code": role.Code, "name": role.Name})
	})
}

func (s *Server) handleAdminUpdateRole(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	s.handleScopedUpdateRole(c, s.currentPlatformActor(c), domain.RoleScopePlatform, "", func(role domain.RBACRole) {
		s.services.Audit.Record(actor.ID, actor.Role, "admin.role.update", role.ID, map[string]any{"name": role.Name})
	})
}

func (s *Server) handleAdminDeleteRole(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	s.handleScopedDeleteRole(c, s.currentPlatformActor(c), domain.RoleScopePlatform, "", func(roleID string) {
		s.services.Audit.Record(actor.ID, actor.Role, "admin.role.delete", roleID, nil)
	})
}

func (s *Server) handleAdminListRoleBindings(c *gin.Context) {
	s.handleScopedListRoleBindings(c, domain.RoleScopePlatform, "")
}

func (s *Server) handleAdminCreateRoleBinding(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	var req struct {
		UserID string `json:"user_id"`
		RoleID string `json:"role_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	binding, err := s.services.RBAC.BindRole(s.currentPlatformActor(c), domain.RoleScopePlatform, "", domain.RoleSubjectUser, req.UserID, req.RoleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.role_binding.create", binding.ID, map[string]any{"user_id": req.UserID, "role_id": req.RoleID})
	c.JSON(http.StatusCreated, gin.H{"binding": binding})
}

func (s *Server) handleAdminDeleteRoleBinding(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	s.handleScopedDeleteRoleBinding(c, s.currentPlatformActor(c), domain.RoleScopePlatform, "", func(bindingID string) {
		s.services.Audit.Record(actor.ID, actor.Role, "admin.role_binding.delete", bindingID, nil)
	})
}

func (s *Server) handleAdminReplaceUserRoles(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	targetUserID := c.Param("id")
	var req struct {
		RoleIDs []string `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.RBAC.ReplaceSubjectRoles(s.currentPlatformActor(c), domain.RoleScopePlatform, "", domain.RoleSubjectUser, targetUserID, req.RoleIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.user.roles.update", targetUserID, map[string]any{"role_ids": req.RoleIDs})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- Admin Organizations Management ---

func (s *Server) handleAdminListOrganizations(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListOrganizations(page, pageSize, c.Query("keyword"), c.Query("status"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	writePagedJSON(c, items, total, page, pageSize)
}

func (s *Server) handleAdminCreateOrganization(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	var req struct {
		OwnerUserID string `json:"owner_user_id"`
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
		LogoURL     string `json:"logo_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ownerID := strings.TrimSpace(req.OwnerUserID)
	if ownerID == "" {
		ownerID = actor.ID
	}
	orgItem, err := s.services.Org.CreateOrganization(ownerID, req.Name, req.Slug, req.Description, req.LogoURL, domain.OrgTypeEnterprise)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.org.create", orgItem.ID, map[string]any{"name": orgItem.Name, "owner_user_id": ownerID})
	c.JSON(http.StatusCreated, gin.H{"organization": orgItem})
}

func (s *Server) handleAdminUpdateOrganization(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	orgID := c.Param("orgId")
	var req struct {
		Name        string                    `json:"name"`
		Slug        string                    `json:"slug"`
		Description string                    `json:"description"`
		LogoURL     string                    `json:"logo_url"`
		Status      domain.OrganizationStatus `json:"status"`
		Settings    *orgSettingsPatchRequest  `json:"settings"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var mergedSettings *domain.OrgSettings
	if req.Settings != nil {
		existingOrg, getErr := s.services.Org.GetOrganization(orgID)
		if getErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": getErr.Error()})
			return
		}
		mergedSettings = mergeOrgSettingsPatch(existingOrg.Settings, req.Settings)
	}
	updated, err := s.services.Org.UpdateOrganization(orgID, req.Name, req.Slug, req.Description, req.LogoURL, mergedSettings, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.org.update", orgID, map[string]any{"name": updated.Name, "status": updated.Status})
	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleAdminDeleteOrganization(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	orgID := c.Param("orgId")
	if err := s.services.Org.DeleteOrganization(orgID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.org.delete", orgID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- Organization RBAC Handlers (/api/orgs/:orgId/roles/*, /api/orgs/:orgId/role-bindings/*) ---

func (s *Server) handleOrgListRoles(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	s.handleScopedListRoles(c, domain.RoleScopeOrg, orgItem.ID)
}

func (s *Server) handleOrgCreateRole(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	s.handleScopedCreateRole(c, s.currentOrgActor(c), domain.RoleScopeOrg, orgItem.ID, func(role domain.RBACRole) {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.role.create", "role", role.ID, map[string]any{"code": role.Code, "name": role.Name})
	})
}

func (s *Server) handleOrgUpdateRole(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	s.handleScopedUpdateRole(c, s.currentOrgActor(c), domain.RoleScopeOrg, orgItem.ID, func(role domain.RBACRole) {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.role.update", "role", role.ID, map[string]any{"code": role.Code, "name": role.Name})
	})
}

func (s *Server) handleOrgDeleteRole(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	s.handleScopedDeleteRole(c, s.currentOrgActor(c), domain.RoleScopeOrg, orgItem.ID, func(roleID string) {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.role.delete", "role", roleID, nil)
	})
}

func (s *Server) handleOrgListRoleBindings(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	s.handleScopedListRoleBindings(c, domain.RoleScopeOrg, orgItem.ID)
}

func (s *Server) handleOrgCreateRoleBinding(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		SubjectType domain.RoleSubjectType `json:"subject_type"`
		SubjectID   string                 `json:"subject_id"`
		RoleID      string                 `json:"role_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.SubjectType != domain.RoleSubjectUser && req.SubjectType != domain.RoleSubjectGroup && req.SubjectType != domain.RoleSubjectDepartment {
		c.JSON(http.StatusBadRequest, gin.H{"error": "subject_type must be user, group, or department"})
		return
	}
	binding, err := s.services.RBAC.BindRole(s.currentOrgActor(c), domain.RoleScopeOrg, orgItem.ID, req.SubjectType, req.SubjectID, req.RoleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.role.bind", "role_binding", binding.ID, map[string]any{
		"subject_type": string(req.SubjectType),
		"subject_id":   req.SubjectID,
		"role_id":      req.RoleID,
	})
	c.JSON(http.StatusCreated, gin.H{"binding": binding})
}

func (s *Server) handleOrgDeleteRoleBinding(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	s.handleScopedDeleteRoleBinding(c, s.currentOrgActor(c), domain.RoleScopeOrg, orgItem.ID, func(bindingID string) {
		s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.role.unbind", "role_binding", bindingID, nil)
	})
}
