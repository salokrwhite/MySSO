import { readIdentityContext, hasPlatformPermission } from "./identitySession";

export type AccountRole = "admin" | "developer" | "user";

export function getRoleHomePath(role: AccountRole) {
  const ctx = readIdentityContext();
  if (ctx) {
    if (ctx.identities.length > 1) {
      return "/select-identity";
    }
    if (ctx.identities.length === 1) {
      return ctx.identities[0].entry_path;
    }
    if (ctx.accountType === "managed") {
      return ctx.homeOrgId ? `/org/${ctx.homeOrgId}/overview` : "/select-identity";
    }
  }
  if (role === "admin") {
    return "/admin";
  }
  return "/me";
}

export function isPathAllowedForRole(path: string, role: AccountRole) {
  if (path === "/select-identity") {
    return true;
  }
  const ctx = readIdentityContext();
  if (path === "/admin" || path.startsWith("/admin/")) {
    if (ctx) {
      return hasPlatformPermission(ctx.platformPermissions);
    }
    return role === "admin";
  }
  if (path.startsWith("/org/")) {
    if (!ctx) {
      return true;
    }
    const parts = path.split("/").filter(Boolean);
    const orgId = parts[1] || "";
    return ctx.organizations.some((item) => item.org_id === orgId);
  }
  if (path === "/me" || path.startsWith("/me/")) {
    if (ctx && ctx.accountType === "managed") {
      return false;
    }
    return true;
  }
  return false;
}

export function resolveRoleAwareRedirect(redirect: string, role: AccountRole) {
  if (!redirect) {
    return getRoleHomePath(role);
  }

  try {
    const url = new URL(redirect, "http://localhost");
    const nextPath = `${url.pathname}${url.search}`;
    if (isPathAllowedForRole(url.pathname, role)) {
      return nextPath;
    }
  } catch {
    if (isPathAllowedForRole(redirect.split("?")[0] || "", role)) {
      return redirect;
    }
  }

  return getRoleHomePath(role);
}
