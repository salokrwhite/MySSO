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

func listAllActiveOrgs(st store.Store) []domain.Organization {
	orgs, _, err := st.ListOrganizations(1, 5000, "", string(domain.OrgStatusActive))
	if err != nil {
		return nil
	}
	return orgs
}

func EnsureEmailDomainsUnique(st store.Store, excludeOrgID string, domains []string) error {
	if len(domains) == 0 {
		return nil
	}
	targetSet := make(map[string]struct{}, len(domains))
	for _, d := range domains {
		targetSet[strings.ToLower(strings.TrimSpace(d))] = struct{}{}
	}
	orgs, _, err := st.ListOrganizations(1, 5000, "", "")
	if err != nil {
		return err
	}
	for _, o := range orgs {
		if o.ID == excludeOrgID {
			continue
		}
		for _, existingDomain := range o.Settings.AllowedEmailDomains {
			normalized := strings.ToLower(strings.TrimSpace(existingDomain))
			if _, conflict := targetSet[normalized]; conflict {
				return fmt.Errorf("email domain %s is already bound to another organization", normalized)
			}
		}
	}
	return nil
}

func FindActiveOrgByEmailDomain(st store.Store, email string) (domain.Organization, bool) {
	emailDomain := domain.ExtractEmailDomain(email)
	if emailDomain == "" {
		return domain.Organization{}, false
	}
	for _, o := range listAllActiveOrgs(st) {
		for _, d := range o.Settings.AllowedEmailDomains {
			if strings.EqualFold(strings.TrimSpace(d), emailDomain) {
				return o, true
			}
		}
	}
	return domain.Organization{}, false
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
