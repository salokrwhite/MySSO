import { Alert, Form, Input, Modal, Space } from "antd";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";

type RegenerateValues = {
  current_password: string;
  current_mfa_code: string;
};

type RegenerateRecoveryCodesModalProps = {
  open: boolean;
  saving: boolean;
  onSubmit: (values: RegenerateValues) => void;
  onCancel: () => void;
};

export function RegenerateRecoveryCodesModal({
  open,
  saving,
  onSubmit,
  onCancel,
}: RegenerateRecoveryCodesModalProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<RegenerateValues>();

  useEffect(() => {
    if (!open) {
      form.resetFields();
    }
  }, [form, open]);

  return (
    <Modal
      open={open}
      title={t("security.regenerateRecoveryCodesTitle", {
        defaultValue: "重新生成应急恢复码",
      })}
      okText={
        saving
          ? t("common.saving")
          : t("security.regenerateRecoveryCodesConfirm", {
              defaultValue: "重新生成",
            })
      }
      cancelText={t("common.cancel")}
      confirmLoading={saving}
      onOk={() => {
        void form.validateFields().then((values) => onSubmit(values));
      }}
      onCancel={onCancel}
    >
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Alert
          type="warning"
          showIcon
          message={t("security.regenerateRecoveryCodesDesc", {
            defaultValue:
              "重新生成后，原先尚未使用的旧恢复码将立即全部作废，并为您生成 8 个新的单次恢复码。",
          })}
        />
        <Form form={form} layout="vertical">
          <Form.Item
            name="current_password"
            label={t("security.currentPassword")}
            rules={[
              {
                required: true,
                message: t("security.currentPasswordPlaceholder"),
              },
            ]}
          >
            <Input.Password
              autoComplete="current-password"
              placeholder={t("security.currentPasswordPlaceholder")}
            />
          </Form.Item>
          <Form.Item
            name="current_mfa_code"
            label={t("security.totpCodeOrRecoveryLabel", {
              defaultValue: "验证器动态码（或旧恢复码）",
            })}
            rules={[
              {
                required: true,
                message: t("security.totpCodePlaceholder", {
                  defaultValue: "请输入 6 位动态口令",
                }),
              },
            ]}
          >
            <Input
              placeholder={t("security.totpCodeOrRecoveryPlaceholder", {
                defaultValue: "请输入 6 位动态口令或 8 位恢复码",
              })}
            />
          </Form.Item>
        </Form>
      </Space>
    </Modal>
  );
}
