import type { ScopeDefinition } from "../../types";

export function getAvailableScopes(scopes: ScopeDefinition[]) {
  return scopes.length > 0
    ? scopes
    : [
        {
          key: "openid",
          display_name: "OpenID",
          description: "OIDC base scope used to identify the user.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "profile",
          display_name: "Profile",
          description: "Allows reading basic public profile fields.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "email",
          display_name: "Email",
          description: "Allows reading the user's email address.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "phone",
          display_name: "Phone",
          description: "Allows reading the user's phone number.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "country",
          display_name: "Country",
          description: "Allows reading the user's country or region.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "role",
          display_name: "Role",
          description: "Allows reading user roles.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "gateway.read",
          display_name: "Protected API Access",
          description: "Allows access to platform APIs protected by this scope.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "org",
          display_name: "Organization Info",
          description: "Allows reading active organization ID, slug, name, and departments.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "groups",
          display_name: "Organization Groups",
          description: "Allows reading the user's group memberships in the active organization.",
          enabled: true,
          developer_selectable: true,
        },
        {
          key: "roles",
          display_name: "Organization Roles",
          description: "Allows reading the user's RBAC role codes in the active organization.",
          enabled: true,
          developer_selectable: true,
        },
      ];
}

type ManualTranslator = (key: string) => string;

export function getScopeDisplayMeta(
  scope: Pick<ScopeDefinition, "key" | "display_name" | "description">,
  t: ManualTranslator,
) {
  const knownKeys = new Set([
    "openid",
    "profile",
    "email",
    "phone",
    "country",
    "role",
    "gateway.read",
    "org",
    "groups",
    "roles",
  ]);
  if (!knownKeys.has(scope.key)) {
    return {
      displayName: scope.display_name,
      description: scope.description,
    };
  }
  return {
    displayName: t(`docsManual.scopeDefinitions.${scope.key}.displayName`),
    description: t(`docsManual.scopeDefinitions.${scope.key}.description`),
  };
}
