import { api } from "../../../api/client";
import type {
  AdminPasskeyLogs,
  AdminRiskStats,
  AuditLogListResponse,
  DeveloperAccessLogListResponse,
  EmailSendLog,
  PhoneSendLog,
  RiskAccountSummaryListResponse,
  RiskEventListResponse,
  RiskIPBlacklistEntry,
} from "../types";
import {
  emailSendLogsCache,
  loadCachedResource,
  passkeyLogsCache,
  phoneSendLogsCache,
} from "./cache";

export async function fetchAdminAuditLogs(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
  },
  options?: { force?: boolean },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  return api<AuditLogListResponse>(
    `/admin/audit-logs${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminDeveloperAccessLogs(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
  },
  options?: { force?: boolean },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  return api<DeveloperAccessLogListResponse>(
    `/admin/developer-access-logs${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminPasskeyLogs(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    passkeyLogsCache,
    sessionToken,
    () => api<AdminPasskeyLogs>("/admin/passkey-logs", undefined, sessionToken),
    options,
  );
}

export async function fetchAdminRiskEvents(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
    userID?: string;
    eventType?: string;
    level?: string;
  },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.userID?.trim()) {
    params.set("user_id", query.userID.trim());
  }
  if (query?.eventType?.trim() && query.eventType !== "all") {
    params.set("event_type", query.eventType.trim());
  }
  if (query?.level?.trim() && query.level !== "all") {
    params.set("level", query.level.trim());
  }
  return api<RiskEventListResponse>(
    `/admin/risk/events${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminRiskAccountSummaries(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
    userID?: string;
    level?: string;
  },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.userID?.trim()) {
    params.set("user_id", query.userID.trim());
  }
  if (query?.level?.trim() && query.level !== "all") {
    params.set("level", query.level.trim());
  }
  return api<RiskAccountSummaryListResponse>(
    `/admin/risk/account-summaries${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminRiskStats(
  sessionToken: string,
) {
  const result = await api<{ data: AdminRiskStats }>(
    "/admin/risk/stats",
    undefined,
    sessionToken,
  );
  return result.data;
}

export async function deleteAdminRiskEvents(
  sessionToken: string,
  input: { delete_all: boolean; start_at?: string; end_at?: string },
) {
  return api<{ deleted: number }>(
    "/admin/risk/events/delete",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function clearAdminUserRiskProfile(sessionToken: string, userID: string) {
  return api<{ updated: boolean }>(
    `/admin/risk/users/${encodeURIComponent(userID)}/clear-profile`,
    { method: "POST" },
    sessionToken,
  );
}

export async function markAdminUserRiskFalsePositive(
  sessionToken: string,
  userID: string,
  input: { note: string; hours: number },
) {
  return api<{ updated: boolean }>(
    `/admin/risk/users/${encodeURIComponent(userID)}/false-positive`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function fetchAdminRiskIPBlacklist(sessionToken: string) {
  const result = await api<{ items: RiskIPBlacklistEntry[] }>(
    "/admin/risk/ip-blacklist",
    undefined,
    sessionToken,
  );
  return result.items || [];
}

export async function addAdminRiskIPBlacklist(
  sessionToken: string,
  input: { ip_address: string; reason: string; expires_at?: string },
) {
  return api<{ updated: boolean }>(
    "/admin/risk/ip-blacklist",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function removeAdminRiskIPBlacklist(
  sessionToken: string,
  ipAddress: string,
) {
  return api<{ updated: boolean }>(
    `/admin/risk/ip-blacklist?ip=${encodeURIComponent(ipAddress)}`,
    {
      method: "DELETE",
    },
    sessionToken,
  );
}

export async function fetchAdminEmailSendLogs(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    emailSendLogsCache,
    sessionToken,
    async () => {
      const result = await api<{ items: EmailSendLog[] }>(
        "/admin/send-logs/emails",
        undefined,
        sessionToken,
      );
      return result.items;
    },
    options,
  );
}

export async function fetchAdminPhoneSendLogs(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    phoneSendLogsCache,
    sessionToken,
    async () => {
      const result = await api<{ items: PhoneSendLog[] }>(
        "/admin/send-logs/phones",
        undefined,
        sessionToken,
      );
      return result.items;
    },
    options,
  );
}


export async function batchDeleteAuditLogs(
  sessionToken: string,
  logIds: string[],
) {
  return api(
    "/admin/audit-logs/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ log_ids: logIds }),
    },
    sessionToken,
  );
}

export async function batchDeleteDeveloperAccessLogs(
  sessionToken: string,
  logIds: string[],
) {
  return api(
    "/admin/developer-access-logs/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ log_ids: logIds }),
    },
    sessionToken,
  );
}

export async function batchDeletePasskeyLogs(
  sessionToken: string,
  table: string,
  recordIds: string[],
) {
  return api(
    "/admin/passkey-logs/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ table, record_ids: recordIds }),
    },
    sessionToken,
  );
}

export async function batchDeleteEmailSendLogs(
  sessionToken: string,
  logIds: string[],
) {
  return api(
    "/admin/send-logs/emails/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ log_ids: logIds }),
    },
    sessionToken,
  );
}

export async function batchDeletePhoneSendLogs(
  sessionToken: string,
  logIds: string[],
) {
  return api(
    "/admin/send-logs/phones/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ log_ids: logIds }),
    },
    sessionToken,
  );
}

