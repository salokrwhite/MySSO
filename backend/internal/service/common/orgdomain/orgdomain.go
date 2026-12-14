package orgdomain

import (
	"encoding/json"
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

const SettingKeyOrgBlockedEmailDomains = "org_blocked_email_domains"

func LoadBlockedEmailDomains(st store.Store) []string {
	values, err := st.GetSettings(SettingKeyOrgBlockedEmailDomains)
	if err != nil {
		return domain.DefaultBlockedOrgEmailDomains()
	}
	raw, exists := values[SettingKeyOrgBlockedEmailDomains]
	if !exists || strings.TrimSpace(raw) == "" {
		return domain.DefaultBlockedOrgEmailDomains()
	}
	var parsed []string
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return domain.DefaultBlockedOrgEmailDomains()
	}
	return parsed
}

func EnsureEmailDomainsUnique(st store.Store, excludeOrgID string, domains []string) error {
	for _, raw := range domains {
		d := strings.ToLower(strings.TrimSpace(raw))
		if d == "" {
			continue
		}
		rec, err := st.GetOrgEmailDomain(d)
		if err == nil && rec.OrgID != excludeOrgID && rec.Status == domain.OrgEmailDomainVerified {
			return fmt.Errorf("email domain %s is already bound to another organization", d)
		}
	}
	return nil
}

func IsDomainVerifiedByOrg(st store.Store, orgID, emailOrDomain string) bool {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return false
	}
	d := strings.ToLower(strings.TrimSpace(emailOrDomain))
	if strings.Contains(d, "@") {
		d = domain.ExtractEmailDomain(d)
	}
	if d == "" {
		return false
	}
	rec, err := st.GetOrgEmailDomain(d)
	return err == nil && rec.OrgID == orgID && rec.Status == domain.OrgEmailDomainVerified
}

func FindActiveOrgByEmailDomain(st store.Store, email string) (domain.Organization, bool) {
	emailDomain := domain.ExtractEmailDomain(email)
	if emailDomain == "" {
		return domain.Organization{}, false
	}
	orgItem, err := st.FindActiveOrgByVerifiedEmailDomain(emailDomain)
	if err != nil {
		return domain.Organization{}, false
	}
	if orgItem.Status != domain.OrgStatusActive {
		return domain.Organization{}, false
	}
	return orgItem, true
}

func IsEmailDomainRestrictedForPlatformRegister(st store.Store, email string) (domain.Organization, bool) {
	orgItem, found := FindActiveOrgByEmailDomain(st, email)
	if !found {
		return domain.Organization{}, false
	}
	if !orgItem.Settings.RestrictEmailDomainPlatformRegister {
		return domain.Organization{}, false
	}
	return orgItem, true
}

func ValidateManagedUserOrgAccess(st store.Store, user domain.User) (domain.Organization, domain.OrgMember, error) {
	if user.AccountType != domain.AccountTypeManaged {
		return domain.Organization{}, domain.OrgMember{}, nil
	}
	homeOrgID := strings.TrimSpace(user.HomeOrgID)
	if homeOrgID == "" {
		return domain.Organization{}, domain.OrgMember{}, fmt.Errorf("managed account has no home organization")
	}
	orgItem, err := st.GetOrganization(homeOrgID)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		return domain.Organization{}, domain.OrgMember{}, fmt.Errorf("organization is disabled or unavailable")
	}
	member, err := st.GetOrgMember(homeOrgID, user.ID)
	if err != nil || member.Status != domain.OrgMemberActive {
		return domain.Organization{}, domain.OrgMember{}, fmt.Errorf("organization membership is suspended or inactive")
	}
	return orgItem, member, nil
}
