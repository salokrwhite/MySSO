import { useEffect, useState } from "react";
import { Button, Card, Checkbox, Form, Input, Select, Space, Typography, message } from "antd";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { api } from "../../api/client";
import { useEmailCodeCooldown } from "../../utils/emailCodeCooldown";
import { buildSearchString, getSafeRedirect, pickAllowedSearchParams, withUpdatedSearch } from "../../utils/urlState";
import { saveAuthChallenge } from "../../utils/challengeStorage";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale
} from "../../i18n/accountLocale";
import { useTranslation } from "react-i18next";
import { buildFirstPartyRegisterPath, needsFirstPartyAuthorizationRefresh } from "./oidc";
import { getAllowedCountries } from "../../utils/countries";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { useCaptchaGate } from "../../hooks/useCaptchaGate";
import { isCaptchaCancelledError, translateCaptchaError } from "../../utils/captcha";

export function RegisterPage() {
  const [messageApi, contextHolder] = message.useMessage();
  const navigate = useNavigate();
  const location = useLocation();
  const searchParams = pickAllowedSearchParams(location.search);
  const authSearch = buildSearchString(location.search);
  const { t, i18n } = useTranslation();
  const [loading, setLoading] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [registrationAllowed, setRegistrationAllowed] = useState(true);
  const [checkingSettings, setCheckingSettings] = useState(true);
  const [siteFooterText, setSiteFooterText] = useState(localStorage.getItem("site_footer_text") || "");
  const [allowedCountries, setAllowedCountries] = useState<string[] | undefined>(undefined);
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [form] = Form.useForm();
  const email = Form.useWatch("email", form) || "";
  const { remainingSeconds, startCooldown } = useEmailCodeCooldown(email, "register");
  const accountLocale = normalizeAccountLocale(i18n.language);
  const hasAuthorizationContext = Boolean(searchParams.get("client_id"));
  const countryOptions = getAllowedCountries(i18n.language, allowedCountries);
  const { requestCaptcha, captchaModal } = useCaptchaGate();

  function translateSecurityError(rawMessage: string) {
    const captchaTranslated = translateCaptchaError(rawMessage, t);
    if (captchaTranslated) {
      return captchaTranslated;
    }
    switch (rawMessage.toLowerCase()) {
      case "cooldown_active":
        return t("errors.cooldownActive");
      case "agreement and privacy policy must be accepted":
        return t("auth.legalConsentRequired");
      case "email domain is restricted by organization policy":
        return t("errors.emailDomainRestrictedByOrg", {
          defaultValue: "该企业邮箱域名受所属组织策略限制，不允许在平台注册，请联系组织管理员或使用组织登录",
        });
      default:
        return rawMessage;
    }
  }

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
    let active = true;
    if (!needsFirstPartyAuthorizationRefresh(location.search)) {
      return () => {
        active = false;
      };
    }

    void buildFirstPartyRegisterPath(location.search, getSafeRedirect(location.search))
      .then((path) => {
        if (!active) {
          return;
        }
        const currentPath = `${location.pathname}${location.search}`;
        if (path !== currentPath) {
          navigate(path, { replace: true });
        }
      })
      .catch((err) => {
        if (!active) {
          return;
        }
        messageApi.error(err instanceof Error ? err.message : t("auth.registerFailed"));
      });

    return () => {
      active = false;
    };
  }, [hasAuthorizationContext, location.pathname, location.search, messageApi, t]);

  useEffect(() => {
    let active = true;
    void api<{ data?: { allow_user_registration?: boolean; site_footer_text?: string; allowed_countries?: string[] } }>("/public/settings")
      .then((result) => {
        if (!active) {
          return;
        }
        setRegistrationAllowed(result.data?.allow_user_registration !== false);
        const nextSiteFooterText = result.data?.site_footer_text || "";
        setSiteFooterText(nextSiteFooterText);
        localStorage.setItem("site_footer_text", nextSiteFooterText);
        if (Array.isArray(result.data?.allowed_countries) && result.data.allowed_countries.length > 0) {
          setAllowedCountries(result.data.allowed_countries);
        }
      })
      .catch(() => undefined)
      .finally(() => {
        if (active) {
          setCheckingSettings(false);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  async function sendCode() {
    if (!registrationAllowed) {
      messageApi.warning(t("auth.registerDisabled"));
      return;
    }
    try {
      setSendingCode(true);
      const values = await form.validateFields(["country", "email"]);
      const captchaPayload = await requestCaptcha({
        flow: "email_code",
        purpose: "register",
        target: values.email,
      });
      const result = await api<{ cooldown_seconds?: number }>("/auth/email-code", {
        method: "POST",
        body: JSON.stringify({
          country: values.country,
          email: values.email,
          purpose: "register",
          ...captchaPayload
        })
      });
      startCooldown(Number(result.cooldown_seconds || 0), values.email);
      messageApi.success(t("auth.sendRegisterCodeSuccess"));
    } catch (err) {
      if (isCaptchaCancelledError(err)) {
        return;
      }
      messageApi.error(err instanceof Error ? translateSecurityError(err.message) : t("auth.sendRegisterCodeFailed"));
    } finally {
      setSendingCode(false);
    }
  }

  async function submit(values: Record<string, string | boolean>) {
    if (!registrationAllowed) {
      messageApi.warning(t("auth.registerDisabled"));
      return;
    }
    setLoading(true);
    try {
      const result = await api<{
        requires_phone_binding?: boolean;
        phone_binding_challenge_token?: string;
        phone_binding_reason?: string;
      }>("/auth/register", {
        method: "POST",
        body: JSON.stringify({
          country: values.country,
          email: values.email,
          code: values.code,
          password: values.password,
          agreement_accepted: values.legal_consent === true,
          privacy_accepted: values.legal_consent === true
        })
      });
      if (result.requires_phone_binding && result.phone_binding_challenge_token) {
        messageApi.success(t("auth.phoneBindingRequiredAfterRegister"));
        saveAuthChallenge("phone_binding", {
          challengeToken: result.phone_binding_challenge_token,
          reason: result.phone_binding_reason || "post_register",
        });
        navigate(`/phone-binding-required${authSearch}`, { replace: true });
        return;
      }
      messageApi.success(t("auth.registerSuccess"));
      setTimeout(
        () =>
          navigate({
            pathname: "/login",
            search: withUpdatedSearch(authSearch, { tab: "password" })
          }),
        800
      );
    } catch (err) {
      messageApi.error(err instanceof Error ? translateSecurityError(err.message) : t("auth.registerFailed"));
    } finally {
      setLoading(false);
    }
  }

  function updateAccountLocale(nextLocale: AccountLocale) {
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, nextLocale);
    void i18n.changeLanguage(nextLocale);
    navigate(
      {
        pathname: location.pathname,
        search: withUpdatedSearch(location.search, { locale: nextLocale })
      },
      { replace: true }
    );
  }

  return (
    <div className="center-page auth-entry-page auth-entry-page--glass">
      {contextHolder}
      {captchaModal}
      <div className="auth-entry-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card auth-card--glass">
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <div className="auth-entry-page__hero">
            <Typography.Title level={2} style={{ margin: 0 }}>{t("auth.registerPageTitle")}</Typography.Title>
          </div>

          {!checkingSettings && !registrationAllowed ? (
            <Typography.Text type="danger">{t("auth.registerDisabled")}</Typography.Text>
          ) : null}

          <Form form={form} layout="vertical" initialValues={{ country: "CN" }} onFinish={submit}>
            <Form.Item label={t("auth.country")} name="country" rules={[{ required: true, message: t("auth.countryRequired") }]}>
              <Select
                showSearch
                optionFilterProp="label"
                options={countryOptions}
                filterOption={(input, option) => {
                  const keyword = input.trim().toLowerCase();
                  return (
                    String(option?.label || "")
                      .toLowerCase()
                      .includes(keyword) ||
                    String(option?.value || "")
                      .toLowerCase()
                      .includes(keyword)
                  );
                }}
              />
            </Form.Item>
            <Form.Item
              label={t("auth.email")}
              name="email"
              rules={[{ required: true, message: t("auth.emailRequired") }, { type: "email", message: t("auth.emailInvalid") }]}
            >
              <Input placeholder="you@example.com" />
            </Form.Item>
            <Form.Item label={t("auth.registerCode")} required>
              <Space.Compact style={{ width: "100%" }}>
                <Form.Item
                  name="code"
                  noStyle
                  rules={[{ required: true, message: t("auth.registerCodeRequired") }]}
                >
                  <Input placeholder={t("auth.registerCodePlaceholder")} />
                </Form.Item>
                <Button onClick={() => void sendCode()} loading={sendingCode} disabled={remainingSeconds > 0 || !registrationAllowed}>
                  {remainingSeconds > 0 ? `${remainingSeconds}s` : t("auth.sendRegisterCode")}
                </Button>
              </Space.Compact>
            </Form.Item>
            <Form.Item
              label={t("auth.password")}
              name="password"
              rules={[
                { required: true, message: t("auth.newPasswordRequired") },
                { min: 8, message: t("auth.passwordMinLength") }
              ]}
            >
              <Input.Password placeholder={t("auth.newPasswordPlaceholder")} />
            </Form.Item>
            <Form.Item
              label={t("auth.confirmPassword")}
              name="confirm_password"
              dependencies={["password"]}
              rules={[
                { required: true, message: t("auth.confirmNewPasswordRequired") },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue("password") === value) {
                      return Promise.resolve();
                    }
                    return Promise.reject(new Error(t("auth.passwordMismatch")));
                  }
                })
              ]}
            >
              <Input.Password placeholder={t("auth.confirmPasswordPlaceholder")} />
            </Form.Item>
            <Form.Item
              name="legal_consent"
              valuePropName="checked"
              rules={[
                {
                  validator(_, value) {
                    if (value) {
                      return Promise.resolve();
                    }
                    return Promise.reject(new Error(t("auth.legalConsentRequired")));
                  }
                }
              ]}
            >
              <Checkbox>
                {t("auth.legalConsentPrefix")}{" "}
                <Link
                  to={`/legal/agreement?back_to=${encodeURIComponent(`${location.pathname}${location.search}`)}`}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {t("auth.accountAgreement")}
                </Link>
                {" "}
                {t("auth.legalConsentAnd")}{" "}
                <Link
                  to={`/legal/privacy?back_to=${encodeURIComponent(`${location.pathname}${location.search}`)}`}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {t("auth.accountPrivacyPolicy")}
                </Link>
              </Checkbox>
            </Form.Item>

            <Space style={{ width: "100%", justifyContent: "space-between" }}>
              <Button onClick={() => navigate(`/login${authSearch}`)}>{t("auth.backToLoginWithAccount")}</Button>
              <Button type="primary" htmlType="submit" loading={loading} disabled={!registrationAllowed}>
                {t("auth.registerNow")}
              </Button>
            </Space>
          </Form>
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
