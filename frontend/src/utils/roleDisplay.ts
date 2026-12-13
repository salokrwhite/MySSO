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

const BUILTIN_ROLE_DEFAULT_DESCS: Record<string, string[]> = {
  platform_super_admin: [
    "full access to all platform governance, security, rbac, and organization features.",
    "拥有平台治理、风控安全、角色权限及企业组织管理的全部权限。",
  ],
  platform_security_admin: [
    "manage risk control, ip blacklist, audit logs, and send logs.",
    "管理风控策略、ip 黑名单、审计日志与发信记录。",
  ],
  platform_app_reviewer: [
    "review, approve, reject, or disable oidc client applications.",
    "审核、通过、驳回或禁用 oidc 客户端应用。",
  ],
  platform_user_operator: [
    "inspect users, freeze/unfreeze accounts, and manage user security policies.",
    "查看用户信息、冻结/解冻账号及管理用户安全策略。",
  ],
  org_owner: [
    "full administrative control over the organization, members, roles, apps, and settings.",
    "拥有组织全部管理权限，包括成员、角色、应用及组织设置。",
  ],
  org_admin: [
    "manage members, departments, custom groups, roles, apps, and settings.",
    "管理组织成员、部门、自定义用户组、角色、应用及组织设置。",
  ],
  org_developer: [
    "manage oidc applications, access control groups, and view analytics/audit logs.",
    "管理 oidc 应用、访问控制用户组，并查看统计与审计日志。",
  ],
  org_member: [
    "standard organization member with overview access.",
    "普通组织成员，拥有组织概览查看权限。",
  ],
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
  "org.gateway:read": "org_gateway_read",
  "org.gateway:write": "org_gateway_write",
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

export function formatBuiltinRoleDescription(
  t: TFunction,
  codeOrName?: string | null,
  fallbackDescription?: string | null,
): string {
  const trimmedDesc = (fallbackDescription || "").trim();
  const normalizedCode = (codeOrName || "").trim().toLowerCase();
  const key = BUILTIN_ROLE_KEYS[normalizedCode];
  if (key) {
    const defaults = BUILTIN_ROLE_DEFAULT_DESCS[key] || [];
    if (!trimmedDesc || defaults.includes(trimmedDesc.toLowerCase())) {
      return t(`builtinRoleDescriptions.${key}`, {
        defaultValue: trimmedDesc,
      });
    }
  }
  return trimmedDesc;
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
