package rbac

import (
	"slices"
	"strings"

	"mysso/backend/internal/domain"
)

type PermissionMeta struct {
	Code        string `json:"code"`
	Group       string `json:"group"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

func PlatformPermissionCatalog() []PermissionMeta {
	return []PermissionMeta{
		{Code: domain.PermPlatformDashboardRead, Group: "overview", Label: "Dashboard Read", Description: "View platform overview and summary statistics"},
		{Code: domain.PermPlatformUsersRead, Group: "users", Label: "Users Read", Description: "View users, operation logs, and security policies"},
		{Code: domain.PermPlatformUsersWrite, Group: "users", Label: "Users Write", Description: "Create, update, freeze, delete users, and manage user policies"},
		{Code: domain.PermPlatformAppsRead, Group: "apps", Label: "Applications Read", Description: "View OIDC client applications and audit history"},
		{Code: domain.PermPlatformAppsReview, Group: "apps", Label: "Applications Review", Description: "Approve, reject, disable, or enable applications"},
		{Code: domain.PermPlatformAppsWrite, Group: "apps", Label: "Applications Write", Description: "Edit applications, reset secrets, or delete applications"},
		{Code: domain.PermPlatformOrgsRead, Group: "organizations", Label: "Organizations Read", Description: "View all enterprise organizations and workspaces"},
		{Code: domain.PermPlatformOrgsWrite, Group: "organizations", Label: "Organizations Write", Description: "Create, edit, disable, or delete organizations"},
		{Code: domain.PermPlatformRolesRead, Group: "roles", Label: "Roles Read", Description: "View platform roles and administrator role bindings"},
		{Code: domain.PermPlatformRolesWrite, Group: "roles", Label: "Roles Write", Description: "Create, edit, delete platform roles and manage role bindings"},
		{Code: domain.PermPlatformRiskRead, Group: "risk", Label: "Risk Control Read", Description: "View risk accounts, risk events, and IP blacklist"},
		{Code: domain.PermPlatformRiskWrite, Group: "risk", Label: "Risk Control Write", Description: "Manage IP blacklist, risk trust/mitigation, and clear risk events"},
		{Code: domain.PermPlatformAuditRead, Group: "logs", Label: "Audit Logs Read", Description: "View platform audit logs, access logs, operation logs, and login history"},
		{Code: domain.PermPlatformAuditWrite, Group: "logs", Label: "Audit Logs Write", Description: "Delete or purge platform audit logs, access logs, operation logs, login history, and notification logs"},
		{Code: domain.PermPlatformSendLogsRead, Group: "logs", Label: "Send Logs Read", Description: "View email and SMS send logs"},
		{Code: domain.PermPlatformSendLogsWrite, Group: "logs", Label: "Send Logs Write", Description: "Delete or purge email and SMS send logs"},
		{Code: domain.PermPlatformGatewayRead, Group: "gateway", Label: "Gateway Policies Read", Description: "View platform ForwardAuth gateway policies, security config, and run simulations"},
		{Code: domain.PermPlatformGatewayWrite, Group: "gateway", Label: "Gateway Policies Write", Description: "Create, edit, delete platform gateway policies and rotate gateway secrets"},
		{Code: domain.PermPlatformSettingsRead, Group: "settings", Label: "System Settings Read", Description: "View system settings, scopes, SMTP/SMS, and templates"},
		{Code: domain.PermPlatformSettingsWrite, Group: "settings", Label: "System Settings Write", Description: "Modify system settings, scopes, SMTP/SMS, and templates"},
	}
}

func OrgPermissionCatalog() []PermissionMeta {
	return []PermissionMeta{
		{Code: domain.PermOrgOverviewRead, Group: "overview", Label: "Workspace Overview", Description: "View organization overview and summary"},
		{Code: domain.PermOrgMembersRead, Group: "members", Label: "Members Read", Description: "View organization members and invitations"},
		{Code: domain.PermOrgMembersWrite, Group: "members", Label: "Members Write", Description: "Invite members, create managed accounts, reset passwords, and remove members"},
		{Code: domain.PermOrgDepartmentsRead, Group: "departments", Label: "Departments Read", Description: "View organization department tree"},
		{Code: domain.PermOrgDepartmentsWrite, Group: "departments", Label: "Departments Write", Description: "Create, move, edit, and delete departments"},
		{Code: domain.PermOrgGroupsRead, Group: "groups", Label: "User Groups Read", Description: "View custom user groups and memberships"},
		{Code: domain.PermOrgGroupsWrite, Group: "groups", Label: "User Groups Write", Description: "Create, edit, delete custom user groups and manage members"},
		{Code: domain.PermOrgAppsRead, Group: "apps", Label: "Applications Read", Description: "View organization OIDC applications"},
		{Code: domain.PermOrgAppsWrite, Group: "apps", Label: "Applications Write", Description: "Create, edit, reset secrets, and delete organization applications"},
		{Code: domain.PermOrgAccessRead, Group: "access", Label: "App Access Control Read", Description: "View authorized users, app group bindings, and bans"},
		{Code: domain.PermOrgAccessWrite, Group: "access", Label: "App Access Control Write", Description: "Configure app access groups and ban/unban users"},
		{Code: domain.PermOrgRolesRead, Group: "roles", Label: "Org Roles Read", Description: "View organization roles and bindings"},
		{Code: domain.PermOrgRolesWrite, Group: "roles", Label: "Org Roles Write", Description: "Create, edit, delete organization roles and bind to users/groups/departments"},
		{Code: domain.PermOrgAuditRead, Group: "audit", Label: "Org Audit Logs Read", Description: "View organization access and operation logs"},
		{Code: domain.PermOrgGatewayRead, Group: "gateway", Label: "Gateway Policies Read", Description: "View organization ForwardAuth gateway policies and run simulations"},
		{Code: domain.PermOrgGatewayWrite, Group: "gateway", Label: "Gateway Policies Write", Description: "Create, edit, delete organization gateway policies and manage gateway security config"},
		{Code: domain.PermOrgSettingsRead, Group: "settings", Label: "Org Settings Read", Description: "View organization profile and security settings"},
		{Code: domain.PermOrgSettingsWrite, Group: "settings", Label: "Org Settings Write", Description: "Modify organization profile, login policies, and MFA requirements"},
	}
}

func AllPlatformPermissionCodes() []string {
	catalog := PlatformPermissionCatalog()
	out := make([]string, 0, len(catalog))
	for _, item := range catalog {
		out = append(out, item.Code)
	}
	return out
}

func AllOrgPermissionCodes() []string {
	catalog := OrgPermissionCatalog()
	out := make([]string, 0, len(catalog))
	for _, item := range catalog {
		out = append(out, item.Code)
	}
	return out
}

func HasPermission(granted []string, required string) bool {
	required = strings.TrimSpace(required)
	if required == "" {
		return true
	}
	for _, p := range granted {
		if p == required || p == "*" || p == domain.PermPlatformWildcard || p == domain.PermOrgWildcard {
			if p == domain.PermPlatformWildcard && !strings.HasPrefix(required, "platform.") {
				continue
			}
			if p == domain.PermOrgWildcard && !strings.HasPrefix(required, "org.") {
				continue
			}
			return true
		}
	}
	return false
}

func HasAnyPermission(granted []string, required ...string) bool {
	if len(required) == 0 {
		return len(granted) > 0
	}
	for _, req := range required {
		if HasPermission(granted, req) {
			return true
		}
	}
	return false
}

func normalizePermissions(scope domain.RoleScope, perms []string) []string {
	validSet := map[string]struct{}{}
	if scope == domain.RoleScopePlatform {
		validSet[domain.PermPlatformWildcard] = struct{}{}
		for _, c := range AllPlatformPermissionCodes() {
			validSet[c] = struct{}{}
		}
	} else {
		validSet[domain.PermOrgWildcard] = struct{}{}
		for _, c := range AllOrgPermissionCodes() {
			validSet[c] = struct{}{}
		}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if _, ok := validSet[p]; !ok {
			continue
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}
