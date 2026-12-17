export type PermissionMetaItem = {
  code: string;
  group: string;
  label: string;
  description: string;
};

export type AppAccessScope = "all_users" | "org_members" | "restricted_groups";
export type SharedAppAccessScope = AppAccessScope;

export type ScopeDefinition = {
  key: string;
  display_name: string;
  description: string;
  claims?: string[];
  builtin?: boolean;
  system?: boolean;
  enabled?: boolean;
  created_at?: string;
  updated_at?: string;
};
