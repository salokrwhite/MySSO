import type { ScopeDefinition } from "../types/rbac";

export type FallbackOidcScopeDefinition = ScopeDefinition & {
  enabled: boolean;
  developer_selectable: boolean;
  builtin: boolean;
};

export const FALLBACK_OIDC_SCOPE_DEFINITIONS: FallbackOidcScopeDefinition[] = [
  {
    key: "openid",
    display_name: "OpenID",
    description: "OIDC base scope used to identify the user.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "profile",
    display_name: "Profile",
    description: "Allows reading basic public profile fields.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "email",
    display_name: "Email",
    description: "Allows reading the user's email address.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "phone",
    display_name: "Phone",
    description: "Allows reading the user's phone number.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "country",
    display_name: "Country",
    description: "Allows reading the user's country or region.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "role",
    display_name: "Role",
    description: "Allows reading user roles.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "gateway.read",
    display_name: "Protected API Access",
    description: "Allows access to platform APIs protected by this scope.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "org",
    display_name: "Organization Info",
    description: "Allows reading active organization ID, slug, name, and departments.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "groups",
    display_name: "Organization Groups",
    description: "Allows reading the user's group memberships in the active organization.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
  {
    key: "roles",
    display_name: "Organization Roles",
    description: "Allows reading the user's RBAC role codes in the active organization.",
    enabled: true,
    developer_selectable: true,
    builtin: true,
  },
];
