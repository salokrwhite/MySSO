package http

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/captcha"
	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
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
	installMu         sync.Mutex
	cleanupWorkerOnce sync.Once
	rateLimiter       *inMemoryRateLimiter
	captchaService    *captcha.Service
	notifHub          *NotificationHub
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
		if err := cfg.ValidateInstalledSecrets(); err != nil {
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
	if err := engine.SetTrustedProxies(trustedProxies(cfg.HTTP.TrustedProxies)); err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}
	engine.MaxMultipartMemory = maxUploadImageBytes + maxUploadMultipartOverhead
	server := &Server{
		engine:         engine,
		cfg:            cfg,
		services:       services,
		installer:      installer,
		rateLimiter:    newInMemoryRateLimiter(),
		captchaService: captcha.NewService(cfg.HTTP.DeviceCookieSecret),
		notifHub:       newNotificationHub(),
	}
	_ = os.MkdirAll(filepath.Join("uploads", "app-icons"), 0o755)
	_ = os.MkdirAll(filepath.Join("uploads", "avatars"), 0o755)
	_ = os.MkdirAll(filepath.Join("uploads", "org-avatars"), 0o755)
	_ = os.MkdirAll(filepath.Join("uploads", "site-logos"), 0o755)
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

func (s *Server) Run() error {
	srv := &http.Server{
		Addr:              s.cfg.HTTP.Addr,
		Handler:           s.engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return srv.ListenAndServe()
}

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
	api.Use(s.guardUnsafeAPIRequests())
	api.GET("/public/settings", s.handlePublicSettings)
	api.POST("/public/captcha/precheck", s.handleCaptchaPrecheck)
	api.POST("/public/captcha", s.handleCaptcha)
	api.GET("/public/scopes", s.handlePublicScopes)
	api.GET("/public/apps/:client_id", s.handlePublicAppByClientID)
	api.GET("/install/status", s.rateLimitIP("install_api", 30, time.Minute), s.handleInstallStatus)
	api.POST("/install/validate-db", s.rateLimitIP("install_api", 30, time.Minute), s.handleInstallValidateDB)
	api.POST("/install/complete", s.rateLimitIP("install_api", 30, time.Minute), s.handleInstallComplete)
	api.POST("/auth/login", s.rateLimitIP("auth_login", 30, time.Minute), s.handleLogin)
	api.POST("/auth/org-login", s.rateLimitIP("auth_org_login", 30, time.Minute), s.handleOrgLogin)
	api.POST("/auth/magic-link/send", s.rateLimitIP("auth_magic_send", 15, time.Minute), s.handleSendMagicLink)
	api.POST("/auth/magic-link/inspect", s.rateLimitIP("auth_magic_inspect", 30, time.Minute), s.handleInspectMagicLink)
	api.POST("/auth/magic-link/approve", s.rateLimitIP("auth_magic_approve", 20, time.Minute), s.handleApproveMagicLink)
	api.POST("/auth/magic-link/reject", s.rateLimitIP("auth_magic_reject", 20, time.Minute), s.handleRejectMagicLink)
	api.POST("/auth/magic-link/poll", s.rateLimitIP("auth_magic_poll", 60, time.Minute), s.handlePollMagicLink)
	api.POST("/auth/passkey/login/options", s.rateLimitIP("auth_passkey_opt", 30, time.Minute), s.handlePreparePasskeyLogin)
	api.POST("/auth/passkey/login/verify", s.rateLimitIP("auth_passkey_verify", 30, time.Minute), s.handleCompletePasskeyLogin)
	api.POST("/auth/login-mfa", s.rateLimitIP("auth_mfa", 30, time.Minute), s.handleCompleteMFALogin)
	api.POST("/auth/login-mfa/resend", s.rateLimitIP("auth_mfa_resend", 15, time.Minute), s.handleResendMFALogin)
	api.POST("/auth/login-step-up/code", s.rateLimitIP("auth_stepup_code", 15, time.Minute), s.handleSendLoginStepUpCode)
	api.POST("/auth/login-step-up/complete", s.rateLimitIP("auth_stepup_complete", 30, time.Minute), s.handleCompleteLoginStepUp)
	api.POST("/auth/login-mfa-enrollment/code", s.rateLimitIP("auth_mfa_enroll_code", 15, time.Minute), s.handleSendLoginMFAEnrollmentCode)
	api.POST("/auth/login-mfa-enrollment/totp/setup", s.rateLimitIP("auth_mfa_enroll_totp", 15, time.Minute), s.handleBeginLoginMFAEnrollmentTOTPSetup)
	api.POST("/auth/login-mfa-enrollment/complete", s.rateLimitIP("auth_mfa_enroll_complete", 30, time.Minute), s.handleCompleteLoginMFAEnrollment)
	api.POST("/auth/password-change/info", s.rateLimitIP("auth_pwd_change_info", 30, time.Minute), s.handlePasswordChangeChallengeInfo)
	api.POST("/auth/password-change/complete", s.rateLimitIP("auth_pwd_change_complete", 20, time.Minute), s.handleCompletePasswordChangeChallenge)
	api.POST("/auth/deletion-login/confirm", s.rateLimitIP("auth_deletion_confirm", 20, time.Minute), s.handleConfirmDeletionLogin)
	api.POST("/auth/login-otp", s.rateLimitIP("auth_login_otp", 30, time.Minute), s.handleOTPLogin)
	api.POST("/auth/login-sms", s.rateLimitIP("auth_login_sms", 30, time.Minute), s.handleSMSLogin)
	api.POST("/auth/qr-login/challenges", s.handleCreateQRLoginChallenge)
	api.GET("/auth/qr-login/challenges/:challenge_token", s.rateLimitIP("auth_qr_poll", 120, time.Minute), s.handleGetQRLoginStatus)
	api.POST("/auth/qr-login/scan", s.requireSession(), s.handleScanQRLogin)
	api.POST("/auth/qr-login/confirm", s.requireSession(), s.handleConfirmQRLogin)
	api.POST("/auth/mfa-code", s.rateLimitIP("auth_mfa_code", 15, time.Minute), s.handleSendMFAChallenge)
	api.POST("/auth/email-code", s.rateLimitIP("auth_email_code", 20, time.Minute), s.handleSendEmailCode)
	api.POST("/auth/sms-code", s.rateLimitIP("auth_sms_code", 20, time.Minute), s.handleSendSMSCode)
	api.POST("/auth/phone-binding/code", s.rateLimitIP("auth_phone_bind_code", 15, time.Minute), s.handleSendPhoneBindingCode)
	api.POST("/auth/phone-binding/complete", s.rateLimitIP("auth_phone_bind_complete", 30, time.Minute), s.handleCompletePhoneBinding)
	api.POST("/auth/reset-password", s.rateLimitIP("auth_reset_pwd", 20, time.Minute), s.handleResetPassword)
	api.POST("/auth/logout", s.handleLogout)
	api.GET("/auth/logout-frontchannel", s.handleGetLogoutFrontChannel)
	api.GET("/auth/logout-confirm", s.requireSession(), s.handleGetLogoutConfirm)
	api.POST("/auth/logout-confirm", s.requireSession(), s.handlePostLogoutConfirm)
	api.POST("/auth/oidc-exchange", s.rateLimitIP("auth_oidc_exchange", 60, time.Minute), s.handleFirstPartyTokenExchange)
	api.POST("/auth/authorize", s.requireSession(), s.handleSessionAuthorize)
	api.POST("/auth/register", s.rateLimitIP("auth_register", 20, time.Minute), s.handleRegister)
	api.GET("/me", s.requireSession(), s.handleMe)
	api.GET("/me/security", s.requireSession(), s.handleMeSecurity)
	api.GET("/me/profile", s.requireSession(), s.handleMeProfile)
	api.GET("/me/privacy", s.requireSession(), s.handleMePrivacy)
	api.GET("/me/organizations", s.requireSession(), s.handleMeOrganizations)
	api.GET("/me/notifications", s.requireSession(), s.handleListNotifications)
	api.GET("/me/notifications/stream", s.requireSession(), s.handleNotificationStream)
	api.POST("/me/notifications/read", s.requireSession(), s.handleMarkNotificationsRead)
	api.DELETE("/me/notifications/:id", s.requireSession(), s.handleDeleteNotification)
	api.POST("/me/notifications/clear-read", s.requireSession(), s.handleClearReadNotifications)
	api.GET("/me/passkeys", s.requireSession(), s.handleListPasskeys)
	api.POST("/me/passkeys/register/options", s.requireSession(), s.handlePreparePasskeyRegistration)
	api.POST("/me/passkeys/register/verify", s.requireSession(), s.handleCompletePasskeyRegistration)
	api.DELETE("/me/passkeys/:id", s.requireSession(), s.handleDeletePasskey)
	api.POST("/me/phone-code", s.requireSession(), s.handleSendProfileSMSCode)
	api.POST("/me/email-verification/send", s.requireSession(), s.rateLimitIP("me_email_verify_send", 10, time.Minute), s.handleSendCurrentEmailVerificationCode)
	api.POST("/me/email-verification/confirm", s.requireSession(), s.handleConfirmCurrentEmailVerification)
	api.POST("/me/mfa/code", s.requireSession(), s.handleSendCurrentMFACode)
	api.POST("/me/mfa/totp/setup", s.requireSession(), s.rateLimitIP("me_totp_setup", 15, time.Minute), s.handleBeginTOTPSetup)
	api.POST("/me/mfa/totp/recovery-codes/regenerate", s.requireSession(), s.rateLimitIP("me_totp_regen", 10, time.Minute), s.handleRegenerateTOTPRecoveryCodes)
	api.PUT("/me/profile", s.requireSession(), s.handleUpdateProfile)
	api.PUT("/me/mfa", s.requireSession(), s.handleUpdateMFA)
	api.PUT("/me/password", s.requireSession(), s.handleUpdatePassword)
	api.GET("/me/sessions", s.requireSession(), s.handleListMySessions)
	api.DELETE("/me/sessions/:sessionId", s.requireSession(), s.handleRevokeMySession)
	api.POST("/me/sessions/revoke-others", s.requireSession(), s.handleRevokeMyOtherSessions)
	api.GET("/me/deletion-check", s.requireSession(), s.handleUserDeletionCheck)
	api.POST("/me/delete-account", s.requireSession(), s.handleRequestAccountDeletion)
	api.POST("/me/organizations/:orgId/leave", s.requireSession(), s.handleLeaveOrganization)
	api.POST("/me/export-data", s.requireSession(), s.rateLimitIP("me_export_data", 5, time.Hour), s.handleExportUserData)
	api.POST("/me/avatar", s.requireSession(), s.handleUploadUserAvatar)
	api.DELETE("/me/avatar", s.requireSession(), s.handleDeleteUserAvatar)
	api.GET("/consents", s.requireSession(), s.handleConsents)
	api.POST("/consents/:id/revoke", s.requireSession(), s.handleRevokeConsent)
	api.POST("/consents/batch-revoke", s.requireSession(), s.handleBatchRevokeConsents)
	api.POST("/me/switch-identity", s.requireSession(), s.handleSwitchIdentity)
	api.POST("/me/org-creation-application", s.requireSession(), s.handleSubmitOrgCreationApplication)
	api.POST("/me/org-creation-application/attachments", s.requireSession(), s.handleUploadOrgApplicationAttachment)
	api.GET("/org-creation-applications/attachments/:id", s.requireSession(), s.handleDownloadOrgApplicationAttachment)
	api.POST("/orgs", s.requireSession(), s.handleSelfCreateOrganization)
	api.POST("/invitations/:token/accept", s.requireSession(), s.handleAcceptInvitation)
	api.POST("/invitations/:token/decline", s.requireSession(), s.handleDeclineInvitation)
	api.POST("/me/invitations/:id/accept", s.requireSession(), s.handleAcceptInvitationByID)
	api.POST("/me/invitations/:id/decline", s.requireSession(), s.handleDeclineInvitationByID)
	api.POST("/gateway/introspect", s.handleIntrospect)
	api.GET("/gateway/verify", s.handleGatewayVerify)
	api.POST("/gateway/verify", s.handleGatewayVerify)
	api.GET("/orgs/:orgId/gateway/verify", s.handleOrgGatewayVerify)
	api.POST("/orgs/:orgId/gateway/verify", s.handleOrgGatewayVerify)
	api.GET("/gateway/protected", s.requireBearerScope("gateway.read"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "protected resource granted", "claims": c.MustGet("claims")})
	})
	api.GET("/app/permissions", s.rateLimitIP("app_permissions", 120, time.Minute), s.handleAppUserPermissions)
	api.GET("/app/users/:userId/permissions", s.rateLimitIP("app_m2m_permissions", 240, time.Minute), s.handleAppM2MUserPermissions)

	orgGroup := api.Group("/orgs/:orgId", s.requireSession())
	orgGroup.GET("/overview", s.requireOrgPermissionOrDelegation("", "", domain.OrgDelegationLevelRead, domain.PermOrgOverviewRead), s.handleOrgOverview)
	orgGroup.PUT("/settings", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgUpdateSettings)
	orgGroup.POST("/avatar", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleUploadOrgAvatar)
	orgGroup.DELETE("/avatar", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleDeleteOrgAvatar)
	orgGroup.GET("/email-domains", s.requireOrgPermission(domain.PermOrgSettingsRead), s.handleOrgListEmailDomains)
	orgGroup.POST("/email-domains", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgAddEmailDomain)
	orgGroup.POST("/email-domains/:domain/verify", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgVerifyEmailDomain)
	orgGroup.DELETE("/email-domains/:domain", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgDeleteEmailDomain)
	orgGroup.GET("/deletion-check", s.requireOrgPermission(domain.PermOrgSettingsRead), s.handleOrgDeletionCheck)
	orgGroup.POST("/deletion-request", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgRequestDeletion)
	orgGroup.POST("/deletion-cancel", s.requireOrgPermission(domain.PermOrgSettingsWrite), s.handleOrgCancelDeletion)
	orgGroup.GET("/permissions", s.requireOrgPermission(domain.PermOrgRolesRead), s.handleOrgListPermissionCatalog)
	orgGroup.GET("/scopes", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead), s.handleOrgScopes)
	orgGroup.GET("/apps", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead), s.handleOrgListApps)
	orgGroup.POST("/apps/icon", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite), s.handleUploadOrgAppIcon)
	orgGroup.POST("/apps", s.requireOrgPermission(domain.PermOrgAppsWrite), s.handleOrgCreateApp)
	orgGroup.PUT("/apps/:appId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite), s.handleOrgUpdateApp)
	orgGroup.POST("/apps/:appId/reset-secret", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite), s.handleOrgResetAppSecret)
	orgGroup.DELETE("/apps/:appId", s.requireOrgPermission(domain.PermOrgAppsWrite), s.handleOrgDeleteApp)
	orgGroup.GET("/apps/:appId/delegates", s.requireOrgPermission(domain.PermOrgAppsRead), s.handleOrgListAppDelegates)
	orgGroup.PUT("/apps/:appId/delegates", s.requireOrgPermission(domain.PermOrgAppsWrite), s.handleOrgUpsertAppDelegate)
	orgGroup.DELETE("/apps/:appId/delegates/:userId", s.requireOrgPermission(domain.PermOrgAppsWrite), s.handleOrgDeleteAppDelegate)
	orgGroup.GET("/apps/:appId/access-groups", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAccessRead), s.handleOrgListAppAccessGroups)
	orgGroup.PUT("/apps/:appId/access-groups", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAccessWrite), s.handleOrgUpdateAppAccessGroups)
	orgGroup.GET("/apps/:appId/user-acls", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAccessRead), s.handleOrgListAppUserACLs)
	orgGroup.PUT("/apps/:appId/user-acls", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAccessWrite), s.handleOrgUpsertAppUserACL)
	orgGroup.DELETE("/apps/:appId/user-acls/:userId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAccessWrite), s.handleOrgDeleteAppUserACL)
	orgGroup.GET("/apps/:appId/resources", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead, domain.PermOrgAccessRead), s.handleOrgListAppResources)
	orgGroup.POST("/apps/:appId/resources", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgUpsertAppResource)
	orgGroup.PUT("/apps/:appId/resources/:resourceId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgUpsertAppResource)
	orgGroup.DELETE("/apps/:appId/resources/:resourceId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgDeleteAppResource)
	orgGroup.GET("/apps/:appId/roles", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead, domain.PermOrgAccessRead), s.handleOrgListAppRoles)
	orgGroup.POST("/apps/:appId/roles", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgUpsertAppRole)
	orgGroup.PUT("/apps/:appId/roles/:roleId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgUpsertAppRole)
	orgGroup.PUT("/apps/:appId/roles/:roleId/resources", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgReplaceAppRoleResources)
	orgGroup.DELETE("/apps/:appId/roles/:roleId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgDeleteAppRole)
	orgGroup.GET("/apps/:appId/role-bindings", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead, domain.PermOrgAccessRead), s.handleOrgListAppRoleBindings)
	orgGroup.POST("/apps/:appId/role-bindings", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgCreateAppRoleBinding)
	orgGroup.DELETE("/apps/:appId/role-bindings/:bindingId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelManage, domain.PermOrgAppsWrite, domain.PermOrgAccessWrite), s.handleOrgDeleteAppRoleBinding)
	orgGroup.GET("/apps/:appId/users/:userId/permissions", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead, domain.PermOrgAccessRead), s.handleOrgPreviewUserAppPermissions)
	orgGroup.GET("/apps/:appId/permission-subjects", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "appId", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead, domain.PermOrgAccessRead), s.handleOrgListAppPermissionSubjects)
	orgGroup.GET("/members", s.requireOrgPermission(domain.PermOrgMembersRead), s.handleOrgListMembers)
	orgGroup.GET("/sessions", s.requireOrgPermission(domain.PermOrgMembersRead), s.handleOrgListSessions)
	orgGroup.DELETE("/sessions/:sessionId", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgRevokeSession)
	orgGroup.GET("/members/check-email", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgCheckManagedMemberEmail)
	orgGroup.POST("/members/managed", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgCreateManagedMember)
	orgGroup.POST("/members/managed/batch", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgBatchCreateManagedMembers)
	orgGroup.PUT("/members/:userId", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgUpdateMember)
	orgGroup.POST("/members/:userId/reset-password", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgResetManagedMemberPassword)
	orgGroup.DELETE("/members/:userId", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgRemoveMember)
	orgGroup.GET("/invitations", s.requireOrgPermission(domain.PermOrgMembersRead), s.handleOrgListInvitations)
	orgGroup.POST("/invitations", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgInviteMember)
	orgGroup.POST("/invitations/batch", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgBatchInviteMembers)
	orgGroup.POST("/invitations/batch-delete", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgBatchDeleteInvitations)
	orgGroup.POST("/invitations/:invId/revoke", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgRevokeInvitation)
	orgGroup.DELETE("/invitations/:invId", s.requireOrgPermission(domain.PermOrgMembersWrite), s.handleOrgDeleteInvitation)
	orgGroup.GET("/departments", s.requireOrgPermission(domain.PermOrgDepartmentsRead), s.handleOrgListDepartments)
	orgGroup.POST("/departments", s.requireOrgPermission(domain.PermOrgDepartmentsWrite), s.handleOrgCreateDepartment)
	orgGroup.PUT("/departments/:deptId", s.requireOrgPermission(domain.PermOrgDepartmentsWrite), s.handleOrgUpdateDepartment)
	orgGroup.DELETE("/departments/:deptId", s.requireOrgPermission(domain.PermOrgDepartmentsWrite), s.handleOrgDeleteDepartment)
	orgGroup.GET("/groups", s.requireOrgPermissionOrDelegation("", "", domain.OrgDelegationLevelRead, domain.PermOrgGroupsRead, domain.PermOrgAccessRead), s.handleOrgListGroups)
	orgGroup.POST("/groups", s.requireOrgPermission(domain.PermOrgGroupsWrite), s.handleOrgCreateGroup)
	orgGroup.PUT("/groups/:groupId", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelManage, domain.PermOrgGroupsWrite), s.handleOrgUpdateGroup)
	orgGroup.GET("/groups/:groupId/members", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelRead, domain.PermOrgGroupsRead), s.handleOrgListGroupMembers)
	orgGroup.POST("/groups/:groupId/members/batch-add", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelManage, domain.PermOrgGroupsWrite), s.handleOrgBatchAddGroupMembers)
	orgGroup.POST("/groups/:groupId/members/batch-remove", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelManage, domain.PermOrgGroupsWrite), s.handleOrgBatchRemoveGroupMembers)
	orgGroup.POST("/groups/:groupId/members/batch-transfer", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelManage, domain.PermOrgGroupsWrite), s.handleOrgBatchTransferGroupMembers)
	orgGroup.POST("/groups/:groupId/members/resolve", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelRead, domain.PermOrgGroupsRead), s.handleOrgResolveGroupMembers)
	orgGroup.POST("/groups/:groupId/members/check", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelRead, domain.PermOrgGroupsRead), s.handleOrgCheckGroupMembers)
	orgGroup.PUT("/groups/:groupId/members", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeGroup, "groupId", domain.OrgDelegationLevelManage, domain.PermOrgGroupsWrite), s.handleOrgReplaceGroupMembers)
	orgGroup.DELETE("/groups/:groupId", s.requireOrgPermission(domain.PermOrgGroupsWrite), s.handleOrgDeleteGroup)
	orgGroup.GET("/groups/:groupId/delegates", s.requireOrgPermission(domain.PermOrgGroupsRead), s.handleOrgListGroupDelegates)
	orgGroup.PUT("/groups/:groupId/delegates", s.requireOrgPermission(domain.PermOrgGroupsWrite), s.handleOrgUpsertGroupDelegate)
	orgGroup.DELETE("/groups/:groupId/delegates/:userId", s.requireOrgPermission(domain.PermOrgGroupsWrite), s.handleOrgDeleteGroupDelegate)
	orgGroup.GET("/roles", s.requireOrgPermission(domain.PermOrgRolesRead), s.handleOrgListRoles)
	orgGroup.POST("/roles", s.requireOrgPermission(domain.PermOrgRolesWrite), s.handleOrgCreateRole)
	orgGroup.PUT("/roles/:roleId", s.requireOrgPermission(domain.PermOrgRolesWrite), s.handleOrgUpdateRole)
	orgGroup.DELETE("/roles/:roleId", s.requireOrgPermission(domain.PermOrgRolesWrite), s.handleOrgDeleteRole)
	orgGroup.GET("/role-bindings", s.requireOrgPermission(domain.PermOrgRolesRead), s.handleOrgListRoleBindings)
	orgGroup.POST("/role-bindings", s.requireOrgPermission(domain.PermOrgRolesWrite), s.handleOrgCreateRoleBinding)
	orgGroup.DELETE("/role-bindings/:bindingId", s.requireOrgPermission(domain.PermOrgRolesWrite), s.handleOrgDeleteRoleBinding)
	orgGroup.GET("/access-logs", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "", domain.OrgDelegationLevelRead, domain.PermOrgAuditRead), s.handleOrgListAccessLogs)
	orgGroup.GET("/gateway-policies", s.requireOrgPermission(domain.PermOrgGatewayRead), s.handleOrgListGatewayPolicies)
	orgGroup.POST("/gateway-policies", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgUpsertGatewayPolicy)
	orgGroup.PUT("/gateway-policies/:id", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgUpsertGatewayPolicy)
	orgGroup.DELETE("/gateway-policies/:id", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgDeleteGatewayPolicy)
	orgGroup.POST("/gateway-policies/simulate", s.requireOrgPermission(domain.PermOrgGatewayRead), s.handleOrgSimulateGatewayPolicy)
	orgGroup.GET("/gateway-config", s.requireOrgPermission(domain.PermOrgGatewayRead), s.handleOrgGetGatewayConfig)
	orgGroup.PUT("/gateway-config", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgUpdateGatewayConfig)
	orgGroup.POST("/gateway-config/rotate-secret", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgRotateGatewaySecret)
	orgGroup.GET("/gateway-scopes", s.requireOrgPermission(domain.PermOrgGatewayRead), s.handleOrgScopes)
	orgGroup.GET("/api-resources", s.requireOrgPermission(domain.PermOrgGatewayRead), s.handleOrgListAPIResources)
	orgGroup.GET("/api-resources/available", s.requireOrgPermissionOrDelegation(domain.OrgResourceTypeApp, "", domain.OrgDelegationLevelRead, domain.PermOrgAppsRead), s.handleOrgListAvailableAPIResources)
	orgGroup.POST("/api-resources", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgUpsertAPIResource)
	orgGroup.PUT("/api-resources/:id", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgUpsertAPIResource)
	orgGroup.DELETE("/api-resources/:id", s.requireOrgPermission(domain.PermOrgGatewayWrite), s.handleOrgDeleteAPIResource)

	admin := api.Group("/admin", s.requireSession())
	admin.GET("/dashboard-summary", s.requirePlatformPermission(domain.PermPlatformDashboardRead), s.handleAdminDashboardSummary)
	admin.GET("/permissions", s.requirePlatformPermission(domain.PermPlatformRolesRead), s.handleAdminPermissionCatalog)
	admin.GET("/roles", s.requirePlatformPermission(domain.PermPlatformRolesRead), s.handleAdminListRoles)
	admin.POST("/roles", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminCreateRole)
	admin.PUT("/roles/:roleId", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminUpdateRole)
	admin.DELETE("/roles/:roleId", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminDeleteRole)
	admin.GET("/role-bindings", s.requirePlatformPermission(domain.PermPlatformRolesRead), s.handleAdminListRoleBindings)
	admin.POST("/role-bindings", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminCreateRoleBinding)
	admin.DELETE("/role-bindings/:bindingId", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminDeleteRoleBinding)
	admin.GET("/organizations", s.requirePlatformPermission(domain.PermPlatformOrgsRead), s.handleAdminListOrganizations)
	admin.GET("/org-email-domains", s.requirePlatformPermission(domain.PermPlatformOrgsRead), s.handleAdminListOrgEmailDomains)
	admin.PUT("/org-email-domains/:orgId", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminUpdateOrgEmailDomains)
	admin.DELETE("/org-email-domains/:orgId/domains/:domain", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminUnbindOrgEmailDomain)
	admin.GET("/org-creation-applications", s.requirePlatformPermission(domain.PermPlatformOrgsRead), s.handleAdminListOrgCreationApplications)
	admin.POST("/org-creation-applications/:userId/review", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminReviewOrgCreationApplication)
	admin.DELETE("/org-creation-applications/:userId", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminDeleteOrgCreationApplication)
	admin.POST("/organizations", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminCreateOrganization)
	admin.PUT("/organizations/:orgId", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminUpdateOrganization)
	admin.DELETE("/organizations/:orgId", s.requirePlatformPermission(domain.PermPlatformOrgsWrite), s.handleAdminDeleteOrganization)
	admin.GET("/users", s.requirePlatformPermission(domain.PermPlatformUsersRead), s.handleUsers)
	admin.POST("/users", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleCreateUser)
	admin.PUT("/users/:id", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleUpdateUser)
	admin.PUT("/users/:id/roles", s.requirePlatformPermission(domain.PermPlatformRolesWrite), s.handleAdminReplaceUserRoles)
	admin.GET("/users/:id/security-policy", s.requirePlatformPermission(domain.PermPlatformUsersRead), s.handleGetUserSecurityPolicy)
	admin.PUT("/users/:id/security-policy", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleUpdateUserSecurityPolicy)
	admin.POST("/users/:id/mfa/disable", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleDisableUserMFA)
	admin.GET("/users/:id/operation-logs", s.requirePlatformPermission(domain.PermPlatformUsersRead), s.handleUserOperationLogs)
	admin.POST("/users/:id/operation-logs/delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteUserOperationLogs)
	admin.POST("/users/:id/freeze", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleFreezeUser)
	admin.POST("/users/:id/announcement", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleUpdateUserAnnouncement)
	admin.POST("/users/batch-freeze", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleBatchFreezeUsers)
	admin.POST("/users/batch-delete", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleBatchDeleteUsers)
	admin.GET("/sessions", s.requirePlatformPermission(domain.PermPlatformUsersRead), s.handleAdminListSessions)
	admin.DELETE("/sessions/:sessionId", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleAdminRevokeSession)
	admin.DELETE("/users/:id/sessions", s.requirePlatformPermission(domain.PermPlatformUsersWrite), s.handleAdminRevokeUserSessions)
	admin.GET("/apps", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminApps)
	admin.POST("/apps", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleCreateAdminApp)
	admin.POST("/apps/icon", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleUploadAdminAppIcon)
	admin.PUT("/apps/:id", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleUpdateAdminApp)
	admin.GET("/apps/:id/access-control", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminGetAppAccessControl)
	admin.PUT("/apps/:id/access-control", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpdateAppAccessControl)
	admin.GET("/apps/:id/user-acls", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminListAppUserACLs)
	admin.PUT("/apps/:id/user-acls", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpsertAppUserACL)
	admin.DELETE("/apps/:id/user-acls/:userId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminDeleteAppUserACL)
	admin.GET("/apps/:id/resources", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminListAppResources)
	admin.POST("/apps/:id/resources", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpsertAppResource)
	admin.PUT("/apps/:id/resources/:resourceId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpsertAppResource)
	admin.DELETE("/apps/:id/resources/:resourceId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminDeleteAppResource)
	admin.GET("/apps/:id/roles", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminListAppRoles)
	admin.POST("/apps/:id/roles", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpsertAppRole)
	admin.PUT("/apps/:id/roles/:roleId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminUpsertAppRole)
	admin.PUT("/apps/:id/roles/:roleId/resources", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminReplaceAppRoleResources)
	admin.DELETE("/apps/:id/roles/:roleId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminDeleteAppRole)
	admin.GET("/apps/:id/role-bindings", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminListAppRoleBindings)
	admin.POST("/apps/:id/role-bindings", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminCreateAppRoleBinding)
	admin.DELETE("/apps/:id/role-bindings/:bindingId", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleAdminDeleteAppRoleBinding)
	admin.GET("/apps/:id/users/:userId/permissions", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminPreviewUserAppPermissions)
	admin.GET("/apps/:id/permission-subjects", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAdminListAppPermissionSubjects)
	admin.POST("/apps/:id/review", s.requirePlatformPermission(domain.PermPlatformAppsReview), s.handleReviewApp)
	admin.POST("/apps/:id/reset-secret", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleResetAdminAppSecret)
	admin.POST("/apps/:id/disabled", s.requirePlatformPermission(domain.PermPlatformAppsReview, domain.PermPlatformAppsWrite), s.handleSetAdminAppDisabled)
	admin.GET("/apps/:id/audit-logs", s.requirePlatformPermission(domain.PermPlatformAppsRead), s.handleAppAuditLogs)
	admin.POST("/apps/:id/audit-logs/delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAppAuditLogs)
	admin.DELETE("/apps/:id", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleDeleteApp)
	admin.POST("/apps/batch-delete", s.requirePlatformPermission(domain.PermPlatformAppsWrite), s.handleBatchDeleteApps)
	admin.GET("/audit-logs", s.requirePlatformPermission(domain.PermPlatformAuditRead), s.handleAuditLogs)
	admin.GET("/org-access-logs", s.requirePlatformPermission(domain.PermPlatformAuditRead), s.handleAdminOrgAccessLogs)
	admin.GET("/user-operation-logs", s.requirePlatformPermission(domain.PermPlatformAuditRead), s.handleAdminListUserOperationLogs)
	admin.GET("/login-history", s.requirePlatformPermission(domain.PermPlatformAuditRead), s.handleAdminListLoginHistory)
	admin.GET("/notification-logs", s.requirePlatformPermission(domain.PermPlatformAuditRead), s.handleAdminListNotificationLogs)
	admin.GET("/send-logs/emails", s.requirePlatformPermission(domain.PermPlatformSendLogsRead), s.handleEmailSendLogs)
	admin.GET("/send-logs/phones", s.requirePlatformPermission(domain.PermPlatformSendLogsRead), s.handlePhoneSendLogs)
	admin.POST("/send-logs/emails/batch-delete", s.requirePlatformPermission(domain.PermPlatformSendLogsWrite), s.handleBatchDeleteEmailSendLogs)
	admin.POST("/send-logs/emails/delete-all", s.requirePlatformPermission(domain.PermPlatformSendLogsWrite), s.handleDeleteAllEmailSendLogs)
	admin.POST("/send-logs/phones/batch-delete", s.requirePlatformPermission(domain.PermPlatformSendLogsWrite), s.handleBatchDeletePhoneSendLogs)
	admin.POST("/send-logs/phones/delete-all", s.requirePlatformPermission(domain.PermPlatformSendLogsWrite), s.handleDeleteAllPhoneSendLogs)
	admin.POST("/audit-logs/batch-delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleBatchDeleteAuditLogs)
	admin.POST("/audit-logs/delete-all", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAllAuditLogs)
	admin.POST("/org-access-logs/batch-delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleAdminHardDeleteOrgAccessLogs)
	admin.POST("/org-access-logs/delete-all", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAllOrgAccessLogs)
	admin.POST("/user-operation-logs/batch-delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleBatchDeleteUserOperationLogs)
	admin.POST("/user-operation-logs/delete-all", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAllUserOperationLogs)
	admin.POST("/login-history/batch-delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleBatchDeleteLoginHistory)
	admin.POST("/login-history/delete-all", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAllLoginHistory)
	admin.POST("/notification-logs/batch-delete", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleBatchDeleteNotificationLogs)
	admin.POST("/notification-logs/delete-all", s.requirePlatformPermission(domain.PermPlatformAuditWrite), s.handleDeleteAllNotificationLogs)
	admin.GET("/gateway-policies", s.requirePlatformPermission(domain.PermPlatformGatewayRead), s.handleGatewayPolicies)
	admin.POST("/gateway-policies", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminUpsertGatewayPolicy)
	admin.PUT("/gateway-policies/:id", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminUpsertGatewayPolicy)
	admin.DELETE("/gateway-policies/:id", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminDeleteGatewayPolicy)
	admin.POST("/gateway-policies/simulate", s.requirePlatformPermission(domain.PermPlatformGatewayRead), s.handleAdminSimulateGatewayPolicy)
	admin.GET("/gateway-config", s.requirePlatformPermission(domain.PermPlatformGatewayRead), s.handleAdminGetGatewayConfig)
	admin.PUT("/gateway-config", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminUpdateGatewayConfig)
	admin.POST("/gateway-config/rotate-secret", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminRotateGatewaySecret)
	admin.GET("/api-resources", s.requirePlatformPermission(domain.PermPlatformGatewayRead), s.handleAdminListAPIResources)
	admin.POST("/api-resources", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminUpsertAPIResource)
	admin.PUT("/api-resources/:id", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminUpsertAPIResource)
	admin.DELETE("/api-resources/:id", s.requirePlatformPermission(domain.PermPlatformGatewayWrite), s.handleAdminDeleteAPIResource)
	admin.GET("/scopes", s.requirePlatformPermission(domain.PermPlatformSettingsRead), s.handleAdminScopes)
	admin.POST("/scopes", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleUpsertScope)
	admin.PUT("/scopes/:key", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleUpsertScope)
	admin.DELETE("/scopes/:key", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleDeleteScope)
	admin.GET("/system-settings", s.requirePlatformPermission(domain.PermPlatformSettingsRead), s.handleGetSystemSettings)
	admin.PUT("/system-settings", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleUpdateSystemSettings)
	admin.POST("/system-settings/site-logo", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleUploadSiteLogo)
	admin.POST("/system-settings/test-email", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleSendTestEmail)
	admin.POST("/system-settings/test-sms", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleSendTestSMS)
	admin.POST("/system-settings/test-redis", s.requirePlatformPermission(domain.PermPlatformSettingsWrite), s.handleTestRedis)
	admin.GET("/risk/events", s.requirePlatformPermission(domain.PermPlatformRiskRead), s.handleAdminRiskEvents)
	admin.POST("/risk/events/delete", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminDeleteRiskEvents)
	admin.GET("/risk/account-summaries", s.requirePlatformPermission(domain.PermPlatformRiskRead), s.handleAdminRiskAccountSummaries)
	admin.GET("/risk/stats", s.requirePlatformPermission(domain.PermPlatformRiskRead), s.handleAdminRiskStats)
	admin.POST("/risk/users/:user_id/clear-profile", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminClearUserRiskProfile)
	admin.POST("/risk/users/:user_id/false-positive", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminMarkUserRiskFalsePositive)
	admin.GET("/risk/ip-blacklist", s.requirePlatformPermission(domain.PermPlatformRiskRead), s.handleAdminIPBlacklist)
	admin.POST("/risk/ip-blacklist", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminAddIPBlacklist)
	admin.DELETE("/risk/ip-blacklist", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminRemoveIPBlacklist)
	admin.DELETE("/risk/ip-blacklist/:ip", s.requirePlatformPermission(domain.PermPlatformRiskWrite), s.handleAdminRemoveIPBlacklist)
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
					if _, ok := runtimekv.Default().TryAcquireLease("db_cleanup", 55*time.Second); ok {
						_ = s.services.User.CleanupRuntimeData()
						_ = s.services.User.CleanupExpiredDeletionRequests()
						_ = s.services.Org.CleanupExpiredDeletionRequests()
					}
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

func isLocalDevHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

func (s *Server) allowsLocalhostOrigins() bool {
	allowed := s.allowedOrigins()
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if parsed, err := url.Parse(candidate); err == nil && isLocalDevHost(parsed.Hostname()) {
			return true
		}
	}
	return false
}

func (s *Server) isAllowedOrigin(origin string) bool {
	if strings.TrimSpace(origin) == "" {
		return false
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin.Host == "" {
		return false
	}
	scheme := strings.ToLower(parsedOrigin.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}

	normalizedOrigin := scheme + "://" + strings.ToLower(parsedOrigin.Host)
	for _, allowed := range s.allowedOrigins() {
		if strings.EqualFold(normalizedOrigin, allowed) {
			return true
		}
	}

	if isLocalDevHost(parsedOrigin.Hostname()) && s.allowsLocalhostOrigins() {
		return true
	}

	return false
}

func (s *Server) allowedOrigins() []string {
	frontendBase := strings.TrimSpace(s.cfg.HTTP.FrontendBase)
	publicBase := strings.TrimSpace(s.cfg.HTTP.PublicBase)

	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil {
			if dbFrontend := strings.TrimSpace(settings.FrontendBaseURL); dbFrontend != "" {
				frontendBase = dbFrontend
			}
			if dbPublic := strings.TrimSpace(settings.PublicBaseURL); dbPublic != "" {
				publicBase = dbPublic
			}
		}
	}

	candidates := []string{
		frontendBase,
		publicBase,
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
	if err != nil || parsed.Host == "" {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	origin := scheme + "://" + strings.ToLower(parsed.Host)
	for _, allowed := range s.allowedOrigins() {
		if strings.EqualFold(origin, allowed) {
			return true
		}
	}
	if isLocalDevHost(parsed.Hostname()) && s.allowsLocalhostOrigins() {
		return true
	}
	return false
}

func isMultipartUploadAPIPath(path string) bool {
	p := strings.ToLower(strings.TrimSpace(path))
	return strings.HasSuffix(p, "/avatar") ||
		strings.HasSuffix(p, "/attachments") ||
		strings.HasSuffix(p, "/icon") ||
		strings.HasSuffix(p, "/logo") ||
		strings.Contains(p, "/upload")
}

func isServerToServerGatewayPath(path string) bool {
	p := strings.ToLower(strings.TrimSpace(path))
	return strings.HasPrefix(p, "/api/gateway/") ||
		(strings.HasPrefix(p, "/api/orgs/") && strings.HasSuffix(p, "/gateway/verify"))
}

func (s *Server) guardUnsafeAPIRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch strings.ToUpper(strings.TrimSpace(c.Request.Method)) {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			c.Next()
			return
		}
		path := c.Request.URL.Path
		if isServerToServerGatewayPath(path) {
			c.Next()
			return
		}
		if s.rejectCrossSiteUnsafeRequest(c) {
			return
		}
		if c.Request.ContentLength > 0 && !isMultipartUploadAPIPath(path) {
			ct := strings.ToLower(strings.TrimSpace(c.GetHeader("Content-Type")))
			if !strings.HasPrefix(ct, "application/json") {
				c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{"error": "content-type must be application/json"})
				return
			}
		}
		c.Next()
	}
}

func (s *Server) rejectCrossSiteUnsafeRequest(c *gin.Context) bool {
	switch strings.ToUpper(strings.TrimSpace(c.Request.Method)) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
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

	fetchSite := strings.ToLower(strings.TrimSpace(c.GetHeader("Sec-Fetch-Site")))
	if fetchSite == "same-origin" {
		return false
	}

	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-site request forbidden"})
	return true
}

func (s *Server) requireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.requireInstalled(c) {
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
		if strings.TrimSpace(session.DevicePublicKey) == "" {
			if s.rejectCrossSiteUnsafeRequest(c) {
				return
			}
		}
		c.Set("user", user)
		c.Set("session", session)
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
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil {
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
