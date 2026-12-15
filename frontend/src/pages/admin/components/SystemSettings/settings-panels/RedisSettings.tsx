import { Alert, Button, Checkbox, Col, Form, Input, InputNumber, Row, Space, Switch, Tag } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type RedisSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  testingRedis: boolean;
  onSave: () => void;
  onTest: () => void;
};

export function RedisSettings({
  form,
  initialValues,
  saving,
  testingRedis,
  onSave,
  onTest,
}: RedisSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard
      title={t("admin.redisRuntimeKvTitle")}
      extra={
        <Tag color={initialValues.redis_runtime_active ? "green" : "default"}>
          {initialValues.redis_runtime_active
            ? t("admin.redisStatusActive")
            : t("admin.redisStatusMemoryFallback")}
        </Tag>
      }
    >
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message={t("admin.redisFallbackBannerTitle")}
        description={t("admin.redisFallbackBannerDesc")}
      />

      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          name="redis_enabled"
          label={t("admin.enableRedisIntegration")}
          valuePropName="checked"
          extra={t("admin.enableRedisIntegrationHint")}
        >
          <Switch checkedChildren={t("admin.on")} unCheckedChildren={t("admin.off")} />
        </Form.Item>

        <Row gutter={16}>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.redisAddrLabel")}
              name="redis_addr"
              extra={t("admin.redisAddrHint")}
            >
              <Input placeholder="127.0.0.1:6379" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.redisDbIndexLabel")}
              name="redis_db"
              rules={[
                {
                  type: "number",
                  min: 0,
                  max: 15,
                  message: t("admin.redisDbRangeError"),
                },
              ]}
            >
              <InputNumber min={0} max={15} style={{ width: "100%" }} />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.redisUsernameLabel")}
              name="redis_username"
              extra={t("admin.redisUsernameHint")}
            >
              <Input placeholder={t("admin.optional")} autoComplete="off" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.redisPasswordLabel")}
              name="redis_password"
              extra={
                initialValues.redis_password_configured
                  ? t("admin.leaveBlankToKeepExisting")
                  : t("admin.thePlainValueWillNot")
              }
            >
              <Input.Password
                placeholder={
                  initialValues.redis_password_configured
                    ? t("admin.leaveBlankToKeepCurrent")
                    : t("admin.redisPasswordPlaceholder")
                }
                autoComplete="new-password"
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label={t("admin.redisKeyPrefixLabel")}
              name="redis_key_prefix"
              extra={t("admin.redisKeyPrefixHint")}
            >
              <Input placeholder="mysso:" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              name="redis_tls_enabled"
              label={t("admin.redisTlsLabel")}
              valuePropName="checked"
            >
              <Checkbox>{t("admin.redisEnableTls")}</Checkbox>
            </Form.Item>
          </Col>
        </Row>

        {initialValues.redis_password_configured ? (
          <Form.Item name="redis_clear_password" valuePropName="checked">
            <Checkbox>{t("admin.redisClearSavedPassword")}</Checkbox>
          </Form.Item>
        ) : null}

        <Space wrap>
          <Button type="primary" onClick={onSave} loading={saving}>
            {t("admin.saveRedisSettings")}
          </Button>
          <Button onClick={onTest} loading={testingRedis}>
            {t("admin.testRedisConnection")}
          </Button>
        </Space>
      </Form>
    </SettingsCard>
  );
}
