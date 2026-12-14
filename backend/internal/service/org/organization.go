package org

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
)

func validateSafeImageAssetURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.HasPrefix(trimmed, "/uploads/") && !strings.HasPrefix(trimmed, "//") && !strings.Contains(trimmed, `\`) && !strings.Contains(trimmed, "..") {
		return trimmed, nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("invalid image url")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("image url must use http or https")
	}
	return trimmed, nil
}

func (s *Service) CreateOrganization(ownerUserID, name, slug, description, logoURL string, orgType domain.OrganizationType) (domain.Organization, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Organization{}, fmt.Errorf("organization name is required")
	}
	safeLogoURL, err := validateSafeImageAssetURL(logoURL)
	if err != nil {
		return domain.Organization{}, err
	}
	owner, err := s.store.GetUser(ownerUserID)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("owner user not found")
	}
	if owner.Status != domain.UserActive {
		return domain.Organization{}, fmt.Errorf("owner user must be active")
	}
	normalizedSlug := sanitizeSlug(slug, name)
	if !slugPattern.MatchString(normalizedSlug) {
		return domain.Organization{}, fmt.Errorf("invalid organization slug")
	}
	if orgType == "" {
		orgType = domain.OrgTypeEnterprise
	}

	now := time.Now().UTC()
	org := domain.Organization{
		ID:          "org_" + uuid.NewString(),
		Slug:        normalizedSlug,
		Name:        name,
		LogoURL:     safeLogoURL,
		Description: strings.TrimSpace(description),
		OrgType:     orgType,
		Status:      domain.OrgStatusActive,
		OwnerUserID: owner.ID,
		Settings:    domain.DefaultOrgSettings(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateOrganization(org); err != nil {
		return domain.Organization{}, err
	}

	ownerRoleID, _, err := s.rbac.EnsureBuiltinOrgRoles(org.ID)
	if err != nil {
		return domain.Organization{}, err
	}

	member := domain.OrgMember{
		ID:        "om_" + uuid.NewString(),
		OrgID:     org.ID,
		UserID:    owner.ID,
		Status:    domain.OrgMemberActive,
		Title:     "Owner",
		JoinedAt:  now,
		UpdatedAt: now,
	}
	if err := s.store.UpsertOrgMember(member); err != nil {
		return domain.Organization{}, err
	}
	if ownerRoleID != "" {
		_, _ = s.rbac.BindRole(rbac.SystemActor(), domain.RoleScopeOrg, org.ID, domain.RoleSubjectUser, owner.ID, ownerRoleID)
	}
	return org, nil
}

func (s *Service) GetOrganization(id string) (domain.Organization, error) {
	return s.store.GetOrganization(id)
}

func (s *Service) ListOrganizations(page, pageSize int, keyword, statusFilter string) ([]domain.Organization, int, error) {
	return s.store.ListOrganizations(page, pageSize, keyword, statusFilter)
}

func (s *Service) UpdateOrganization(orgID, name, slug, description, logoURL string, settings *domain.OrgSettings, status domain.OrganizationStatus) (domain.Organization, error) {
	existing, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	prevStatus := existing.Status
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	if trimmed := strings.TrimSpace(slug); trimmed != "" {
		normalized := sanitizeSlug(trimmed, existing.Name)
		if !slugPattern.MatchString(normalized) {
			return domain.Organization{}, fmt.Errorf("invalid organization slug")
		}
		existing.Slug = normalized
	}
	existing.Description = strings.TrimSpace(description)
	if logoURL != "" {
		safeLogoURL, lErr := validateSafeImageAssetURL(logoURL)
		if lErr != nil {
			return domain.Organization{}, lErr
		}
		existing.LogoURL = safeLogoURL
	}
	if settings != nil {
		if !settings.EnablePasswordLogin && !settings.EnableEmailOTPLogin && !settings.EnablePasskeyLogin {
			return domain.Organization{}, fmt.Errorf("at least one organization login method must remain enabled")
		}
		verifiedDomains, dErr := s.listVerifiedDomainNames(orgID)
		if dErr != nil {
			return domain.Organization{}, dErr
		}
		updatedSettings := *settings
		// AllowedEmailDomains is strictly derived from DNS-verified org_email_domains records.
		updatedSettings.AllowedEmailDomains = verifiedDomains
		if len(verifiedDomains) == 0 {
			updatedSettings.RestrictEmailDomainPlatformRegister = false
		}
		existing.Settings = updatedSettings
	}
	if status == domain.OrgStatusActive || status == domain.OrgStatusDisabled {
		existing.Status = status
	}
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateOrganization(existing); err != nil {
		return domain.Organization{}, err
	}
	if existing.Status == domain.OrgStatusDisabled && prevStatus != domain.OrgStatusDisabled {
		_ = s.store.RevokeRefreshTokensByOrg(orgID)
		_ = s.store.ClearSessionsActiveOrgByOrg(orgID)
	}
	return existing, nil
}

func (s *Service) DeleteOrganization(orgID string) error {
	return s.store.DeleteOrganization(orgID)
}
