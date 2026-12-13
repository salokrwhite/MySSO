import { Button, Col, Form, InputNumber, Row, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type RateLimitSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function RateLimitSettings({
  form,
  initialValues,
  saving,
  onSave,
}: RateLimitSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard
      title={t("admin.rateLimiting")}
      description={t("admin.manageShortTermRepeatedCalls")}
    >
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Typography.Title level={5} style={{ marginTop: 0 }}>
          {t("admin.imageCaptchaRateLimits")}
        </Typography.Title>
        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.imageGenerationsPerMinuteIp")}
              name="captcha_image_rate_limit_per_minute"
              rules={[{ required: true, message: t("admin.pleaseEnterTheImageGeneration") }]}
              extra={t("admin.setTo0ToDisable")}
            >
              <InputNumber min={0} max={10000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.businessPrechecksPerMinuteIp")}
              name="captcha_precheck_rate_limit_per_minute"
              rules={[{ required: true, message: t("admin.pleaseEnterTheBusinessPrecheck") }]}
              extra={t("admin.setTo0ToDisable")}
            >
              <InputNumber min={0} max={10000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.sameTargetPrechecksPerMinute")}
              name="captcha_target_rate_limit_per_minute"
              rules={[{ required: true, message: t("admin.pleaseEnterTheSameTarget") }]}
              extra={t("admin.setTo0ToDisable")}
            >
              <InputNumber min={0} max={10000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.imageCaptchaLimitsAreCounted")}
        </Typography.Paragraph>

        <Typography.Title level={5}>
          {t("admin.dailyVerificationCodeSendLimits")}
        </Typography.Title>
        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.maxVerificationCodesPerEmail")}
              name="email_verification_code_daily_limit"
              rules={[{ required: true, message: t("admin.pleaseEnterTheDailyEmail") }]}
              extra={t("admin.countedByNaturalDayIn")}
            >
              <InputNumber min={0} max={100000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.maxVerificationCodesPerPhone")}
              name="sms_verification_code_daily_limit"
              rules={[{ required: true, message: t("admin.pleaseEnterTheDailyPhone") }]}
              extra={t("admin.countedByNaturalDayIn")}
            >
              <InputNumber min={0} max={100000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.verificationCodeSendsAreCounted")}
        </Typography.Paragraph>

        <Typography.Title level={5}>
          {t("admin.developerSearchRateLimits")}
        </Typography.Title>
        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.timeWindowSeconds")}
              name="developer_managed_users_search_window_seconds"
              rules={[{ required: true, message: t("admin.pleaseEnterTheTimeWindow") }]}
              extra={t("admin.setTo0ToDisable")}
            >
              <InputNumber min={0} max={3600} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.maximumSearchesPerWindow")}
              name="developer_managed_users_search_limit"
              rules={[{ required: true, message: t("admin.pleaseEnterTheMaximumSearch") }]}
              extra={t("admin.setTo0ToDisable")}
            >
              <InputNumber min={0} max={10000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.rateLimitsAreCountedSeparately")}
        </Typography.Paragraph>

        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveRateLimiting")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
