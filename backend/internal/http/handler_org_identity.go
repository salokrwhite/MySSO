package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func parsePageParams(c *gin.Context, defaultSize int) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultSize)))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = defaultSize
	}
	return page, pageSize
}

func (s *Server) handleSwitchIdentity(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	sess, ok := c.Get("session")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing session"})
		return
	}
	typedSess := sess.(domain.Session)
	var req struct {
		OrgID string `json:"org_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	identity, err := s.services.Org.SwitchActiveIdentity(typedSess.Token, user, req.OrgID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"identity":      identity,
		"active_org_id": identity.OrgID,
	})
}

func (s *Server) handleSelfCreateOrganization(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if user.AccountType == domain.AccountTypeManaged {
		c.JSON(http.StatusForbidden, gin.H{"error": "managed accounts cannot self-create organizations"})
		return
	}
	var req struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
		LogoURL     string `json:"logo_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	orgItem, err := s.services.Org.CreateOrganization(user.ID, req.Name, req.Slug, req.Description, req.LogoURL, domain.OrgTypeEnterprise)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(user.ID, user.Role, "org.create", orgItem.ID, map[string]any{"name": orgItem.Name, "slug": orgItem.Slug})
	c.JSON(http.StatusCreated, gin.H{"organization": orgItem})
}

func (s *Server) handleAcceptInvitation(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	token := strings.TrimSpace(c.Param("token"))
	orgItem, err := s.services.Org.AcceptInvitation(token, user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": orgItem})
}

func (s *Server) handleDeclineInvitation(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	token := strings.TrimSpace(c.Param("token"))
	if err := s.services.Org.DeclineInvitation(token, user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
