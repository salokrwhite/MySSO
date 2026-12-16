export type OrgSettings = {
  require_mfa: boolean;
  enable_password_login: boolean;
  enable_magic_link_login?: boolean;
  enable_passkey_login: boolean;
  enable_qr_login?: boolean;
  restrict_app_login_to_org: boolean;
  password_max_age_days?: number;
  allowed_email_domains?: string[];
  restrict_email_domain_platform_register?: boolean;
  login_ip_allowlist?: string;
  login_time_window_enabled?: boolean;
  login_time_window_start?: string;
  login_time_window_end?: string;
  login_time_window_days?: string;
  login_time_window_timezone?: string;
};

export type OrganizationItem = {
  id: string;
  slug: string;
  name: string;
  logo_url: string;
  description: string;
  org_type: "enterprise";
  status: "active" | "disabled";
  owner_user_id: string;
  settings: OrgSettings;
  deletion_requested_at?: string;
  deletion_scheduled_at?: string;
  created_at: string;
  updated_at: string;
};

export type OrgDeletionCheck = {
  can_delete: boolean;
  is_owner: boolean;
  app_count: number;
  other_member_count: number;
  deletion_requested_at?: string;
  deletion_scheduled_at?: string;
};

export type OrgOverviewResponse = {
  organization: OrganizationItem;
  permissions: string[];
  delegated_apps?: Record<string, "read" | "manage">;
  delegated_groups?: Record<string, "read" | "manage">;
  stats: {
    member_count: number;
    department_count: number;
    group_count: number;
    app_count: number;
    role_count: number;
  };
};

export type OrgResourceDelegateItem = {
  id: string;
  org_id: string;
  resource_type: "app" | "group";
  resource_id: string;
  user_id: string;
  permission_level: "read" | "manage";
  created_by?: string;
  created_at?: string;
  updated_at?: string;
  user_email?: string;
  user_display_name?: string;
};

export type AvailableAPIResourceOption = {
  id: string;
  org_id?: string;
  identifier: string;
  name: string;
  description?: string;
  scopes: string[];
  enabled: boolean;
};

export type OrgMemberItem = {
  id: string;
  org_id: string;
  user_id: string;
  status: "active" | "suspended";
  employee_no: string;
  title: string;
  joined_at: string;
  email?: string;
  phone?: string;
  display_name?: string;
  account_type?: "personal" | "managed";
  user_status?: string;
  department_ids?: string[];
  role_ids?: string[];
  role_names?: string[];
  direct_role_ids?: string[];
  direct_role_names?: string[];
};

export type OrgDepartmentItem = {
  id: string;
  org_id: string;
  parent_id: string;
  path: string;
  name: string;
  sort_order: number;
  created_at: string;
};

export type OrgGroupItem = {
  id: string;
  org_id: string;
  name: string;
  description: string;
  member_count: number;
  managed_count: number;
  personal_count: number;
  created_at: string;
};

export type OrgGroupMemberItem = {
  user_id: string;
  email: string;
  phone?: string;
  display_name: string;
  account_type: "personal" | "managed";
  status: "active" | "suspended";
  employee_no: string;
  title: string;
  department_ids: string[];
  added_at: string;
};

export type OrgGroupMemberSummary = {
  total: number;
  managed_count: number;
  personal_count: number;
  suspended_count: number;
};

export type OrgGroupMembersPageResponse = {
  items: OrgGroupMemberItem[];
  total: number;
  page: number;
  page_size: number;
  summary: OrgGroupMemberSummary;
};

export type OrgGroupResolveItem = {
  identifier: string;
  member: OrgMemberItem;
  already_in_group: boolean;
};

export type OrgGroupResolveResponse = {
  matched: OrgGroupResolveItem[];
  not_found: string[];
};

export type AppAccessScope = "all_users" | "org_members" | "restricted_groups";

export type OrgAppItem = {
  id: string;
  org_id: string;
  name: string;
  icon_url: string;
  client_id: string;
  has_client_secret?: boolean;
  redirect_uris: string[];
  post_logout_redirect_uris?: string[];
  frontchannel_logout_uri?: string;
  allow_get_session_logout?: boolean;
  scopes: string[];
  grant_types?: string[];
  allowed_audiences?: string[];
  status: string;
  access_scope?: AppAccessScope;
  description: string;
  review_comment?: string;
  created_at: string;
};

export type OrgScopeOption = {
  key: string;
  display_name: string;
  description?: string;
  enabled?: boolean;
};

export type RBACRoleItem = {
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

export type RoleBindingItem = {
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

export type PermissionMetaItem = {
  code: string;
  group: string;
  label: string;
  description: string;
};

export type OrgInvitationRecord = {
  id: string;
  org_id: string;
  email: string;
  role_id: string;
  department_id: string;
  token: string;
  status: string;
  expires_at: string;
  created_at: string;
};

export type OrgEmailDomainRecord = {
  domain: string;
  org_id: string;
  verification_token?: string;
  status: "pending" | "verified";
  dns_txt_host: string;
  dns_txt_value?: string;
  verified_at?: string;
  created_at: string;
  updated_at: string;
};

export type OrgAccessLogItem = {
  id: string;
  org_id?: string;
  actor_id: string;
  actor_name?: string;
  actor_email?: string;
  action: string;
  target_type: string;
  target_id: string;
  detail?: Record<string, unknown>;
  created_at: string;
};
