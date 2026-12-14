package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

type adminOrgEmailDomainItem struct {
	OrgID                               string   `json:"org_id"`
	OrgName                             string   `json:"org_name"`
	OrgSlug                             string   `json:"org_slug"`
	OrgStatus                           string   `json:"org_status"`
	AllowedEmailDomains                 []string `json:"allowed_email_domains"`
	RestrictEmailDomainPlatformRegister bool     `json:"restrict_email_domain_platform_register"`
	UpdatedAt                           string   `json:"updated_at"`
}

func (s *Server) handleAdminListOrgEmailDomains(c *gin.Context) {
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	onlyBound := strings.EqualFold(strings.TrimSpace(c.Query("only_bound")), "true") || strings.TrimSpace(c.Query("only_bound")) == "1"

	orgs, _, err := s.services.Org.ListOrganizations(1, 5000, "", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]adminOrgEmailDomainItem, 0, len(orgs))
	for _, o := range orgs {
		domains := o.Settings.AllowedEmailDomains
		if domains == nil {
			domains = []string{}
		}
		if onlyBound && len(domains) == 0 {
			continue
		}
		if keyword != "" {
			matched := strings.Contains(strings.ToLower(o.Name), keyword) ||
				strings.Contains(strings.ToLower(o.Slug), keyword) ||
				strings.Contains(strings.ToLower(o.ID), keyword)
			if !matched {
				for _, d := range domains {
					if strings.Contains(strings.ToLower(d), keyword) {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		items = append(items, adminOrgEmailDomainItem{
			OrgID:                               o.ID,
			OrgName:                             o.Name,
			OrgSlug:                             o.Slug,
			OrgStatus:                           string(o.Status),
			AllowedEmailDomains:                 domains,
			RestrictEmailDomainPlatformRegister: o.Settings.RestrictEmailDomainPlatformRegister,
			UpdatedAt:                           o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items":           items,
		"total":           len(items),
		"blocked_domains": s.services.Settings.GetOrgBlockedEmailDomains(),
	})
}

func (s *Server) handleAdminUpdateOrgEmailDomains(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	orgID := strings.TrimSpace(c.Param("orgId"))
	var req struct {
		AllowedEmailDomains                 []string `json:"allowed_email_domains"`
		RestrictEmailDomainPlatformRegister bool     `json:"restrict_email_domain_platform_register"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := s.services.Org.GetOrganization(orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "organization not found"})
		return
	}

	nextSettings := existing.Settings
	nextSettings.AllowedEmailDomains = req.AllowedEmailDomains
	nextSettings.RestrictEmailDomainPlatformRegister = req.RestrictEmailDomainPlatformRegister

	updated, err := s.services.Org.UpdateOrganization(
		existing.ID,
		existing.Name,
		existing.Slug,
		existing.Description,
		existing.LogoURL,
		&nextSettings,
		"",
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	detail := map[string]any{
		"org_name":                                updated.Name,
		"allowed_email_domains":                   updated.Settings.AllowedEmailDomains,
		"restrict_email_domain_platform_register": updated.Settings.RestrictEmailDomainPlatformRegister,
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.org_email_domains.update", updated.ID, detail)
	s.services.Org.RecordOrgAuditLog(updated.ID, actor.ID, "org.email_domains.admin_update", "organization", updated.ID, detail)

	c.JSON(http.StatusOK, gin.H{"organization": updated})
}

func (s *Server) handleAdminUnbindOrgEmailDomain(c *gin.Context) {
	actor := c.MustGet("user").(domain.User)
	orgID := strings.TrimSpace(c.Param("orgId"))
	targetDomain := strings.ToLower(strings.TrimSpace(c.Param("domain")))
	if targetDomain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domain is required"})
		return
	}

	existing, err := s.services.Org.GetOrganization(orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "organization not found"})
		return
	}

	remaining := make([]string, 0, len(existing.Settings.AllowedEmailDomains))
	removed := false
	for _, d := range existing.Settings.AllowedEmailDomains {
		if strings.EqualFold(strings.TrimSpace(d), targetDomain) {
			removed = true
			continue
		}
		remaining = append(remaining, d)
	}
	if !removed {
		c.JSON(http.StatusNotFound, gin.H{"error": "domain not bound to this organization"})
		return
	}

	nextSettings := existing.Settings
	nextSettings.AllowedEmailDomains = remaining
	if len(remaining) == 0 {
		nextSettings.RestrictEmailDomainPlatformRegister = false
	}

	updated, err := s.services.Org.UpdateOrganization(
		existing.ID,
		existing.Name,
		existing.Slug,
		existing.Description,
		existing.LogoURL,
		&nextSettings,
		"",
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	detail := map[string]any{
		"org_name":              updated.Name,
		"unbound_domain":        targetDomain,
		"allowed_email_domains": updated.Settings.AllowedEmailDomains,
	}
	s.services.Audit.Record(actor.ID, actor.Role, "admin.org_email_domains.unbind", updated.ID, detail)
	s.services.Org.RecordOrgAuditLog(updated.ID, actor.ID, "org.email_domains.admin_unbind", "organization", updated.ID, detail)

	c.JSON(http.StatusOK, gin.H{"organization": updated})
}
