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
	SessionInvalidated     bool
}

func (s *OAuthService) Logout(sessionToken, clientID, idTokenHint, postLogoutRedirectURI, state string) (LogoutResult, error) {
	result := LogoutResult{
		PostLogoutRedirectURI: strings.TrimSpace(postLogoutRedirectURI),
		State:                 strings.TrimSpace(state),
	}

	resolvedClientID, hintUserID, err := s.resolveLogoutClientAndSubject(strings.TrimSpace(clientID), strings.TrimSpace(idTokenHint))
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
	} else if strings.TrimSpace(app.ClientID) != "" {
		for _, candidate := range app.PostLogoutRedirectURIs {
			trimmedCandidate := strings.TrimSpace(candidate)
			if trimmedCandidate != "" && logoutRedirectAllowed(app, trimmedCandidate) {
				result.PostLogoutRedirectURI = trimmedCandidate
				break
			}
		}
	}

	sessionToken = strings.TrimSpace(sessionToken)
	if sessionToken == "" {
		return result, nil
	}

	if hintUserID != "" {
		if currentSession, sessErr := s.deps.Store.GetSession(sessionToken); sessErr == nil {
			if strings.TrimSpace(currentSession.UserID) != "" && strings.TrimSpace(currentSession.UserID) != hintUserID {
				// Prevent cross-user CSRF logout: id_token_hint belongs to a different subject than the active browser session.
				return result, nil
			}
		}
	}

	session, invalidated, err := auth.InvalidateSessionAuthStateForClients(s.deps, sessionToken, app.ClientID)
	if err != nil {
		return LogoutResult{}, err
	}
	result.SessionInvalidated = invalidated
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

func (s *OAuthService) userHasActiveConsentForClient(userID, clientID string) bool {
	userID = strings.TrimSpace(userID)
	clientID = strings.TrimSpace(clientID)
	if userID == "" || clientID == "" {
		return false
	}
	if s.isFirstPartyClient(clientID) {
		return true
	}
	for _, consent := range s.deps.Store.ListConsentsByUser(userID) {
		if consent.RevokedAt.IsZero() && strings.TrimSpace(consent.ClientID) == clientID {
			return true
		}
	}
	return false
}

func (s *OAuthService) ResolveAllowedGetSessionLogoutClientID(sessionToken, clientID, idTokenHint, referer string) (string, bool) {
	resolvedClientID, _, err := s.resolveLogoutClientAndSubject(strings.TrimSpace(clientID), strings.TrimSpace(idTokenHint))
	if err != nil {
		return "", false
	}
	refererOrigin := urlOrigin(referer)
	if refererOrigin == "" {
		return "", false
	}
	sessionUserID := ""
	if trimmedSession := strings.TrimSpace(sessionToken); trimmedSession != "" {
		sess, sessErr := s.deps.Store.GetSession(trimmedSession)
		if sessErr != nil || strings.TrimSpace(sess.UserID) == "" {
			return "", false
		}
		sessionUserID = strings.TrimSpace(sess.UserID)
	}
	if resolvedClientID != "" {
		app, err := s.deps.Store.FindAppByClientID(resolvedClientID)
		if err == nil && appAllowsGetSessionLogout(app) && allowedGetSessionLogoutSource(app, refererOrigin) {
			if sessionUserID != "" && !s.userHasActiveConsentForClient(sessionUserID, app.ClientID) {
				return "", false
			}
			return app.ClientID, true
		}
		return "", false
	}

	candidates, err := s.deps.Store.FindAllowedGetLogoutClientsByURI(refererOrigin)
	if err != nil {
		return "", false
	}
	matchedClientID := ""
	for _, app := range candidates {
		if appAllowsGetSessionLogout(app) && allowedGetSessionLogoutSource(app, refererOrigin) {
			if sessionUserID != "" && !s.userHasActiveConsentForClient(sessionUserID, app.ClientID) {
				continue
			}
			if matchedClientID != "" && matchedClientID != app.ClientID {
				return "", false
			}
			matchedClientID = app.ClientID
		}
	}
	return matchedClientID, matchedClientID != ""
}

// ResolveLogoutConfirmContext resolves a safe, whitelist-verified app name and post-logout redirect URI
// for interactive GET logout confirmation without trusting arbitrary external redirect parameters.
func (s *OAuthService) ResolveLogoutConfirmContext(sessionToken, clientID, postLogoutRedirectURI, referer string) (userID, resolvedClientID, appName, verifiedRedirectURI string) {
	if trimmedSession := strings.TrimSpace(sessionToken); trimmedSession != "" {
		if sess, err := s.deps.Store.GetSession(trimmedSession); err == nil {
			userID = strings.TrimSpace(sess.UserID)
		}
	}
	var app domain.ClientApp
	if cid := strings.TrimSpace(clientID); cid != "" {
		if found, err := s.deps.Store.FindAppByClientID(cid); err == nil && found.Status == domain.AppApproved {
			app = found
		}
	} else if refererOrigin := urlOrigin(referer); refererOrigin != "" {
		if candidates, err := s.deps.Store.FindAllowedGetLogoutClientsByURI(refererOrigin); err == nil {
			var matched *domain.ClientApp
			for i := range candidates {
				cand := candidates[i]
				if appAllowsGetSessionLogout(cand) && allowedGetSessionLogoutSource(cand, refererOrigin) {
					if matched != nil && matched.ClientID != cand.ClientID {
						matched = nil
						break
					}
					copied := cand
					matched = &copied
				}
			}
			if matched != nil {
				app = *matched
			}
		}
	}
	if strings.TrimSpace(app.ClientID) == "" {
		return userID, "", "", ""
	}
	resolvedClientID = app.ClientID
	appName = strings.TrimSpace(app.Name)
	requested := strings.TrimSpace(postLogoutRedirectURI)
	if requested != "" && logoutRedirectAllowed(app, requested) {
		verifiedRedirectURI = requested
	} else {
		for _, candidate := range app.PostLogoutRedirectURIs {
			trimmedCandidate := strings.TrimSpace(candidate)
			if trimmedCandidate != "" && logoutRedirectAllowed(app, trimmedCandidate) {
				verifiedRedirectURI = trimmedCandidate
				break
			}
		}
	}
	return userID, resolvedClientID, appName, verifiedRedirectURI
}

func appAllowsGetSessionLogout(app domain.ClientApp) bool {
	return app.Status == domain.AppApproved && app.AllowGetSessionLogout
}

func allowedGetSessionLogoutSource(app domain.ClientApp, refererOrigin string) bool {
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
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	if scheme != "https" && scheme != "http" {
		return ""
	}
	return scheme + "://" + strings.ToLower(parsed.Host)
}

func (s *OAuthService) resolveLogoutClientAndSubject(clientID, idTokenHint string) (string, string, error) {
	clientID = strings.TrimSpace(clientID)
	idTokenHint = strings.TrimSpace(idTokenHint)
	if idTokenHint == "" {
		return clientID, "", nil
	}
	claims, err := s.deps.JWT.Parse(idTokenHint)
	if err != nil {
		return "", "", fmt.Errorf("invalid id_token_hint")
	}
	hintClientID := extractAudience(claims["aud"])
	if hintClientID == "" {
		return "", "", fmt.Errorf("invalid id_token_hint")
	}
	if clientID != "" && clientID != hintClientID {
		return "", "", fmt.Errorf("client_id does not match id_token_hint")
	}
	hintUserID, _ := claims["sub"].(string)
	return hintClientID, strings.TrimSpace(hintUserID), nil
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
