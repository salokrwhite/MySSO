import { useEffect, useState } from "react";
import { Button, Card, Form, Input, Space, Typography, message } from "antd";
import { useLocation, useNavigate } from "react-router";
import { api } from "../../api/client";
import { useEmailCodeCooldown } from "../../utils/emailCodeCooldown";
import {
  buildSearchString,
  getSafeRedirect,
  pickAllowedSearchParams,
} from "../../utils/urlState";
import { useTranslation } from "react-i18next";
import { accountLocaleLabel } from "../../i18n/accountLocale";
import { fetchPublicSettings } from "../../publicSettings";
import { buildFirstPartyForgotPasswordPath, needsFirstPartyAuthorizationRefresh } from "./oidc";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { useCaptchaGate } from "../../hooks/useCaptchaGate";
import { useAccountLocaleControl } from "./hooks/useAccountLocaleControl";
import { useAuthErrorTranslator } from "./hooks/useAuthErrorTranslator";
import { useVerificationCodeSender } from "./hooks/useVerificationCodeSender";

export function ForgotPasswordPage() {
  const [messageApi, contextHolder] = message.useMessage();
  const navigate = useNavigate();
  const location = useLocation();
  const searchParams = pickAllowedSearchParams(location.search);
  const authSearch = buildSearchString(location.search);
  const { t } = useTranslation();
  const [loading, setLoading] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [siteFooterText, setSiteFooterText] = useState(
    localStorage.getItem("site_footer_text") || "",
  );
  const [form] = Form.useForm();
  const email = Form.useWatch("email", form) || "";
  const { remainingSeconds, startCooldown } = useEmailCodeCooldown(
    email,
    "reset_password",
  );
  const {
    accountLocale,
    languageModalOpen,
    setLanguageModalOpen,
    updateAccountLocale,
  } = useAccountLocaleControl();
  const translateSecurityError = useAuthErrorTranslator();
  const hasAuthorizationContext = Boolean(searchParams.get("client_id"));
  const { requestCaptcha, captchaModal } = useCaptchaGate();
  const sendVerificationCode = useVerificationCodeSender(requestCaptcha);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (!active) {
          return;
        }
        const nextSiteFooterText = settings.site_footer_text || "";
        setSiteFooterText(nextSiteFooterText);
        localStorage.setItem("site_footer_text", nextSiteFooterText);
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    let active = true;
    if (!needsFirstPartyAuthorizationRefresh(location.search)) {
      return () => {
        active = false;
      };
    }

    void buildFirstPartyForgotPasswordPath(
      location.search,
      getSafeRedirect(location.search),
    )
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
        messageApi.error(
          translateSecurityError(
            err instanceof Error ? err.message : "",
            t("auth.resetPasswordFailed"),
          ),
        );
      });

    return () => {
      active = false;
    };
  }, [
    hasAuthorizationContext,
    location.pathname,
    location.search,
    messageApi,
    t,
  ]);

  async function sendCode() {
    let values: { email: string };
    try {
      values = await form.validateFields(["email"]);
    } catch {
      return;
    }
    await sendVerificationCode({
      setSending: setSendingCode,
      captchaContext: {
        flow: "email_code",
        purpose: "reset_password",
        target: values.email,
      },
      send: (captchaPayload) =>
        api<{ cooldown_seconds?: number }>("/auth/email-code", {
          method: "POST",
          body: JSON.stringify({
            email: values.email,
            purpose: "reset_password",
            ...captchaPayload,
          }),
        }),
      onCooldown: (seconds) => {
        startCooldown(seconds, values.email);
      },
      onSuccess: () => {
        messageApi.success(t("auth.sendResetCodeSuccess"));
      },
      onError: (err) => {
        messageApi.error(
          err instanceof Error
            ? translateSecurityError(err.message)
            : t("auth.sendResetCodeFailed"),
        );
      },
    });
  }

  async function submit(values: Record<string, string>) {
    setLoading(true);
    try {
      await api("/auth/reset-password", {
        method: "POST",
        body: JSON.stringify({
          email: values.email,
          code: values.code,
          new_password: values.new_password,
        }),
      });
      messageApi.success(t("auth.resetPasswordSuccess"));
      window.setTimeout(() => navigate(`/login${authSearch}`), 800);
    } catch (err) {
      messageApi.error(
        err instanceof Error
          ? translateSecurityError(err.message)
          : t("auth.resetPasswordFailed"),
      );
    } finally {
      setLoading(false);
    }
  }
  return (
    <div className="center-page auth-entry-page auth-entry-page--glass">
      {contextHolder}
      {captchaModal}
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
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <div className="auth-entry-page__hero">
            <Typography.Title level={2} style={{ margin: 0 }}>
              {t("auth.forgotPasswordPageTitle")}
            </Typography.Title>
          </div>
          <Form form={form} layout="vertical" onFinish={submit}>
            <Form.Item
              label={t("auth.email")}
              name="email"
              rules={[
                { required: true, message: t("auth.emailRequired") },
                { type: "email", message: t("auth.emailInvalid") },
              ]}
            >
              <Input autoComplete="email" placeholder="you@example.com" />
            </Form.Item>
            <Form.Item label={t("auth.resetCode")} required>
              <Space.Compact style={{ width: "100%" }}>
                <Form.Item
                  name="code"
                  noStyle
                  rules={[
                    { required: true, message: t("auth.resetCodeRequired") },
                  ]}
                >
                  <Input autoComplete="one-time-code" placeholder={t("auth.resetCodePlaceholder")} />
                </Form.Item>
                <Button
                  onClick={() => void sendCode()}
                  loading={sendingCode}
                  disabled={remainingSeconds > 0}
                >
                  {remainingSeconds > 0
                    ? `${remainingSeconds}s`
                    : t("auth.sendResetCode")}
                </Button>
              </Space.Compact>
            </Form.Item>
            <Form.Item
              label={t("auth.newPassword")}
              name="new_password"
              rules={[
                { required: true, message: t("auth.newPasswordRequired") },
                { min: 8, message: t("auth.newPasswordMinLength") },
              ]}
            >
              <Input.Password autoComplete="new-password" />
            </Form.Item>
            <Form.Item
              label={t("auth.confirmNewPassword")}
              name="confirm_new_password"
              dependencies={["new_password"]}
              rules={[
                {
                  required: true,
                  message: t("auth.confirmNewPasswordRequired"),
                },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue("new_password") === value) {
                      return Promise.resolve();
                    }
                    return Promise.reject(
                      new Error(t("auth.newPasswordMismatch")),
                    );
                  },
                }),
              ]}
            >
              <Input.Password autoComplete="new-password" />
            </Form.Item>

            <Space style={{ width: "100%", justifyContent: "space-between" }}>
              <Button onClick={() => navigate(`/login${authSearch}`)}>
                {t("auth.backToLogin")}
              </Button>
              <Button type="primary" htmlType="submit" loading={loading}>
                {t("auth.resetPassword")}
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
        onSelect={(locale) => void updateAccountLocale(locale)}
      />
      <AuthPageFooter text={siteFooterText} />
    </div>
  );
}
