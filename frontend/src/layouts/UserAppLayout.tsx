import { useEffect, useRef, useState } from "react";
import { Grid } from "antd";
import { useLocation, useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { getPreferredBackendOrigin } from "../api/client";
import { normalizeAccountLocale } from "../i18n/accountLocale";
import { buildSearchString } from "../utils/urlState";
import { resolveSafeImageURL } from "../utils/safeRedirect";
import {
  persistFirstPartySessionContext,
  readBrowserSessionMeta,
  readSessionToken,
  readUserRole,
} from "../authSession";
import { applyPreferredLocaleFromSession } from "../i18n/accountLocalePreference";
import { OidcLogoutForm } from "../components/OidcLogoutForm";
import { useSiteBrandingState } from "../hooks/useSiteBrandingState";
import { useAccountLocaleControl } from "../pages/auth/hooks/useAccountLocaleControl";
import {
  updateUserOverviewCache,
  updateUserProfile,
} from "../pages/user/services/userApi";
import { UserShellLayout } from "./UserShellLayout";

export function UserAppLayout() {
  const backendOrigin = getPreferredBackendOrigin();
  const logoutFormRef = useRef<HTMLFormElement | null>(null);
  const screens = Grid.useBreakpoint();
  const navigate = useNavigate();
  const location = useLocation();
  const { i18n } = useTranslation();
  const sessionToken = readSessionToken();
  const browserSession = readBrowserSessionMeta();
  const resolvedRole = browserSession?.role || readUserRole("user");
  const [mobileUserMenuOpen, setMobileUserMenuOpen] = useState(false);
  const { siteName, siteLogoDataUrl } = useSiteBrandingState(i18n.language);
  const {
    accountLocale,
    languageModalOpen,
    setLanguageModalOpen,
    updateAccountLocale,
  } = useAccountLocaleControl({
    persistLocale: sessionToken
      ? async (nextLocale) => {
          const result = await updateUserProfile({
            preferred_locale: nextLocale,
          });
          if (result.user) {
            updateUserOverviewCache(result.user, sessionToken);
          }
          return normalizeAccountLocale(
            result.user?.preferred_locale || nextLocale,
          );
        }
      : undefined,
  });

  const sharedSearch = buildSearchString(location.search);
  const isMobile = !screens.lg;
  const siteLogoUrl = resolveSafeImageURL(siteLogoDataUrl, backendOrigin);

  useEffect(() => {
    if (browserSession?.authenticatedAt) {
      persistFirstPartySessionContext(
        resolvedRole,
        browserSession.authenticatedAt,
        browserSession.userId,
      );
    }
  }, [browserSession?.authenticatedAt, browserSession?.userId, resolvedRole]);

  useEffect(() => {
    void applyPreferredLocaleFromSession().catch(() => undefined);
  }, []);

  async function handleLogout() {
    logoutFormRef.current?.submit();
  }

  function buildLegalURL(kind: "agreement" | "privacy") {
    const search = new URLSearchParams(location.search);
    search.set("back_to", `${location.pathname}${location.search}`);
    const query = search.toString();
    return `/legal/${kind}${query ? `?${query}` : ""}`;
  }

  return (
    <>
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
        onSelectLocale={(locale) => void updateAccountLocale(locale)}
        buildLegalURL={buildLegalURL}
        onLogout={handleLogout}
      />
      <OidcLogoutForm
        formRef={logoutFormRef}
        clientId=""
        postLogoutRedirectUri=""
      />
    </>
  );
}
