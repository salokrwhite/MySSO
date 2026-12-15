import { Alert, Button, Drawer, Form, Radio, Skeleton, Space, Switch, Tag, Typography } from "antd";
import { useEffect } from "react";
import { useAdminI18n } from "../../i18n";
import type { UpdateUserSecurityPolicyInput, User, UserSecurityPolicy } from "../../types";

type UserSecurityPolicyModalProps = {
  open: boolean;
  user?: User;
  policy?: UserSecurityPolicy;
  loading: boolean;
  isMobile?: boolean;
  onCancel: () => void;
  onSubmit: (userId: string, values: UpdateUserSecurityPolicyInput) => Promise<void>;
};

export function UserSecurityPolicyModal({
  open,
  user,
  policy,
  loading,
  isMobile,
  onCancel,
  onSubmit,
}: UserSecurityPolicyModalProps) {
  const [form] = Form.useForm<UpdateUserSecurityPolicyInput>();
  const { t } = useAdminI18n();

  useEffect(() => {
    if (!open) {
      form.resetFields();
      return;
    }
    if (!policy) {
      form.setFieldsValue({
        force_phone_binding_next_login: false,
        force_mfa_enrollment_next_login: false,
        login_step_up_mode: "none",
      });
      return;
    }
    form.setFieldsValue({
      force_phone_binding_next_login: policy.force_phone_binding_next_login,
      force_mfa_enrollment_next_login: policy.force_mfa_enrollment_next_login,
      login_step_up_mode: policy.login_step_up_mode,
    });
  }, [form, open, policy]);

  const capabilityText = policy
    ? [
        policy.has_email ? t("admin.emailBound") : t("admin.emailNotBound"),
        policy.has_phone ? t("admin.phoneBound") : t("admin.phoneNotBound"),
        ...(policy.available_mfa_methods?.includes("totp") ? [t("admin.totpAuthenticatorSupported")] : []),
      ]
    : [];

  function handleClose() {
    if (loading) {
      return;
    }
    onCancel();
  }

  function handleSubmit() {
    void form.validateFields().then((values) => {
      if (!user) {
        return;
      }
      void onSubmit(user.id, values);
    });
  }

  return (
    <Drawer
      title={user ? t("admin.securityPolicy2", { email: user.email }) : t("admin.securityPolicy")}
      open={open}
      width={isMobile ? "100vw" : 560}
      placement="right"
      destroyOnClose
      maskClosable={!loading}
      onClose={handleClose}
      footer={
        <Space style={{ width: "100%", justifyContent: "flex-end" }}>
          <Button disabled={loading} onClick={handleClose}>
            {t("admin.cancel")}
          </Button>
          <Button type="primary" loading={loading} disabled={!policy} onClick={handleSubmit}>
            {t("admin.save")}
          </Button>
        </Space>
      }
    >
      <Skeleton active loading={!policy}>
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          {policy ? (
            <Alert
              type="info"
              showIcon
              message={t("admin.currentAccountCapabilities")}
              description={
                <Space wrap>
                  {capabilityText.map((text) => (
                    <Tag key={text}>{text}</Tag>
                  ))}
                </Space>
              }
            />
          ) : null}
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {t("admin.loginStepUpVerificationDegrades")}
          </Typography.Paragraph>
          <Form form={form} layout="vertical" initialValues={{ login_step_up_mode: "none" }}>
            <Form.Item
              label={t("admin.requirePhoneBindingOnNext")}
              name="force_phone_binding_next_login"
              valuePropName="checked"
              extra={
                policy?.phone_verification_enabled === false
                  ? t("admin.policyPhoneVerificationDisabledHint")
                  : undefined
              }
            >
              <Switch
                disabled={
                  policy?.phone_verification_enabled === false &&
                  !policy?.force_phone_binding_next_login
                }
              />
            </Form.Item>
            <Form.Item label={t("admin.loginStepUpVerification")} name="login_step_up_mode">
              <Radio.Group>
                <Space direction="vertical">
                  <Radio value="none">{t("admin.disabled4")}</Radio>
                  <Radio value="email">{t("admin.emailVerification")}</Radio>
                  <Radio
                    value="sms"
                    disabled={
                      policy?.phone_verification_enabled === false &&
                      policy?.login_step_up_mode !== "sms"
                    }
                  >
                    {t("admin.phoneVerification")}
                  </Radio>
                  <Radio
                    value="email_and_sms"
                    disabled={
                      policy?.phone_verification_enabled === false &&
                      policy?.login_step_up_mode !== "email_and_sms"
                    }
                  >
                    {t("admin.emailPhoneVerification")}
                  </Radio>
                </Space>
              </Radio.Group>
            </Form.Item>
            <Form.Item
              label={t("admin.requireMfaEnrollmentAfterNext")}
              name="force_mfa_enrollment_next_login"
              valuePropName="checked"
            >
              <Switch />
            </Form.Item>
          </Form>
        </Space>
      </Skeleton>
    </Drawer>
  );
}
