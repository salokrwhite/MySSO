package auth

import (
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/loginpolicy"
)

func (s *AuthService) enforceLoginAccessPolicy(user domain.User, targetOrgID, ip string, now time.Time) error {
	// Platform-level IP allowlist & login time window (exempt platform admins to prevent self-lockout).
	if s.settings != nil && user.Role != domain.RoleAdmin {
		if err := loginpolicy.Check(s.settings.GetLoginAccessPolicy(), ip, now); err != nil {
			s.audit.Record(user.ID, user.Role, "auth.login_policy.blocked", user.ID, map[string]any{
				"scope":  "platform",
				"ip":     strings.TrimSpace(ip),
				"reason": err.Error(),
			})
			return err
		}
	}

	// Org-level IP allowlist & login time window for managed accounts or org-targeted logins.
	orgID := strings.TrimSpace(targetOrgID)
	if orgID == "" && user.AccountType == domain.AccountTypeManaged {
		orgID = strings.TrimSpace(user.HomeOrgID)
	}
	if orgID != "" {
		if orgItem, err := s.deps.Store.GetOrganization(orgID); err == nil && orgItem.Status == domain.OrgStatusActive {
			if err := CheckOrgAccessLoginPolicy(orgItem, user, ip, now); err != nil {
				s.audit.Record(user.ID, user.Role, "auth.login_policy.blocked", user.ID, map[string]any{
					"scope":  "organization",
					"org_id": orgItem.ID,
					"ip":     strings.TrimSpace(ip),
					"reason": err.Error(),
				})
				return err
			}
		}
	}
	return nil
}

// CheckOrgAccessLoginPolicy enforces an organization's IP allowlist and login time window.
// Organization owners and platform admins are exempt to prevent administrative self-lockout.
func CheckOrgAccessLoginPolicy(org domain.Organization, user domain.User, ip string, now time.Time) error {
	if user.Role == domain.RoleAdmin || strings.TrimSpace(user.ID) == strings.TrimSpace(org.OwnerUserID) {
		return nil
	}
	return loginpolicy.Check(loginpolicy.Policy{
		IPAllowlist:        org.Settings.LoginIPAllowlist,
		TimeWindowEnabled:  org.Settings.LoginTimeWindowEnabled,
		TimeWindowStart:    org.Settings.LoginTimeWindowStart,
		TimeWindowEnd:      org.Settings.LoginTimeWindowEnd,
		TimeWindowDays:     org.Settings.LoginTimeWindowDays,
		TimeWindowTimezone: org.Settings.LoginTimeWindowTimezone,
	}, ip, now)
}
