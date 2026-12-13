import { useEffect, useState } from "react";
import { Grid } from "antd";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { API_BASE } from "../api/client";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  normalizeAccountLocale,
  type AccountLocale,
} from "../i18n/accountLocale";
import { buildSearchString, withUpdatedSearch } from "../utils/urlState";
import {
  persistFirstPartySessionContext,
  readBrowserSessionMeta,
  readSessionToken,
} from "../authSession";
import { applyPreferredLocaleFromSession } from "../i18n/accountLocalePreference";
import {
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
} from "../siteBranding";
import { updateUserProfile } from "../pages/user/services/userApi";
import { fetchPublicSettings, mergePublicSettingsCache } from "../publicSettings";
import { UserShellLayout } from "./UserShellLayout";

export function UserAppLayout() {
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const screens = Grid.useBreakpoint();
  const navigate = useNavigate();
  const location = useLocation();
  const { i18n } = useTranslation();
  const sessionToken = readSessionToken();
  const browserSession = readBrowserSessionMeta();
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(
    localStorage.getItem("site_logo_data_url") || "",
  );
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [mobileUserMenuOpen, setMobileUserMenuOpen] = useState(false);

  const accountLocale = normalizeAccountLocale(i18n.language);
  const brandingLocale = i18n.language;
  const sharedSearch = buildSearchString(location.search);
  const isMobile = !screens.lg;
  const siteLogoUrl = siteLogoDataUrl
    ? siteLogoDataUrl.startsWith("http://") ||
      siteLogoDataUrl.startsWith("https://") ||
      siteLogoDataUrl.startsWith("data:")
      ? siteLogoDataUrl
      : `${backendOrigin}${siteLogoDataUrl}`
    : "";

  useEffect(() => {
    if (browserSession?.authenticatedAt) {
      persistFirstPartySessionContext(
        "user",
        browserSession.authenticatedAt,
        browserSession.userId,
      );
    }
  }, [browserSession?.authenticatedAt, browserSession?.userId]);

  useEffect(() => {
    void applyPreferredLocaleFromSession().catch(() => undefined);
  }, []);

  useEffect(() => {
    setSiteName(getStoredSiteName(brandingLocale));
  }, [brandingLocale]);

  useEffect(() => {
    void fetchPublicSettings()
      .then((result) => {
        const nextName = resolveSiteNameForLocale(
          brandingLocale,
          result.site_name,
          result.site_name_en,
        );
        const nextLogo = result.site_logo_data_url?.trim() || "";
        const nextICPRecordNumber = result.site_icp_record_number?.trim() || "";
        const nextPublicSecurityRecordNumber =
          result.site_public_security_record_number?.trim() || "";
        persistSiteBranding(result);
        setSiteName(nextName);
        setSiteLogoDataUrl(nextLogo);
        localStorage.setItem("site_logo_data_url", nextLogo);
        localStorage.setItem("site_icp_record_number", nextICPRecordNumber);
        localStorage.setItem(
          "site_public_security_record_number",
          nextPublicSecurityRecordNumber,
        );
      })
      .catch(() => undefined);

    function handleSiteNameUpdated(event: Event) {
      const detail = (
        event as CustomEvent<{
          siteName?: string;
          siteNameEn?: string;
          siteLogoDataUrl?: string;
          siteICPRecordNumber?: string;
          sitePublicSecurityRecordNumber?: string;
        }>
      ).detail;
      const nextName = resolveSiteNameForLocale(
        brandingLocale,
        detail?.siteName,
        detail?.siteNameEn,
      );
      const nextLogo = detail?.siteLogoDataUrl?.trim();
      const nextICPRecordNumber = detail?.siteICPRecordNumber?.trim();
      const nextPublicSecurityRecordNumber =
        detail?.sitePublicSecurityRecordNumber?.trim();
      mergePublicSettingsCache({
        site_name: detail?.siteName,
        site_name_en: detail?.siteNameEn,
        site_logo_data_url: detail?.siteLogoDataUrl,
        site_icp_record_number: detail?.siteICPRecordNumber,
        site_public_security_record_number:
          detail?.sitePublicSecurityRecordNumber,
      });
      persistSiteBranding({
        site_name: detail?.siteName,
        site_name_en: detail?.siteNameEn,
      });
      setSiteName(nextName);
      if (typeof nextLogo === "string") {
        setSiteLogoDataUrl(nextLogo);
        localStorage.setItem("site_logo_data_url", nextLogo);
      }
      if (typeof nextICPRecordNumber === "string") {
        localStorage.setItem("site_icp_record_number", nextICPRecordNumber);
      }
      if (typeof nextPublicSecurityRecordNumber === "string") {
        localStorage.setItem(
          "site_public_security_record_number",
          nextPublicSecurityRecordNumber,
        );
      }
    }

    window.addEventListener("site-name-updated", handleSiteNameUpdated);
    return () =>
      window.removeEventListener("site-name-updated", handleSiteNameUpdated);
  }, [brandingLocale]);

  useEffect(() => {
    const search = new URLSearchParams(location.search);
    const rawLocale = search.get("locale");
    if (!rawLocale) {
      return;
    }
    const locale = normalizeAccountLocale(rawLocale);
    if (locale !== accountLocale) {
      localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, locale);
      void i18n.changeLanguage(locale);
    }
  }, [accountLocale, i18n, location.search]);

  async function handleLogout() {
    const form = document.createElement("form");
    form.method = "POST";
    form.action = `${backendOrigin}/oauth2/logout`;
    form.style.display = "none";
    document.body.appendChild(form);
    form.submit();
    form.remove();
  }

  async function updateAccountLocale(nextLocale: AccountLocale) {
    const previousLocale = accountLocale;
    const applyLocale = async (locale: AccountLocale) => {
      localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, locale);
      if (locale !== i18n.language) {
        await i18n.changeLanguage(locale);
      }
      navigate(
        {
          pathname: location.pathname,
          search: withUpdatedSearch(location.search, { locale }),
        },
        { replace: true },
      );
    };

    if (!sessionToken) {
      await applyLocale(nextLocale);
      return;
    }

    try {
      const result = await updateUserProfile(sessionToken, {
        preferred_locale: nextLocale,
      });
      const persistedLocale = normalizeAccountLocale(
        result.user?.preferred_locale || nextLocale,
      );
      await applyLocale(persistedLocale);
    } catch {
      await applyLocale(previousLocale);
    }
  }

  function buildLegalURL(kind: "agreement" | "privacy") {
    const search = new URLSearchParams(location.search);
    search.set("back_to", `${location.pathname}${location.search}`);
    const query = search.toString();
    return `/legal/${kind}${query ? `?${query}` : ""}`;
  }

  return (
    <UserShellLayout
      siteName={siteName}
      siteLogoUrl={siteLogoUrl}
      isMobile={isMobile}
      accountLocale={accountLocale}
      mobileUserMenuOpen={mobileUserMenuOpen}
      languageModalOpen={languageModalOpen}
      onNavigateHome={() => navigate(`/me${sharedSearch}`)}
      onNavigateHelp={() => navigate(`/me/help${sharedSearch}`)}
      onMobileUserMenuOpenChange={setMobileUserMenuOpen}
      onLanguageModalOpenChange={setLanguageModalOpen}
      onSelectLocale={(locale) => updateAccountLocale(locale)}
      buildLegalURL={buildLegalURL}
      onLogout={handleLogout}
    />
  );
}
