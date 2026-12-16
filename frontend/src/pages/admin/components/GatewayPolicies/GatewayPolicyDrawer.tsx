import { Button, Drawer, Form, Grid, Input, Select, Space, Switch } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../i18n";
import type { APIResource, Policy, ScopeDefinition } from "../../types";

export type GatewayPolicyFormValues = {
  id?: string;
  name: string;
  method: string;
  path: string;
  scopes: string[];
  claims: string[];
  required_app_permissions?: string[];
  required_audience?: string;
  allowed_token_types?: "any" | "user" | "client_credentials";
  enabled: boolean;
  description: string;
};

type GatewayPolicyDrawerProps = {
  open: boolean;
  editingPolicy: Policy | null;
  submitting: boolean;
  scopes: ScopeDefinition[];
  apiResources?: APIResource[];
  form: FormInstance<GatewayPolicyFormValues>;
  onClose: () => void;
  onSubmit: (values: GatewayPolicyFormValues) => void | Promise<void>;
};

const HTTP_METHODS = [
  "ANY",
  "GET",
  "POST",
  "PUT",
  "PATCH",
  "DELETE",
  "HEAD",
  "OPTIONS",
];

export function GatewayPolicyDrawer({
  open,
  editingPolicy,
  submitting,
  scopes,
  apiResources = [],
  form,
  onClose,
  onSubmit,
}: GatewayPolicyDrawerProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  return (
    <Drawer
      open={open}
      title={
        editingPolicy
          ? t("admin.editGatewayPolicy")
          : t("admin.createGatewayPolicy")
      }
      placement="right"
      width={isMobile ? "100%" : 520}
      styles={{
        wrapper: { maxWidth: "100vw" },
        body: { padding: isMobile ? 16 : 24 },
      }}
      destroyOnHidden
      onClose={onClose}
      footer={
        <div style={{ display: "flex", justifyContent: "flex-end" }}>
          <Space>
            <Button disabled={submitting} onClick={onClose}>
              {t("admin.cancel")}
            </Button>
            <Button
              type="primary"
              loading={submitting}
              onClick={() => form.submit()}
            >
              {t("admin.save")}
            </Button>
          </Space>
        </div>
      }
    >
      <Form
        form={form}
        layout="vertical"
        onFinish={(values) => void onSubmit(values)}
      >
        <Form.Item
          name="name"
          label={t("admin.name")}
          rules={[
            {
              required: true,
              whitespace: true,
              message: t("admin.gatewayPolicyNameRequired"),
            },
          ]}
        >
          <Input placeholder={t("admin.gatewayPolicyNamePlaceholder")} />
        </Form.Item>
        <Form.Item
          name="method"
          label="Method"
          rules={[{ required: true }]}
        >
          <Select
            options={HTTP_METHODS.map((m) => ({
              value: m,
              label: m === "ANY" ? t("admin.gatewayMethodAny") : m,
            }))}
          />
        </Form.Item>
        <Form.Item
          name="path"
          label="Path"
          extra={t("admin.gatewayPolicyPathHint")}
          rules={[
            {
              required: true,
              whitespace: true,
              message: t("admin.gatewayPolicyPathRequired"),
            },
            {
              pattern: /^\/.*$/,
              message: t("admin.gatewayPolicyPathSlash"),
            },
          ]}
        >
          <Input placeholder="/api/orders/*" />
        </Form.Item>
        <Form.Item
          name="scopes"
          label="Scopes"
          extra={t("admin.gatewayPolicyScopesHint")}
        >
          <Select
            mode="tags"
            allowClear
            placeholder="gateway.read"
            options={scopes.map((s) => ({
              value: s.key,
              label: s.key,
            }))}
          />
        </Form.Item>
        <Form.Item
          name="claims"
          label="Claims"
          extra={t("admin.gatewayPolicyClaimsHint")}
        >
          <Select
            mode="tags"
            allowClear
            placeholder="sub, role=admin"
            options={[
              { value: "sub", label: "sub" },
              { value: "email", label: "email" },
              { value: "role=admin", label: "role=admin" },
              { value: "org_id", label: "org_id" },
            ]}
          />
        </Form.Item>
        <Form.Item
          name="required_app_permissions"
          label={t("admin.gatewayRequiredAppPermissions")}
          extra={t("admin.gatewayRequiredAppPermissionsHint")}
        >
          <Select
            mode="tags"
            allowClear
            placeholder="order:list, order:approve"
          />
        </Form.Item>
        <Form.Item
          name="allowed_token_types"
          label={t("admin.gatewayAllowedTokenTypes")}
          initialValue="any"
        >
          <Select
            options={[
              { value: "any", label: t("admin.gatewayTokenTypeAny") },
              { value: "user", label: t("admin.gatewayTokenTypeUser") },
              {
                value: "client_credentials",
                label: t("admin.gatewayTokenTypeM2M"),
              },
            ]}
          />
        </Form.Item>
        <Form.Item
          name="required_audience"
          label={t("admin.gatewayRequiredAudience")}
          extra={t("admin.gatewayRequiredAudienceHint")}
        >
          <Select
            allowClear
            showSearch
            placeholder="https://api.example.com/orders"
            options={apiResources
              .filter((r) => r.enabled)
              .map((r) => ({
                value: r.identifier,
                label: `${r.name} (${r.identifier})`,
              }))}
          />
        </Form.Item>
        <Form.Item name="description" label={t("admin.description2")}>
          <Input.TextArea rows={3} />
        </Form.Item>
        <Form.Item
          name="enabled"
          label={t("admin.enabled2")}
          valuePropName="checked"
        >
          <Switch
            checkedChildren={t("admin.on")}
            unCheckedChildren={t("admin.off")}
          />
        </Form.Item>
      </Form>
    </Drawer>
  );
}
