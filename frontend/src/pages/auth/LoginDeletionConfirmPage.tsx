import { Button, Card, Space, Typography, message } from "antd";
import { useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import { handleLoginFlowResult, type LoginFlowResponse } from "./authLoginFlow";
import { clearAuthChallenge, readAndStripAuthChallenge } from "../../utils/challengeStorage";
import { translateAuthError } from "../../utils/authErrors";
import { formatDateTime } from "../../utils/dateTime";

export function LoginDeletionConfirmPage() {
  const [messageApi, contextHolder] = message.useMessage();
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const [challengeState] = useState(() =>
    readAndStripAuthChallenge<{
      challengeToken: string;
      deletionScheduledAt: string;
    }>("deletion_confirm", location.pathname, location.search, {
      challengeToken: "deletion_challenge_token",
      deletionScheduledAt: "deletion_scheduled_at",
    }),
  );
  const challengeToken = challengeState.challengeToken;
  const deletionScheduledAt = challengeState.deletionScheduledAt;

  const scheduledTimeLabel = useMemo(
    () => formatDateTime(deletionScheduledAt, i18n.language),
    [deletionScheduledAt, i18n.language],
  );

  async function confirmLogin() {
    if (!challengeToken) {
      messageApi.error(t("auth.deletionConfirmExpired"));
      return;
    }
    setLoading(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/deletion-login/confirm", {
        method: "POST",
        body: JSON.stringify({
          challenge_token: challengeToken
        })
      });
      clearAuthChallenge("deletion_confirm");
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      messageApi.error(
        translateAuthError(
          err instanceof Error ? err.message : "",
          t,
          t("auth.deletionConfirmFailed"),
        ),
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="center-page">
      {contextHolder}
      <Card className="auth-card">
        <Space direction="vertical" size={20} style={{ width: "100%" }}>
          <div>
            <Typography.Title level={3} style={{ marginBottom: 8 }}>
              {t("auth.deletionConfirmTitle")}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("auth.deletionConfirmScheduledAt", { date: scheduledTimeLabel })}
            </Typography.Paragraph>
          </div>
          <Typography.Paragraph style={{ marginBottom: 0 }}>
            {t("auth.deletionConfirmDesc")}
          </Typography.Paragraph>
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Button type="primary" block loading={loading} onClick={() => void confirmLogin()}>
              {t("auth.deletionConfirmContinue")}
            </Button>
            <Button
              block
              onClick={() =>
                navigate({
                  pathname: "/login",
                  search: location.search
                })
              }
            >
              {t("auth.backToLogin")}
            </Button>
          </Space>
        </Space>
      </Card>
    </div>
  );
}
