import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  DesktopOutlined,
  GlobalOutlined,
  MailOutlined,
  SafetyCertificateOutlined,
  TeamOutlined,
} from "@ant-design/icons";
import { Alert, Button, Card, Skeleton, Space, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { useLocation, useNavigate } from "react-router-dom";
import { API_BASE, api } from "../../api/client";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { DefaultSiteLogoIcon } from "../../components/DefaultSiteLogoIcon";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale,
} from "../../i18n/accountLocale";
import { fetchPublicSettings } from "../../publicSettings";
import {
  getStoredSiteName,
  persistSiteBranding,
  resolveSiteNameForLocale,
} from "../../siteBranding";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import { buildSearchString, withUpdatedSearch } from "../../utils/urlState";

type MagicLinkInspectData = {
  status: "pending" | "approved" | "rejected" | "expired";
  email?: string;
  request_ip?: string;
  request_device?: string;
  verify_code?: string;
  org_name?: string;
  expires_at?: string;
};

export function MagicLinkVerifyPage() {
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const [messageApi, contextHolder] = message.useMessage();
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const accountLocale = normalizeAccountLocale(i18n.language);

  const [{ magicToken, preservedSearch }] = useState(() => {
    const rawSearch = window.location.search || location.search;
    const params = new URLSearchParams(rawSearch);
    const token = (params.get("magic_token") || "").trim();
    const clean = buildSearchString(rawSearch);
    // Synchronously strip magic_token BEFORE the first DOM commit so subresource requests
    // (such as site logo images) never carry magic_token in a Referer header.
    if (params.has("magic_token")) {
      window.history.replaceState(
        null,
        "",
        `${window.location.pathname}${clean}`,
      );
    }
    return { magicToken: token, preservedSearch: clean };
  });

  const [inspecting, setInspecting] = useState(Boolean(magicToken));
  const [inspectData, setInspectData] = useState<MagicLinkInspectData | null>(null);
  const [submittingAction, setSubmittingAction] = useState<"approve" | "reject" | null>(null);
  const [errorMessage, setErrorMessage] = useState("");
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(
    localStorage.getItem("site_logo_data_url") || "",
  );
  const [siteFooterText, setSiteFooterText] = useState(
    localStorage.getItem("site_footer_text") || "",
  );

  useEffect(() => {
    const locale = new URLSearchParams(location.search).get("locale");
    if (locale) {
      const normalizedLocale = normalizeAccountLocale(locale);
      localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, normalizedLocale);
      if (normalizedLocale !== accountLocale) {
        void i18n.changeLanguage(normalizedLocale);
      }
    }
  }, [accountLocale, i18n, location.search]);

  useEffect(() => {
    setSiteName(getStoredSiteName(i18n.language));
  }, [i18n.language]);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((data) => {
        if (!active) {
          return;
        }
        persistSiteBranding(data);
        const nextSiteName = resolveSiteNameForLocale(
          i18n.language,
          data.site_name,
          data.site_name_en,
        );
        const nextLogo = data.site_logo_data_url?.trim() || "";
        const nextFooter = data.site_footer_text || "";
        setSiteName(nextSiteName);
        setSiteLogoDataUrl(nextLogo);
        setSiteFooterText(nextFooter);
        localStorage.setItem("site_logo_data_url", nextLogo);
        localStorage.setItem("site_footer_text", nextFooter);
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [i18n.language]);

  function translateActionError(rawMessage: string) {
    const normalized = rawMessage.trim();
    const lower = normalized.toLowerCase();
    if (normalized === "该账户已冻结") {
      return t("errors.accountFrozen");
    }
    if (normalized.startsWith("该账户已冻结，理由 ")) {
      return t("errors.accountFrozenWithReason", {
        reason: normalized.slice("该账户已冻结，理由 ".length).trim(),
      });
    }
    switch (lower) {
      case "magic link is invalid or expired":
        return t("auth.magicLinkInvalidOrExpired", {
          defaultValue: "魔法链接无效或已过期，请返回原登录页重新获取。",
        });
      case "magic link login is disabled":
      case "magic link login is disabled by organization policy":
        return t("auth.magicLinkDisabledError", {
          defaultValue: "当前魔法链接登录已关闭，请使用其他方式登录。",
        });
      case "managed account must sign in via organization login":
        return t("errors.managedAccountMustUseOrgLogin", {
          defaultValue: "该账号为企业托管账号，请通过组织登录入口发起登录。",
        });
      case "organization is disabled":
        return t("errors.orgDisabled", {
          defaultValue: "该组织已被禁用，请联系管理员。",
        });
      case "account is not a member of this organization":
        return t("errors.notOrgMember", {
          defaultValue: "该账号不属于此组织，或成员身份已被移除。",
        });
      default:
        return normalized || t("auth.loginFailed");
    }
  }

  useEffect(() => {
    if (!magicToken) {
      setInspecting(false);
      return;
    }
    let active = true;
    setInspecting(true);
    setErrorMessage("");
    void api<{ data: MagicLinkInspectData }>("/auth/magic-link/inspect", {
      method: "POST",
      body: JSON.stringify({ token: magicToken }),
    })
      .then((res) => {
        if (!active) {
          return;
        }
        setInspectData(res.data);
      })
      .catch((err) => {
        if (!active) {
          return;
        }
        setErrorMessage(
          translateActionError(
            err instanceof Error ? err.message : t("auth.magicLinkInvalidOrExpired"),
          ),
        );
      })
      .finally(() => {
        if (active) {
          setInspecting(false);
        }
      });
    return () => {
      active = false;
    };
  }, [magicToken]);

  async function handleApprove() {
    if (!magicToken) {
      return;
    }
    setSubmittingAction("approve");
    setErrorMessage("");
    try {
      await api<{ approved: boolean }>("/auth/magic-link/approve", {
        method: "POST",
        body: JSON.stringify({ token: magicToken }),
      });
      setInspectData((prev) =>
        prev ? { ...prev, status: "approved" } : { status: "approved" },
      );
      messageApi.success(
        t("auth.magicLinkApprovedToast", {
          defaultValue: "已批准登录，原页面将自动完成登录。",
        }),
      );
    } catch (err) {
      const msg = translateActionError(
        err instanceof Error ? err.message : t("auth.loginFailed"),
      );
      setErrorMessage(msg);
      messageApi.error(msg);
    } finally {
      setSubmittingAction(null);
    }
  }

  async function handleReject() {
    if (!magicToken) {
      return;
    }
    setSubmittingAction("reject");
    setErrorMessage("");
    try {
      await api<{ rejected: boolean }>("/auth/magic-link/reject", {
        method: "POST",
        body: JSON.stringify({ token: magicToken }),
      });
      setInspectData((prev) =>
        prev ? { ...prev, status: "rejected" } : { status: "rejected" },
      );
      messageApi.info(
        t("auth.magicLinkRejectedToast", {
          defaultValue: "已拒绝本次登录请求。",
        }),
      );
    } catch (err) {
      const msg = translateActionError(
        err instanceof Error ? err.message : t("auth.loginFailed"),
      );
      setErrorMessage(msg);
      messageApi.error(msg);
    } finally {
      setSubmittingAction(null);
    }
  }

  function updateAccountLocale(nextLocale: AccountLocale) {
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, nextLocale);
    void i18n.changeLanguage(nextLocale);
    navigate(
      {
        pathname: location.pathname,
        search: withUpdatedSearch(preservedSearch, { locale: nextLocale }),
      },
      { replace: true },
    );
  }

  const siteLogoUrl = resolveSafeImageURL(siteLogoDataUrl, backendOrigin);
  const currentStatus = inspectData?.status;

  return (
    <div className="center-page login-page login-page--glass">
      {contextHolder}
      <div className="login-page__backdrop" aria-hidden="true" />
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
          <div className="auth-brand">
            {siteLogoUrl ? (
              <img
                src={siteLogoUrl}
                alt={siteName}
                referrerPolicy="no-referrer"
                className="auth-brand-logo"
              />
            ) : (
              <DefaultSiteLogoIcon className="auth-brand-logo auth-brand-logo--default" />
            )}
            <Typography.Title level={2} style={{ margin: 0 }}>
              {siteName}
            </Typography.Title>
          </div>

          <div>
            <Typography.Title level={4} style={{ marginBottom: 8 }}>
              <Space size={8}>
                <SafetyCertificateOutlined style={{ color: "#1677ff" }} />
                <span>
                  {t("auth.magicLinkConfirmTitle", {
                    defaultValue: "批准魔法链接登录",
                  })}
                </span>
              </Space>
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("auth.magicLinkConfirmDesc", {
                defaultValue:
                  "请核对下方发起设备信息与 7 位核对码。确认是本人操作后点击批准，原浏览器页面将自动完成登录。",
              })}
            </Typography.Paragraph>
          </div>

          {inspecting ? (
            <Skeleton active paragraph={{ rows: 4 }} />
          ) : !magicToken || errorMessage || currentStatus === "expired" ? (
            <Alert
              type="error"
              showIcon
              message={
                errorMessage ||
                t("auth.magicLinkInvalidOrExpired", {
                  defaultValue: "魔法链接无效或已过期，请返回原登录页重新获取。",
                })
              }
            />
          ) : currentStatus === "approved" ? (
            <Alert
              type="success"
              showIcon
              icon={<CheckCircleOutlined />}
              message={t("auth.magicLinkApprovedDoneTitle", {
                defaultValue: "已批准原页面登录",
              })}
              description={t("auth.magicLinkApprovedDoneDesc", {
                defaultValue:
                  "原浏览器页面将自动完成登录，您现在可以直接关闭此标签页。",
              })}
            />
          ) : currentStatus === "rejected" ? (
            <Alert
              type="warning"
              showIcon
              icon={<CloseCircleOutlined />}
              message={t("auth.magicLinkRejectedDoneTitle", {
                defaultValue: "已拒绝本次登录请求",
              })}
              description={t("auth.magicLinkRejectedDoneDesc", {
                defaultValue:
                  "该登录请求已作废。如果这不是您的操作，建议检查账号安全。",
              })}
            />
          ) : inspectData ? (
            <>
              <div className="magic-link-inspect-card">
                {inspectData.verify_code ? (
                  <div className="magic-link-verify-code" style={{ marginBottom: 14 }}>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {t("auth.magicLinkVerifyCodeLabel", {
                        defaultValue: "请与原登录页核对确认码",
                      })}
                    </Typography.Text>
                    <div className="magic-link-verify-code__digits">
                      {inspectData.verify_code}
                    </div>
                  </div>
                ) : null}
                <Space direction="vertical" size={8} style={{ width: "100%" }}>
                  {inspectData.email ? (
                    <div className="magic-link-inspect-row">
                      <Typography.Text type="secondary" style={{ flexShrink: 0 }}>
                        <MailOutlined style={{ marginRight: 6 }} />
                        {t("auth.email")}
                      </Typography.Text>
                      <Typography.Text strong style={{ wordBreak: "break-all", textAlign: "right" }}>
                        {inspectData.email}
                      </Typography.Text>
                    </div>
                  ) : null}
                  {inspectData.org_name ? (
                    <div className="magic-link-inspect-row">
                      <Typography.Text type="secondary" style={{ flexShrink: 0 }}>
                        <TeamOutlined style={{ marginRight: 6 }} />
                        {t("auth.magicLinkInspectOrg", { defaultValue: "登录组织" })}
                      </Typography.Text>
                      <Typography.Text strong style={{ textAlign: "right" }}>
                        {inspectData.org_name}
                      </Typography.Text>
                    </div>
                  ) : null}
                  {inspectData.request_ip ? (
                    <div className="magic-link-inspect-row">
                      <Typography.Text type="secondary" style={{ flexShrink: 0 }}>
                        <GlobalOutlined style={{ marginRight: 6 }} />
                        {t("auth.magicLinkInspectIP", { defaultValue: "发起 IP" })}
                      </Typography.Text>
                      <Typography.Text style={{ wordBreak: "break-all", textAlign: "right" }}>
                        {inspectData.request_ip}
                      </Typography.Text>
                    </div>
                  ) : null}
                  {inspectData.request_device ? (
                    <div className="magic-link-inspect-row">
                      <Typography.Text type="secondary" style={{ flexShrink: 0 }}>
                        <DesktopOutlined style={{ marginRight: 6 }} />
                        {t("auth.magicLinkInspectDevice", { defaultValue: "发起设备" })}
                      </Typography.Text>
                      <Typography.Text style={{ textAlign: "right" }}>
                        {inspectData.request_device}
                      </Typography.Text>
                    </div>
                  ) : null}
                </Space>
              </div>

              <Space direction="vertical" size={10} style={{ width: "100%" }}>
                <Button
                  type="primary"
                  size="large"
                  block
                  loading={submittingAction === "approve"}
                  disabled={submittingAction !== null}
                  onClick={() => void handleApprove()}
                >
                  {t("auth.magicLinkConfirmAction", {
                    defaultValue: "批准原页面登录",
                  })}
                </Button>
                <Button
                  danger
                  size="large"
                  block
                  loading={submittingAction === "reject"}
                  disabled={submittingAction !== null}
                  onClick={() => void handleReject()}
                >
                  {t("auth.magicLinkRejectAction", {
                    defaultValue: "拒绝本次登录",
                  })}
                </Button>
              </Space>
            </>
          ) : null}

          {!inspecting && currentStatus !== "pending" ? (
            <Button
              size="large"
              block
              onClick={() =>
                navigate(
                  {
                    pathname: "/login",
                    search: preservedSearch,
                  },
                  { replace: true },
                )
              }
            >
              {t("auth.backToLogin")}
            </Button>
          ) : null}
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
