package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
)

func (s *Server) handleListMySessions(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	currentToken := s.extractSessionToken(c)
	items, err := s.services.Auth.ListMySessions(user.ID, currentToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleRevokeMySession(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	currentToken := s.extractSessionToken(c)
	sessionID := strings.TrimSpace(c.Param("sessionId"))
	revokedCurrent, err := s.services.Auth.RevokeMySession(user.ID, currentToken, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if revokedCurrent {
		s.clearSessionCookie(c)
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true, "revoked_current": revokedCurrent})
}

func (s *Server) handleRevokeMyOtherSessions(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	currentToken := s.extractSessionToken(c)
	if err := s.services.Auth.RevokeMyOtherSessions(user.ID, currentToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func (s *Server) handleAdminListSessions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userID := strings.TrimSpace(c.Query("user_id"))
	orgID := strings.TrimSpace(c.Query("org_id"))
	ipKeyword := strings.TrimSpace(c.Query("ip"))
	currentToken := s.extractSessionToken(c)
	items, total, err := s.services.Auth.ListAdminSessions(page, pageSize, userID, orgID, ipKeyword, currentToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      max(page, 1),
		"page_size": max(pageSize, 20),
	})
}

func (s *Server) handleAdminRevokeSession(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	sessionID := strings.TrimSpace(c.Param("sessionId"))
	isProtected := func(target domain.User) bool {
		return s.services.RBAC.BuildPlatformActor(target).IsOwnerOrSuper
	}
	if err := s.services.Auth.RevokeAdminSession(actor.UserID, actor.IsOwnerOrSuper, sessionID, isProtected); err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(strings.ToLower(err.Error()), "forbidden:") {
			status = http.StatusForbidden
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func (s *Server) handleAdminRevokeUserSessions(c *gin.Context) {
	actor := s.currentPlatformActor(c)
	targetUserID := strings.TrimSpace(c.Param("id"))
	isProtected := func(target domain.User) bool {
		return s.services.RBAC.BuildPlatformActor(target).IsOwnerOrSuper
	}
	if err := s.services.Auth.RevokeAdminUserSessions(actor.UserID, actor.IsOwnerOrSuper, targetUserID, isProtected); err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(strings.ToLower(err.Error()), "forbidden:") {
			status = http.StatusForbidden
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func (s *Server) handleOrgListSessions(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := s.currentOrgActor(c)
	scopeAll, allowedUsers, err := s.services.Org.ResolveActorAllowedUserIDs(actor, orgItem.ID, domain.PermOrgMembersRead)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	ipKeyword := strings.TrimSpace(c.Query("ip"))
	currentToken := s.extractSessionToken(c)
	items, total, err := s.services.Auth.ListOrgSessions(orgItem.ID, allowedUsers, scopeAll, page, pageSize, ipKeyword, currentToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      max(page, 1),
		"page_size": max(pageSize, 20),
	})
}

func (s *Server) handleOrgRevokeSession(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := s.currentOrgActor(c)
	scopeAll, allowedUsers, err := s.services.Org.ResolveActorAllowedUserIDs(actor, orgItem.ID, domain.PermOrgMembersWrite)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	sessionID := strings.TrimSpace(c.Param("sessionId"))
	isProtectedOwner := func(target domain.User) bool {
		return s.services.RBAC.BuildOrgActor(orgItem, target.ID).IsOwnerOrSuper
	}
	action, err := s.services.Auth.RevokeOrgSession(orgItem, actor.UserID, actor.IsOwnerOrSuper, allowedUsers, scopeAll, sessionID, isProtectedOwner)
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(strings.ToLower(err.Error()), "forbidden:") {
			status = http.StatusForbidden
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true, "action": action})
}
