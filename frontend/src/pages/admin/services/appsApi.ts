import i18n from "i18next";
import { api } from "../../../api/client";
import type { AdminAppAccessControl, AppItem, AppListResponse, AuditLog } from "../types";

export async function fetchAdminApps(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
    status?: string;
    ownerType?: string;
    nameKeyword?: string;
  },
) {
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
    sessionToken,
  );
}

export async function fetchAdminAppAccessControl(
  sessionToken: string,
  appID: string,
) {
  return api<AdminAppAccessControl>(
    `/admin/apps/${appID}/access-control`,
    undefined,
    sessionToken,
  );
}

export async function updateAdminAppAccessControl(
  sessionToken: string,
  appID: string,
  input: {
    access_scope: "all_users" | "org_members" | "restricted_groups";
    group_ids: string[];
  },
) {
  return api<AdminAppAccessControl>(
    `/admin/apps/${appID}/access-control`,
    {
      method: "PUT",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function fetchAdminAppAuditLogs(
  sessionToken: string,
  appID: string,
) {
  const result = await api<{ items: AuditLog[] }>(
    `/admin/apps/${appID}/audit-logs`,
    undefined,
    sessionToken,
  );
  return result.items;
}

export async function deleteAdminAppAuditLogs(
  sessionToken: string,
  appID: string,
  input: { start_at: string; end_at: string },
) {
  return api<{ deleted: number }>(
    `/admin/apps/${appID}/audit-logs/delete`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}


export async function reviewApp(
  sessionToken: string,
  id: string,
  approved: boolean,
  comment?: string,
) {
  return api(
    `/admin/apps/${id}/review`,
    {
      method: "POST",
      body: JSON.stringify({
        approved,
        comment:
          comment?.trim() ||
          (i18n.language?.toLowerCase().startsWith("zh")
            ? approved
              ? "审核通过"
              : "请补充信息"
            : approved
              ? "Approved"
              : "Please provide more information"),
      }),
    },
    sessionToken,
  );
}

export async function createApp(
  sessionToken: string,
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
  return api<AppItem>(
    "/admin/apps",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function updateApp(
  sessionToken: string,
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
  return api<AppItem>(
    `/admin/apps/${id}`,
    {
      method: "PUT",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function resetAdminAppSecret(sessionToken: string, id: string) {
  return api<AppItem>(
    `/admin/apps/${id}/reset-secret`,
    { method: "POST" },
    sessionToken,
  );
}

export async function setAdminAppDisabled(
  sessionToken: string,
  id: string,
  disabled: boolean,
) {
  return api<AppItem>(
    `/admin/apps/${id}/disabled`,
    {
      method: "POST",
      body: JSON.stringify({ disabled }),
    },
    sessionToken,
  );
}

export async function uploadAdminAppIcon(
  dataUrl: string,
  sessionToken?: string,
) {
  const formData = new FormData();
  const [meta, base64] = dataUrl.split(",", 2);
  const mime = meta.match(/data:(.*?);base64/)?.[1] || "image/webp";
  const bytes = Uint8Array.from(atob(base64), (char) => char.charCodeAt(0));
  formData.append(
    "file",
    new File([bytes], "app-icon.webp", { type: mime }),
  );
  const payload = await api<{ data?: { url?: string } }>(
    "/admin/apps/icon",
    {
      method: "POST",
      body: formData,
    },
    sessionToken,
  );
  return payload?.data?.url || "";
}

export async function deleteApp(sessionToken: string, id: string) {
  return api(
    `/admin/apps/${id}`,
    {
      method: "DELETE",
    },
    sessionToken,
  );
}

export async function batchDeleteApps(sessionToken: string, appIds: string[]) {
  return api(
    "/admin/apps/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ app_ids: appIds }),
    },
    sessionToken,
  );
}

