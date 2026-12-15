package rbac

import (
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

type Service struct {
	store store.Store
	cache *rbacCache
}

func NewService(st store.Store) *Service {
	return &Service{
		store: st,
		cache: newRBACCache(),
	}
}

func (s *Service) EnsureBuiltinPlatformRoles() error {
	now := time.Now().UTC()
	seeds := []domain.RBACRole{
		{
			ID:          "role_platform_super_admin",
			Scope:       domain.RoleScopePlatform,
			Code:        domain.RoleCodePlatformSuperAdmin,
			Name:        "Super Administrator",
			Description: "Full access to all platform governance, security, RBAC, and organization features.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{domain.PermPlatformWildcard},
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "role_platform_security_admin",
			Scope:       domain.RoleScopePlatform,
			Code:        domain.RoleCodePlatformSecurityAdmin,
			Name:        "Security & Audit Administrator",
			Description: "Manage risk control, IP blacklist, audit logs, and send logs.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformRiskRead,
				domain.PermPlatformRiskWrite,
				domain.PermPlatformAuditRead,
				domain.PermPlatformSendLogsRead,
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:          "role_platform_app_reviewer",
			Scope:       domain.RoleScopePlatform,
			Code:        domain.RoleCodePlatformAppReviewer,
			Name:        "Application Reviewer",
			Description: "Review, approve, reject, or disable OIDC client applications.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformAppsRead,
				domain.PermPlatformAppsReview,
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:          "role_platform_user_operator",
			Scope:       domain.RoleScopePlatform,
			Code:        domain.RoleCodePlatformUserOperator,
			Name:        "User Operations Administrator",
			Description: "Inspect users, freeze/unfreeze accounts, and manage user security policies.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformUsersRead,
				domain.PermPlatformUsersWrite,
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
	createdAny := false
	for _, seed := range seeds {
		if _, err := s.store.FindRoleByCode(domain.RoleScopePlatform, "", seed.Code); err == nil {
			continue
		}
		if err := s.store.CreateRole(seed); err != nil {
			return err
		}
		createdAny = true
	}
	if createdAny {
		s.InvalidatePlatformCache()
	}
	return nil
}

func (s *Service) EnsureBuiltinOrgRoles(orgID string) (ownerRoleID string, memberRoleID string, err error) {
	if _, _, byCode, cErr := s.ListCachedOrgRoles(orgID); cErr == nil {
		if ownerRole, ok1 := byCode[domain.RoleCodeOrgOwner]; ok1 {
			if memberRole, ok2 := byCode[domain.RoleCodeOrgMember]; ok2 {
				_, ok3 := byCode[domain.RoleCodeOrgAdmin]
				_, ok4 := byCode[domain.RoleCodeOrgDeveloper]
				if ok3 && ok4 {
					return ownerRole.ID, memberRole.ID, nil
				}
			}
		}
	}
	now := time.Now().UTC()
	seeds := []domain.RBACRole{
		{
			Scope:       domain.RoleScopeOrg,
			OrgID:       orgID,
			Code:        domain.RoleCodeOrgOwner,
			Name:        "Organization Owner",
			Description: "Full administrative control over the organization, members, roles, apps, and settings.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{domain.PermOrgWildcard},
		},
		{
			Scope:       domain.RoleScopeOrg,
			OrgID:       orgID,
			Code:        domain.RoleCodeOrgAdmin,
			Name:        "Organization Admin",
			Description: "Manage members, departments, custom groups, roles, apps, and settings.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: AllOrgPermissionCodes(),
		},
		{
			Scope:       domain.RoleScopeOrg,
			OrgID:       orgID,
			Code:        domain.RoleCodeOrgDeveloper,
			Name:        "Application Developer",
			Description: "Manage OIDC applications, access control groups, and view analytics/audit logs.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeAll,
			Permissions: []string{
				domain.PermOrgOverviewRead,
				domain.PermOrgAppsRead,
				domain.PermOrgAppsWrite,
				domain.PermOrgGroupsRead,
				domain.PermOrgGroupsWrite,
				domain.PermOrgAccessRead,
				domain.PermOrgAccessWrite,
				domain.PermOrgGatewayRead,
				domain.PermOrgGatewayWrite,
				domain.PermOrgAuditRead,
			},
		},
		{
			Scope:       domain.RoleScopeOrg,
			OrgID:       orgID,
			Code:        domain.RoleCodeOrgMember,
			Name:        "Organization Member",
			Description: "Standard organization member with overview access.",
			IsBuiltin:   true,
			DataScope:   domain.RoleDataScopeSelf,
			Permissions: []string{domain.PermOrgOverviewRead},
		},
	}

	for _, seed := range seeds {
		existing, findErr := s.store.FindRoleByCode(domain.RoleScopeOrg, orgID, seed.Code)
		if findErr == nil {
			if seed.Code == domain.RoleCodeOrgOwner {
				ownerRoleID = existing.ID
			}
			if seed.Code == domain.RoleCodeOrgMember {
				memberRoleID = existing.ID
			}
			continue
		}
		seed.ID = "role_" + uuid.NewString()
		seed.CreatedAt = now
		seed.UpdatedAt = now
		if err := s.store.CreateRole(seed); err != nil {
			return "", "", err
		}
		if seed.Code == domain.RoleCodeOrgOwner {
			ownerRoleID = seed.ID
		}
		if seed.Code == domain.RoleCodeOrgMember {
			memberRoleID = seed.ID
		}
	}
	s.InvalidateOrgCache(orgID)
	return ownerRoleID, memberRoleID, nil
}
