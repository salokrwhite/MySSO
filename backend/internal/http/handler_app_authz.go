package http

import (
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/appauthz"
)

// Downstream consumer API: GET /api/app/permissions (User Bearer Access Token)
func (s *Server) handleAppUserPermissions(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
		return
	}
	validation, err := s.services.OAuth.ValidateAccessTokenForGateway(token, "")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token"})
		return
	}
	claims := validation.Claims
	if strings.EqualFold(gatewayClaimString(claims["token_use"]), "client_credentials") ||
		strings.EqualFold(gatewayClaimString(claims["gty"]), "client_credentials") {
		c.JSON(http.StatusForbidden, gin.H{"error": "client_credentials tokens cannot query /api/app/permissions; use /api/app/users/:userId/permissions"})
		return
	}
	clientID := firstNonEmpty(gatewayClaimString(claims["azp"]), gatewayClaimString(claims["client_id"]))
	sub := gatewayClaimString(claims["sub"])
	if clientID == "" || sub == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		return
	}
	result, err := s.services.AppAuthz.ResolveUserAppPermissionsByClientID(clientID, sub)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// Downstream consumer API: GET /api/app/users/:userId/permissions (M2M Bearer Token or Basic Client Secret)
func (s *Server) handleAppM2MUserPermissions(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	targetUserID := strings.TrimSpace(c.Param("userId"))
	if targetUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	var resolvedClientID string
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	switch {
	case strings.HasPrefix(authHeader, "Bearer "):
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		clientID, err := s.services.OAuth.ValidateSelfAppM2MToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		resolvedClientID = clientID
	case strings.HasPrefix(authHeader, "Basic "):
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(authHeader, "Basic ")))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid basic authorization header"})
			return
		}
		parts := strings.SplitN(string(raw), ":", 2)
		if len(parts) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid basic credentials"})
			return
		}
		app, err := s.services.OAuth.AuthenticateConfidentialClientWithIP(parts[0], parts[1], c.ClientIP())
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid client credentials"})
			return
		}
		resolvedClientID = app.ClientID
	default:
		clientID := strings.TrimSpace(c.GetHeader("X-Client-Id"))
		clientSecret := strings.TrimSpace(c.GetHeader("X-Client-Secret"))
		if clientID == "" || clientSecret == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing client authentication"})
			return
		}
		app, err := s.services.OAuth.AuthenticateConfidentialClientWithIP(clientID, clientSecret, c.ClientIP())
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid client credentials"})
			return
		}
		resolvedClientID = app.ClientID
	}

	if resolvedClientID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unable to resolve client_id"})
		return
	}
	result, err := s.services.AppAuthz.ResolveUserAppPermissionsByClientID(resolvedClientID, targetUserID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// --- Shared helpers for Org & Admin management endpoints ---

func (s *Server) listAppPermissionSubjectsForScope(c *gin.Context, orgID, appID string) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	res, err := s.services.AppAuthz.ListSubjectsForApp(orgID, appID, keyword)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) listAppResourcesForScope(c *gin.Context, orgID, appID string) {
	items, tree, err := s.services.AppAuthz.ListResources(orgID, appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "tree": tree})
}

func (s *Server) upsertAppResourceForScope(c *gin.Context, orgID, appID, resourceID string) {
	var req appauthz.UpsertResourceInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(resourceID) != "" {
		req.ID = strings.TrimSpace(resourceID)
	}
	item, err := s.services.AppAuthz.UpsertResource(orgID, appID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.resource.upsert", "app", appID, map[string]any{
			"resource_id": item.ID,
			"code":        item.Code,
			"type":        item.Type,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.resource.upsert", appID, map[string]any{
			"resource_id": item.ID,
			"code":        item.Code,
			"type":        item.Type,
		})
	}
	c.JSON(http.StatusOK, gin.H{"resource": item})
}

func (s *Server) deleteAppResourceForScope(c *gin.Context, orgID, appID, resourceID string) {
	if err := s.services.AppAuthz.DeleteResource(orgID, appID, resourceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.resource.delete", "app", appID, map[string]any{
			"resource_id": resourceID,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.resource.delete", appID, map[string]any{
			"resource_id": resourceID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) listAppRolesForScope(c *gin.Context, orgID, appID string) {
	items, err := s.services.AppAuthz.ListRoles(orgID, appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) upsertAppRoleForScope(c *gin.Context, orgID, appID, roleID string) {
	var req appauthz.UpsertRoleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(roleID) != "" {
		req.ID = strings.TrimSpace(roleID)
	}
	item, err := s.services.AppAuthz.UpsertRole(orgID, appID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.role.upsert", "app", appID, map[string]any{
			"role_id": item.ID,
			"code":    item.Code,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.role.upsert", appID, map[string]any{
			"role_id": item.ID,
			"code":    item.Code,
		})
	}
	c.JSON(http.StatusOK, gin.H{"role": item})
}

func (s *Server) replaceAppRoleResourcesForScope(c *gin.Context, orgID, appID, roleID string) {
	var req struct {
		ResourceIDs []string `json:"resource_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ids, err := s.services.AppAuthz.ReplaceRoleResources(orgID, appID, roleID, req.ResourceIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.role.resources.update", "app", appID, map[string]any{
			"role_id": roleID,
			"count":   len(ids),
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.role.resources.update", appID, map[string]any{
			"role_id": roleID,
			"count":   len(ids),
		})
	}
	c.JSON(http.StatusOK, gin.H{"resource_ids": ids})
}

func (s *Server) deleteAppRoleForScope(c *gin.Context, orgID, appID, roleID string) {
	if err := s.services.AppAuthz.DeleteRole(orgID, appID, roleID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.role.delete", "app", appID, map[string]any{
			"role_id": roleID,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.role.delete", appID, map[string]any{
			"role_id": roleID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) listAppRoleBindingsForScope(c *gin.Context, orgID, appID string) {
	items, err := s.services.AppAuthz.ListRoleBindings(orgID, appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) createAppRoleBindingForScope(c *gin.Context, orgID, appID string) {
	var req appauthz.CreateBindingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	item, err := s.services.AppAuthz.CreateRoleBinding(orgID, appID, actor.ID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.role_binding.create", "app", appID, map[string]any{
			"role_id":      item.RoleID,
			"subject_type": item.SubjectType,
			"subject_id":   item.SubjectID,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.role_binding.create", appID, map[string]any{
			"role_id":      item.RoleID,
			"subject_type": item.SubjectType,
			"subject_id":   item.SubjectID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"binding": item})
}

func (s *Server) deleteAppRoleBindingForScope(c *gin.Context, orgID, appID, bindingID string) {
	if err := s.services.AppAuthz.DeleteRoleBinding(orgID, appID, bindingID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actor := c.MustGet("user").(domain.User)
	if orgID != "" {
		s.services.Org.RecordOrgAuditLog(orgID, actor.ID, "org.app.role_binding.delete", "app", appID, map[string]any{
			"binding_id": bindingID,
		})
	} else {
		s.services.Audit.Record(actor.ID, domain.RoleAdmin, "admin.app.role_binding.delete", appID, map[string]any{
			"binding_id": bindingID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) previewUserAppPermissionsForScope(c *gin.Context, orgID, appID, userID string) {
	result, err := s.services.AppAuthz.ResolveUserAppPermissionsForScope(orgID, appID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// --- Org HTTP Handlers ---
func (s *Server) handleOrgListAppResources(c *gin.Context) {
	s.listAppResourcesForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"))
}
func (s *Server) handleOrgUpsertAppResource(c *gin.Context) {
	s.upsertAppResourceForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("resourceId"))
}
func (s *Server) handleOrgDeleteAppResource(c *gin.Context) {
	s.deleteAppResourceForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("resourceId"))
}
func (s *Server) handleOrgListAppRoles(c *gin.Context) {
	s.listAppRolesForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"))
}
func (s *Server) handleOrgUpsertAppRole(c *gin.Context) {
	s.upsertAppRoleForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("roleId"))
}
func (s *Server) handleOrgReplaceAppRoleResources(c *gin.Context) {
	s.replaceAppRoleResourcesForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("roleId"))
}
func (s *Server) handleOrgDeleteAppRole(c *gin.Context) {
	s.deleteAppRoleForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("roleId"))
}
func (s *Server) handleOrgListAppRoleBindings(c *gin.Context) {
	s.listAppRoleBindingsForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"))
}
func (s *Server) handleOrgCreateAppRoleBinding(c *gin.Context) {
	s.createAppRoleBindingForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"))
}
func (s *Server) handleOrgDeleteAppRoleBinding(c *gin.Context) {
	s.deleteAppRoleBindingForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("bindingId"))
}
func (s *Server) handleOrgPreviewUserAppPermissions(c *gin.Context) {
	s.previewUserAppPermissionsForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"), c.Param("userId"))
}
func (s *Server) handleOrgListAppPermissionSubjects(c *gin.Context) {
	s.listAppPermissionSubjectsForScope(c, c.MustGet("org").(domain.Organization).ID, c.Param("appId"))
}

// --- Platform Admin HTTP Handlers ---
func (s *Server) handleAdminListAppResources(c *gin.Context) {
	s.listAppResourcesForScope(c, "", c.Param("id"))
}
func (s *Server) handleAdminUpsertAppResource(c *gin.Context) {
	s.upsertAppResourceForScope(c, "", c.Param("id"), c.Param("resourceId"))
}
func (s *Server) handleAdminDeleteAppResource(c *gin.Context) {
	s.deleteAppResourceForScope(c, "", c.Param("id"), c.Param("resourceId"))
}
func (s *Server) handleAdminListAppRoles(c *gin.Context) {
	s.listAppRolesForScope(c, "", c.Param("id"))
}
func (s *Server) handleAdminUpsertAppRole(c *gin.Context) {
	s.upsertAppRoleForScope(c, "", c.Param("id"), c.Param("roleId"))
}
func (s *Server) handleAdminReplaceAppRoleResources(c *gin.Context) {
	s.replaceAppRoleResourcesForScope(c, "", c.Param("id"), c.Param("roleId"))
}
func (s *Server) handleAdminDeleteAppRole(c *gin.Context) {
	s.deleteAppRoleForScope(c, "", c.Param("id"), c.Param("roleId"))
}
func (s *Server) handleAdminListAppRoleBindings(c *gin.Context) {
	s.listAppRoleBindingsForScope(c, "", c.Param("id"))
}
func (s *Server) handleAdminCreateAppRoleBinding(c *gin.Context) {
	s.createAppRoleBindingForScope(c, "", c.Param("id"))
}
func (s *Server) handleAdminDeleteAppRoleBinding(c *gin.Context) {
	s.deleteAppRoleBindingForScope(c, "", c.Param("id"), c.Param("bindingId"))
}
func (s *Server) handleAdminPreviewUserAppPermissions(c *gin.Context) {
	s.previewUserAppPermissionsForScope(c, "", c.Param("id"), c.Param("userId"))
}
func (s *Server) handleAdminListAppPermissionSubjects(c *gin.Context) {
	s.listAppPermissionSubjectsForScope(c, "", c.Param("id"))
}
