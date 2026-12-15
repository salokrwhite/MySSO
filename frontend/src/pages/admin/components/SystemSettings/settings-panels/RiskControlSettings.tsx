import { Alert, Button, Col, Divider, Form, Input, InputNumber, Row, Switch, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type RiskControlSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function RiskControlSettings({ form, initialValues, saving, onSave }: RiskControlSettingsProps) {
  const { t } = useAdminI18n();
  const riskEnabled = Form.useWatch("risk_control_enabled", form);

  return (
    <SettingsCard title={t("admin.riskControl")} description={t("admin.configureLoginRiskScoringActions")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          label={t("admin.enableAccountRiskControl")}
          name="risk_control_enabled"
          valuePropName="checked"
          extra={t("admin.whenEnabledLoginsAreScored")}
        >
          <Switch />
        </Form.Item>

        <Divider titlePlacement="start">{t("admin.loginRiskScoring")}</Divider>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.mediumRiskThreshold")} name="risk_medium_threshold" rules={[{ required: true, message: t("admin.pleaseEnterAThreshold") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.highRiskThreshold")} name="risk_high_threshold" rules={[{ required: true, message: t("admin.pleaseEnterAThreshold") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.criticalRiskThreshold")} name="risk_critical_threshold" rules={[{ required: true, message: t("admin.pleaseEnterAThreshold") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.autoBlockThreshold")} name="risk_auto_block_threshold" rules={[{ required: true, message: t("admin.pleaseEnterAThreshold") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.riskScoreWindowDays")}
              name="risk_score_window_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.theComprehensiveScoreUsesThe")}
            >
              <InputNumber min={1} max={365} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.scorePerFailedLogin")}
              name="risk_failed_login_score_weight"
              rules={[{ required: true, message: t("admin.enterScore") }]}
              extra={t("admin.failedLoginsInTheWindow")}
            >
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.failedLoginScoreCap")}
              name="risk_failed_login_score_cap"
              rules={[{ required: true, message: t("admin.enterCap") }]}
              extra={t("admin.limitTheMaximumScoreContribution")}
            >
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.maxFailedAttemptsInLockout")} name="risk_max_failed_logins" rules={[{ required: true, message: t("admin.pleaseEnterACount") }]}>
              <InputNumber min={1} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.lockoutDurationMinutes")} name="risk_lockout_minutes" rules={[{ required: true, message: t("admin.pleaseEnterMinutes") }]}>
              <InputNumber min={1} max={1440} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.enableDeviceCheck")} name="risk_enable_device_check" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.enableIpGeoCheck")} name="risk_enable_geo_check" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.enableBehaviorCheck")} name="risk_enable_behavior_check" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.enableIpBlacklist")} name="risk_enable_ip_blacklist" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item label={t("admin.trustedIpWhitelist")} name="risk_trusted_ips" extra={t("admin.supportsJsonArrayOrNewline")}>
          <Input.TextArea rows={3} placeholder={'["127.0.0.1","10.0.0.0/8"]'} />
        </Form.Item>

        <Form.Item label={t("admin.highRiskCountriesRegions")} name="risk_high_risk_countries" extra={t("admin.scoredInRealTimeBy")}>
          <Input.TextArea rows={3} placeholder={'["ZZ"]'} />
        </Form.Item>

        <Divider titlePlacement="start">{t("admin.riskMitigationAndTrustedDevices")}</Divider>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.enableRiskMitigation")}
              name="risk_enable_mitigation"
              valuePropName="checked"
              extra={t("admin.afterStepUpVerificationOr")}
            >
              <Switch />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.allowStrongVerificationAfterBlock")}
              name="risk_allow_block_step_up"
              valuePropName="checked"
              extra={t("admin.onlyAppliesToRecoverableHigh")}
            >
              <Switch />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.trustedDeviceDays")} name="risk_trusted_device_days" rules={[{ required: true, message: t("admin.enterDays") }]}>
              <InputNumber min={0} max={365} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label={t("admin.riskMitigationDurationHours")} name="risk_mitigation_hours" rules={[{ required: true, message: t("admin.enterHours") }]}>
              <InputNumber min={0} max={8760} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.trustedDeviceScoreDiscount")} name="risk_trusted_device_score_discount" rules={[{ required: true, message: t("admin.enterScoreDiscount") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.mitigationScoreDiscount")} name="risk_mitigation_score_discount" rules={[{ required: true, message: t("admin.enterScoreDiscount") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.highRiskLocationDiscount")} name="risk_high_risk_geo_discount" rules={[{ required: true, message: t("admin.enterDiscount") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.newDeviceDiscount")} name="risk_new_device_discount" rules={[{ required: true, message: t("admin.enterDiscount") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label={t("admin.rapidIpChangeDiscount")} name="risk_ip_change_discount" rules={[{ required: true, message: t("admin.enterDiscount") }]}>
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Divider titlePlacement="start">{t("admin.postRegistrationPhoneBinding")}</Divider>

        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          message={t("admin.phoneBindingRiskControl")}
          description={t("admin.beforeEnablingRiskControlComplete")}
        />

        <Form.Item
          label={t("admin.enablePhoneBindingRiskControl")}
          name="risk_phone_binding_enabled"
          valuePropName="checked"
          extra={
            initialValues.enable_phone_verification
              ? t("admin.whenEnabledUsersRegisteredIn")
              : t("admin.riskPhoneBindingRequiresPhoneVerification")
          }
        >
          <Switch disabled={!initialValues.enable_phone_verification} />
        </Form.Item>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.immediateBindAfterRegistrationProbability")}
              name="risk_immediate_bind_probability"
              rules={[{ required: true, message: t("admin.pleaseEnterProbability") }]}
              extra={t("admin.whenMatchedTheUserIs")}
            >
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.delayedLoginTriggerProbability")}
              name="risk_delayed_bind_probability"
              rules={[{ required: true, message: t("admin.pleaseEnterProbability") }]}
              extra={t("admin.whenMatchedTheUserIsRequiredToBind")}
            >
              <InputNumber min={0} max={100} precision={0} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item
          label={t("admin.delayedTriggerLoginCountN")}
          name="risk_delayed_bind_login_count"
          rules={[{ required: true, message: t("admin.pleaseEnterTheLoginCount") }]}
          extra={t("admin.onlyAppliesToTheDelayed")}
        >
          <InputNumber min={1} precision={0} style={{ width: "100%" }} />
        </Form.Item>

        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.theTwoProbabilitiesMustAdd")}
        </Typography.Paragraph>

        <Button type="primary" onClick={onSave} loading={saving} disabled={!riskEnabled && saving}>
          {t("admin.saveRiskControlSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
