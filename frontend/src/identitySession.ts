import { api } from "./api/client";
import { readBrowserSessionMeta } from "./authSession";
import { sanitizeInternalPath } from "./utils/safeRedirect";

export const IDENTITY_CONTEXT_UPDATED_EVENT = "mysso:identity-context-updated";

export type AccountType = "personal" | "managed";

export type UserOrgSummary = {
  org_id: string;
  slug: string;
  name: string;
  logo_url: string;
  org_type: "enterprise";
  member_status?: "active" | "suspended";
  member_title?: string;
  roles: string[];
  role_names: string[];
  permissions: string[];
};

export type IdentityOption = {
  type: "personal" | "org" | "platform_admin";
  org_id?: string;
  org_slug?: string;
  name: string;
  logo_url?: string;
  org_type?: "enterprise";
  roles?: string[];
  role_names?: string[];
  permissions?: string[];
  entry_path: string;
};

export type OrgInvitationItem = {
  id: string;
  org_id: string;
  org_name?: string;
  org_slug?: string;
  org_logo_url?: string;
  email: string;
  role_id: string;
  department_id: string;
  token: string;
  status: string;
  expires_at: string;
  created_at: string;
};

export type OrgCreationAttachment = {
  id: string;
  name: string;
  size: number;
  mime_type: string;
};

export type OrgCreationApplication = {
  status: "pending" | "approved" | "rejected";
  org_name: string;
  entity_type: string;
  contact_name: string;
  contact_info: string;
  purpose: string;
  material_note: string;
  attachments?: OrgCreationAttachment[];
  submitted_at: string;
  reviewed_at?: string;
  reviewer_id?: string;
  review_comment?: string;
};

export type UserNotification = {
  id: string;
  user_id: string;
  category: string;
  type: string;
  org_id?: string;
  org_name?: string;
  title?: string;
  body?: string;
  payload_json?: string;
  read_at?: string | null;
  created_at: string;
};

export type StoredIdentityContext = {
  userId: string;
  accountType: AccountType;
  homeOrgId: string;
  canCreateOrg: boolean;
  orgCreationApplication: OrgCreationApplication | null;
  activeOrgId: string;
  platformPermissions: string[];
  organizations: UserOrgSummary[];
  identities: IdentityOption[];
  pendingInvitations: OrgInvitationItem[];
  notifications?: UserNotification[];
  unreadNotificationCount?: number;
};

const IDENTITY_CONTEXT_KEY = "mysso_identity_context";
let inMemoryIdentityContext: StoredIdentityContext | null = null;

function sanitizeContextForStorage(
  ctx: StoredIdentityContext,
): StoredIdentityContext {
  return {
    ...ctx,
    orgCreationApplication: ctx.orgCreationApplication
      ? {
          status: ctx.orgCreationApplication.status,
          org_name: ctx.orgCreationApplication.org_name,
          entity_type: ctx.orgCreationApplication.entity_type,
          contact_name: "",
          contact_info: "",
          purpose: "",
          material_note: "",
          attachments: [],
          submitted_at: ctx.orgCreationApplication.submitted_at,
          reviewed_at: ctx.orgCreationApplication.reviewed_at,
          reviewer_id: ctx.orgCreationApplication.reviewer_id,
          review_comment: ctx.orgCreationApplication.review_comment,
        }
      : null,
    pendingInvitations: (ctx.pendingInvitations || []).map((inv) => ({
      ...inv,
      token: "",
    })),
    notifications: (ctx.notifications || []).map((notif) => ({
      ...notif,
      payload_json: undefined,
    })),
  };
}

function dispatchIdentityContextUpdated() {
  window.dispatchEvent(new CustomEvent(IDENTITY_CONTEXT_UPDATED_EVENT));
  window.dispatchEvent(new CustomEvent("identity-context-updated"));
}

export function readIdentityContext(): StoredIdentityContext | null {
  try {
    const browserMeta = readBrowserSessionMeta();
    if (inMemoryIdentityContext) {
      if (
        browserMeta?.userId &&
        inMemoryIdentityContext.userId &&
        inMemoryIdentityContext.userId !== browserMeta.userId
      ) {
        inMemoryIdentityContext = null;
        sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
        localStorage.removeItem(IDENTITY_CONTEXT_KEY);
        return null;
      }
      return inMemoryIdentityContext;
    }
    // Clean up any legacy localStorage persistence
    localStorage.removeItem(IDENTITY_CONTEXT_KEY);
    const raw = sessionStorage.getItem(IDENTITY_CONTEXT_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as StoredIdentityContext;
    if (
      browserMeta?.userId &&
      parsed?.userId &&
      parsed.userId !== browserMeta.userId
    ) {
      sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

export function persistIdentityContext(ctx: StoredIdentityContext | null) {
  localStorage.removeItem(IDENTITY_CONTEXT_KEY);
  if (!ctx) {
    inMemoryIdentityContext = null;
    sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
    dispatchIdentityContextUpdated();
    return;
  }
  inMemoryIdentityContext = ctx;
  try {
    sessionStorage.setItem(
      IDENTITY_CONTEXT_KEY,
      JSON.stringify(sanitizeContextForStorage(ctx)),
    );
  } catch {
    // ignore storage quota errors
  }
  dispatchIdentityContextUpdated();
}

export function hasPlatformPermission(
  perms: string[] | undefined,
  required?: string,
): boolean {
  if (!perms || perms.length === 0) return false;
  if (!required) return perms.length > 0;
  return (
    perms.includes("platform:*") ||
    perms.includes("*") ||
    perms.includes(required)
  );
}

export function hasOrgPermission(
  perms: string[] | undefined,
  required?: string,
): boolean {
  if (!perms || perms.length === 0) return false;
  if (!required) return perms.length > 0;
  return (
    perms.includes("org:*") || perms.includes("*") || perms.includes(required)
  );
}

export type MeIdentityResponse = {
  user: {
    id: string;
    email: string;
    display_name: string;
    role: "admin" | "developer" | "user";
    account_type?: AccountType;
    home_org_id?: string;
    can_create_org?: boolean;
    org_creation_application?: OrgCreationApplication | null;
  };
  can_create_org?: boolean;
  org_creation_application?: OrgCreationApplication | null;
  active_org_id?: string;
  platform_permissions?: string[];
  organizations?: UserOrgSummary[];
  identities?: IdentityOption[];
  pending_invitations?: OrgInvitationItem[];
  notifications?: UserNotification[];
  unread_notification_count?: number;
};

export async function fetchAndSyncIdentityContext(): Promise<StoredIdentityContext> {
  const res = await api<MeIdentityResponse>("/me");
  const ctx: StoredIdentityContext = {
    userId: res.user?.id || "",
    accountType: res.user?.account_type || "personal",
    homeOrgId: res.user?.home_org_id || "",
    canCreateOrg: Boolean(res.can_create_org ?? res.user?.can_create_org),
    orgCreationApplication:
      res.org_creation_application ?? res.user?.org_creation_application ?? null,
    activeOrgId: res.active_org_id || "",
    platformPermissions: res.platform_permissions || [],
    organizations: res.organizations || [],
    identities: res.identities || [],
    pendingInvitations: res.pending_invitations || [],
    notifications: res.notifications || [],
    unreadNotificationCount: res.unread_notification_count ?? 0,
  };
  persistIdentityContext(ctx);
  return ctx;
}

export async function switchActiveIdentity(
  targetOrgId: string,
): Promise<IdentityOption> {
  const res = await api<{ identity: IdentityOption; active_org_id: string }>(
    "/me/switch-identity",
    {
      method: "POST",
      body: JSON.stringify({ org_id: targetOrgId }),
    },
  );
  const current = readIdentityContext();
  if (current) {
    persistIdentityContext({
      ...current,
      activeOrgId: res.active_org_id || "",
    });
  }
  return res.identity;
}

export function resolvePostLoginPath(
  ctx: StoredIdentityContext,
  requestedOrgSlugOrId?: string,
): string {
  const requested = (requestedOrgSlugOrId || "").trim().toLowerCase();
  if (requested) {
    const matched = ctx.identities.find(
      (item) =>
        item.type === "org" &&
        (item.org_id?.toLowerCase() === requested ||
          item.org_slug?.toLowerCase() === requested),
    );
    if (matched) {
      return matched.entry_path;
    }
  }
  const activeOrgId = (ctx.activeOrgId || "").trim();
  if (activeOrgId) {
    const matchedActive = ctx.identities.find(
      (item) => item.type === "org" && item.org_id === activeOrgId,
    );
    if (matchedActive) {
      return matchedActive.entry_path;
    }
  }
  if (ctx.identities.length > 1) {
    return "/select-identity";
  }
  if (ctx.identities.length === 1) {
    return ctx.identities[0].entry_path;
  }
  if (ctx.accountType === "managed") {
    return ctx.homeOrgId ? `/org/${ctx.homeOrgId}/overview` : "/select-identity";
  }
  return "/me";
}

export function resolvePostLoginDestination(
  ctx: StoredIdentityContext,
  options?: {
    redirect?: string;
    requestedOrg?: string;
  },
): string {
  const safeRedirect = sanitizeInternalPath(options?.redirect, "");
  const requestedOrg = options?.requestedOrg || "";
  if ((ctx.activeOrgId || "").trim()) {
    return resolvePostLoginPath(ctx, requestedOrg);
  }
  if (safeRedirect) {
    let pathname = safeRedirect.split("?")[0] || "";
    try {
      pathname = new URL(safeRedirect, "http://localhost").pathname;
    } catch {
      pathname = "";
    }
    if (pathname === "/admin" || pathname.startsWith("/admin/")) {
      if (hasPlatformPermission(ctx.platformPermissions)) {
        return safeRedirect;
      }
    } else if (pathname.startsWith("/org/")) {
      const orgId = pathname.split("/").filter(Boolean)[1] || "";
      if (orgId && ctx.organizations.some((item) => item.org_id === orgId)) {
        return safeRedirect;
      }
    } else if (pathname === "/me" || pathname.startsWith("/me/")) {
      if (ctx.accountType !== "managed" && ctx.identities.length <= 1) {
        return safeRedirect;
      }
    }
  }
  return resolvePostLoginPath(ctx, requestedOrg);
}
