package oauth

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
)

func (s *OAuthService) AuthenticateConfidentialClientWithIP(clientID, clientSecret, ip string) (domain.ClientApp, error) {
	return s.authenticateConfidentialClientWithIP(clientID, clientSecret, ip)
}

func (s *OAuthService) ExchangeClientCredentialsWithContext(clientID, clientSecret, rawScope, audience, ip string) (map[string]any, error) {
	app, err := s.authenticateConfidentialClientWithIP(clientID, clientSecret, ip)
	if err != nil {
		return nil, err
	}
	if !app.SupportsGrantType("client_credentials") {
		return nil, fmt.Errorf("unauthorized_client: client_credentials grant is not enabled for this application")
	}
	if strings.TrimSpace(app.OrgID) != "" {
		orgItem, oErr := s.deps.Store.GetOrganization(strings.TrimSpace(app.OrgID))
		if oErr != nil || orgItem.Status != domain.OrgStatusActive {
			return nil, fmt.Errorf("access_denied: organization is not active")
		}
	}

	resolvedAudience := strings.TrimSpace(audience)
	var apiResource *domain.APIResource
	if resolvedAudience != "" {
		allowed := false
		for _, a := range app.AllowedAudiences {
			if strings.TrimSpace(a) == resolvedAudience {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, fmt.Errorf("invalid_target: audience is not authorized for this application")
		}
		res, rErr := s.deps.Store.FindAPIResourceByIdentifier(resolvedAudience)
		if rErr != nil || !res.Enabled {
			return nil, fmt.Errorf("invalid_target: api resource is unavailable")
		}
		// Org apps may only access their own org's API resources or platform-level (org_id == "") resources.
		if res.OrgID != "" && res.OrgID != strings.TrimSpace(app.OrgID) {
			return nil, fmt.Errorf("invalid_target: api resource belongs to another organization")
		}
		apiResource = &res
	} else {
		if len(app.AllowedAudiences) > 0 {
			return nil, fmt.Errorf("invalid_target: audience is required for this application")
		}
		resolvedAudience = strings.TrimSpace(s.deps.Cfg.OIDC.DefaultAudience)
	}

	// Compute allowed scopes: app.Scopes intersected with apiResource.Scopes (if audience specified).
	allowedScopeSet := make(map[string]struct{}, len(app.Scopes))
	for _, sc := range app.Scopes {
		trimmed := strings.TrimSpace(sc)
		if trimmed != "" {
			allowedScopeSet[trimmed] = struct{}{}
		}
	}
	if apiResource != nil && len(apiResource.Scopes) > 0 {
		resSet := make(map[string]struct{}, len(apiResource.Scopes))
		for _, sc := range apiResource.Scopes {
			trimmed := strings.TrimSpace(sc)
			if trimmed != "" {
				resSet[trimmed] = struct{}{}
			}
		}
		for sc := range allowedScopeSet {
			if _, ok := resSet[sc]; !ok {
				delete(allowedScopeSet, sc)
			}
		}
	}

	var requestedScopes []string
	if strings.TrimSpace(rawScope) != "" {
		requestedScopes = authutil.ParseScope(rawScope)
	}
	grantedScopes := make([]string, 0, len(allowedScopeSet))
	if len(requestedScopes) > 0 {
		seen := make(map[string]struct{}, len(requestedScopes))
		for _, sc := range requestedScopes {
			if _, ok := allowedScopeSet[sc]; !ok {
				return nil, fmt.Errorf("invalid_scope: %s", sc)
			}
			if _, dup := seen[sc]; dup {
				continue
			}
			seen[sc] = struct{}{}
			grantedScopes = append(grantedScopes, sc)
		}
	} else {
		seen := make(map[string]struct{}, len(allowedScopeSet))
		for _, sc := range app.Scopes {
			trimmed := strings.TrimSpace(sc)
			if trimmed == "" {
				continue
			}
			if _, dup := seen[trimmed]; dup {
				continue
			}
			if _, ok := allowedScopeSet[trimmed]; ok {
				seen[trimmed] = struct{}{}
				grantedScopes = append(grantedScopes, trimmed)
			}
		}
	}

	accessEpoch := app.AccessEpoch
	if accessEpoch < 1 {
		accessEpoch = 1
	}
	claims := map[string]any{
		"scope":     strings.Join(grantedScopes, " "),
		"azp":       app.ClientID,
		"client_id": app.ClientID,
		"token_use": "client_credentials",
		"gty":       "client_credentials",
		"app_epoch": accessEpoch,
	}
	if strings.TrimSpace(app.OrgID) != "" {
		claims["org_id"] = strings.TrimSpace(app.OrgID)
	}
	subject := "client:" + app.ClientID
	ttl := s.deps.Cfg.OIDC.AccessTokenTTL
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	accessToken, err := s.deps.JWT.Sign(subject, resolvedAudience, ttl, claims)
	if err != nil {
		return nil, err
	}
	s.audit.Record(app.OwnerUserID, domain.RoleUser, "oauth.client_credentials.issued", app.ClientID, map[string]any{
		"org_id":   app.OrgID,
		"audience": resolvedAudience,
		"scope":    strings.Join(grantedScopes, " "),
		"ip":       strings.TrimSpace(ip),
	})
	return map[string]any{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   int(ttl.Seconds()),
		"scope":        strings.Join(grantedScopes, " "),
		"audience":     resolvedAudience,
	}, nil
}
