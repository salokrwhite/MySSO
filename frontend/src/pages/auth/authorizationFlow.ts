import { api } from "../../api/client";
import { fetchAndSyncIdentityContext, getActiveOrgId } from "../../identitySession";
import { resolveSafeExternalRedirectURL } from "../../utils/safeRedirect";

type PublicAppAutoApprove = {
  data?: {
    auto_approve?: boolean;
  };
};

export type AuthorizationParams = {
  client_id: string;
  redirect_uri: string;
  response_type: string;
  scope: string;
  state: string;
  nonce: string;
  code_challenge: string;
  code_challenge_method: string;
  prompt: string;
  max_age: string;
  acr_values: string;
};

export function readAuthorizationParams(searchParams: URLSearchParams): AuthorizationParams {
  return {
    client_id: searchParams.get("client_id") || "",
    redirect_uri: searchParams.get("redirect_uri") || "",
    response_type: searchParams.get("response_type") || "code",
    scope: searchParams.get("scope") || "openid",
    state: searchParams.get("state") || "",
    nonce: searchParams.get("nonce") || "",
    code_challenge: searchParams.get("code_challenge") || "",
    code_challenge_method: searchParams.get("code_challenge_method") || "",
    prompt: searchParams.get("prompt") || "",
    max_age: searchParams.get("max_age") || "",
    acr_values: searchParams.get("acr_values") || ""
  };
}

export async function shouldAutoApproveAuthorization(params: AuthorizationParams) {
  const clientID = params.client_id.trim();
  const redirectURI = params.redirect_uri.trim();
  if (!clientID || !redirectURI) {
    return false;
  }
  const result = await api<PublicAppAutoApprove>(
    `/public/apps/${encodeURIComponent(clientID)}?redirect_uri=${encodeURIComponent(redirectURI)}`,
  ).catch(() => null);
  return result?.data?.auto_approve === true;
}

export async function authorizeAndRedirect(
  params: AuthorizationParams,
  explicitActiveOrgId?: string,
) {
  let expectedActiveOrgId: string;
  if (explicitActiveOrgId !== undefined) {
    expectedActiveOrgId = explicitActiveOrgId.trim();
  } else {
    expectedActiveOrgId = await fetchAndSyncIdentityContext({ force: true })
      .then((ctx) => (ctx.activeOrgId || "").trim())
      .catch(() => getActiveOrgId());
  }
  const result = await api<{ redirect_url?: string }>("/auth/authorize", {
    method: "POST",
    body: JSON.stringify({
      ...params,
      consent_accepted: true,
      expected_active_org_id: expectedActiveOrgId,
    })
  });
  const safeRedirectURL = resolveSafeExternalRedirectURL(result.redirect_url);
  if (!safeRedirectURL) {
    throw new Error("authorize failed");
  }
  window.location.assign(safeRedirectURL);
}
