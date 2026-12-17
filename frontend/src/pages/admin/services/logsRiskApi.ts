import { api } from "../../../api/client";
import type {
  AdminLoginHistoryItem,
  AdminRiskStats,
  AdminUserNotificationLogItem,
  AdminUserOperationLogItem,
  AuditLogListResponse,
  DeveloperAccessLogListResponse,
  EmailSendLogListResponse,
  PhoneSendLogListResponse,
  RiskAccountSummaryListResponse,
  RiskEventListResponse,
  RiskIPBlacklistEntry,
} from "../types";
import { dashboardSummaryCache, resetSessionScopedCache } from "./cache";

function nonAllFilter(value?: string): string | undefined {
  const trimmed = value?.trim();
  return trimmed && trimmed !== "all" ? trimmed : undefined;
}

function buildPagedQuery(
  basePath: string,
  query?: {
    page?: number;
    pageSize?: number;
    filters?: Record<string, string | undefined>;
  },
): string {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.filters) {
    for (const [key, rawValue] of Object.entries(query.filters)) {
      const trimmed = rawValue?.trim();
      if (trimmed) {
        params.set(key, trimmed);
      }
    }
  }
  return params.size > 0 ? `${basePath}?${params.toString()}` : basePath;
}

function createLogBulkDeleteApi(resourcePath: string) {
  return {
    batchDelete: async (logIds: string[]) => {
      const res = await api(`${resourcePath}/batch-delete`, {
        method: "POST",
        body: JSON.stringify({ log_ids: logIds }),
      });
      resetSessionScopedCache(dashboardSummaryCache);
      return res;
    },
    deleteAll: async () => {
      const res = await api<{ deleted: number }>(`${resourcePath}/delete-all`, {
        method: "POST",
      });
      resetSessionScopedCache(dashboardSummaryCache);
      return res;
    },
  };
}

export async function fetchAdminAuditLogs(query?: {
  page?: number;
  pageSize?: number;
}) {
  return api<AuditLogListResponse>(
    buildPagedQuery("/admin/audit-logs", query),
    undefined,
  );
}

export async function fetchAdminDeveloperAccessLogs(query?: {
  page?: number;
  pageSize?: number;
}) {
  return api<DeveloperAccessLogListResponse>(
    buildPagedQuery("/admin/org-access-logs", query),
    undefined,
  );
}

export async function fetchAdminRiskEvents(query?: {
  page?: number;
  pageSize?: number;
  userID?: string;
  eventType?: string;
  level?: string;
}) {
  return api<RiskEventListResponse>(
    buildPagedQuery("/admin/risk/events", {
      page: query?.page,
      pageSize: query?.pageSize,
      filters: {
        user_id: query?.userID,
        event_type: nonAllFilter(query?.eventType),
        level: nonAllFilter(query?.level),
      },
    }),
    undefined,
  );
}

export async function fetchAdminRiskAccountSummaries(query?: {
  page?: number;
  pageSize?: number;
  userID?: string;
  level?: string;
}) {
  return api<RiskAccountSummaryListResponse>(
    buildPagedQuery("/admin/risk/account-summaries", {
      page: query?.page,
      pageSize: query?.pageSize,
      filters: {
        user_id: query?.userID,
        level: nonAllFilter(query?.level),
      },
    }),
    undefined,
  );
}

export async function fetchAdminRiskStats() {
  const result = await api<{ data: AdminRiskStats }>(
    "/admin/risk/stats",
    undefined,
  );
  return result.data;
}

export async function deleteAdminRiskEvents(input: {
  delete_all: boolean;
  start_at?: string;
  end_at?: string;
}) {
  const res = await api<{ deleted: number }>("/admin/risk/events/delete", {
    method: "POST",
    body: JSON.stringify(input),
  });
  resetSessionScopedCache(dashboardSummaryCache);
  return res;
}

export async function clearAdminUserRiskProfile(userID: string) {
  return api<{ updated: boolean }>(
    `/admin/risk/users/${encodeURIComponent(userID)}/clear-profile`,
    { method: "POST" },
  );
}

export async function markAdminUserRiskFalsePositive(
  userID: string,
  input: { note: string; hours: number },
) {
  return api<{ updated: boolean }>(
    `/admin/risk/users/${encodeURIComponent(userID)}/false-positive`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
  );
}

export async function fetchAdminRiskIPBlacklist() {
  const result = await api<{ items: RiskIPBlacklistEntry[] }>(
    "/admin/risk/ip-blacklist",
    undefined,
  );
  return result.items || [];
}

export async function addAdminRiskIPBlacklist(input: {
  ip_address: string;
  reason: string;
  expires_at?: string;
}) {
  return api<{ updated: boolean }>("/admin/risk/ip-blacklist", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function removeAdminRiskIPBlacklist(ipAddress: string) {
  return api<{ updated: boolean }>(
    `/admin/risk/ip-blacklist?ip=${encodeURIComponent(ipAddress)}`,
    {
      method: "DELETE",
    },
  );
}

export async function fetchAdminEmailSendLogs(query?: {
  page?: number;
  pageSize?: number;
  keyword?: string;
}) {
  return api<EmailSendLogListResponse>(
    buildPagedQuery("/admin/send-logs/emails", {
      page: query?.page,
      pageSize: query?.pageSize,
      filters: { keyword: query?.keyword },
    }),
    undefined,
  );
}

export async function fetchAdminPhoneSendLogs(query?: {
  page?: number;
  pageSize?: number;
  keyword?: string;
}) {
  return api<PhoneSendLogListResponse>(
    buildPagedQuery("/admin/send-logs/phones", {
      page: query?.page,
      pageSize: query?.pageSize,
      filters: { keyword: query?.keyword },
    }),
    undefined,
  );
}

export async function fetchAdminUserOperationLogs(query: {
  page: number;
  pageSize: number;
  keyword?: string;
  action?: string;
}) {
  return api<{ items: AdminUserOperationLogItem[]; total: number }>(
    buildPagedQuery("/admin/user-operation-logs", {
      page: query.page,
      pageSize: query.pageSize,
      filters: {
        keyword: query.keyword,
        action: query.action,
      },
    }),
    undefined,
  );
}

export async function fetchAdminLoginHistory(query: {
  page: number;
  pageSize: number;
  keyword?: string;
  result?: string;
}) {
  return api<{ items: AdminLoginHistoryItem[]; total: number }>(
    buildPagedQuery("/admin/login-history", {
      page: query.page,
      pageSize: query.pageSize,
      filters: {
        keyword: query.keyword,
        result: query.result,
      },
    }),
    undefined,
  );
}

export async function fetchAdminNotificationLogs(query: {
  page: number;
  pageSize: number;
  keyword?: string;
  type?: string;
  status?: string;
}) {
  return api<{ items: AdminUserNotificationLogItem[]; total: number }>(
    buildPagedQuery("/admin/notification-logs", {
      page: query.page,
      pageSize: query.pageSize,
      filters: {
        keyword: query.keyword,
        type: query.type,
        status: query.status,
      },
    }),
    undefined,
  );
}

const auditLogsBulkApi = createLogBulkDeleteApi("/admin/audit-logs");
export const batchDeleteAuditLogs = auditLogsBulkApi.batchDelete;
export const deleteAllAuditLogs = auditLogsBulkApi.deleteAll;

const developerAccessLogsBulkApi = createLogBulkDeleteApi(
  "/admin/org-access-logs",
);
export const batchDeleteDeveloperAccessLogs =
  developerAccessLogsBulkApi.batchDelete;
export const deleteAllDeveloperAccessLogs =
  developerAccessLogsBulkApi.deleteAll;

const emailSendLogsBulkApi = createLogBulkDeleteApi("/admin/send-logs/emails");
export const batchDeleteEmailSendLogs = emailSendLogsBulkApi.batchDelete;
export const deleteAllEmailSendLogs = emailSendLogsBulkApi.deleteAll;

const phoneSendLogsBulkApi = createLogBulkDeleteApi("/admin/send-logs/phones");
export const batchDeletePhoneSendLogs = phoneSendLogsBulkApi.batchDelete;
export const deleteAllPhoneSendLogs = phoneSendLogsBulkApi.deleteAll;

const userOperationLogsBulkApi = createLogBulkDeleteApi(
  "/admin/user-operation-logs",
);
export const batchDeleteUserOperationLogs =
  userOperationLogsBulkApi.batchDelete;
export const deleteAllUserOperationLogs = userOperationLogsBulkApi.deleteAll;

const loginHistoryBulkApi = createLogBulkDeleteApi("/admin/login-history");
export const batchDeleteLoginHistory = loginHistoryBulkApi.batchDelete;
export const deleteAllLoginHistory = loginHistoryBulkApi.deleteAll;

const notificationLogsBulkApi = createLogBulkDeleteApi(
  "/admin/notification-logs",
);
export const batchDeleteNotificationLogs = notificationLogsBulkApi.batchDelete;
export const deleteAllNotificationLogs = notificationLogsBulkApi.deleteAll;
