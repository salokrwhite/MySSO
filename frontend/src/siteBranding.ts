import { normalizeAccountLocale } from "./i18n/accountLocale";
import { fetchPublicSettings, mergePublicSettingsCache } from "./publicSettings";

export const DEFAULT_SITE_NAME = "";
export const DEFAULT_BROWSER_TITLE = "";

export const SITE_NAME_STORAGE_KEY = "site_name";
export const SITE_NAME_EN_STORAGE_KEY = "site_name_en";
export const SITE_BROWSER_TITLE_STORAGE_KEY = "site_browser_title";
export const SITE_BROWSER_TITLE_EN_STORAGE_KEY = "site_browser_title_en";
export const SITE_LOGO_STORAGE_KEY = "site_logo_data_url";
export const SITE_BRANDING_UPDATED_EVENT = "site-name-updated";

export type SiteBrandingSettings = {
  site_name?: string;
  site_name_en?: string;
  site_browser_title?: string;
  site_browser_title_en?: string;
  site_logo_data_url?: string;
  site_footer_text?: string;
  site_icp_record_number?: string;
  site_public_security_record_number?: string;
};

export type SiteBrandingUpdatedDetail = {
  siteName?: string;
  siteNameEn?: string;
  siteBrowserTitle?: string;
  siteBrowserTitleEn?: string;
  siteLogoDataUrl?: string;
  siteFooterText?: string;
  siteICPRecordNumber?: string;
  sitePublicSecurityRecordNumber?: string;
};

function trimValue(value?: string | null) {
  return value?.trim() || "";
}

export function isChineseBrandLocale(locale?: string | null) {
  return normalizeAccountLocale(locale).startsWith("zh-");
}

export function resolveSiteNameForLocale(
  locale?: string | null,
  siteName?: string | null,
  siteNameEn?: string | null,
) {
  return isChineseBrandLocale(locale)
    ? trimValue(siteName) || trimValue(siteNameEn) || DEFAULT_SITE_NAME
    : trimValue(siteNameEn) || trimValue(siteName) || DEFAULT_SITE_NAME;
}

export function resolveBrowserTitleForLocale(
  locale?: string | null,
  siteBrowserTitle?: string | null,
  siteBrowserTitleEn?: string | null,
) {
  return isChineseBrandLocale(locale)
    ? trimValue(siteBrowserTitle) || trimValue(siteBrowserTitleEn) || DEFAULT_BROWSER_TITLE
    : trimValue(siteBrowserTitleEn) || trimValue(siteBrowserTitle) || DEFAULT_BROWSER_TITLE;
}

export function persistSiteBranding(settings?: SiteBrandingSettings | null) {
  if (typeof window === "undefined" || !settings) {
    return;
  }
  try {
    if (settings.site_name !== undefined) {
      window.localStorage.setItem(SITE_NAME_STORAGE_KEY, trimValue(settings.site_name));
    }
    if (settings.site_name_en !== undefined) {
      window.localStorage.setItem(SITE_NAME_EN_STORAGE_KEY, trimValue(settings.site_name_en));
    }
    if (settings.site_browser_title !== undefined) {
      window.localStorage.setItem(
        SITE_BROWSER_TITLE_STORAGE_KEY,
        trimValue(settings.site_browser_title),
      );
    }
    if (settings.site_browser_title_en !== undefined) {
      window.localStorage.setItem(
        SITE_BROWSER_TITLE_EN_STORAGE_KEY,
        trimValue(settings.site_browser_title_en),
      );
    }
    if (typeof settings.site_logo_data_url === "string") {
      window.localStorage.setItem(SITE_LOGO_STORAGE_KEY, settings.site_logo_data_url);
    }
    if (settings.site_footer_text !== undefined) {
      window.localStorage.setItem("site_footer_text", settings.site_footer_text);
    }
    if (settings.site_icp_record_number !== undefined) {
      window.localStorage.setItem("site_icp_record_number", trimValue(settings.site_icp_record_number));
    }
    if (settings.site_public_security_record_number !== undefined) {
      window.localStorage.setItem(
        "site_public_security_record_number",
        trimValue(settings.site_public_security_record_number),
      );
    }
  } catch {
    // ignore storage quota or privacy errors
  }
}

export function dispatchSiteBrandingUpdated(detail: SiteBrandingUpdatedDetail) {
  if (typeof window === "undefined") {
    return;
  }
  mergePublicSettingsCache({
    site_name: detail.siteName,
    site_name_en: detail.siteNameEn,
    site_browser_title: detail.siteBrowserTitle,
    site_browser_title_en: detail.siteBrowserTitleEn,
    site_logo_data_url: detail.siteLogoDataUrl,
    site_footer_text: detail.siteFooterText,
    site_icp_record_number: detail.siteICPRecordNumber,
    site_public_security_record_number: detail.sitePublicSecurityRecordNumber,
  });
  persistSiteBranding({
    site_name: detail.siteName,
    site_name_en: detail.siteNameEn,
    site_browser_title: detail.siteBrowserTitle,
    site_browser_title_en: detail.siteBrowserTitleEn,
    site_logo_data_url: detail.siteLogoDataUrl,
  });
  window.dispatchEvent(new CustomEvent(SITE_BRANDING_UPDATED_EVENT, { detail }));
}

export function getStoredSiteName(locale?: string | null) {
  if (typeof window === "undefined") {
    return DEFAULT_SITE_NAME;
  }
  return resolveSiteNameForLocale(
    locale,
    window.localStorage.getItem(SITE_NAME_STORAGE_KEY),
    window.localStorage.getItem(SITE_NAME_EN_STORAGE_KEY),
  );
}

export function getStoredSiteLogoDataUrl(): string {
  if (typeof window === "undefined") {
    return "";
  }
  return window.localStorage.getItem(SITE_LOGO_STORAGE_KEY) || "";
}

export function getStoredBrowserTitle(locale?: string | null) {
  if (typeof window === "undefined") {
    return DEFAULT_BROWSER_TITLE;
  }
  return resolveBrowserTitleForLocale(
    locale,
    window.localStorage.getItem(SITE_BROWSER_TITLE_STORAGE_KEY),
    window.localStorage.getItem(SITE_BROWSER_TITLE_EN_STORAGE_KEY),
  );
}

export function hasStoredSiteBranding() {
  if (typeof window === "undefined") {
    return false;
  }
  return Boolean(
    trimValue(window.localStorage.getItem(SITE_NAME_STORAGE_KEY)) ||
      trimValue(window.localStorage.getItem(SITE_NAME_EN_STORAGE_KEY)) ||
      trimValue(window.localStorage.getItem(SITE_BROWSER_TITLE_STORAGE_KEY)) ||
      trimValue(window.localStorage.getItem(SITE_BROWSER_TITLE_EN_STORAGE_KEY)),
  );
}

export async function prefetchSiteBranding(timeoutMs = 1500) {
  if (typeof window === "undefined") {
    return;
  }
  const load = fetchPublicSettings()
    .then((settings) => {
      persistSiteBranding(settings);
      const locale = window.localStorage.getItem("account_locale") || window.navigator.language;
      const title = resolveBrowserTitleForLocale(
        locale,
        settings.site_browser_title,
        settings.site_browser_title_en,
      );
      if (title && typeof document !== "undefined") {
        document.title = title;
      }
    })
    .catch(() => {
      // ignore branding prefetch failure and continue rendering immediately
    });

  await Promise.race([
    load,
    new Promise<void>((resolve) => {
      window.setTimeout(resolve, timeoutMs);
    }),
  ]);
}
