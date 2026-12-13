import { Button, Checkbox, Col, Form, Input, InputNumber, Row, Space, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type EmailSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  testingEmail: boolean;
  testEmail: string;
  setTestEmail: (value: string) => void;
  onSave: () => void;
  onSendTest: () => void;
};

export function EmailSettings({
  form,
  initialValues,
  saving,
  testingEmail,
  testEmail,
  setTestEmail,
  onSave,
  onSendTest
}: EmailSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.emailService")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label="SMTP Host" name="smtp_host" rules={[{ required: true, message: t("admin.pleaseEnterSmtpHost") }]}>
              <Input placeholder="smtp.example.com" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="SMTP Port" name="smtp_port" rules={[{ required: true, message: t("admin.pleaseEnterSmtpPort") }]}>
              <Input placeholder="587" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="SMTP Username" name="smtp_username">
              <Input placeholder="mailer@example.com" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label="SMTP Password"
              name="smtp_password"
              extra={
                initialValues.smtp_password_configured
                  ? t("admin.leaveBlankToKeepExisting")
                  : t("admin.thePlainValueWillNot")
              }
            >
              <Input.Password
                placeholder={initialValues.smtp_password_configured ? t("admin.leaveBlankToKeepCurrent") : t("admin.smtpPassword")}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="From Email" name="smtp_from" rules={[{ required: true, message: t("admin.pleaseEnterSenderEmail") }]}>
              <Input placeholder="mailer@example.com" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.verificationCodeExpiryMinutes")}
              name="smtp_verification_code_ttl_minutes"
              rules={[{ required: true, message: t("admin.pleaseEnterTheVerificationCode") }]}
            >
              <InputNumber min={1} max={60} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item
          name="smtp_force_ssl"
          valuePropName="checked"
          extra={t("admin.ifEmailDeliveryFailsDisable")}
        >
          <Checkbox>{t("admin.forceSslConnection")}</Checkbox>
        </Form.Item>

        <Space wrap>
          <Button type="primary" onClick={onSave} loading={saving}>
            {t("admin.saveEmailSettings")}
          </Button>
        </Space>

        <div className="settings-inline-tools">
          <Typography.Text strong>{t("admin.testSending")}</Typography.Text>
          <Space.Compact style={{ width: "100%" }}>
            <Input placeholder={t("admin.enterTestRecipientEmail")} value={testEmail} onChange={(event) => setTestEmail(event.target.value)} />
            <Button onClick={onSendTest} loading={testingEmail}>
              {t("admin.sendTestEmail")}
            </Button>
          </Space.Compact>
        </div>
      </Form>
    </SettingsCard>
  );
}
