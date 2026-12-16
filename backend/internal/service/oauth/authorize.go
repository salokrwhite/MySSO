package oauth

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
	"strconv"
	"strings"
	"time"
)

func (s *OAuthService) isFirstPartyClient(clientID string) bool {
	if s.settings == nil {
		return false
	}
	fpID, _, _, err := s.settings.GetFirstPartyClientCredentials()
	return err == nil && strings.TrimSpace(fpID) != "" && strings.TrimSpace(clientID) == strings.TrimSpace(fpID)
}

func (s *OAuthService) GenerateAuthorizationCode(session domain.Session, clientID, redirectURI, responseType, scope, state, nonce, challenge, challengeMethod, prompt, maxAge, acrValues string, consentAccepted bool) (string, error) {
	return s.GenerateAuthorizationCodeWithPromptContext(session, clientID, redirectURI, responseType, scope, state, nonce, challenge, challengeMethod, prompt, maxAge, acrValues, consentAccepted, time.Time{})
}

func (s *OAuthService) GenerateAuthorizationCodeWithPromptContext(session domain.Session, clientID, redirectURI, responseType, scope, state, nonce, challenge, challengeMethod, prompt, maxAge, acrValues string, consentAccepted bool, promptLoginStartedAt time.Time) (string, error) {
	if strings.TrimSpace(responseType) != "code" {
		return "", fmt.Errorf("unsupported response_type")
	}
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil {
		return "", fmt.Errorf("application not found")
	}
	if app.Status != domain.AppApproved {
		return "", appApprovalError(app)
	}
	if !authutil.Contains(app.RedirectURIs, redirectURI) {
		return "", fmt.Errorf("redirect_uri mismatch")
	}
	scopes := authutil.ParseScope(scope)
	if !authutil.ContainsAll(app.Scopes, scopes) {
		return "", fmt.Errorf("scope not allowed")
	}
	enabledScopes := s.listEnabledScopeKeys()
	if !authutil.ContainsAll(enabledScopes, scopes) {
		return "", fmt.Errorf("scope not allowed")
	}
	if !authutil.Contains(scopes, "openid") {
		return "", fmt.Errorf("openid scope is required")
	}
	if challenge == "" && strings.TrimSpace(challengeMethod) != "" {
		return "", fmt.Errorf("code_challenge_method requires code_challenge")
	}
	if challenge != "" && strings.TrimSpace(challengeMethod) != "S256" {
		return "", fmt.Errorf("unsupported code_challenge_method")
	}
	if s.isFirstPartyClient(clientID) && (strings.TrimSpace(challenge) == "" || strings.TrimSpace(challengeMethod) != "S256") {
		return "", fmt.Errorf("pkce S256 code_challenge is required")
	}
	promptValues := parsePrompt(prompt)
	if promptValues["none"] && len(promptValues) > 1 {
		return "", fmt.Errorf("prompt none must not be combined with other values")
	}
	if promptValues["login"] {
		if session.AuthenticatedAt.IsZero() {
			return "", fmt.Errorf("login_required")
		}
		if !promptLoginStartedAt.IsZero() {
			if session.AuthenticatedAt.Before(promptLoginStartedAt) {
				return "", fmt.Errorf("login_required")
			}
		} else if time.Since(session.AuthenticatedAt) > 5*time.Minute {
			return "", fmt.Errorf("login_required")
		}
	}
	if err := s.accessControl.EnsureSessionAppAccessAllowed(session, clientID, time.Now().UTC()); err != nil {
		return "", err
	}
	hasConsent := hasActiveConsent(s.deps.Store.ListConsentsByUser(session.UserID), clientID, scopes)
	if promptValues["none"] && !hasConsent {
		return "", fmt.Errorf("consent_required")
	}
	if !promptValues["none"] && !hasConsent && !consentAccepted {
		return "", fmt.Errorf("consent_required")
	}
	if strings.TrimSpace(maxAge) != "" {
		maxAgeSeconds, err := strconv.Atoi(strings.TrimSpace(maxAge))
		if err != nil || maxAgeSeconds < 0 {
			return "", fmt.Errorf("invalid max_age")
		}
		if session.AuthenticatedAt.IsZero() || time.Since(session.AuthenticatedAt) > time.Duration(maxAgeSeconds)*time.Second {
			return "", fmt.Errorf("login_required")
		}
	}
	if !acrValuesSatisfied(session.ACR, acrValues) {
		return "", fmt.Errorf("acr_values_not_satisfied")
	}
	effectiveOrgID := strings.TrimSpace(app.OrgID)
	if effectiveOrgID != "" {
		if orgItem, orgErr := s.deps.Store.GetOrganization(effectiveOrgID); orgErr == nil &&
			!orgItem.Settings.RestrictAppLoginToOrg &&
			app.AccessScope == domain.AppAccessScopeAllUsers {
			if member, mErr := s.deps.Store.GetOrgMember(effectiveOrgID, session.UserID); mErr != nil || member.Status != domain.OrgMemberActive {
				effectiveOrgID = ""
			}
		}
	} else {
		effectiveOrgID = strings.TrimSpace(session.ActiveOrgID)
	}
	code := domain.AuthorizationCode{
		Code:              uuid.NewString(),
		UserID:            session.UserID,
		ClientID:          clientID,
		OrgID:             effectiveOrgID,
		RedirectURI:       redirectURI,
		Scopes:            scopes,
		CodeChallenge:     challenge,
		CodeChallengeMeth: challengeMethod,
		Nonce:             nonce,
		State:             state,
		AuthTime:          session.AuthenticatedAt,
		ACR:               session.ACR,
		ExpiresAt:         time.Now().UTC().Add(s.deps.Cfg.OIDC.AuthorizationCodeTTL),
	}
	if err := s.deps.Store.SaveAuthorizationCode(code); err != nil {
		return "", err
	}

	if !hasConsent {
		consent := domain.Consent{
			ID:        uuid.NewString(),
			UserID:    session.UserID,
			ClientID:  clientID,
			Scopes:    scopes,
			CreatedAt: time.Now().UTC(),
		}
		if err := s.deps.Store.SaveConsent(consent); err != nil {
			return "", err
		}
		s.deps.AppendUserOperationLog(session.UserID, "oauth.consent.grant", consent.ID, map[string]any{
			"client_id": clientID,
			"app_name":  app.Name,
			"scopes":    scopes,
		})
	}
	s.audit.Record(session.UserID, session.Role, "oauth.authorize", clientID, map[string]any{
		"scopes":     scopes,
		"prompt":     prompt,
		"max_age":    maxAge,
		"acr_values": acrValues,
		"acr":        session.ACR,
	})
	return code.Code, nil
}

func (s *OAuthService) CanRedirectAuthorizeError(clientID, redirectURI string) bool {
	clientID = strings.TrimSpace(clientID)
	redirectURI = strings.TrimSpace(redirectURI)
	if clientID == "" || redirectURI == "" {
		return false
	}
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil || app.Status != domain.AppApproved {
		return false
	}
	return authutil.Contains(app.RedirectURIs, redirectURI)
}

func parsePrompt(prompt string) map[string]bool {
	items := map[string]bool{}
	for _, item := range strings.Fields(strings.TrimSpace(prompt)) {
		items[item] = true
	}
	return items
}

func appApprovalError(app domain.ClientApp) error {
	if app.Status == domain.AppDisabled {
		return fmt.Errorf("application disabled")
	}
	if app.Status == domain.AppRejected {
		comment := strings.TrimSpace(app.ReviewComment)
		if comment != "" {
			return fmt.Errorf("application rejected: %s", comment)
		}
		return fmt.Errorf("application rejected")
	}
	return fmt.Errorf("application not approved")
}

func hasActiveConsent(consents []domain.Consent, clientID string, scopes []string) bool {
	for _, consent := range consents {
		if consent.ClientID == clientID && authutil.ContainsAll(consent.Scopes, scopes) {
			return true
		}
	}
	return false
}

func acrValuesSatisfied(sessionACR, acrValues string) bool {
	requested := strings.Fields(strings.TrimSpace(acrValues))
	if len(requested) == 0 {
		return true
	}
	for _, item := range requested {
		if item == sessionACR {
			return true
		}
	}
	return false
}
