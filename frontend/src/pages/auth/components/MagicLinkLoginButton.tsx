import { Button, Space, Typography } from "antd";
import { useTranslation } from "react-i18next";

export type MagicLinkLoginButtonProps = {
  sending: boolean;
  remainingSeconds: number;
};

export function MagicLinkLoginButton({
  sending,
  remainingSeconds,
}: MagicLinkLoginButtonProps) {
  const { t } = useTranslation();

  return (
    <Space direction="vertical" size={12} style={{ width: "100%" }}>
      <Typography.Text type="secondary">
        {t("auth.magicLinkLoginHint")}
      </Typography.Text>
      <Button
        type="primary"
        htmlType="submit"
        block
        loading={sending}
        disabled={remainingSeconds > 0}
      >
        {remainingSeconds > 0
          ? `${t("auth.sendMagicLink")} (${remainingSeconds}s)`
          : t("auth.sendMagicLink")}
      </Button>
    </Space>
  );
}
