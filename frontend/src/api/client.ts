import i18n from "i18next";
import { buildRiskHeaders } from "../utils/riskHeaders";
import { formatMissingPermissionError } from "../utils/roleDisplay";

const REQUEST_TIMEOUT_MS = 5000;
const NOTIFICATION_REQUEST_TIMEOUT_MS = 15000;
const BATCH_REQUEST_TIMEOUT_MS = 60000;
const NOTIFICATION_API_PATHS = [
  "/auth/email-code",
  "/auth/sms-code",
  "/auth/magic-link/send",
  "/auth/mfa-code",
  "/auth/login-mfa/resend",
  "/auth/login-step-up/code",
  "/auth/login-mfa-enrollment/code",
  "/auth/phone-binding/code",
  "/me/phone-code",
  "/me/mfa/code",
  "/me/email-verification/send",
  "/admin/system-settings/test-email",
  "/admin/system-settings/test-sms",
  "/admin/system-settings/test-redis"
];

function resolveDefaultTimeoutMs(path: string): number {
  const normalizedPath = path.split("?")[0];
  if (NOTIFICATION_API_PATHS.includes(normalizedPath)) {
    return NOTIFICATION_REQUEST_TIMEOUT_MS;
  }
  if (
    normalizedPath.includes("/batch-") ||
    normalizedPath.endsWith("/batch") ||
    normalizedPath.includes("/members/resolve") ||
    normalizedPath.endsWith("/email-domains/verify")
  ) {
    return BATCH_REQUEST_TIMEOUT_MS;
  }
  return REQUEST_TIMEOUT_MS;
}

let sessionExpiredRedirectInFlight = false;

const PUBLIC_AUTH_ROUTE_PREFIXES = [
  "/login",
  "/register",
  "/forgot-password",
  "/callback",
  "/authorize",
  "/logout-complete",
  "/account-session-conflict",
  "/install",
  "/legal",
  "/phone-binding-required",
  "/forced-mfa-enrollment",
];

function isProtectedApiPath(path: string): boolean {
  const normalizedPath = path.split("?")[0];
  return (
    normalizedPath.startsWith("/me") ||
    normalizedPath.startsWith("/admin") ||
    normalizedPath.startsWith("/orgs") ||
    normalizedPath.startsWith("/consents") ||
    normalizedPath.startsWith("/invitations") ||
    normalizedPath.startsWith("/rbac")
  );
}

function isPublicAuthPage(pathname: string): boolean {
  return PUBLIC_AUTH_ROUTE_PREFIXES.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

function clearLocalSessionStateOnUnauthorized() {
  let prevUserId = "";
  try {
    const rawMeta = window.localStorage.getItem("browser_session_meta");
    if (rawMeta) {
      prevUserId = ((JSON.parse(rawMeta) as { userId?: string })?.userId || "").trim();
    }
  } catch {
    // ignore parse errors
  }
  try {
    window.localStorage.removeItem("user_role");
    window.localStorage.removeItem("session_authenticated_at");
    window.localStorage.removeItem("browser_session_meta");
    window.localStorage.removeItem("first_party_session_context");
    window.sessionStorage.removeItem("session_runtime_marker");
    window.sessionStorage.removeItem("tab_session_meta");
    window.sessionStorage.removeItem("mysso_identity_context");
    const clearMsg = { type: "identity_cleared", userId: prevUserId, ts: Date.now() };
    window.localStorage.setItem("mysso_active_org_sync", JSON.stringify(clearMsg));
    if (typeof BroadcastChannel !== "undefined") {
      const idCh = new BroadcastChannel("mysso_identity_sync");
      idCh.postMessage(clearMsg);
      idCh.close();
      const notifCh = new BroadcastChannel("mysso_notifications");
      notifCh.postMessage({ type: "auth_invalidated", userId: prevUserId, sender: "api_401" });
      notifCh.close();
    }
  } catch {
    // Ignore storage access errors
  }
}

export function forceLocalLogoutToLogin() {
  if (typeof window === "undefined") {
    return;
  }
  const currentPathname = window.location.pathname || "/";
  if (isPublicAuthPage(currentPathname)) {
    return;
  }
  clearLocalSessionStateOnUnauthorized();
  if (sessionExpiredRedirectInFlight) {
    return;
  }
  sessionExpiredRedirectInFlight = true;
  const currentTarget = `${currentPathname}${window.location.search || ""}`;
  const params = new URLSearchParams();
  if (currentTarget && currentTarget !== "/") {
    params.set("redirect", currentTarget);
  }
  const locale = new URLSearchParams(window.location.search).get("locale");
  if (locale) {
    params.set("locale", locale);
  }
  const query = params.toString();
  window.location.replace(query ? `/login?${query}` : "/login");
}

function handleProtectedUnauthorized(path: string, status: number) {
  if (
    typeof window === "undefined" ||
    status !== 401 ||
    !isProtectedApiPath(path)
  ) {
    return;
  }
  forceLocalLogoutToLogin();
}

function assertNoCrossTabAccountConflict(path: string, method?: string) {
  if (typeof window === "undefined") {
    return;
  }
  const upperMethod = (method || "GET").toUpperCase();
  if (
    upperMethod !== "POST" &&
    upperMethod !== "PUT" &&
    upperMethod !== "PATCH" &&
    upperMethod !== "DELETE"
  ) {
    return;
  }
  const normalizedPath = path.split("?")[0];
  const isProtectedMutation =
    normalizedPath.startsWith("/me") ||
    normalizedPath.startsWith("/admin") ||
    normalizedPath.startsWith("/orgs") ||
    normalizedPath.startsWith("/consents") ||
    normalizedPath.startsWith("/invitations");
  if (!isProtectedMutation) {
    return;
  }
  try {
    const rawBrowser = window.localStorage.getItem("browser_session_meta");
    const rawTab = window.sessionStorage.getItem("tab_session_meta");
    if (!rawBrowser || !rawTab) {
      return;
    }
    const browserMeta = JSON.parse(rawBrowser) as {
      userId?: string;
      authenticatedAt?: string;
    };
    const tabMeta = JSON.parse(rawTab) as {
      userId?: string;
      authenticatedAt?: string;
    };
    const browserIdentity =
      (browserMeta.userId || "").trim() ||
      (browserMeta.authenticatedAt || "").trim();
    const tabIdentity =
      (tabMeta.userId || "").trim() ||
      (tabMeta.authenticatedAt || "").trim();
    if (browserIdentity && tabIdentity && browserIdentity !== tabIdentity) {
      if (window.location.pathname !== "/account-session-conflict") {
        const redirect = encodeURIComponent(
          `${window.location.pathname}${window.location.search}`,
        );
        window.location.replace(
          `/account-session-conflict?redirect=${redirect}`,
        );
      }
      throw new ApiError("account session conflict across browser tabs", 409, {
        code: "account_session_conflict",
      });
    }
  } catch (err) {
    if (err instanceof ApiError) {
      throw err;
    }
  }
}
const LAST_SUCCESSFUL_API_BASE_STORAGE_KEY = "last_successful_api_base";
const viteEnv = ((import.meta as ImportMeta & { env?: Record<string, string | boolean | undefined> }).env || {});
const isDevMode = viteEnv.DEV === true || viteEnv.MODE === "development";

type ApiRequestInit = RequestInit & {
  timeout_ms?: number;
};

function normalizeApiBase(base: string) {
  return base.trim().replace(/\/$/, "");
}

function getStoredSuccessfulApiBase() {
  if (!isDevMode || typeof window === "undefined") {
    return "";
  }
  return normalizeApiBase(window.localStorage.getItem(LAST_SUCCESSFUL_API_BASE_STORAGE_KEY) || "");
}

let lastSuccessfulApiBase = getStoredSuccessfulApiBase();

function rememberSuccessfulApiBase(base: string) {
  const normalizedBase = normalizeApiBase(base);
  if (!normalizedBase) {
    return;
  }
  lastSuccessfulApiBase = normalizedBase;
  if (isDevMode && typeof window !== "undefined") {
    window.localStorage.setItem(LAST_SUCCESSFUL_API_BASE_STORAGE_KEY, normalizedBase);
  }
}

function buildApiBaseCandidates() {
  const configuredOrigin = String(viteEnv.VITE_API_ORIGIN || "").trim();
  if (configuredOrigin) {
    return [`${configuredOrigin.replace(/\/$/, "")}/api`];
  }

  if (typeof window === "undefined") {
    return isDevMode ? ["http://127.0.0.1:8080/api", "http://localhost:8080/api"] : ["/api"];
  }

  const protocol = window.location.protocol || "http:";
  const localhostApi = `${protocol}//localhost:8080/api`;
  const loopbackApi = `${protocol}//127.0.0.1:8080/api`;
  const hostname = window.location.hostname;
  const sameOriginApi = `${window.location.origin.replace(/\/$/, "")}/api`;

  if (hostname === "127.0.0.1") {
    return [loopbackApi, localhostApi];
  }
  if (hostname === "localhost") {
    return [localhostApi, loopbackApi];
  }
  if (isDevMode) {
    return [sameOriginApi, loopbackApi, localhostApi];
  }
  return [sameOriginApi];
}

const builtApiBaseCandidates = buildApiBaseCandidates();
const API_BASE_CANDIDATES = Array.from(
  new Set(
    [
      ...(isDevMode ? [getStoredSuccessfulApiBase()] : []),
      ...builtApiBaseCandidates
    ].filter(Boolean)
  )
);

export const API_BASE = API_BASE_CANDIDATES[0];

export function getPreferredApiBase() {
  return lastSuccessfulApiBase || API_BASE;
}

export function getPreferredBackendOrigin() {
  return getPreferredApiBase().replace(/\/api$/, "");
}

export class ApiError extends Error {
  status: number;
  payload: Record<string, unknown>;

  constructor(message: string, status: number, payload: Record<string, unknown>) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.payload = payload;
  }
}

async function fetchWithTimeout(input: string, init: ApiRequestInit) {
  const controller = new AbortController();
  const timeoutMs = typeof init.timeout_ms === "number" && init.timeout_ms > 0 ? init.timeout_ms : REQUEST_TIMEOUT_MS;
  let timedOut = false;
  const timeout = window.setTimeout(() => {
    timedOut = true;
    controller.abort();
  }, timeoutMs);
  try {
    const { timeout_ms: _timeoutMs, ...rest } = init;
    return await fetch(input, {
      ...rest,
      credentials: rest.credentials ?? "include",
      signal: controller.signal
    });
  } catch (error) {
    if (timedOut) {
      throw new ApiError("request timed out", 0, { timeout_ms: timeoutMs });
    }
    throw error;
  } finally {
    window.clearTimeout(timeout);
  }
}

export async function api<T>(path: string, init?: ApiRequestInit, _sessionToken?: string): Promise<T> {
  assertNoCrossTabAccountConflict(path, init?.method);
  const headers = new Headers(init?.headers || {});
  Object.entries(buildRiskHeaders()).forEach(([key, value]) => {
    if (!headers.has(key)) {
      headers.set(key, value);
    }
  });
  if (init?.body && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response | undefined;
  let responseBase = "";
  let lastNetworkError: unknown;
  for (const base of API_BASE_CANDIDATES) {
    try {
      const candidateResponse = await fetchWithTimeout(`${base}${path}`, {
        ...init,
        timeout_ms: init?.timeout_ms ?? resolveDefaultTimeoutMs(path),
        headers
      });
      const contentType = (candidateResponse.headers.get("Content-Type") || "").toLowerCase();
      if (candidateResponse.status !== 204 && contentType.includes("text/html")) {
        lastNetworkError = new ApiError(
          `api endpoint returned HTML instead of JSON for ${base}${path}`,
          candidateResponse.status,
          { base, path, content_type: contentType }
        );
        continue;
      }
      response = candidateResponse;
      responseBase = base;
      break
    } catch (error) {
      lastNetworkError = error;
    }
  }

  if (!response) {
    throw new ApiError(
      lastNetworkError instanceof Error ? lastNetworkError.message : "network request failed",
      0,
      {}
    );
  }

  if (!response.ok) {
    const payload = (await response.json().catch(() => ({ error: response.statusText }))) as Record<string, unknown>;
    handleProtectedUnauthorized(path, response.status);
    let errorMessage = String(payload.error || "request failed");
    if (
      response.status === 403 &&
      payload.code === "missing_permission" &&
      Array.isArray(payload.required_permissions)
    ) {
      const requiredPerms = payload.required_permissions.filter(
        (item): item is string => typeof item === "string" && item.trim().length > 0,
      );
      if (requiredPerms.length > 0) {
        errorMessage = formatMissingPermissionError(i18n.t.bind(i18n), requiredPerms);
      }
    }
    throw new ApiError(errorMessage, response.status, payload);
  }

  if (response.status === 204) {
    if (responseBase) {
      rememberSuccessfulApiBase(responseBase);
    }
    return undefined as T;
  }

  const contentType = (response.headers.get("Content-Type") || "").toLowerCase();
  const text = await response.text();
  if (!text) {
    if (responseBase) {
      rememberSuccessfulApiBase(responseBase);
    }
    return undefined as T;
  }
  if (contentType.includes("text/html") || /^\s*</.test(text)) {
    throw new ApiError(
      "api endpoint returned HTML instead of JSON; please check VITE_API_ORIGIN or reverse proxy routing",
      response.status,
      {
        base: responseBase,
        path,
        content_type: contentType || "unknown"
      }
    );
  }
  if (responseBase) {
    rememberSuccessfulApiBase(responseBase);
  }
  return JSON.parse(text) as T;
}

export async function apiBlob(
  path: string,
  init?: ApiRequestInit,
): Promise<{
  blob: Blob;
  contentType: string;
  contentDisposition: string;
}> {
  assertNoCrossTabAccountConflict(path, init?.method);
  const headers = new Headers(init?.headers || {});
  Object.entries(buildRiskHeaders()).forEach(([key, value]) => {
    if (!headers.has(key)) {
      headers.set(key, value);
    }
  });
  if (
    init?.body &&
    !(init.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response | undefined;
  let responseBase = "";
  let lastNetworkError: unknown;
  for (const base of API_BASE_CANDIDATES) {
    try {
      const candidateResponse = await fetchWithTimeout(`${base}${path}`, {
        ...init,
        timeout_ms: init?.timeout_ms ?? resolveDefaultTimeoutMs(path),
        headers,
      });
      response = candidateResponse;
      responseBase = base;
      break;
    } catch (error) {
      lastNetworkError = error;
    }
  }

  if (!response) {
    throw new ApiError(
      lastNetworkError instanceof Error
        ? lastNetworkError.message
        : "network request failed",
      0,
      {},
    );
  }

  if (!response.ok) {
    const payload = (await response
      .json()
      .catch(() => ({ error: response.statusText }))) as Record<
      string,
      unknown
    >;
    handleProtectedUnauthorized(path, response.status);
    throw new ApiError(
      String(payload.error || "request failed"),
      response.status,
      payload,
    );
  }

  if (responseBase) {
    rememberSuccessfulApiBase(responseBase);
  }

  const blob = await response.blob();
  return {
    blob,
    contentType: response.headers.get("Content-Type") || "",
    contentDisposition: response.headers.get("Content-Disposition") || "",
  };
}
