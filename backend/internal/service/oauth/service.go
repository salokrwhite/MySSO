package oauth

import (
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/scopeutil"
	"mysso/backend/internal/service/rbac"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"strconv"
	"strings"
)

type OAuthService struct {
	deps          *deps.Deps
	audit         *audit.Service
	settings      *settings.Service
	accessControl *accesscontrol.Service
	risk          *riskservice.Service
	rbac          *rbac.Service
	authCache     *gatewayTokenAuthCache
	secretCache   *clientSecretVerifyCache
}

type Service = OAuthService

func New(dependencies *deps.Deps, auditService *audit.Service, settingsService *settings.Service, accessControlService *accesscontrol.Service) *Service {
	return &OAuthService{
		deps:          dependencies,
		audit:         auditService,
		settings:      settingsService,
		accessControl: accessControlService,
		authCache:     newGatewayTokenAuthCache(),
		secretCache:   newClientSecretVerifyCache(),
	}
}

func (s *OAuthService) SetRiskService(riskService *riskservice.Service) {
	s.risk = riskService
}

func (s *OAuthService) SetRBACService(rbacService *rbac.Service) {
	s.rbac = rbacService
}

func (s *OAuthService) attachOrgClaims(claims map[string]any, scopes []string, userID, orgID string) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return
	}
	wantOrg := authutil.Contains(scopes, "org")
	wantGroups := authutil.Contains(scopes, "groups")
	wantRoles := authutil.Contains(scopes, "roles")
	if !wantOrg && !wantGroups && !wantRoles {
		return
	}
	orgItem, orgErr := s.deps.Store.GetOrganization(orgID)
	if orgErr != nil || orgItem.Status != domain.OrgStatusActive {
		return
	}
	if member, err := s.deps.Store.GetOrgMember(orgID, userID); err != nil || member.Status != domain.OrgMemberActive {
		return
	}
	claims["org_id"] = orgItem.ID
	if wantOrg {
		claims["org_slug"] = orgItem.Slug
		claims["org_name"] = orgItem.Name
		if memberDepts, err := s.deps.Store.ListOrgMemberDepartments(orgID, userID); err == nil {
			deptIDs := make([]string, 0, len(memberDepts))
			for _, d := range memberDepts {
				deptIDs = append(deptIDs, d.DepartmentID)
			}
			claims["org_departments"] = deptIDs
		}
	}
	if wantGroups {
		if groups, err := s.deps.Store.ListUserGroupsByOrg(orgID, userID); err == nil {
			groupNames := make([]string, 0, len(groups))
			for _, g := range groups {
				groupNames = append(groupNames, g.Name)
			}
			claims["org_groups"] = groupNames
		}
	}
	if wantRoles && s.rbac != nil {
		roles, _ := s.rbac.ResolveOrgRolesAndPermissions(orgID, userID)
		roleCodes := make([]string, 0, len(roles))
		for _, r := range roles {
			roleCodes = append(roleCodes, r.Code)
		}
		claims["org_roles"] = roleCodes
	}
}

func claimInt(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case float32:
		return int(typed)
	case int:
		return typed
	case int64:
		return int(typed)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return parsed
		}
	}
	return 0
}

func effectiveAuthVersion(version int) int {
	if version <= 0 {
		return 1
	}
	return version
}

func matchesClientSecret(providedSecret, storedSecret string) bool {
	providedSecret = strings.TrimSpace(providedSecret)
	storedSecret = strings.TrimSpace(storedSecret)
	if providedSecret == "" || storedSecret == "" {
		return false
	}
	if security.VerifyPassword(providedSecret, storedSecret) {
		return true
	}
	return false
}

func (s *OAuthService) Discovery() map[string]any {
	base := s.deps.Cfg.HTTP.PublicBase
	return map[string]any{
		"issuer":                                s.deps.Cfg.OIDC.Issuer,
		"authorization_endpoint":                base + "/oauth2/authorize",
		"token_endpoint":                        base + "/oauth2/token",
		"userinfo_endpoint":                     base + "/oauth2/userinfo",
		"revocation_endpoint":                   base + "/oauth2/revoke",
		"end_session_endpoint":                  base + "/oauth2/logout",
		"jwks_uri":                              base + "/.well-known/jwks.json",
		"scopes_supported":                      s.listEnabledScopeKeys(),
		"claims_supported":                      []string{"sub", "iss", "aud", "exp", "iat", "auth_time", "nonce", "acr", "name", "gender", "picture", "locale", "email", "email_verified", "phone", "country", "role"},
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token", "client_credentials"},
		"subject_types_supported":               []string{"public"},
		"frontchannel_logout_supported":         true,
		"frontchannel_logout_session_supported": false,
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post"},
	}
}

func claimString(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case []string:
		if len(typed) > 0 {
			return strings.TrimSpace(typed[0])
		}
	case []any:
		if len(typed) > 0 {
			return claimString(typed[0])
		}
	}
	return ""
}

func (s *OAuthService) verifyAppClientSecret(app domain.ClientApp, providedSecret string) bool {
	if s.secretCache != nil {
		return s.secretCache.verify(app.ClientID, providedSecret, app.ClientSecret)
	}
	return matchesClientSecret(providedSecret, app.ClientSecret)
}

func (s *OAuthService) authenticateConfidentialClientWithIP(clientID, clientSecret, ip string) (domain.ClientApp, error) {
	clientID = strings.TrimSpace(clientID)
	clientSecret = strings.TrimSpace(clientSecret)
	ip = strings.TrimSpace(ip)
	if clientID == "" || clientSecret == "" {
		return domain.ClientApp{}, appurl.ErrInvalidClientCredentials
	}
	limitIdentifier := "oauth_client:" + clientID
	if err := authutil.DefaultAttemptLimiter.Check(limitIdentifier, ip); err != nil {
		return domain.ClientApp{}, appurl.ErrInvalidClientCredentials
	}
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil || app.Status != domain.AppApproved || !s.verifyAppClientSecret(app, clientSecret) {
		_ = authutil.DefaultAttemptLimiter.RecordFailure(limitIdentifier, ip)
		return domain.ClientApp{}, appurl.ErrInvalidClientCredentials
	}
	return app, nil
}

func (s *OAuthService) listEnabledScopeKeys() []string {
	definitions := scopeutil.ListScopeDefinitionsWithFallback(s.deps.Store)
	items := make([]string, 0, len(definitions))
	for _, item := range definitions {
		if item.Enabled {
			items = append(items, item.Key)
		}
	}
	return items
}

func (s *OAuthService) JWKS() map[string]any {
	return s.deps.JWT.JWKS()
}
