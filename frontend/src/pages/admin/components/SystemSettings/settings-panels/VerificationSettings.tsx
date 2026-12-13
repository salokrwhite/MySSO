import { Button, Col, Form, InputNumber, Row, Select, Space, Switch } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type VerificationSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function VerificationSettings({ form, initialValues, saving, onSave }: VerificationSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.verificationPolicy")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.verificationCodeExpiryMinutes")}
              name="smtp_verification_code_ttl_minutes"
              rules={[{ required: true, message: t("admin.pleaseEnterTheVerificationCode") }]}
            >
              <InputNumber min={1} max={60} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.sendCooldownSeconds")}
              name="smtp_verification_code_cooldown_seconds"
              rules={[{ required: true, message: t("admin.pleaseEnterTheSendCooldown") }]}
              extra={t("admin.theSameTargetAndPurpose")}
            >
              <InputNumber min={0} max={3600} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>
        <Form.Item
          label={t("admin.requireCaptchaBeforeSendingVerification")}
          name="captcha_enabled"
          valuePropName="checked"
          extra={t("admin.whenEnabledEmailCodesSms")}
        >
          <Switch />
        </Form.Item>
        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.captchaLength")} name="captcha_CaptchaLen">
              <InputNumber min={4} max={8} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.imageCaptchaExpirySeconds")} name="captcha_ttl_seconds">
              <InputNumber min={30} max={900} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.characterMode")} name="captcha_mode">
              <Select
                options={[
                  { value: 0, label: t("admin.numbers") },
                  { value: 1, label: t("admin.letters") },
                  { value: 2, label: t("admin.arithmetic") },
                  { value: 3, label: t("admin.numbersAndLetters") }
                ]}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.noiseTextIntensity")} name="captcha_ComplexOfNoiseText">
              <InputNumber min={0} max={10} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.noiseDotIntensity")} name="captcha_ComplexOfNoiseDot">
              <InputNumber min={0} max={10} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.useNoiseDots")} name="captcha_IsShowNoiseDot" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.useNoiseText")} name="captcha_IsShowNoiseText" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.useHollowLines")} name="captcha_IsShowHollowLine" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.useWaveLines")} name="captcha_IsShowSlimeLine" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.useSineLines")} name="captcha_IsShowSineLine" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
        </Row>
        <Space style={{ marginTop: 16 }}>
          <Button type="primary" onClick={onSave} loading={saving}>
            {t("admin.saveVerificationPolicy")}
          </Button>
        </Space>
      </Form>
    </SettingsCard>
  );
}
