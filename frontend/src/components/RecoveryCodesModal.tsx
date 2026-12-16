import { CopyOutlined, DownloadOutlined, SafetyCertificateOutlined } from "@ant-design/icons";
import { Alert, Button, Modal, Space, Typography, message } from "antd";
import { useTranslation } from "react-i18next";

type RecoveryCodesModalProps = {
  open: boolean;
  codes: string[];
  siteName?: string;
  accountEmail?: string;
  onConfirmSaved: () => void;
};

export function RecoveryCodesModal({
  open,
  codes,
  siteName,
  accountEmail,
  onConfirmSaved,
}: RecoveryCodesModalProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();

  async function handleCopyAll() {
    try {
      await navigator.clipboard.writeText(codes.join("\n"));
      messageApi.success(
        t("security.recoveryCodesCopied"),
      );
    } catch {
      messageApi.error(
        t("common.copyFailed"),
      );
    }
  }

  function handleDownloadTxt() {
    const headerLines = [
      `${siteName || "MySSO"} - ${t("security.recoveryCodesFileTitle")}`,
      accountEmail
        ? `${t("auth.email")}: ${accountEmail}`
        : "",
      `${t("security.recoveryCodesGeneratedAt")}: ${new Date().toISOString()}`,
      "",
      t("security.recoveryCodesWarning"),
      "",
      ...codes.map((code, index) => `${index + 1}. ${code}`),
      "",
    ].filter(Boolean);

    const blob = new Blob([headerLines.join("\r\n")], {
      type: "text/plain;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `recovery-codes-${(accountEmail || "account").replace(/[^a-zA-Z0-9._-]/g, "_")}.txt`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
  }

  return (
    <Modal
      open={open}
      title={
        <Space size={8}>
          <SafetyCertificateOutlined style={{ color: "#16a34a" }} />
          <span>
            {t("security.recoveryCodesTitle")}
          </span>
        </Space>
      }
      closable={false}
      maskClosable={false}
      keyboard={false}
      footer={
        <Space style={{ width: "100%", justifyContent: "space-between", flexWrap: "wrap" }}>
          <Space wrap>
            <Button icon={<CopyOutlined />} onClick={() => void handleCopyAll()}>
              {t("security.copyRecoveryCodes")}
            </Button>
            <Button icon={<DownloadOutlined />} onClick={handleDownloadTxt}>
              {t("security.downloadRecoveryCodes")}
            </Button>
          </Space>
          <Button type="primary" onClick={onConfirmSaved}>
            {t("security.confirmRecoveryCodesSaved")}
          </Button>
        </Space>
      }
    >
      {contextHolder}
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Alert
          type="warning"
          showIcon
          message={t("security.recoveryCodesOnceNotice")}
          description={t("security.recoveryCodesWarning")}
        />
        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(2, minmax(0, 1fr))",
            gap: 10,
            padding: 14,
            borderRadius: 10,
            background: "#f8fafc",
            border: "1px solid #e2e8f0",
          }}
        >
          {codes.map((code) => (
            <Typography.Text
              key={code}
              style={{
                fontSize: 15,
                textAlign: "center",
                padding: "6px 8px",
                letterSpacing: "0.08em",
                display: "block",
              }}
            >
              {code}
            </Typography.Text>
          ))}
        </div>
      </Space>
    </Modal>
  );
}
