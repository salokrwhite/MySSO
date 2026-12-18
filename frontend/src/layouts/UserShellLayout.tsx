import { MenuOutlined } from "@ant-design/icons";
import { Button, Drawer, Layout, Space } from "antd";
import { useTranslation } from "react-i18next";
import { Outlet, useLocation } from "react-router";
import { AccountLanguageModal } from "../components/AccountLanguageModal";
import { DefaultSiteLogoIcon } from "../components/DefaultSiteLogoIcon";
import { IdentitySwitcher } from "../components/IdentitySwitcher";
import { NotificationBell } from "../components/NotificationBell";
import type { AccountLocale } from "../i18n/accountLocale";

const { Header, Content } = Layout;

type UserShellLayoutProps = {
  siteName: string;
  siteLogoUrl: string;
  isMobile: boolean;
  accountLocale: AccountLocale;
  mobileUserMenuOpen: boolean;
  languageModalOpen: boolean;
  onNavigateHome: () => void;
  onNavigateHelp: () => void;
  onMobileUserMenuOpenChange: (open: boolean) => void;
  onLanguageModalOpenChange: (open: boolean) => void;
  onSelectLocale: (locale: AccountLocale) => void;
  buildLegalURL: (kind: "agreement" | "privacy") => string;
  onLogout: () => Promise<void>;
};

export function UserShellLayout({
  siteName,
  siteLogoUrl,
  isMobile,
  accountLocale,
  mobileUserMenuOpen,
  languageModalOpen,
  onNavigateHome,
  onNavigateHelp,
  onMobileUserMenuOpenChange,
  onLanguageModalOpenChange,
  onSelectLocale,
  buildLegalURL,
  onLogout,
}: UserShellLayoutProps) {
  const { t, i18n } = useTranslation();
  const location = useLocation();
  const isHelpRoute =
    location.pathname === "/me/help" ||
    location.pathname.startsWith("/me/help/");

  return (
    <Layout className={`user-shell${isHelpRoute ? " user-shell--help" : ""}`}>
      <Header className="user-shell-header">
        <div className="user-shell-brand" onClick={onNavigateHome}>
          <span className={`user-shell-brand-mark${siteLogoUrl ? "" : " user-shell-brand-mark--default"}`}>
            {siteLogoUrl ? (
              <img src={siteLogoUrl} alt={siteName} className="site-brand-image" />
            ) : (
              <DefaultSiteLogoIcon className="site-brand-default-svg" />
            )}
          </span>
          <span>{siteName}</span>
        </div>
        <Space size={isMobile ? 8 : 20} align="center" className={isMobile ? undefined : "user-shell-links"}>
          {isMobile ? (
            <IdentitySwitcher
              compact
              buttonType="text"
              className="user-shell-mobile-menu"
            />
          ) : (
            <IdentitySwitcher buttonType="link" />
          )}
          <NotificationBell />
          {isMobile ? (
            <Button
              type="text"
              className="user-shell-mobile-menu"
              icon={<MenuOutlined />}
              onClick={() => onMobileUserMenuOpenChange(true)}
            />
          ) : (
            <>
              <Button type="link" onClick={() => onLanguageModalOpenChange(true)}>
                {t("header.language")}
              </Button>
              <Button
                type="link"
                onClick={() => window.open(buildLegalURL("agreement"), "_blank", "noopener,noreferrer")}
              >
                {t("header.agreement")}
              </Button>
              <Button
                type="link"
                onClick={() => window.open(buildLegalURL("privacy"), "_blank", "noopener,noreferrer")}
              >
                {t("header.privacy")}
              </Button>
              <Button type="link" onClick={onNavigateHelp}>
                {t("header.help")}
              </Button>
              <Button type="link" danger onClick={() => void onLogout()}>
                {t("header.logout")}
              </Button>
            </>
          )}
        </Space>
      </Header>
      <Content
        className={`user-shell-content${isHelpRoute ? " user-shell-content--help" : ""}`}
      >
        <Outlet />
      </Content>
      <Drawer
        placement={i18n.language.toLowerCase().startsWith("ar") ? "left" : "right"}
        open={mobileUserMenuOpen}
        onClose={() => onMobileUserMenuOpenChange(false)}
        className="user-shell-mobile-drawer"
        width={260}
      >
        <Space direction="vertical" size={8} style={{ width: "100%" }}>
          <IdentitySwitcher
            buttonType="text"
            className="user-shell-mobile-drawer-link"
            onSwitched={() => onMobileUserMenuOpenChange(false)}
          />
          <Button
            type="text"
            className="user-shell-mobile-drawer-link"
            onClick={() => {
              onMobileUserMenuOpenChange(false);
              onLanguageModalOpenChange(true);
            }}
          >
            {t("header.language")}
          </Button>
          <Button type="text" className="user-shell-mobile-drawer-link">
            <span
              onClick={() => {
                onMobileUserMenuOpenChange(false);
                window.open(buildLegalURL("agreement"), "_blank", "noopener,noreferrer");
              }}
            >
              {t("header.agreement")}
            </span>
          </Button>
          <Button
            type="text"
            className="user-shell-mobile-drawer-link"
            onClick={() => {
              onMobileUserMenuOpenChange(false);
              window.open(buildLegalURL("privacy"), "_blank", "noopener,noreferrer");
            }}
          >
            {t("header.privacy")}
          </Button>
          <Button
            type="text"
            className="user-shell-mobile-drawer-link"
            onClick={() => {
              onMobileUserMenuOpenChange(false);
              onNavigateHelp();
            }}
          >
            {t("header.help")}
          </Button>
          <Button
            type="text"
            danger
            className="user-shell-mobile-drawer-link"
            onClick={() => {
              onMobileUserMenuOpenChange(false);
              void onLogout();
            }}
          >
            {t("header.logout")}
          </Button>
        </Space>
      </Drawer>
      <AccountLanguageModal
        open={languageModalOpen}
        currentLocale={accountLocale}
        title={t("header.languageModalTitle")}
        description={t("header.languageModalDesc")}
        onClose={() => onLanguageModalOpenChange(false)}
        onSelect={onSelectLocale}
      />
    </Layout>
  );
}
