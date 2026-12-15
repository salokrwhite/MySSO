import { resolveSafeImageURL } from "../../utils/safeRedirect";
import { translateCommonBackendError } from "../../utils/authErrors";

export type PublicSettings = {
  data?: {
    site_name?: string;
    site_name_en?: string;
    site_logo_data_url?: string;
    site_footer_text?: string;
    frontend_base_url?: string;
    oidc_first_party_client_id?: string;
    oidc_auto_approve_client_ids?: string[];
    oidc_auto_approve_redirect_hosts?: string[];
  };
};

export type PublicApp = {
  data?: {
    id?: string;
    client_id?: string;
    name?: string;
    icon_url?: string;
    description?: string;
    org_locked?: boolean;
  };
};

export type CurrentUserResponse = {
  user?: {
    id?: string;
    email?: string;
    phone?: string;
    display_name?: string;
    role?: string;
    account_type?: "personal" | "managed";
    avatar_url?: string;
  };
  active_org_id?: string;
  organizations?: Array<{
    org_id: string;
    name: string;
    slug: string;
    org_type?: string;
    org_status?: string;
    member_status?: string;
  }>;
};

export type CurrentUser = {
  id: string;
  email: string;
  phone: string;
  displayName: string;
  role: string;
  avatarURL: string;
};

export type PermissionItem = {
  key: string;
  title: string;
  description: string;
};

function normalizeHost(value: string) {
  return value.trim().toLowerCase();
}

function getAuthority(rawURL: string) {
  try {
    return normalizeHost(new URL(rawURL).host);
  } catch {
    return "";
  }
}

function matchesApprovedRedirect(redirectURI: string, approvedValues: string[]) {
  let redirectURL: URL;
  try {
    redirectURL = new URL(redirectURI);
  } catch {
    return false;
  }
  const redirectHost = normalizeHost(redirectURL.hostname);
  const redirectAuthority = normalizeHost(redirectURL.host);
  return approvedValues.some((value) => {
    const normalized = normalizeHost(value);
    if (!normalized) {
      return false;
    }
    if (normalized.includes("://")) {
      try {
        return redirectAuthority === normalizeHost(new URL(normalized).host);
      } catch {
        return false;
      }
    }
    if (normalized.includes(":")) {
      return redirectAuthority === normalized;
    }
    return redirectHost === normalized;
  });
}

export function shouldAutoApproveAuthorization(
  clientID: string,
  redirectURI: string,
  settings?: PublicSettings["data"]
) {
  const approvedClientIDs = new Set(
    [
      settings?.oidc_first_party_client_id || "",
      ...(settings?.oidc_auto_approve_client_ids || [])
    ]
      .map((item) => item.trim())
      .filter(Boolean)
  );
  if (approvedClientIDs.has(clientID.trim())) {
    const approvedHosts = [
      getAuthority(settings?.frontend_base_url || ""),
      ...(settings?.oidc_auto_approve_redirect_hosts || []).map(normalizeHost)
    ].filter(Boolean);
    return matchesApprovedRedirect(redirectURI, approvedHosts);
  }
  return false;
}

export function getFallbackAppDisplayName(clientID: string, redirectURI: string) {
  try {
    const hostname = new URL(redirectURI).hostname.replace(/^www\./, "");
    return hostname || clientID;
  } catch {
    return clientID;
  }
}

export function resolveAssetURL(asset: string, backendOrigin: string) {
  return resolveSafeImageURL(asset, backendOrigin);
}

export function getFaviconURL(redirectURI: string) {
  try {
    const url = new URL(redirectURI);
    return `${url.origin}/favicon.ico`;
  } catch {
    return "";
  }
}

export function buildPromptValueForReauth(rawPrompt: string) {
  const tokens = rawPrompt
    .split(/\s+/)
    .map((item) => item.trim())
    .filter(Boolean)
    .filter((item) => item !== "none" && item !== "login");
  tokens.push("login");
  return Array.from(new Set(tokens)).join(" ");
}

export function buildSilentAuthorizationPrompt() {
  return "none";
}

export function getUserInitial(currentUser?: CurrentUser) {
  const source = currentUser?.displayName || currentUser?.email || "";
  return source.trim().slice(0, 1).toUpperCase() || "U";
}

export function getRequestedPermissions(scope: string, t: (key: string, options?: Record<string, unknown>) => string): PermissionItem[] {
  const scopes = Array.from(new Set(scope.split(/\s+/).map((item) => item.trim()).filter(Boolean)));
  return scopes.map((item) => {
    switch (item) {
      case "openid":
        return {
          key: item,
          title: t("auth.authorize.scopes.openidTitle"),
          description: t("auth.authorize.scopes.openidDesc")
        };
      case "profile":
        return {
          key: item,
          title: t("auth.authorize.scopes.profileTitle"),
          description: t("auth.authorize.scopes.profileDesc")
        };
      case "email":
        return {
          key: item,
          title: t("auth.authorize.scopes.emailTitle"),
          description: t("auth.authorize.scopes.emailDesc")
        };
      case "phone":
        return {
          key: item,
          title: t("auth.authorize.scopes.phoneTitle"),
          description: t("auth.authorize.scopes.phoneDesc")
        };
      case "country":
        return {
          key: item,
          title: t("auth.authorize.scopes.countryTitle"),
          description: t("auth.authorize.scopes.countryDesc")
        };
      case "gateway.read":
        return {
          key: item,
          title: t("auth.authorize.scopes.gatewayReadTitle"),
          description: t("auth.authorize.scopes.gatewayReadDesc")
        };
      default:
        return {
          key: item,
          title: t("auth.authorize.scopes.customTitle", { scope: item }),
          description: t("auth.authorize.scopes.customDesc")
        };
    }
  });
}

export function translateAuthorizeError(rawMessage: string, t: (key: string, options?: Record<string, unknown>) => string) {
  const normalizedMessage = rawMessage.trim();
  const lowerCasedMessage = normalizedMessage.toLowerCase();
  const rejectedPrefix = "application rejected:";
  const bannedPrefix = "application access banned:";

  if (lowerCasedMessage.startsWith(rejectedPrefix)) {
    return t("auth.authorize.errors.applicationRejectedWithReason", {
      reason: normalizedMessage.slice(rejectedPrefix.length).trim()
    });
  }

  if (lowerCasedMessage.startsWith(bannedPrefix)) {
    return t("auth.authorize.errors.applicationAccessBannedWithReason", {
      reason: normalizedMessage.slice(bannedPrefix.length).trim()
    });
  }

  switch (lowerCasedMessage) {
    case "application rejected":
      return t("auth.authorize.errors.applicationRejected");
    case "application access restricted":
      return t("auth.authorize.errors.applicationAccessRestricted");
    case "application access banned":
      return t("auth.authorize.errors.applicationAccessBanned");
    case "application not approved":
      return t("auth.authorize.errors.applicationNotApproved");
    case "application disabled":
      return t("auth.authorize.errors.applicationDisabled");
    case "application not found":
      return t("auth.authorize.errors.applicationNotFound");
    case "forbidden":
      return t("auth.authorize.errors.forbidden");
    case "unsupported response_type":
      return t("auth.authorize.errors.unsupportedResponseType");
    case "redirect_uri mismatch":
      return t("auth.authorize.errors.redirectUriMismatch");
    case "scope not allowed":
      return t("auth.authorize.errors.scopeNotAllowed");
    case "openid scope is required":
      return t("auth.authorize.errors.openidScopeRequired");
    case "code_challenge_method requires code_challenge":
      return t("auth.authorize.errors.codeChallengeMethodRequiresCodeChallenge");
    case "unsupported code_challenge_method":
      return t("auth.authorize.errors.unsupportedCodeChallengeMethod");
    case "prompt none must not be combined with other values":
      return t("auth.authorize.errors.promptNoneMustNotBeCombinedWithOtherValues");
    case "invalid max_age":
      return t("auth.authorize.errors.invalidMaxAge");
    case "acr_values_not_satisfied":
      return t("auth.authorize.errors.acrValuesNotSatisfied");
    case "consent_required":
      return t("auth.authorize.errors.consentRequired");
    case "login_required":
      return t("auth.authorize.errors.loginRequired");
    case "authorize failed":
      return t("auth.authorize.errors.authorizeFailed");
    case "failed to load authorization settings":
      return t("auth.authorize.errors.loadAuthorizationSettingsFailed");
    case "network request failed":
      return t("auth.authorize.errors.networkRequestFailed");
    default: {
      if (lowerCasedMessage.startsWith("api endpoint returned html instead of json")) {
        return t("auth.authorize.errors.apiReturnedHtml");
      }
      const commonTranslated = translateCommonBackendError(normalizedMessage, t);
      return commonTranslated || rawMessage;
    }
  }
}

