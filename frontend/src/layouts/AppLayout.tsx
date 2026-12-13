import {
  AppstoreOutlined,
  BarChartOutlined,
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
  ReadOutlined,
  SettingOutlined,
  UserOutlined,
  UsergroupAddOutlined,
} from "@ant-design/icons";
import { useEffect, useMemo, useState } from "react";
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
import { buildSearchString, withUpdatedSearch } from "../utils/urlState";
import {
  persistFirstPartySessionContext,
  readBrowserSessionMeta,
  readSessionToken,
  readUserRole,
} from "../authSession";
import { applyPreferredLocaleFromSession } from "../i18n/accountLocalePreference";
import { DeveloperLanguageModal } from "../pages/developer/components/common/DeveloperLanguageModal";
import { AdminLanguageModal } from "../pages/admin/components/common/AdminLanguageModal";
import {
  ensureDeveloperTranslationsLoaded,
  getDeveloperFallbackMessages,
  isDeveloperTranslationsLoaded,
} from "../pages/developer/i18n";
import { useAdminI18n } from "../pages/admin/i18n";
import {
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
} from "../siteBranding";
import { updateUserProfile } from "../pages/user/services/userApi";
import { fetchPublicSettings, mergePublicSettingsCache } from "../publicSettings";

import {
  csharpMenuIcon,
  goMenuIcon,
  javaMenuIcon,
  nodejsMenuIcon,
  phpMenuIcon,
  pythonMenuIcon,
  rubyMenuIcon,
  rustMenuIcon,
} from "./languageIcons";
import { UserShellLayout } from "./UserShellLayout";

const { Header, Content, Sider } = Layout;

export function AppLayout() {
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const screens = Grid.useBreakpoint();
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const { t: adminT } = useAdminI18n();
  const currentRole = readUserRole();
  const sessionToken = readSessionToken();
  const browserSession = readBrowserSessionMeta();
  const [collapsed, setCollapsed] = useState(false);
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(
    localStorage.getItem("site_logo_data_url") || "",
  );
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [mobileUserMenuOpen, setMobileUserMenuOpen] = useState(false);
  const [developerTranslationsReady, setDeveloperTranslationsReady] = useState(
    () => isDeveloperTranslationsLoaded(i18n.language),
  );
  const accountLocale = normalizeAccountLocale(i18n.language);
  const brandingLocale = i18n.language;
  const developerFallback = getDeveloperFallbackMessages(i18n.language);
  const sharedSearch = buildSearchString(location.search);
  const isMobile = !screens.lg;
  const isCompactHeader = !screens.md;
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
    return location.pathname;
  }, [location.pathname]);
  const openMenuKeys = useMemo(() => {
    if (location.pathname.startsWith("/admin/send-logs/")) {
      return ["/admin/send-logs"];
    }
    if (
      location.pathname === "/admin/audit-logs" ||
      location.pathname === "/admin/developer-access-logs"
    ) {
      return ["/admin/logs"];
    }
    if (location.pathname.startsWith("/developer/docs")) {
      return location.pathname.startsWith("/developer/docs/examples")
        ? ["/developer/integration", "/developer/docs/examples"]
        : ["/developer/integration"];
    }
    return [];
  }, [location.pathname]);
  const menuItems =
    currentRole === "admin"
      ? [
          {
            key: "/admin",
            icon: <HomeOutlined />,
            label: adminT("admin.dashboard"),
          },
          {
            key: "/admin/profile",
            icon: <UserOutlined />,
            label: adminT("admin.profile"),
          },
          {
            key: "/admin/users",
            icon: <UsergroupAddOutlined />,
            label: adminT("admin.userManagement"),
          },
          {
            key: "/admin/apps",
            icon: <AppstoreOutlined />,
            label: adminT("admin.applicationManagement"),
          },
          {
            key: "/admin/send-logs",
            icon: <FileTextOutlined />,
            label: adminT("admin.sendLogs"),
            children: [
              {
                key: "/admin/send-logs/emails",
                icon: <MailOutlined />,
                label: adminT("admin.emailSendLogs"),
              },
              {
                key: "/admin/send-logs/phones",
                icon: <PhoneOutlined />,
                label: adminT("admin.smsSendLogs"),
              },
            ],
          },
          {
            key: "/admin/logs",
            icon: <MenuOutlined />,
            label: adminT("admin.logs"),
            children: [
              {
                key: "/admin/audit-logs",
                icon: <MenuOutlined />,
                label: adminT("admin.auditLogs"),
              },
              {
                key: "/admin/developer-access-logs",
                icon: <FileTextOutlined />,
                label: adminT("admin.developerAccessLogs"),
              },
            ],
          },
          {
            key: "/admin/risk-logs",
            icon: <BarChartOutlined />,
            label: adminT("admin.riskLogs"),
          },
          {
            key: "/admin/settings",
            icon: <SettingOutlined />,
            label: adminT("admin.systemSettings"),
          },
        ]
      : currentRole === "developer"
        ? [
            {
              key: "/developer",
              icon: <HomeOutlined />,
              label: developerTranslationsReady
                ? t("menu.dashboard", { ns: "developer" })
                : developerFallback.menu.dashboard,
            },
            {
              key: "/developer/profile",
              icon: <UserOutlined />,
              label: developerTranslationsReady
                ? t("menu.profile", { ns: "developer" })
                : developerFallback.menu.profile,
            },
            {
              key: "/developer/console",
              icon: <AppstoreOutlined />,
              label: developerTranslationsReady
                ? t("menu.console", { ns: "developer" })
                : developerFallback.menu.console,
            },
            {
              key: "/developer/user-access",
              icon: <UsergroupAddOutlined />,
              label: developerTranslationsReady
                ? t("menu.userAccess", { ns: "developer" })
                : developerFallback.menu.userAccess,
            },
            {
              key: "/developer/audit-logs",
              icon: <FileTextOutlined />,
              label: developerTranslationsReady
                ? t("menu.auditLogs", { ns: "developer" })
                : developerFallback.menu.auditLogs,
            },
            {
              key: "/developer/user-analytics",
              icon: <BarChartOutlined />,
              label: developerTranslationsReady
                ? t("menu.analytics", { ns: "developer" })
                : developerFallback.menu.analytics,
            },
            {
              key: "/developer/integration",
              icon: <ReadOutlined />,
              label: developerTranslationsReady
                ? t("menu.integration", { ns: "developer" })
                : developerFallback.menu.integration,
              children: [
                {
                  key: "/developer/docs/manual",
                  icon: <ReadOutlined />,
                  label: developerTranslationsReady
                    ? t("menu.docsManual", { ns: "developer" })
                    : developerFallback.menu.docsManual,
                },
                {
                  key: "/developer/docs/examples",
                  icon: <FileTextOutlined />,
                  label: developerTranslationsReady
                    ? t("menu.docsExamples", { ns: "developer" })
                    : developerFallback.menu.docsExamples,
                  children: [
                    {
                      key: "/developer/docs/examples/go",
                      icon: goMenuIcon(),
                      label: "Go",
                    },
                    {
                      key: "/developer/docs/examples/csharp",
                      icon: csharpMenuIcon(),
                      label: "C#",
                    },
                    {
                      key: "/developer/docs/examples/php",
                      icon: phpMenuIcon(),
                      label: "PHP",
                    },
                    {
                      key: "/developer/docs/examples/java",
                      icon: javaMenuIcon(),
                      label: "Java",
                    },
                    {
                      key: "/developer/docs/examples/nodejs",
                      icon: nodejsMenuIcon(),
                      label: "Node.js",
                    },
                    {
                      key: "/developer/docs/examples/python",
                      icon: pythonMenuIcon(),
                      label: "Python",
                    },
                    {
                      key: "/developer/docs/examples/ruby",
                      icon: rubyMenuIcon(),
                      label: "Ruby",
                    },
                    {
                      key: "/developer/docs/examples/rust",
                      icon: rustMenuIcon(),
                      label: "Rust",
                    },
                  ],
                },
              ],
            },
          ]
        : [{ key: "/me", icon: <UserOutlined />, label: "用户中心" }];

  const roleTitle =
    currentRole === "admin"
      ? adminT("admin.adminConsole")
      : currentRole === "developer"
        ? developerTranslationsReady
          ? t("appLayout.title", { ns: "developer" })
          : developerFallback.appLayout.title
        : "用户中心";
  const roleLabel =
    currentRole === "admin"
      ? adminT("admin.administrator")
      : currentRole === "developer"
        ? developerTranslationsReady
          ? t("appLayout.role", { ns: "developer" })
          : developerFallback.appLayout.role
        : "当前账号";
  const headerTitleText = isCompactHeader ? roleTitle : `${siteName} ${roleTitle}`;

  const siteLogoUrl = useMemo(() => {
    if (!siteLogoDataUrl) {
      return "";
    }
    return siteLogoDataUrl.startsWith("http") || siteLogoDataUrl.startsWith("data:")
      ? siteLogoDataUrl
      : `${backendOrigin}${siteLogoDataUrl}`;
  }, [backendOrigin, siteLogoDataUrl]);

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
    if (currentRole !== "developer") {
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
  }, [currentRole, i18n.language]);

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

  if (currentRole === "user") {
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

  return (
    <Layout className="app-shell">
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
      <Layout className="app-main-shell">
        <Header className="app-header">
          <div className="app-header-title">
            <Space size={12}>
              <Button
                type="text"
                className="app-header-trigger"
                icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                onClick={() => setCollapsed((value) => !value)}
              />
              <Typography.Title
                level={4}
                className="app-header-heading"
                style={{ margin: 0 }}
                ellipsis={{ tooltip: headerTitleText }}
              >
                {headerTitleText}
              </Typography.Title>
            </Space>
          </div>
          <Space size={12}>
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
                <Space size={8}>
                  <UserOutlined />
                  {isCompactHeader ? null : <span>{roleLabel}</span>}
                  <DownOutlined />
                </Space>
              </Button>
            </Dropdown>
          </Space>
        </Header>
        <Content className="app-content">
          <Outlet />
        </Content>
        {currentRole === "admin" ? (
          <AdminLanguageModal
            open={languageModalOpen}
            currentLocale={accountLocale}
            onClose={() => setLanguageModalOpen(false)}
            onSelect={(locale) => void updateAccountLocale(locale)}
          />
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
