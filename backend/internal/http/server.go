package http

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/captcha"
	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	installsvc "mysso/backend/internal/install"
	"mysso/backend/internal/service"
	storemysql "mysso/backend/internal/store/mysql"
)

const configuredDBStartupWait = 60 * time.Second

type Server struct {
	engine            *gin.Engine
	cfg               config.Config
	services          *service.Services
	installer         *installsvc.Service
	cleanupWorkerOnce sync.Once
	rateLimiter       *inMemoryRateLimiter
	deviceReplayCache *replayCache
	captchaService    *captcha.Service
}

const sessionCookieName = "mysso_session"

func NewServer(cfg config.Config) (*Server, error) {
	var db *sql.DB
	if cfg.DB.IsConfigured() {
		openedDB, err := openConfiguredDBWithRetry(cfg.DB, configuredDBStartupWait)
		if err != nil {
			return nil, err
		}
		db = openedDB
	}

	installer := installsvc.NewService(cfg)
	status := installer.Status()
	if err := cfg.ValidateInstallSecurity(status.Installed); err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, err
	}
	var services *service.Services
	if status.Installed {
		if err := cfg.ValidateInstalledSecrets(); err != nil {
			if db != nil {
				_ = db.Close()
			}
			return nil, err
		}
		if db == nil {
			var err error
			db, err = storemysql.Open(cfg.DB)
			if err != nil {
				return nil, fmt.Errorf("open database: %w", err)
			}
		}
		if err := installsvc.ApplyRuntimeSettings(db, &cfg); err != nil {
			_ = db.Close()
			return nil, err
		}
		var err error
		services, err = service.NewServices(cfg, storemysql.NewStore(db))
		if err != nil {
			_ = db.Close()
			return nil, err
		}
		installer = installsvc.NewService(cfg)
	} else if db != nil {
		_ = db.Close()
	}
	engine := gin.Default()
	_ = engine.SetTrustedProxies(trustedProxies(cfg.HTTP.TrustedProxies))
	engine.MaxMultipartMemory = maxUploadImageBytes + maxUploadMultipartOverhead
	server := &Server{
		engine:            engine,
		cfg:               cfg,
		services:          services,
		installer:         installer,
		rateLimiter:       newInMemoryRateLimiter(),
		deviceReplayCache: newReplayCache(50000),
		captchaService:    captcha.NewService(cfg.HTTP.DeviceCookieSecret),
	}
	_ = os.MkdirAll("uploads", 0750)
	engine.Use(func(c *gin.Context) {
		applySecurityHeaders(c)
		origin := c.GetHeader("Origin")
		if server.isAllowedOrigin(origin) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Vary", "Origin")
		}
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, X-Client-Type, X-Device-Key-ID, X-Device-Timestamp, X-Device-Nonce, X-Device-Body-SHA256, X-Device-Signature, X-Device-Risk-Score, X-Device-Risk-Level, X-Device-Fingerprint, X-Device-Risk-Signals")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})
	engine.Use(riskHeaderMiddleware())
	server.startCleanupWorker()
	server.registerRoutes()
	return server, nil
}

func openConfiguredDBWithRetry(cfg config.DBConfig, maxWait time.Duration) (*sql.DB, error) {
	deadline := time.Now().Add(maxWait)
	delay := time.Second
	var lastErr error
	for attempt := 1; ; attempt++ {
		db, err := storemysql.Open(cfg)
		if err == nil {
			return db, nil
		}
		lastErr = err
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("connect configured database after %d attempts: %w", attempt, lastErr)
		}
		if delay > remaining {
			delay = remaining
		}
		log.Printf("MySSO waiting for database (attempt %d, retrying in %s): %v", attempt, delay.Round(time.Millisecond), err)
		time.Sleep(delay)
		if delay < 3*time.Second {
			delay += time.Second
		}
	}
}

func trustedProxies(configured []string) []string {
	items := make([]string, 0, len(configured)+2)
	items = append(items, "127.0.0.1", "::1")
	for _, item := range configured {
		item = strings.TrimSpace(item)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

func applySecurityHeaders(c *gin.Context) {
	headers := c.Writer.Header()
	headers.Set("X-Frame-Options", "DENY")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	headers.Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; frame-ancestors 'none'; object-src 'none'")
}

func (s *Server) Run() error { return s.engine.Run(s.cfg.HTTP.Addr) }

func (s *Server) registerRoutes() {
	s.engine.Static("/uploads", "./uploads")
	s.engine.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	s.engine.GET("/.well-known/openid-configuration", func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		c.JSON(http.StatusOK, s.services.OAuth.Discovery())
	})
	s.engine.GET("/.well-known/jwks.json", func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		c.JSON(http.StatusOK, s.services.OAuth.JWKS())
	})
	s.engine.GET("/oauth2/authorize", s.handleAuthorize)
	s.engine.GET("/oauth2/logout", s.handleOIDCLogout)
	s.engine.POST("/oauth2/logout", s.handleOIDCLogout)
	s.engine.POST("/logout", s.handleBrowserLogout)
	s.engine.POST("/oauth2/token", s.handleToken)
	s.engine.POST("/oauth2/revoke", s.handleRevoke)
	s.engine.GET("/oauth2/userinfo", s.handleUserInfo)

	api := s.engine.Group("/api")
	api.GET("/public/settings", s.handlePublicSettings)
	api.POST("/public/captcha/precheck", s.handleCaptchaPrecheck)
	api.POST("/public/captcha", s.handleCaptcha)
	api.GET("/public/scopes", s.handlePublicScopes)
	api.GET("/public/apps/:client_id", s.handlePublicAppByClientID)
	api.GET("/install/status", s.handleInstallStatus)
	api.POST("/install/validate-db", s.handleInstallValidateDB)
	api.POST("/install/complete", s.handleInstallComplete)
	api.POST("/auth/login", s.handleLogin)
	api.POST("/auth/passkey/login/options", s.handlePreparePasskeyLogin)
	api.POST("/auth/passkey/login/verify", s.handleCompletePasskeyLogin)
	api.POST("/auth/login-mfa", s.handleCompleteMFALogin)
	api.POST("/auth/login-mfa/resend", s.handleResendMFALogin)
	api.POST("/auth/login-step-up/code", s.handleSendLoginStepUpCode)
	api.POST("/auth/login-step-up/complete", s.handleCompleteLoginStepUp)
	api.POST("/auth/login-mfa-enrollment/code", s.handleSendLoginMFAEnrollmentCode)
	api.POST("/auth/login-mfa-enrollment/complete", s.handleCompleteLoginMFAEnrollment)
	api.POST("/auth/deletion-login/confirm", s.handleConfirmDeletionLogin)
	api.POST("/auth/login-otp", s.handleOTPLogin)
	api.POST("/auth/login-sms", s.handleSMSLogin)
	api.POST("/auth/qr-login/challenges", s.handleCreateQRLoginChallenge)
	api.GET("/auth/qr-login/challenges/:challenge_token", s.handleGetQRLoginStatus)
	api.POST("/auth/qr-login/scan", s.requireSession(), s.handleScanQRLogin)
	api.POST("/auth/qr-login/confirm", s.requireSession(), s.handleConfirmQRLogin)
	api.POST("/auth/mfa-code", s.handleSendMFAChallenge)
	api.POST("/auth/email-code", s.handleSendEmailCode)
	api.POST("/auth/sms-code", s.handleSendSMSCode)
	api.POST("/auth/phone-binding/code", s.handleSendPhoneBindingCode)
	api.POST("/auth/phone-binding/complete", s.handleCompletePhoneBinding)
	api.POST("/auth/reset-password", s.handleResetPassword)
	api.POST("/auth/logout", s.handleLogout)
	api.POST("/auth/oidc-exchange", s.handleFirstPartyTokenExchange)
	api.POST("/auth/oidc-refresh", s.handleFirstPartyRefresh)
	api.POST("/auth/authorize", s.requireSession(), s.handleSessionAuthorize)
	api.POST("/auth/register", s.handleRegister)
	api.GET("/me", s.requireSession(), s.handleMe)
	api.GET("/me/passkeys", s.requireSession(), s.handleListPasskeys)
	api.POST("/me/passkeys/register/options", s.requireSession(), s.handlePreparePasskeyRegistration)
	api.POST("/me/passkeys/register/verify", s.requireSession(), s.handleCompletePasskeyRegistration)
	api.DELETE("/me/passkeys/:id", s.requireSession(), s.handleDeletePasskey)
	api.POST("/me/phone-code", s.requireSession(), s.handleSendProfileSMSCode)
	api.POST("/me/mfa/code", s.requireSession(), s.handleSendCurrentMFACode)
	api.PUT("/me/profile", s.requireSession(), s.handleUpdateProfile)
	api.PUT("/me/mfa", s.requireSession(), s.handleUpdateMFA)
	api.PUT("/me/password", s.requireSession(), s.handleUpdatePassword)
	api.POST("/me/delete-account", s.requireSession(), s.handleRequestAccountDeletion)
	api.POST("/me/export-data", s.requireSession(), s.handleExportUserData)
	api.POST("/me/avatar", s.requireSession(), s.handleUploadUserAvatar)
	api.GET("/consents", s.requireSession(), s.handleConsents)
	api.POST("/consents/:id/revoke", s.requireSession(), s.handleRevokeConsent)
	api.POST("/consents/batch-revoke", s.requireSession(), s.handleBatchRevokeConsents)
	api.POST("/gateway/introspect", s.handleIntrospect)
	api.GET("/gateway/protected", s.requireBearerScope("gateway.read"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "protected resource granted", "claims": c.MustGet("claims")})
	})

	dev := api.Group("/developer", s.requireSession(), s.requireRole(domain.RoleDeveloper))
	dev.GET("/apps", s.handleDeveloperApps)
	dev.GET("/user-groups", s.handleDeveloperGroups)
	dev.GET("/managed-users", s.handleDeveloperManagedUsers)
	dev.GET("/access-apps", s.handleDeveloperAccessApps)
	dev.GET("/access-logs", s.handleDeveloperAccessLogs)
	dev.GET("/scopes", s.handleDeveloperScopes)
	dev.GET("/audit-logs", s.handleDeveloperAuditLogs)
	dev.GET("/analytics", s.handleDeveloperAnalytics)
	dev.POST("/apps", s.handleCreateApp)
	dev.POST("/user-groups", s.handleCreateDeveloperGroup)
	dev.PUT("/user-groups/:id", s.handleUpdateDeveloperGroup)
	dev.DELETE("/user-groups/:id", s.handleDeleteDeveloperGroup)
	dev.PUT("/managed-users/groups/batch-update", s.handleBatchUpdateDeveloperManagedUserGroups)
	dev.PUT("/managed-users/:user_id/groups", s.handleUpdateDeveloperManagedUserGroups)
	dev.PUT("/apps/:id/access-groups", s.handleUpdateDeveloperAppBindings)
	dev.POST("/apps/:id/bans", s.handleCreateDeveloperAppBan)
	dev.DELETE("/apps/:id/bans/:user_id", s.handleDeleteDeveloperAppBan)
	dev.POST("/apps/icon", s.handleUploadDeveloperAppIcon)
	dev.PUT("/apps/:id", s.handleUpdateDeveloperApp)
	dev.POST("/apps/:id/reset-secret", s.handleResetSecret)
	dev.DELETE("/apps/:id", s.handleDeleteDeveloperApp)
	dev.POST("/audit-logs/batch-delete", s.handleBatchDeleteDeveloperAuditLogs)
	dev.POST("/access-logs/batch-delete", s.handleBatchDeleteDeveloperAccessLogs)

	admin := api.Group("/admin", s.requireSession(), s.requireRole(domain.RoleAdmin))
	admin.GET("/dashboard-summary", s.handleAdminDashboardSummary)
	admin.GET("/users", s.handleUsers)
	admin.POST("/users", s.handleCreateUser)
	admin.PUT("/users/:id", s.handleUpdateUser)
	admin.GET("/users/:id/security-policy", s.handleGetUserSecurityPolicy)
	admin.PUT("/users/:id/security-policy", s.handleUpdateUserSecurityPolicy)
	admin.GET("/users/:id/operation-logs", s.handleUserOperationLogs)
	admin.POST("/users/:id/operation-logs/delete", s.handleDeleteUserOperationLogs)
	admin.POST("/users/:id/freeze", s.handleFreezeUser)
	admin.POST("/users/:id/announcement", s.handleUpdateUserAnnouncement)
	admin.POST("/users/batch-freeze", s.handleBatchFreezeUsers)
	admin.POST("/users/batch-delete", s.handleBatchDeleteUsers)
	admin.GET("/apps", s.handleAdminApps)
	admin.POST("/apps", s.handleCreateAdminApp)
	admin.POST("/apps/icon", s.handleUploadAdminAppIcon)
	admin.PUT("/apps/:id", s.handleUpdateAdminApp)
	admin.POST("/apps/:id/review", s.handleReviewApp)
	admin.POST("/apps/:id/reset-secret", s.handleResetAdminAppSecret)
	admin.POST("/apps/:id/disabled", s.handleSetAdminAppDisabled)
	admin.GET("/apps/:id/audit-logs", s.handleAppAuditLogs)
	admin.POST("/apps/:id/audit-logs/delete", s.handleDeleteAppAuditLogs)
	admin.DELETE("/apps/:id", s.handleDeleteApp)
	admin.POST("/apps/batch-delete", s.handleBatchDeleteApps)
	admin.GET("/audit-logs", s.handleAuditLogs)
	admin.GET("/developer-access-logs", s.handleAdminDeveloperAccessLogs)
	admin.GET("/passkey-logs", s.handlePasskeyLogs)
	admin.GET("/send-logs/emails", s.handleEmailSendLogs)
	admin.GET("/send-logs/phones", s.handlePhoneSendLogs)
	admin.POST("/passkey-logs/batch-delete", s.handleBatchDeletePasskeyLogs)
	admin.POST("/send-logs/emails/batch-delete", s.handleBatchDeleteEmailSendLogs)
	admin.POST("/send-logs/phones/batch-delete", s.handleBatchDeletePhoneSendLogs)
	admin.POST("/audit-logs/batch-delete", s.handleBatchDeleteAuditLogs)
	admin.POST("/developer-access-logs/batch-delete", s.handleAdminHardDeleteDeveloperAccessLogs)
	admin.GET("/gateway-policies", s.handleGatewayPolicies)
	admin.GET("/scopes", s.handleAdminScopes)
	admin.POST("/scopes", s.handleUpsertScope)
	admin.PUT("/scopes/:key", s.handleUpsertScope)
	admin.DELETE("/scopes/:key", s.handleDeleteScope)
	admin.GET("/system-settings", s.handleGetSystemSettings)
	admin.PUT("/system-settings", s.handleUpdateSystemSettings)
	admin.POST("/system-settings/site-logo", s.handleUploadSiteLogo)
	admin.POST("/system-settings/test-email", s.handleSendTestEmail)
	admin.POST("/system-settings/test-sms", s.handleSendTestSMS)
	admin.GET("/risk/events", s.handleAdminRiskEvents)
	admin.POST("/risk/events/delete", s.handleAdminDeleteRiskEvents)
	admin.GET("/risk/account-summaries", s.handleAdminRiskAccountSummaries)
	admin.GET("/risk/stats", s.handleAdminRiskStats)
	admin.POST("/risk/users/:user_id/clear-profile", s.handleAdminClearUserRiskProfile)
	admin.POST("/risk/users/:user_id/false-positive", s.handleAdminMarkUserRiskFalsePositive)
	admin.GET("/risk/ip-blacklist", s.handleAdminIPBlacklist)
	admin.POST("/risk/ip-blacklist", s.handleAdminAddIPBlacklist)
	admin.DELETE("/risk/ip-blacklist", s.handleAdminRemoveIPBlacklist)
	admin.DELETE("/risk/ip-blacklist/:ip", s.handleAdminRemoveIPBlacklist)
}

func (s *Server) startCleanupWorker() {
	if s.services == nil {
		return
	}
	s.cleanupWorkerOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				if s.services != nil {
					_ = s.services.User.CleanupRuntimeData()
					_ = s.services.User.CleanupExpiredDeletionRequests()
				}
			}
		}()
	})
}

func (s *Server) requireInstalled(c *gin.Context) bool {
	if s.services != nil {
		return true
	}
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
		"error": "system not installed",
		"code":  "system_not_installed",
	})
	return false
}

func (s *Server) isAllowedOrigin(origin string) bool {
	if strings.TrimSpace(origin) == "" {
		return false
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host := parsedOrigin.Hostname()
	if host == "localhost" || host == "127.0.0.1" {
		return true
	}

	normalizedOrigin := strings.TrimRight(origin, "/")
	for _, allowed := range s.allowedOrigins() {
		if normalizedOrigin == allowed {
			return true
		}
	}

	return false
}

func (s *Server) allowedOrigins() []string {
	candidates := []string{
		strings.TrimSpace(s.cfg.HTTP.FrontendBase),
		strings.TrimSpace(s.cfg.HTTP.PublicBase),
	}

	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettings(); err == nil {
			candidates = append(candidates,
				strings.TrimSpace(settings.FrontendBaseURL),
			)
		}
	}

	allowed := make([]string, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimRight(strings.TrimSpace(candidate), "/")
		if candidate == "" {
			continue
		}
		if _, err := url.Parse(candidate); err != nil {
			continue
		}
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		allowed = append(allowed, candidate)
	}
	return allowed
}

func (s *Server) isAllowedRequestSource(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	origin := parsed.Scheme + "://" + parsed.Host
	for _, allowed := range s.allowedOrigins() {
		if strings.EqualFold(origin, allowed) {
			return true
		}
	}
	return false
}

func (s *Server) rejectCrossSiteUnsafeRequest(c *gin.Context) bool {
	switch strings.ToUpper(strings.TrimSpace(c.Request.Method)) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}

	if hasDeviceSessionSignatureHeaders(c) {
		return false
	}

	fetchSite := strings.ToLower(strings.TrimSpace(c.GetHeader("Sec-Fetch-Site")))
	switch fetchSite {
	case "same-origin", "same-site", "none":
		return false
	case "cross-site":
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-site request forbidden"})
		return true
	}

	origin := strings.TrimSpace(c.GetHeader("Origin"))
	if origin != "" {
		if !s.isAllowedRequestSource(origin) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-site request forbidden"})
			return true
		}
		return false
	}

	referer := strings.TrimSpace(c.GetHeader("Referer"))
	if referer != "" {
		if !s.isAllowedRequestSource(referer) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-site request forbidden"})
			return true
		}
		return false
	}

	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-site request forbidden"})
	return true
}

func hasDeviceSessionSignatureHeaders(c *gin.Context) bool {
	requiredHeaders := []string{
		"X-Device-Key-ID",
		"X-Device-Timestamp",
		"X-Device-Nonce",
		"X-Device-Body-SHA256",
		"X-Device-Signature",
	}
	for _, header := range requiredHeaders {
		if strings.TrimSpace(c.GetHeader(header)) == "" {
			return false
		}
	}
	return true
}

func (s *Server) requireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		if s.rejectCrossSiteUnsafeRequest(c) {
			return
		}
		sessionToken := s.extractSessionToken(c)
		if sessionToken == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing session token"})
			return
		}
		user, session, err := s.services.Auth.CurrentUser(sessionToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if !s.requireDeviceSessionSignature(c, session) {
			return
		}
		c.Set("user", user)
		c.Set("session", session)
		c.Next()
	}
}

func (s *Server) requireRole(role domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		user := c.MustGet("user").(domain.User)
		if user.Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func (s *Server) requireBearerScope(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
			return
		}
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		claims, err := s.services.OAuth.ValidateAccessTokenClaims(strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token"})
			return
		}
		if !hasScope(claims, scope) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient scope"})
			return
		}
		c.Set("claims", claims)
		c.Next()
	}
}

func (s *Server) extractSessionToken(c *gin.Context) string {
	if cookie, err := c.Cookie(sessionCookieName); err == nil {
		return strings.TrimSpace(cookie)
	}
	return ""
}

func hasScope(claims map[string]any, requiredScope string) bool {
	requiredScope = strings.TrimSpace(requiredScope)
	if requiredScope == "" {
		return false
	}
	scopeString, _ := claims["scope"].(string)
	for _, item := range strings.Fields(scopeString) {
		if item == requiredScope {
			return true
		}
	}
	return false
}

func (s *Server) shouldUseSecureSessionCookie(c *gin.Context) bool {
	if c.Request.TLS != nil || strings.EqualFold(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")), "https") {
		return true
	}
	targets := []string{strings.TrimSpace(s.cfg.HTTP.PublicBase)}
	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettings(); err == nil {
			targets = append(targets, strings.TrimSpace(settings.FrontendBaseURL))
		}
	}
	for _, target := range targets {
		if target == "" {
			continue
		}
		parsed, err := url.Parse(target)
		if err == nil && strings.EqualFold(parsed.Scheme, "https") {
			return true
		}
	}
	return false
}

func (s *Server) setSessionCookie(c *gin.Context, token string, expiresAt time.Time) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, 0, "/", "", s.shouldUseSecureSessionCookie(c), true)
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", s.shouldUseSecureSessionCookie(c), true)
}
