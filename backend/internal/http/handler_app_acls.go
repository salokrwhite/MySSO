package http

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
)

type upsertAppUserACLRequest struct {
	Identifier string `json:"identifier"`
	UserID     string `json:"user_id"`
	Effect     string `json:"effect"`
	Reason     string `json:"reason"`
	ExpiresAt  string `json:"expires_at"`
}

func parseOptionalACLTime(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return nil, err
	}
	utc := parsed.UTC()
	return &utc, nil
}

func (s *Server) handleOrgListAppUserACLs(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	appID := strings.TrimSpace(c.Param("appId"))
	items, err := s.services.Org.ListOrgAppUserACLs(orgItem.ID, appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgUpsertAppUserACL(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	appID := strings.TrimSpace(c.Param("appId"))
	var req upsertAppUserACLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(req.UserID)
	}
	expiresAt, err := parseOptionalACLTime(req.ExpiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expires_at format; expected RFC3339"})
		return
	}
	item, err := s.services.Org.UpsertOrgAppUserACL(orgItem.ID, appID, user.ID, identifier, domain.AppUserACLEffect(strings.ToLower(strings.TrimSpace(req.Effect))), req.Reason, expiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (s *Server) handleOrgDeleteAppUserACL(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	appID := strings.TrimSpace(c.Param("appId"))
	targetUserID := strings.TrimSpace(c.Param("userId"))
	if err := s.services.Org.DeleteOrgAppUserACL(orgItem.ID, appID, user.ID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleAdminListAppUserACLs(c *gin.Context) {
	appID := strings.TrimSpace(c.Param("id"))
	items, err := s.services.Admin.ListAppUserACLs(appID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleAdminUpsertAppUserACL(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	appID := strings.TrimSpace(c.Param("id"))
	var req upsertAppUserACLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(req.UserID)
	}
	expiresAt, err := parseOptionalACLTime(req.ExpiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expires_at format; expected RFC3339"})
		return
	}
	item, err := s.services.Admin.UpsertAppUserACL(actor.UserID, appID, identifier, domain.AppUserACLEffect(strings.ToLower(strings.TrimSpace(req.Effect))), req.Reason, expiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (s *Server) handleAdminDeleteAppUserACL(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	appID := strings.TrimSpace(c.Param("id"))
	targetUserID := strings.TrimSpace(c.Param("userId"))
	if err := s.services.Admin.DeleteAppUserACL(actor.UserID, appID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
