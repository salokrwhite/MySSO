package accesscontrol

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/store"
	"strings"
	"time"
)

const (
	ConsentAccessStatusNormal     = "normal"
	ConsentAccessStatusRestricted = "restricted"
	ConsentAccessStatusBanned     = "banned"
)

type Service struct {
	deps  *deps.Deps
	audit *audit.Service
}

func New(dependencies *deps.Deps, auditService *audit.Service) *Service {
	return &Service{deps: dependencies, audit: auditService}
}

type DeveloperGroupView struct {
	domain.DeveloperGroup
	MemberCount   int      `json:"member_count"`
	BoundAppIDs   []string `json:"bound_app_ids"`
	BoundAppCount int      `json:"bound_app_count"`
}

type AppAccessView struct {
	AppID         string   `json:"app_id"`
	ClientID      string   `json:"client_id"`
	Name          string   `json:"name"`
	Status        string   `json:"status"`
	BoundGroupIDs []string `json:"bound_group_ids"`
}

type ManagedUserListResult struct {
	Items    []domain.DeveloperManagedUser
	Total    int
	Page     int
	PageSize int
}

type DeveloperAccessLogListResult struct {
	Items    []domain.DeveloperAccessLog
	Total    int
	Page     int
	PageSize int
}

type managedUserSummary struct {
	UserID           string
	LastAuthorizedAt time.Time
	AuthorizedApps   []domain.DeveloperManagedUserAuthorizedApp
}

const appAccessEpochMultiplier = 1000000

func effectiveAppEpochOffset(epoch int) int {
	if epoch <= 1 {
		return 0
	}
	return (epoch - 1) * appAccessEpochMultiplier
}

func effectiveAppAccessVersion(item domain.AppUserAccessVersion) int {
	if item.Version <= 0 {
		return 1
	}
	return item.Version
}

func (s *Service) GetCurrentLoadedAppAccessVersion(app domain.ClientApp, userID string) int {
	userVer := 1
	if item, err := s.deps.Store.GetAppUserAccessVersion(app.ID, userID); err == nil {
		userVer = effectiveAppAccessVersion(item)
	}
	return effectiveAppEpochOffset(app.AccessEpoch) + userVer
}

func (s *Service) GetCurrentAppAccessVersion(appID, userID string) int {
	epoch := 1
	if app, err := s.deps.Store.GetApp(appID); err == nil && app.AccessEpoch > 1 {
		epoch = app.AccessEpoch
	}
	userVer := 1
	if item, err := s.deps.Store.GetAppUserAccessVersion(appID, userID); err == nil {
		userVer = effectiveAppAccessVersion(item)
	}
	return effectiveAppEpochOffset(epoch) + userVer
}

func (s *Service) isFirstPartyClientID(clientID string) bool {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return false
	}
	values, err := s.deps.Store.GetSettings("oidc_first_party_client_id")
	configured := ""
	if err == nil {
		configured = strings.TrimSpace(values["oidc_first_party_client_id"])
	}
	if configured == "" && s.deps.Cfg != nil {
		configured = strings.TrimSpace(s.deps.Cfg.OIDC.FirstPartyClientID)
	}
	return configured != "" && clientID == configured
}

func (s *Service) EvaluateUserAppAccess(app domain.ClientApp, userID string, now time.Time) (string, string, *time.Time, *time.Time, error) {
	user, userErr := s.deps.Store.GetUser(userID)
	return s.evaluateUserAppAccessWithLoadedUser(app, userID, user, userErr, now)
}

func (s *Service) EvaluateLoadedUserAppAccess(app domain.ClientApp, user domain.User, now time.Time) (string, string, *time.Time, *time.Time, error) {
	return s.evaluateUserAppAccessWithLoadedUser(app, user.ID, user, nil, now)
}

func (s *Service) evaluateUserAppAccessWithLoadedUser(app domain.ClientApp, userID string, user domain.User, userErr error, now time.Time) (string, string, *time.Time, *time.Time, error) {
	orgID := strings.TrimSpace(app.OrgID)
	if userErr == nil && user.AccountType == domain.AccountTypeManaged {
		if _, _, mOrgErr := orgdomain.ValidateManagedUserOrgAccess(s.deps.Store, user); mOrgErr != nil {
			restrictedAt := now
			return ConsentAccessStatusBanned, mOrgErr.Error(), &restrictedAt, nil, nil
		}
		if !user.EmailVerified && !s.isFirstPartyClientID(app.ClientID) {
			if orgID == "" || orgID != strings.TrimSpace(user.HomeOrgID) {
				restrictedAt := now
				return ConsentAccessStatusRestricted, "unverified managed account can only access applications within its home organization", &restrictedAt, nil, nil
			}
		}
	}

	var (
		orgItem   domain.Organization
		member    domain.OrgMember
		memberErr error
	)
	if orgID != "" {
		var orgErr error
		orgItem, orgErr = s.deps.Store.GetOrganization(orgID)
		if orgErr != nil || orgItem.Status != domain.OrgStatusActive {
			restrictedAt := now
			return ConsentAccessStatusRestricted, "organization is disabled or unavailable", &restrictedAt, nil, nil
		}
		member, memberErr = s.deps.Store.GetOrgMember(orgID, userID)
		if memberErr == nil && member.Status == domain.OrgMemberSuspended {
			restrictedAt := member.UpdatedAt
			return ConsentAccessStatusBanned, "organization membership is suspended", &restrictedAt, nil, nil
		}
		if orgItem.Settings.RequireMFA && userErr == nil && !authutil.UserHasMFAOrPasskey(s.deps.Store, user) {
			restrictedAt := now
			return ConsentAccessStatusRestricted, "organization requires multi-factor authentication (MFA) to be enabled", &restrictedAt, nil, nil
		}
		if orgItem.Settings.RestrictAppLoginToOrg && (memberErr != nil || member.Status != domain.OrgMemberActive) {
			restrictedAt := now
			return ConsentAccessStatusRestricted, "only active members of this organization can access this application", &restrictedAt, nil, nil
		}
	}

	if ban, err := s.deps.Store.GetActiveAppUserBan(app.ID, userID, now); err == nil {
		restrictedAt := ban.UpdatedAt
		return ConsentAccessStatusBanned, strings.TrimSpace(ban.Reason), &restrictedAt, ban.ExpiresAt, nil
	} else if err != store.ErrNotFound {
		return "", "", nil, nil, err
	}

	scope := domain.NormalizeAppAccessScope(string(app.AccessScope))
	if scope == domain.AppAccessScopeAllUsers {
		return ConsentAccessStatusNormal, "", nil, nil, nil
	}

	if orgID != "" && (memberErr != nil || member.Status != domain.OrgMemberActive) {
		restrictedAt := now
		return ConsentAccessStatusRestricted, "only active members of this organization can access this application", &restrictedAt, nil, nil
	}

	if scope == domain.AppAccessScopeOrgMembers {
		return ConsentAccessStatusNormal, "", nil, nil, nil
	}

	// restricted_groups: must match at least one bound access control group.
	bindings, err := s.deps.Store.ListAppGroupBindings(app.ID)
	if err != nil {
		return "", "", nil, nil, err
	}
	if len(bindings) == 0 {
		restrictedAt := now
		return ConsentAccessStatusRestricted, "no access control groups are assigned to this application", &restrictedAt, nil, nil
	}

	var groups []domain.DeveloperGroup
	if orgID != "" {
		groups, err = s.deps.Store.ListUserGroupsByOrg(orgID, userID)
	} else {
		groups, err = s.deps.Store.ListUserGroupsByOwner(app.OwnerUserID, userID)
	}
	if err != nil {
		return "", "", nil, nil, err
	}
	groupSet := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		groupSet[group.ID] = struct{}{}
	}
	for _, binding := range bindings {
		if _, ok := groupSet[binding.GroupID]; ok {
			return ConsentAccessStatusNormal, "", nil, nil, nil
		}
	}
	restrictedAt := now
	return ConsentAccessStatusRestricted, "", &restrictedAt, nil, nil
}

func (s *Service) EnsureAppAccessAllowed(clientID, userID string, now time.Time) error {
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil {
		return err
	}
	status, reason, _, _, err := s.EvaluateUserAppAccess(app, userID, now)
	if err != nil {
		return err
	}
	switch status {
	case ConsentAccessStatusBanned:
		if reason != "" {
			return fmt.Errorf("application access banned: %s", reason)
		}
		return fmt.Errorf("application access banned")
	case ConsentAccessStatusRestricted:
		if reason != "" {
			return fmt.Errorf("application access restricted: %s", reason)
		}
		return fmt.Errorf("application access restricted")
	default:
		return nil
	}
}

func (s *Service) EnsureSessionAppAccessAllowed(session domain.Session, clientID string, now time.Time) error {
	app, err := s.deps.Store.FindAppByClientID(clientID)
	if err != nil {
		return err
	}
	status, reason, _, _, err := s.EvaluateUserAppAccess(app, session.UserID, now)
	if err != nil {
		return err
	}
	switch status {
	case ConsentAccessStatusBanned:
		if reason != "" {
			return fmt.Errorf("application access banned: %s", reason)
		}
		return fmt.Errorf("application access banned")
	case ConsentAccessStatusRestricted:
		if reason != "" {
			return fmt.Errorf("application access restricted: %s", reason)
		}
		return fmt.Errorf("application access restricted")
	}
	if orgID := strings.TrimSpace(app.OrgID); orgID != "" {
		if orgItem, orgErr := s.deps.Store.GetOrganization(orgID); orgErr == nil {
			if orgItem.Settings.RequireMFA {
				if user, uErr := s.deps.Store.GetUser(session.UserID); uErr == nil && !authutil.SessionSatisfiesOrgMFA(s.deps.Store, user, session.ACR) {
					return fmt.Errorf("application access restricted: organization requires multi-factor authentication (MFA)")
				}
			}
			if orgItem.Settings.RestrictAppLoginToOrg && strings.TrimSpace(session.ActiveOrgID) != orgID {
				return fmt.Errorf("application access restricted: organization identity is required")
			}
		}
	}
	return nil
}

func (s *Service) DecorateConsents(userID string, items []domain.Consent) []domain.Consent {
	now := time.Now().UTC()
	result := make([]domain.Consent, 0, len(items))
	for _, item := range items {
		app, err := s.deps.Store.FindAppByClientID(item.ClientID)
		if err != nil {
			item.AccessStatus = ConsentAccessStatusRestricted
			result = append(result, item)
			continue
		}
		status, reason, restrictedAt, expiresAt, err := s.EvaluateUserAppAccess(app, userID, now)
		if err == nil {
			item.AccessStatus = status
			item.RestrictionReason = reason
			item.RestrictedAt = restrictedAt
			item.RestrictionExpires = expiresAt
		}
		result = append(result, item)
	}
	return result
}

func (s *Service) assertDeveloperOwnsApp(ownerUserID, appID string) (domain.ClientApp, error) {
	app, err := s.deps.Store.GetApp(appID)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.OwnerUserID != ownerUserID {
		return domain.ClientApp{}, fmt.Errorf("forbidden")
	}
	return app, nil
}

func (s *Service) assertDeveloperOwnsGroups(ownerUserID string, groupIDs []string) error {
	for _, groupID := range groupIDs {
		if strings.TrimSpace(groupID) == "" {
			continue
		}
		group, err := s.deps.Store.GetDeveloperGroup(groupID)
		if err != nil {
			return err
		}
		if group.OwnerUserID != ownerUserID {
			return fmt.Errorf("forbidden")
		}
	}
	return nil
}
