import {
  ApartmentOutlined,
  DashboardOutlined,
  RightOutlined,
  UserOutlined,
} from "@ant-design/icons";
import { Avatar, Button, Card, Space, Spin, Tag, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  switchActiveIdentity,
  type IdentityOption,
  type StoredIdentityContext,
} from "../../identitySession";
import { buildSearchString, withUpdatedSearch } from "../../utils/urlState";
import {
  resolveSafeImageURL,
  sanitizeInternalPath,
} from "../../utils/safeRedirect";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { applyPreferredLocaleFromSession } from "../../i18n/accountLocalePreference";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale,
} from "../../i18n/accountLocale";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { DefaultSiteLogoIcon } from "../../components/DefaultSiteLogoIcon";
import { API_BASE } from "../../api/client";
import { fetchPublicSettings } from "../../publicSettings";
import {
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
} from "../../siteBranding";

export function SelectIdentityPage() {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const sharedSearch = buildSearchString(location.search);
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const [messageApi, contextHolder] = message.useMessage();
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [loading, setLoading] = useState(!ctx);
  const [selectingKey, setSelectingKey] = useState("");
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(
    localStorage.getItem("site_logo_data_url") || "",
  );
  const [siteFooterText, setSiteFooterText] = useState(
    localStorage.getItem("site_footer_text") || "",
  );
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const accountLocale = normalizeAccountLocale(i18n.language);

  useEffect(() => {
    setSiteName(getStoredSiteName(i18n.language));
  }, [i18n.language]);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((data) => {
        if (!active) return;
        const nextSiteName = resolveSiteNameForLocale(
          i18n.language,
          data.site_name,
          data.site_name_en,
        );
        const nextSiteLogo = data.site_logo_data_url?.trim() || "";
        const nextSiteFooterText = data.site_footer_text || "";
        persistSiteBranding(data);
        setSiteName(nextSiteName);
        setSiteLogoDataUrl(nextSiteLogo);
        setSiteFooterText(nextSiteFooterText);
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [i18n.language]);

  useEffect(() => {
    let active = true;
    void Promise.all([
      fetchAndSyncIdentityContext(),
      applyPreferredLocaleFromSession().catch(() => undefined),
    ])
      .then(([nextCtx]) => {
        if (!active) return;
        setCtx(nextCtx);
        if (nextCtx.identities.length === 1) {
          const safeEntry = sanitizeInternalPath(
            nextCtx.identities[0].entry_path,
            "/me",
          );
          navigate(`${safeEntry}${sharedSearch}`, {
            replace: true,
          });
        }
      })
      .catch(() => {
        if (active) {
          navigate("/login", { replace: true });
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [navigate, sharedSearch]);

  function updateAccountLocale(nextLocale: AccountLocale) {
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, nextLocale);
    void i18n.changeLanguage(nextLocale);
    navigate(
      {
        pathname: location.pathname,
        search: withUpdatedSearch(location.search, { locale: nextLocale }),
      },
      { replace: true },
    );
  }

  async function handleSelect(item: IdentityOption) {
    const key = `${item.type}:${item.org_id || ""}`;
    setSelectingKey(key);
    try {
      const targetOrgId =
        item.type === "org"
          ? item.org_id || ""
          : item.type === "platform_admin"
            ? "platform_admin"
            : "";
      const chosen = await switchActiveIdentity(targetOrgId);
      const safeEntry = sanitizeInternalPath(
        chosen.entry_path || item.entry_path,
        "/me",
      );
      navigate(`${safeEntry}${sharedSearch}`, {
        replace: true,
      });
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSelectingKey("");
    }
  }

  const siteLogoUrl = resolveSafeImageURL(siteLogoDataUrl, backendOrigin);

  return (
    <div className="center-page auth-entry-page auth-entry-page--glass">
      {contextHolder}
      <div className="auth-entry-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button
          type="link"
          className="auth-language-button"
          onClick={() => setLanguageModalOpen(true)}
        >
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>

      <Card className="auth-card auth-card--glass">
        <Space direction="vertical" size={20} style={{ width: "100%" }}>
          <div className="login-page__hero">
            <div className="auth-brand" style={{ marginBottom: 14 }}>
              {siteLogoUrl ? (
                <img src={siteLogoUrl} alt={siteName} className="auth-brand-logo" />
              ) : (
                <DefaultSiteLogoIcon className="auth-brand-logo auth-brand-logo--default" />
              )}
              <Typography.Title level={3} style={{ margin: 0 }}>
                {siteName}
              </Typography.Title>
            </div>
            <Typography.Title level={3} style={{ marginTop: 0, marginBottom: 6 }}>
              {t("identity.selectTitle")}
            </Typography.Title>
            <Typography.Text type="secondary">
              {t("identity.selectDesc")}
            </Typography.Text>
          </div>

          {loading ? (
            <div style={{ textAlign: "center", padding: "32px 0" }}>
              <Spin />
            </div>
          ) : (
            <div className="identity-glass-list">
              {(ctx?.identities || []).map((item) => {
                const key = `${item.type}:${item.org_id || ""}`;
                const isBusy = selectingKey === key;
                const isDimmed = Boolean(selectingKey && !isBusy);
                const label =
                  item.type === "personal"
                    ? t("identity.personalAccount")
                    : item.type === "platform_admin"
                      ? t("identity.platformAdminConsole")
                      : item.name;
                const subLabel =
                  item.type === "personal"
                    ? t("identity.personalAccountDesc")
                    : item.type === "platform_admin"
                      ? t("identity.platformAdminDesc")
                      : item.org_slug
                        ? `@${item.org_slug}`
                        : "";
                const icon =
                  item.type === "personal" ? (
                    <UserOutlined />
                  ) : item.type === "platform_admin" ? (
                    <DashboardOutlined />
                  ) : (
                    <ApartmentOutlined />
                  );

                const avatarSrc =
                  resolveSafeImageURL(item.logo_url, backendOrigin) || undefined;
                const isPersonal = item.type === "personal";

                return (
                  <div
                    key={key}
                    role="button"
                    tabIndex={0}
                    className={`identity-glass-option${isBusy ? " identity-glass-option--busy" : ""}${isDimmed ? " identity-glass-option--dimmed" : ""}`}
                    onClick={() => !selectingKey && void handleSelect(item)}
                    onKeyDown={(e) => {
                      if ((e.key === "Enter" || e.key === " ") && !selectingKey) {
                        e.preventDefault();
                        void handleSelect(item);
                      }
                    }}
                  >
                    <div
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 12,
                        minWidth: 0,
                      }}
                    >
                      <Avatar
                        size={42}
                        src={avatarSrc}
                        icon={avatarSrc ? undefined : icon}
                        style={
                          isPersonal
                            ? {
                                backgroundColor: avatarSrc ? "#f0f2f5" : "#e5e7eb",
                                color: "#9ca3af",
                                flexShrink: 0,
                              }
                            : avatarSrc
                              ? {
                                  backgroundColor: "#f0f2f5",
                                  flexShrink: 0,
                                }
                              : {
                                  backgroundColor:
                                    item.type === "platform_admin"
                                      ? "#1677ff"
                                      : "#0f766e",
                                  flexShrink: 0,
                                  boxShadow: "0 4px 12px rgba(15, 23, 42, 0.14)",
                                }
                        }
                      />
                      <div style={{ minWidth: 0 }}>
                        <div
                          style={{
                            display: "flex",
                            alignItems: "center",
                            gap: 8,
                            flexWrap: "wrap",
                          }}
                        >
                          <Typography.Text strong>{label}</Typography.Text>
                          {item.role_names?.slice(0, 2).map((rn, idx) => (
                            <Tag
                              key={`${item.roles?.[idx] || rn}-${idx}`}
                              style={{ margin: 0, borderRadius: 999 }}
                            >
                              {formatBuiltinRoleLabel(t, item.roles?.[idx], rn)}
                            </Tag>
                          ))}
                        </div>
                        {subLabel ? (
                          <Typography.Text
                            type="secondary"
                            style={{ fontSize: 12 }}
                          >
                            {subLabel}
                          </Typography.Text>
                        ) : null}
                      </div>
                    </div>
                    {isBusy ? (
                      <Spin size="small" />
                    ) : (
                      <RightOutlined className="identity-glass-option__arrow" />
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </Space>
      </Card>

      <AccountLanguageModal
        open={languageModalOpen}
        currentLocale={accountLocale}
        title={t("header.languageModalTitle")}
        description={t("header.languageModalDesc")}
        onClose={() => setLanguageModalOpen(false)}
        onSelect={(locale) => updateAccountLocale(locale)}
      />
      <AuthPageFooter text={siteFooterText} />
    </div>
  );
}
