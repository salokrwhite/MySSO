import { CloseCircleOutlined, ClockCircleOutlined, MailOutlined } from "@ant-design/icons";
import { Alert, Button, Space, Spin, Typography } from "antd";
import { useTranslation } from "react-i18next";

export type MagicLinkWaitingStatus = "pending" | "rejected" | "expired";

export type MagicLinkPendingSession = {
  email: string;
  pollToken: string;
  verifyCode: string;
  expiresAt: string;
  status: MagicLinkWaitingStatus;
  orgMode?: "slug" | "email_domain";
  orgSlug?: string;
};

type MagicLinkWaitingPanelProps = {
  session: MagicLinkPendingSession;
  ttlMinutes: number;
  sending: boolean;
  remainingSeconds: number;
  onResend: () => void;
  onReset: () => void;
};

export function MagicLinkWaitingPanel({
  session,
  ttlMinutes,
  sending,
  remainingSeconds,
  onResend,
  onReset,
}: MagicLinkWaitingPanelProps) {
  const { t } = useTranslation();

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      {session.status === "pending" ? (
        <div className="magic-link-waiting-box">
          <Space direction="vertical" size={12} style={{ width: "100%", textAlign: "center" }}>
            <div className="magic-link-waiting-box__header">
              <Spin size="small" />
              <Typography.Text strong>
                {t("auth.magicLinkWaitingTitle")}
              </Typography.Text>
            </div>
            <div className="magic-link-verify-code">
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {t("auth.magicLinkVerifyCodeLabel")}
              </Typography.Text>
              <div className="magic-link-verify-code__digits">{session.verifyCode}</div>
            </div>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 13 }}>
              {t("auth.magicLinkWaitingDesc", {
                email: session.email,
                minutes: ttlMinutes,
              })}
            </Typography.Paragraph>
          </Space>
        </div>
      ) : session.status === "rejected" ? (
        <Alert
          type="error"
          showIcon
          icon={<CloseCircleOutlined />}
          message={t("auth.magicLinkRejectedTitle")}
          description={t("auth.magicLinkRejectedDesc")}
        />
      ) : (
        <Alert
          type="warning"
          showIcon
          icon={<ClockCircleOutlined />}
          message={t("auth.magicLinkExpiredTitle")}
          description={t("auth.magicLinkExpiredDesc")}
        />
      )}

      <Space direction="vertical" size={10} style={{ width: "100%" }}>
        <Button
          type="primary"
          size="large"
          block
          icon={<MailOutlined />}
          loading={sending}
          disabled={remainingSeconds > 0}
          onClick={onResend}
        >
          {remainingSeconds > 0
            ? `${t("auth.magicLinkResend")} (${remainingSeconds}s)`
            : t("auth.magicLinkResend")}
        </Button>
        <Button size="large" block onClick={onReset}>
          {t("auth.magicLinkChangeEmail")}
        </Button>
      </Space>
    </Space>
  );
}
