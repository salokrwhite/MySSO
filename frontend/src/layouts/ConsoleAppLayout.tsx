import {
  ApartmentOutlined,
  ApiOutlined,
  AppstoreOutlined,
  ArrowLeftOutlined,
  BarChartOutlined,
  BookOutlined,
  DesktopOutlined,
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
import { Suspense, useEffect, useMemo, useRef, useState } from "react";
import {
  Button,
  Drawer,
  Dropdown,
  Grid,
  Layout,
  Menu,
  type MenuProps,
  Space,
  Typography,
} from "antd";
import { Outlet, useLocation, useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { getPreferredBackendOrigin } from "../api/client";
import { normalizeAccountLocale } from "../i18n/accountLocale";
import {
  isTwoLocaleWorkspacePath,
  resolveTwoLocaleWorkspaceLanguage,
} from "../i18n/workspaceLocale";
import { AccountLanguageModal } from "../components/AccountLanguageModal";
import { DefaultSiteLogoIcon } from "../components/DefaultSiteLogoIcon";
import { IdentitySwitcher } from "../components/IdentitySwitcher";
import { OidcLogoutForm } from "../components/OidcLogoutForm";
import {
  fetchAndSyncIdentityContext,
  hasOrgPermission,
  hasPlatformPermission,
} from "../identitySession";
import { useIdentityContextState } from "../hooks/useIdentityContextState";
import { useSiteBrandingState } from "../hooks/useSiteBrandingState";
import { NotificationBell } from "../components/NotificationBell";
import { buildSearchString } from "../utils/urlState";
import { resolveSafeImageURL } from "../utils/safeRedirect";
import {
  persistFirstPartySessionContext,
  readBrowserSessionMeta,
  readSessionToken,
  readUserRole,
} from "../authSession";
import { applyPreferredLocaleFromSession } from "../i18n/accountLocalePreference";
import { useAccountLocaleControl } from "../pages/auth/hooks/useAccountLocaleControl";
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
  updateUserOverviewCache,
  updateUserProfile,
} from "../pages/user/services/userApi";

const { Header, Content, Sider } = Layout;

export function ConsoleAppLayout() {
  const backendOrigin = getPreferredBackendOrigin();
  const logoutFormRef = useRef<HTMLFormElement | null>(null);
  const screens = Grid.useBreakpoint();
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const currentRole = readUserRole();
  const isAdminRoute =
    location.pathname === "/admin" || location.pathname.startsWith("/admin/");
  const { t: adminT } = useAdminI18n(isAdminRoute);
  const sessionToken = readSessionToken();
  const browserSession = readBrowserSessionMeta();
  const [collapsed, setCollapsed] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [developerTranslationsReady, setDeveloperTranslationsReady] = useState(
    () => isDeveloperTranslationsLoaded(i18n.language),
  );
  const brandingLocale = isTwoLocaleWorkspacePath(location.pathname)
    ? resolveTwoLocaleWorkspaceLanguage(i18n.language)
    : i18n.language;
  const { siteName, siteLogoDataUrl } = useSiteBrandingState(brandingLocale);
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
  const developerFallback = getDeveloperFallbackMessages(i18n.language);
  const sharedSearch = buildSearchString(location.search);
  const hasMeasuredScreens = Object.keys(screens).length > 0;
  const isMobile = hasMeasuredScreens
    ? !screens.md
    : typeof window !== "undefined" && window.innerWidth < 768;
  const isCompactHeader = isMobile || (hasMeasuredScreens && !screens.lg);
  const isOrgRoute = location.pathname.startsWith("/org/");
  const activeOrgId = isOrgRoute
    ? location.pathname.split("/").filter(Boolean)[1] || ""
    : "";
  const isOrgDocsRoute =
    isOrgRoute &&
    Boolean(activeOrgId) &&
    /^\/org\/[^/]+\/docs(\/|$)/.test(location.pathname);
  const lastOrgWorkspacePathRef = useRef<string>("");
  useEffect(() => {
    if (isOrgRoute && activeOrgId && !isOrgDocsRoute) {
      lastOrgWorkspacePathRef.current = location.pathname;
    }
  }, [activeOrgId, isOrgDocsRoute, isOrgRoute, location.pathname]);

  const [docsOpenKeys, setDocsOpenKeys] = useState<string[]>([]);
  const lastDocsOrgIdRef = useRef<string>(activeOrgId);

  useEffect(() => {
    if (!isOrgDocsRoute || !activeOrgId) {
      return;
    }
    if (lastDocsOrgIdRef.current !== activeOrgId) {
      lastDocsOrgIdRef.current = activeOrgId;
      setDocsOpenKeys([]);
    }
  }, [activeOrgId, isOrgDocsRoute]);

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
    if (/^\/org\/[^/]+\/docs\/.+/.test(location.pathname)) {
      return location.pathname.replace(/\/+$/, "");
    }
    return location.pathname;
  }, [location.pathname]);
  const openMenuKeys = useMemo(() => {
    if (location.pathname.startsWith("/admin/send-logs/")) {
      return ["/admin/send-logs"];
    }
    if (
      location.pathname === "/admin/audit-logs" ||
      location.pathname === "/admin/org-access-logs" ||
      location.pathname === "/admin/user-operation-logs" ||
      location.pathname === "/admin/login-history" ||
      location.pathname === "/admin/notification-logs"
    ) {
      return ["/admin/logs"];
    }
    return [];
  }, [location.pathname]);
  const [identityCtx] = useIdentityContextState({ refreshKey: activeOrgId });

  const activeOrgSummary = identityCtx?.organizations.find(
    (item) => item.org_id === activeOrgId,
  );
  const platformPerms = identityCtx?.platformPermissions || [];
  const orgPerms = activeOrgSummary?.permissions || [];
  const hasDelegatedApps = Boolean(activeOrgSummary?.has_delegated_apps);
  const hasDelegatedGroups = Boolean(activeOrgSummary?.has_delegated_groups);
  const hasLoadedOrgSummary = Boolean(activeOrgSummary);

  const menuItems = useMemo<MenuProps["items"]>(() => {
    if (isOrgRoute && activeOrgId) {
      const base = `/org/${activeOrgId}`;
      if (isOrgDocsRoute) {
        return [
          {
            key: "docs-back",
            icon: <ArrowLeftOutlined />,
            label: developerTranslationsReady
              ? t("menu.backToWorkspace", { ns: "developer" })
              : developerFallback.menu.backToWorkspace,
          },
          { type: "divider" },
          {
            key: `${base}/docs/group-basics`,
            label: developerTranslationsReady
              ? t("menu.docsGroupBasics", { ns: "developer" })
              : developerFallback.menu.docsGroupBasics,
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
            ],
          },
          {
            key: `${base}/docs/group-services`,
            label: developerTranslationsReady
              ? t("menu.docsGroupServices", { ns: "developer" })
              : developerFallback.menu.docsGroupServices,
            children: [
              {
                key: `${base}/docs/m2m-openapi`,
                label: developerTranslationsReady
                  ? t("menu.docsM2MOpenAPI", { ns: "developer" })
                  : developerFallback.menu.docsM2MOpenAPI,
              },
              {
                key: `${base}/docs/gateway-auth`,
                label: developerTranslationsReady
                  ? t("menu.docsGatewayAuth", { ns: "developer" })
                  : developerFallback.menu.docsGatewayAuth,
              },
              {
                key: `${base}/docs/app-permissions`,
                label: developerTranslationsReady
                  ? t("menu.docsAppPermissions", { ns: "developer" })
                  : developerFallback.menu.docsAppPermissions,
              },
            ],
          },
          {
            key: `${base}/docs/group-security`,
            label: developerTranslationsReady
              ? t("menu.docsGroupSecurity", { ns: "developer" })
              : developerFallback.menu.docsGroupSecurity,
            children: [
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
                  ? t("menu.docsExamplesOverview", { ns: "developer" })
                  : developerFallback.menu.docsExamplesOverview,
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
        ];
      }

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
          visible:
            hasLoadedOrgSummary &&
            (hasOrgPermission(orgPerms, "org.apps:read") || hasDelegatedApps),
        },
        {
          key: `${base}/gateway-policies`,
          icon: <ApiOutlined />,
          label: t("orgWorkspace.gatewayTitle"),
          visible: canOrg("org.gateway:read"),
        },
        {
          key: `${base}/members`,
          icon: <TeamOutlined />,
          label: t("orgWorkspace.membersTitle"),
          visible: canOrg("org.members:read"),
        },
        {
          key: `${base}/sessions`,
          icon: <DesktopOutlined />,
          label: t("security.activeSessionsMenu"),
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
          visible:
            hasLoadedOrgSummary &&
            (hasOrgPermission(orgPerms, "org.groups:read") || hasDelegatedGroups),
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
          visible:
            hasLoadedOrgSummary &&
            (hasOrgPermission(orgPerms, "org.audit:read") || hasDelegatedApps),
        },
        {
          key: `${base}/settings`,
          icon: <SettingOutlined />,
          label: t("orgWorkspace.settingsTitle"),
          visible: canOrg("org.settings:read"),
        },
        {
          key: `${base}/docs/quickstart`,
          icon: <BookOutlined />,
          label: developerTranslationsReady
            ? t("menu.integration", { ns: "developer" })
            : developerFallback.menu.integration,
          visible: true,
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
        ? [
            { key: "/admin/users", icon: <UsergroupAddOutlined />, label: adminT("admin.userManagement") },
            { key: "/admin/sessions", icon: <DesktopOutlined />, label: adminT("admin.onlineSessions") },
          ]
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
      ...(can("platform.gateway:read")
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
                { key: "/admin/org-access-logs", icon: <FileTextOutlined />, label: adminT("admin.developerAccessLogs") },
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
    hasDelegatedApps,
    hasDelegatedGroups,
    hasLoadedOrgSummary,
    isOrgDocsRoute,
    isOrgRoute,
    orgPerms,
    platformPerms,
    t,
  ]);

  const roleTitle = isOrgRoute
    ? activeOrgSummary?.name || t("orgWorkspace.workspaceTitle")
    : adminT("admin.adminConsole");
  const accountEmail = (identityCtx?.email || "").trim();
  const roleLabel = isOrgRoute
    ? accountEmail || t("common.currentAccount")
    : isAdminRoute
      ? currentRole === "admin"
        ? adminT("admin.administrator")
        : accountEmail || t("common.currentAccount")
      : accountEmail || t("common.currentAccount");
  const headerTitleText = isCompactHeader ? roleTitle : `${siteName} ${roleTitle}`;

  useEffect(() => {
    if (identityCtx && !accountEmail) {
      void fetchAndSyncIdentityContext({ force: true }).catch(() => undefined);
    }
  }, [accountEmail, identityCtx]);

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
    if (!isOrgRoute) {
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
  }, [i18n.language, isOrgRoute]);

  function handleLogout() {
    logoutFormRef.current?.submit();
  }

  function handleMenuClick(key: string) {
    if (key === "docs-back" && activeOrgId) {
      const prev = lastOrgWorkspacePathRef.current;
      const target =
        prev && prev.startsWith(`/org/${activeOrgId}/`)
          ? prev
          : `/org/${activeOrgId}/overview`;
      navigate(`${target}${sharedSearch}`);
      return;
    }
    navigate(`${key}${sharedSearch}`);
  }

  const navMode = isOrgDocsRoute ? "org-docs" : isOrgRoute ? "org-main" : "admin";

  function renderSideMenu(closeMobileDrawer: boolean) {
    return (
      <div
        key={navMode}
        className={`console-nav-swap${isOrgDocsRoute ? " docs-nav-wrap" : ""}`}
      >
        <Menu
          className="app-side-menu"
          mode="inline"
          selectedKeys={[selectedMenuKey]}
          {...(isOrgDocsRoute
            ? {
                openKeys: docsOpenKeys,
                onOpenChange: (keys) => setDocsOpenKeys(keys),
              }
            : {
                defaultOpenKeys: openMenuKeys,
              })}
          items={menuItems}
          onClick={({ key }) => {
            if (closeMobileDrawer) {
              setMobileNavOpen(false);
            }
            handleMenuClick(String(key));
          }}
        />
      </div>
    );
  }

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
          {renderSideMenu(false)}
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
          {renderSideMenu(true)}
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
                : isAdminRoute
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
                    handleLogout();
                  }
                },
              }}
            >
              <Button type="text" className="app-header-user">
                <Space size={6}>
                  <UserOutlined />
                  {isCompactHeader ? null : (
                    <span
                      title={roleLabel}
                      style={{
                        display: "inline-block",
                        maxWidth: 220,
                        overflow: "hidden",
                        textOverflow: "ellipsis",
                        whiteSpace: "nowrap",
                        verticalAlign: "bottom",
                      }}
                    >
                      {roleLabel}
                    </span>
                  )}
                  <DownOutlined />
                </Space>
              </Button>
            </Dropdown>
          </div>
        </Header>
        <Content
          className={`app-content${isOrgDocsRoute ? " app-content--docs" : ""}`}
        >
          <NotificationBell headless />
          <Outlet />
        </Content>
        <OidcLogoutForm
          formRef={logoutFormRef}
          clientId=""
          postLogoutRedirectUri=""
        />
        {isAdminRoute ? (
          <Suspense fallback={null}>
            <AdminLanguageModal
              open={languageModalOpen}
              currentLocale={accountLocale}
              onClose={() => setLanguageModalOpen(false)}
              onSelect={(locale) => void updateAccountLocale(locale)}
            />
          </Suspense>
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
