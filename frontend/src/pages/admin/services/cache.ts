import type {
  AdminDashboardSummary,
  AdminPasskeyLogs,
  AppItem,
  AuditLog,
  DeveloperAccessLog,
  EmailSendLog,
  PhoneSendLog,
  Policy,
  ScopeDefinition,
  SystemSettings,
} from "../types";

export type SessionScopedCache<T> = {
  value: T | null;
  inflight: Promise<T> | null;
  sessionToken?: string;
};

function sameSessionToken(
  cacheSessionToken?: string,
  sessionToken?: string,
) {
  return (cacheSessionToken || "") === (sessionToken || "");
}

export function resetSessionScopedCache<T>(cache: SessionScopedCache<T>) {
  cache.value = null;
  cache.inflight = null;
  cache.sessionToken = undefined;
}

export function readSessionScopedCache<T>(
  cache: SessionScopedCache<T>,
  sessionToken?: string,
) {
  if (!sameSessionToken(cache.sessionToken, sessionToken)) {
    resetSessionScopedCache(cache);
    cache.sessionToken = sessionToken;
  }
  return cache;
}

export async function loadCachedResource<T>(
  cache: SessionScopedCache<T>,
  sessionToken: string,
  loader: () => Promise<T>,
  options?: { force?: boolean },
) {
  const currentCache = readSessionScopedCache(cache, sessionToken);
  if (options?.force) {
    currentCache.value = null;
    currentCache.inflight = null;
  } else {
    if (currentCache.value) {
      return currentCache.value;
    }
    if (currentCache.inflight) {
      return currentCache.inflight;
    }
  }

  currentCache.inflight = loader()
    .then((result) => {
      currentCache.value = result;
      return result;
    })
    .finally(() => {
      currentCache.inflight = null;
    });
  return currentCache.inflight;
}

export const appsCache: SessionScopedCache<AppItem[]> = {
  value: null,
  inflight: null,
};
export const auditLogsCache: SessionScopedCache<AuditLog[]> = {
  value: null,
  inflight: null,
};
export const developerAccessLogsCache: SessionScopedCache<DeveloperAccessLog[]> = {
  value: null,
  inflight: null,
};
export const passkeyLogsCache: SessionScopedCache<AdminPasskeyLogs> = {
  value: null,
  inflight: null,
};
export const emailSendLogsCache: SessionScopedCache<EmailSendLog[]> = {
  value: null,
  inflight: null,
};
export const phoneSendLogsCache: SessionScopedCache<PhoneSendLog[]> = {
  value: null,
  inflight: null,
};
export const policiesCache: SessionScopedCache<Policy[]> = {
  value: null,
  inflight: null,
};
export const scopesCache: SessionScopedCache<ScopeDefinition[]> = {
  value: null,
  inflight: null,
};
export const systemSettingsCache: SessionScopedCache<SystemSettings> = {
  value: null,
  inflight: null,
};
export const dashboardSummaryCache: SessionScopedCache<AdminDashboardSummary> = {
  value: null,
  inflight: null,
};


export function updateAdminScopesCache(
  sessionToken: string,
  scopes: ScopeDefinition[],
) {
  readSessionScopedCache(scopesCache, sessionToken).value = scopes;
}

export function updateAdminSystemSettingsCache(
  sessionToken: string,
  settings: SystemSettings,
) {
  readSessionScopedCache(systemSettingsCache, sessionToken).value = settings;
}

export function clearAdminResourceCaches(sessionToken: string) {
  readSessionScopedCache(dashboardSummaryCache, sessionToken).value = null;
  readSessionScopedCache(appsCache, sessionToken).value = null;
  readSessionScopedCache(auditLogsCache, sessionToken).value = null;
  readSessionScopedCache(developerAccessLogsCache, sessionToken).value = null;
  readSessionScopedCache(passkeyLogsCache, sessionToken).value = null;
  readSessionScopedCache(emailSendLogsCache, sessionToken).value = null;
  readSessionScopedCache(phoneSendLogsCache, sessionToken).value = null;
  readSessionScopedCache(policiesCache, sessionToken).value = null;
  readSessionScopedCache(scopesCache, sessionToken).value = null;
  readSessionScopedCache(systemSettingsCache, sessionToken).value = null;
}

