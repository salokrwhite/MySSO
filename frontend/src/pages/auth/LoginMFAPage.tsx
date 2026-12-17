import { useEffect, useMemo, useState } from "react";
import { Button, Card, Form, Input, Space, Typography, message } from "antd";
import { useLocation, useNavigate } from "react-router";
import { api, getPreferredBackendOrigin } from "../../api/client";
import { useEmailCodeCooldown } from "../../utils/emailCodeCooldown";
import { accountLocaleLabel } from "../../i18n/accountLocale";
import { useTranslation } from "react-i18next";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { DefaultSiteLogoIcon } from "../../components/DefaultSiteLogoIcon";
import { fetchPublicSettings, type PublicSettings } from "../../publicSettings";
import { getStoredSiteName, persistSiteBranding, resolveSiteNameForLocale } from "../../siteBranding";
import { handleLoginFlowResult, type LoginFlowResponse } from "./authLoginFlow";
import { useAccountLocaleControl } from "./hooks/useAccountLocaleControl";
import { useAuthErrorTranslator } from "./hooks/useAuthErrorTranslator";
import { useVerificationCodeSender } from "./hooks/useVerificationCodeSender";
import { useCaptchaGate } from "../../hooks/useCaptchaGate";
import { isCaptchaCancelledError } from "../../utils/captcha";
import { clearAuthChallenge, readAndStripAuthChallenge } from "../../utils/challengeStorage";
import { resolveSafeImageURL } from "../../utils/safeRedirect";

export function LoginMFAPage() {
  const backendOrigin = getPreferredBackendOrigin();
  const [messageApi, contextHolder] = message.useMessage();
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const [form] = Form.useForm<{ otp: string }>();
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(localStorage.getItem("site_logo_data_url") || "");
  const [initialCooldownApplied, setInitialCooldownApplied] = useState(false);
  const {
    accountLocale,
    languageModalOpen,
    setLanguageModalOpen,
    updateAccountLocale,
  } = useAccountLocaleControl({
    buildNextSearch: (nextLocale) => buildMFASearch({ locale: nextLocale }),
  });
  const translateLoginError = useAuthErrorTranslator();
  const [challengeState] = useState(() =>
    readAndStripAuthChallenge<{
      challengeToken: string;
      mfaMethod: string;
      maskedTarget: string;
    }>("mfa", location.pathname, location.search, {
      challengeToken: "challenge_token",
      mfaMethod: "mfa_method",
      maskedTarget: "masked_target",
    }),
  );
  const challengeToken = challengeState.challengeToken;
  const mfaMethod = challengeState.mfaMethod as "email" | "sms" | "totp" | "";
  const isTotpMfa = mfaMethod === "totp";
  const maskedTarget = challengeState.maskedTarget;
  const cooldownTarget = useMemo(() => `${mfaMethod}:${maskedTarget}:${challengeToken}`, [challengeToken, maskedTarget, mfaMethod]);
  const { remainingSeconds, startCooldown } = useEmailCodeCooldown(cooldownTarget, "login");
  const { requestCaptcha, captchaModal } = useCaptchaGate();
  const sendVerificationCode = useVerificationCodeSender(requestCaptcha);

  function buildMFASearch(overrides?: Record<string, string | null>) {
    const nextSearch = new URLSearchParams(location.search);
    for (const [key, value] of Object.entries(overrides || {})) {
      if (value === null) {
        nextSearch.delete(key);
      } else {
        nextSearch.set(key, value);
      }
    }
    const query = nextSearch.toString();
    return query ? `?${query}` : "";
  }

  useEffect(() => {
    if (!challengeToken) {
      navigate(
        {
          pathname: "/login",
          search: buildMFASearch({
            challenge_token: null,
            mfa_method: null,
            masked_target: null
          })
        },
        { replace: true }
      );
    }
  }, [challengeToken, location.search, navigate]);

  useEffect(() => {
    setSiteName(getStoredSiteName(i18n.language));
  }, [i18n.language]);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (!active) {
          return;
        }
        const nextSiteName = resolveSiteNameForLocale(
          i18n.language,
          settings.site_name,
          settings.site_name_en,
        );
        const nextSiteLogo = settings.site_logo_data_url?.trim() || "";
        const rawCooldown =
          (
            settings as PublicSettings & {
              smtp_verification_code_cooldown_seconds?: number;
            }
          ).smtp_verification_code_cooldown_seconds ??
          settings.verification_code_cooldown_seconds;
        const cooldownSeconds = Number(rawCooldown || 0);
        persistSiteBranding(settings);
        setSiteName(nextSiteName);
        setSiteLogoDataUrl(nextSiteLogo);
        localStorage.setItem("site_logo_data_url", nextSiteLogo);
        if (!isTotpMfa && !initialCooldownApplied && challengeToken && cooldownTarget && cooldownSeconds > 0) {
          startCooldown(cooldownSeconds, cooldownTarget);
          setInitialCooldownApplied(true);
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [challengeToken, cooldownTarget, i18n.language, initialCooldownApplied, isTotpMfa, startCooldown]);

  async function submit(values: { otp: string }) {
    setLoading(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/login-mfa", {
        method: "POST",
        body: JSON.stringify({
          challenge_token: challengeToken,
          otp: values.otp
        })
      });
      clearAuthChallenge("mfa");
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      if (isCaptchaCancelledError(err)) {
        return;
      }
      messageApi.error(translateLoginError(err instanceof Error ? err.message : t("auth.loginFailed")));
    } finally {
      setLoading(false);
    }
  }

  async function resendCode() {
    await sendVerificationCode({
      setSending,
      captchaContext: {
        flow: "mfa_login",
        purpose: "mfa_login",
        target: challengeToken,
      },
      send: (captchaPayload) =>
        api<{
          cooldown_seconds?: number;
          method?: "email" | "sms";
          masked_target?: string;
        }>("/auth/login-mfa/resend", {
          method: "POST",
          body: JSON.stringify({
            challenge_token: challengeToken,
            ...captchaPayload,
          }),
        }),
      onCooldown: (seconds) => {
        startCooldown(seconds, cooldownTarget);
      },
      onSuccess: (result) => {
        messageApi.success(
          result.method === "sms"
            ? t("auth.sendPhoneOtpCodeSuccess")
            : t("auth.sendOtpCodeSuccess"),
        );
      },
      onError: (err) => {
        messageApi.error(
          translateLoginError(
            err instanceof Error ? err.message : t("auth.loginFailed"),
          ),
        );
      },
    });
  }

  const siteLogoUrl = resolveSafeImageURL(siteLogoDataUrl, backendOrigin);

  return (
    <div className="center-page login-page login-page--glass">
      {contextHolder}
      {captchaModal}
      <div className="login-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card auth-card--glass">
        <Space direction="vertical" size={20} style={{ width: "100%" }}>
          <div className="auth-brand">
            {siteLogoUrl ? (
              <img src={siteLogoUrl} alt={siteName} className="auth-brand-logo" />
            ) : (
              <DefaultSiteLogoIcon className="auth-brand-logo auth-brand-logo--default" />
            )}
            <Typography.Title level={2} style={{ margin: 0 }}>
              {siteName}
            </Typography.Title>
          </div>
          <div>
            <Typography.Title level={4} style={{ marginBottom: 8 }}>
              {t("auth.mfaVerifyTitle")}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {isTotpMfa
                ? t("auth.mfaVerifyTotpHint")
                : t(mfaMethod === "sms" ? "auth.mfaVerifyPhoneHint" : "auth.mfaVerifyEmailHint", { target: maskedTarget })}
            </Typography.Paragraph>
          </div>
          <Form form={form} layout="vertical" onFinish={(values) => void submit(values)}>
            <Form.Item
              label={
                isTotpMfa
                  ? t("security.totpCodeOrRecoveryLabel")
                  : t(mfaMethod === "sms" ? "auth.phoneOtpCode" : "auth.otpCode")
              }
              required
            >
              {isTotpMfa ? (
                <Form.Item
                  name="otp"
                  noStyle
                  rules={[
                    {
                      required: true,
                      message: t("security.totpCodeOrRecoveryPlaceholder"),
                    },
                  ]}
                >
                  <Input
                    autoComplete="one-time-code"
                    placeholder={t("security.totpCodeOrRecoveryPlaceholder")}
                  />
                </Form.Item>
              ) : (
                <Space.Compact style={{ width: "100%" }}>
                  <Form.Item name="otp" noStyle rules={[{ required: true }]}>
                    <Input autoComplete="one-time-code" />
                  </Form.Item>
                  <Button onClick={() => void resendCode()} loading={sending} disabled={remainingSeconds > 0}>
                    {remainingSeconds > 0 ? `${remainingSeconds}s` : t(mfaMethod === "sms" ? "auth.sendPhoneOtpCode" : "auth.sendOtpCode")}
                  </Button>
                </Space.Compact>
              )}
            </Form.Item>
            <Button type="primary" htmlType="submit" block loading={loading}>
              {t("auth.verifyAndLogin")}
            </Button>
          </Form>
          <Button
            type="link"
            onClick={() =>
              navigate({
                pathname: "/login",
                search: buildMFASearch({
                  challenge_token: null,
                  mfa_method: null,
                  masked_target: null
                })
              })
            }
          >
            {t("auth.backToLogin")}
          </Button>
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
    </div>
  );
}
