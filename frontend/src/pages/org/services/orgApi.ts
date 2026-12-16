import { api } from "../../../api/client";
import type {
  AvailableAPIResourceOption,
  OrgAccessLogItem,
  OrgAppItem,
  OrgDeletionCheck,
  OrgDepartmentItem,
  OrgEmailDomainRecord,
  OrgGroupItem,
  OrgGroupMembersPageResponse,
  OrgGroupResolveResponse,
  OrgInvitationRecord,
  OrgMemberItem,
  OrgOverviewResponse,
  OrgResourceDelegateItem,
  OrgScopeOption,
  OrgSettings,
  OrganizationItem,
  PermissionMetaItem,
  RBACRoleItem,
  RoleBindingItem,
} from "../types";

export const orgApi = {
  getOverview: (orgId: string) =>
    api<OrgOverviewResponse>(`/orgs/${orgId}/overview`),
  updateSettings: (
    orgId: string,
    payload: {
      name: string;
      slug: string;
      description: string;
      settings: OrgSettings;
    },
  ) =>
    api<{ organization: OrganizationItem }>(`/orgs/${orgId}/settings`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  uploadOrgAvatar: async (orgId: string, file: File): Promise<string> => {
    const formData = new FormData();
    formData.append("file", file, file.name || "avatar.webp");
    const payload = await api<{ data?: { url?: string } }>(
      `/orgs/${orgId}/avatar`,
      {
        method: "POST",
        body: formData,
      },
    );
    return String(payload?.data?.url || "");
  },
  deleteOrgAvatar: async (orgId: string): Promise<void> => {
    await api<{ data?: { url?: string } }>(`/orgs/${orgId}/avatar`, {
      method: "DELETE",
    });
  },
  getDeletionCheck: (orgId: string) =>
    api<OrgDeletionCheck>(`/orgs/${orgId}/deletion-check`),
  requestDeletion: (orgId: string, confirmName: string) =>
    api<{ organization: OrganizationItem }>(`/orgs/${orgId}/deletion-request`, {
      method: "POST",
      body: JSON.stringify({ confirm_name: confirmName }),
    }),
  cancelDeletion: (orgId: string) =>
    api<{ organization: OrganizationItem }>(`/orgs/${orgId}/deletion-cancel`, {
      method: "POST",
    }),
  listMembers: (
    orgId: string,
    page = 1,
    pageSize = 20,
    keyword = "",
    departmentId = "",
    status = "",
  ) =>
    api<{ items: OrgMemberItem[]; total: number }>(
      `/orgs/${orgId}/members?page=${page}&page_size=${pageSize}&keyword=${encodeURIComponent(keyword)}&department_id=${encodeURIComponent(departmentId)}&status=${encodeURIComponent(status)}`,
    ),
  inviteMember: (
    orgId: string,
    payload: { email: string; role_id?: string; department_id?: string },
  ) =>
    api<{ invitation: OrgInvitationRecord }>(`/orgs/${orgId}/invitations`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  batchInviteMembers: (
    orgId: string,
    payload: { emails: string[]; role_id?: string; department_id?: string },
  ) =>
    api<{
      succeeded: Array<{ email: string; id: string }>;
      failed: Array<{ row?: number; email: string; reason: string }>;
    }>(`/orgs/${orgId}/invitations/batch`, {
      method: "POST",
      timeout_ms: 60000,
      body: JSON.stringify(payload),
    }),
  listInvitations: (orgId: string, page = 1, pageSize = 20) =>
    api<{
      items: OrgInvitationRecord[];
      total: number;
      page: number;
      page_size: number;
    }>(`/orgs/${orgId}/invitations?page=${page}&page_size=${pageSize}`),
  revokeInvitation: (orgId: string, invId: string) =>
    api(`/orgs/${orgId}/invitations/${invId}/revoke`, { method: "POST" }),
  deleteInvitation: (orgId: string, invId: string) =>
    api(`/orgs/${orgId}/invitations/${invId}`, { method: "DELETE" }),
  batchDeleteInvitations: (orgId: string, ids: string[]) =>
    api<{ deleted: number }>(`/orgs/${orgId}/invitations/batch-delete`, {
      method: "POST",
      body: JSON.stringify({ ids }),
    }),
  checkManagedEmail: (orgId: string, email: string) =>
    api<{
      exists: boolean;
      is_member: boolean;
      domain_verified?: boolean;
      account_type?: string;
    }>(
      `/orgs/${orgId}/members/check-email?email=${encodeURIComponent(email)}`,
    ),
  createManagedMember: (
    orgId: string,
    payload: {
      email: string;
      display_name: string;
      password: string;
      employee_no?: string;
      title?: string;
      role_id?: string;
      department_ids?: string[];
      force_password_change?: boolean;
    },
  ) =>
    api<{ member: OrgMemberItem }>(`/orgs/${orgId}/members/managed`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  batchCreateManagedMembers: (
    orgId: string,
    payload: {
      items: Array<{
        email: string;
        display_name: string;
        password: string;
        employee_no?: string;
        title?: string;
        role_id?: string;
        department_ids?: string[];
      }>;
      default_role_id?: string;
      default_department_ids?: string[];
      force_password_change?: boolean;
    },
  ) =>
    api<{
      succeeded: Array<{ email: string; id: string }>;
      failed: Array<{ row?: number; email: string; reason: string }>;
    }>(`/orgs/${orgId}/members/managed/batch`, {
      method: "POST",
      timeout_ms: 60000,
      body: JSON.stringify(payload),
    }),
  updateMember: (
    orgId: string,
    userId: string,
    payload: {
      status?: "active" | "suspended";
      employee_no?: string;
      title?: string;
      department_ids?: string[];
      role_ids?: string[];
    },
  ) =>
    api<{ member: OrgMemberItem }>(`/orgs/${orgId}/members/${userId}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  resetManagedPassword: (
    orgId: string,
    userId: string,
    password: string,
    forcePasswordChange = true,
  ) =>
    api(`/orgs/${orgId}/members/${userId}/reset-password`, {
      method: "POST",
      body: JSON.stringify({
        password,
        force_password_change: forcePasswordChange,
      }),
    }),
  removeMember: (orgId: string, userId: string) =>
    api(`/orgs/${orgId}/members/${userId}`, { method: "DELETE" }),

  listDepartments: (orgId: string) =>
    api<{ items: OrgDepartmentItem[] }>(`/orgs/${orgId}/departments`),
  createDepartment: (
    orgId: string,
    payload: { parent_id?: string; name: string; sort_order?: number },
  ) =>
    api<{ department: OrgDepartmentItem }>(`/orgs/${orgId}/departments`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateDepartment: (
    orgId: string,
    deptId: string,
    payload: { parent_id?: string; name: string; sort_order?: number },
  ) =>
    api<{ department: OrgDepartmentItem }>(
      `/orgs/${orgId}/departments/${deptId}`,
      {
        method: "PUT",
        body: JSON.stringify(payload),
      },
    ),
  deleteDepartment: (orgId: string, deptId: string) =>
    api(`/orgs/${orgId}/departments/${deptId}`, { method: "DELETE" }),

  listGroups: (orgId: string) =>
    api<{ items: OrgGroupItem[] }>(`/orgs/${orgId}/groups`),
  createGroup: (orgId: string, payload: { name: string; description?: string }) =>
    api<{ group: OrgGroupItem }>(`/orgs/${orgId}/groups`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateGroup: (
    orgId: string,
    groupId: string,
    payload: { name: string; description?: string },
  ) =>
    api<{ group: OrgGroupItem }>(`/orgs/${orgId}/groups/${groupId}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  listGroupMembers: (
    orgId: string,
    groupId: string,
    params: {
      page?: number;
      pageSize?: number;
      keyword?: string;
      departmentId?: string;
      accountType?: string;
      status?: string;
    } = {},
  ) => {
    const query = new URLSearchParams();
    query.set("page", String(params.page ?? 1));
    query.set("page_size", String(params.pageSize ?? 20));
    if (params.keyword) query.set("keyword", params.keyword);
    if (params.departmentId) query.set("department_id", params.departmentId);
    if (params.accountType) query.set("account_type", params.accountType);
    if (params.status) query.set("status", params.status);
    return api<OrgGroupMembersPageResponse>(
      `/orgs/${orgId}/groups/${groupId}/members?${query.toString()}`,
    );
  },
  batchAddGroupMembers: (
    orgId: string,
    groupId: string,
    payload: {
      user_ids?: string[];
      department_id?: string;
      include_sub_departments?: boolean;
    },
  ) =>
    api<{ added: number; skipped: number }>(
      `/orgs/${orgId}/groups/${groupId}/members/batch-add`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    ),
  batchRemoveGroupMembers: (
    orgId: string,
    groupId: string,
    payload: { user_ids?: string[]; remove_suspended?: boolean },
  ) =>
    api<{ removed: number }>(
      `/orgs/${orgId}/groups/${groupId}/members/batch-remove`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    ),
  batchTransferGroupMembers: (
    orgId: string,
    groupId: string,
    payload: {
      target_group_id: string;
      user_ids: string[];
      mode: "move" | "copy";
    },
  ) =>
    api<{ added: number; skipped: number; removed: number }>(
      `/orgs/${orgId}/groups/${groupId}/members/batch-transfer`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    ),
  resolveGroupMemberIdentifiers: (
    orgId: string,
    groupId: string,
    identifiers: string[],
  ) =>
    api<OrgGroupResolveResponse>(
      `/orgs/${orgId}/groups/${groupId}/members/resolve`,
      {
        method: "POST",
        body: JSON.stringify({ identifiers }),
      },
    ),
  checkGroupMembership: (orgId: string, groupId: string, userIds: string[]) =>
    api<{ existing_user_ids: string[] }>(
      `/orgs/${orgId}/groups/${groupId}/members/check`,
      {
        method: "POST",
        body: JSON.stringify({ user_ids: userIds }),
      },
    ),
  deleteGroup: (orgId: string, groupId: string) =>
    api(`/orgs/${orgId}/groups/${groupId}`, { method: "DELETE" }),

  listApps: (orgId: string) =>
    api<{ items: OrgAppItem[] }>(`/orgs/${orgId}/apps`),
  listScopes: (orgId: string) =>
    api<{ items: OrgScopeOption[] }>(`/orgs/${orgId}/scopes`),
  listAvailableAPIResources: (orgId: string) =>
    api<{ items: AvailableAPIResourceOption[] }>(
      `/orgs/${orgId}/api-resources/available`,
    ),
  listAppDelegates: (orgId: string, appId: string) =>
    api<{ items: OrgResourceDelegateItem[] }>(
      `/orgs/${orgId}/apps/${encodeURIComponent(appId)}/delegates`,
    ),
  upsertAppDelegate: (
    orgId: string,
    appId: string,
    payload: { user_id: string; permission_level: "read" | "manage" },
  ) =>
    api(`/orgs/${orgId}/apps/${encodeURIComponent(appId)}/delegates`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteAppDelegate: (orgId: string, appId: string, userId: string) =>
    api(
      `/orgs/${orgId}/apps/${encodeURIComponent(appId)}/delegates/${encodeURIComponent(userId)}`,
      { method: "DELETE" },
    ),
  listGroupDelegates: (orgId: string, groupId: string) =>
    api<{ items: OrgResourceDelegateItem[] }>(
      `/orgs/${orgId}/groups/${encodeURIComponent(groupId)}/delegates`,
    ),
  upsertGroupDelegate: (
    orgId: string,
    groupId: string,
    payload: { user_id: string; permission_level: "read" | "manage" },
  ) =>
    api(`/orgs/${orgId}/groups/${encodeURIComponent(groupId)}/delegates`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteGroupDelegate: (orgId: string, groupId: string, userId: string) =>
    api(
      `/orgs/${orgId}/groups/${encodeURIComponent(groupId)}/delegates/${encodeURIComponent(userId)}`,
      { method: "DELETE" },
    ),
  uploadAppIcon: async (orgId: string, dataUrl: string): Promise<string> => {
    const [meta, base64] = dataUrl.split(",");
    const mimeMatch = meta?.match(/data:([^;]+);base64/);
    const mime = mimeMatch?.[1] || "image/webp";
    const binary = atob(base64 || "");
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i += 1) {
      bytes[i] = binary.charCodeAt(i);
    }
    const formData = new FormData();
    formData.append("file", new Blob([bytes], { type: mime }), "app-icon.webp");
    const res = await api<{ data?: { url?: string }; url?: string }>(
      `/orgs/${orgId}/apps/icon`,
      {
        method: "POST",
        timeout_ms: 30000,
        body: formData,
      },
    );
    const url = res.data?.url || res.url || "";
    if (!url) {
      throw new Error("failed to upload application icon");
    }
    return url;
  },
  createApp: (
    orgId: string,
    payload: {
      name: string;
      description?: string;
      icon_url?: string;
      redirect_uris: string[];
      post_logout_redirect_uris?: string[];
      frontchannel_logout_uri?: string;
      allow_get_session_logout?: boolean;
      scopes: string[];
      access_scope?: "all_users" | "org_members" | "restricted_groups";
      grant_types?: string[];
      allowed_audiences?: string[];
    },
  ) =>
    api<{ app: OrgAppItem; client_secret: string }>(`/orgs/${orgId}/apps`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateApp: (
    orgId: string,
    appId: string,
    payload: {
      name: string;
      description?: string;
      icon_url?: string;
      redirect_uris: string[];
      post_logout_redirect_uris?: string[];
      frontchannel_logout_uri?: string;
      allow_get_session_logout?: boolean;
      scopes: string[];
      access_scope?: "all_users" | "org_members" | "restricted_groups";
      grant_types?: string[];
      allowed_audiences?: string[];
    },
  ) =>
    api<{ app: OrgAppItem }>(`/orgs/${orgId}/apps/${appId}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  resetAppSecret: (orgId: string, appId: string) =>
    api<{ client_secret: string }>(`/orgs/${orgId}/apps/${appId}/reset-secret`, {
      method: "POST",
    }),
  deleteApp: (orgId: string, appId: string) =>
    api(`/orgs/${orgId}/apps/${appId}`, { method: "DELETE" }),
  listAppAccessGroups: (orgId: string, appId: string) =>
    api<{
      items: Array<{ group_id: string; group_name?: string }>;
      access_scope?: "all_users" | "org_members" | "restricted_groups";
    }>(`/orgs/${orgId}/apps/${appId}/access-groups`),
  updateAppAccessGroups: (
    orgId: string,
    appId: string,
    groupIds: string[],
    accessScope?: "all_users" | "org_members" | "restricted_groups",
  ) =>
    api(`/orgs/${orgId}/apps/${appId}/access-groups`, {
      method: "PUT",
      body: JSON.stringify({ group_ids: groupIds, access_scope: accessScope }),
    }),

  listPermissionCatalog: (orgId: string) =>
    api<{ items: PermissionMetaItem[] }>(`/orgs/${orgId}/permissions`),
  listRoles: (orgId: string) =>
    api<{ items: RBACRoleItem[] }>(`/orgs/${orgId}/roles`),
  createRole: (
    orgId: string,
    payload: {
      code: string;
      name: string;
      description?: string;
      data_scope?: "all" | "department_and_sub" | "self";
      permissions: string[];
    },
  ) =>
    api<{ role: RBACRoleItem }>(`/orgs/${orgId}/roles`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateRole: (
    orgId: string,
    roleId: string,
    payload: {
      name: string;
      description?: string;
      data_scope?: "all" | "department_and_sub" | "self";
      permissions: string[];
    },
  ) =>
    api<{ role: RBACRoleItem }>(`/orgs/${orgId}/roles/${roleId}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteRole: (orgId: string, roleId: string) =>
    api(`/orgs/${orgId}/roles/${roleId}`, { method: "DELETE" }),
  listRoleBindings: (orgId: string) =>
    api<{ items: RoleBindingItem[] }>(`/orgs/${orgId}/role-bindings`),
  createRoleBinding: (
    orgId: string,
    payload: {
      subject_type: "user" | "group" | "department";
      subject_id: string;
      role_id: string;
    },
  ) =>
    api<{ binding: RoleBindingItem }>(`/orgs/${orgId}/role-bindings`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  deleteRoleBinding: (orgId: string, bindingId: string) =>
    api(`/orgs/${orgId}/role-bindings/${bindingId}`, { method: "DELETE" }),

  listEmailDomains: (orgId: string) =>
    api<{
      items: OrgEmailDomainRecord[];
      allowed_email_domains: string[];
      restrict_email_domain_platform_register: boolean;
    }>(`/orgs/${orgId}/email-domains`),
  addEmailDomain: (orgId: string, domainName: string) =>
    api<{ domain: OrgEmailDomainRecord }>(`/orgs/${orgId}/email-domains`, {
      method: "POST",
      body: JSON.stringify({ domain: domainName }),
    }),
  verifyEmailDomain: (orgId: string, domainName: string) =>
    api<{ domain: OrgEmailDomainRecord; organization: OrganizationItem }>(
      `/orgs/${orgId}/email-domains/${encodeURIComponent(domainName)}/verify`,
      { method: "POST", timeout_ms: 35000 },
    ),
  deleteEmailDomain: (orgId: string, domainName: string) =>
    api<{ ok: boolean; organization: OrganizationItem }>(
      `/orgs/${orgId}/email-domains/${encodeURIComponent(domainName)}`,
      { method: "DELETE" },
    ),

  listAccessLogs: (orgId: string, page = 1, pageSize = 20) =>
    api<{ items: OrgAccessLogItem[]; total: number }>(
      `/orgs/${orgId}/access-logs?page=${page}&page_size=${pageSize}`,
    ),
};
