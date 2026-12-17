package org

import (
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/rbac"
)

func hasAllDelegableSectionReadPerms(perms []string) bool {
	return rbac.HasPermission(perms, domain.PermOrgAppsRead) &&
		rbac.HasPermission(perms, domain.PermOrgGroupsRead) &&
		rbac.HasPermission(perms, domain.PermOrgAuditRead)
}

func (s *Service) ListUserOrgSummaries(userID string) ([]domain.UserOrgSummary, error) {
	orgs, err := s.store.ListOrganizationsByUser(userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.UserOrgSummary, 0, len(orgs))
	for _, o := range orgs {
		roles, perms := s.rbac.ResolveOrgRolesAndPermissions(o.ID, userID)
		roleCodes := make([]string, 0, len(roles))
		roleNames := make([]string, 0, len(roles))
		for _, r := range roles {
			roleCodes = append(roleCodes, r.Code)
			roleNames = append(roleNames, r.Name)
		}
		member, _ := s.store.GetOrgMember(o.ID, userID)
		memberStatus := member.Status
		if memberStatus == "" {
			memberStatus = domain.OrgMemberActive
		}
		effectivePerms := perms
		hasDelegatedApps := false
		hasDelegatedGroups := false
		if memberStatus != domain.OrgMemberActive {
			effectivePerms = []string{}
		} else if !hasAllDelegableSectionReadPerms(effectivePerms) {
			if delegations, dErr := s.store.ListUserOrgResourceDelegations(o.ID, userID); dErr == nil {
				for _, d := range delegations {
					switch d.ResourceType {
					case domain.OrgResourceTypeApp:
						hasDelegatedApps = true
					case domain.OrgResourceTypeGroup:
						hasDelegatedGroups = true
					}
				}
			}
		}
		out = append(out, domain.UserOrgSummary{
			OrgID:              o.ID,
			Slug:               o.Slug,
			Name:               o.Name,
			LogoURL:            o.LogoURL,
			OrgType:            o.OrgType,
			MemberStatus:       memberStatus,
			MemberTitle:        member.Title,
			Roles:              roleCodes,
			RoleNames:          roleNames,
			Permissions:        effectivePerms,
			HasDelegatedApps:   hasDelegatedApps,
			HasDelegatedGroups: hasDelegatedGroups,
		})
	}
	return out, nil
}

func (s *Service) BuildUserIdentities(user domain.User) ([]domain.IdentityOption, []string, []domain.UserOrgSummary) {
	platformRoles, platformPerms := s.rbac.ResolvePlatformRolesAndPermissions(user)
	orgSummaries, _ := s.ListUserOrgSummaries(user.ID)

	identities := make([]domain.IdentityOption, 0, len(orgSummaries)+2)

	if len(platformPerms) > 0 {
		roleCodes := make([]string, 0, len(platformRoles))
		roleNames := make([]string, 0, len(platformRoles))
		for _, r := range platformRoles {
			roleCodes = append(roleCodes, r.Code)
			roleNames = append(roleNames, r.Name)
		}
		identities = append(identities, domain.IdentityOption{
			Type:        "platform_admin",
			Name:        "Platform Admin Console",
			Roles:       roleCodes,
			RoleNames:   roleNames,
			Permissions: platformPerms,
			EntryPath:   "/admin",
		})
	}

	if user.AccountType != domain.AccountTypeManaged {
		identities = append(identities, domain.IdentityOption{
			Type:      "personal",
			Name:      "Personal Account",
			LogoURL:   strings.TrimSpace(user.AvatarURL),
			EntryPath: "/me",
		})
	}

	for _, orgSummary := range orgSummaries {
		if orgSummary.MemberStatus != domain.OrgMemberActive {
			continue
		}
		identities = append(identities, domain.IdentityOption{
			Type:               "org",
			OrgID:              orgSummary.OrgID,
			OrgSlug:            orgSummary.Slug,
			Name:               orgSummary.Name,
			LogoURL:            orgSummary.LogoURL,
			OrgType:            orgSummary.OrgType,
			Roles:              orgSummary.Roles,
			RoleNames:          orgSummary.RoleNames,
			Permissions:        orgSummary.Permissions,
			HasDelegatedApps:   orgSummary.HasDelegatedApps,
			HasDelegatedGroups: orgSummary.HasDelegatedGroups,
			EntryPath:          fmt.Sprintf("/org/%s/overview", orgSummary.OrgID),
		})
	}

	return identities, platformPerms, orgSummaries
}

func (s *Service) SwitchActiveIdentity(sessionToken string, user domain.User, targetOrgID string) (domain.IdentityOption, error) {
	targetOrgID = strings.TrimSpace(targetOrgID)
	identities, _, _ := s.BuildUserIdentities(user)
	if targetOrgID == "" {
		if user.AccountType == domain.AccountTypeManaged {
			return domain.IdentityOption{}, fmt.Errorf("managed accounts cannot switch to personal identity")
		}
		if err := s.store.UpdateSessionActiveOrg(sessionToken, ""); err != nil {
			return domain.IdentityOption{}, err
		}
		runtimekv.Default().PublishInvalidation("session_token", sessionToken)
		for _, id := range identities {
			if id.Type == "personal" {
				return id, nil
			}
		}
		return domain.IdentityOption{
			Type:      "personal",
			Name:      "Personal Account",
			LogoURL:   strings.TrimSpace(user.AvatarURL),
			EntryPath: "/me",
		}, nil
	}

	if targetOrgID == "platform_admin" {
		for _, id := range identities {
			if id.Type == "platform_admin" {
				if err := s.store.UpdateSessionActiveOrg(sessionToken, ""); err != nil {
					return domain.IdentityOption{}, err
				}
				runtimekv.Default().PublishInvalidation("session_token", sessionToken)
				return id, nil
			}
		}
		return domain.IdentityOption{}, fmt.Errorf("no platform administrator permissions")
	}

	orgItem, err := s.store.GetOrganization(targetOrgID)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		return domain.IdentityOption{}, fmt.Errorf("organization not found or disabled")
	}
	if _, err := s.GetActiveMember(orgItem.ID, user.ID); err != nil {
		return domain.IdentityOption{}, fmt.Errorf("not an active member of this organization")
	}
	sessionACR := ""
	if sess, sErr := s.store.GetSession(sessionToken); sErr == nil {
		sessionACR = sess.ACR
	}
	if ok, reason := authutil.SessionSatisfiesOrgLoginPolicy(orgItem.Settings, sessionACR); !ok {
		return domain.IdentityOption{}, fmt.Errorf("%s", reason)
	}
	if orgItem.Settings.RequireMFA {
		if !authutil.SessionSatisfiesOrgMFA(s.store, user, sessionACR) {
			return domain.IdentityOption{}, fmt.Errorf("organization requires multi-factor authentication (MFA) to be enabled")
		}
	}
	if err := s.store.UpdateSessionActiveOrg(sessionToken, orgItem.ID); err != nil {
		return domain.IdentityOption{}, err
	}
	runtimekv.Default().PublishInvalidation("session_token", sessionToken)
	for _, id := range identities {
		if id.Type == "org" && id.OrgID == orgItem.ID {
			return id, nil
		}
	}
	return domain.IdentityOption{
		Type:      "org",
		OrgID:     orgItem.ID,
		OrgSlug:   orgItem.Slug,
		Name:      orgItem.Name,
		LogoURL:   orgItem.LogoURL,
		OrgType:   orgItem.OrgType,
		EntryPath: fmt.Sprintf("/org/%s/overview", orgItem.ID),
	}, nil
}
