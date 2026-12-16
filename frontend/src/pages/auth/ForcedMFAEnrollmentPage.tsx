import { Button, Card, Form, Input, Radio, Space, Typography, message } from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { ApiError, api } from "../../api/client";
import { RecoveryCodesModal } from "../../components/RecoveryCodesModal";
import { TOTPSetupPanel, type TOTPSetupData } from "../../components/TOTPSetupPanel";
import { getStoredSiteName } from "../../siteBranding";
import { handleLoginFlowResult, type LoginFlowResponse } from "./authLoginFlow";
import { useCaptchaGate } from "../../hooks/useCaptchaGate";
import { isCaptchaCancelledError } from "../../utils/captcha";
import { translateAuthError } from "../../utils/authErrors";
import { clearAuthChallenge, readAndStripAuthChallenge } from "../../utils/challengeStorage";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale,
} from "../../i18n/accountLocale";
import { withUpdatedSearch } from "../../utils/urlState";

type EnrollmentMFAMethod = "email" | "sms" | "totp";

export function ForcedMFAEnrollmentPage() {
  const [messageApi, contextHolder] = message.useMessage();
  const [sending, setSending] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [remainingSeconds, setRemainingSeconds] = useState(0);
  const [totpSetup, setTotpSetup] = useState<TOTPSetupData | null>(null);
  const [loadingTotpSetup, setLoadingTotpSetup] = useState(false);
  const [pendingRecoveryCodes, setPendingRecoveryCodes] = useState<string[]>([]);
  const [pendingLoginResult, setPendingLoginResult] = useState<LoginFlowResponse | null>(null);
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const { t, i18n } = useTranslation();
  const accountLocale = normalizeAccountLocale(i18n.language);
  const navigate = useNavigate();
  const location = useLocation();
  const [challengeState] = useState(() =>
    readAndStripAuthChallenge<{
      challengeToken: string;
      availableMethods: string;
    }>("mfa_enrollment", location.pathname, location.search, {
      challengeToken: "mfa_enrollment_challenge_token",
      availableMethods: "available_mfa_methods",
    }),
  );
  const challengeToken = challengeState.challengeToken;
  const availableMethods = useMemo<EnrollmentMFAMethod[]>(() => {
    const raw = (challengeState.availableMethods || "")
      .split(",")
      .map((item) => item.trim().toLowerCase())
      .filter((item): item is EnrollmentMFAMethod =>
        item === "email" || item === "sms" || item === "totp",
      );
    return raw.length > 0 ? raw : ["email"];
  }, [challengeState.availableMethods]);
  const [form] = Form.useForm<{ method: EnrollmentMFAMethod; otp: string }>();
  const { requestCaptcha, captchaModal } = useCaptchaGate();
  const selectedMethod = Form.useWatch("method", form) || availableMethods[0] || "email";

  function translateError(rawMessage: string) {
    return translateAuthError(rawMessage, t, rawMessage);
  }

  const prepareTOTPSetup = useCallback(async () => {
    if (!challengeToken) {
      messageApi.error(t("auth.forcedMfaEnrollmentExpired"));
      return;
    }
    setLoadingTotpSetup(true);
    try {
      const res = await api<{ data: TOTPSetupData }>(
        "/auth/login-mfa-enrollment/totp/setup",
        {
          method: "POST",
          body: JSON.stringify({ challenge_token: challengeToken }),
        },
      );
      setTotpSetup(res.data);
    } catch (error) {
      messageApi.error(
        error instanceof Error ? translateError(error.message) : t("auth.loginFailed"),
      );
    } finally {
      setLoadingTotpSetup(false);
    }
  }, [challengeToken, messageApi, t]);

  useEffect(() => {
    if (remainingSeconds <= 0) {
      return undefined;
    }
    const timer = window.setInterval(() => {
      setRemainingSeconds((current) => (current > 0 ? current - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [remainingSeconds]);

  useEffect(() => {
    setRemainingSeconds(0);
    form.setFieldValue("otp", "");
    if (selectedMethod === "totp" && !totpSetup && challengeToken) {
      void prepareTOTPSetup();
    }
  }, [challengeToken, form, prepareTOTPSetup, selectedMethod, totpSetup]);

  async function sendCode() {
    if (!challengeToken) {
      messageApi.error(t("auth.forcedMfaEnrollmentExpired"));
      return;
    }
    if (selectedMethod === "totp") {
      return;
    }
    setSending(true);
    try {
      const captchaPayload = await requestCaptcha({
        flow: "login_mfa_enrollment",
        purpose: "login_mfa_enrollment",
        target: `${challengeToken}:${selectedMethod}`,
      });
      const result = await api<{ cooldown_seconds?: number }>(
        "/auth/login-mfa-enrollment/code",
        {
          method: "POST",
          body: JSON.stringify({
            challenge_token: challengeToken,
            method: selectedMethod,
            ...captchaPayload,
          }),
        },
      );
      setRemainingSeconds(Number(result.cooldown_seconds || 0));
      messageApi.success(
        t(selectedMethod === "sms" ? "auth.sendPhoneOtpCodeSuccess" : "auth.sendOtpCodeSuccess"),
      );
    } catch (error) {
      if (error instanceof ApiError) {
        const retryAfterSeconds = Number(error.payload.retry_after_seconds || 0);
        if (retryAfterSeconds > 0) {
          setRemainingSeconds(retryAfterSeconds);
          return;
        }
      }
      if (isCaptchaCancelledError(error)) {
        return;
      }
      messageApi.error(error instanceof Error ? translateError(error.message) : t("auth.loginFailed"));
    } finally {
      setSending(false);
    }
  }

  async function submit(values: { method: EnrollmentMFAMethod; otp: string }) {
    if (!challengeToken) {
      messageApi.error(t("auth.forcedMfaEnrollmentExpired"));
      return;
    }
    if (values.method === "totp" && !totpSetup?.setup_token) {
      messageApi.error(
        t("security.totpGenerateQrFirst"),
      );
      return;
    }
    setSubmitting(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/login-mfa-enrollment/complete", {
        method: "POST",
        body: JSON.stringify({
          challenge_token: challengeToken,
          method: values.method,
          otp: values.otp.trim(),
          ...(values.method === "totp" && totpSetup
            ? { totp_setup_token: totpSetup.setup_token }
            : {}),
        }),
      });
      clearAuthChallenge("mfa_enrollment");
      if (result.recovery_codes && result.recovery_codes.length > 0) {
        setPendingRecoveryCodes(result.recovery_codes);
        setPendingLoginResult(result);
        return;
      }
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (error) {
      if (isCaptchaCancelledError(error)) {
        return;
      }
      messageApi.error(error instanceof Error ? translateError(error.message) : t("auth.loginFailed"));
    } finally {
      setSubmitting(false);
    }
  }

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
          <div>
            <Typography.Title level={3} style={{ marginBottom: 8 }}>
              {t("auth.forcedMfaEnrollmentTitle")}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("auth.forcedMfaEnrollmentDesc")}
            </Typography.Paragraph>
          </div>
          <Form
            form={form}
            layout="vertical"
            initialValues={{ method: availableMethods[0] || "email" }}
            onFinish={(values) => void submit(values)}
          >
            <Form.Item>
              <div
                id="forced-mfa-method-label"
                style={{ marginBottom: 8, lineHeight: 1.5 }}
              >
                <span style={{ color: "#ff4d4f", marginInlineEnd: 4 }}>*</span>
                {t("security.mfaMethod")}
              </div>
              <Form.Item
                name="method"
                noStyle
                rules={[{ required: true, message: t("errors.unsupportedMfaMethod") }]}
              >
                <Radio.Group aria-labelledby="forced-mfa-method-label">
                  <Space direction="vertical" size={10}>
                    {availableMethods.includes("email") ? (
                      <Radio value="email">{t("security.mfaMethodEmail")}</Radio>
                    ) : null}
                    {availableMethods.includes("sms") ? (
                      <Radio value="sms">{t("security.mfaMethodSMS")}</Radio>
                    ) : null}
                    {availableMethods.includes("totp") ? (
                      <Radio value="totp">
                        {t("security.mfaMethodTOTP")}
                      </Radio>
                    ) : null}
                  </Space>
                </Radio.Group>
              </Form.Item>
            </Form.Item>

            {selectedMethod === "totp" ? (
              <Space direction="vertical" size={14} style={{ width: "100%", marginBottom: 18 }}>
                <TOTPSetupPanel
                  setup={totpSetup}
                  loading={loadingTotpSetup}
                  onRefresh={() => void prepareTOTPSetup()}
                />
                <Form.Item
                  name="otp"
                  label={t("security.totpCodeLabel")}
                  style={{ marginBottom: 0 }}
                  rules={[
                    {
                      required: true,
                      message: t("security.totpCodePlaceholder"),
                    },
                  ]}
                >
                  <Input
                    maxLength={6}
                    autoComplete="one-time-code"
                    placeholder={t("security.totpCodePlaceholder")}
                  />
                </Form.Item>
              </Space>
            ) : (
              <Form.Item label={t(selectedMethod === "sms" ? "auth.phoneOtpCode" : "auth.otpCode")} required>
                <Space.Compact style={{ width: "100%" }}>
                  <Form.Item
                    name="otp"
                    noStyle
                    rules={[{ required: true, message: t("auth.otpCodeRequired") }]}
                  >
                    <Input autoComplete="one-time-code" />
                  </Form.Item>
                  <Button
                    onClick={() => void sendCode()}
                    loading={sending}
                    disabled={remainingSeconds > 0}
                  >
                    {remainingSeconds > 0
                      ? `${remainingSeconds}s`
                      : t(selectedMethod === "sms" ? "auth.sendPhoneOtpCode" : "auth.sendOtpCode")}
                  </Button>
                </Space.Compact>
              </Form.Item>
            )}

            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Button type="primary" htmlType="submit" block loading={submitting}>
                {t("auth.completeForcedMfaEnrollment")}
              </Button>
              <Button block danger onClick={() => navigate("/login", { replace: true })}>
                {t("auth.cancelForcedMfaEnrollment")}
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

      <RecoveryCodesModal
        open={pendingRecoveryCodes.length > 0}
        codes={pendingRecoveryCodes}
        siteName={getStoredSiteName(i18n.language)}
        accountEmail={totpSetup?.account_name || pendingLoginResult?.user?.email}
        onConfirmSaved={() => {
          const nextResult = pendingLoginResult;
          setPendingRecoveryCodes([]);
          setPendingLoginResult(null);
          if (nextResult) {
            void handleLoginFlowResult(nextResult, {
              locationSearch: location.search,
              navigate,
            });
          }
        }}
      />
    </div>
  );
}
