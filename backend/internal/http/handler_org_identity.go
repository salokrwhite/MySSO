package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/auth"
)

func parsePageParams(c *gin.Context, defaultSize int) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultSize)))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = defaultSize
	}
	if pageSize > 100 {
		pageSize = 100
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
	if trimmedOrgID := strings.TrimSpace(req.OrgID); trimmedOrgID != "" {
		if orgItem, oErr := s.services.Org.GetOrganization(trimmedOrgID); oErr == nil && orgItem.Status == domain.OrgStatusActive {
			if lpErr := auth.CheckOrgAccessLoginPolicy(orgItem, user, c.ClientIP(), time.Now().UTC()); lpErr != nil {
				c.JSON(http.StatusForbidden, gin.H{"error": lpErr.Error(), "code": "org_login_policy_blocked"})
				return
			}
		}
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
	if !s.services.Org.CanUserCreateOrganization(user) {
		c.JSON(http.StatusForbidden, gin.H{"error": "organization creation permission required"})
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

func (s *Server) handleAcceptInvitationByID(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	invitationID := strings.TrimSpace(c.Param("id"))
	orgItem, err := s.services.Org.AcceptInvitationByID(invitationID, user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": orgItem})
}

func (s *Server) handleDeclineInvitationByID(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	invitationID := strings.TrimSpace(c.Param("id"))
	if err := s.services.Org.DeclineInvitationByID(invitationID, user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleSubmitOrgCreationApplication(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	var req struct {
		OrgName      string                         `json:"org_name"`
		EntityType   string                         `json:"entity_type"`
		ContactName  string                         `json:"contact_name"`
		ContactInfo  string                         `json:"contact_info"`
		Purpose      string                         `json:"purpose"`
		MaterialNote string                         `json:"material_note"`
		Attachments  []domain.OrgCreationAttachment `json:"attachments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	validatedAttachments, err := validateUserOrgAttachments(user.ID, req.Attachments)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	app, err := s.services.Org.SubmitOrgCreationApplication(
		user,
		req.OrgName,
		req.EntityType,
		req.ContactName,
		req.ContactInfo,
		req.Purpose,
		req.MaterialNote,
		validatedAttachments,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cleanupUnreferencedUserOrgAttachments(user.ID, app.Attachments)
	s.services.Audit.Record(user.ID, user.Role, "org.creation_application.submit", user.ID, map[string]any{
		"org_name":         app.OrgName,
		"entity_type":      app.EntityType,
		"attachment_count": len(app.Attachments),
	})
	c.JSON(http.StatusOK, gin.H{"application": app})
}

func (s *Server) handleAdminListOrgCreationApplications(c *gin.Context) {
	statusFilter := strings.TrimSpace(c.Query("status"))
	page, pageSize := parsePageParams(c, 50)
	users, err := s.services.Org.ListOrgCreationApplications(statusFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	allItems := make([]gin.H, 0, len(users))
	for _, u := range users {
		if u.OrgCreationApplication == nil {
			continue
		}
		allItems = append(allItems, gin.H{
			"user_id":        u.ID,
			"email":          u.Email,
			"display_name":   u.DisplayName,
			"can_create_org": u.CanCreateOrg,
			"application":    u.OrgCreationApplication,
		})
	}
	total := len(allItems)
	start := (page - 1) * pageSize
	items := []gin.H{}
	if start < total {
		end := start + pageSize
		if end > total {
			end = total
		}
		items = allItems[start:end]
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleAdminReviewOrgCreationApplication(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	targetUserID := strings.TrimSpace(c.Param("userId"))
	var req struct {
		Decision string `json:"decision"`
		Comment  string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := s.services.Org.ReviewOrgCreationApplication(admin.ID, targetUserID, req.Decision, req.Comment)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(admin.ID, admin.Role, "admin.org_creation_application.review", targetUserID, map[string]any{
		"decision":       req.Decision,
		"comment":        req.Comment,
		"can_create_org": updated.CanCreateOrg,
	})
	orgName := ""
	reviewComment := strings.TrimSpace(req.Comment)
	if updated.OrgCreationApplication != nil {
		orgName = updated.OrgCreationApplication.OrgName
		if strings.TrimSpace(updated.OrgCreationApplication.ReviewComment) != "" {
			reviewComment = strings.TrimSpace(updated.OrgCreationApplication.ReviewComment)
		}
	}
	notifType := ""
	switch strings.ToLower(strings.TrimSpace(req.Decision)) {
	case "approve", "approved":
		notifType = "org_creation_approved"
	case "reject", "rejected":
		notifType = "org_creation_rejected"
	}
	if notifType != "" {
		s.emitUserNotification(targetUserID, "system", notifType, "", orgName, "", reviewComment, "")
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":        updated.ID,
		"can_create_org": updated.CanCreateOrg,
		"application":    updated.OrgCreationApplication,
	})
}

func (s *Server) handleAdminDeleteOrgCreationApplication(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	targetUserID := strings.TrimSpace(c.Param("userId"))
	attachments, err := s.services.Org.DeleteOrgCreationApplication(targetUserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	removedFiles := removeOrgAttachments(attachments)
	s.services.Audit.Record(admin.ID, admin.Role, "admin.org_creation_application.delete", targetUserID, map[string]any{
		"removed_attachments": removedFiles,
	})
	c.JSON(http.StatusOK, gin.H{"deleted": true, "removed_attachments": removedFiles})
}
