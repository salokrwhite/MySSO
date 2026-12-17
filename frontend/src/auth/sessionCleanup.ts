import { clearAuthChallenge } from "../utils/challengeStorage";

export const BROWSER_SESSION_META_STORAGE_KEY = "browser_session_meta";
export const TAB_SESSION_META_STORAGE_KEY = "tab_session_meta";
export const USER_ROLE_STORAGE_KEY = "user_role";
export const SESSION_AUTHENTICATED_AT_STORAGE_KEY = "session_authenticated_at";
export const SESSION_RUNTIME_MARKER_STORAGE_KEY = "session_runtime_marker";
export const FIRST_PARTY_SESSION_CONTEXT_STORAGE_KEY = "first_party_session_context";
export const IDENTITY_CONTEXT_STORAGE_KEY = "mysso_identity_context";
export const IDENTITY_SYNC_CHANNEL_NAME = "mysso_identity_sync";
export const IDENTITY_SYNC_STORAGE_KEY = "mysso_active_org_sync";
export const NOTIFICATIONS_CHANNEL_NAME = "mysso_notifications";

type CleanupHook = () => void;

const sessionCleanupHooks = new Set<CleanupHook>();

export function registerSessionCleanupHook(hook: CleanupHook): () => void {
  sessionCleanupHooks.add(hook);
  return () => {
    sessionCleanupHooks.delete(hook);
  };
}

function runSessionCleanupHooks() {
  for (const hook of sessionCleanupHooks) {
    try {
      hook();
    } catch {
      // ignore individual cleanup hook errors
    }
  }
}

export function readStoredSessionUserId(): string {
  if (typeof window === "undefined") {
    return "";
  }
  try {
    const rawBrowser = window.localStorage.getItem(BROWSER_SESSION_META_STORAGE_KEY);
    if (rawBrowser) {
      const uid = ((JSON.parse(rawBrowser) as { userId?: string })?.userId || "").trim();
      if (uid) {
        return uid;
      }
    }
    const rawTab = window.sessionStorage.getItem(TAB_SESSION_META_STORAGE_KEY);
    if (rawTab) {
      return ((JSON.parse(rawTab) as { userId?: string })?.userId || "").trim();
    }
  } catch {
    // ignore storage parse errors
  }
  return "";
}

export function clearBrowserSessionStorageOnly() {
  if (typeof window === "undefined") {
    runSessionCleanupHooks();
    return;
  }
  try {
    window.localStorage.removeItem(USER_ROLE_STORAGE_KEY);
    window.localStorage.removeItem(SESSION_AUTHENTICATED_AT_STORAGE_KEY);
    window.localStorage.removeItem(BROWSER_SESSION_META_STORAGE_KEY);
    window.localStorage.removeItem(FIRST_PARTY_SESSION_CONTEXT_STORAGE_KEY);
    window.sessionStorage.removeItem(IDENTITY_CONTEXT_STORAGE_KEY);
  } catch {
    // ignore storage errors
  }
  runSessionCleanupHooks();
}

export function clearTabSessionStorageOnly() {
  if (typeof window === "undefined") {
    return;
  }
  try {
    window.sessionStorage.removeItem(SESSION_RUNTIME_MARKER_STORAGE_KEY);
    window.sessionStorage.removeItem(TAB_SESSION_META_STORAGE_KEY);
  } catch {
    // ignore storage errors
  }
  clearAuthChallenge();
}

export function clearAllLocalSessionState() {
  clearBrowserSessionStorageOnly();
  clearTabSessionStorageOnly();
}

export function broadcastGlobalSessionCleared(
  prevUserId: string,
  sender: "logout" | "api_401",
) {
  if (typeof window === "undefined") {
    return;
  }
  const clearMsg = {
    type: "identity_cleared" as const,
    userId: prevUserId,
    ts: Date.now(),
  };
  try {
    window.localStorage.setItem(IDENTITY_SYNC_STORAGE_KEY, JSON.stringify(clearMsg));
  } catch {
    // ignore storage errors
  }
  try {
    if (typeof BroadcastChannel !== "undefined") {
      const idCh = new BroadcastChannel(IDENTITY_SYNC_CHANNEL_NAME);
      idCh.postMessage(clearMsg);
      idCh.close();
      const notifCh = new BroadcastChannel(NOTIFICATIONS_CHANNEL_NAME);
      notifCh.postMessage({
        type: "auth_invalidated",
        userId: prevUserId,
        sender,
      });
      notifCh.close();
    }
  } catch {
    // ignore BroadcastChannel errors
  }
}

export function performUnauthorizedLocalCleanup() {
  const prevUserId = readStoredSessionUserId();
  clearAllLocalSessionState();
  broadcastGlobalSessionCleared(prevUserId, "api_401");
}
