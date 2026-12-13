import { Alert, Button, Card, Col, Form, Input, Row, Select, Space, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type SMSSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  testingSMS: boolean;
  testSMSProvider: string;
  setTestSMSProvider: (value: string) => void;
  testSMSPhone: string;
  setTestSMSPhone: (value: string) => void;
  testSMSContent: string;
  setTestSMSContent: (value: string) => void;
  smsProvider?: string;
  smsTemplateProvider?: string;
  onSave: () => void;
  onSendTest: () => void;
};

export function SMSSettings({
  form,
  initialValues,
  saving,
  testingSMS,
  testSMSProvider,
  setTestSMSProvider,
  testSMSPhone,
  setTestSMSPhone,
  testSMSContent,
  setTestSMSContent,
  smsProvider,
  smsTemplateProvider,
  onSave,
  onSendTest
}: SMSSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.messagingSettings")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          label={t("admin.defaultMessagingProvider")}
          name="sms_provider"
          rules={[{ required: true, message: t("admin.pleaseSelectTheDefaultMessaging") }]}
          extra={t("admin.savedToTheDatabaseBoth")}
        >
          <Select
            options={[
              { value: "disabled", label: t("admin.disabled") },
              { value: "smsbao", label: t("admin.smsbao") },
              { value: "aliyun", label: t("admin.aliyunNumberVerificationSms") }
            ]}
          />
        </Form.Item>

        {smsProvider === "disabled" ? (
          <Alert
            type="info"
            showIcon
            message={t("admin.noSmsDeliveryProviderIs")}
            description={t("admin.youCanSaveTemplateAnd")}
            style={{ marginBottom: 16 }}
          />
        ) : null}

        {smsProvider === "smsbao" ? (
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item
                label={t("admin.smsbaoApiBaseUrl")}
                name="sms_api_base"
                rules={[{ required: true, message: t("admin.pleaseEnterTheSmsbaoApi") }]}
                extra={t("admin.theDefaultUrlIsUrl")}
              >
                <Input placeholder="http://api.smsbao.com/" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item label={t("admin.smsbaoUsername")} name="sms_username" rules={[{ required: true, message: t("admin.pleaseEnterTheSmsbaoUsername") }]}>
                <Input placeholder={t("admin.pleaseEnterTheSmsbaoUsername")} />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                label={t("admin.smsbaoPassword")}
                name="sms_password"
                extra={
                  initialValues.sms_password_configured
                    ? t("admin.leaveEmptyToKeepTheCurrentValueEnter")
                    : t("admin.thePlainPasswordIsNot")
                }
              >
                <Input.Password
                  placeholder={initialValues.sms_password_configured ? t("admin.leaveBlankToKeepCurrent") : t("admin.pleaseEnterTheSmsbaoPassword")}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item label={t("admin.smsSignature")} name="sms_signature" extra={t("admin.ifProvidedSmsbaoMessagesWill")}>
                <Input placeholder={t("admin.forExampleMysso")} />
              </Form.Item>
            </Col>
          </Row>
        ) : null}

        {smsProvider === "aliyun" ? (
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item
                label="AccessKey ID"
                name="aliyun_sms_access_key_id"
                rules={[{ required: true, message: t("admin.pleaseEnterTheAccesskeyId") }]}
              >
                <Input placeholder={t("admin.pleaseEnterTheAliyunAccesskey")} />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                label="AccessKey Secret"
                name="aliyun_sms_access_key_secret"
                extra={
                  initialValues.aliyun_sms_access_key_secret_configured
                    ? t("admin.leaveBlankToKeepExisting")
                    : t("admin.thePlainValueWillNot")
                }
              >
                <Input.Password
                  placeholder={
                    initialValues.aliyun_sms_access_key_secret_configured
                      ? t("admin.leaveEmptyToKeepThe")
                      : t("admin.pleaseEnterTheAliyunAccesskeySecret")
                  }
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                label="Endpoint"
                name="aliyun_sms_endpoint"
                rules={[{ required: true, message: t("admin.pleaseEnterTheEndpoint") }]}
                extra={t("admin.numberVerificationSmsUsesDypnsapi")}
              >
                <Input placeholder="dypnsapi.aliyuncs.com" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                label="Region ID"
                name="aliyun_sms_region_id"
                rules={[{ required: true, message: t("admin.pleaseEnterTheRegionId") }]}
              >
                <Input placeholder="cn-hangzhou" />
              </Form.Item>
            </Col>
            <Col xs={24}>
              <Form.Item label={t("admin.smsSignature")} name="aliyun_sms_sign_name">
                <Input placeholder={t("admin.pleaseEnterTheNumberVerification")} />
              </Form.Item>
            </Col>
          </Row>
        ) : null}

        <Card size="small" className="settings-hint-card" style={{ marginTop: 8 }}>
          <Typography.Text strong>{t("admin.templateConfiguration")}</Typography.Text>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
            {t("admin.theOriginalTestSmsArea")}
          </Typography.Paragraph>

          <Form.Item
            label={t("admin.templateProvider")}
            name="sms_template_provider"
            rules={[{ required: true, message: t("admin.pleaseSelectATemplateProvider") }]}
          >
            <Select
              options={[
                { value: "disabled", label: t("admin.disabled") },
                { value: "smsbao", label: t("admin.smsbaoTemplateContent") },
                { value: "aliyun", label: t("admin.aliyunTemplateCode") }
              ]}
            />
          </Form.Item>

          {smsTemplateProvider === "disabled" ? (
            <Alert
              type="info"
              showIcon
              message={t("admin.noTemplateProviderIsEnabled")}
              description={t("admin.youCanFinishDeliveryProvider")}
              style={{ marginBottom: 16 }}
            />
          ) : null}

          {smsTemplateProvider === "smsbao" ? (
            <>
              <Form.Item
                label={t("admin.phoneLoginSmsTemplate")}
                name="sms_login_template"
                rules={[{ required: true, message: t("admin.pleaseEnterThePhoneLogin") }]}
                extra={t("admin.availableVariables")}
              >
                <Input.TextArea rows={4} placeholder={t("admin.pleaseEnterThePhoneLogin")} />
              </Form.Item>
              <Form.Item
                label={t("admin.registrationSmsTemplate")}
                name="sms_register_template"
                rules={[{ required: true, message: t("admin.pleaseEnterTheRegistrationSms") }]}
                extra={t("admin.availableVariables")}
              >
                <Input.TextArea rows={4} placeholder={t("admin.pleaseEnterTheRegistrationSms")} />
              </Form.Item>
              <Form.Item
                label={t("admin.passwordResetSmsTemplate")}
                name="sms_reset_password_template"
                rules={[{ required: true, message: t("admin.pleaseEnterThePasswordReset") }]}
                extra={t("admin.availableVariables")}
              >
                <Input.TextArea rows={4} placeholder={t("admin.pleaseEnterThePasswordReset")} />
              </Form.Item>
              <Form.Item
                label={t("admin.bindPhoneSmsTemplate")}
                name="sms_bind_phone_template"
                rules={[{ required: true, message: t("admin.pleaseEnterTheBindPhone") }]}
                extra={t("admin.availableVariables")}
              >
                <Input.TextArea rows={4} placeholder={t("admin.pleaseEnterTheBindPhone")} />
              </Form.Item>
              <Form.Item
                label={t("admin.accountDeletionSmsTemplate")}
                name="sms_delete_account_template"
                rules={[{ required: true, message: t("admin.pleaseEnterTheAccountDeletion") }]}
                extra={t("admin.availableVariables")}
              >
                <Input.TextArea rows={4} placeholder={t("admin.pleaseEnterTheAccountDeletion")} />
              </Form.Item>
            </>
          ) : null}

          {smsTemplateProvider === "aliyun" ? (
            <>
              <Form.Item
                label={t("admin.phoneLoginTemplateCode")}
                name="aliyun_sms_login_template_code"
                rules={[{ required: true, message: t("admin.pleaseEnterThePhoneLoginTemplateCode") }]}
                extra={t("admin.loginAndSmsMfaShare")}
              >
                <Input placeholder={t("admin.forExampleSms100000001")} />
              </Form.Item>
              <Form.Item
                label={t("admin.registrationSmsTemplateCode")}
                name="aliyun_sms_register_template_code"
                rules={[{ required: true, message: t("admin.pleaseEnterTheRegistrationTemplate") }]}
                extra={t("admin.templateParametersShouldIncludeAt")}
              >
                <Input placeholder={t("admin.forExampleSms123456789")} />
              </Form.Item>
              <Form.Item
                label={t("admin.passwordResetTemplateCode")}
                name="aliyun_sms_reset_template_code"
                rules={[{ required: true, message: t("admin.pleaseEnterThePasswordResetTemplateCode") }]}
              >
                <Input placeholder={t("admin.forExampleSms987654321")} />
              </Form.Item>
              <Form.Item
                label={t("admin.bindPhoneTemplateCode")}
                name="aliyun_sms_bind_phone_template_code"
                rules={[{ required: true, message: t("admin.pleaseEnterTheBindPhoneTemplateCode") }]}
                extra={t("admin.bindingAPhoneVerifyingThe")}
              >
                <Input placeholder={t("admin.forExampleSms123450000")} />
              </Form.Item>
              <Form.Item
                label={t("admin.accountDeletionTemplateCode")}
                name="aliyun_sms_delete_template_code"
                rules={[{ required: true, message: t("admin.pleaseEnterTheAccountDeletionTemplateCode") }]}
              >
                <Input placeholder={t("admin.forExampleSms123450001")} />
              </Form.Item>
            </>
          ) : null}
        </Card>

        <Space wrap style={{ marginTop: 16 }}>
          <Button type="primary" onClick={onSave} loading={saving}>
            {t("admin.saveMessagingSettings")}
          </Button>
        </Space>

        <div className="settings-inline-tools">
          <Typography.Text strong>{t("admin.testMessagingProvider")}</Typography.Text>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 12 }}>
            {t("admin.afterSavingTheConfigurationYou")}
          </Typography.Paragraph>
          <Select
            placeholder={t("admin.selectTestProvider")}
            value={testSMSProvider}
            onChange={setTestSMSProvider}
            options={[
              { value: "disabled", label: t("admin.disabled") },
              { value: "smsbao", label: t("admin.smsbao") },
              { value: "aliyun", label: t("admin.aliyunNumberVerificationSms") }
            ]}
          />
          <Input
            placeholder={t("admin.enterTestPhoneNumber")}
            value={testSMSPhone}
            onChange={(event) => setTestSMSPhone(event.target.value)}
          />
          <Input.TextArea
            rows={4}
            placeholder={t("admin.enterTestSmsContent")}
            value={testSMSContent}
            onChange={(event) => setTestSMSContent(event.target.value)}
          />
          <Space>
            <Button onClick={onSendTest} loading={testingSMS} disabled={testSMSProvider === "disabled"}>
              {t("admin.sendTestSms")}
            </Button>
          </Space>
        </div>
      </Form>
    </SettingsCard>
  );
}
