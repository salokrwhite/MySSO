export type SharedAppAccessScope = "all_users" | "org_members" | "restricted_groups";

export type SharedAppRecord = {
  id: string;
  name: string;
  client_id: string;
  icon_url?: string;
  org_id?: string;
  org_name?: string;
  status: string;
  access_scope?: SharedAppAccessScope;
  scopes?: string[];
};

export type SharedAppGroupOption = {
  id: string;
  name: string;
};
