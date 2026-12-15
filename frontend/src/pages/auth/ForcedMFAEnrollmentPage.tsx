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
import { isCaptchaCancelledError, translateCaptchaError } from "../../utils/captcha";
import { clearAuthChallenge, readAndStripAuthChallenge } from "../../utils/challengeStorage";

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
  const { t, i18n } = useTranslation();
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
    const captchaTranslated = translateCaptchaError(rawMessage, t);
    if (captchaTranslated) {
      return captchaTranslated;
    }
    switch (rawMessage) {
      case "mfa enrollment challenge expired or invalid":
        return t("errors.mfaEnrollmentChallengeExpiredOrInvalid");
      case "no available mfa method for current account":
        return t("errors.noAvailableMfaMethodForCurrentAccount");
      case "unsupported mfa method":
        return t("errors.unsupportedMfaMethod");
      case "email is not bound":
        return t("errors.emailNotBound");
      case "phone is not bound":
        return t("errors.phoneNotBound");
      case "invalid mfa enrollment verification code":
        return t("errors.invalidMfaEnrollmentVerificationCode");
      case "totp setup session expired, please generate a new QR code":
        return t("security.totpSetupExpired", {
          defaultValue: "二维码绑定会话已过期，请点击重新生成二维码。",
        });
      case "totp mfa is disabled":
        return t("security.totpDisabledError", {
          defaultValue: "系统当前已关闭新绑定 TOTP 动态口令。",
        });
      default:
        return rawMessage;
    }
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
        t("security.totpGenerateQrFirst", {
          defaultValue: "请先生成并扫描 TOTP 绑定二维码",
        }),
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

  return (
    <div className="center-page login-page login-page--glass">
      {contextHolder}
      {captchaModal}
      <div className="login-page__backdrop" aria-hidden="true" />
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
            <Form.Item
              name="method"
              label={t("security.mfaMethod")}
              rules={[{ required: true, message: t("errors.unsupportedMfaMethod") }]}
            >
              <Radio.Group>
                <Space direction="vertical" size={10}>
                  {availableMethods.includes("email") ? (
                    <Radio value="email">{t("security.mfaMethodEmail")}</Radio>
                  ) : null}
                  {availableMethods.includes("sms") ? (
                    <Radio value="sms">{t("security.mfaMethodSMS")}</Radio>
                  ) : null}
                  {availableMethods.includes("totp") ? (
                    <Radio value="totp">
                      {t("security.mfaMethodTOTP", {
                        defaultValue: "动态口令（TOTP 验证器）",
                      })}
                    </Radio>
                  ) : null}
                </Space>
              </Radio.Group>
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
                  label={t("security.totpCodeLabel", {
                    defaultValue: "验证器 6 位动态口令",
                  })}
                  style={{ marginBottom: 0 }}
                  rules={[
                    {
                      required: true,
                      message: t("security.totpCodePlaceholder", {
                        defaultValue: "请输入 6 位动态口令",
                      }),
                    },
                  ]}
                >
                  <Input
                    maxLength={6}
                    autoComplete="one-time-code"
                    placeholder={t("security.totpCodePlaceholder", {
                      defaultValue: "请输入 6 位动态口令",
                    })}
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
                    <Input />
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

            <Button type="primary" htmlType="submit" block loading={submitting}>
              {t("auth.completeForcedMfaEnrollment")}
            </Button>
          </Form>
          <Button block danger onClick={() => navigate("/login", { replace: true })}>
            {t("auth.cancelForcedMfaEnrollment")}
          </Button>
        </Space>
      </Card>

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
