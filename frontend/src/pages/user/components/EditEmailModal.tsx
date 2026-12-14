import { useEffect, useState } from "react";
import { Alert, Button, Form, Input, Modal, Space, Typography } from "antd";
import { useTranslation } from "react-i18next";
import { getLastEmailCodeTarget, useEmailCodeCooldown } from "../../../utils/emailCodeCooldown";
import { readIdentityContext, type StoredIdentityContext } from "../../../identitySession";

type EmailFormValues = {
  email: string;
  code: string;
  current_password: string;
};

type EditEmailModalProps = {
  open: boolean;
  saving: boolean;
  sendingCode: boolean;
  onSave: (values: EmailFormValues) => void;
  onSendCode: (email: string) => void;
  onCancel: () => void;
};

export function EditEmailModal({
  open,
  saving,
  sendingCode,
  onSave,
  onSendCode,
  onCancel
}: EditEmailModalProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<EmailFormValues>();
  const [identityCtx, setIdentityCtx] = useState<StoredIdentityContext | null>(() => readIdentityContext());
  const email = Form.useWatch("email", form) || "";
  const { remainingSeconds } = useEmailCodeCooldown(email, "change_email");

  useEffect(() => {
    if (open) {
      setIdentityCtx(readIdentityContext());
      const lastEmail = getLastEmailCodeTarget("change_email");
      if (lastEmail && !form.getFieldValue("email")) {
        form.setFieldValue("email", lastEmail);
      }
      return;
    }
    form.resetFields();
  }, [form, open]);

  const orgs = identityCtx?.organizations ?? [];
  const orgNames = orgs.map((o) => o.name).join("、");

  return (
    <Modal
      title={t("security.editEmailTitle")}
      open={open}
      okText={saving ? t("common.saving") : t("common.save")}
      cancelText={t("common.cancel")}
      confirmLoading={saving}
      onOk={() => {
        void form.validateFields().then((values) => onSave(values));
      }}
      onCancel={onCancel}
    >
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Typography.Text type="secondary">{t("security.changeEmailHint")}</Typography.Text>
        {orgs.length > 0 ? (
          <Alert
            type="warning"
            showIcon
            message={t("security.changeEmailOrgImpactTitle", {
              defaultValue: "修改邮箱将同步影响您所属的所有组织",
            })}
            description={t("security.changeEmailOrgImpactDesc", {
              defaultValue:
                "您当前归属于 {{count}} 个组织（{{names}}）。修改平台账号邮箱后，您在这些组织中的账号邮箱与登录凭证也将同步更新为新邮箱。",
              count: orgs.length,
              names: orgNames,
            })}
          />
        ) : null}
        <Form form={form} layout="vertical">
          <Form.Item
            label={t("security.currentPassword")}
            name="current_password"
            rules={[{ required: true, message: t("security.currentPasswordPlaceholder") }]}
          >
            <Input.Password autoComplete="current-password" placeholder={t("security.currentPasswordPlaceholder")} />
          </Form.Item>
          <Form.Item
            label={t("security.newEmail")}
            name="email"
            rules={[
              { required: true, message: t("security.newEmailPlaceholder") },
              { type: "email", message: t("security.newEmailPlaceholder") }
            ]}
          >
            <Input placeholder={t("security.newEmailPlaceholder")} />
          </Form.Item>
          <Form.Item label={t("security.emailCode")} required>
            <Space.Compact style={{ width: "100%" }}>
              <Form.Item
                name="code"
                noStyle
                rules={[{ required: true, message: t("security.emailCodePlaceholder") }]}
              >
                <Input placeholder={t("security.emailCodePlaceholder")} />
              </Form.Item>
              <Button
                onClick={() => {
                  void form.validateFields(["email"]).then((values) => onSendCode(values.email));
                }}
                loading={sendingCode}
                disabled={remainingSeconds > 0}
              >
                {sendingCode
                  ? t("common.sendingCode")
                  : remainingSeconds > 0
                    ? `${remainingSeconds}s`
                    : t("common.sendCode")}
              </Button>
            </Space.Compact>
          </Form.Item>
        </Form>
      </Space>
    </Modal>
  );
}
