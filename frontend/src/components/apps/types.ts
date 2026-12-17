import type { SharedAppAccessScope } from "../../types/rbac";

export type { SharedAppAccessScope };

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
