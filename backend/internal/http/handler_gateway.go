package http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleGatewayVerify(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if !s.services.Admin.VerifyGatewaySecret(c.GetHeader("X-Gateway-Secret")) {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid gateway secret"})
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

	claims, err := s.services.OAuth.ValidateAccessTokenClaims(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"allowed": false, "error": "invalid bearer token"})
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

	decision := s.services.Admin.EvaluateGatewayRequest(reqMethod, reqPath, claims)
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

	sub := gatewayClaimString(claims["sub"])
	email := gatewayClaimString(claims["email"])
	role := gatewayClaimString(claims["role"])
	orgID := gatewayClaimString(claims["org_id"])
	clientID := firstNonEmpty(gatewayClaimString(claims["azp"]), gatewayClaimString(claims["client_id"]))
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
	if orgID != "" {
		c.Header("X-MySSO-Org-Id", orgID)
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
		"org_id":      orgID,
		"client_id":   clientID,
		"scopes":      strings.Fields(scopeStr),
	})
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
