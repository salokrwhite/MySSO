import { api, apiBlob } from "../../../api/client";
import { registerSessionCleanupHook } from "../../../auth/sessionCleanup";
import type { TOTPSetupData } from "../../../components/TOTPSetupPanel";
import { fetchAndSyncIdentityContext } from "../../../identitySession";
import { fetchPublicSettings, type PublicSettings } from "../../../publicSettings";
import {
  createSessionScopedCache,
  loadCachedResource,
  readSessionScopedCache,
  resetSessionScopedCache,
} from "../../../utils/sessionScopedCache";
import type { Consent, CurrentUser, PasskeyItem } from "../types";

export type PublicUserSettings = Pick<
  PublicSettings,
  | "user_center_announcement_enabled"
  | "user_center_announcement_content"
  | "enable_phone_verification"
  | "enable_totp_mfa"
  | "enable_passkey_login"
>;

export type PublicSiteBranding = Pick<
  PublicSettings,
  | "site_name"
  | "site_name_en"
  | "site_footer_text"
  | "site_icp_record_number"
  | "site_public_security_record_number"
>;

export type UserAccountOverview = {
  user: CurrentUser;
};

type PasskeyRegistrationOptionsResult = {
  challenge_token: string;
  options: any;
};

type PasskeyRegistrationVerifyResult = {
  item: PasskeyItem;
};

const overviewCache = createSessionScopedCache<UserAccountOverview>();
const consentsCache = createSessionScopedCache<Consent[]>();
const passkeysCache = createSessionScopedCache<PasskeyItem[]>();

export function clearUserSessionCaches() {
  resetSessionScopedCache(overviewCache);
  resetSessionScopedCache(consentsCache);
  resetSessionScopedCache(passkeysCache);
}

registerSessionCleanupHook(clearUserSessionCaches);

export async function fetchPublicUserSettings() {
  const settings = await fetchPublicSettings();
  return {
    data: {
      user_center_announcement_enabled:
        settings.user_center_announcement_enabled,
      user_center_announcement_content:
        settings.user_center_announcement_content,
      enable_phone_verification: settings.enable_phone_verification,
      enable_totp_mfa: settings.enable_totp_mfa,
      enable_passkey_login: settings.enable_passkey_login,
    } satisfies PublicUserSettings,
  };
}

export async function fetchPublicSiteBranding() {
  const settings = await fetchPublicSettings();
  return {
    data: {
      site_name: settings.site_name,
      site_name_en: settings.site_name_en,
      site_footer_text: settings.site_footer_text,
      site_icp_record_number: settings.site_icp_record_number,
      site_public_security_record_number:
        settings.site_public_security_record_number,
    } satisfies PublicSiteBranding,
  };
}

export async function fetchUserAccountOverview(
  sessionToken?: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    overviewCache,
    sessionToken || "",
    () => api<UserAccountOverview>("/me"),
    options,
  );
}

export function getCachedUserOverview(sessionToken?: string) {
  return readSessionScopedCache(overviewCache, sessionToken).value;
}

export async function fetchUserSection(
  section: "security" | "profile" | "privacy",
  sessionToken?: string,
) {
  const result = await api<UserAccountOverview>(`/me/${section}`);
  updateUserOverviewCache(result.user, sessionToken);
  return result;
}

export async function fetchUserConsents(
  sessionToken?: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    consentsCache,
    sessionToken || "",
    async () => {
      const result = await api<{ items: Consent[] }>("/consents");
      return result.items;
    },
    options,
  );
}

export async function fetchUserPasskeys(
  sessionToken?: string,
  options?: { force?: boolean },
) {
  return loadCachedResource(
    passkeysCache,
    sessionToken || "",
    async () => {
      const result = await api<{ items: PasskeyItem[] }>("/me/passkeys");
      return result.items;
    },
    options,
  );
}

export function updateUserOverviewCache(user: CurrentUser, sessionToken?: string) {
  const cache = readSessionScopedCache(overviewCache, sessionToken);
  cache.value = { user };
}

export function updateUserConsentsCache(items: Consent[], sessionToken?: string) {
  const cache = readSessionScopedCache(consentsCache, sessionToken);
  cache.value = items;
}

export function updateUserPasskeysCache(
  items: PasskeyItem[],
  sessionToken?: string,
) {
  const cache = readSessionScopedCache(passkeysCache, sessionToken);
  cache.value = items;
}

export async function updateUserProfile(payload: Record<string, unknown>) {
  return api<{ user: CurrentUser; relogin_required?: boolean }>("/me/profile", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function sendEmailCode(payload: Record<string, unknown>) {
  return api<{ cooldown_seconds?: number }>("/auth/email-code", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function sendPhoneCode(payload: Record<string, unknown>) {
  return api<{ cooldown_seconds?: number }>("/me/phone-code", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateUserPassword(payload: Record<string, unknown>) {
  return api<{ updated: boolean }>("/me/password", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function updateUserMFA(payload: Record<string, unknown>) {
  return api<{
    user: CurrentUser;
    recovery_codes?: string[];
    relogin_required?: boolean;
  }>("/me/mfa", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function beginUserTOTPSetup(payload: {
  current_password: string;
}) {
  return api<{ data: TOTPSetupData }>("/me/mfa/totp/setup", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function regenerateUserTOTPRecoveryCodes(payload: {
  current_password: string;
  current_mfa_code: string;
}) {
  return api<{ user: CurrentUser; recovery_codes: string[] }>(
    "/me/mfa/totp/recovery-codes/regenerate",
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
}

export async function sendCurrentMFACodeRequest(
  payload: Record<string, unknown>,
) {
  return api<{ cooldown_seconds?: number; method?: string }>("/me/mfa/code", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function preparePasskeyRegistration(
  payload: Record<string, unknown>,
) {
  return api<PasskeyRegistrationOptionsResult>("/me/passkeys/register/options", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function verifyPasskeyRegistration(
  payload: Record<string, unknown>,
) {
  return api<PasskeyRegistrationVerifyResult>("/me/passkeys/register/verify", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function deletePasskeyRequest(
  id: string,
  payload: Record<string, unknown>,
) {
  return api<{ deleted: boolean }>(`/me/passkeys/${id}`, {
    method: "DELETE",
    body: JSON.stringify(payload),
  });
}

export async function uploadUserAvatarRequest(file: Blob) {
  const formData = new FormData();
  formData.append("file", file, "avatar.webp");
  const payload = await api<{ data?: { url?: string } }>("/me/avatar", {
    method: "POST",
    body: formData,
  });
  return String(payload?.data?.url || "");
}

export async function deleteUserAvatarRequest() {
  await api<{ data?: { url?: string } }>("/me/avatar", {
    method: "DELETE",
  });
}

export async function revokeConsentRequest(id: string) {
  return api<void>(`/consents/${id}/revoke`, { method: "POST" });
}

export async function revokeBatchConsentsRequest(consentIds: string[]) {
  return api<{ revoked: boolean }>("/consents/batch-revoke", {
    method: "POST",
    body: JSON.stringify({ consent_ids: consentIds }),
  });
}

export async function leaveOrganizationAndSync(orgId: string) {
  await api(`/me/organizations/${encodeURIComponent(orgId)}/leave`, {
    method: "POST",
  });
  return fetchAndSyncIdentityContext({ force: true });
}

export async function deleteAccountRequest(payload: Record<string, unknown>) {
  return api<{
    scheduled: boolean;
    deletion_requested_at?: string;
    deletion_scheduled_at?: string;
    grace_period_days?: number;
  }>("/me/delete-account", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function exportUserDataRequest(payload: Record<string, unknown>) {
  return apiBlob("/me/export-data", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
