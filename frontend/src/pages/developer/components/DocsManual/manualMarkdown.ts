import { FALLBACK_OIDC_SCOPE_DEFINITIONS } from "../../../../constants/oidcScopes";
import type { ScopeDefinition } from "../../../../types/rbac";

export function getAvailableScopes(scopes: ScopeDefinition[]): ScopeDefinition[] {
  return scopes.length > 0 ? scopes : FALLBACK_OIDC_SCOPE_DEFINITIONS;
}

type ManualTranslator = (key: string) => string;

const KNOWN_SCOPE_KEYS = new Set([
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

export function getScopeDisplayMeta(
  scope: Pick<ScopeDefinition, "key" | "display_name" | "description">,
  t: ManualTranslator,
) {
  if (!KNOWN_SCOPE_KEYS.has(scope.key)) {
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
