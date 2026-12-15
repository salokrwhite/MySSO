package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

type adminOrgEmailDomainItem struct {
	OrgID                               string                  `json:"org_id"`
	OrgName                             string                  `json:"org_name"`
	OrgSlug                             string                  `json:"org_slug"`
	OrgStatus                           string                  `json:"org_status"`
	AllowedEmailDomains                 []string                `json:"allowed_email_domains"`
	DomainRecords                       []domain.OrgEmailDomain `json:"domain_records"`
	RestrictEmailDomainPlatformRegister bool                    `json:"restrict_email_domain_platform_register"`
	UpdatedAt                           string                  `json:"updated_at"`
}

func (s *Server) handleAdminListOrgEmailDomains(c *gin.Context) {
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	onlyBound := strings.EqualFold(strings.TrimSpace(c.Query("only_bound")), "true") || strings.TrimSpace(c.Query("only_bound")) == "1"
	page, pageSize := parsePageParams(c, 50)

	orgs, _, err := s.services.Org.ListOrganizations(1, 5000, "", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	allDomainMap, err := s.services.Org.ListAllOrgEmailDomainsGrouped()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	allItems := make([]adminOrgEmailDomainItem, 0, len(orgs))
	for _, o := range orgs {
		records := allDomainMap[o.ID]
		if records == nil {
			records = []domain.OrgEmailDomain{}
		}
		domains := make([]string, 0, len(records))
		for _, rec := range records {
			if rec.Status == domain.OrgEmailDomainVerified {
				domains = append(domains, rec.Domain)
			}
		}
		if onlyBound && len(domains) == 0 && len(records) == 0 {
			continue
		}
		if keyword != "" {
			matched := strings.Contains(strings.ToLower(o.Name), keyword) ||
				strings.Contains(strings.ToLower(o.Slug), keyword) ||
				strings.Contains(strings.ToLower(o.ID), keyword)
			if !matched {
				for _, rec := range records {
					if strings.Contains(strings.ToLower(rec.Domain), keyword) {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		allItems = append(allItems, adminOrgEmailDomainItem{
			OrgID:                               o.ID,
			OrgName:                             o.Name,
			OrgSlug:                             o.Slug,
			OrgStatus:                           string(o.Status),
			AllowedEmailDomains:                 domains,
			DomainRecords:                       records,
			RestrictEmailDomainPlatformRegister: o.Settings.RestrictEmailDomainPlatformRegister && len(domains) > 0,
			UpdatedAt:                           o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	total := len(allItems)
	start := (page - 1) * pageSize
	items := []adminOrgEmailDomainItem{}
	if start < total {
		end := start + pageSize
		if end > total {
			end = total
		}
		items = allItems[start:end]
	}

	c.JSON(http.StatusOK, gin.H{
		"items":           items,
		"total":           total,
		"page":            page,
		"page_size":       pageSize,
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

	if _, err := s.services.Org.GetOrganization(orgID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "organization not found"})
		return
	}

	updated, err := s.services.Org.AdminReplaceOrgEmailDomains(
		orgID,
		req.AllowedEmailDomains,
		req.RestrictEmailDomainPlatformRegister,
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

	if _, err := s.services.Org.GetOrganization(orgID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "organization not found"})
		return
	}

	updated, err := s.services.Org.DeleteOrgEmailDomain(orgID, targetDomain)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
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
