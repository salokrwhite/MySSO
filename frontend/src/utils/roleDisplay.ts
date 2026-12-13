import type { TFunction } from "i18next";

const BUILTIN_ROLE_KEYS: Record<string, string> = {
  platform_super_admin: "platform_super_admin",
  "super administrator": "platform_super_admin",
  platform_security_admin: "platform_security_admin",
  "security & audit administrator": "platform_security_admin",
  platform_app_reviewer: "platform_app_reviewer",
  "application reviewer": "platform_app_reviewer",
  platform_user_operator: "platform_user_operator",
  "user operations administrator": "platform_user_operator",
  org_owner: "org_owner",
  "organization owner": "org_owner",
  org_admin: "org_admin",
  "organization admin": "org_admin",
  org_developer: "org_developer",
  "application developer": "org_developer",
  org_member: "org_member",
  "organization member": "org_member",
};

const PERMISSION_KEYS: Record<string, string> = {
  "*": "all_wildcard",
  "platform:*": "platform_wildcard",
  "platform.dashboard:read": "platform_dashboard_read",
  "platform.users:read": "platform_users_read",
  "platform.users:write": "platform_users_write",
  "platform.apps:read": "platform_apps_read",
  "platform.apps:review": "platform_apps_review",
  "platform.apps:write": "platform_apps_write",
  "platform.orgs:read": "platform_orgs_read",
  "platform.orgs:write": "platform_orgs_write",
  "platform.roles:read": "platform_roles_read",
  "platform.roles:write": "platform_roles_write",
  "platform.risk:read": "platform_risk_read",
  "platform.risk:write": "platform_risk_write",
  "platform.audit:read": "platform_audit_read",
  "platform.send_logs:read": "platform_send_logs_read",
  "platform.settings:read": "platform_settings_read",
  "platform.settings:write": "platform_settings_write",
  "org:*": "org_wildcard",
  "org.overview:read": "org_overview_read",
  "org.members:read": "org_members_read",
  "org.members:write": "org_members_write",
  "org.departments:read": "org_departments_read",
  "org.departments:write": "org_departments_write",
  "org.groups:read": "org_groups_read",
  "org.groups:write": "org_groups_write",
  "org.apps:read": "org_apps_read",
  "org.apps:write": "org_apps_write",
  "org.access:read": "org_access_read",
  "org.access:write": "org_access_write",
  "org.roles:read": "org_roles_read",
  "org.roles:write": "org_roles_write",
  "org.audit:read": "org_audit_read",
  "org.settings:read": "org_settings_read",
  "org.settings:write": "org_settings_write",
};

export function formatBuiltinRoleLabel(
  t: TFunction,
  codeOrName?: string | null,
  fallbackName?: string | null,
): string {
  const candidates = [codeOrName, fallbackName];
  for (const candidate of candidates) {
    const normalized = (candidate || "").trim().toLowerCase();
    if (!normalized) continue;
    const key = BUILTIN_ROLE_KEYS[normalized];
    if (key) {
      return t(`builtinRoles.${key}`, {
        defaultValue: (fallbackName || codeOrName || "").trim(),
      });
    }
  }
  return (fallbackName || codeOrName || "").trim();
}

export function formatPermissionLabel(
  t: TFunction,
  code?: string | null,
  fallbackLabel?: string | null,
): string {
  const trimmed = (code || "").trim();
  if (!trimmed) {
    return (fallbackLabel || "").trim();
  }
  const key = PERMISSION_KEYS[trimmed];
  if (key) {
    return t(`rbacPermissions.${key}`, {
      defaultValue: (fallbackLabel || trimmed).trim(),
    });
  }
  return (fallbackLabel || trimmed).trim();
}

export function formatOrgTypeLabel(t: TFunction, orgType?: string | null): string {
  const trimmed = (orgType || "").trim();
  if (trimmed === "enterprise") {
    return t("orgMeta.typeEnterprise", { defaultValue: "Enterprise" });
  }
  if (trimmed === "personal_workspace") {
    return t("orgMeta.typePersonalWorkspace", {
      defaultValue: "Personal Workspace",
    });
  }
  return trimmed;
}

export function formatOrgStatusLabel(t: TFunction, status?: string | null): string {
  const trimmed = (status || "").trim();
  if (trimmed === "active") {
    return t("orgMeta.statusActive", { defaultValue: "Active" });
  }
  if (trimmed === "disabled") {
    return t("orgMeta.statusDisabled", { defaultValue: "Disabled" });
  }
  return trimmed;
}
