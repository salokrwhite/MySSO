import { Suspense, useEffect, useState } from "react";
import { Button, ConfigProvider, Result, Spin } from "antd";
import type { Locale } from "antd/es/locale";
import { useTranslation } from "react-i18next";
import { Navigate, Outlet, Route, Routes, useLocation } from "react-router";
import {
  applyDocumentLocaleAttributes,
  getLocaleDirection,
  normalizeAccountLocale,
} from "./i18n/accountLocale";
import { getInitialAntdLocale, loadAntdAndDayjsLocale } from "./i18n/antdLocale";
import { AppLayout } from "./layouts/AppLayout";
import { lazyWithRetry } from "./utils/lazyWithRetry";

const LoginPage = lazyWithRetry(() =>
  import("./pages/auth/LoginPage").then((m) => ({ default: m.LoginPage })),
);
const MagicLinkVerifyPage = lazyWithRetry(() =>
  import("./pages/auth/MagicLinkVerifyPage").then((m) => ({
    default: m.MagicLinkVerifyPage,
  })),
);
const LoginMFAPage = lazyWithRetry(() =>
  import("./pages/auth/LoginMFAPage").then((m) => ({ default: m.LoginMFAPage })),
);
const RegisterPage = lazyWithRetry(() =>
  import("./pages/auth/RegisterPage").then((m) => ({ default: m.RegisterPage })),
);
const PhoneBindingRequiredPage = lazyWithRetry(() =>
  import("./pages/auth/PhoneBindingRequiredPage").then((m) => ({
    default: m.PhoneBindingRequiredPage,
  })),
);
const ForgotPasswordPage = lazyWithRetry(() =>
  import("./pages/auth/ForgotPasswordPage").then((m) => ({
    default: m.ForgotPasswordPage,
  })),
);
const LoginDeletionConfirmPage = lazyWithRetry(() =>
  import("./pages/auth/LoginDeletionConfirmPage").then((m) => ({
    default: m.LoginDeletionConfirmPage,
  })),
);
const LoginStepUpPage = lazyWithRetry(() =>
  import("./pages/auth/LoginStepUpPage").then((m) => ({
    default: m.LoginStepUpPage,
  })),
);
const ForcedMFAEnrollmentPage = lazyWithRetry(() =>
  import("./pages/auth/ForcedMFAEnrollmentPage").then((m) => ({
    default: m.ForcedMFAEnrollmentPage,
  })),
);
const ForcedPasswordChangePage = lazyWithRetry(() =>
  import("./pages/auth/ForcedPasswordChangePage").then((m) => ({
    default: m.ForcedPasswordChangePage,
  })),
);
const AuthorizePage = lazyWithRetry(() =>
  import("./pages/auth/AuthorizePage").then((m) => ({ default: m.AuthorizePage })),
);
const CallbackPage = lazyWithRetry(() =>
  import("./pages/auth/CallbackPage").then((m) => ({ default: m.CallbackPage })),
);
const LogoutCompletePage = lazyWithRetry(() =>
  import("./pages/auth/LogoutCompletePage").then((m) => ({
    default: m.LogoutCompletePage,
  })),
);
const SessionConflictPage = lazyWithRetry(() =>
  import("./pages/auth/SessionConflictPage").then((m) => ({
    default: m.SessionConflictPage,
  })),
);
const SelectIdentityPage = lazyWithRetry(() =>
  import("./pages/auth/SelectIdentityPage").then((m) => ({
    default: m.SelectIdentityPage,
  })),
);
const OrgWorkspacePage = lazyWithRetry(() =>
  import("./pages/org/OrgWorkspacePage").then((m) => ({
    default: m.OrgWorkspacePage,
  })),
);
const AdminPage = lazyWithRetry(() =>
  import("./pages/admin").then((m) => ({ default: m.AdminPage })),
);
const UserPage = lazyWithRetry(() =>
  import("./pages/user/UserPage").then((m) => ({ default: m.UserPage })),
);
const InstallPage = lazyWithRetry(() =>
  import("./pages/install/InstallPage").then((m) => ({ default: m.InstallPage })),
);
const LegalPage = lazyWithRetry(() =>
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
import { ApiError } from "./api/client";
import { withUpdatedSearch } from "./utils/urlState";
import {
  clearAllSessionMeta,
  clearTabSessionMeta,
  performFullLogout,
  readBrowserSessionMeta,
  readSessionToken,
  readTabSessionMeta,
  readUserRole,
  syncTabSessionFromBrowser,
} from "./authSession";
import {
  IDENTITY_CONTEXT_UPDATED_EVENT,
  fetchAndSyncIdentityContext,
  persistIdentityContext,
  readIdentityContext,
  type StoredIdentityContext,
} from "./identitySession";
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
  const [, setSessionEpoch] = useState(0);

  useEffect(() => {
    const bump = () => setSessionEpoch((prev) => prev + 1);
    const onVisibility = () => {
      if (document.visibilityState === "visible") {
        bump();
      }
    };
    window.addEventListener("storage", bump);
    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, bump);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      window.removeEventListener("storage", bump);
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, bump);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, []);

  const browserSession = readBrowserSessionMeta();
  const tabSession = readTabSessionMeta();

  if (!browserSession) {
    if (tabSession) {
      clearTabSessionMeta();
      persistIdentityContext(null, { broadcast: false });
    }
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
  const { t } = useTranslation();
  const location = useLocation();
  const role = readUserRole() as AccountRole;
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [loadingCtx, setLoadingCtx] = useState<boolean>(() => !readIdentityContext());
  const [sessionExpired, setSessionExpired] = useState(false);

  useEffect(() => {
    const syncFromStorage = () => {
      setCtx(readIdentityContext());
    };
    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, syncFromStorage);
    window.addEventListener("storage", syncFromStorage);
    return () => {
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, syncFromStorage);
      window.removeEventListener("storage", syncFromStorage);
    };
  }, []);

  useEffect(() => {
    if (ctx) {
      setLoadingCtx(false);
      return;
    }
    let active = true;
    setLoadingCtx(true);
    void fetchAndSyncIdentityContext()
      .then((next) => {
        if (active) {
          setCtx(next);
        }
      })
      .catch((err) => {
        if (active && err instanceof ApiError && err.status === 401) {
          clearAllSessionMeta();
          persistIdentityContext(null, { broadcast: false });
          setSessionExpired(true);
        }
      })
      .finally(() => {
        if (active) {
          setLoadingCtx(false);
        }
      });
    return () => {
      active = false;
    };
  }, [ctx]);

  if (sessionExpired) {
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

  if (loadingCtx) {
    return <RouteLoadingFallback />;
  }

  if (ctx?.accountType === "managed" && ctx.identities.length === 0) {
    return (
      <div
        style={{
          minHeight: "100vh",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          padding: 24,
        }}
      >
        <Result
          status="warning"
          title={t("auth.managedAccountUnavailableTitle")}
          subTitle={t("auth.managedAccountUnavailableDesc")}
          extra={
            <Button
              type="primary"
              onClick={() => {
                persistIdentityContext(null);
                void performFullLogout("/login");
              }}
            >
              {t("common.logout")}
            </Button>
          }
        />
      </div>
    );
  }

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
      <Route path="/login/magic" element={<MagicLinkVerifyPage />} />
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
      <Route
        path="/login/change-password"
        element={<ForcedPasswordChangePage />}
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
          <Route path="/select-identity" element={<SelectIdentityPage />} />
          <Route element={<RequireRoleRouteMatch />}>
            <Route element={<AppLayout />}>
              <Route path="/me/help/:docId" element={<UserPage />} />
              <Route path="/me/:section?" element={<UserPage />} />
              <Route path="/org/:orgId/docs/*" element={<OrgWorkspacePage />} />
              <Route path="/org/:orgId/:section?" element={<OrgWorkspacePage />} />
              <Route path="/admin" element={<AdminPage />} />
              <Route path="/admin/users" element={<AdminPage />} />
              <Route path="/admin/sessions" element={<AdminPage />} />
              <Route path="/admin/organizations" element={<AdminPage />} />
              <Route path="/admin/org-email-domains" element={<AdminPage />} />
              <Route path="/admin/roles" element={<AdminPage />} />
              <Route path="/admin/apps" element={<AdminPage />} />
              <Route path="/admin/gateway-policies" element={<AdminPage />} />
              <Route path="/admin/send-logs/emails" element={<AdminPage />} />
              <Route path="/admin/send-logs/phones" element={<AdminPage />} />
              <Route path="/admin/audit-logs" element={<AdminPage />} />
              <Route
                path="/admin/org-access-logs"
                element={<AdminPage />}
              />
              <Route path="/admin/user-operation-logs" element={<AdminPage />} />
              <Route path="/admin/login-history" element={<AdminPage />} />
              <Route path="/admin/notification-logs" element={<AdminPage />} />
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
