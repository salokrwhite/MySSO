import { api } from "../../../api/client";
import type {
  AdminDashboardSummary,
  CreateUserInput,
  UpdateUserInput,
  UpdateUserSecurityPolicyInput,
  UserListResponse,
  UserOperationLogListResponse,
  UserSecurityPolicy,
} from "../types";
import { dashboardSummaryCache, loadCachedResource } from "./cache";

export async function fetchAdminUsers(
  sessionToken: string,
  query?: {
    page?: number;
    pageSize?: number;
    emailKeyword?: string;
    status?: string;
    userID?: string;
    accountType?: string;
  },
) {
  const params = new URLSearchParams();
  if (typeof query?.page === "number" && query.page > 0) {
    params.set("page", String(query.page));
  }
  if (typeof query?.pageSize === "number" && query.pageSize > 0) {
    params.set("page_size", String(query.pageSize));
  }
  if (query?.emailKeyword?.trim()) {
    params.set("email_keyword", query.emailKeyword.trim());
  }
  if (query?.userID?.trim()) {
    params.set("user_id", query.userID.trim());
  }
  if (query?.status?.trim() && query.status !== "all") {
    params.set("status", query.status.trim());
  }
  if (query?.accountType?.trim() && query.accountType !== "all") {
    params.set("account_type", query.accountType.trim());
  }
  const path = `/admin/users${params.size > 0 ? `?${params.toString()}` : ""}`;
  return api<UserListResponse>(
    path,
    undefined,
    sessionToken,
  );
}

export async function fetchAdminDashboardSummary(
  sessionToken: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    dashboardSummaryCache,
    sessionToken,
    async () => {
      const result = await api<{ data: AdminDashboardSummary }>(
        "/admin/dashboard-summary",
        undefined,
        sessionToken,
      );
      return result.data;
    },
    options,
  );
}


export async function freezeUser(
  sessionToken: string,
  id: string,
  frozen: boolean,
  reason?: string,
) {
  return api(
    `/admin/users/${id}/freeze`,
    {
      method: "POST",
      body: JSON.stringify({ frozen, reason }),
    },
    sessionToken,
  );
}

export async function createUser(sessionToken: string, input: CreateUserInput) {
  return api(
    "/admin/users",
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function updateUser(
  sessionToken: string,
  id: string,
  input: UpdateUserInput,
) {
  return api(
    `/admin/users/${id}`,
    {
      method: "PUT",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function getUserSecurityPolicy(
  sessionToken: string,
  id: string,
) {
  return api<UserSecurityPolicy>(
    `/admin/users/${id}/security-policy`,
    undefined,
    sessionToken,
  );
}

export async function updateUserSecurityPolicy(
  sessionToken: string,
  id: string,
  input: UpdateUserSecurityPolicyInput,
) {
  return api<UserSecurityPolicy>(
    `/admin/users/${id}/security-policy`,
    {
      method: "PUT",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

export async function disableUserMFA(
  sessionToken: string,
  id: string,
  requireReenrollNextLogin = false,
) {
  return api<UserSecurityPolicy>(
    `/admin/users/${id}/mfa/disable`,
    {
      method: "POST",
      body: JSON.stringify({
        require_reenroll_next_login: requireReenrollNextLogin,
      }),
    },
    sessionToken,
  );
}

export async function batchFreezeUsers(
  sessionToken: string,
  userIds: string[],
  frozen: boolean,
  reason?: string,
) {
  return api(
    "/admin/users/batch-freeze",
    {
      method: "POST",
      body: JSON.stringify({ user_ids: userIds, frozen, reason }),
    },
    sessionToken,
  );
}

export async function batchDeleteUsers(
  sessionToken: string,
  userIds: string[],
) {
  return api(
    "/admin/users/batch-delete",
    {
      method: "POST",
      body: JSON.stringify({ user_ids: userIds }),
    },
    sessionToken,
  );
}

export async function updateUserAnnouncement(
  sessionToken: string,
  userId: string,
  enabled: boolean,
  content: string,
) {
  return api(
    `/admin/users/${userId}/announcement`,
    {
      method: "POST",
      body: JSON.stringify({ enabled, content }),
    },
    sessionToken,
  );
}

export async function listUserOperationLogs(
  sessionToken: string,
  userId: string,
  page: number,
  pageSize: number,
) {
  const params = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  });
  return api<UserOperationLogListResponse>(
    `/admin/users/${userId}/operation-logs?${params.toString()}`,
    undefined,
    sessionToken,
  );
}

export async function deleteUserOperationLogs(
  sessionToken: string,
  userId: string,
  input: { delete_all?: boolean; start_at?: string; end_at?: string },
) {
  return api(
    `/admin/users/${userId}/operation-logs/delete`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
    sessionToken,
  );
}

