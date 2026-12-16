package http

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/admin"
)

func (s *Server) handleGatewayVerify(c *gin.Context) {
	s.evaluateGatewayVerify(c, "")
}

func (s *Server) handleOrgGatewayVerify(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	orgID := strings.TrimSpace(c.Param("orgId"))
	if orgID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"allowed": false, "error": "organization id is required"})
		return
	}
	s.evaluateGatewayVerify(c, orgID)
}

func (s *Server) evaluateGatewayVerify(c *gin.Context, orgID string) {
	if !s.requireInstalled(c) {
		return
	}
	if orgID != "" && !s.services.Admin.IsGatewayOrgActive(orgID) {
		c.JSON(http.StatusNotFound, gin.H{"allowed": false, "error": "organization not found or disabled"})
		return
	}
	ok, secretConfigured := s.services.Admin.VerifyGatewaySecretWithStatusForOrg(orgID, c.GetHeader("X-Gateway-Secret"))
	if !secretConfigured {
		c.JSON(http.StatusServiceUnavailable, gin.H{"allowed": false, "error": "gateway shared secret is not configured"})
		return
	}
	if !ok {
		failKey := orgID + ":" + c.ClientIP()
		if allowed, retryAfter := runtimekv.Default().AllowRateLimit("gw_secret_fail", failKey, 20, time.Minute); !allowed {
			secs := int(retryAfter.Seconds())
			if secs < 1 {
				secs = 1
			}
			c.Header("Retry-After", fmt.Sprintf("%d", secs))
			c.JSON(http.StatusTooManyRequests, gin.H{"allowed": false, "error": "too many failed gateway secret attempts"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid gateway secret"})
		return
	}

	proxyMode := s.services.Admin.GetGatewayProxyModeForOrg(orgID)
	reqMethod, reqPath, targetErr := admin.ExtractForwardedTarget(
		proxyMode,
		c.GetHeader("X-Original-Method"),
		c.GetHeader("X-Original-URI"),
		c.GetHeader("X-Forwarded-Method"),
		c.GetHeader("X-Forwarded-Uri"),
		c.Request.Method,
	)
	if targetErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"allowed": false, "error": targetErr.Error()})
		return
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

	validation, err := s.services.OAuth.ValidateAccessTokenForGateway(token, orgID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid bearer token"})
		return
	}
	if orgID != "" && !validation.OrgAuthorized {
		c.JSON(http.StatusForbidden, gin.H{
			"allowed": false,
			"error":   "token does not belong to target organization",
		})
		return
	}
	claims := validation.Claims
	sub := gatewayClaimString(claims["sub"])
	clientID := firstNonEmpty(gatewayClaimString(claims["azp"]), gatewayClaimString(claims["client_id"]))

	evalClaims := make(map[string]any, len(claims)+4)
	for k, v := range claims {
		evalClaims[k] = v
	}
	if orgID != "" {
		liveRoles := validation.OrgRoleCodes
		if liveRoles == nil {
			liveRoles = []string{}
		}
		evalClaims["org_roles"] = liveRoles
		evalClaims["org_id"] = orgID
	}
	tokenUse := "user"
	if rawTU, ok := evalClaims["token_use"].(string); ok && strings.EqualFold(strings.TrimSpace(rawTU), "client_credentials") {
		tokenUse = "client_credentials"
	} else if rawGty, ok := evalClaims["gty"].(string); ok && strings.EqualFold(strings.TrimSpace(rawGty), "client_credentials") {
		tokenUse = "client_credentials"
	}
	appRoleCodes := []string{}
	appPermCodes := []string{}
	if tokenUse != "client_credentials" && clientID != "" && sub != "" && s.services.AppAuthz != nil {
		resolved, rErr := s.services.AppAuthz.ResolveUserAppPermissionsByClientID(clientID, sub)
		if rErr != nil {
			c.JSON(http.StatusForbidden, gin.H{"allowed": false, "error": "app permission evaluation denied"})
			return
		}
		for _, ar := range resolved.Roles {
			appRoleCodes = append(appRoleCodes, ar.Code)
		}
		appPermCodes = resolved.Permissions
	}
	evalClaims["app_roles"] = appRoleCodes
	evalClaims["app_permissions"] = appPermCodes

	decision := s.services.Admin.EvaluateGatewayRequestForOrg(orgID, reqMethod, reqPath, evalClaims)
	if !decision.Allowed {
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
	platformRole := gatewayClaimString(claims["role"])
	resolvedOrgID := firstNonEmpty(orgID, gatewayClaimString(claims["org_id"]))
	scopeStr := gatewayClaimString(claims["scope"])
	orgRoles := validation.OrgRoleCodes
	if orgRoles == nil {
		orgRoles = []string{}
	}

	// Explicitly zero all standard X-MySSO-* response headers first so reverse proxies
	// (Caddy/Traefik forward_auth) always overwrite any spoofed client headers.
	c.Header("X-MySSO-User-Id", "")
	c.Header("X-MySSO-Email", "")
	c.Header("X-MySSO-Role", "")
	c.Header("X-MySSO-Platform-Role", "")
	c.Header("X-MySSO-Org-Roles", "")
	c.Header("X-MySSO-Org-Id", "")
	c.Header("X-MySSO-Client-Id", "")
	c.Header("X-MySSO-Scopes", "")
	c.Header("X-MySSO-Policy-Id", "")
	c.Header("X-MySSO-Token-Use", "")
	c.Header("X-MySSO-App-Roles", "")
	c.Header("X-MySSO-App-Permissions", "")

	if sub != "" {
		c.Header("X-MySSO-User-Id", sub)
	}
	if email != "" {
		c.Header("X-MySSO-Email", email)
	}
	if orgID == "" {
		if platformRole != "" {
			c.Header("X-MySSO-Role", platformRole)
		}
	} else {
		if len(orgRoles) > 0 {
			c.Header("X-MySSO-Org-Roles", strings.Join(orgRoles, ","))
		}
		if platformRole != "" {
			c.Header("X-MySSO-Platform-Role", platformRole)
		}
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
	c.Header("X-MySSO-Token-Use", tokenUse)
	c.Header("X-MySSO-App-Permissions-Truncated", "")
	if len(appRoleCodes) > 0 {
		joinedRoles := strings.Join(appRoleCodes, ",")
		if len(joinedRoles) <= 2048 {
			c.Header("X-MySSO-App-Roles", joinedRoles)
		} else {
			c.Header("X-MySSO-App-Permissions-Truncated", "true")
		}
	}
	if len(appPermCodes) > 0 {
		joinedPerms := strings.Join(appPermCodes, ",")
		if len(joinedPerms) <= 2048 {
			c.Header("X-MySSO-App-Permissions", joinedPerms)
		} else {
			c.Header("X-MySSO-App-Permissions-Truncated", "true")
		}
	}

	resp := gin.H{
		"allowed":         true,
		"matched":         decision.Matched,
		"policy_id":       decision.PolicyID,
		"policy_name":     decision.PolicyName,
		"subject":         sub,
		"email":           email,
		"role":            platformRole,
		"org_id":          resolvedOrgID,
		"client_id":       clientID,
		"token_use":       tokenUse,
		"scopes":          strings.Fields(scopeStr),
		"app_roles":       appRoleCodes,
		"app_permissions": appPermCodes,
	}
	if orgID != "" {
		resp["org_roles"] = orgRoles
	}
	c.JSON(http.StatusOK, resp)
}

func (s *Server) handleOrgListGatewayPolicies(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	c.JSON(http.StatusOK, gin.H{"items": s.services.Admin.ListGatewayPoliciesByOrg(orgItem.ID)})
}

func (s *Server) handleOrgUpsertGatewayPolicy(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	var req struct {
		ID                string   `json:"id"`
		Name              string   `json:"name"`
		Path              string   `json:"path"`
		Method            string   `json:"method"`
		Scopes            []string `json:"scopes"`
		Claims            []string `json:"claims"`
		RequiredAudience       string   `json:"required_audience"`
		AllowedTokenTypes      string   `json:"allowed_token_types"`
		RequiredAppPermissions []string `json:"required_app_permissions"`
		Enabled                bool     `json:"enabled"`
		Description            string   `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if paramID := strings.TrimSpace(c.Param("id")); paramID != "" {
		req.ID = paramID
	}
	policy, err := s.services.Admin.UpsertGatewayPolicyForOrg(orgItem.ID, actor.ID, domain.GatewayPolicy{
		ID:                     req.ID,
		OrgID:                  orgItem.ID,
		Name:                   req.Name,
		Path:                   req.Path,
		Method:                 req.Method,
		Scopes:                 req.Scopes,
		Claims:                 req.Claims,
		RequiredAudience:       req.RequiredAudience,
		AllowedTokenTypes:      req.AllowedTokenTypes,
		RequiredAppPermissions: req.RequiredAppPermissions,
		Enabled:                req.Enabled,
		Description:            req.Description,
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
		ProxyMode    string `json:"proxy_mode"`
		SharedSecret string `json:"shared_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, err := s.services.Admin.UpdateGatewayConfigWithMode(orgItem.ID, actor.ID, req.DefaultDeny, req.ProxyMode, req.SharedSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.gateway.config.update", "gateway_config", orgItem.ID, map[string]any{
		"default_deny":   cfg.DefaultDeny,
		"proxy_mode":     cfg.ProxyMode,
		"secret_updated": strings.TrimSpace(req.SharedSecret) != "",
	})
	c.JSON(http.StatusOK, gin.H{"config": cfg})
}

func (s *Server) handleOrgRotateGatewaySecret(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	actor := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_gateway_secret_rotate:"+orgItem.ID+":"+actor.ID, 10, 10*time.Minute) {
		return
	}
	cfg, generatedSecret, err := s.services.Admin.RotateGatewaySecretForOrg(orgItem.ID, actor.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate gateway shared secret"})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, actor.ID, "org.gateway.config.rotate_secret", "gateway_config", orgItem.ID, map[string]any{
		"rotated": true,
	})
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{
		"config":           cfg,
		"generated_secret": generatedSecret,
	})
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
		ID                string   `json:"id"`
		Name              string   `json:"name"`
		Path              string   `json:"path"`
		Method            string   `json:"method"`
		Scopes            []string `json:"scopes"`
		Claims            []string `json:"claims"`
		RequiredAudience       string   `json:"required_audience"`
		AllowedTokenTypes      string   `json:"allowed_token_types"`
		RequiredAppPermissions []string `json:"required_app_permissions"`
		Enabled                bool     `json:"enabled"`
		Description            string   `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if paramID := strings.TrimSpace(c.Param("id")); paramID != "" {
		req.ID = paramID
	}
	policy, err := s.services.Admin.UpsertGatewayPolicy(admin.ID, domain.GatewayPolicy{
		ID:                     req.ID,
		Name:                   req.Name,
		Path:                   req.Path,
		Method:                 req.Method,
		Scopes:                 req.Scopes,
		Claims:                 req.Claims,
		RequiredAudience:       req.RequiredAudience,
		AllowedTokenTypes:      req.AllowedTokenTypes,
		RequiredAppPermissions: req.RequiredAppPermissions,
		Enabled:                req.Enabled,
		Description:            req.Description,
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
		ProxyMode    string `json:"proxy_mode"`
		SharedSecret string `json:"shared_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, err := s.services.Admin.UpdateGatewayConfigWithMode("", admin.ID, req.DefaultDeny, req.ProxyMode, req.SharedSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": cfg})
}

func (s *Server) handleAdminRotateGatewaySecret(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "admin_gateway_secret_rotate:"+admin.ID, 10, 10*time.Minute) {
		return
	}
	cfg, generatedSecret, err := s.services.Admin.RotateGatewaySecretForOrg("", admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate gateway shared secret"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{
		"config":           cfg,
		"generated_secret": generatedSecret,
	})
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
