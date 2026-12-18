import type { TFunction } from "i18next";
import type { HelpDocItem } from "../../user/help/types";
import { buildAccessControlDoc } from "./chapters/accessControl";
import { buildAppPermissionsDoc } from "./chapters/appPermissions";
import { buildAuthTokensDoc } from "./chapters/authTokens";
import { buildGatewayAuthDoc } from "./chapters/gatewayAuth";
import { buildLogoutSessionDoc } from "./chapters/logoutSession";
import { buildM2MOpenapiDoc } from "./chapters/m2mOpenapi";
import { buildQuickstartDoc } from "./chapters/quickstart";
import { buildScopesClaimsDoc } from "./chapters/scopesClaims";
import {
  buildManualContext,
  type OrgManualScopeItem,
} from "./chapters/shared";
import { buildTroubleshootingDoc } from "./chapters/troubleshooting";

export type { OrgManualScopeItem };

export function buildOrgManualDocs(
  scopes: OrgManualScopeItem[],
  t: TFunction,
): HelpDocItem[] {
  const ctx = buildManualContext(scopes, t);
  return [
    buildQuickstartDoc(ctx),
    buildAuthTokensDoc(ctx),
    buildScopesClaimsDoc(ctx),
    buildM2MOpenapiDoc(ctx),
    buildGatewayAuthDoc(ctx),
    buildAppPermissionsDoc(ctx),
    buildLogoutSessionDoc(ctx),
    buildAccessControlDoc(ctx),
    buildTroubleshootingDoc(ctx),
  ];
}
