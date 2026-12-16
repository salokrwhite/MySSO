import { Alert, Button, Card, Form, Input, Space, Spin, Typography, message } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import { handleLoginFlowResult, type LoginFlowResponse } from "./authLoginFlow";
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
import {
  buildPasswordPolicyHints,
  extractPasswordPolicy,
  validatePasswordAgainstPolicy,
  type PasswordPolicyRules,
} from "../../utils/passwordPolicy";

type PasswordChangeChallengeInfoResponse = {
  email?: string;
  masked_email?: string;
  reason: "forced" | "expired" | string;
  password_age_days: number;
  max_age_days: number;
  policy?: {
    password_min_length?: number;
    password_max_length?: number;
    password_require_uppercase?: boolean;
    password_require_lowercase?: boolean;
    password_require_digit?: boolean;
    password_require_special?: boolean;
    password_forbid_email_substring?: boolean;
  };
};

export function ForcedPasswordChangePage() {
  const { t, i18n } = useTranslation();
  const accountLocale = normalizeAccountLocale(i18n.language);
  const navigate = useNavigate();
  const location = useLocation();
  const [messageApi, contextHolder] = message.useMessage();
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const [loadingInfo, setLoadingInfo] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [infoError, setInfoError] = useState<string | null>(null);
  const [info, setInfo] = useState<PasswordChangeChallengeInfoResponse | null>(null);
  const [form] = Form.useForm<{ new_password: string; confirm_password: string }>();

  const [challengeState] = useState(() =>
    readAndStripAuthChallenge<{
      challengeToken: string;
      reason: string;
      ageDays: string;
      maxAgeDays: string;
    }>("password_change", location.pathname, location.search, {
      challengeToken: "password_change_challenge_token",
      reason: "password_change_reason",
      ageDays: "password_age_days",
      maxAgeDays: "password_max_age_days",
    }),
  );
  const challengeToken = challengeState.challengeToken;

  useEffect(() => {
    if (!challengeToken) {
      setInfoError(t("errors.passwordChangeChallengeExpired"));
      setLoadingInfo(false);
      return;
    }
    let active = true;
    setLoadingInfo(true);
    setInfoError(null);
    void api<PasswordChangeChallengeInfoResponse>("/auth/password-change/info", {
      method: "POST",
      body: JSON.stringify({ challenge_token: challengeToken }),
    })
      .then((res) => {
        if (active) {
          setInfo(res);
        }
      })
      .catch((error) => {
        if (active) {
          const msg =
            error instanceof Error
              ? translateAuthError(error.message, t, t("errors.passwordChangeChallengeExpired"))
              : t("errors.passwordChangeChallengeExpired");
          setInfoError(msg);
        }
      })
      .finally(() => {
        if (active) {
          setLoadingInfo(false);
        }
      });
    return () => {
      active = false;
    };
  }, [challengeToken, t]);

  const policy: PasswordPolicyRules = useMemo(
    () => extractPasswordPolicy(info?.policy),
    [info?.policy],
  );
  const policyHints = useMemo(
    () => buildPasswordPolicyHints(policy, t),
    [policy, t],
  );

  const reason = info?.reason || challengeState.reason || "forced";
  const maxAgeDays = info?.max_age_days || Number(challengeState.maxAgeDays || 0);
  const ageDays = info?.password_age_days || Number(challengeState.ageDays || 0);

  async function onFinish(values: { new_password: string; confirm_password: string }) {
    if (!challengeToken) {
      messageApi.error(t("errors.passwordChangeChallengeExpired"));
      return;
    }
    setSubmitting(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/password-change/complete", {
        method: "POST",
        body: JSON.stringify({
          challenge_token: challengeToken,
          new_password: values.new_password,
        }),
      });
      clearAuthChallenge("password_change");
      messageApi.success(t("auth.forcedPasswordChangeSuccess"));
      await handleLoginFlowResult(result, {
        locationSearch: location.search,
        navigate,
      });
    } catch (error) {
      messageApi.error(
        error instanceof Error
          ? translateAuthError(error.message, t, t("auth.loginFailed"))
          : t("auth.loginFailed"),
      );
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
      <div className="login-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card auth-card--glass">
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <div style={{ textAlign: "center" }}>
            <Typography.Title level={3} style={{ marginTop: 0, marginBottom: 6 }}>
              {reason === "expired"
                ? t("auth.forcedPasswordChangeExpiredTitle")
                : t("auth.forcedPasswordChangeTitle")}
            </Typography.Title>
            <Typography.Text type="secondary">
              {reason === "expired"
                ? t("auth.forcedPasswordChangeExpiredDesc", {
                    days: maxAgeDays || ageDays,
                  })
                : t("auth.forcedPasswordChangeDesc")}
            </Typography.Text>
          </div>

          {loadingInfo ? (
            <div style={{ textAlign: "center", padding: "32px 0" }}>
              <Spin />
            </div>
          ) : infoError ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Alert type="error" showIcon message={infoError} />
              <Button
                type="primary"
                block
                onClick={() => {
                  clearAuthChallenge("password_change");
                  navigate({ pathname: "/login", search: location.search }, { replace: true });
                }}
              >
                {t("auth.backToLogin")}
              </Button>
            </Space>
          ) : (
            <>
              {(info?.email || info?.masked_email) ? (
                <Alert
                  type="info"
                  showIcon
                  message={t("auth.forcedPasswordChangeAccount", {
                    email: info.email || info.masked_email,
                  })}
                />
              ) : null}

              <Form
                form={form}
                layout="vertical"
                onFinish={(values) => void onFinish(values)}
              >
                <Form.Item
                  label={t("security.newPassword")}
                  name="new_password"
                  rules={[
                    { required: true, message: t("security.newPasswordPlaceholder") },
                    {
                      validator: (_, value) => {
                        if (!value) return Promise.resolve();
                        const err = validatePasswordAgainstPolicy(value, policy, t);
                        return err ? Promise.reject(new Error(err)) : Promise.resolve();
                      },
                    },
                  ]}
                >
                  <Input.Password
                    autoComplete="new-password"
                    placeholder={t("security.newPasswordPlaceholder")}
                    size="large"
                  />
                </Form.Item>

                <Form.Item
                  label={t("security.confirmPassword")}
                  name="confirm_password"
                  dependencies={["new_password"]}
                  rules={[
                    { required: true, message: t("security.confirmPasswordPlaceholder") },
                    ({ getFieldValue }) => ({
                      validator(_, value) {
                        if (!value || getFieldValue("new_password") === value) {
                          return Promise.resolve();
                        }
                        return Promise.reject(new Error(t("security.passwordMismatch")));
                      },
                    }),
                  ]}
                >
                  <Input.Password
                    autoComplete="new-password"
                    placeholder={t("security.confirmPasswordPlaceholder")}
                    size="large"
                  />
                </Form.Item>

                <div
                  style={{
                    background: "rgba(15, 23, 42, 0.03)",
                    borderRadius: 8,
                    padding: "10px 12px",
                    marginBottom: 16,
                  }}
                >
                  <Typography.Text type="secondary" style={{ fontSize: 12, display: "block", marginBottom: 4 }}>
                    {t("passwordPolicy.requirementsTitle")}
                  </Typography.Text>
                  <ul style={{ margin: 0, paddingLeft: 18, fontSize: 12, color: "rgba(15, 23, 42, 0.65)" }}>
                    {policyHints.map((hint) => (
                      <li key={hint}>{hint}</li>
                    ))}
                  </ul>
                </div>

                <Space direction="vertical" size={12} style={{ width: "100%" }}>
                  <Button
                    type="primary"
                    htmlType="submit"
                    block
                    size="large"
                    loading={submitting}
                  >
                    {t("auth.forcedPasswordChangeSubmit")}
                  </Button>
                  <Button
                    block
                    size="large"
                    onClick={() => {
                      clearAuthChallenge("password_change");
                      navigate({ pathname: "/login", search: location.search }, { replace: true });
                    }}
                  >
                    {t("auth.backToLogin")}
                  </Button>
                </Space>
              </Form>
            </>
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
    </div>
  );
}
