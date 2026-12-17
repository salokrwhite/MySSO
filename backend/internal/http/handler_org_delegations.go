package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

type upsertResourceDelegateRequest struct {
	UserID          string                    `json:"user_id"`
	PermissionLevel domain.OrgDelegationLevel `json:"permission_level"`
	Level           domain.OrgDelegationLevel `json:"level"`
}

func (s *Server) handleOrgListResourceDelegates(c *gin.Context, resourceType domain.OrgResourceType, paramKey string) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListResourceDelegates(orgItem.ID, resourceType, c.Param(paramKey))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgUpsertResourceDelegate(c *gin.Context, resourceType domain.OrgResourceType, paramKey, auditTargetType, auditAction string) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	resourceID := c.Param(paramKey)
	var req upsertResourceDelegateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level := req.PermissionLevel
	if level == "" {
		level = req.Level
	}
	item, err := s.services.Org.UpsertResourceDelegate(orgItem.ID, actor.ID, resourceType, resourceID, req.UserID, level)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, auditAction, auditTargetType, resourceID, map[string]any{
		"target_user_id":   item.UserID,
		"permission_level": item.PermissionLevel,
	})
	c.JSON(http.StatusOK, gin.H{"delegation": item})
}

func (s *Server) handleOrgDeleteResourceDelegate(c *gin.Context, resourceType domain.OrgResourceType, paramKey, auditTargetType, auditAction string) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	resourceID := c.Param(paramKey)
	targetUserID := c.Param("userId")
	if err := s.services.Org.DeleteResourceDelegate(orgItem.ID, resourceType, resourceID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, auditAction, auditTargetType, resourceID, map[string]any{
		"target_user_id": targetUserID,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListAppDelegates(c *gin.Context) {
	s.handleOrgListResourceDelegates(c, domain.OrgResourceTypeApp, "appId")
}

func (s *Server) handleOrgUpsertAppDelegate(c *gin.Context) {
	s.handleOrgUpsertResourceDelegate(c, domain.OrgResourceTypeApp, "appId", "app", "org.app.delegate.upsert")
}

func (s *Server) handleOrgDeleteAppDelegate(c *gin.Context) {
	s.handleOrgDeleteResourceDelegate(c, domain.OrgResourceTypeApp, "appId", "app", "org.app.delegate.delete")
}

func (s *Server) handleOrgListGroupDelegates(c *gin.Context) {
	s.handleOrgListResourceDelegates(c, domain.OrgResourceTypeGroup, "groupId")
}

func (s *Server) handleOrgUpsertGroupDelegate(c *gin.Context) {
	s.handleOrgUpsertResourceDelegate(c, domain.OrgResourceTypeGroup, "groupId", "group", "org.group.delegate.upsert")
}

func (s *Server) handleOrgDeleteGroupDelegate(c *gin.Context) {
	s.handleOrgDeleteResourceDelegate(c, domain.OrgResourceTypeGroup, "groupId", "group", "org.group.delegate.delete")
}
