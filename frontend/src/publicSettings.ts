import { api } from "./api/client";

export type PublicSettings = {
  site_name?: string;
  site_name_en?: string;
  site_browser_title?: string;
  site_browser_title_en?: string;
  site_logo_url?: string;
  site_logo_data_url?: string;
  site_footer_text?: string;
  site_icp_record_number?: string;
  site_public_security_record_number?: string;
  home_page_announcement_enabled?: boolean;
  home_page_announcement_content?: string;
  user_center_announcement_enabled?: boolean;
  user_center_announcement_content?: string;
  developer_announcement_enabled?: boolean;
  developer_announcement_content?: string;
  frontend_base_url?: string;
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
  verification_code_cooldown_seconds?: number;
  enable_qr_login?: boolean;
  app_current_version_code?: number;
  app_current_version_name?: string;
  app_download_url?: string;
  app_force_update?: boolean;
  captcha_enabled?: boolean;
  oidc_first_party_client_id?: string;
  oidc_first_party_scope?: string;
  allowed_countries?: string[];
};

export type FetchPublicSettingsOptions = {
  force?: boolean;
  includeCountries?: boolean;
};

let cachedPublicSettings: PublicSettings | null = null;
let cachedHasCountries = false;
let inflightBaseRequest: Promise<PublicSettings> | null = null;
let inflightCountriesRequest: Promise<PublicSettings> | null = null;

export async function fetchPublicSettings(
  options?: FetchPublicSettingsOptions,
): Promise<PublicSettings> {
  const force = Boolean(options?.force);
  const includeCountries = Boolean(options?.includeCountries);
  const shouldIncludeCountries =
    includeCountries || (force && cachedHasCountries);

  if (!force) {
    if (
      cachedPublicSettings &&
      (!shouldIncludeCountries || cachedHasCountries)
    ) {
      return cachedPublicSettings;
    }
    if (shouldIncludeCountries) {
      if (inflightCountriesRequest) {
        return inflightCountriesRequest;
      }
    } else {
      if (inflightCountriesRequest) {
        return inflightCountriesRequest;
      }
      if (inflightBaseRequest) {
        return inflightBaseRequest;
      }
    }
  }

  const endpoint = shouldIncludeCountries
    ? "/public/settings?include=countries"
    : "/public/settings";

  const request = api<{ data?: PublicSettings }>(endpoint)
    .then((result) => {
      const incoming = result.data || {};
      cachedPublicSettings = shouldIncludeCountries
        ? { ...incoming }
        : {
            ...incoming,
            ...(cachedHasCountries &&
            cachedPublicSettings?.allowed_countries !== undefined
              ? { allowed_countries: cachedPublicSettings.allowed_countries }
              : {}),
          };
      if (shouldIncludeCountries || incoming.allowed_countries !== undefined) {
        cachedHasCountries = true;
      }
      return cachedPublicSettings;
    })
    .finally(() => {
      if (shouldIncludeCountries) {
        if (inflightCountriesRequest === request) {
          inflightCountriesRequest = null;
        }
      } else if (inflightBaseRequest === request) {
        inflightBaseRequest = null;
      }
    });

  if (shouldIncludeCountries) {
    inflightCountriesRequest = request;
  } else {
    inflightBaseRequest = request;
  }

  return request;
}

export function mergePublicSettingsCache(
  nextSettings?: Partial<PublicSettings> | null,
) {
  if (!nextSettings) {
    return;
  }
  const definedEntries = Object.fromEntries(
    Object.entries(nextSettings).filter(([, value]) => value !== undefined),
  ) as Partial<PublicSettings>;
  cachedPublicSettings = {
    ...(cachedPublicSettings || {}),
    ...definedEntries,
  };
  if (definedEntries.allowed_countries !== undefined) {
    cachedHasCountries = true;
  }
}
