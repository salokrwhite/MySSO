import { api } from "./api/client";

export type PublicSettings = {
  site_name?: string;
  site_name_en?: string;
  site_browser_title?: string;
  site_browser_title_en?: string;
  site_logo_data_url?: string;
  site_footer_text?: string;
  site_icp_record_number?: string;
  site_public_security_record_number?: string;
  user_center_announcement_enabled?: boolean;
  user_center_announcement_content?: string;
  developer_announcement_enabled?: boolean;
  developer_announcement_content?: string;
  allow_user_registration?: boolean;
  enable_password_login?: boolean;
  password_min_length?: number;
  password_max_length?: number;
  password_require_uppercase?: boolean;
  password_require_lowercase?: boolean;
  password_require_digit?: boolean;
  password_require_special?: boolean;
  password_forbid_email_substring?: boolean;
  enable_email_otp_login?: boolean;
  enable_magic_link_login?: boolean;
  magic_link_ttl_minutes?: number;
  enable_passkey_login?: boolean;
  enable_totp_mfa?: boolean;
  enable_phone_verification?: boolean;
  enable_qr_login?: boolean;
  app_current_version_code?: number;
  app_current_version_name?: string;
  app_download_url?: string;
  app_force_update?: boolean;
  captcha_enabled?: boolean;
  oidc_first_party_client_id?: string;
  allowed_countries?: string[];
};

let cachedPublicSettings: PublicSettings | null = null;
let inflightPublicSettingsRequest: Promise<PublicSettings> | null = null;

export async function fetchPublicSettings(options?: { force?: boolean }) {
  if (!options?.force) {
    if (cachedPublicSettings) {
      return cachedPublicSettings;
    }
    if (inflightPublicSettingsRequest) {
      return inflightPublicSettingsRequest;
    }
  }

  inflightPublicSettingsRequest = api<{ data?: PublicSettings }>(
    "/public/settings",
  )
    .then((result) => {
      cachedPublicSettings = result.data || {};
      return cachedPublicSettings;
    })
    .finally(() => {
      inflightPublicSettingsRequest = null;
    });

  return inflightPublicSettingsRequest;
}

export function mergePublicSettingsCache(
  nextSettings?: Partial<PublicSettings> | null,
) {
  if (!nextSettings) {
    return;
  }
  cachedPublicSettings = {
    ...(cachedPublicSettings || {}),
    ...nextSettings,
  };
}
