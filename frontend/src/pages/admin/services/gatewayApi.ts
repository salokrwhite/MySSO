import { api } from "../../../api/client";
import type {
  APIResource,
  GatewayConfig,
  GatewayProxyMode,
  Policy,
  ScopeDefinition,
} from "../types";
import {
  dashboardSummaryCache,
  policiesCache,
  resetSessionScopedCache,
} from "./cache";

export type GatewaySimulationDecision = {
  allowed: boolean;
  matched: boolean;
  policy_id?: string;
  policy_name?: string;
  reason?: string;
};

export type UpsertGatewayPolicyInput = {
  id: string;
  name: string;
  method: string;
  path: string;
  scopes: string[];
  claims?: string[];
  required_app_permissions?: string[];
  required_audience?: string;
  allowed_token_types?: "any" | "user" | "client_credentials";
  enabled?: boolean;
  description?: string;
};

export type UpsertAPIResourceInput = {
  id: string;
  identifier: string;
  name: string;
  description: string;
  scopes: string[];
  enabled: boolean;
};

function invalidateAdminPolicyCachesIfNeeded(apiPrefix: string) {
  if (apiPrefix === "/admin") {
    resetSessionScopedCache(policiesCache);
    resetSessionScopedCache(dashboardSummaryCache);
  }
}

export async function fetchGatewayPolicies(apiPrefix = "/admin") {
  return api<{ items: Policy[] }>(`${apiPrefix}/gateway-policies`);
}

export async function fetchGatewayConfig(apiPrefix = "/admin") {
  return api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`);
}

export async function fetchGatewayScopes(apiPrefix = "/admin") {
  return api<{ items?: ScopeDefinition[]; scopes?: ScopeDefinition[] }>(
    `${apiPrefix}/gateway-scopes`,
  );
}

export async function rotateGatewaySecret(apiPrefix = "/admin") {
  return api<{
    config: GatewayConfig;
    generated_secret: string;
  }>(`${apiPrefix}/gateway-config/rotate-secret`, {
    method: "POST",
  });
}

export async function updateGatewayConfig(
  input: {
    default_deny: boolean;
    proxy_mode: GatewayProxyMode;
    shared_secret?: string;
  },
  apiPrefix = "/admin",
) {
  return api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`, {
    method: "PUT",
    body: JSON.stringify({
      default_deny: Boolean(input.default_deny),
      proxy_mode:
        input.proxy_mode === "traefik_caddy" ? "traefik_caddy" : "nginx",
      shared_secret: input.shared_secret || "",
    }),
  });
}

export async function saveGatewayPolicy(
  input: UpsertGatewayPolicyInput,
  editingPolicyId?: string,
  apiPrefix = "/admin",
) {
  const targetUrl = editingPolicyId
    ? `${apiPrefix}/gateway-policies/${encodeURIComponent(editingPolicyId)}`
    : `${apiPrefix}/gateway-policies`;
  const res = await api(targetUrl, {
    method: editingPolicyId ? "PUT" : "POST",
    body: JSON.stringify(input),
  });
  invalidateAdminPolicyCachesIfNeeded(apiPrefix);
  return res;
}

export async function deleteGatewayPolicy(
  policyId: string,
  apiPrefix = "/admin",
) {
  const res = await api(
    `${apiPrefix}/gateway-policies/${encodeURIComponent(policyId)}`,
    {
      method: "DELETE",
    },
  );
  invalidateAdminPolicyCachesIfNeeded(apiPrefix);
  return res;
}

export async function simulateGatewayPolicy(
  input: {
    method: string;
    path: string;
    scopes: string[];
    claims: Record<string, unknown>;
  },
  apiPrefix = "/admin",
) {
  return api<{ decision: GatewaySimulationDecision }>(
    `${apiPrefix}/gateway-policies/simulate`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
  );
}

export async function fetchGatewayAPIResources(apiPrefix = "/admin") {
  return api<{ items: APIResource[] }>(`${apiPrefix}/api-resources`);
}

export async function saveGatewayAPIResource(
  input: UpsertAPIResourceInput,
  editingResourceId?: string,
  apiPrefix = "/admin",
) {
  const targetUrl = editingResourceId
    ? `${apiPrefix}/api-resources/${encodeURIComponent(editingResourceId)}`
    : `${apiPrefix}/api-resources`;
  return api(targetUrl, {
    method: editingResourceId ? "PUT" : "POST",
    body: JSON.stringify(input),
  });
}

export async function deleteGatewayAPIResource(
  resourceId: string,
  apiPrefix = "/admin",
) {
  return api(`${apiPrefix}/api-resources/${encodeURIComponent(resourceId)}`, {
    method: "DELETE",
  });
}
