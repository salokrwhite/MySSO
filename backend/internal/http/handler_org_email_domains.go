package http

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleOrgListEmailDomains(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListOrgEmailDomains(orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":                                    items,
		"allowed_email_domains":                    orgItem.Settings.AllowedEmailDomains,
		"restrict_email_domain_platform_register":  orgItem.Settings.RestrictEmailDomainPlatformRegister,
	})
}

func (s *Server) handleOrgAddEmailDomain(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_email_domain_add:"+orgItem.ID, 20, time.Minute) {
		return
	}
	var req struct {
		Domain string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := s.services.Org.AddOrgEmailDomain(orgItem.ID, req.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.email_domains.add", "email_domain", item.Domain, map[string]any{
		"domain": item.Domain,
		"status": string(item.Status),
	})
	c.JSON(http.StatusCreated, gin.H{"domain": item})
}

func (s *Server) handleOrgVerifyEmailDomain(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_email_domain_verify:"+orgItem.ID, 10, time.Minute) {
		return
	}
	targetDomain := strings.TrimSpace(c.Param("domain"))
	item, updatedOrg, err := s.services.Org.VerifyOrgEmailDomain(orgItem.ID, targetDomain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(user.ID, user.Role, "org.email_domains.verify", orgItem.ID, map[string]any{
		"domain": item.Domain,
	})
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.email_domains.verify", "email_domain", item.Domain, map[string]any{
		"domain":                item.Domain,
		"allowed_email_domains": updatedOrg.Settings.AllowedEmailDomains,
	})
	c.JSON(http.StatusOK, gin.H{
		"domain":       item,
		"organization": updatedOrg,
	})
}

func (s *Server) handleOrgDeleteEmailDomain(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	targetDomain := strings.TrimSpace(c.Param("domain"))
	updatedOrg, err := s.services.Org.DeleteOrgEmailDomain(orgItem.ID, targetDomain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Audit.Record(user.ID, user.Role, "org.email_domains.delete", orgItem.ID, map[string]any{
		"domain": targetDomain,
	})
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.email_domains.delete", "email_domain", targetDomain, map[string]any{
		"domain":                targetDomain,
		"allowed_email_domains": updatedOrg.Settings.AllowedEmailDomains,
	})
	c.JSON(http.StatusOK, gin.H{
		"ok":           true,
		"organization": updatedOrg,
	})
}
