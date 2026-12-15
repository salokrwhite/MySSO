import {
  ApartmentOutlined,
  ApiOutlined,
  AppstoreOutlined,
  BarChartOutlined,
  BookOutlined,
  DownOutlined,
  FileTextOutlined,
  GlobalOutlined,
  HomeOutlined,
  LogoutOutlined,
  MailOutlined,
  MenuOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  PhoneOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  TeamOutlined,
  UserOutlined,
  UsergroupAddOutlined,
} from "@ant-design/icons";
import { Suspense, useEffect, useMemo, useState } from "react";
import {
  Button,
  Drawer,
  Dropdown,
  Grid,
  Layout,
  Menu,
  Space,
  Typography,
} from "antd";
import { Outlet, useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { API_BASE } from "../api/client";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  normalizeAccountLocale,
  type AccountLocale,
} from "../i18n/accountLocale";
import { AccountLanguageModal } from "../components/AccountLanguageModal";
import { DefaultSiteLogoIcon } from "../components/DefaultSiteLogoIcon";
import { IdentitySwitcher } from "../components/IdentitySwitcher";
import {
  fetchAndSyncIdentityContext,
  hasOrgPermission,
  hasPlatformPermission,
  readIdentityContext,
  type StoredIdentityContext,
} from "../identitySession";
import { IDENTITY_CONTEXT_UPDATED_EVENT } from "../components/NotificationBell";
import { buildSearchString, withUpdatedSearch } from "../utils/urlState";
import { resolveSafeImageURL } from "../utils/safeRedirect";
import {
  persistFirstPartySessionContext,
  readBrowserSessionMeta,
  readSessionToken,
  readUserRole,
} from "../authSession";
import { applyPreferredLocaleFromSession } from "../i18n/accountLocalePreference";
import { DeveloperLanguageModal } from "../pages/developer/components/common/DeveloperLanguageModal";
import { lazyWithRetry } from "../utils/lazyWithRetry";
import {
  ensureDeveloperTranslationsLoaded,
  getDeveloperFallbackMessages,
  isDeveloperTranslationsLoaded,
} from "../pages/developer/i18n";
import { useAdminI18n } from "../pages/admin/i18n";

const AdminLanguageModal = lazyWithRetry(() =>
  import("../pages/admin/components/common/AdminLanguageModal").then((m) => ({
    default: m.AdminLanguageModal,
  })),
);
import {
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
} from "../siteBranding";
import { updateUserProfile } from "../pages/user/services/userApi";
import { fetchPublicSettings, mergePublicSettingsCache } from "../publicSettings";

const { Header, Content, Sider } = Layout;

export function ConsoleAppLayout() {
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const screens = Grid.useBreakpoint();
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const currentRole = readUserRole();
  const { t: adminT } = useAdminI18n(currentRole === "admin");
  const sessionToken = readSessionToken();
  const browserSession = readBrowserSessionMeta();
  const [collapsed, setCollapsed] = useState(false);
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(
    localStorage.getItem("site_logo_data_url") || "",
  );
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [developerTranslationsReady, setDeveloperTranslationsReady] = useState(
    () => isDeveloperTranslationsLoaded(i18n.language),
  );
  const accountLocale = normalizeAccountLocale(i18n.language);
  const brandingLocale = i18n.language;
  const developerFallback = getDeveloperFallbackMessages(i18n.language);
  const sharedSearch = buildSearchString(location.search);
  const hasMeasuredScreens = Object.keys(screens).length > 0;
  const isMobile = hasMeasuredScreens
    ? !screens.md
    : typeof window !== "undefined" && window.innerWidth < 768;
  const isCompactHeader = isMobile || (hasMeasuredScreens && !screens.lg);
  const selectedMenuKey = useMemo(() => {
    if (location.pathname === "/admin/send-logs/emails") {
      return "/admin/send-logs/emails";
    }
    if (location.pathname === "/admin/send-logs/phones") {
      return "/admin/send-logs/phones";
    }
    if (location.pathname === "/admin/risk-logs") {
      return "/admin/risk-logs";
    }
    if (/^\/org\/[^/]+\/docs(\/manual)?\/?$/.test(location.pathname)) {
      const orgId = location.pathname.split("/").filter(Boolean)[1] || "";
      return `/org/${orgId}/docs/quickstart`;
    }
    return location.pathname;
  }, [location.pathname]);
  const openMenuKeys = useMemo(() => {
    if (location.pathname.startsWith("/admin/send-logs/")) {
      return ["/admin/send-logs"];
    }
    if (
      location.pathname === "/admin/audit-logs" ||
      location.pathname === "/admin/developer-access-logs" ||
      location.pathname === "/admin/user-operation-logs" ||
      location.pathname === "/admin/login-history" ||
      location.pathname === "/admin/notification-logs"
    ) {
      return ["/admin/logs"];
    }
    if (location.pathname.includes("/docs")) {
      const isOrg = location.pathname.startsWith("/org/");
      const base = isOrg
        ? `/org/${location.pathname.split("/").filter(Boolean)[1] || ""}`
        : "/developer";
      if (location.pathname.includes("/docs/examples")) {
        return [`${base}/integration`, `${base}/docs/examples-menu`];
      }
      if (isOrg) {
        return [`${base}/integration`, `${base}/docs/manual-menu`];
      }
      return [`${base}/integration`];
    }
    return [];
  }, [location.pathname]);
  const isOrgRoute = location.pathname.startsWith("/org/");
  const activeOrgId = isOrgRoute
    ? location.pathname.split("/").filter(Boolean)[1] || ""
    : "";
  const [identityCtx, setIdentityCtx] = useState<StoredIdentityContext | null>(
    () => readIdentityContext(),
  );

  useEffect(() => {
    let active = true;
    void fetchAndSyncIdentityContext()
      .then((next) => {
        if (active) {
          setIdentityCtx(next);
        }
      })
      .catch(() => undefined);

    const handleUpdated = () => {
      if (active) {
        setIdentityCtx(readIdentityContext());
      }
    };
    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, handleUpdated);
    return () => {
      active = false;
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, handleUpdated);
    };
  }, [activeOrgId]);

  const activeOrgSummary = identityCtx?.organizations.find(
    (item) => item.org_id === activeOrgId,
  );
  const platformPerms = identityCtx?.platformPermissions || [];
  const orgPerms = activeOrgSummary?.permissions || [];
  const hasLoadedOrgSummary = Boolean(activeOrgSummary);

  const menuItems = useMemo(() => {
    if (isOrgRoute && activeOrgId) {
      const base = `/org/${activeOrgId}`;
      const canOrg = (perm: string) =>
        hasLoadedOrgSummary && hasOrgPermission(orgPerms, perm);
      const list = [
        {
          key: `${base}/overview`,
          icon: <HomeOutlined />,
          label: t("orgWorkspace.overviewMenu"),
          visible: true,
        },
        {
          key: `${base}/apps`,
          icon: <AppstoreOutlined />,
          label: t("orgWorkspace.appsTitle"),
          visible: canOrg("org.apps:read"),
        },
        {
          key: `${base}/gateway-policies`,
          icon: <ApiOutlined />,
          label: t("orgWorkspace.gatewayTitle", { defaultValue: "网关策略" }),
          visible: canOrg("org.gateway:read"),
        },
        {
          key: `${base}/members`,
          icon: <TeamOutlined />,
          label: t("orgWorkspace.membersTitle"),
          visible: canOrg("org.members:read"),
        },
        {
          key: `${base}/departments`,
          icon: <ApartmentOutlined />,
          label: t("orgWorkspace.departmentsTitle"),
          visible: canOrg("org.departments:read"),
        },
        {
          key: `${base}/groups`,
          icon: <UsergroupAddOutlined />,
          label: t("orgWorkspace.groupsTitle"),
          visible: canOrg("org.groups:read"),
        },
        {
          key: `${base}/roles`,
          icon: <SafetyCertificateOutlined />,
          label: t("orgWorkspace.rolesTitle"),
          visible: canOrg("org.roles:read"),
        },
        {
          key: `${base}/audit`,
          icon: <FileTextOutlined />,
          label: t("orgWorkspace.auditTitle"),
          visible: canOrg("org.audit:read"),
        },
        {
          key: `${base}/settings`,
          icon: <SettingOutlined />,
          label: t("orgWorkspace.settingsTitle"),
          visible: canOrg("org.settings:read"),
        },
        {
          key: `${base}/integration`,
          icon: <BookOutlined />,
          label: developerTranslationsReady
            ? t("menu.integration", { ns: "developer" })
            : developerFallback.menu.integration,
          visible: true,
          children: [
            {
              key: `${base}/docs/manual-menu`,
              label: developerTranslationsReady
                ? t("menu.docsManual", { ns: "developer" })
                : developerFallback.menu.docsManual,
              children: [
                {
                  key: `${base}/docs/quickstart`,
                  label: developerTranslationsReady
                    ? t("menu.docsQuickstart", { ns: "developer" })
                    : developerFallback.menu.docsQuickstart,
                },
                {
                  key: `${base}/docs/auth-tokens`,
                  label: developerTranslationsReady
                    ? t("menu.docsAuthTokens", { ns: "developer" })
                    : developerFallback.menu.docsAuthTokens,
                },
                {
                  key: `${base}/docs/scopes-claims`,
                  label: developerTranslationsReady
                    ? t("menu.docsScopesClaims", { ns: "developer" })
                    : developerFallback.menu.docsScopesClaims,
                },
                {
                  key: `${base}/docs/logout-session`,
                  label: developerTranslationsReady
                    ? t("menu.docsLogoutSession", { ns: "developer" })
                    : developerFallback.menu.docsLogoutSession,
                },
                {
                  key: `${base}/docs/access-control`,
                  label: developerTranslationsReady
                    ? t("menu.docsAccessControl", { ns: "developer" })
                    : developerFallback.menu.docsAccessControl,
                },
                {
                  key: `${base}/docs/troubleshooting`,
                  label: developerTranslationsReady
                    ? t("menu.docsTroubleshooting", { ns: "developer" })
                    : developerFallback.menu.docsTroubleshooting,
                },
              ],
            },
            {
              key: `${base}/docs/examples-menu`,
              label: developerTranslationsReady
                ? t("menu.docsExamples", { ns: "developer" })
                : developerFallback.menu.docsExamples,
              children: [
                {
                  key: `${base}/docs/examples`,
                  label: developerTranslationsReady
                    ? t("pageMeta.docsExamples.title", { ns: "developer" })
                    : developerFallback.menu.docsExamples,
                },
                { key: `${base}/docs/examples/go`, label: "Go" },
                { key: `${base}/docs/examples/csharp`, label: "C#" },
                { key: `${base}/docs/examples/php`, label: "PHP" },
                { key: `${base}/docs/examples/java`, label: "Java" },
                { key: `${base}/docs/examples/nodejs`, label: "Node.js" },
                { key: `${base}/docs/examples/python`, label: "Python" },
                { key: `${base}/docs/examples/ruby`, label: "Ruby" },
                { key: `${base}/docs/examples/rust`, label: "Rust" },
              ],
            },
          ],
        },
      ];
      return list.filter((i) => i.visible).map(({ visible: _v, ...rest }) => rest);
    }

    const can = (perm: string) =>
      !platformPerms.length
        ? currentRole === "admin"
        : hasPlatformPermission(platformPerms, perm);

    return [
      ...(can("platform.dashboard:read")
        ? [{ key: "/admin", icon: <HomeOutlined />, label: adminT("admin.dashboard") }]
        : []),
      ...(can("platform.users:read")
        ? [{ key: "/admin/users", icon: <UsergroupAddOutlined />, label: adminT("admin.userManagement") }]
        : []),
      ...(can("platform.orgs:read")
        ? [
            { key: "/admin/organizations", icon: <ApartmentOutlined />, label: t("adminNav.organizations") },
            { key: "/admin/org-email-domains", icon: <MailOutlined />, label: adminT("admin.orgEmailDomains") },
          ]
        : []),
      ...(can("platform.roles:read")
        ? [{ key: "/admin/roles", icon: <SafetyCertificateOutlined />, label: t("adminNav.roles") }]
        : []),
      ...(can("platform.apps:read")
        ? [{ key: "/admin/apps", icon: <AppstoreOutlined />, label: adminT("admin.applicationManagement") }]
        : []),
      ...(can("platform.settings:read")
        ? [{ key: "/admin/gateway-policies", icon: <ApiOutlined />, label: adminT("admin.gatewayPolicies") }]
        : []),
      ...(can("platform.send_logs:read")
        ? [
            {
              key: "/admin/send-logs",
              icon: <FileTextOutlined />,
              label: adminT("admin.sendLogs"),
              children: [
                { key: "/admin/send-logs/emails", icon: <MailOutlined />, label: adminT("admin.emailSendLogs") },
                { key: "/admin/send-logs/phones", icon: <PhoneOutlined />, label: adminT("admin.smsSendLogs") },
              ],
            },
          ]
        : []),
      ...(can("platform.audit:read")
        ? [
            {
              key: "/admin/logs",
              icon: <MenuOutlined />,
              label: adminT("admin.logs"),
              children: [
                { key: "/admin/audit-logs", icon: <MenuOutlined />, label: adminT("admin.auditLogs") },
                { key: "/admin/developer-access-logs", icon: <FileTextOutlined />, label: adminT("admin.developerAccessLogs") },
                { key: "/admin/user-operation-logs", icon: <UserOutlined />, label: adminT("admin.userOperationLogs") },
                { key: "/admin/login-history", icon: <SafetyCertificateOutlined />, label: adminT("admin.loginHistory") },
                { key: "/admin/notification-logs", icon: <MailOutlined />, label: adminT("admin.notificationLogs") },
              ],
            },
          ]
        : []),
      ...(can("platform.risk:read")
        ? [{ key: "/admin/risk-logs", icon: <BarChartOutlined />, label: adminT("admin.riskLogs") }]
        : []),
      ...(can("platform.settings:read")
        ? [{ key: "/admin/settings", icon: <SettingOutlined />, label: adminT("admin.systemSettings") }]
        : []),
    ];
  }, [
    activeOrgId,
    adminT,
    currentRole,
    developerFallback,
    developerTranslationsReady,
    hasLoadedOrgSummary,
    isOrgRoute,
    orgPerms,
    platformPerms,
    t,
  ]);

  const roleTitle = isOrgRoute
    ? activeOrgSummary?.name || t("orgWorkspace.workspaceTitle")
    : adminT("admin.adminConsole");
  const roleLabel =
    currentRole === "admin"
      ? adminT("admin.administrator")
      : currentRole === "developer"
        ? developerTranslationsReady
          ? t("appLayout.role", { ns: "developer" })
          : developerFallback.appLayout.role
        : "当前账号";
  const headerTitleText = isCompactHeader ? roleTitle : `${siteName} ${roleTitle}`;

  const siteLogoUrl = useMemo(
    () => resolveSafeImageURL(siteLogoDataUrl, backendOrigin),
    [backendOrigin, siteLogoDataUrl],
  );

  useEffect(() => {
    if (browserSession?.authenticatedAt) {
      persistFirstPartySessionContext(
        currentRole,
        browserSession.authenticatedAt,
        browserSession.userId,
      );
    }
  }, [browserSession?.authenticatedAt, browserSession?.userId, currentRole]);

  useEffect(() => {
    void applyPreferredLocaleFromSession().catch(() => undefined);
  }, []);

  useEffect(() => {
    if (currentRole !== "developer" && !isOrgRoute) {
      setDeveloperTranslationsReady(false);
      return;
    }

    let active = true;
    if (isDeveloperTranslationsLoaded(i18n.language)) {
      setDeveloperTranslationsReady(true);
      return;
    }

    setDeveloperTranslationsReady(false);
    void ensureDeveloperTranslationsLoaded(i18n.language).then(() => {
      if (!active) {
        return;
      }
      setDeveloperTranslationsReady(true);
    });

    return () => {
      active = false;
    };
  }, [currentRole, i18n.language, isOrgRoute]);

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

  return (
    <Layout className="app-shell">
      {!isMobile ? (
        <Sider
          width={240}
          collapsible
          collapsed={collapsed}
          trigger={null}
          theme="light"
          className="app-sider"
        >
          <div className={`brand ${collapsed ? "brand-collapsed" : ""}`}>
            {siteLogoUrl ? (
              <img
                src={siteLogoUrl}
                alt={siteName}
                className="brand-logo-image"
              />
            ) : (
              <DefaultSiteLogoIcon className="brand-logo-image brand-logo-image--default" />
            )}
            {!collapsed ? <span>{siteName}</span> : null}
          </div>
          <Menu
            className="app-side-menu"
            mode="inline"
            selectedKeys={[selectedMenuKey]}
            defaultOpenKeys={openMenuKeys}
            items={menuItems}
            onClick={({ key }) => navigate(`${key}${sharedSearch}`)}
          />
        </Sider>
      ) : (
        <Drawer
          placement="left"
          width={260}
          open={mobileNavOpen}
          onClose={() => setMobileNavOpen(false)}
          closable={false}
          className="app-mobile-nav-drawer"
          styles={{ body: { padding: 0 } }}
        >
          <div className="brand">
            {siteLogoUrl ? (
              <img
                src={siteLogoUrl}
                alt={siteName}
                className="brand-logo-image"
              />
            ) : (
              <DefaultSiteLogoIcon className="brand-logo-image brand-logo-image--default" />
            )}
            <span>{siteName}</span>
          </div>
          <Menu
            className="app-side-menu"
            mode="inline"
            selectedKeys={[selectedMenuKey]}
            defaultOpenKeys={openMenuKeys}
            items={menuItems}
            onClick={({ key }) => {
              setMobileNavOpen(false);
              navigate(`${key}${sharedSearch}`);
            }}
          />
        </Drawer>
      )}
      <Layout className="app-main-shell">
        <Header className="app-header">
          <div className="app-header-title">
            <Button
              type="text"
              className="app-header-trigger"
              icon={
                isMobile ? (
                  <MenuOutlined />
                ) : collapsed ? (
                  <MenuUnfoldOutlined />
                ) : (
                  <MenuFoldOutlined />
                )
              }
              onClick={() => {
                if (isMobile) {
                  setMobileNavOpen(true);
                } else {
                  setCollapsed((value) => !value);
                }
              }}
            />
            <Typography.Title
              level={4}
              className="app-header-heading"
              style={{ margin: 0 }}
              ellipsis={{ tooltip: headerTitleText }}
            >
              {headerTitleText}
            </Typography.Title>
          </div>
          <div className="app-header-actions">
            <IdentitySwitcher
              compact={isCompactHeader}
              buttonType={isCompactHeader ? "text" : "default"}
              className={isCompactHeader ? "app-header-user" : undefined}
            />
            <Button
              type="text"
              className="app-header-user"
              icon={<GlobalOutlined />}
              onClick={() => setLanguageModalOpen(true)}
            >
              {isCompactHeader
                ? null
                : currentRole === "admin"
                  ? adminT("admin.language")
                  : t("header.language")}
            </Button>
            <Dropdown
              trigger={["click"]}
              menu={{
                items: [
                  {
                    key: "logout",
                    icon: <LogoutOutlined />,
                    label: t("header.logout"),
                  },
                ],
                onClick: ({ key }) => {
                  if (key === "logout") {
                    void handleLogout();
                  }
                },
              }}
            >
              <Button type="text" className="app-header-user">
                <Space size={6}>
                  <UserOutlined />
                  {isCompactHeader ? null : <span>{roleLabel}</span>}
                  <DownOutlined />
                </Space>
              </Button>
            </Dropdown>
          </div>
        </Header>
        <Content className="app-content">
          <Outlet />
        </Content>
        {currentRole === "admin" ? (
          <Suspense fallback={null}>
            <AdminLanguageModal
              open={languageModalOpen}
              currentLocale={accountLocale}
              onClose={() => setLanguageModalOpen(false)}
              onSelect={(locale) => void updateAccountLocale(locale)}
            />
          </Suspense>
        ) : currentRole === "developer" ? (
          <DeveloperLanguageModal
            open={languageModalOpen}
            currentLocale={accountLocale}
            onClose={() => setLanguageModalOpen(false)}
            onSelect={(locale) => void updateAccountLocale(locale)}
          />
        ) : (
          <AccountLanguageModal
            open={languageModalOpen}
            currentLocale={accountLocale}
            title={t("header.languageModalTitle")}
            description={t("header.languageModalDesc")}
            onClose={() => setLanguageModalOpen(false)}
            onSelect={(locale) => void updateAccountLocale(locale)}
          />
        )}
      </Layout>
    </Layout>
  );
}
