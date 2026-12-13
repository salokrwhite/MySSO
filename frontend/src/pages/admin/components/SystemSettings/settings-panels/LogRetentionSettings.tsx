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

export function LogRetentionSettings({ form, initialValues, saving, onSave }: LogRetentionSettingsProps) {
  const { t } = useAdminI18n();
  const autoEnabled = Form.useWatch("log_auto_cleanup_enabled", form);

  return (
    <SettingsCard
      title={t("日志保留策略")}
      description={t("配置各类历史日志的自动定时清理天数，防止数据库长期运行持续膨胀。")}
    >
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          message={t("后台定时任务每分钟以分批方式（每次最多 1000 条）清理过期记录，避免锁表。")}
        />

        <Form.Item
          label={t("启用日志自动定时清理")}
          name="log_auto_cleanup_enabled"
          valuePropName="checked"
          extra={t("关闭后将暂停清理历史日志表，但过期会话、验证码和已过期黑名单仍会自动清理。")}
        >
          <Switch />
        </Form.Item>

        <Row gutter={16}>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("审计与访问日志保留天数")}
              name="log_audit_retention_days"
              rules={[{ required: true, message: t("请输入天数") }]}
              extra={t("覆盖审计日志、开发者访问日志和用户操作日志（7~3650 天）。")}
            >
              <InputNumber min={7} max={3650} precision={0} disabled={!autoEnabled} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("风控与登录日志保留天数")}
              name="log_risk_retention_days"
              rules={[{ required: true, message: t("请输入天数") }]}
              extra={t("覆盖风控事件、登录历史和 Passkey 使用日志；风控事件不会低于统计周期天数。")}
            >
              <InputNumber min={7} max={3650} precision={0} disabled={!autoEnabled} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label={t("发信日志保留天数")}
              name="log_send_retention_days"
              rules={[{ required: true, message: t("请输入天数") }]}
              extra={t("覆盖邮件发信记录和手机号短信发信记录（7~3650 天）。")}
            >
              <InputNumber min={7} max={3650} precision={0} disabled={!autoEnabled} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
        </Row>

        <Button type="primary" onClick={onSave} loading={saving}>
          {t("保存日志保留策略")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
