import { Button, Form, Input, Modal, Space, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetchPublicSettings } from "../../../publicSettings";
import {
  buildPasswordPolicyHints,
  extractPasswordPolicy,
  validatePasswordAgainstPolicy,
  type PasswordPolicyRules,
} from "../../../utils/passwordPolicy";

type PasswordFormValues = {
  current_password: string;
  current_mfa_code?: string;
  new_password: string;
  confirm_password: string;
};

type EditPasswordModalProps = {
  open: boolean;
  saving: boolean;
  requiresCurrentCode?: boolean;
  currentMFAMethod?: string;
  sendingCurrentCode?: boolean;
  currentCodeRemainingSeconds?: number;
  onSendCurrentCode?: (currentPassword: string) => void;
  onSave: (values: PasswordFormValues) => void;
  onCancel: () => void;
};

export function EditPasswordModal({
  open,
  saving,
  requiresCurrentCode = false,
  currentMFAMethod,
  sendingCurrentCode = false,
  currentCodeRemainingSeconds = 0,
  onSendCurrentCode,
  onSave,
  onCancel,
}: EditPasswordModalProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<PasswordFormValues>();
  const [policy, setPolicy] = useState<PasswordPolicyRules>(() => extractPasswordPolicy(null));
  const currentCodeSendable =
    requiresCurrentCode &&
    (currentMFAMethod === "email" || currentMFAMethod === "sms") &&
    Boolean(onSendCurrentCode);

  useEffect(() => {
    if (!open) {
      form.resetFields();
      return;
    }
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (active) {
          setPolicy(extractPasswordPolicy(settings));
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [form, open]);

  const policyHints = useMemo(() => buildPasswordPolicyHints(policy, t), [policy, t]);

  return (
    <Modal
      title={t("security.editPasswordTitle")}
      open={open}
      forceRender
      okText={saving ? t("common.saving") : t("common.save")}
      cancelText={t("common.cancel")}
      confirmLoading={saving}
      onOk={() => {
        void form.validateFields().then((values) => onSave(values));
      }}
      onCancel={onCancel}
    >
      <Typography.Text type="secondary">{t("security.changePasswordHint")}</Typography.Text>
      <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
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
          label={t("security.newPassword")}
          name="new_password"
          rules={[
            { required: true, message: t("security.newPasswordPlaceholder") },
            {
              validator: (_, value) => {
                if (!value) return Promise.resolve();
                const err = validatePasswordAgainstPolicy(value, policy, t);
                return err ? Promise.reject(new Error(err)) : Promise.resolve();
              },
            },
          ]}
          extra={
            <ul style={{ margin: "6px 0 0", paddingLeft: 18, fontSize: 12 }}>
              {policyHints.map((hint) => (
                <li key={hint}>{hint}</li>
              ))}
            </ul>
          }
        >
          <Input.Password autoComplete="new-password" placeholder={t("security.newPasswordPlaceholder")} />
        </Form.Item>
        <Form.Item
          label={t("security.confirmPassword")}
          name="confirm_password"
          dependencies={["new_password"]}
          rules={[
            { required: true, message: t("security.confirmPasswordPlaceholder") },
            ({ getFieldValue }) => ({
              validator(_, value) {
                if (!value || getFieldValue("new_password") === value) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error(t("security.passwordMismatch")));
              }
            })
          ]}
        >
          <Input.Password autoComplete="new-password" placeholder={t("security.confirmPasswordPlaceholder")} />
        </Form.Item>
      </Form>
    </Modal>
  );
}
