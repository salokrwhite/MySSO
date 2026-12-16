package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/loginpolicy"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/rbac"
)

func validateSafeOrgLogoURL(orgID, raw string) (string, error) {
	if strings.TrimSpace(orgID) != "" {
		scopedPrefix := "org-avatar-" + appurl.UploadOwnerScopeToken(orgID) + "__"
		return appurl.ValidateSafeImageAssetURLForOwner(raw, scopedPrefix)
	}
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/uploads/") {
		return "", fmt.Errorf("uploaded image belongs to another scope")
	}
	return appurl.ValidateSafeImageAssetURLForOwner(raw, "org-avatar-")
}

func (s *Service) CreateOrganization(ownerUserID, name, slug, description, logoURL string, orgType domain.OrganizationType) (domain.Organization, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Organization{}, fmt.Errorf("organization name is required")
	}
	safeLogoURL, err := validateSafeOrgLogoURL("", logoURL)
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
	if owner.AccountType == domain.AccountTypeManaged {
		return domain.Organization{}, fmt.Errorf("managed enterprise account cannot own an organization")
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
	cleanupOrg := func() {
		_ = s.store.DeleteOrganization(org.ID)
	}

	ownerRoleID, _, err := s.rbac.EnsureBuiltinOrgRoles(org.ID)
	if err != nil {
		cleanupOrg()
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
		cleanupOrg()
		return domain.Organization{}, err
	}
	if ownerRoleID != "" {
		if _, err := s.rbac.BindRole(rbac.SystemActor(), domain.RoleScopeOrg, org.ID, domain.RoleSubjectUser, owner.ID, ownerRoleID); err != nil {
			cleanupOrg()
			return domain.Organization{}, fmt.Errorf("bind organization owner role: %w", err)
		}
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
	prevSettings := existing.Settings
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
		safeLogoURL, lErr := validateSafeOrgLogoURL(orgID, logoURL)
		if lErr != nil {
			return domain.Organization{}, lErr
		}
		existing.LogoURL = safeLogoURL
	}
	if settings != nil {
		if err := s.validateOrgLoginSettingsAgainstPlatform(prevSettings, *settings); err != nil {
			return domain.Organization{}, err
		}
		verifiedDomains, dErr := s.listVerifiedDomainNames(orgID)
		if dErr != nil {
			return domain.Organization{}, dErr
		}
		updatedSettings := *settings
		if updatedSettings.PasswordMaxAgeDays < 0 {
			updatedSettings.PasswordMaxAgeDays = 0
		}
		if updatedSettings.PasswordMaxAgeDays > 3650 {
			updatedSettings.PasswordMaxAgeDays = 3650
		}
		normOrgPolicy, orgLPErr := loginpolicy.ValidateAndNormalize(loginpolicy.Policy{
			IPAllowlist:        updatedSettings.LoginIPAllowlist,
			TimeWindowEnabled:  updatedSettings.LoginTimeWindowEnabled,
			TimeWindowStart:    updatedSettings.LoginTimeWindowStart,
			TimeWindowEnd:      updatedSettings.LoginTimeWindowEnd,
			TimeWindowDays:     updatedSettings.LoginTimeWindowDays,
			TimeWindowTimezone: updatedSettings.LoginTimeWindowTimezone,
		})
		if orgLPErr != nil {
			return domain.Organization{}, orgLPErr
		}
		updatedSettings.LoginIPAllowlist = normOrgPolicy.IPAllowlist
		updatedSettings.LoginTimeWindowEnabled = normOrgPolicy.TimeWindowEnabled
		updatedSettings.LoginTimeWindowStart = normOrgPolicy.TimeWindowStart
		updatedSettings.LoginTimeWindowEnd = normOrgPolicy.TimeWindowEnd
		updatedSettings.LoginTimeWindowDays = normOrgPolicy.TimeWindowDays
		updatedSettings.LoginTimeWindowTimezone = normOrgPolicy.TimeWindowTimezone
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
	if settings != nil {
		if (!prevSettings.RequireMFA && existing.Settings.RequireMFA) ||
			(!prevSettings.RestrictAppLoginToOrg && existing.Settings.RestrictAppLoginToOrg) {
			_ = s.store.RevokeRefreshTokensByOrg(orgID)
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_org", orgID)
	return existing, nil
}

func (s *Service) validateOrgLoginSettingsAgainstPlatform(prev, next domain.OrgSettings) error {
	values, err := s.store.GetSettings(
		"enable_password_login",
		"enable_magic_link_login",
		"enable_passkey_login",
		"enable_qr_login",
	)
	if err != nil {
		values = map[string]string{}
	}
	platformPassword := authutil.FallbackBoolSetting(values["enable_password_login"], true)
	platformMagic := authutil.FallbackBoolSetting(values["enable_magic_link_login"], appdefaults.DefaultEnableMagicLinkLogin)
	platformPasskey := authutil.FallbackBoolSetting(values["enable_passkey_login"], true)
	platformQR := authutil.FallbackBoolSetting(values["enable_qr_login"], false)

	if next.EnablePasswordLogin && !prev.EnablePasswordLogin && !platformPassword {
		return fmt.Errorf("login method is disabled by platform settings")
	}
	if next.EnableMagicLinkLogin && !prev.EnableMagicLinkLogin && !platformMagic {
		return fmt.Errorf("login method is disabled by platform settings")
	}
	if next.EnablePasskeyLogin && !prev.EnablePasskeyLogin && !platformPasskey {
		return fmt.Errorf("login method is disabled by platform settings")
	}
	if next.EnableQRLogin && !prev.EnableQRLogin && !platformQR {
		return fmt.Errorf("login method is disabled by platform settings")
	}

	effPassword := next.EnablePasswordLogin && platformPassword
	effMagic := next.EnableMagicLinkLogin && platformMagic
	effPasskey := next.EnablePasskeyLogin && platformPasskey
	effQR := next.EnableQRLogin && platformQR

	if !effPassword && !effMagic && !effPasskey && !effQR {
		return fmt.Errorf("at least one organization login method enabled by platform must remain active")
	}
	if (platformPassword || platformMagic) && !effPassword && !effMagic {
		return fmt.Errorf("at least one initial login method (password or magic link) must remain enabled")
	}
	return nil
}

func (s *Service) UpdateOrganizationLogoURL(orgID, logoURL string) (domain.Organization, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.Organization{}, err
	}
	scopedPrefix := "org-avatar-" + appurl.UploadOwnerScopeToken(orgID) + "__"
	safeLogoURL, err := appurl.ValidateSafeImageAssetURLForOwner(logoURL, scopedPrefix)
	if err != nil {
		return domain.Organization{}, err
	}
	existing, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	prevLogoURL := strings.TrimSpace(existing.LogoURL)
	existing.LogoURL = safeLogoURL
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateOrganization(existing); err != nil {
		return domain.Organization{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_org", orgID)
	deletePrefix := scopedPrefix
	if !strings.Contains(prevLogoURL, "__") {
		deletePrefix = "org-avatar-"
	}
	appurl.RemoveReplacedUploadedFileWithPrefix(prevLogoURL, safeLogoURL, deletePrefix)
	return existing, nil
}

func (s *Service) DeleteOrganization(orgID string) error {
	if err := s.store.DeleteOrganization(orgID); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_org", orgID)
	return nil
}
