import { Button, Col, Divider, Form, Input, InputNumber, Row, Switch } from "antd";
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

        <Button type="primary" onClick={onSave} loading={saving} disabled={!riskEnabled && saving}>
          {t("admin.saveRiskControlSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
