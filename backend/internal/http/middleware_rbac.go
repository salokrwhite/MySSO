package http

import (
	nethttp "net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

func (s *Server) requirePlatformPermission(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		user := c.MustGet("user").(domain.User)
		_, perms := s.services.RBAC.ResolvePlatformRolesAndPermissions(user)
		if !rbac.HasAnyPermission(perms, required...) {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "forbidden: missing required platform permission"})
			return
		}
		c.Set("platform_permissions", perms)
		c.Next()
	}
}

func (s *Server) requireOrgPermission(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		orgID := strings.TrimSpace(c.Param("orgId"))
		if orgID == "" {
			c.AbortWithStatusJSON(nethttp.StatusBadRequest, gin.H{"error": "organization id is required"})
			return
		}
		orgItem, err := s.services.Org.GetOrganization(orgID)
		if err != nil || orgItem.Status != domain.OrgStatusActive {
			c.AbortWithStatusJSON(nethttp.StatusNotFound, gin.H{"error": "organization not found or disabled"})
			return
		}
		user := c.MustGet("user").(domain.User)
		member, err := s.services.Org.GetActiveMember(orgID, user.ID)
		if err != nil {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "not an active member of this organization"})
			return
		}
		_, perms := s.services.RBAC.ResolveOrgRolesAndPermissions(orgID, user.ID)
		if !rbac.HasAnyPermission(perms, required...) {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "forbidden: missing required organization permission"})
			return
		}
		c.Set("org", orgItem)
		c.Set("org_member", member)
		c.Set("org_permissions", perms)
		c.Next()
	}
}
