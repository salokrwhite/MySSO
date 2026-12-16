import { Alert, Button, Card, Checkbox, Drawer, Form, Popconfirm, Radio, Skeleton, Space, Switch, Tag, Typography } from "antd";
import { useEffect, useState } from "react";
import { useAdminI18n } from "../../i18n";
import type { UpdateUserSecurityPolicyInput, User, UserSecurityPolicy } from "../../types";

type UserSecurityPolicyModalProps = {
  open: boolean;
  user?: User;
  policy?: UserSecurityPolicy;
  loading: boolean;
  disablingMFA?: boolean;
  isMobile?: boolean;
  onCancel: () => void;
  onSubmit: (userId: string, values: UpdateUserSecurityPolicyInput) => Promise<void>;
  onDisableMFA?: (userId: string, requireReenrollNextLogin?: boolean) => Promise<void>;
};

export function UserSecurityPolicyModal({
  open,
  user,
  policy,
  loading,
  disablingMFA = false,
  isMobile,
  onCancel,
  onSubmit,
  onDisableMFA,
}: UserSecurityPolicyModalProps) {
  const [form] = Form.useForm<UpdateUserSecurityPolicyInput>();
  const { t } = useAdminI18n();
  const [requireReenrollNextLogin, setRequireReenrollNextLogin] = useState(true);
  const watchForcePhoneBinding = Form.useWatch("force_phone_binding_next_login", form);
  const watchStepUpMode = Form.useWatch("login_step_up_mode", form);
  const smsOnlyUnavailable = Boolean(
    policy &&
      policy.phone_verification_enabled !== false &&
      !policy.has_phone &&
      !watchForcePhoneBinding,
  );

  useEffect(() => {
    if (!open) {
      form.resetFields();
      return;
    }
    if (!policy) {
      form.setFieldsValue({
        force_phone_binding_next_login: false,
        force_mfa_enrollment_next_login: false,
        force_password_change_next_login: false,
        login_step_up_mode: "none",
      });
      return;
    }
    form.setFieldsValue({
      force_phone_binding_next_login: policy.force_phone_binding_next_login,
      force_mfa_enrollment_next_login: policy.force_mfa_enrollment_next_login,
      force_password_change_next_login: Boolean(policy.force_password_change_next_login),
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

  const mfaEnabled = Boolean(policy?.mfa_enabled);
  const mfaMethodLabel =
    policy?.mfa_method === "totp"
      ? t("admin.mfaMethodTotp")
      : policy?.mfa_method === "sms"
        ? t("admin.mfaMethodSms")
        : policy?.mfa_method === "email"
          ? t("admin.mfaMethodEmail")
          : policy?.mfa_method || "";

  function handleClose() {
    if (loading || disablingMFA) {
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
          {policy ? (
            <Card size="small" title={t("admin.userMfaStatusTitle")}>
              <Space direction="vertical" size={10} style={{ width: "100%" }}>
                <Space wrap align="center" style={{ width: "100%", justifyContent: "space-between" }}>
                  <Space wrap size={8}>
                    <Tag color={mfaEnabled ? "success" : "default"}>
                      {mfaEnabled ? t("admin.userMfaEnabled") : t("admin.userMfaDisabled")}
                    </Tag>
                    {mfaEnabled && mfaMethodLabel ? (
                      <Tag color="blue">{mfaMethodLabel}</Tag>
                    ) : null}
                  </Space>
                  {mfaEnabled && user && onDisableMFA ? (
                    <Popconfirm
                      title={t("admin.disableUserMfaConfirmTitle")}
                      description={
                        <Space direction="vertical" size={8} style={{ maxWidth: 320 }}>
                          <span>{t("admin.disableUserMfaConfirmDesc")}</span>
                          <Checkbox
                            checked={requireReenrollNextLogin}
                            onChange={(e) => setRequireReenrollNextLogin(e.target.checked)}
                          >
                            {t("admin.disableUserMfaRequireReenroll")}
                          </Checkbox>
                        </Space>
                      }
                      okText={t("admin.confirmDisableUserMfa")}
                      cancelText={t("admin.cancel")}
                      okButtonProps={{ danger: true, loading: disablingMFA }}
                      onOpenChange={(nextOpen) => {
                        if (nextOpen) {
                          setRequireReenrollNextLogin(true);
                        }
                      }}
                      onConfirm={() => void onDisableMFA(user.id, requireReenrollNextLogin)}
                    >
                      <Button danger size="small" loading={disablingMFA} disabled={loading}>
                        {t("admin.disableUserMfaButton")}
                      </Button>
                    </Popconfirm>
                  ) : null}
                </Space>
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  {mfaEnabled
                    ? t("admin.adminCanOnlyDisableMfaHint")
                    : t("admin.adminCannotEnableMfaHint")}
                </Typography.Text>
              </Space>
            </Card>
          ) : null}
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {t("admin.loginStepUpVerificationDegrades")} {t("admin.securityPolicyExecutionOrderHint")}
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
            <Form.Item
              label={t("admin.loginStepUpVerification")}
              name="login_step_up_mode"
              extra={
                smsOnlyUnavailable && watchStepUpMode === "sms"
                  ? t("admin.smsStepUpRequiresPhoneOrBinding")
                  : smsOnlyUnavailable
                    ? t("admin.smsStepUpRequiresPhoneOrBinding")
                    : undefined
              }
            >
              <Radio.Group>
                <Space direction="vertical">
                  <Radio value="none">{t("admin.disabled4")}</Radio>
                  <Radio value="email">{t("admin.emailVerification")}</Radio>
                  <Radio
                    value="sms"
                    disabled={
                      (policy?.phone_verification_enabled === false &&
                        policy?.login_step_up_mode !== "sms") ||
                      (smsOnlyUnavailable && policy?.login_step_up_mode !== "sms")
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
            <Form.Item
              label={t("admin.requirePasswordChangeOnNext")}
              name="force_password_change_next_login"
              valuePropName="checked"
              extra={t("admin.requirePasswordChangeOnNextDesc")}
            >
              <Switch />
            </Form.Item>
          </Form>
        </Space>
      </Skeleton>
    </Drawer>
  );
}
