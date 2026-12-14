import {
  CodeOutlined,
  DeleteOutlined,
  PlayCircleOutlined,
  PlusOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Button,
  Card,
  Form,
  Grid,
  Input,
  Popconfirm,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { api } from "../../../../api/client";
import { useAdminI18n } from "../../i18n";
import type { GatewayConfig, Policy, ScopeDefinition } from "../../types";
import { GatewayIntegrationModal } from "./GatewayIntegrationModal";
import {
  GatewayPolicyDrawer,
  type GatewayPolicyFormValues,
} from "./GatewayPolicyDrawer";

type GatewayPoliciesManagementProps = {
  scopes: ScopeDefinition[];
  apiPrefix?: string;
  verifyPath?: string;
  canWrite?: boolean;
};

const METHOD_COLORS: Record<string, string> = {
  ANY: "purple",
  GET: "blue",
  POST: "green",
  PUT: "orange",
  PATCH: "gold",
  DELETE: "red",
};

export function GatewayPoliciesManagement({
  scopes,
  apiPrefix = "/admin",
  verifyPath = "/api/gateway/verify",
  canWrite = true,
}: GatewayPoliciesManagementProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile =
    Object.keys(screens).length > 0
      ? !screens.md
      : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [loadedScopes, setLoadedScopes] = useState<ScopeDefinition[]>(scopes);
  const [config, setConfig] = useState<GatewayConfig>({
    default_deny: false,
    shared_secret_configured: false,
  });
  const [loading, setLoading] = useState(false);
  const [savingConfig, setSavingConfig] = useState(false);
  const [savingPolicy, setSavingPolicy] = useState(false);
  const [togglingId, setTogglingId] = useState("");
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingPolicy, setEditingPolicy] = useState<Policy | null>(null);
  const [integrationModalOpen, setIntegrationModalOpen] = useState(false);
  const [integrationDefaultTab, setIntegrationDefaultTab] = useState<
    "snippets" | "simulate"
  >("snippets");

  const [policyForm] = Form.useForm<GatewayPolicyFormValues>();
  const [configForm] = Form.useForm<{
    default_deny: boolean;
    shared_secret?: string;
  }>();

  useEffect(() => {
    if (scopes.length > 0) {
      setLoadedScopes(scopes);
    }
  }, [scopes]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [pRes, cRes, sRes] = await Promise.all([
        api<{ items: Policy[] }>(`${apiPrefix}/gateway-policies`),
        api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`),
        scopes.length === 0 && apiPrefix !== "/admin"
          ? api<{ items?: ScopeDefinition[]; scopes?: ScopeDefinition[] }>(
              `${apiPrefix}/gateway-scopes`,
            ).catch(() => null)
          : Promise.resolve(null),
      ]);
      setPolicies(pRes.items || []);
      const nextCfg = cRes.config || {
        default_deny: false,
        shared_secret_configured: false,
      };
      setConfig(nextCfg);
      configForm.setFieldsValue({
        default_deny: nextCfg.default_deny,
        shared_secret: "",
      });
      if (sRes) {
        const nextScopes = sRes.items || sRes.scopes || [];
        if (nextScopes.length > 0) {
          setLoadedScopes(nextScopes);
        }
      }
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setLoading(false);
    }
  }, [apiPrefix, configForm, messageApi, scopes.length, t]);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleSaveConfig(values: {
    default_deny: boolean;
    shared_secret?: string;
  }) {
    setSavingConfig(true);
    try {
      const res = await api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`, {
        method: "PUT",
        body: JSON.stringify({
          default_deny: Boolean(values.default_deny),
          shared_secret: values.shared_secret || "",
          clear_secret: false,
        }),
      });
      setConfig(res.config);
      configForm.setFieldValue("shared_secret", "");
      messageApi.success(t("admin.gatewayConfigSaved"));
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setSavingConfig(false);
    }
  }

  async function handleClearSecret() {
    setSavingConfig(true);
    try {
      const res = await api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`, {
        method: "PUT",
        body: JSON.stringify({
          default_deny: config.default_deny,
          shared_secret: "",
          clear_secret: true,
        }),
      });
      setConfig(res.config);
      configForm.setFieldValue("shared_secret", "");
      messageApi.success(t("admin.gatewaySecretCleared"));
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setSavingConfig(false);
    }
  }

  async function handleSubmitPolicy(values: GatewayPolicyFormValues) {
    setSavingPolicy(true);
    try {
      const targetUrl = editingPolicy
        ? `${apiPrefix}/gateway-policies/${encodeURIComponent(editingPolicy.id)}`
        : `${apiPrefix}/gateway-policies`;
      await api(targetUrl, {
        method: editingPolicy ? "PUT" : "POST",
        body: JSON.stringify({
          id: editingPolicy?.id || "",
          name: values.name,
          method: values.method,
          path: values.path,
          scopes: values.scopes || [],
          claims: values.claims || [],
          enabled: values.enabled,
          description: values.description || "",
        }),
      });
      messageApi.success(t("admin.gatewayPolicySaved"));
      setDrawerOpen(false);
      setEditingPolicy(null);
      policyForm.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setSavingPolicy(false);
    }
  }

  async function handleToggleEnabled(policy: Policy, enabled: boolean) {
    setTogglingId(policy.id);
    try {
      await api(`${apiPrefix}/gateway-policies/${encodeURIComponent(policy.id)}`, {
        method: "PUT",
        body: JSON.stringify({
          ...policy,
          enabled,
        }),
      });
      setPolicies((prev) =>
        prev.map((item) =>
          item.id === policy.id ? { ...item, enabled } : item,
        ),
      );
      messageApi.success(t("admin.gatewayPolicySaved"));
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setTogglingId("");
    }
  }

  async function handleDeletePolicy(id: string) {
    try {
      await api(`${apiPrefix}/gateway-policies/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      messageApi.success(t("admin.gatewayPolicyDeleted"));
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    }
  }

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      {contextHolder}
      <Card
        variant="borderless"
        style={{ borderRadius: 16 }}
        title={t("admin.gatewaySecurityConfig")}
        extra={
          <Tag color={config.shared_secret_configured ? "green" : "default"}>
            {config.shared_secret_configured
              ? t("admin.gatewaySecretConfigured")
              : t("admin.gatewaySecretUnconfigured")}
          </Tag>
        }
      >
        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.gatewaySecurityConfigDesc")}
        </Typography.Paragraph>
        <Form
          form={configForm}
          layout="vertical"
          onFinish={(values) => void handleSaveConfig(values)}
        >
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fit, minmax(280px, 1fr))",
              gap: 16,
              alignItems: "start",
            }}
          >
            <Form.Item
              name="default_deny"
              label={t("admin.gatewayDefaultPolicyLabel")}
              extra={t("admin.gatewayDefaultPolicyHint")}
              valuePropName="checked"
            >
              <Switch
                disabled={!canWrite}
                checkedChildren={t("admin.gatewayDefaultDenyOn")}
                unCheckedChildren={t("admin.gatewayDefaultDenyOff")}
              />
            </Form.Item>
            <Form.Item
              name="shared_secret"
              label={t("admin.gatewaySharedSecretLabel")}
              extra={t("admin.gatewaySharedSecretHint")}
            >
              <Input.Password
                disabled={!canWrite}
                placeholder={
                  config.shared_secret_configured
                    ? t("admin.gatewaySharedSecretKeepPlaceholder")
                    : t("admin.gatewaySharedSecretPlaceholder")
                }
                autoComplete="new-password"
              />
            </Form.Item>
          </div>
          {canWrite ? (
            <Space wrap>
              <Button type="primary" htmlType="submit" loading={savingConfig}>
                {t("admin.save")}
              </Button>
              {config.shared_secret_configured ? (
                <Popconfirm
                  title={t("admin.gatewayClearSecretConfirm")}
                  onConfirm={() => void handleClearSecret()}
                >
                  <Button danger loading={savingConfig}>
                    {t("admin.gatewayClearSecret")}
                  </Button>
                </Popconfirm>
              ) : null}
            </Space>
          ) : null}
        </Form>
      </Card>

      <Card variant="borderless" style={{ borderRadius: 16 }}>
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            gap: 12,
            marginBottom: 16,
            flexWrap: "wrap",
          }}
        >
          <div>
            <Typography.Title level={4} style={{ margin: 0 }}>
              {t("admin.gatewayPolicies")}
            </Typography.Title>
            <Typography.Text type="secondary">
              {t("admin.gatewayPoliciesSubtitle")}
            </Typography.Text>
          </div>
          <Space wrap>
            <Button
              icon={<ReloadOutlined />}
              loading={loading}
              onClick={() => void load()}
            >
              {t("admin.refresh")}
            </Button>
            <Button
              icon={<PlayCircleOutlined />}
              onClick={() => {
                setIntegrationDefaultTab("simulate");
                setIntegrationModalOpen(true);
              }}
            >
              {t("admin.gatewayPolicySimulator")}
            </Button>
            <Button
              icon={<CodeOutlined />}
              onClick={() => {
                setIntegrationDefaultTab("snippets");
                setIntegrationModalOpen(true);
              }}
            >
              {t("admin.gatewayIntegrationSnippets")}
            </Button>
            {canWrite ? (
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingPolicy(null);
                  policyForm.resetFields();
                  policyForm.setFieldsValue({
                    name: "",
                    method: "GET",
                    path: "/api/",
                    scopes: [],
                    claims: [],
                    enabled: true,
                    description: "",
                  });
                  setDrawerOpen(true);
                }}
              >
                {t("admin.createGatewayPolicy")}
              </Button>
            ) : null}
          </Space>
        </div>

        <Table
          rowKey="id"
          loading={loading}
          dataSource={policies}
          pagination={false}
          scroll={{ x: 1080 }}
          columns={[
            {
              title: t("admin.name"),
              dataIndex: "name",
              width: 190,
              render: (value: string, record: Policy) => (
                <div>
                  <Typography.Text strong>{value}</Typography.Text>
                  {record.description ? (
                    <div>
                      <Typography.Text
                        type="secondary"
                        style={{ fontSize: 12 }}
                      >
                        {record.description}
                      </Typography.Text>
                    </div>
                  ) : null}
                </div>
              ),
            },
            {
              title: "Method",
              dataIndex: "method",
              width: 100,
              render: (value: string) => (
                <Tag color={METHOD_COLORS[value] || "default"}>{value}</Tag>
              ),
            },
            {
              title: "Path",
              dataIndex: "path",
              width: 220,
              render: (value: string) => (
                <Typography.Text code>{value}</Typography.Text>
              ),
            },
            {
              title: "Scopes",
              dataIndex: "scopes",
              width: 210,
              render: (value: string[]) =>
                (value || []).length > 0 ? (
                  <Space wrap size={4}>
                    {value.map((s) => (
                      <Tag key={s} color="geekblue">
                        {s}
                      </Tag>
                    ))}
                  </Space>
                ) : (
                  "-"
                ),
            },
            {
              title: "Claims",
              dataIndex: "claims",
              width: 190,
              render: (value: string[]) =>
                (value || []).length > 0 ? (
                  <Space wrap size={4}>
                    {value.map((c) => (
                      <Tag key={c}>{c}</Tag>
                    ))}
                  </Space>
                ) : (
                  "-"
                ),
            },
            {
              title: t("admin.status"),
              dataIndex: "enabled",
              width: 110,
              render: (value: boolean, record: Policy) => (
                <Switch
                  disabled={!canWrite}
                  checked={value !== false}
                  loading={togglingId === record.id}
                  checkedChildren={t("admin.on")}
                  unCheckedChildren={t("admin.off")}
                  onChange={(checked) => void handleToggleEnabled(record, checked)}
                />
              ),
            },
            ...(canWrite
              ? [
                  {
                    title: t("admin.actions"),
                    width: 180,
                    fixed: isMobile ? undefined : ("right" as const),
                    render: (_: unknown, record: Policy) => (
                      <Space size={8}>
                        <Button
                          onClick={() => {
                            setEditingPolicy(record);
                            policyForm.setFieldsValue({
                              id: record.id,
                              name: record.name,
                              method: record.method || "ANY",
                              path: record.path,
                              scopes: record.scopes || [],
                              claims: record.claims || [],
                              enabled: record.enabled !== false,
                              description: record.description || "",
                            });
                            setDrawerOpen(true);
                          }}
                        >
                          {t("admin.edit")}
                        </Button>
                        <Popconfirm
                          title={t("admin.deleteGatewayPolicyConfirm")}
                          onConfirm={() => void handleDeletePolicy(record.id)}
                        >
                          <Button danger icon={<DeleteOutlined />}>
                            {t("admin.delete")}
                          </Button>
                        </Popconfirm>
                      </Space>
                    ),
                  },
                ]
              : []),
          ]}
        />
      </Card>

      <GatewayPolicyDrawer
        open={drawerOpen}
        editingPolicy={editingPolicy}
        submitting={savingPolicy}
        scopes={loadedScopes}
        form={policyForm}
        onClose={() => {
          setDrawerOpen(false);
          setEditingPolicy(null);
        }}
        onSubmit={handleSubmitPolicy}
      />

      <GatewayIntegrationModal
        open={integrationModalOpen}
        defaultTab={integrationDefaultTab}
        sharedSecretConfigured={config.shared_secret_configured}
        scopes={loadedScopes}
        apiPrefix={apiPrefix}
        verifyPath={verifyPath}
        onClose={() => setIntegrationModalOpen(false)}
      />
    </Space>
  );
}
