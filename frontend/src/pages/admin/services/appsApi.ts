import { api } from "../../../api/client";
import { uploadDataUrlImage } from "../../../utils/imageUpload";
import type {
  AdminAppAccessControl,
  AppItem,
  AppListResponse,
  AuditLog,
} from "../types";
import { dashboardSummaryCache, resetSessionScopedCache } from "./cache";

export async function fetchAdminApps(query?: {
  page?: number;
  pageSize?: number;
  status?: string;
  ownerType?: string;
  nameKeyword?: string;
}) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.status && query.status !== "all") {
    params.set("status", query.status);
  }
  if (query?.ownerType && query.ownerType !== "all") {
    params.set("owner_type", query.ownerType);
  }
  if (query?.nameKeyword?.trim()) {
    params.set("name_keyword", query.nameKeyword.trim());
  }
  return api<AppListResponse>(
    `/admin/apps${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
  );
}

export async function fetchAdminAppAccessControl(appID: string) {
  return api<AdminAppAccessControl>(
    `/admin/apps/${appID}/access-control`,
    undefined,
  );
}

export async function updateAdminAppAccessControl(
  appID: string,
  input: {
    access_scope: "all_users" | "org_members" | "restricted_groups";
    group_ids: string[];
  },
) {
  return api<AdminAppAccessControl>(`/admin/apps/${appID}/access-control`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function fetchAdminAppAuditLogs(appID: string) {
  const result = await api<{ items: AuditLog[] }>(
    `/admin/apps/${appID}/audit-logs`,
    undefined,
  );
  return result.items;
}

export async function deleteAdminAppAuditLogs(
  appID: string,
  input: { start_at: string; end_at: string },
) {
  const res = await api<{ deleted: number }>(
    `/admin/apps/${appID}/audit-logs/delete`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
  );
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function reviewApp(
  id: string,
  approved: boolean,
  comment?: string,
) {
  const res = await api(`/admin/apps/${id}/review`, {
    method: "POST",
    body: JSON.stringify({
      approved,
      comment: comment?.trim() || "",
    }),
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function createApp(input: {
  name: string;
  icon_url?: string;
  description?: string;
  redirect_uris: string[];
  post_logout_redirect_uris?: string[];
  frontchannel_logout_uri?: string;
  allow_get_session_logout?: boolean;
  scopes: string[];
}) {
  const res = await api<AppItem>("/admin/apps", {
    method: "POST",
    body: JSON.stringify(input),
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function updateApp(
  id: string,
  input: {
    name: string;
    icon_url?: string;
    description?: string;
    redirect_uris: string[];
    post_logout_redirect_uris?: string[];
    frontchannel_logout_uri?: string;
    allow_get_session_logout?: boolean;
    scopes: string[];
  },
) {
  return api<AppItem>(`/admin/apps/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function resetAdminAppSecret(id: string) {
  return api<AppItem>(`/admin/apps/${id}/reset-secret`, { method: "POST" });
}

export async function setAdminAppDisabled(id: string, disabled: boolean) {
  const res = await api<AppItem>(`/admin/apps/${id}/disabled`, {
    method: "POST",
    body: JSON.stringify({ disabled }),
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function uploadAdminAppIcon(dataUrl: string) {
  return uploadDataUrlImage("/admin/apps/icon", dataUrl, "app-icon.webp");
}

export async function deleteApp(id: string) {
  const res = await api(`/admin/apps/${id}`, {
    method: "DELETE",
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function batchDeleteApps(appIds: string[]) {
  const res = await api("/admin/apps/batch-delete", {
    method: "POST",
    body: JSON.stringify({ app_ids: appIds }),
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}
