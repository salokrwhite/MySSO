package http

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleGatewayVerify(c *gin.Context) {
	s.evaluateGatewayVerify(c, "")
}

func (s *Server) handleOrgGatewayVerify(c *gin.Context) {
	orgID := strings.TrimSpace(c.Param("orgId"))
	if orgID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"allowed": false, "error": "organization id is required"})
		return
	}
	orgItem, err := s.services.Org.GetOrganization(orgID)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		c.JSON(http.StatusNotFound, gin.H{"allowed": false, "error": "organization not found or disabled"})
		return
	}
	s.evaluateGatewayVerify(c, orgItem.ID)
}

func (s *Server) evaluateGatewayVerify(c *gin.Context, orgID string) {
	if !s.requireInstalled(c) {
		return
	}
	ok, secretAuthenticated := s.services.Admin.VerifyGatewaySecretWithStatusForOrg(orgID, c.GetHeader("X-Gateway-Secret"))
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid gateway secret"})
		return
	}
	if !secretAuthenticated {
		if !s.allowRateLimited(c, "gateway_verify:"+orgID+":"+c.ClientIP(), 120, time.Minute) {
			return
		}
	}

	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "missing bearer token"})
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "missing bearer token"})
		return
	}

	claims, err := s.services.OAuth.ValidateAccessTokenClaims(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid bearer token"})
		return
	}

	sub := gatewayClaimString(claims["sub"])
	clientID := firstNonEmpty(gatewayClaimString(claims["azp"]), gatewayClaimString(claims["client_id"]))

	if orgID != "" && !s.services.Admin.IsTokenAuthorizedForOrg(orgID, sub, clientID, claims) {
		c.JSON(http.StatusForbidden, gin.H{
			"allowed": false,
			"error":   "token does not belong to target organization",
		})
		return
	}

	reqMethod := firstNonEmpty(
		c.GetHeader("X-Original-Method"),
		c.GetHeader("X-Forwarded-Method"),
		c.Query("method"),
		c.Request.Method,
	)
	reqPath := firstNonEmpty(
		c.GetHeader("X-Original-URI"),
		c.GetHeader("X-Forwarded-Uri"),
		c.Query("path"),
		"/",
	)

	decision := s.services.Admin.EvaluateGatewayRequestForOrg(orgID, reqMethod, reqPath, claims)
	if !decision.Allowed {
		if !secretAuthenticated {
			c.JSON(http.StatusForbidden, gin.H{
				"allowed": false,
				"error":   "access denied by gateway policy",
			})
			return
		}
		c.JSON(http.StatusForbidden, gin.H{
			"allowed":     false,
			"matched":     decision.Matched,
			"policy_id":   decision.PolicyID,
			"policy_name": decision.PolicyName,
			"error":       decision.Reason,
		})
		return
	}

	email := gatewayClaimString(claims["email"])
	role := gatewayClaimString(claims["role"])
	resolvedOrgID := firstNonEmpty(orgID, gatewayClaimString(claims["org_id"]))
	scopeStr := gatewayClaimString(claims["scope"])

	if sub != "" {
		c.Header("X-MySSO-User-Id", sub)
	}
	if email != "" {
		c.Header("X-MySSO-Email", email)
	}
	if role != "" {
		c.Header("X-MySSO-Role", role)
	}
	if resolvedOrgID != "" {
		c.Header("X-MySSO-Org-Id", resolvedOrgID)
	}
	if clientID != "" {
		c.Header("X-MySSO-Client-Id", clientID)
	}
	if scopeStr != "" {
		c.Header("X-MySSO-Scopes", scopeStr)
	}
	if decision.PolicyID != "" {
		c.Header("X-MySSO-Policy-Id", decision.PolicyID)
	}

	c.JSON(http.StatusOK, gin.H{
		"allowed":     true,
		"matched":     decision.Matched,
		"policy_id":   decision.PolicyID,
		"policy_name": decision.PolicyName,
		"subject":     sub,
		"email":       email,
		"role":        role,
		"org_id":      resolvedOrgID,
		"client_id":   clientID,
		"scopes":      strings.Fields(scopeStr),
	})
}

func (s *Server) handleOrgListGatewayPolicies(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	c.JSON(http.StatusOK, gin.H{"items": s.services.Admin.ListGatewayPoliciesByOrg(orgItem.ID)})
}

func (s *Server) handleOrgUpsertGatewayPolicy(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	var req struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Path        string   `json:"path"`
		Method      string   `json:"method"`
		Scopes      []string `json:"scopes"`
		Claims      []string `json:"claims"`
		Enabled     bool     `json:"enabled"`
		Description string   `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if paramID := strings.TrimSpace(c.Param("id")); paramID != "" {
		req.ID = paramID
	}
	policy, err := s.services.Admin.UpsertGatewayPolicyForOrg(orgItem.ID, actor.ID, domain.GatewayPolicy{
		ID:          req.ID,
		OrgID:       orgItem.ID,
		Name:        req.Name,
		Path:        req.Path,
		Method:      req.Method,
		Scopes:      req.Scopes,
		Claims:      req.Claims,
		Enabled:     req.Enabled,
		Description: req.Description,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.gateway.policy.upsert", "gateway_policy", policy.ID, map[string]any{
		"name":    policy.Name,
		"method":  policy.Method,
		"path":    policy.Path,
		"enabled": policy.Enabled,
	})
	c.JSON(http.StatusOK, gin.H{"policy": policy})
}

func (s *Server) handleOrgDeleteGatewayPolicy(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	policyID := c.Param("id")
	if err := s.services.Admin.DeleteGatewayPolicyForOrg(orgItem.ID, actor.ID, policyID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.gateway.policy.delete", "gateway_policy", policyID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgGetGatewayConfig(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	c.JSON(http.StatusOK, gin.H{"config": s.services.Admin.GetGatewayConfigForOrg(orgItem.ID)})
}

func (s *Server) handleOrgUpdateGatewayConfig(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	var req struct {
		DefaultDeny  bool   `json:"default_deny"`
		SharedSecret string `json:"shared_secret"`
		ClearSecret  bool   `json:"clear_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, err := s.services.Admin.UpdateGatewayConfigForOrg(orgItem.ID, actor.ID, req.DefaultDeny, req.SharedSecret, req.ClearSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.gateway.config.update", "gateway_config", orgItem.ID, map[string]any{
		"default_deny":   cfg.DefaultDeny,
		"secret_updated": strings.TrimSpace(req.SharedSecret) != "" || req.ClearSecret,
	})
	c.JSON(http.StatusOK, gin.H{"config": cfg})
}

func (s *Server) handleOrgSimulateGatewayPolicy(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	var req struct {
		Method string         `json:"method"`
		Path   string         `json:"path"`
		Scopes []string       `json:"scopes"`
		Claims map[string]any `json:"claims"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claims := map[string]any{}
	for k, v := range req.Claims {
		claims[k] = v
	}
	if len(req.Scopes) > 0 {
		claims["scope"] = strings.Join(req.Scopes, " ")
	}
	decision := s.services.Admin.EvaluateGatewayRequestForOrg(orgItem.ID, req.Method, req.Path, claims)
	c.JSON(http.StatusOK, gin.H{"decision": decision})
}

func (s *Server) handleAdminUpsertGatewayPolicy(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Path        string   `json:"path"`
		Method      string   `json:"method"`
		Scopes      []string `json:"scopes"`
		Claims      []string `json:"claims"`
		Enabled     bool     `json:"enabled"`
		Description string   `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if paramID := strings.TrimSpace(c.Param("id")); paramID != "" {
		req.ID = paramID
	}
	policy, err := s.services.Admin.UpsertGatewayPolicy(admin.ID, domain.GatewayPolicy{
		ID:          req.ID,
		Name:        req.Name,
		Path:        req.Path,
		Method:      req.Method,
		Scopes:      req.Scopes,
		Claims:      req.Claims,
		Enabled:     req.Enabled,
		Description: req.Description,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"policy": policy})
}

func (s *Server) handleAdminDeleteGatewayPolicy(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	if err := s.services.Admin.DeleteGatewayPolicy(admin.ID, c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleAdminGetGatewayConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"config": s.services.Admin.GetGatewayConfig()})
}

func (s *Server) handleAdminUpdateGatewayConfig(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req struct {
		DefaultDeny  bool   `json:"default_deny"`
		SharedSecret string `json:"shared_secret"`
		ClearSecret  bool   `json:"clear_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, err := s.services.Admin.UpdateGatewayConfig(admin.ID, req.DefaultDeny, req.SharedSecret, req.ClearSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": cfg})
}

func (s *Server) handleAdminSimulateGatewayPolicy(c *gin.Context) {
	var req struct {
		Method string         `json:"method"`
		Path   string         `json:"path"`
		Scopes []string       `json:"scopes"`
		Claims map[string]any `json:"claims"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claims := map[string]any{}
	for k, v := range req.Claims {
		claims[k] = v
	}
	if len(req.Scopes) > 0 {
		claims["scope"] = strings.Join(req.Scopes, " ")
	}
	decision := s.services.Admin.EvaluateGatewayRequest(req.Method, req.Path, claims)
	c.JSON(http.StatusOK, gin.H{"decision": decision})
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func gatewayClaimString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}
