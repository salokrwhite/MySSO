package http

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service"
	"mysso/backend/internal/service/auth"
)

const promptLoginChallengeCookieName = "mysso_prompt_login_ts"

func (s *Server) signPromptLoginTimestamp(unixSec int64) string {
	raw := strconv.FormatInt(unixSec, 10)
	key := append([]byte("prompt_login_ts:"), s.deviceCookieSigningKey()...)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(raw))
	return raw + "." + hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) readPromptLoginStartedAt(c *gin.Context) time.Time {
	cookieVal, err := c.Cookie(promptLoginChallengeCookieName)
	if err != nil || strings.TrimSpace(cookieVal) == "" {
		return time.Time{}
	}
	parts := strings.SplitN(strings.TrimSpace(cookieVal), ".", 2)
	if len(parts) != 2 {
		return time.Time{}
	}
	ts, parseErr := strconv.ParseInt(parts[0], 10, 64)
	if parseErr != nil || ts <= 0 {
		return time.Time{}
	}
	expected := s.signPromptLoginTimestamp(ts)
	if !hmac.Equal([]byte(cookieVal), []byte(expected)) {
		return time.Time{}
	}
	return time.Unix(ts, 0).UTC()
}

func (s *Server) setPromptLoginStartedCookie(c *gin.Context, now time.Time) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(promptLoginChallengeCookieName, s.signPromptLoginTimestamp(now.Unix()), 900, "/", "", s.shouldUseSecureSessionCookie(c), true)
}

func (s *Server) clearPromptLoginStartedCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(promptLoginChallengeCookieName, "", -1, "/", "", s.shouldUseSecureSessionCookie(c), true)
}

func (s *Server) handleAuthorize(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	redirectURI := strings.TrimSpace(c.Query("redirect_uri"))
	state := c.Query("state")
	promptValues := parsePromptValues(c.Query("prompt"))
	canRedirectError := s.canRedirectAuthorizeError(c.Query("client_id"), redirectURI)
	if promptValues["login"] {
		s.setPromptLoginStartedCookie(c, time.Now().UTC().Add(-2*time.Second))
		s.redirectAuthorizeToFrontend(c)
		return
	}
	sessionToken := s.extractSessionToken(c)
	if sessionToken == "" {
		if promptValues["none"] && canRedirectError {
			c.Redirect(http.StatusFound, service.BuildAuthorizeErrorRedirect(redirectURI, "login_required", "end-user authentication required", state))
			return
		}
		s.redirectAuthorizeToFrontend(c)
		return
	}
	_, session, err := s.services.Auth.CurrentUser(sessionToken)
	if err != nil {
		if promptValues["none"] && canRedirectError {
			c.Redirect(http.StatusFound, service.BuildAuthorizeErrorRedirect(redirectURI, "login_required", err.Error(), state))
			return
		}
		s.redirectAuthorizeToFrontend(c)
		return
	}
	if !promptValues["none"] {
		s.redirectAuthorizeToFrontend(c)
		return
	}
	redirectURL, err := s.buildAuthorizeRedirectURL(c, session, authorizeRequest{
		ClientID:            c.Query("client_id"),
		RedirectURI:         c.Query("redirect_uri"),
		ResponseType:        c.Query("response_type"),
		Scope:               c.Query("scope"),
		State:               c.Query("state"),
		Nonce:               c.Query("nonce"),
		CodeChallenge:       c.Query("code_challenge"),
		CodeChallengeMethod: c.Query("code_challenge_method"),
		Prompt:              c.Query("prompt"),
		MaxAge:              c.Query("max_age"),
		ACRValues:           c.Query("acr_values"),
		ConsentAccepted:     false,
	})
	if err != nil {
		if canRedirectError {
			c.Redirect(http.StatusFound, service.BuildAuthorizeErrorRedirect(redirectURI, normalizeAuthorizeError(err.Error()), err.Error(), state))
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, redirectURL)
}

func (s *Server) handleSessionAuthorize(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	session := c.MustGet("session").(domain.Session)
	var req authorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ExpectedActiveOrgID != nil && strings.TrimSpace(*req.ExpectedActiveOrgID) != strings.TrimSpace(session.ActiveOrgID) {
		c.JSON(http.StatusConflict, gin.H{
			"error":         "active identity context changed in another tab, please confirm authorization again",
			"code":          "identity_context_changed",
			"active_org_id": strings.TrimSpace(session.ActiveOrgID),
		})
		return
	}
	redirectURL, err := s.buildAuthorizeRedirectURL(c, session, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if parsePromptValues(req.Prompt)["login"] {
		s.clearPromptLoginStartedCookie(c)
	}
	c.JSON(http.StatusOK, gin.H{"redirect_url": redirectURL})
}

func (s *Server) buildAuthorizeRedirectURL(c *gin.Context, session domain.Session, req authorizeRequest) (string, error) {
	if app, appErr := s.services.Apps.FindAppByClientID(strings.TrimSpace(req.ClientID)); appErr == nil && strings.TrimSpace(app.OrgID) != "" {
		if orgItem, orgErr := s.services.Org.GetOrganization(strings.TrimSpace(app.OrgID)); orgErr == nil && orgItem.Status == domain.OrgStatusActive {
			if userVal, ok := c.Get("user"); ok {
				if user, valid := userVal.(domain.User); valid {
					if lpErr := auth.CheckOrgAccessLoginPolicy(orgItem, user, c.ClientIP(), time.Now().UTC()); lpErr != nil {
						return "", lpErr
					}
				}
			}
		}
	}
	promptStartedAt := s.readPromptLoginStartedAt(c)
	code, err := s.services.OAuth.GenerateAuthorizationCodeWithPromptContext(
		session,
		req.ClientID,
		req.RedirectURI,
		req.ResponseType,
		req.Scope,
		req.State,
		req.Nonce,
		req.CodeChallenge,
		req.CodeChallengeMethod,
		req.Prompt,
		req.MaxAge,
		req.ACRValues,
		req.ConsentAccepted,
		promptStartedAt,
	)
	if err != nil {
		return "", err
	}
	return service.BuildAuthorizeRedirect(strings.TrimSpace(req.RedirectURI), code, strings.TrimSpace(req.State)), nil
}

func (s *Server) canRedirectAuthorizeError(clientID, redirectURI string) bool {
	if s.services == nil || s.services.OAuth == nil {
		return false
	}
	return s.services.OAuth.CanRedirectAuthorizeError(clientID, redirectURI)
}

func (s *Server) handleToken(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	now := time.Now().UTC()
	if ok, retryAfter := s.rateLimiter.allow("ip:oauth_token:"+c.ClientIP(), 120, time.Minute, now); !ok {
		c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many token requests"})
		return
	}
	clientID, clientSecret := oauthClientCredentials(c)
	if clientID != "" && s.services != nil && s.services.OAuth != nil && s.services.OAuth.ClientExists(clientID) {
		if ok, retryAfter := s.rateLimiter.allow("oauth-token:"+c.ClientIP()+":"+clientID, 60, time.Minute, now); !ok {
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many token requests"})
			return
		}
	}
	var (
		result map[string]any
		err    error
	)
	switch c.PostForm("grant_type") {
	case "", "authorization_code":
		result, err = s.services.OAuth.ExchangeAuthorizationCode(
			clientID,
			clientSecret,
			c.PostForm("code"),
			c.PostForm("redirect_uri"),
			c.PostForm("code_verifier"),
		)
	case "refresh_token":
		result, err = s.services.OAuth.ExchangeRefreshTokenWithContext(
			clientID,
			clientSecret,
			c.PostForm("refresh_token"),
			c.ClientIP(),
			c.Request.UserAgent(),
		)
	case "client_credentials":
		result, err = s.services.OAuth.ExchangeClientCredentialsWithContext(
			clientID,
			clientSecret,
			c.PostForm("scope"),
			c.PostForm("audience"),
			c.ClientIP(),
		)
	default:
		err = errors.New("unsupported grant_type")
	}
	if err != nil {
		if errors.Is(err, service.ErrInvalidClientCredentials) {
			c.Header("WWW-Authenticate", `Basic realm="oauth2/token"`)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid client credentials"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleFirstPartyTokenExchange(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	var req firstPartyTokenExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.OAuth.ExchangeFirstPartyAuthorizationCode(req.Code, req.RedirectURI, req.CodeVerifier)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id_token": result["id_token"],
	})
}

func (s *Server) handleRevoke(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	now := time.Now().UTC()
	if ok, retryAfter := s.rateLimiter.allow("ip:oauth_revoke:"+c.ClientIP(), 120, time.Minute, now); !ok {
		c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many revoke requests"})
		return
	}
	clientID, clientSecret := oauthClientCredentials(c)
	if err := s.services.OAuth.RevokeTokenByClientWithIP(clientID, clientSecret, c.PostForm("token"), c.ClientIP()); err != nil {
		if errors.Is(err, service.ErrInvalidClientCredentials) {
			c.Header("WWW-Authenticate", `Basic realm="oauth2/revoke"`)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid client credentials"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK)
}

func (s *Server) handleUserInfo(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	auth := c.GetHeader("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
		return
	}
	info, err := s.services.OAuth.UserInfo(strings.TrimPrefix(auth, "Bearer "))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

func (s *Server) handleOIDCLogout(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	if c.Request.Method == http.MethodPost && s.rejectCrossSiteUnsafeRequest(c) {
		return
	}

	postLogoutRedirectURI := strings.TrimSpace(c.Query("post_logout_redirect_uri"))
	if postLogoutRedirectURI == "" {
		postLogoutRedirectURI = strings.TrimSpace(c.PostForm("post_logout_redirect_uri"))
	}

	clientID := strings.TrimSpace(c.Query("client_id"))
	if clientID == "" {
		clientID = strings.TrimSpace(c.PostForm("client_id"))
	}

	idTokenHint := strings.TrimSpace(c.Query("id_token_hint"))
	if idTokenHint == "" {
		idTokenHint = strings.TrimSpace(c.PostForm("id_token_hint"))
	}

	state := strings.TrimSpace(c.Query("state"))
	if state == "" {
		state = strings.TrimSpace(c.PostForm("state"))
	}

	sessionToken := s.extractSessionToken(c)
	if c.Request.Method == http.MethodGet && strings.TrimSpace(sessionToken) != "" && idTokenHint == "" {
		resolvedClientID, ok := s.services.OAuth.ResolveAllowedGetSessionLogoutClientID(sessionToken, clientID, idTokenHint, postLogoutRedirectURI, c.GetHeader("Referer"))
		if !ok {
			userID, confirmClientID, appName, verifiedRedirect := s.services.OAuth.ResolveLogoutConfirmContext(sessionToken, clientID, postLogoutRedirectURI, c.GetHeader("Referer"))
			if userID != "" {
				c.Redirect(http.StatusFound, s.buildLogoutConfirmURL(logoutConfirmEntry{
					UserID:                userID,
					ClientID:              confirmClientID,
					AppName:               appName,
					PostLogoutRedirectURI: verifiedRedirect,
					State:                 state,
				}))
				return
			}
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "GET logout requires id_token_hint; use POST for browser session logout"})
			return
		}
		if clientID == "" {
			clientID = resolvedClientID
		}
	}

	result, err := s.services.OAuth.Logout(sessionToken, clientID, idTokenHint, postLogoutRedirectURI, state)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if result.SessionInvalidated || strings.TrimSpace(sessionToken) == "" {
		s.clearSessionCookie(c)
	}
	c.Redirect(http.StatusFound, s.buildLogoutBridgeURL(result))
}

func (s *Server) handleIntrospect(c *gin.Context) {
	if !s.requireInstalled(c) {
		return
	}
	now := time.Now().UTC()
	if ok, retryAfter := s.rateLimiter.allow("ip:oauth_introspect:"+c.ClientIP(), 240, time.Minute, now); !ok {
		c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many introspect requests"})
		return
	}
	type request struct {
		Token        string `json:"token" form:"token"`
		ClientID     string `json:"client_id" form:"client_id"`
		ClientSecret string `json:"client_secret" form:"client_secret"`
	}
	var req request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	clientID, clientSecret := oauthClientCredentials(c, req.ClientID, req.ClientSecret)
	if strings.TrimSpace(req.Token) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
		return
	}
	result, err := s.services.OAuth.IntrospectWithIP(clientID, clientSecret, req.Token, c.ClientIP())
	if err != nil {
		if errors.Is(err, service.ErrInvalidClientCredentials) {
			c.Header("WWW-Authenticate", `Basic realm="oauth2/introspect"`)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid client credentials"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func oauthClientCredentials(c *gin.Context, fallback ...string) (string, string) {
	clientID := ""
	clientSecret := ""
	if len(fallback) > 0 {
		clientID = strings.TrimSpace(fallback[0])
	}
	if len(fallback) > 1 {
		clientSecret = strings.TrimSpace(fallback[1])
	}
	if clientID == "" {
		clientID = strings.TrimSpace(c.PostForm("client_id"))
	}
	if clientSecret == "" {
		clientSecret = strings.TrimSpace(c.PostForm("client_secret"))
	}
	if basicClientID, basicClientSecret, ok := c.Request.BasicAuth(); ok {
		clientID = strings.TrimSpace(basicClientID)
		clientSecret = strings.TrimSpace(basicClientSecret)
	}
	return clientID, clientSecret
}

func (s *Server) redirectAuthorizeToFrontend(c *gin.Context) {
	target := s.cfg.HTTP.PublicBase
	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil && strings.TrimSpace(settings.FrontendBaseURL) != "" {
			target = strings.TrimSpace(settings.FrontendBaseURL)
		}
	}
	target = strings.TrimRight(target, "/") + "/authorize"
	u, err := url.Parse(target)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "session token required"})
		return
	}
	u.RawQuery = c.Request.URL.RawQuery
	c.Redirect(http.StatusFound, u.String())
}

type logoutFrontChannelEntry struct {
	URIs                  []string `json:"uris"`
	PostLogoutRedirectURI string   `json:"post_logout_redirect_uri"`
	State                 string   `json:"state"`
}

type logoutConfirmEntry struct {
	UserID                string `json:"user_id"`
	ClientID              string `json:"client_id"`
	AppName               string `json:"app_name"`
	PostLogoutRedirectURI string `json:"post_logout_redirect_uri"`
	State                 string `json:"state"`
}

func (s *Server) storeLogoutConfirmTransaction(entry logoutConfirmEntry) string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	tx := hex.EncodeToString(buf)
	payload, err := json.Marshal(entry)
	if err != nil {
		return ""
	}
	runtimekv.Default().SetEphemeral("logout_confirm", tx, payload, 2*time.Minute)
	return tx
}

func (s *Server) buildLogoutConfirmURL(entry logoutConfirmEntry) string {
	target := strings.TrimRight(s.cfg.HTTP.PublicBase, "/")
	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil && strings.TrimSpace(settings.FrontendBaseURL) != "" {
			target = strings.TrimRight(strings.TrimSpace(settings.FrontendBaseURL), "/")
		}
	}
	u, err := url.Parse(target + "/logout-complete")
	if err != nil {
		return target + "/login"
	}
	query := u.Query()
	if tx := s.storeLogoutConfirmTransaction(entry); tx != "" {
		query.Set("confirm_tx", tx)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func (s *Server) handleGetLogoutConfirm(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	tx := strings.TrimSpace(c.Query("tx"))
	if tx == "" {
		c.JSON(http.StatusOK, gin.H{"valid": false})
		return
	}
	raw, ok := runtimekv.Default().GetEphemeral("logout_confirm", tx)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"valid": false})
		return
	}
	var entry logoutConfirmEntry
	if err := json.Unmarshal(raw, &entry); err != nil || strings.TrimSpace(entry.UserID) == "" || entry.UserID != user.ID {
		c.JSON(http.StatusOK, gin.H{"valid": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":      true,
		"app_name":   entry.AppName,
		"return_url": entry.PostLogoutRedirectURI,
	})
}

func (s *Server) handlePostLogoutConfirm(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	sessionToken := s.extractSessionToken(c)
	var req struct {
		Tx string `json:"tx" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid logout confirmation token"})
		return
	}
	raw, ok := runtimekv.Default().GetAndDeleteEphemeral("logout_confirm", strings.TrimSpace(req.Tx))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logout confirmation expired or invalid"})
		return
	}
	var entry logoutConfirmEntry
	if err := json.Unmarshal(raw, &entry); err != nil || strings.TrimSpace(entry.UserID) == "" || entry.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "logout confirmation user mismatch"})
		return
	}
	result, err := s.services.OAuth.Logout(sessionToken, entry.ClientID, "", entry.PostLogoutRedirectURI, entry.State)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if result.SessionInvalidated || strings.TrimSpace(sessionToken) == "" {
		s.clearSessionCookie(c)
	}
	uris := result.FrontChannelLogoutURIs
	if uris == nil {
		uris = []string{}
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":                    true,
		"uris":                     uris,
		"post_logout_redirect_uri": result.PostLogoutRedirectURI,
		"state":                    result.State,
	})
}

func (s *Server) storeLogoutBridgeTransaction(result service.LogoutResult) string {
	clean := make([]string, 0, len(result.FrontChannelLogoutURIs))
	for _, item := range result.FrontChannelLogoutURIs {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	postRedirect := strings.TrimSpace(result.PostLogoutRedirectURI)
	state := strings.TrimSpace(result.State)
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	tx := hex.EncodeToString(buf)
	payload, err := json.Marshal(logoutFrontChannelEntry{
		URIs:                  clean,
		PostLogoutRedirectURI: postRedirect,
		State:                 state,
	})
	if err != nil {
		return ""
	}
	runtimekv.Default().SetEphemeral("logout_tx", tx, payload, 60*time.Second)
	return tx
}

func (s *Server) handleGetLogoutFrontChannel(c *gin.Context) {
	tx := strings.TrimSpace(c.Query("tx"))
	if tx == "" {
		c.JSON(http.StatusOK, gin.H{"valid": false, "uris": []string{}, "post_logout_redirect_uri": "", "state": ""})
		return
	}
	raw, ok := runtimekv.Default().GetAndDeleteEphemeral("logout_tx", tx)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"valid": false, "uris": []string{}, "post_logout_redirect_uri": "", "state": ""})
		return
	}
	var entry logoutFrontChannelEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		c.JSON(http.StatusOK, gin.H{"valid": false, "uris": []string{}, "post_logout_redirect_uri": "", "state": ""})
		return
	}
	if entry.URIs == nil {
		entry.URIs = []string{}
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":                    true,
		"uris":                     entry.URIs,
		"post_logout_redirect_uri": entry.PostLogoutRedirectURI,
		"state":                    entry.State,
	})
}

func (s *Server) buildLogoutBridgeURL(result service.LogoutResult) string {
	target := strings.TrimRight(s.cfg.HTTP.PublicBase, "/")
	if s.services != nil && s.services.Settings != nil {
		if settings, err := s.services.Settings.GetSystemSettingsReadOnly(); err == nil && settings != nil && strings.TrimSpace(settings.FrontendBaseURL) != "" {
			target = strings.TrimRight(strings.TrimSpace(settings.FrontendBaseURL), "/")
		}
	}
	u, err := url.Parse(target + "/logout-complete")
	if err != nil {
		return target + "/login"
	}
	query := u.Query()
	if tx := s.storeLogoutBridgeTransaction(result); tx != "" {
		query.Set("logout_tx", tx)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func normalizeAuthorizeError(message string) string {
	switch strings.TrimSpace(message) {
	case "login_required", "consent_required", "invalid_request", "invalid_scope", "access_denied", "server_error", "temporarily_unavailable":
		return strings.TrimSpace(message)
	case "scope not allowed":
		return "invalid_scope"
	case "application rejected":
		return "access_denied"
	case "application access restricted", "application access banned":
		return "access_denied"
	case "application not found":
		return "invalid_request"
	default:
		trimmed := strings.TrimSpace(message)
		if strings.HasPrefix(trimmed, "application rejected:") ||
			strings.HasPrefix(trimmed, "application access banned:") ||
			strings.HasPrefix(trimmed, "application access restricted:") {
			return "access_denied"
		}
		return "invalid_request"
	}
}

func parsePromptValues(prompt string) map[string]bool {
	values := map[string]bool{}
	for _, item := range strings.Fields(strings.TrimSpace(prompt)) {
		values[item] = true
	}
	return values
}
