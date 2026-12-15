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
        t("security.recoveryCodesCopied", { defaultValue: "恢复码已复制到剪贴板" }),
      );
    } catch {
      messageApi.error(
        t("common.copyFailed", { defaultValue: "复制失败，请手动选中复制" }),
      );
    }
  }

  function handleDownloadTxt() {
    const headerLines = [
      `${siteName || "MySSO"} - ${t("security.recoveryCodesFileTitle", { defaultValue: "双重认证（2FA）应急恢复码" })}`,
      accountEmail
        ? `${t("auth.email", { defaultValue: "邮箱" })}: ${accountEmail}`
        : "",
      `${t("security.recoveryCodesGeneratedAt", { defaultValue: "生成时间" })}: ${new Date().toISOString()}`,
      "",
      t("security.recoveryCodesWarning", {
        defaultValue:
          "每个恢复码仅可使用一次。当您无法访问验证器设备时，可使用恢复码替代 6 位动态口令完成登录或安全验证。请妥善离线保存。",
      }),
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
            {t("security.recoveryCodesTitle", {
              defaultValue: "请保存您的应急恢复码",
            })}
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
              {t("security.copyRecoveryCodes", { defaultValue: "复制全部" })}
            </Button>
            <Button icon={<DownloadOutlined />} onClick={handleDownloadTxt}>
              {t("security.downloadRecoveryCodes", { defaultValue: "下载 .txt 备份" })}
            </Button>
          </Space>
          <Button type="primary" onClick={onConfirmSaved}>
            {t("security.confirmRecoveryCodesSaved", {
              defaultValue: "我已妥善保存恢复码",
            })}
          </Button>
        </Space>
      }
    >
      {contextHolder}
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Alert
          type="warning"
          showIcon
          message={t("security.recoveryCodesOnceNotice", {
            defaultValue: "以下 8 个应急恢复码仅在本次明文展示一次",
          })}
          description={t("security.recoveryCodesWarning", {
            defaultValue:
              "每个恢复码仅可使用一次。当您更换手机或无法访问验证器应用时，可直接输入任一恢复码替代 6 位动态口令完成验证。",
          })}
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
              code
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
