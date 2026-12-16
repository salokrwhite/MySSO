package http

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/appurl"
)

func (s *Server) handleDeveloperScopes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": s.services.Apps.ListDeveloperSelectableScopes()})
}

func (s *Server) handleUploadDeveloperAppIcon(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "app_icon_upload:"+user.ID, 20, 10*time.Minute) {
		return
	}
	scopeID := user.ID
	if orgVal, exists := c.Get("org"); exists {
		if orgItem, ok := orgVal.(domain.Organization); ok && strings.TrimSpace(orgItem.ID) != "" {
			scopeID = orgItem.ID
		}
	}
	prefix := "app-icon-" + appurl.UploadOwnerScopeToken(scopeID) + "__"
	url, err := s.storeUploadedImage(c, "file", "app-icons", prefix)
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

func (s *Server) handlePublicAppByClientID(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	clientID := strings.TrimSpace(c.Param("client_id"))
	if clientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing client_id"})
		return
	}
	app, err := s.services.Apps.GetAppByClientID(clientID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	redirectURI := strings.TrimSpace(c.Query("redirect_uri"))
	autoApprove := false
	if redirectURI != "" {
		autoApprove = s.isAutoApproveClientRedirect(app.ClientID, redirectURI)
	}
	orgLocked := false
	if appOrgID := strings.TrimSpace(app.OrgID); appOrgID != "" {
		orgLocked = true
		if orgItem, orgErr := s.services.Org.GetOrganization(appOrgID); orgErr == nil {
			if !orgItem.Settings.RestrictAppLoginToOrg && app.AccessScope == domain.AppAccessScopeAllUsers {
				orgLocked = false
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"id":                        app.ID,
			"client_id":                 app.ClientID,
			"name":                      app.Name,
			"icon_url":                  app.IconURL,
			"description":               app.Description,
			"post_logout_redirect_uris": app.PostLogoutRedirectURIs,
			"frontchannel_logout_uri":   app.FrontChannelLogoutURI,
			"org_locked":                orgLocked,
			"auto_approve":              autoApprove,
		},
	})
}
