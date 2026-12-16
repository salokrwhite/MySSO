package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleOrgListAppDelegates(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListResourceDelegates(orgItem.ID, domain.OrgResourceTypeApp, c.Param("appId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgUpsertAppDelegate(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	appID := c.Param("appId")
	var req struct {
		UserID          string                    `json:"user_id"`
		PermissionLevel domain.OrgDelegationLevel `json:"permission_level"`
		Level           domain.OrgDelegationLevel `json:"level"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level := req.PermissionLevel
	if level == "" {
		level = req.Level
	}
	item, err := s.services.Org.UpsertResourceDelegate(orgItem.ID, actor.ID, domain.OrgResourceTypeApp, appID, req.UserID, level)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.app.delegate.upsert", "app", appID, map[string]any{
		"target_user_id":   item.UserID,
		"permission_level": item.PermissionLevel,
	})
	c.JSON(http.StatusOK, gin.H{"delegation": item})
}

func (s *Server) handleOrgDeleteAppDelegate(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	appID := c.Param("appId")
	targetUserID := c.Param("userId")
	if err := s.services.Org.DeleteResourceDelegate(orgItem.ID, domain.OrgResourceTypeApp, appID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.app.delegate.delete", "app", appID, map[string]any{
		"target_user_id": targetUserID,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListGroupDelegates(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListResourceDelegates(orgItem.ID, domain.OrgResourceTypeGroup, c.Param("groupId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgUpsertGroupDelegate(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	var req struct {
		UserID          string                    `json:"user_id"`
		PermissionLevel domain.OrgDelegationLevel `json:"permission_level"`
		Level           domain.OrgDelegationLevel `json:"level"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level := req.PermissionLevel
	if level == "" {
		level = req.Level
	}
	item, err := s.services.Org.UpsertResourceDelegate(orgItem.ID, actor.ID, domain.OrgResourceTypeGroup, groupID, req.UserID, level)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.group.delegate.upsert", "group", groupID, map[string]any{
		"target_user_id":   item.UserID,
		"permission_level": item.PermissionLevel,
	})
	c.JSON(http.StatusOK, gin.H{"delegation": item})
}

func (s *Server) handleOrgDeleteGroupDelegate(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	groupID := c.Param("groupId")
	targetUserID := c.Param("userId")
	if err := s.services.Org.DeleteResourceDelegate(orgItem.ID, domain.OrgResourceTypeGroup, groupID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.group.delegate.delete", "group", groupID, map[string]any{
		"target_user_id": targetUserID,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
