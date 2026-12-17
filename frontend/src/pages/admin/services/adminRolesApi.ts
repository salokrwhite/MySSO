import { api } from "../../../api/client";
import type { PermissionMetaItem } from "../../../types/rbac";

export type AdminRBACRoleItem = {
  id: string;
  scope: "platform" | "org";
  org_id: string;
  code: string;
  name: string;
  description: string;
  is_builtin: boolean;
  data_scope: "all" | "department_and_sub" | "self";
  permissions: string[];
  created_at: string;
};

export type AdminRoleBindingItem = {
  id: string;
  scope: "platform" | "org";
  org_id: string;
  subject_type: "user" | "group" | "department";
  subject_id: string;
  subject_name?: string;
  role_id: string;
  role_code?: string;
  role_name?: string;
  created_at: string;
};

export type AdminRoleMutationInput = {
  code?: string;
  name: string;
  description?: string;
  permissions: string[];
};

export async function fetchAdminRoles() {
  return api<{ items: AdminRBACRoleItem[] }>("/admin/roles");
}

export async function fetchAdminRoleBindings(page: number, pageSize: number) {
  const qs = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  });
  return api<{ items: AdminRoleBindingItem[]; total?: number }>(
    `/admin/role-bindings?${qs.toString()}`,
  );
}

export async function fetchAdminPermissionsCatalog() {
  return api<{ items: PermissionMetaItem[] }>("/admin/permissions");
}

export async function createAdminRole(input: AdminRoleMutationInput) {
  return api("/admin/roles", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function updateAdminRole(
  roleId: string,
  input: AdminRoleMutationInput,
) {
  return api(`/admin/roles/${encodeURIComponent(roleId)}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function deleteAdminRole(roleId: string) {
  return api(`/admin/roles/${encodeURIComponent(roleId)}`, {
    method: "DELETE",
  });
}

export async function createAdminRoleBinding(input: {
  user_id: string;
  role_id: string;
}) {
  return api("/admin/role-bindings", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function deleteAdminRoleBinding(bindingId: string) {
  return api(`/admin/role-bindings/${encodeURIComponent(bindingId)}`, {
    method: "DELETE",
  });
}
