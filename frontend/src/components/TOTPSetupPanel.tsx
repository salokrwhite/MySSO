import { CopyOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Space, Spin, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

export type TOTPSetupData = {
  setup_token: string;
  secret: string;
  otpauth_url: string;
  issuer?: string;
  account_name?: string;
};

type TOTPSetupPanelProps = {
  setup: TOTPSetupData | null;
  loading?: boolean;
  onRefresh?: () => void;
};

export function TOTPSetupPanel({ setup, loading = false, onRefresh }: TOTPSetupPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [qrDataUrl, setQrDataUrl] = useState("");

  useEffect(() => {
    let active = true;
    if (!setup?.otpauth_url) {
      setQrDataUrl("");
      return () => {
        active = false;
      };
    }
    void import("qrcode")
      .then(({ default: QRCode }) =>
        QRCode.toDataURL(setup.otpauth_url, {
          margin: 1,
          width: 188,
          errorCorrectionLevel: "M",
        }),
      )
      .then((dataUrl) => {
        if (active) {
          setQrDataUrl(dataUrl);
        }
      })
      .catch(() => {
        if (active) {
          setQrDataUrl("");
        }
      });
    return () => {
      active = false;
    };
  }, [setup?.otpauth_url]);

  async function copySecret() {
    if (!setup?.secret) {
      return;
    }
    try {
      await navigator.clipboard.writeText(setup.secret);
      messageApi.success(
        t("security.totpSecretCopied", { defaultValue: "密钥已复制" }),
      );
    } catch {
      messageApi.error(
        t("common.copyFailed", { defaultValue: "复制失败，请手动选中复制" }),
      );
    }
  }

  return (
    <div
      style={{
        padding: 16,
        borderRadius: 10,
        background: "#f8fafc",
        border: "1px solid #e2e8f0",
      }}
    >
      {contextHolder}
      {loading ? (
        <div style={{ textAlign: "center", padding: "24px 0" }}>
          <Spin />
        </div>
      ) : setup ? (
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Typography.Text type="secondary">
            {t("security.totpScanInstruction", {
              defaultValue:
                "请使用 Google Authenticator、Microsoft Authenticator 或 1Password 等验证器应用扫描下方二维码，或手动输入密钥：",
            })}
          </Typography.Text>
          <div style={{ display: "flex", justifyContent: "center" }}>
            {qrDataUrl ? (
              <div
                style={{
                  padding: 10,
                  background: "#ffffff",
                  borderRadius: 10,
                  border: "1px solid #e2e8f0",
                  lineHeight: 0,
                }}
              >
                <img
                  src={qrDataUrl}
                  alt="TOTP QR Code"
                  width={188}
                  height={188}
                />
              </div>
            ) : (
              <Spin />
            )}
          </div>
          <div>
            <Typography.Text
              type="secondary"
              style={{ display: "block", fontSize: 12, marginBottom: 4 }}
            >
              {t("security.totpManualSecretLabel", {
                defaultValue: "手动绑定密钥（Base32）",
              })}
            </Typography.Text>
            <Space wrap style={{ width: "100%", justifyContent: "space-between" }}>
              <Typography.Text
                code
                style={{ wordBreak: "break-all", fontSize: 13 }}
              >
                {setup.secret}
              </Typography.Text>
              <Space size={6}>
                <Button
                  size="small"
                  icon={<CopyOutlined />}
                  onClick={() => void copySecret()}
                >
                  {t("common.copy", { defaultValue: "复制" })}
                </Button>
                {onRefresh ? (
                  <Button
                    size="small"
                    icon={<ReloadOutlined />}
                    onClick={onRefresh}
                  >
                    {t("security.totpRefreshQr", { defaultValue: "重新生成" })}
                  </Button>
                ) : null}
              </Space>
            </Space>
          </div>
        </Space>
      ) : null}
    </div>
  );
}
