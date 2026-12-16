import { useEffect, useState } from "react";
import { Alert, Button, Form, Input, Modal, Space, Typography } from "antd";
import { useTranslation } from "react-i18next";
import { getLastEmailCodeTarget, useEmailCodeCooldown } from "../../../utils/emailCodeCooldown";
import { readIdentityContext, type StoredIdentityContext } from "../../../identitySession";

type EmailFormValues = {
  email: string;
  code: string;
  current_password: string;
  current_mfa_code?: string;
};

type EditEmailModalProps = {
  open: boolean;
  saving: boolean;
  sendingCode: boolean;
  requiresCurrentCode?: boolean;
  currentMFAMethod?: string;
  sendingCurrentCode?: boolean;
  currentCodeRemainingSeconds?: number;
  onSendCurrentCode?: (currentPassword: string) => void;
  onSave: (values: EmailFormValues) => void;
  onSendCode: (email: string) => void;
  onCancel: () => void;
};

export function EditEmailModal({
  open,
  saving,
  sendingCode,
  requiresCurrentCode = false,
  currentMFAMethod,
  sendingCurrentCode = false,
  currentCodeRemainingSeconds = 0,
  onSendCurrentCode,
  onSave,
  onSendCode,
  onCancel
}: EditEmailModalProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<EmailFormValues>();
  const [identityCtx, setIdentityCtx] = useState<StoredIdentityContext | null>(() => readIdentityContext());
  const email = Form.useWatch("email", form) || "";
  const { remainingSeconds } = useEmailCodeCooldown(email, "change_email");
  const currentCodeSendable =
    requiresCurrentCode &&
    (currentMFAMethod === "email" || currentMFAMethod === "sms") &&
    Boolean(onSendCurrentCode);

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
            message={t("security.changeEmailOrgImpactTitle")}
            description={t("security.changeEmailOrgImpactDesc", {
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
          {requiresCurrentCode ? (
            <Form.Item label={t("security.currentMfaCode")} required>
              {currentCodeSendable ? (
                <Space.Compact style={{ width: "100%" }}>
                  <Form.Item
                    name="current_mfa_code"
                    noStyle
                    rules={[
                      { required: true, message: t("security.currentMfaCodePlaceholder") },
                    ]}
                  >
                    <Input autoComplete="one-time-code" placeholder={t("security.currentMfaCodePlaceholder")} />
                  </Form.Item>
                  <Button
                    loading={sendingCurrentCode}
                    disabled={currentCodeRemainingSeconds > 0}
                    onClick={() => {
                      void form
                        .validateFields(["current_password"])
                        .then((values) => {
                          onSendCurrentCode?.(values.current_password);
                        })
                        .catch(() => undefined);
                    }}
                  >
                    {currentCodeRemainingSeconds > 0
                      ? `${currentCodeRemainingSeconds}s`
                      : t(
                          currentMFAMethod === "sms"
                            ? "auth.sendPhoneOtpCode"
                            : "auth.sendOtpCode",
                        )}
                  </Button>
                </Space.Compact>
              ) : (
                <Form.Item
                  name="current_mfa_code"
                  noStyle
                  rules={[
                    { required: true, message: t("security.currentMfaCodePlaceholder") },
                  ]}
                >
                  <Input autoComplete="one-time-code" placeholder={t("security.currentMfaCodePlaceholder")} />
                </Form.Item>
              )}
            </Form.Item>
          ) : null}
          <Form.Item
            label={t("security.newEmail")}
            name="email"
            rules={[
              { required: true, message: t("security.newEmailPlaceholder") },
              { type: "email", message: t("security.newEmailPlaceholder") }
            ]}
          >
            <Input autoComplete="email" placeholder={t("security.newEmailPlaceholder")} />
          </Form.Item>
          <Form.Item label={t("security.emailCode")} required>
            <Space.Compact style={{ width: "100%" }}>
              <Form.Item
                name="code"
                noStyle
                rules={[{ required: true, message: t("security.emailCodePlaceholder") }]}
              >
                <Input autoComplete="one-time-code" placeholder={t("security.emailCodePlaceholder")} />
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
