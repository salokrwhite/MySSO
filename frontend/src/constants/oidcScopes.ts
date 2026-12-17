import type { ScopeDefinition } from "../types/rbac";

export const DEFAULT_OIDC_SCOPE_KEYS = [
  "openid",
  "profile",
  "email",
  "phone",
  "offline_access",
] as const;

export const DEFAULT_MINIMAL_OIDC_SCOPE_KEYS = [
  "openid",
  "profile",
  "email",
] as const;

export const FALLBACK_OIDC_SCOPE_DEFINITIONS: ScopeDefinition[] = [
  {
    key: "openid",
    display_name: "OpenID",
    description: "Authenticate user identity (sub)",
    builtin: true,
    enabled: true,
  },
  {
    key: "profile",
    display_name: "Profile",
    description: "Read display name and profile attributes",
    builtin: true,
    enabled: true,
  },
  {
    key: "email",
    display_name: "Email",
    description: "Read email address and verification status",
    builtin: true,
    enabled: true,
  },
  {
    key: "phone",
    display_name: "Phone",
    description: "Read phone number and verification status",
    builtin: true,
    enabled: true,
  },
  {
    key: "offline_access",
    display_name: "Offline Access",
    description: "Issue refresh tokens for offline access",
    builtin: true,
    enabled: true,
  },
];
