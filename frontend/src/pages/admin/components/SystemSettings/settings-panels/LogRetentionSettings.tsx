import { Alert, Button, Col, Form, InputNumber, Row, Switch } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type LogRetentionSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function LogRetentionSettings({
  form,
  initialValues,
  saving,
  onSave,
}: LogRetentionSettingsProps) {
  const { t } = useAdminI18n();
  const autoEnabled = Form.useWatch("log_auto_cleanup_enabled", form);

  return (
    <SettingsCard
      title={t("admin.logRetention")}
      description={t("admin.configureAutomaticScheduledRetentionDays")}
    >
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          title={t("admin.theBackgroundWorkerCleansExpired")}
        />

        <Form.Item
          label={t("admin.enableAutomaticLogCleanup")}
          name="log_auto_cleanup_enabled"
          valuePropName="checked"
          extra={t("admin.whenDisabledHistoricalLogTables")}
        >
          <Switch />
        </Form.Item>

        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.auditAccessLogRetentionDays")}
              name="log_audit_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToAuditLogsDeveloper")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                disabled={!autoEnabled}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.orgAuditLogRetentionDays")}
              name="log_org_audit_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToOrgAuditLogs")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                disabled={!autoEnabled}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.riskLoginLogRetentionDays")}
              name="log_risk_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToRiskEventsLogin")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                disabled={!autoEnabled}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.sendLogRetentionDays")}
              name="log_send_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToEmailAndSms")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                disabled={!autoEnabled}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.revokedConsentRetentionDays")}
              name="log_revoked_consent_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToRevokedConsents")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("admin.userNotificationRetentionDays")}
              name="log_user_notification_retention_days"
              rules={[{ required: true, message: t("admin.enterDays") }]}
              extra={t("admin.appliesToUserNotifications")}
            >
              <InputNumber
                min={7}
                max={3650}
                precision={0}
                disabled={!autoEnabled}
                style={{ width: "100%" }}
              />
            </Form.Item>
          </Col>
        </Row>

        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveLogRetentionPolicy")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
