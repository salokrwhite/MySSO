import { normalizeAccountLocale } from "./i18n/accountLocale";
import { fetchPublicSettings } from "./publicSettings";

export const DEFAULT_SITE_NAME = "";
export const DEFAULT_BROWSER_TITLE = "";

export const SITE_NAME_STORAGE_KEY = "site_name";
export const SITE_NAME_EN_STORAGE_KEY = "site_name_en";
export const SITE_BROWSER_TITLE_STORAGE_KEY = "site_browser_title";
export const SITE_BROWSER_TITLE_EN_STORAGE_KEY = "site_browser_title_en";

export type SiteBrandingSettings = {
  site_name?: string;
  site_name_en?: string;
  site_browser_title?: string;
  site_browser_title_en?: string;
  site_logo_data_url?: string;
};

function trimValue(value?: string | null) {
  return value?.trim() || "";
}

export function isChineseBrandLocale(locale?: string | null) {
  return normalizeAccountLocale(locale).startsWith("zh-");
}

export function resolveSiteNameForLocale(locale?: string | null, siteName?: string | null, siteNameEn?: string | null) {
  return isChineseBrandLocale(locale)
    ? trimValue(siteName) || trimValue(siteNameEn) || DEFAULT_SITE_NAME
    : trimValue(siteNameEn) || trimValue(siteName) || DEFAULT_SITE_NAME;
}

export function resolveBrowserTitleForLocale(
  locale?: string | null,
  siteBrowserTitle?: string | null,
  siteBrowserTitleEn?: string | null
) {
  return isChineseBrandLocale(locale)
    ? trimValue(siteBrowserTitle) || trimValue(siteBrowserTitleEn) || DEFAULT_BROWSER_TITLE
    : trimValue(siteBrowserTitleEn) || trimValue(siteBrowserTitle) || DEFAULT_BROWSER_TITLE;
}

export function persistSiteBranding(settings?: SiteBrandingSettings | null) {
  if (typeof window === "undefined" || !settings) {
    return;
  }
  window.localStorage.setItem(SITE_NAME_STORAGE_KEY, trimValue(settings.site_name));
  window.localStorage.setItem(SITE_NAME_EN_STORAGE_KEY, trimValue(settings.site_name_en));
  window.localStorage.setItem(SITE_BROWSER_TITLE_STORAGE_KEY, trimValue(settings.site_browser_title));
  window.localStorage.setItem(SITE_BROWSER_TITLE_EN_STORAGE_KEY, trimValue(settings.site_browser_title_en));
  if (typeof settings.site_logo_data_url === "string") {
    window.localStorage.setItem("site_logo_data_url", settings.site_logo_data_url);
  }
}

export function getStoredSiteName(locale?: string | null) {
  if (typeof window === "undefined") {
    return DEFAULT_SITE_NAME;
  }
  return resolveSiteNameForLocale(
    locale,
    window.localStorage.getItem(SITE_NAME_STORAGE_KEY),
    window.localStorage.getItem(SITE_NAME_EN_STORAGE_KEY)
  );
}

export function getStoredBrowserTitle(locale?: string | null) {
  if (typeof window === "undefined") {
    return DEFAULT_BROWSER_TITLE;
  }
  return resolveBrowserTitleForLocale(
    locale,
    window.localStorage.getItem(SITE_BROWSER_TITLE_STORAGE_KEY),
    window.localStorage.getItem(SITE_BROWSER_TITLE_EN_STORAGE_KEY)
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
    trimValue(window.localStorage.getItem(SITE_BROWSER_TITLE_EN_STORAGE_KEY))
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
      const title = resolveBrowserTitleForLocale(locale, settings.site_browser_title, settings.site_browser_title_en);
      if (title && typeof document !== "undefined") {
        document.title = title;
      }
    })
    .catch(() => undefined);

  if (hasStoredSiteBranding()) {
    void load;
    return;
  }

  await Promise.race([
    load,
    new Promise<void>((resolve) => {
      window.setTimeout(resolve, timeoutMs);
    })
  ]);
}
