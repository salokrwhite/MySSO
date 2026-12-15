import { api } from "../../../api/client";
import type {
  AdminRiskStats,
  AuditLogListResponse,
  DeveloperAccessLogListResponse,
  EmailSendLogListResponse,
  PhoneSendLogListResponse,
  RiskAccountSummaryListResponse,
  RiskEventListResponse,
  RiskIPBlacklistEntry,
} from "../types";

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
  query?: {
    page?: number;
    pageSize?: number;
    keyword?: string;
  },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.keyword?.trim()) {
    params.set("keyword", query.keyword.trim());
  }
  return api<EmailSendLogListResponse>(
    `/admin/send-logs/emails${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminPhoneSendLogs(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
    keyword?: string;
  },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.keyword?.trim()) {
    params.set("keyword", query.keyword.trim());
  }
  return api<PhoneSendLogListResponse>(
    `/admin/send-logs/phones${params.size > 0 ? `?${params.toString()}` : ""}`,
    undefined,
    sessionToken,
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

export async function deleteAllAuditLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/audit-logs/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function deleteAllDeveloperAccessLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/developer-access-logs/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function deleteAllEmailSendLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/send-logs/emails/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function deleteAllPhoneSendLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/send-logs/phones/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function fetchAdminUserOperationLogs(
  sessionToken: string,
  query: { page: number; pageSize: number; keyword?: string; action?: string },
) {
  const params = new URLSearchParams();
  params.set("page", String(query.page));
  params.set("page_size", String(query.pageSize));
  if (query.keyword?.trim()) params.set("keyword", query.keyword.trim());
  if (query.action?.trim()) params.set("action", query.action.trim());
  return api<{ items: import("../types").AdminUserOperationLogItem[]; total: number }>(
    `/admin/user-operation-logs?${params.toString()}`,
    undefined,
    sessionToken,
  );
}

export async function batchDeleteUserOperationLogs(sessionToken: string, logIds: string[]) {
  return api(
    "/admin/user-operation-logs/batch-delete",
    { method: "POST", body: JSON.stringify({ log_ids: logIds }) },
    sessionToken,
  );
}

export async function deleteAllUserOperationLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/user-operation-logs/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function fetchAdminLoginHistory(
  sessionToken: string,
  query: { page: number; pageSize: number; keyword?: string; result?: string },
) {
  const params = new URLSearchParams();
  params.set("page", String(query.page));
  params.set("page_size", String(query.pageSize));
  if (query.keyword?.trim()) params.set("keyword", query.keyword.trim());
  if (query.result?.trim()) params.set("result", query.result.trim());
  return api<{ items: import("../types").AdminLoginHistoryItem[]; total: number }>(
    `/admin/login-history?${params.toString()}`,
    undefined,
    sessionToken,
  );
}

export async function batchDeleteLoginHistory(sessionToken: string, logIds: string[]) {
  return api(
    "/admin/login-history/batch-delete",
    { method: "POST", body: JSON.stringify({ log_ids: logIds }) },
    sessionToken,
  );
}

export async function deleteAllLoginHistory(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/login-history/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

export async function fetchAdminNotificationLogs(
  sessionToken: string,
  query: { page: number; pageSize: number; keyword?: string; type?: string; status?: string },
) {
  const params = new URLSearchParams();
  params.set("page", String(query.page));
  params.set("page_size", String(query.pageSize));
  if (query.keyword?.trim()) params.set("keyword", query.keyword.trim());
  if (query.type?.trim()) params.set("type", query.type.trim());
  if (query.status?.trim()) params.set("status", query.status.trim());
  return api<{ items: import("../types").AdminUserNotificationLogItem[]; total: number }>(
    `/admin/notification-logs?${params.toString()}`,
    undefined,
    sessionToken,
  );
}

export async function batchDeleteNotificationLogs(sessionToken: string, logIds: string[]) {
  return api(
    "/admin/notification-logs/batch-delete",
    { method: "POST", body: JSON.stringify({ log_ids: logIds }) },
    sessionToken,
  );
}

export async function deleteAllNotificationLogs(sessionToken: string) {
  return api<{ deleted: number }>(
    "/admin/notification-logs/delete-all",
    { method: "POST" },
    sessionToken,
  );
}

