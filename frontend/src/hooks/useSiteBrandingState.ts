import { useEffect, useState } from "react";
import { fetchPublicSettings, mergePublicSettingsCache } from "../publicSettings";
import {
  SITE_BRANDING_UPDATED_EVENT,
  getStoredSiteLogoDataUrl,
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
  type SiteBrandingUpdatedDetail,
} from "../siteBranding";

export function useSiteBrandingState(brandingLocale?: string | null) {
  const [siteName, setSiteName] = useState(() =>
    getStoredSiteName(brandingLocale),
  );
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(() =>
    getStoredSiteLogoDataUrl(),
  );

  useEffect(() => {
    setSiteName(getStoredSiteName(brandingLocale));
  }, [brandingLocale]);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (!active) {
          return;
        }
        persistSiteBranding(settings);
        const resolvedName = resolveSiteNameForLocale(
          brandingLocale,
          settings.site_name,
          settings.site_name_en,
        );
        if (resolvedName) {
          setSiteName(resolvedName);
        }
        if (typeof settings.site_logo_data_url === "string") {
          setSiteLogoDataUrl(settings.site_logo_data_url);
        }
      })
      .catch(() => undefined);

    const handleUpdated = (event: Event) => {
      const detail = (event as CustomEvent<SiteBrandingUpdatedDetail>).detail;
      if (detail) {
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
          site_footer_text: detail.siteFooterText,
          site_icp_record_number: detail.siteICPRecordNumber,
          site_public_security_record_number: detail.sitePublicSecurityRecordNumber,
        });
      }
      setSiteName(getStoredSiteName(brandingLocale));
      setSiteLogoDataUrl(getStoredSiteLogoDataUrl());
    };

    window.addEventListener(SITE_BRANDING_UPDATED_EVENT, handleUpdated);
    return () => {
      active = false;
      window.removeEventListener(SITE_BRANDING_UPDATED_EVENT, handleUpdated);
    };
  }, [brandingLocale]);

  return { siteName, siteLogoDataUrl };
}
