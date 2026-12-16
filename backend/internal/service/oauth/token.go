package oauth

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/store"
	"strings"
	"time"
)

func (s *OAuthService) ClientExists(clientID string) bool {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" || s.deps == nil || s.deps.Store == nil {
		return false
	}
	_, err := s.deps.Store.FindAppByClientID(clientID)
	return err == nil
}

func (s *OAuthService) ExchangeFirstPartyAuthorizationCode(codeValue, redirectURI, verifier string) (map[string]any, error) {
	if strings.TrimSpace(verifier) == "" {
		return nil, fmt.Errorf("code_verifier is required")
	}
	clientID, clientSecret, _, err := s.settings.GetFirstPartyClientCredentials()
	if err != nil {
		return nil, err
	}
	return s.exchangeAuthorizationCode(
		clientID,
		clientSecret,
		codeValue,
		redirectURI,
		verifier,
		false,
	)
}

func (s *OAuthService) ExchangeAuthorizationCode(clientID, clientSecret, codeValue, redirectURI, verifier string) (map[string]any, error) {
	return s.exchangeAuthorizationCode(clientID, clientSecret, codeValue, redirectURI, verifier, true)
}

func (s *OAuthService) exchangeAuthorizationCode(clientID, clientSecret, codeValue, redirectURI, verifier string, issueRefreshToken bool) (map[string]any, error) {
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil {
		return nil, fmt.Errorf("application not found")
	}
	if app.Status != domain.AppApproved {
		return nil, appApprovalError(app)
	}
	if !app.SupportsGrantType("authorization_code") {
		return nil, fmt.Errorf("unauthorized_client: authorization_code grant is not enabled for this application")
	}
	if !s.verifyAppClientSecret(app, clientSecret) {
		return nil, appurl.ErrInvalidClientCredentials
	}
	if s.isFirstPartyClient(clientID) && strings.TrimSpace(verifier) == "" {
		return nil, fmt.Errorf("code_verifier is required")
	}
	code, err := s.deps.Store.ConsumeAuthorizationCode(codeValue, clientID, redirectURI, authutil.DerivePKCEChallenge(verifier))
	if err != nil {
		if err == store.ErrNotFound {
			return nil, fmt.Errorf("invalid code")
		}
		if err == store.ErrAuthorizationCodeUnavailable {
			return nil, fmt.Errorf("authorization code expired or used")
		}
		if err == store.ErrAuthorizationCodeRequestMismatch {
			return nil, fmt.Errorf("authorization request mismatch")
		}
		if err == store.ErrAuthorizationCodePKCEMismatch {
			return nil, fmt.Errorf("pkce verification failed")
		}
		return nil, err
	}
	if s.isFirstPartyClient(clientID) && strings.TrimSpace(code.CodeChallenge) == "" {
		return nil, fmt.Errorf("pkce verification failed")
	}

	user, err := s.deps.Store.GetUser(code.UserID)
	if err != nil {
		return nil, err
	}
	if !authutil.AllowsAuthenticatedAccess(user) {
		return nil, fmt.Errorf("user inactive")
	}
	if err := s.accessControl.EnsureAppAccessAllowed(clientID, user.ID, time.Now().UTC()); err != nil {
		return nil, err
	}
	appAccessVersion := s.accessControl.GetCurrentLoadedAppAccessVersion(app, user.ID)
	idTokenClaims := map[string]any{
		"nonce":     code.Nonce,
		"auth_time": code.AuthTime.Unix(),
		"acr":       code.ACR,
	}
	if authutil.Contains(code.Scopes, "email") {
		idTokenClaims["email"] = user.Email
		idTokenClaims["email_verified"] = user.EmailVerified
	}
	if authutil.Contains(code.Scopes, "phone") {
		idTokenClaims["phone"] = user.Phone
	}
	if authutil.Contains(code.Scopes, "country") {
		idTokenClaims["country"] = user.Country
	}
	s.attachProfileClaims(idTokenClaims, code.Scopes, user)
	if authutil.Contains(code.Scopes, "role") {
		idTokenClaims["role"] = string(user.Role)
	}
	effectiveOrgID := strings.TrimSpace(code.OrgID)
	if effectiveOrgID == "" {
		effectiveOrgID = strings.TrimSpace(app.OrgID)
	}
	s.attachOrgClaims(idTokenClaims, code.Scopes, user.ID, effectiveOrgID)
	accessTokenClaims := map[string]any{
		"scope":   strings.Join(code.Scopes, " "),
		"ver":     effectiveAuthVersion(user.AuthVersion),
		"azp":     clientID,
		"app_ver": appAccessVersion,
	}
	s.attachOrgClaims(accessTokenClaims, code.Scopes, user.ID, effectiveOrgID)
	if authutil.Contains(code.Scopes, "email") {
		accessTokenClaims["email"] = user.Email
		accessTokenClaims["email_verified"] = user.EmailVerified
	}
	if authutil.Contains(code.Scopes, "phone") {
		accessTokenClaims["phone"] = user.Phone
	}
	if authutil.Contains(code.Scopes, "country") {
		accessTokenClaims["country"] = user.Country
	}
	if authutil.Contains(code.Scopes, "role") {
		accessTokenClaims["role"] = string(user.Role)
	}
	accessToken, err := s.deps.JWT.Sign(user.ID, s.deps.Cfg.OIDC.DefaultAudience, s.deps.Cfg.OIDC.AccessTokenTTL, accessTokenClaims)
	if err != nil {
		return nil, err
	}
	idToken, err := s.deps.JWT.Sign(user.ID, clientID, s.deps.Cfg.OIDC.AccessTokenTTL, idTokenClaims)
	if err != nil {
		return nil, err
	}
	response := map[string]any{
		"token_type":   "Bearer",
		"expires_in":   int(s.deps.Cfg.OIDC.AccessTokenTTL.Seconds()),
		"access_token": accessToken,
		"id_token":     idToken,
		"scope":        strings.Join(code.Scopes, " "),
	}
	if issueRefreshToken && app.SupportsGrantType("refresh_token") {
		refreshToken := domain.RefreshToken{
			Token:     "rt_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
			UserID:    user.ID,
			ClientID:  clientID,
			OrgID:     effectiveOrgID,
			Scopes:    code.Scopes,
			AuthTime:  code.AuthTime,
			ACR:       code.ACR,
			CreatedAt: time.Now().UTC(),
			ExpiresAt: time.Now().UTC().Add(s.deps.Cfg.OIDC.RefreshTokenTTL),
		}
		if err := s.deps.Store.SaveRefreshToken(refreshToken); err != nil {
			return nil, err
		}
		response["refresh_token"] = refreshToken.Token
	}
	s.audit.Record(user.ID, user.Role, "oauth.token", clientID, map[string]any{"grant_type": "authorization_code"})

	return response, nil
}

func (s *OAuthService) ExchangeRefreshTokenWithContext(clientID, clientSecret, refreshTokenValue, ip, userAgent string) (map[string]any, error) {
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil {
		return nil, fmt.Errorf("application not found")
	}
	if app.Status != domain.AppApproved {
		return nil, appApprovalError(app)
	}
	if !app.SupportsGrantType("refresh_token") {
		return nil, fmt.Errorf("unauthorized_client: refresh_token grant is not enabled for this application")
	}
	if !s.verifyAppClientSecret(app, clientSecret) {
		return nil, appurl.ErrInvalidClientCredentials
	}
	trimmedTokenValue := strings.TrimSpace(refreshTokenValue)
	existing, getErr := s.deps.Store.GetRefreshToken(trimmedTokenValue)
	if getErr != nil {
		if getErr == store.ErrNotFound {
			return nil, fmt.Errorf("invalid refresh token")
		}
		return nil, getErr
	}
	if existing.ClientID != clientID {
		return nil, fmt.Errorf("refresh token client mismatch")
	}
	if strings.TrimSpace(existing.ReplacedByToken) != "" {
		_ = s.deps.Store.RevokeRefreshTokensByUserClient(existing.UserID, existing.ClientID)
		s.audit.Record(existing.UserID, domain.RoleUser, "oauth.refresh_token.reuse_detected", clientID, map[string]any{
			"refresh_token": existing.Token,
			"ip":            strings.TrimSpace(ip),
		})
		if s.risk != nil {
			s.risk.RecordRefreshTokenReuse(existing.UserID, clientID, ip, userAgent)
		}
		return nil, fmt.Errorf("refresh token reuse detected")
	}
	if existing.Revoked {
		return nil, fmt.Errorf("refresh token revoked")
	}
	now := time.Now().UTC()
	if now.After(existing.ExpiresAt) {
		return nil, fmt.Errorf("refresh token expired")
	}
	user, err := s.deps.Store.GetUser(existing.UserID)
	if err != nil {
		return nil, err
	}
	if !authutil.AllowsAuthenticatedAccess(user) {
		_ = s.deps.Store.RevokeRefreshToken(existing.Token)
		return nil, fmt.Errorf("user inactive")
	}
	if err := s.accessControl.EnsureAppAccessAllowed(clientID, user.ID, now); err != nil {
		return nil, err
	}
	tokenOrgID := strings.TrimSpace(existing.OrgID)
	appOrgID := strings.TrimSpace(app.OrgID)
	policyOrgID := tokenOrgID
	if policyOrgID == "" {
		policyOrgID = appOrgID
	}
	if policyOrgID != "" {
		orgItem, orgErr := s.deps.Store.GetOrganization(policyOrgID)
		if orgErr != nil || orgItem.Status != domain.OrgStatusActive {
			_ = s.deps.Store.RevokeRefreshToken(existing.Token)
			return nil, fmt.Errorf("organization is disabled or unavailable")
		}
		isActiveOrgMember := false
		if member, mErr := s.deps.Store.GetOrgMember(policyOrgID, user.ID); mErr == nil && member.Status == domain.OrgMemberActive {
			isActiveOrgMember = true
		}
		if orgItem.Settings.RequireMFA && (tokenOrgID != "" || isActiveOrgMember) && !authutil.IsMultiFactorOrPasskeyACR(existing.ACR) {
			_ = s.deps.Store.RevokeRefreshToken(existing.Token)
			return nil, fmt.Errorf("organization requires multi-factor authentication (MFA) to be enabled")
		}
		if tokenOrgID != "" {
			member, mErr := s.deps.Store.GetOrgMember(tokenOrgID, user.ID)
			if mErr != nil || member.Status != domain.OrgMemberActive {
				_ = s.deps.Store.RevokeRefreshToken(existing.Token)
				return nil, fmt.Errorf("organization membership is inactive")
			}
			if ok, reason := authutil.SessionSatisfiesOrgLoginPolicy(orgItem.Settings, existing.ACR); !ok {
				_ = s.deps.Store.RevokeRefreshToken(existing.Token)
				return nil, fmt.Errorf("%s", reason)
			}
		}
	}

	nextRefreshToken := domain.RefreshToken{
		Token:     "rt_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
		ClientID:  clientID,
		AuthTime:  existing.AuthTime,
		ACR:       existing.ACR,
		CreatedAt: now,
		ExpiresAt: now.Add(s.deps.Cfg.OIDC.RefreshTokenTTL),
	}
	token, err := s.deps.Store.RotateRefreshToken(trimmedTokenValue, clientID, nextRefreshToken)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, fmt.Errorf("invalid refresh token")
		}
		if err == store.ErrRefreshTokenClientMismatch {
			return nil, fmt.Errorf("refresh token client mismatch")
		}
		if err == store.ErrRefreshTokenReuseDetected {
			_ = s.deps.Store.RevokeRefreshTokensByUserClient(token.UserID, token.ClientID)
			s.audit.Record(token.UserID, domain.RoleUser, "oauth.refresh_token.reuse_detected", clientID, map[string]any{
				"refresh_token": token.Token,
				"ip":            strings.TrimSpace(ip),
			})
			if s.risk != nil {
				s.risk.RecordRefreshTokenReuse(token.UserID, clientID, ip, userAgent)
			}
			return nil, fmt.Errorf("refresh token reuse detected")
		}
		if err == store.ErrRefreshTokenRevoked {
			return nil, fmt.Errorf("refresh token revoked")
		}
		if err == store.ErrRefreshTokenExpired {
			return nil, fmt.Errorf("refresh token expired")
		}
		return nil, err
	}
	nextRefreshToken.UserID = token.UserID
	nextRefreshToken.ClientID = token.ClientID
	nextRefreshToken.OrgID = token.OrgID
	nextRefreshToken.Scopes = token.Scopes
	nextRefreshToken.AuthTime = token.AuthTime
	nextRefreshToken.ACR = token.ACR
	nextRefreshToken.RotatedFrom = token.Token
	appAccessVersion := s.accessControl.GetCurrentLoadedAppAccessVersion(app, user.ID)
	accessTokenClaims := map[string]any{
		"scope":   strings.Join(token.Scopes, " "),
		"ver":     effectiveAuthVersion(user.AuthVersion),
		"azp":     clientID,
		"app_ver": appAccessVersion,
	}
	s.attachOrgClaims(accessTokenClaims, token.Scopes, user.ID, tokenOrgID)
	if authutil.Contains(token.Scopes, "email") {
		accessTokenClaims["email"] = user.Email
		accessTokenClaims["email_verified"] = user.EmailVerified
	}
	if authutil.Contains(token.Scopes, "phone") {
		accessTokenClaims["phone"] = user.Phone
	}
	if authutil.Contains(token.Scopes, "country") {
		accessTokenClaims["country"] = user.Country
	}
	if authutil.Contains(token.Scopes, "role") {
		accessTokenClaims["role"] = string(user.Role)
	}
	accessToken, err := s.deps.JWT.Sign(user.ID, s.deps.Cfg.OIDC.DefaultAudience, s.deps.Cfg.OIDC.AccessTokenTTL, accessTokenClaims)
	if err != nil {
		return nil, err
	}
	authTime := token.AuthTime
	if authTime.IsZero() {
		authTime = token.CreatedAt
	}
	idTokenClaims := map[string]any{
		"auth_time": authTime.Unix(),
	}
	if strings.TrimSpace(token.ACR) != "" {
		idTokenClaims["acr"] = strings.TrimSpace(token.ACR)
	}
	if authutil.Contains(token.Scopes, "email") {
		idTokenClaims["email"] = user.Email
		idTokenClaims["email_verified"] = user.EmailVerified
	}
	if authutil.Contains(token.Scopes, "phone") {
		idTokenClaims["phone"] = user.Phone
	}
	if authutil.Contains(token.Scopes, "country") {
		idTokenClaims["country"] = user.Country
	}
	s.attachProfileClaims(idTokenClaims, token.Scopes, user)
	if authutil.Contains(token.Scopes, "role") {
		idTokenClaims["role"] = string(user.Role)
	}
	s.attachOrgClaims(idTokenClaims, token.Scopes, user.ID, tokenOrgID)
	idToken, err := s.deps.JWT.Sign(user.ID, clientID, s.deps.Cfg.OIDC.AccessTokenTTL, idTokenClaims)
	if err != nil {
		return nil, err
	}
	s.audit.Record(user.ID, user.Role, "oauth.token", clientID, map[string]any{
		"grant_type":    "refresh_token",
		"rotated_from":  token.Token,
		"refresh_token": nextRefreshToken.Token,
	})
	return map[string]any{
		"token_type":    "Bearer",
		"expires_in":    int(s.deps.Cfg.OIDC.AccessTokenTTL.Seconds()),
		"access_token":  accessToken,
		"id_token":      idToken,
		"refresh_token": nextRefreshToken.Token,
		"scope":         strings.Join(token.Scopes, " "),
	}, nil
}

func (s *OAuthService) RevokeTokenByClientWithIP(clientID, clientSecret, token, ip string) error {
	clientID = strings.TrimSpace(clientID)
	token = strings.TrimSpace(token)
	if _, err := s.authenticateConfidentialClientWithIP(clientID, clientSecret, ip); err != nil {
		return err
	}
	if token == "" {
		return nil
	}
	refreshToken, err := s.deps.Store.GetRefreshToken(token)
	if err != nil {
		if err == store.ErrNotFound {
			return nil
		}
		return err
	}
	if refreshToken.ClientID != clientID {
		return nil
	}
	if refreshToken.Revoked {
		return nil
	}
	return s.deps.Store.RevokeRefreshToken(token)
}

func (s *OAuthService) UserInfo(accessToken string) (map[string]any, error) {
	validation, err := s.ValidateAccessTokenForGateway(accessToken, "")
	if err != nil {
		return nil, fmt.Errorf("token expired")
	}
	claims := validation.Claims
	if strings.EqualFold(claimString(claims["token_use"]), "client_credentials") || strings.EqualFold(claimString(claims["gty"]), "client_credentials") {
		return nil, fmt.Errorf("userinfo endpoint requires an end-user access token")
	}
	userID := claimString(claims["sub"])
	user, err := s.deps.Store.GetUser(userID)
	if err != nil || !authutil.AllowsAuthenticatedAccess(user) {
		return nil, fmt.Errorf("token expired")
	}
	scopeString, _ := claims["scope"].(string)
	scopes := authutil.ParseScope(scopeString)
	result := map[string]any{
		"sub": user.ID,
	}
	if authutil.Contains(scopes, "email") {
		result["email"] = user.Email
		result["email_verified"] = user.EmailVerified
	}
	if authutil.Contains(scopes, "phone") {
		result["phone"] = user.Phone
	}
	if authutil.Contains(scopes, "country") {
		result["country"] = user.Country
	}
	s.attachProfileClaims(result, scopes, user)
	if authutil.Contains(scopes, "role") {
		result["role"] = user.Role
	}
	effectiveOrgID := claimString(claims["org_id"])
	if effectiveOrgID == "" {
		if azp := claimString(claims["azp"]); azp != "" {
			if app, appErr := s.deps.Store.FindAppByClientID(azp); appErr == nil {
				effectiveOrgID = strings.TrimSpace(app.OrgID)
			}
		}
	}
	s.attachOrgClaims(result, scopes, user.ID, effectiveOrgID)
	return result, nil
}

func (s *OAuthService) resolvePublicPictureURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		return raw
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		base := strings.TrimRight(strings.TrimSpace(s.deps.Cfg.HTTP.PublicBase), "/")
		if base != "" {
			return base + raw
		}
		return raw
	}
	return ""
}

func (s *OAuthService) attachProfileClaims(target map[string]any, scopes []string, user domain.User) {
	if !authutil.Contains(scopes, "profile") {
		return
	}
	target["name"] = user.DisplayName
	if gender := strings.TrimSpace(user.Gender); gender != "" {
		target["gender"] = gender
	}
	if picture := s.resolvePublicPictureURL(user.AvatarURL); picture != "" {
		target["picture"] = picture
	}
	if locale := strings.TrimSpace(user.PreferredLocale); locale != "" {
		target["locale"] = locale
	}
}

func (s *OAuthService) ValidateAccessTokenClaims(accessToken string) (map[string]any, error) {
	validation, err := s.ValidateAccessTokenForGateway(accessToken, "")
	if err != nil {
		return nil, fmt.Errorf("invalid token")
	}
	return validation.Claims, nil
}

func (s *OAuthService) IntrospectWithIP(clientID, clientSecret, accessToken, ip string) (map[string]any, error) {
	client, err := s.authenticateConfidentialClientWithIP(clientID, clientSecret, ip)
	if err != nil {
		return nil, err
	}
	claims, err := s.ValidateAccessTokenClaims(accessToken)
	if err != nil {
		return map[string]any{"active": false}, nil
	}
	authorizedParty := claimString(claims["azp"])
	if authorizedParty == "" || authorizedParty != client.ClientID {
		return map[string]any{"active": false}, nil
	}
	result := map[string]any{
		"active":     true,
		"token_type": "Bearer",
		"client_id":  authorizedParty,
	}
	if issuer := claimString(claims["iss"]); issuer != "" {
		result["iss"] = issuer
	}
	if subject := claimString(claims["sub"]); subject != "" {
		result["sub"] = subject
	}
	if scope := claimString(claims["scope"]); scope != "" {
		result["scope"] = scope
	}
	if exp, ok := claims["exp"]; ok {
		result["exp"] = exp
	}
	if iat, ok := claims["iat"]; ok {
		result["iat"] = iat
	}
	if audience := claimString(claims["aud"]); audience != "" {
		result["aud"] = audience
	}
	if tokenUse := claimString(claims["token_use"]); tokenUse != "" {
		result["token_use"] = tokenUse
	}
	return result, nil
}

func tokenVersionMatchesUser(claims map[string]any, user domain.User) bool {
	claimVersion := claimInt(claims["ver"])
	if claimVersion <= 0 {
		return false
	}
	return claimVersion == effectiveAuthVersion(user.AuthVersion)
}
