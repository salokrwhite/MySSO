package oauth

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/appurl"
	"net/url"
	"strings"
)

type LogoutResult struct {
	PostLogoutRedirectURI  string
	State                  string
	FrontChannelLogoutURIs []string
}

func (s *OAuthService) Logout(sessionToken, clientID, idTokenHint, postLogoutRedirectURI, state string) (LogoutResult, error) {
	result := LogoutResult{
		PostLogoutRedirectURI: strings.TrimSpace(postLogoutRedirectURI),
		State:                 strings.TrimSpace(state),
	}

	resolvedClientID, err := s.resolveLogoutClientID(strings.TrimSpace(clientID), strings.TrimSpace(idTokenHint))
	if err != nil {
		return LogoutResult{}, err
	}

	var app domain.ClientApp
	if resolvedClientID != "" {
		app, err = s.deps.Store.FindAppByClientID(resolvedClientID)
		if err != nil {
			return LogoutResult{}, fmt.Errorf("application not found")
		}
	}

	if result.PostLogoutRedirectURI != "" {
		if strings.TrimSpace(app.ClientID) == "" {
			return LogoutResult{}, fmt.Errorf("client_id or id_token_hint is required when post_logout_redirect_uri is provided")
		}
		if !logoutRedirectAllowed(app, result.PostLogoutRedirectURI) {
			return LogoutResult{}, fmt.Errorf("post_logout_redirect_uri mismatch")
		}
	}

	sessionToken = strings.TrimSpace(sessionToken)
	if sessionToken == "" {
		return result, nil
	}

	session, invalidated, err := auth.InvalidateSessionAuthState(s.deps, sessionToken)
	if err != nil {
		return LogoutResult{}, err
	}
	if !invalidated {
		return result, nil
	}

	result.FrontChannelLogoutURIs = s.buildFrontChannelLogoutURIs(session.UserID, app.ClientID)
	s.audit.Record(session.UserID, session.Role, "oauth.logout", session.UserID, map[string]any{
		"client_id":                 app.ClientID,
		"frontchannel_logout_count": len(result.FrontChannelLogoutURIs),
		"post_logout_redirect_uri":  result.PostLogoutRedirectURI,
	})
	return result, nil
}

func (s *OAuthService) ResolveAllowedGetSessionLogoutClientID(clientID, idTokenHint, postLogoutRedirectURI, referer string) (string, bool) {
	resolvedClientID, err := s.resolveLogoutClientID(strings.TrimSpace(clientID), strings.TrimSpace(idTokenHint))
	if err != nil {
		return "", false
	}
	postLogoutRedirectURI = strings.TrimSpace(postLogoutRedirectURI)
	refererOrigin := urlOrigin(referer)
	if resolvedClientID != "" {
		app, err := s.deps.Store.FindAppByClientID(resolvedClientID)
		if err == nil && appAllowsGetSessionLogout(app) && allowedGetSessionLogoutSource(app, postLogoutRedirectURI, refererOrigin) {
			return app.ClientID, true
		}
		return "", false
	}

	matchedClientID := ""
	for _, app := range s.deps.Store.ListApps() {
		if appAllowsGetSessionLogout(app) && allowedGetSessionLogoutSource(app, postLogoutRedirectURI, refererOrigin) {
			if matchedClientID != "" {
				return "", false
			}
			matchedClientID = app.ClientID
		}
	}
	return matchedClientID, matchedClientID != ""
}

func appAllowsGetSessionLogout(app domain.ClientApp) bool {
	return app.Status == domain.AppApproved && app.AllowGetSessionLogout
}

func allowedGetSessionLogoutSource(app domain.ClientApp, postLogoutRedirectURI, refererOrigin string) bool {
	if strings.TrimSpace(postLogoutRedirectURI) != "" && logoutRedirectAllowed(app, postLogoutRedirectURI) {
		return true
	}
	if refererOrigin == "" {
		return false
	}
	for _, candidate := range append(append([]string{}, app.RedirectURIs...), app.PostLogoutRedirectURIs...) {
		if urlOrigin(candidate) == refererOrigin {
			return true
		}
	}
	return urlOrigin(app.FrontChannelLogoutURI) == refererOrigin
}

func urlOrigin(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host)
}

func (s *OAuthService) resolveLogoutClientID(clientID, idTokenHint string) (string, error) {
	clientID = strings.TrimSpace(clientID)
	idTokenHint = strings.TrimSpace(idTokenHint)
	if idTokenHint == "" {
		return clientID, nil
	}
	claims, err := s.deps.JWT.Parse(idTokenHint)
	if err != nil {
		return "", fmt.Errorf("invalid id_token_hint")
	}
	hintClientID := extractAudience(claims["aud"])
	if hintClientID == "" {
		return "", fmt.Errorf("invalid id_token_hint")
	}
	if clientID != "" && clientID != hintClientID {
		return "", fmt.Errorf("client_id does not match id_token_hint")
	}
	return hintClientID, nil
}

func extractAudience(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case []any:
		for _, item := range typed {
			if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
				return strings.TrimSpace(text)
			}
		}
	case []string:
		for _, item := range typed {
			if strings.TrimSpace(item) != "" {
				return strings.TrimSpace(item)
			}
		}
	}
	return ""
}

func logoutRedirectAllowed(app domain.ClientApp, target string) bool {
	allowed := app.PostLogoutRedirectURIs
	if len(allowed) == 0 {
		allowed = app.RedirectURIs
	}
	for _, candidate := range allowed {
		if strings.TrimSpace(candidate) == strings.TrimSpace(target) {
			return true
		}
	}
	return false
}

func (s *OAuthService) buildFrontChannelLogoutURIs(userID, initiatingClientID string) []string {
	consents := s.deps.Store.ListConsentsByUser(userID)
	clientIDs := map[string]struct{}{}
	for _, consent := range consents {
		if strings.TrimSpace(consent.ClientID) == "" {
			continue
		}
		clientIDs[consent.ClientID] = struct{}{}
	}
	if strings.TrimSpace(initiatingClientID) != "" {
		clientIDs[initiatingClientID] = struct{}{}
	}

	urls := make([]string, 0, len(clientIDs))
	for clientID := range clientIDs {
		app, err := s.deps.Store.FindAppByClientID(clientID)
		if err != nil || app.Status != domain.AppApproved || strings.TrimSpace(app.FrontChannelLogoutURI) == "" {
			continue
		}
		if !appurl.IsSafeFrontChannelLogoutURL(app.FrontChannelLogoutURI, app.RedirectURIs, app.PostLogoutRedirectURIs) {
			continue
		}
		frontChannelURL, err := url.Parse(strings.TrimSpace(app.FrontChannelLogoutURI))
		if err != nil {
			continue
		}
		query := frontChannelURL.Query()
		query.Set("iss", s.deps.Cfg.OIDC.Issuer)
		query.Set("client_id", app.ClientID)
		frontChannelURL.RawQuery = query.Encode()
		urls = append(urls, frontChannelURL.String())
	}
	return urls
}
