import { api } from "../../../api/client";
import type { SessionViewItem } from "../../../types/session";

export async function fetchAdminSessions(query: {
  page: number;
  pageSize: number;
  userId?: string;
  ip?: string;
}) {
  const qs = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize),
  });
  if (query.userId?.trim()) {
    qs.set("user_id", query.userId.trim());
  }
  if (query.ip?.trim()) {
    qs.set("ip", query.ip.trim());
  }
  return api<{ items?: SessionViewItem[]; total?: number }>(
    `/admin/sessions?${qs.toString()}`,
  );
}

export async function revokeAdminSession(sessionId: string) {
  return api(`/admin/sessions/${encodeURIComponent(sessionId)}`, {
    method: "DELETE",
  });
}

export async function revokeAdminUserSessions(userId: string) {
  return api(`/admin/users/${encodeURIComponent(userId)}/sessions`, {
    method: "DELETE",
  });
}
