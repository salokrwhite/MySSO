package http

import (
	nethttp "net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/authutil"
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
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
				"error":                "forbidden: missing required platform permission",
				"code":                 "missing_permission",
				"required_permissions": required,
			})
			return
		}
		c.Set("platform_permissions", perms)
		c.Set("platform_actor", s.services.RBAC.BuildPlatformActor(user))
		c.Next()
	}
}

func (s *Server) prepareOrgActor(c *gin.Context) (domain.Organization, domain.OrgMember, rbac.ActorContext, bool) {
	if !s.requireInstalled(c) {
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	orgID := strings.TrimSpace(c.Param("orgId"))
	if orgID == "" {
		c.AbortWithStatusJSON(nethttp.StatusBadRequest, gin.H{"error": "organization id is required"})
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	orgItem, err := s.services.Org.GetOrganization(orgID)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		c.AbortWithStatusJSON(nethttp.StatusNotFound, gin.H{"error": "organization not found or disabled"})
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	user := c.MustGet("user").(domain.User)
	member, err := s.services.Org.GetActiveMember(orgID, user.ID)
	if err != nil {
		c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "not an active member of this organization"})
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	sessionACR := ""
	if sessVal, ok := c.Get("session"); ok {
		if typedSess, valid := sessVal.(domain.Session); valid {
			sessionACR = typedSess.ACR
		}
	}
	if orgItem.Settings.RequireMFA {
		if !authutil.SessionSatisfiesOrgMFA(s.services.Passkey, user, sessionACR) {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
				"error": "organization requires multi-factor authentication (MFA) to be enabled",
				"code":  "org_mfa_required",
			})
			return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
		}
	}
	if ok, reason := authutil.SessionSatisfiesOrgLoginPolicy(orgItem.Settings, sessionACR); !ok {
		c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
			"error": reason,
			"code":  "org_login_method_not_allowed",
		})
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	if lpErr := auth.CheckOrgAccessLoginPolicy(orgItem, user, c.ClientIP(), time.Now().UTC()); lpErr != nil {
		c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
			"error": lpErr.Error(),
			"code":  "org_login_policy_blocked",
		})
		return domain.Organization{}, domain.OrgMember{}, rbac.ActorContext{}, false
	}
	actor := s.services.RBAC.BuildOrgActor(orgItem, user.ID)
	return orgItem, member, actor, true
}

func actorSatisfiesOrgPermissions(actor rbac.ActorContext, required []string) (hasPerm bool, scopeOK bool) {
	if !rbac.HasAnyPermission(actor.Perms, required...) {
		return false, false
	}
	if len(required) == 0 || actor.IsOwnerOrSuper {
		return true, true
	}
	satisfiedWithValidScope := false
	requiresFullScope := false
	for _, reqPerm := range required {
		if !rbac.HasPermission(actor.Perms, reqPerm) {
			continue
		}
		if rbac.RequiresFullOrgDataScope(reqPerm) {
			requiresFullScope = true
			if rbac.EffectiveScopeFor(actor.ScopeMap, reqPerm) == domain.RoleDataScopeAll {
				satisfiedWithValidScope = true
				break
			}
		} else {
			satisfiedWithValidScope = true
			break
		}
	}
	if requiresFullScope && !satisfiedWithValidScope {
		return true, false
	}
	return true, true
}

func setOrgActorContext(c *gin.Context, orgItem domain.Organization, member domain.OrgMember, actor rbac.ActorContext) {
	c.Set("org", orgItem)
	c.Set("org_member", member)
	c.Set("org_permissions", actor.Perms)
	c.Set("org_permission_scopes", actor.ScopeMap)
	c.Set("org_actor", actor)
}

func (s *Server) requireOrgPermission(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		orgItem, member, actor, ok := s.prepareOrgActor(c)
		if !ok {
			return
		}
		hasPerm, scopeOK := actorSatisfiesOrgPermissions(actor, required)
		if !hasPerm {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
				"error":                "forbidden: missing required organization permission",
				"code":                 "missing_permission",
				"required_permissions": required,
			})
			return
		}
		if !scopeOK {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "forbidden: full organization data scope required"})
			return
		}
		setOrgActorContext(c, orgItem, member, actor)
		c.Next()
	}
}

func (s *Server) requireOrgPermissionOrDelegation(resourceType domain.OrgResourceType, resourceIDParam string, minLevel domain.OrgDelegationLevel, required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		orgItem, member, actor, ok := s.prepareOrgActor(c)
		if !ok {
			return
		}
		hasPerm, scopeOK := actorSatisfiesOrgPermissions(actor, required)
		if hasPerm && scopeOK {
			setOrgActorContext(c, orgItem, member, actor)
			c.Next()
			return
		}
		delegated := false
		if resourceIDParam == "" {
			if resourceType == "" {
				delegated = actor.HasAnyDelegatedResource(domain.OrgResourceTypeApp, minLevel) ||
					actor.HasAnyDelegatedResource(domain.OrgResourceTypeGroup, minLevel)
			} else {
				delegated = actor.HasAnyDelegatedResource(resourceType, minLevel)
			}
		} else {
			resourceID := strings.TrimSpace(c.Param(resourceIDParam))
			delegated = actor.HasDelegatedResource(resourceType, resourceID, minLevel)
		}
		if delegated {
			setOrgActorContext(c, orgItem, member, actor)
			c.Next()
			return
		}
		if hasPerm && !scopeOK {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{"error": "forbidden: full organization data scope required"})
			return
		}
		c.AbortWithStatusJSON(nethttp.StatusForbidden, gin.H{
			"error":                "forbidden: missing required organization permission",
			"code":                 "missing_permission",
			"required_permissions": required,
		})
	}
}

func (s *Server) currentPlatformActor(c *gin.Context) rbac.ActorContext {
	if v, ok := c.Get("platform_actor"); ok {
		if actor, valid := v.(rbac.ActorContext); valid {
			return actor
		}
	}
	user := c.MustGet("user").(domain.User)
	return s.services.RBAC.BuildPlatformActor(user)
}

func (s *Server) currentOrgActor(c *gin.Context) rbac.ActorContext {
	if v, ok := c.Get("org_actor"); ok {
		if actor, valid := v.(rbac.ActorContext); valid {
			return actor
		}
	}
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	return s.services.RBAC.BuildOrgActor(orgItem, user.ID)
}
