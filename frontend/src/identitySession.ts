import { api } from "./api/client";
import { readBrowserSessionMeta } from "./authSession";
import {
  clearTabSessionStorageOnly,
  registerSessionCleanupHook,
} from "./auth/sessionCleanup";
import { isChallengeAuthPath } from "./routes/authRouteMeta";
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
  has_delegated_apps?: boolean;
  has_delegated_groups?: boolean;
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
  has_delegated_apps?: boolean;
  has_delegated_groups?: boolean;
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
  email?: string;
  accountType: AccountType;
  homeOrgId: string;
  canCreateOrg: boolean;
  orgCreationApplication: OrgCreationApplication | null;
  activeOrgId: string;
  platformPermissions: string[];
  organizations: UserOrgSummary[];
  identities: IdentityOption[];
  pendingInvitations: OrgInvitationItem[];
  pendingInvitationCount?: number;
  notifications?: UserNotification[];
  unreadNotificationCount?: number;
};

const IDENTITY_CONTEXT_KEY = "mysso_identity_context";
const IDENTITY_SYNC_CHANNEL_NAME = "mysso_identity_sync";
const IDENTITY_SYNC_STORAGE_KEY = "mysso_active_org_sync";
const IDENTITY_CONTEXT_FRESH_TTL_MS = 2000;
let inMemoryIdentityContext: StoredIdentityContext | null = null;
let lastFetchedAtMs = 0;
let inFlightMePromise: Promise<StoredIdentityContext> | null = null;

type IdentitySyncMessage =
  | { type: "active_org_changed"; userId: string; activeOrgId: string; ts: number }
  | { type: "identity_cleared"; userId: string; ts: number }
  | { type: "context_synced"; userId: string; ctx: StoredIdentityContext; ts: number };

let identityBroadcastChannel: BroadcastChannel | null = null;

function getIdentityBroadcastChannel(): BroadcastChannel | null {
  if (typeof window === "undefined" || typeof BroadcastChannel === "undefined") {
    return null;
  }
  if (!identityBroadcastChannel) {
    try {
      identityBroadcastChannel = new BroadcastChannel(IDENTITY_SYNC_CHANNEL_NAME);
      identityBroadcastChannel.onmessage = (event: MessageEvent<IdentitySyncMessage>) => {
        applyIncomingIdentitySync(event.data);
      };
    } catch {
      identityBroadcastChannel = null;
    }
  }
  return identityBroadcastChannel;
}

function applyIncomingIdentitySync(msg: IdentitySyncMessage | null | undefined) {
  if (!msg || typeof window === "undefined") {
    return;
  }
  if (msg.type === "identity_cleared") {
    const current = readIdentityContext();
    if (!current || !msg.userId || current.userId === msg.userId) {
      inMemoryIdentityContext = null;
      lastFetchedAtMs = 0;
      sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
      if (
        typeof window !== "undefined" &&
        !isChallengeAuthPath(window.location.pathname)
      ) {
        clearTabSessionStorageOnly();
      }
      dispatchIdentityContextUpdated();
    }
    return;
  }
  if (msg.type === "context_synced" && msg.userId && msg.ctx) {
    const browserMeta = readBrowserSessionMeta();
    if (browserMeta?.userId && browserMeta.userId !== msg.userId) {
      return;
    }
    inMemoryIdentityContext = msg.ctx;
    lastFetchedAtMs = Date.now();
    try {
      sessionStorage.setItem(
        IDENTITY_CONTEXT_KEY,
        JSON.stringify(sanitizeContextForStorage(msg.ctx)),
      );
    } catch {
      // ignore storage quota errors
    }
    dispatchIdentityContextUpdated();
    return;
  }
  if (msg.type === "active_org_changed" && msg.userId) {
    const current = readIdentityContext();
    if (current && current.userId === msg.userId && current.activeOrgId !== msg.activeOrgId) {
      const updated: StoredIdentityContext = {
        ...current,
        activeOrgId: msg.activeOrgId,
      };
      inMemoryIdentityContext = updated;
      try {
        sessionStorage.setItem(
          IDENTITY_CONTEXT_KEY,
          JSON.stringify(sanitizeContextForStorage(updated)),
        );
      } catch {
        // ignore storage quota errors
      }
      dispatchIdentityContextUpdated();
    }
  }
}

function broadcastIdentitySync(msg: IdentitySyncMessage) {
  if (typeof window === "undefined") {
    return;
  }
  try {
    getIdentityBroadcastChannel()?.postMessage(msg);
  } catch {
    // ignore BroadcastChannel errors
  }
  try {
    localStorage.setItem(IDENTITY_SYNC_STORAGE_KEY, JSON.stringify(msg));
  } catch {
    // ignore storage errors
  }
}

if (typeof window !== "undefined") {
  getIdentityBroadcastChannel();
  window.addEventListener("storage", (event) => {
    if (event.key === IDENTITY_SYNC_STORAGE_KEY && event.newValue) {
      try {
        applyIncomingIdentitySync(JSON.parse(event.newValue) as IdentitySyncMessage);
      } catch {
        // ignore malformed storage message
      }
    }
  });
}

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
}

export function readIdentityContext(): StoredIdentityContext | null {
  try {
    const browserMeta = readBrowserSessionMeta();
    if (!browserMeta) {
      if (inMemoryIdentityContext) {
        inMemoryIdentityContext = null;
        lastFetchedAtMs = 0;
      }
      sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
      return null;
    }
    if (inMemoryIdentityContext) {
      if (
        browserMeta.userId &&
        inMemoryIdentityContext.userId &&
        inMemoryIdentityContext.userId !== browserMeta.userId
      ) {
        inMemoryIdentityContext = null;
        lastFetchedAtMs = 0;
        sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
        return null;
      }
      return inMemoryIdentityContext;
    }
    const raw = sessionStorage.getItem(IDENTITY_CONTEXT_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as StoredIdentityContext;
    if (
      browserMeta.userId &&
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

export function clearLocalIdentityContextOnly() {
  const hadContext = inMemoryIdentityContext !== null;
  inMemoryIdentityContext = null;
  lastFetchedAtMs = 0;
  try {
    sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
  } catch {
    // ignore storage errors
  }
  if (hadContext && typeof window !== "undefined") {
    dispatchIdentityContextUpdated();
  }
}

registerSessionCleanupHook(clearLocalIdentityContextOnly);

export function persistIdentityContext(
  ctx: StoredIdentityContext | null,
  options?: { broadcast?: boolean },
) {
  if (!ctx) {
    const prevUserId = inMemoryIdentityContext?.userId || "";
    inMemoryIdentityContext = null;
    lastFetchedAtMs = 0;
    sessionStorage.removeItem(IDENTITY_CONTEXT_KEY);
    if (options?.broadcast !== false) {
      broadcastIdentitySync({
        type: "identity_cleared",
        userId: prevUserId,
        ts: Date.now(),
      });
    }
    dispatchIdentityContextUpdated();
    return;
  }
  const prevActiveOrgId = inMemoryIdentityContext?.activeOrgId;
  inMemoryIdentityContext = ctx;
  try {
    sessionStorage.setItem(
      IDENTITY_CONTEXT_KEY,
      JSON.stringify(sanitizeContextForStorage(ctx)),
    );
  } catch {
    // ignore storage quota errors
  }
  if (
    options?.broadcast &&
    ctx.userId &&
    prevActiveOrgId !== undefined &&
    prevActiveOrgId !== ctx.activeOrgId
  ) {
    broadcastIdentitySync({
      type: "active_org_changed",
      userId: ctx.userId,
      activeOrgId: ctx.activeOrgId || "",
      ts: Date.now(),
    });
  }
  dispatchIdentityContextUpdated();
}

export function getActiveOrgId(): string {
  return (readIdentityContext()?.activeOrgId || "").trim();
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
  pending_invitation_count?: number;
  notifications?: UserNotification[];
  unread_notification_count?: number;
};

export async function fetchAndSyncIdentityContext(options?: {
  force?: boolean;
  broadcastToPeers?: boolean;
}): Promise<StoredIdentityContext> {
  if (
    !options?.force &&
    inMemoryIdentityContext &&
    Date.now() - lastFetchedAtMs < IDENTITY_CONTEXT_FRESH_TTL_MS
  ) {
    return inMemoryIdentityContext;
  }
  if (inFlightMePromise) {
    const res = await inFlightMePromise;
    if (options?.broadcastToPeers && res.userId) {
      broadcastIdentitySync({
        type: "context_synced",
        userId: res.userId,
        ctx: sanitizeContextForStorage(res),
        ts: Date.now(),
      });
    }
    return res;
  }
  inFlightMePromise = api<MeIdentityResponse>("/me")
    .then((res) => {
      const prev =
        inMemoryIdentityContext &&
        inMemoryIdentityContext.userId === (res.user?.id || "")
          ? inMemoryIdentityContext
          : null;
      const ctx: StoredIdentityContext = {
        userId: res.user?.id || "",
        email: res.user?.email || prev?.email || "",
        accountType: res.user?.account_type || "personal",
        homeOrgId: res.user?.home_org_id || "",
        canCreateOrg:
          res.can_create_org !== undefined
            ? Boolean(res.can_create_org)
            : res.user?.can_create_org !== undefined
              ? Boolean(res.user.can_create_org)
              : Boolean(prev?.canCreateOrg),
        orgCreationApplication:
          res.org_creation_application !== undefined
            ? res.org_creation_application
            : res.user?.org_creation_application !== undefined
              ? res.user.org_creation_application
              : (prev?.orgCreationApplication ?? null),
        activeOrgId: res.active_org_id || "",
        platformPermissions: res.platform_permissions || [],
        organizations: res.organizations || [],
        identities: res.identities || [],
        pendingInvitations:
          res.pending_invitations !== undefined
            ? res.pending_invitations
            : (prev?.pendingInvitations || []),
        pendingInvitationCount:
          res.pending_invitation_count !== undefined
            ? res.pending_invitation_count
            : (res.pending_invitations?.length ?? prev?.pendingInvitationCount ?? 0),
        notifications:
          res.notifications !== undefined
            ? res.notifications
            : (prev?.notifications || []),
        unreadNotificationCount: res.unread_notification_count ?? 0,
      };
      lastFetchedAtMs = Date.now();
      persistIdentityContext(ctx, { broadcast: false });
      if (options?.broadcastToPeers && ctx.userId) {
        broadcastIdentitySync({
          type: "context_synced",
          userId: ctx.userId,
          ctx: sanitizeContextForStorage(ctx),
          ts: Date.now(),
        });
      }
      return ctx;
    })
    .finally(() => {
      inFlightMePromise = null;
    });
  return inFlightMePromise;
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
  const nextActiveOrgId = res.active_org_id || "";
  const current = readIdentityContext();
  if (current) {
    persistIdentityContext(
      {
        ...current,
        activeOrgId: nextActiveOrgId,
      },
      { broadcast: false },
    );
    if (current.userId) {
      broadcastIdentitySync({
        type: "active_org_changed",
        userId: current.userId,
        activeOrgId: nextActiveOrgId,
        ts: Date.now(),
      });
    }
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
      return sanitizeInternalPath(matched.entry_path, "/me");
    }
  }
  const activeOrgId = (ctx.activeOrgId || "").trim();
  if (activeOrgId) {
    const matchedActive = ctx.identities.find(
      (item) => item.type === "org" && item.org_id === activeOrgId,
    );
    if (matchedActive) {
      return sanitizeInternalPath(matchedActive.entry_path, "/me");
    }
  }
  if (ctx.identities.length > 1) {
    return "/select-identity";
  }
  if (ctx.identities.length === 1) {
    return sanitizeInternalPath(ctx.identities[0].entry_path, "/me");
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
