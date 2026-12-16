export type AppResourceType = "menu" | "button" | "api";

export type AppResourceItem = {
  id: string;
  app_id: string;
  parent_id?: string;
  code: string;
  name: string;
  type: AppResourceType;
  http_method?: string;
  path?: string;
  sort_order: number;
  enabled: boolean;
  description?: string;
  meta_json?: string;
  created_at?: string;
  updated_at?: string;
};

export type AppResourceNode = AppResourceItem & {
  children?: AppResourceNode[];
};

export type AppRoleItem = {
  id: string;
  app_id: string;
  code: string;
  name: string;
  description?: string;
  enabled: boolean;
  resource_ids?: string[];
  created_at?: string;
  updated_at?: string;
};

export type AppRoleBindingSubjectType = "user" | "group" | "department";

export type AppRoleBindingItem = {
  id: string;
  app_id: string;
  role_id: string;
  role_code?: string;
  role_name?: string;
  subject_type: AppRoleBindingSubjectType;
  subject_id: string;
  subject_name?: string;
  subject_email?: string;
  include_sub_departments?: boolean;
  created_at?: string;
};

export type AppRoleSummary = {
  id: string;
  code: string;
  name: string;
};

export type UserAppPermissionsResult = {
  app_id: string;
  client_id?: string;
  user_id: string;
  roles: AppRoleSummary[];
  permissions: string[];
  resource_tree: AppResourceNode[];
};
