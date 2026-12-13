import { lazy, Suspense, useEffect, useState } from "react";
import { ConfigProvider, Spin } from "antd";
import type { Locale } from "antd/es/locale";
import { useTranslation } from "react-i18next";
import { Navigate, Outlet, Route, Routes, useLocation } from "react-router-dom";
import {
  applyDocumentLocaleAttributes,
  getLocaleDirection,
  normalizeAccountLocale,
} from "./i18n/accountLocale";
import { getInitialAntdLocale, loadAntdAndDayjsLocale } from "./i18n/antdLocale";
import { AppLayout } from "./layouts/AppLayout";

const LoginPage = lazy(() =>
  import("./pages/auth/LoginPage").then((m) => ({ default: m.LoginPage })),
);
const LoginMFAPage = lazy(() =>
  import("./pages/auth/LoginMFAPage").then((m) => ({ default: m.LoginMFAPage })),
);
const RegisterPage = lazy(() =>
  import("./pages/auth/RegisterPage").then((m) => ({ default: m.RegisterPage })),
);
const PhoneBindingRequiredPage = lazy(() =>
  import("./pages/auth/PhoneBindingRequiredPage").then((m) => ({
    default: m.PhoneBindingRequiredPage,
  })),
);
const ForgotPasswordPage = lazy(() =>
  import("./pages/auth/ForgotPasswordPage").then((m) => ({
    default: m.ForgotPasswordPage,
  })),
);
const LoginDeletionConfirmPage = lazy(() =>
  import("./pages/auth/LoginDeletionConfirmPage").then((m) => ({
    default: m.LoginDeletionConfirmPage,
  })),
);
const LoginStepUpPage = lazy(() =>
  import("./pages/auth/LoginStepUpPage").then((m) => ({
    default: m.LoginStepUpPage,
  })),
);
const ForcedMFAEnrollmentPage = lazy(() =>
  import("./pages/auth/ForcedMFAEnrollmentPage").then((m) => ({
    default: m.ForcedMFAEnrollmentPage,
  })),
);
const AuthorizePage = lazy(() =>
  import("./pages/auth/AuthorizePage").then((m) => ({ default: m.AuthorizePage })),
);
const CallbackPage = lazy(() =>
  import("./pages/auth/CallbackPage").then((m) => ({ default: m.CallbackPage })),
);
const LogoutCompletePage = lazy(() =>
  import("./pages/auth/LogoutCompletePage").then((m) => ({
    default: m.LogoutCompletePage,
  })),
);
const SessionConflictPage = lazy(() =>
  import("./pages/auth/SessionConflictPage").then((m) => ({
    default: m.SessionConflictPage,
  })),
);
const DeveloperPage = lazy(() =>
  import("./pages/developer/DeveloperPage").then((m) => ({
    default: m.DeveloperPage,
  })),
);
const AdminPage = lazy(() =>
  import("./pages/admin").then((m) => ({ default: m.AdminPage })),
);
const UserPage = lazy(() =>
  import("./pages/user/UserPage").then((m) => ({ default: m.UserPage })),
);
const InstallPage = lazy(() =>
  import("./pages/install/InstallPage").then((m) => ({ default: m.InstallPage })),
);
const LegalPage = lazy(() =>
  import("./pages/legal/LegalPage").then((m) => ({ default: m.LegalPage })),
);

function RouteLoadingFallback() {
  return (
    <div
      style={{
        minHeight: "60vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      <Spin />
    </div>
  );
}
import { withUpdatedSearch } from "./utils/urlState";
import {
  clearLegacyOIDCTokens,
  readBrowserSessionMeta,
  readSessionToken,
  readTabSessionMeta,
  readUserRole,
  syncTabSessionFromBrowser,
} from "./authSession";
import {
  getRoleHomePath,
  isPathAllowedForRole,
  type AccountRole,
} from "./roleRouting";
import {
  getStoredBrowserTitle,
  persistSiteBranding,
  resolveBrowserTitleForLocale,
} from "./siteBranding";
import { fetchPublicSettings, mergePublicSettingsCache } from "./publicSettings";

function RequireAuth() {
  const location = useLocation();
  const sessionToken = readSessionToken();

  if (!sessionToken) {
    return (
      <Navigate
        to={{
          pathname: "/login",
          search: withUpdatedSearch(location.search, {
            redirect: `${location.pathname}${location.search}`,
          }),
        }}
        replace
      />
    );
  }

  return <Outlet />;
}

function RedirectToLoginPreservingSearch() {
  const location = useLocation();
  return (
    <Navigate
      to={{
        pathname: "/login",
        search: location.search,
      }}
      replace
    />
  );
}

function RequireSingleBrowserAccount() {
  const location = useLocation();
  const browserSession = readBrowserSessionMeta();
  const tabSession = readTabSessionMeta();

  if (!browserSession) {
    return <Outlet />;
  }

  if (!tabSession) {
    syncTabSessionFromBrowser();
    return <Outlet />;
  }

  const browserIdentity =
    browserSession.userId || browserSession.authenticatedAt;
  const tabIdentity = tabSession.userId || tabSession.authenticatedAt;
  if (browserIdentity && tabIdentity && browserIdentity !== tabIdentity) {
    return (
      <Navigate
        to={{
          pathname: "/account-session-conflict",
          search: withUpdatedSearch(location.search, {
            redirect: `${location.pathname}${location.search}`,
          }),
        }}
        replace
      />
    );
  }

  return <Outlet />;
}

function RequireRoleRouteMatch() {
  const location = useLocation();
  const role = readUserRole() as AccountRole;

  if (!isPathAllowedForRole(location.pathname, role)) {
    return <Navigate to={getRoleHomePath(role)} replace />;
  }

  return <Outlet />;
}

export function App() {
  const { i18n } = useTranslation();
  const location = useLocation();
  const currentRole = readUserRole();
  const isAdminRoute = location.pathname.startsWith("/admin");
  const brandingLocale = currentRole === "admin" ? "zh-CN" : i18n.language;
  const activeDirection = isAdminRoute ? "ltr" : getLocaleDirection(i18n.language);
  const [antdLocale, setAntdLocale] = useState<Locale>(() => getInitialAntdLocale());

  useEffect(() => {
    clearLegacyOIDCTokens();
  }, []);

  useEffect(() => {
    let cancelled = false;
    const normalized = normalizeAccountLocale(i18n.language);
    const effectiveLocale = isAdminRoute
      ? normalized === "zh-CN" || normalized === "zh-TW"
        ? "zh-CN"
        : "en-US"
      : normalized;
    void loadAntdAndDayjsLocale(effectiveLocale).then((loaded) => {
      if (!cancelled) {
        setAntdLocale(loaded);
      }
    });
    return () => {
      cancelled = true;
    };
  }, [i18n.language, isAdminRoute]);

  useEffect(() => {
    if (isAdminRoute) {
      if (typeof document !== "undefined") {
        document.documentElement.dir = "ltr";
        document.body?.setAttribute("dir", "ltr");
      }
      return;
    }
    applyDocumentLocaleAttributes(normalizeAccountLocale(i18n.language));
  }, [i18n.language, isAdminRoute]);

  useEffect(() => {
    if (typeof document !== "undefined") {
      const storedTitle = getStoredBrowserTitle(brandingLocale);
      if (storedTitle) {
        document.title = storedTitle;
      }
    }
  }, [brandingLocale]);

  useEffect(() => {
    const syncBrowserTitleWithBranding = (
      siteBrowserTitle?: string | null,
      siteBrowserTitleEn?: string | null,
    ) => {
      const resolvedTitle = resolveBrowserTitleForLocale(
        brandingLocale,
        siteBrowserTitle,
        siteBrowserTitleEn,
      );
      if (!resolvedTitle) {
        return;
      }
      if (currentRole === "admin" && location.pathname.startsWith("/admin")) {
        document.title = resolvedTitle.includes("管理后台")
          ? resolvedTitle
          : `${resolvedTitle} 管理后台`;
        return;
      }
      document.title = resolvedTitle;
    };

    void fetchPublicSettings()
      .then((settings) => {
        persistSiteBranding(settings);
        syncBrowserTitleWithBranding(
          settings.site_browser_title,
          settings.site_browser_title_en,
        );
      })
      .catch(() => {
        const fallbackTitle = getStoredBrowserTitle(brandingLocale);
        if (!fallbackTitle) {
          return;
        }
        document.title =
          currentRole === "admin" && location.pathname.startsWith("/admin")
            ? `${fallbackTitle} 管理后台`
            : fallbackTitle;
      });

    const handleSiteSettingsUpdated = (event: Event) => {
      const customEvent = event as CustomEvent<{
        siteBrowserTitle?: string;
        siteBrowserTitleEn?: string;
        siteName?: string;
        siteNameEn?: string;
      }>;
      mergePublicSettingsCache({
        site_name: customEvent.detail?.siteName,
        site_name_en: customEvent.detail?.siteNameEn,
        site_browser_title: customEvent.detail?.siteBrowserTitle,
        site_browser_title_en: customEvent.detail?.siteBrowserTitleEn,
      });
      persistSiteBranding({
        site_name: customEvent.detail?.siteName,
        site_name_en: customEvent.detail?.siteNameEn,
        site_browser_title: customEvent.detail?.siteBrowserTitle,
        site_browser_title_en: customEvent.detail?.siteBrowserTitleEn,
      });
      syncBrowserTitleWithBranding(
        customEvent.detail?.siteBrowserTitle,
        customEvent.detail?.siteBrowserTitleEn,
      );
    };

    window.addEventListener("site-name-updated", handleSiteSettingsUpdated);
    return () =>
      window.removeEventListener(
        "site-name-updated",
        handleSiteSettingsUpdated,
      );
  }, [brandingLocale, currentRole, location.pathname]);

  return (
    <ConfigProvider locale={antdLocale} direction={activeDirection}>
      <Suspense fallback={<RouteLoadingFallback />}>
      <Routes>
      <Route path="/" element={<RedirectToLoginPreservingSearch />} />
      <Route path="/install" element={<InstallPage />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/login-mfa" element={<LoginMFAPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route
        path="/phone-binding-required"
        element={<PhoneBindingRequiredPage />}
      />
      <Route path="/login-step-up" element={<LoginStepUpPage />} />
      <Route
        path="/forced-mfa-enrollment"
        element={<ForcedMFAEnrollmentPage />}
      />
      <Route path="/forgot-password" element={<ForgotPasswordPage />} />
      <Route
        path="/login-deletion-confirm"
        element={<LoginDeletionConfirmPage />}
      />
      <Route path="/authorize" element={<AuthorizePage />} />
      <Route path="/callback" element={<CallbackPage />} />
      <Route path="/logout-complete" element={<LogoutCompletePage />} />
      <Route
        path="/account-session-conflict"
        element={<SessionConflictPage />}
      />
      <Route path="/legal/:kind" element={<LegalPage />} />
      <Route element={<RequireAuth />}>
        <Route element={<RequireSingleBrowserAccount />}>
          <Route element={<RequireRoleRouteMatch />}>
            <Route element={<AppLayout />}>
              <Route path="/me/help/:docId" element={<UserPage />} />
              <Route path="/me/:section?" element={<UserPage />} />
              <Route path="/developer" element={<DeveloperPage />} />
              <Route path="/developer/profile" element={<DeveloperPage />} />
              <Route path="/developer/console" element={<DeveloperPage />} />
              <Route path="/developer/user-access" element={<DeveloperPage />} />
              <Route path="/developer/audit-logs" element={<DeveloperPage />} />
              <Route
                path="/developer/user-analytics"
                element={<DeveloperPage />}
              />
              <Route path="/developer/docs" element={<DeveloperPage />} />
              <Route
                path="/developer/docs/manual"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/go"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/csharp"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/php"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/java"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/nodejs"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/python"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/ruby"
                element={<DeveloperPage />}
              />
              <Route
                path="/developer/docs/examples/rust"
                element={<DeveloperPage />}
              />
              <Route path="/admin" element={<AdminPage />} />
              <Route path="/admin/profile" element={<AdminPage />} />
              <Route path="/admin/users" element={<AdminPage />} />
              <Route path="/admin/apps" element={<AdminPage />} />
              <Route path="/admin/send-logs/emails" element={<AdminPage />} />
              <Route path="/admin/send-logs/phones" element={<AdminPage />} />
              <Route path="/admin/audit-logs" element={<AdminPage />} />
              <Route
                path="/admin/developer-access-logs"
                element={<AdminPage />}
              />
              <Route path="/admin/risk-logs" element={<AdminPage />} />
              <Route path="/admin/settings" element={<AdminPage />} />
            </Route>
          </Route>
        </Route>
      </Route>
      <Route path="*" element={<RedirectToLoginPreservingSearch />} />
      </Routes>
      </Suspense>
    </ConfigProvider>
  );
}
