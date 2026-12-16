import type { NavigateFunction } from "react-router-dom";
import { getSafeRedirect, pickAllowedSearchParams, withUpdatedSearch } from "../../utils/urlState";
import { clearAuthChallenge, saveAuthChallenge } from "../../utils/challengeStorage";
import { sanitizeInternalPath } from "../../utils/safeRedirect";
import { applyPreferredLocaleFromSession } from "../../i18n/accountLocalePreference";
import i18n, {
  ACCOUNT_LOCALE_STORAGE_KEY,
  normalizeAccountLocale,
} from "../../i18n/accountLocale";
import { saveAuthorizationSession } from "./oidc";
import { authorizeAndRedirect, readAuthorizationParams, shouldAutoApproveAuthorization } from "./authorizationFlow";
import { buildStoredSessionMeta, persistBrowserAndTabSessionMeta, persistSessionAuth } from "../../authSession";
import {
  clearLocalIdentityContextOnly,
  fetchAndSyncIdentityContext,
  persistIdentityContext,
  resolvePostLoginDestination,
  switchActiveIdentity,
} from "../../identitySession";

export type AuthFlowUser = {
  id?: string;
  email?: string;
  display_name?: string;
  role: "admin" | "developer" | "user";
};

export type LoginFlowResponse = {
  requires_mfa?: boolean;
  requires_phone_binding?: boolean;
  requires_deletion_confirmation?: boolean;
  requires_step_up_verification?: boolean;
  requires_password_change?: boolean;
  requires_mfa_enrollment_setup?: boolean;
  challenge_token?: string;
  mfa_method?: "email" | "sms" | "totp";
  masked_target?: string;
  phone_binding_challenge_token?: string;
  phone_binding_reason?: string;
  deletion_challenge_token?: string;
  deletion_scheduled_at?: string;
  step_up_challenge_token?: string;
  step_up_mode?: "none" | "email" | "sms" | "email_and_sms";
  masked_email_target?: string;
  masked_phone_target?: string;
  password_change_challenge_token?: string;
  password_change_reason?: "forced" | "expired" | string;
  password_age_days?: number;
  password_max_age_days?: number;
  mfa_enrollment_challenge_token?: string;
  available_mfa_methods?: Array<"email" | "sms" | "totp">;
  recovery_codes?: string[];
  oidc_query?: string;
  org_id?: string;
  org_slug?: string;
  entry_path?: string;
  user?: AuthFlowUser;
};

type FlowContext = {
  locationSearch: string;
  navigate: NavigateFunction;
};

export async function handleLoginSuccessResult(
  result: { user: AuthFlowUser; entry_path?: string; org_id?: string },
  context: FlowContext,
) {
  const { locationSearch, navigate } = context;
  const searchParams = pickAllowedSearchParams(locationSearch);
  const hasAuthorizationContext = Boolean(searchParams.get("client_id"));
  const usesAuthorizationFlowSession =
    searchParams.get("auth_flow") === "authorization";
  clearAuthChallenge();
  const authenticatedAt = new Date().toISOString();
  if (hasAuthorizationContext && usesAuthorizationFlowSession) {
    clearLocalIdentityContextOnly();
    saveAuthorizationSession(result.user.role, authenticatedAt);
  } else {
    persistIdentityContext(null);
    persistSessionAuth(result.user.role, authenticatedAt);
  }
  localStorage.setItem(
    ACCOUNT_LOCALE_STORAGE_KEY,
    normalizeAccountLocale(i18n.language),
  );
  const profile =
    (await applyPreferredLocaleFromSession().catch(() => undefined)) ||
    result.user;
  if (!hasAuthorizationContext || !usesAuthorizationFlowSession) {
    persistBrowserAndTabSessionMeta(
      buildStoredSessionMeta(result.user.role, authenticatedAt, profile),
    );
  }
  if (hasAuthorizationContext) {
    const authorizationParams = readAuthorizationParams(searchParams);
    if (
      await shouldAutoApproveAuthorization(authorizationParams).catch(
        () => false,
      )
    ) {
      let resolvedActiveOrgId = (result.org_id || "").trim();
      if (!resolvedActiveOrgId) {
        const syncedCtx = await fetchAndSyncIdentityContext({ force: true }).catch(
          () => null,
        );
        resolvedActiveOrgId = (syncedCtx?.activeOrgId || "").trim();
      }
      await authorizeAndRedirect(authorizationParams, resolvedActiveOrgId);
      return true;
    }
    navigate({
      pathname: "/authorize",
      search: withUpdatedSearch(locationSearch, { prompt_login_satisfied: "1" }),
    });
    return true;
  }
  const redirect = getSafeRedirect(locationSearch);
  const identityCtx = await fetchAndSyncIdentityContext({ force: true }).catch(() => null);
  if (result.entry_path) {
    const safeEntry = sanitizeInternalPath(result.entry_path, "");
    if (safeEntry) {
      navigate(safeEntry, { replace: true });
      return true;
    }
  }
  const requestedOrg = (searchParams.get("org") || "").trim().toLowerCase();
  if (requestedOrg && identityCtx) {
    const matchedOrg = identityCtx.identities.find(
      (item) =>
        item.type === "org" &&
        (item.org_id?.toLowerCase() === requestedOrg ||
          item.org_slug?.toLowerCase() === requestedOrg),
    );
    if (matchedOrg?.org_id) {
      if (identityCtx.activeOrgId !== matchedOrg.org_id) {
        await switchActiveIdentity(matchedOrg.org_id).catch(() => undefined);
      }
      navigate(sanitizeInternalPath(matchedOrg.entry_path, "/me"), {
        replace: true,
      });
      return true;
    }
  }
  if (identityCtx) {
    const dest = resolvePostLoginDestination(identityCtx, {
      redirect,
      requestedOrg: searchParams.get("org") || "",
    });
    navigate(dest, { replace: true });
    return true;
  }
  if (redirect) {
    navigate(redirect, { replace: true });
    return true;
  }
  navigate(
    result.user.role === "admin" ? "/admin" : "/me",
    { replace: true },
  );
  return true;
}

export async function handleLoginFlowResult(
  result: LoginFlowResponse,
  context: FlowContext,
) {
  const { locationSearch, navigate } = context;
  const cleanSearch = pickAllowedSearchParams(locationSearch);
  const orgHint = (result.org_id || result.org_slug || "").trim();
  if (orgHint) {
    cleanSearch.set("org", orgHint);
  }
  const nextSearchStr = cleanSearch.toString() ? `?${cleanSearch.toString()}` : "";

  if (result.requires_mfa && result.challenge_token) {
    saveAuthChallenge("mfa", {
      challengeToken: result.challenge_token,
      mfaMethod: result.mfa_method || "",
      maskedTarget: result.masked_target || "",
    });
    navigate(
      {
        pathname: "/login-mfa",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (
    result.requires_deletion_confirmation &&
    result.deletion_challenge_token
  ) {
    saveAuthChallenge("deletion_confirm", {
      challengeToken: result.deletion_challenge_token,
      deletionScheduledAt: result.deletion_scheduled_at || "",
    });
    navigate(
      {
        pathname: "/login-deletion-confirm",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (result.requires_phone_binding && result.phone_binding_challenge_token) {
    saveAuthChallenge("phone_binding", {
      challengeToken: result.phone_binding_challenge_token,
      reason: result.phone_binding_reason || "delayed_login_threshold",
    });
    navigate(
      {
        pathname: "/phone-binding-required",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (result.requires_step_up_verification && result.step_up_challenge_token) {
    saveAuthChallenge("step_up", {
      challengeToken: result.step_up_challenge_token,
      stepUpMode: result.step_up_mode || "none",
      maskedEmailTarget: result.masked_email_target || "",
      maskedPhoneTarget: result.masked_phone_target || "",
    });
    navigate(
      {
        pathname: "/login-step-up",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (
    result.requires_password_change &&
    result.password_change_challenge_token
  ) {
    saveAuthChallenge("password_change", {
      challengeToken: result.password_change_challenge_token,
      reason: result.password_change_reason || "forced",
      ageDays: String(result.password_age_days ?? 0),
      maxAgeDays: String(result.password_max_age_days ?? 0),
    });
    navigate(
      {
        pathname: "/login/change-password",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (
    result.requires_mfa_enrollment_setup &&
    result.mfa_enrollment_challenge_token
  ) {
    saveAuthChallenge("mfa_enrollment", {
      challengeToken: result.mfa_enrollment_challenge_token,
      availableMethods: (result.available_mfa_methods || []).join(","),
    });
    navigate(
      {
        pathname: "/forced-mfa-enrollment",
        search: nextSearchStr,
      },
      { replace: true },
    );
    return true;
  }
  if (!result.user) {
    throw new Error("missing authenticated user payload");
  }
  return handleLoginSuccessResult(
    {
      user: result.user,
      entry_path: result.entry_path,
      org_id: result.org_id,
    },
    context,
  );
}
