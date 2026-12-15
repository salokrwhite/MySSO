import { api } from "../../../api/client";
import { defaultSettings } from "../constants";
import type { Policy, ScopeDefinition, SystemSettings } from "../types";
import {
  loadCachedResource,
  policiesCache,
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
        sessionToken,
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
        sessionToken,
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
        sessionToken,
      );
      return { ...defaultSettings, ...result.data };
    },
    options,
  );
}


export async function updateSystemSettings(
  sessionToken: string,
  settings: SystemSettings,
) {
  return api(
    "/admin/system-settings",
    {
      method: "PUT",
      body: JSON.stringify(settings),
    },
    sessionToken,
  );
}

export async function upsertScope(
  sessionToken: string,
  input: ScopeDefinition,
) {
  const path = input.key
    ? `/admin/scopes/${encodeURIComponent(input.key)}`
    : "/admin/scopes";
  const method = input.key ? "PUT" : "POST";
  return api(
    path,
    {
      method,
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function deleteScope(sessionToken: string, key: string) {
  return api(
    `/admin/scopes/${encodeURIComponent(key)}`,
    {
      method: "DELETE",
    },
    sessionToken,
  );
}

export async function sendTestEmail(sessionToken: string, email: string) {
  return api(
    "/admin/system-settings/test-email",
    {
      method: "POST",
      body: JSON.stringify({ email }),
    },
    sessionToken,
  );
}

export async function sendTestSMS(
  sessionToken: string,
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
    sessionToken,
  );
}

export async function testRedisConnection(
  sessionToken: string,
  input: {
    redis_addr: string;
    redis_username?: string;
    redis_password?: string;
    redis_clear_password?: boolean;
    redis_db?: number;
    redis_tls_enabled?: boolean;
    redis_key_prefix?: string;
  },
) {
  return api<{ ok: boolean; latency_ms: number }>(
    "/admin/system-settings/test-redis",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}
