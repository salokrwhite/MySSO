import { api } from "../../../api/client";
import { uploadDataUrlImage } from "../../../utils/imageUpload";
import { defaultSettings } from "../constants";
import type { Policy, ScopeDefinition, SystemSettings } from "../types";
import {
  loadCachedResource,
  policiesCache,
  resetSessionScopedCache,
  scopesCache,
  systemSettingsCache,
} from "./cache";

export async function fetchAdminPolicies(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    policiesCache,
    sessionToken,
    async () => {
      const result = await api<{ items: Policy[] }>(
        "/admin/gateway-policies",
        undefined,
      );
      return result.items;
    },
    options,
  );
}

export async function fetchAdminScopes(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    scopesCache,
    sessionToken,
    async () => {
      const result = await api<{ items: ScopeDefinition[] }>(
        "/admin/scopes",
        undefined,
      );
      return result.items;
    },
    options,
  );
}

export async function fetchAdminSystemSettings(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    systemSettingsCache,
    sessionToken,
    async () => {
      const result = await api<{ data: SystemSettings }>(
        "/admin/system-settings",
        undefined,
      );
      return { ...defaultSettings, ...result.data };
    },
    options,
  );
}


export async function updateSystemSettings(settings: SystemSettings) {
  const res = await api(
    "/admin/system-settings",
    {
      method: "PUT",
      body: JSON.stringify(settings),
    },
  );
  resetSessionScopedCache(systemSettingsCache);
  return res;
}

export async function upsertScope(input: ScopeDefinition) {
  const path = input.key
    ? `/admin/scopes/${encodeURIComponent(input.key)}`
    : "/admin/scopes";
  const method = input.key ? "PUT" : "POST";
  const res = await api(
    path,
    {
      method,
      body: JSON.stringify(input),
    },
  );
  resetSessionScopedCache(scopesCache);
  return res;
}

export async function deleteScope(key: string) {
  const res = await api(
    `/admin/scopes/${encodeURIComponent(key)}`,
    {
      method: "DELETE",
    },
  );
  resetSessionScopedCache(scopesCache);
  return res;
}

export async function sendTestEmail(email: string) {
  return api(
    "/admin/system-settings/test-email",
    {
      method: "POST",
      body: JSON.stringify({ email }),
    },
  );
}

export async function sendTestSMS(
  provider: string,
  phone: string,
  content: string,
) {
  return api(
    "/admin/system-settings/test-sms",
    {
      method: "POST",
      body: JSON.stringify({ provider, phone, content }),
    },
  );
}

export async function testRedisConnection(input: {
  redis_addr: string;
  redis_username?: string;
  redis_password?: string;
  redis_clear_password?: boolean;
  redis_db?: number;
  redis_tls_enabled?: boolean;
  redis_key_prefix?: string;
}) {
  return api<{ ok: boolean; latency_ms: number }>(
    "/admin/system-settings/test-redis",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
  );
}

export async function uploadSiteLogo(dataUrl: string): Promise<string> {
  return uploadDataUrlImage(
    "/admin/system-settings/site-logo",
    dataUrl,
    "site-logo.webp",
  );
}
