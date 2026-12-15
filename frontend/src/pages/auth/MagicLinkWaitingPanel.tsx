import { CheckCircleOutlined, CloseCircleOutlined, ClockCircleOutlined, MailOutlined } from "@ant-design/icons";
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
                {t("auth.magicLinkWaitingTitle", {
                  defaultValue: "等待在邮箱中批准登录",
                })}
              </Typography.Text>
            </div>
            <div className="magic-link-verify-code">
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {t("auth.magicLinkVerifyCodeLabel", {
                  defaultValue: "本次登录核对码",
                })}
              </Typography.Text>
              <div className="magic-link-verify-code__digits">{session.verifyCode}</div>
            </div>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 13 }}>
              {t("auth.magicLinkWaitingDesc", {
                email: session.email,
                minutes: ttlMinutes,
                defaultValue:
                  "如该邮箱符合登录条件，登录确认链接已发送至 {{email}}（{{minutes}} 分钟内有效）。请使用任意浏览器或手机打开邮件，核对上方确认码后点击「批准原页面登录」，当前页面将自动完成登录。",
              })}
            </Typography.Paragraph>
          </Space>
        </div>
      ) : session.status === "rejected" ? (
        <Alert
          type="error"
          showIcon
          icon={<CloseCircleOutlined />}
          message={t("auth.magicLinkRejectedTitle", {
            defaultValue: "登录请求已被拒绝",
          })}
          description={t("auth.magicLinkRejectedDesc", {
            defaultValue: "您在邮件确认页拒绝了本次登录请求。如需登录，请重新发送魔法链接。",
          })}
        />
      ) : (
        <Alert
          type="warning"
          showIcon
          icon={<ClockCircleOutlined />}
          message={t("auth.magicLinkExpiredTitle", {
            defaultValue: "魔法链接已过期",
          })}
          description={t("auth.magicLinkExpiredDesc", {
            defaultValue: "本次魔法链接已超时失效，请重新发送新的登录确认链接。",
          })}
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
            ? `${t("auth.magicLinkResend", { defaultValue: "重新发送确认链接" })} (${remainingSeconds}s)`
            : t("auth.magicLinkResend", { defaultValue: "重新发送确认链接" })}
        </Button>
        <Button size="large" block onClick={onReset}>
          {t("auth.magicLinkChangeEmail", { defaultValue: "更换邮箱或返回" })}
        </Button>
      </Space>
    </Space>
  );
}

export function MagicLinkApprovedIcon() {
  return <CheckCircleOutlined style={{ color: "#16a34a" }} />;
}
