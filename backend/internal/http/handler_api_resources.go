package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
	adminservice "mysso/backend/internal/service/admin"
)

type upsertAPIResourceRequest struct {
	ID          string   `json:"id"`
	Identifier  string   `json:"identifier"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Scopes      []string `json:"scopes"`
	Enabled     *bool    `json:"enabled"`
}

func (s *Server) handleAdminListAPIResources(c *gin.Context) {
	items, err := s.services.Admin.ListAPIResourcesByOrg("")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleAdminUpsertAPIResource(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	var req upsertAPIResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		id = strings.TrimSpace(req.ID)
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	item, err := s.services.Admin.UpsertAPIResource(actor.UserID, domain.RoleAdmin, adminservice.UpsertAPIResourceInput{
		ID:          id,
		OrgID:       "",
		Identifier:  req.Identifier,
		Name:        req.Name,
		Description: req.Description,
		Scopes:      req.Scopes,
		Enabled:     enabled,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (s *Server) handleAdminDeleteAPIResource(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	id := strings.TrimSpace(c.Param("id"))
	if err := s.services.Admin.DeleteAPIResource(actor.UserID, domain.RoleAdmin, "", id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleOrgListAPIResources(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Admin.ListAPIResourcesByOrg(orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgListAvailableAPIResources(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Admin.ListAvailableAPIResourcesForOrg(orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgUpsertAPIResource(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req upsertAPIResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		id = strings.TrimSpace(req.ID)
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	item, err := s.services.Admin.UpsertAPIResource(user.ID, user.Role, adminservice.UpsertAPIResourceInput{
		ID:          id,
		OrgID:       orgItem.ID,
		Identifier:  req.Identifier,
		Name:        req.Name,
		Description: req.Description,
		Scopes:      req.Scopes,
		Enabled:     enabled,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (s *Server) handleOrgDeleteAPIResource(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	id := strings.TrimSpace(c.Param("id"))
	if err := s.services.Admin.DeleteAPIResource(user.ID, user.Role, orgItem.ID, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
