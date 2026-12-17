import { CopyOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Space, Spin, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { copyTextToClipboard } from "../utils/clipboard";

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
    const ok = await copyTextToClipboard(setup.secret);
    if (ok) {
      messageApi.success(t("security.totpSecretCopied"));
    } else {
      messageApi.error(t("common.copyFailed"));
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
            {t("security.totpScanInstruction")}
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
              {t("security.totpManualSecretLabel")}
            </Typography.Text>
            <Space wrap style={{ width: "100%", justifyContent: "space-between" }}>
              <Typography.Text style={{ wordBreak: "break-all", fontSize: 13 }}>
                {setup.secret}
              </Typography.Text>
              <Space size={6}>
                <Button
                  size="small"
                  icon={<CopyOutlined />}
                  onClick={() => void copySecret()}
                >
                  {t("common.copy")}
                </Button>
                {onRefresh ? (
                  <Button
                    size="small"
                    icon={<ReloadOutlined />}
                    onClick={onRefresh}
                  >
                    {t("security.totpRefreshQr")}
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
