import { Modal, Space, Typography } from "antd";
import type { AccountLocale } from "../i18n/accountLocale";
import { resolveTwoLocaleWorkspaceLanguage } from "../i18n/workspaceLocale";

export type TwoLocaleModalProps = {
  open: boolean;
  currentLocale: AccountLocale | string;
  title: string;
  description: string;
  zhLabel?: string;
  enLabel?: string;
  onClose: () => void;
  onSelect: (locale: AccountLocale) => void;
};

export function TwoLocaleModal({
  open,
  currentLocale,
  title,
  description,
  zhLabel = "简体中文",
  enLabel = "English",
  onClose,
  onSelect,
}: TwoLocaleModalProps) {
  const effectiveCurrent = resolveTwoLocaleWorkspaceLanguage(currentLocale);
  const options: Array<{ value: AccountLocale; label: string }> = [
    { value: "zh-CN", label: zhLabel },
    { value: "en-US", label: enLabel },
  ];

  return (
    <Modal
      title={title}
      open={open}
      footer={null}
      onCancel={onClose}
      width={520}
      centered
    >
      <Space direction="vertical" size={20} style={{ width: "100%" }}>
        <Typography.Text type="secondary">{description}</Typography.Text>
        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(2, minmax(0, 1fr))",
            gap: 12,
          }}
        >
          {options.map((locale) => {
            const active = locale.value === effectiveCurrent;

            return (
              <button
                key={locale.value}
                type="button"
                onClick={() => {
                  onSelect(locale.value);
                  onClose();
                }}
                style={{
                  border: active
                    ? "1px solid #1677ff"
                    : "1px solid rgba(18, 38, 58, 0.08)",
                  background: active ? "rgba(22, 119, 255, 0.08)" : "#fff",
                  color: active ? "#1677ff" : "#12263a",
                  borderRadius: 14,
                  padding: "16px 18px",
                  fontSize: 16,
                  fontWeight: active ? 700 : 500,
                  textAlign: "left",
                  cursor: "pointer",
                }}
              >
                {locale.label}
              </button>
            );
          })}
        </div>
      </Space>
    </Modal>
  );
}
