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
      title={t("security.regenerateRecoveryCodesTitle")}
      okText={
        saving
          ? t("common.saving")
          : t("security.regenerateRecoveryCodesConfirm")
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
          message={t("security.regenerateRecoveryCodesDesc")}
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
            label={t("security.totpCodeOrRecoveryLabel")}
            rules={[
              {
                required: true,
                message: t("security.totpCodePlaceholder"),
              },
            ]}
          >
            <Input
              autoComplete="one-time-code"
              placeholder={t("security.totpCodeOrRecoveryPlaceholder")}
            />
          </Form.Item>
        </Form>
      </Space>
    </Modal>
  );
}
