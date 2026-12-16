import {
  CodeOutlined,
  CopyOutlined,
  DeleteOutlined,
  KeyOutlined,
  PlayCircleOutlined,
  PlusOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Empty,
  Form,
  Grid,
  Input,
  List,
  Modal,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { api } from "../../../../api/client";
import { useAdminI18n } from "../../i18n";
import type {
  APIResource,
  GatewayConfig,
  GatewayProxyMode,
  Policy,
  ScopeDefinition,
} from "../../types";
import { APIResourcesTab } from "./APIResourcesTab";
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
  const [apiResources, setApiResources] = useState<APIResource[]>([]);
  const [loadedScopes, setLoadedScopes] = useState<ScopeDefinition[]>(scopes);
  const [config, setConfig] = useState<GatewayConfig>({
    default_deny: false,
    shared_secret_configured: false,
    proxy_mode: "nginx",
  });
  const [configLoaded, setConfigLoaded] = useState(false);
  const [loading, setLoading] = useState(false);
  const [savingConfig, setSavingConfig] = useState(false);
  const [rotatingSecret, setRotatingSecret] = useState(false);
  const [generatedSecret, setGeneratedSecret] = useState("");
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
    proxy_mode: GatewayProxyMode;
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
      const [pRes, cRes, sRes, rRes] = await Promise.all([
        api<{ items: Policy[] }>(`${apiPrefix}/gateway-policies`),
        api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`),
        scopes.length === 0 && apiPrefix !== "/admin"
          ? api<{ items?: ScopeDefinition[]; scopes?: ScopeDefinition[] }>(
              `${apiPrefix}/gateway-scopes`,
            ).catch(() => null)
          : Promise.resolve(null),
        api<{ items: APIResource[] }>(`${apiPrefix}/api-resources`).catch(
          () => ({ items: [] }),
        ),
      ]);
      setPolicies(pRes.items || []);
      setApiResources(rRes?.items || []);
      const nextCfg: GatewayConfig = {
        default_deny: Boolean(cRes.config?.default_deny),
        shared_secret_configured: Boolean(
          cRes.config?.shared_secret_configured,
        ),
        proxy_mode:
          cRes.config?.proxy_mode === "traefik_caddy"
            ? "traefik_caddy"
            : "nginx",
      };
      setConfig(nextCfg);
      configForm.setFieldsValue({
        default_deny: nextCfg.default_deny,
        proxy_mode:
          nextCfg.proxy_mode === "traefik_caddy" ? "traefik_caddy" : "nginx",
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
      setConfigLoaded(true);
    }
  }, [apiPrefix, configForm, messageApi, scopes.length, t]);

  useEffect(() => {
    setConfigLoaded(false);
    void load();
    return () => {
      setGeneratedSecret("");
    };
  }, [load]);

  async function handleRotateSecret() {
    setRotatingSecret(true);
    try {
      const res = await api<{
        config: GatewayConfig;
        generated_secret: string;
      }>(`${apiPrefix}/gateway-config/rotate-secret`, {
        method: "POST",
      });
      setConfig(res.config);
      configForm.setFieldValue("shared_secret", "");
      setGeneratedSecret(res.generated_secret || "");
      messageApi.success(t("admin.gatewaySecretRotated"));
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setRotatingSecret(false);
    }
  }

  async function handleCopyGeneratedSecret() {
    if (!generatedSecret) return;
    try {
      await navigator.clipboard.writeText(generatedSecret);
      messageApi.success(t("admin.gatewaySecretCopied"));
    } catch {
      messageApi.error(t("admin.gatewayCopySecretFailed"));
    }
  }

  async function handleSaveConfig(values: {
    default_deny: boolean;
    proxy_mode: GatewayProxyMode;
    shared_secret?: string;
  }) {
    setSavingConfig(true);
    try {
      const res = await api<{ config: GatewayConfig }>(`${apiPrefix}/gateway-config`, {
        method: "PUT",
        body: JSON.stringify({
          default_deny: Boolean(values.default_deny),
          proxy_mode:
            values.proxy_mode === "traefik_caddy" ? "traefik_caddy" : "nginx",
          shared_secret: values.shared_secret || "",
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
          required_app_permissions: values.required_app_permissions || [],
          required_audience: values.required_audience || "",
          allowed_token_types: values.allowed_token_types || "any",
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
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr)",
        gap: 20,
        width: "100%",
        minWidth: 0,
      }}
    >
      {contextHolder}
      <Tabs
        defaultActiveKey="policies"
        items={[
          {
            key: "policies",
            label: t("admin.gatewayPoliciesTab"),
            children: (
              <div
                style={{
                  display: "grid",
                  gridTemplateColumns: "minmax(0, 1fr)",
                  gap: 20,
                  width: "100%",
                  minWidth: 0,
                }}
              >
      <Card
        variant="borderless"
        style={{ borderRadius: 16 }}
        styles={{ body: { padding: isMobile ? 16 : 24 } }}
        loading={!configLoaded}
        title={t("admin.gatewaySecurityConfig")}
        extra={
          configLoaded ? (
            <Tag color={config.shared_secret_configured ? "green" : "red"}>
              {config.shared_secret_configured
                ? t("admin.gatewaySecretConfigured")
                : t("admin.gatewaySecretRequiredTag")}
            </Tag>
          ) : null
        }
      >
        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.gatewaySecurityConfigDesc")}
        </Typography.Paragraph>
        {!config.shared_secret_configured ? (
          <Alert
            type="warning"
            showIcon
            style={{ marginBottom: 16 }}
            message={t("admin.gatewaySecretMandatoryTitle")}
            description={t("admin.gatewaySecretMandatoryDesc")}
          />
        ) : null}
        <Form
          form={configForm}
          layout="vertical"
          initialValues={{
            default_deny: config.default_deny,
            proxy_mode: config.proxy_mode,
            shared_secret: "",
          }}
          onFinish={(values) => void handleSaveConfig(values)}
        >
          <div
            style={{
              display: "grid",
              gridTemplateColumns: isMobile ? "minmax(0, 1fr)" : "repeat(auto-fit, minmax(260px, 1fr))",
              gap: 16,
              alignItems: "start",
              width: "100%",
              minWidth: 0,
            }}
          >
            <Form.Item
              name="default_deny"
              label={t("admin.gatewayDefaultPolicyLabel")}
              extra={t("admin.gatewayDefaultPolicyHint")}
              valuePropName="checked"
              style={{ minWidth: 0 }}
            >
              <Switch
                disabled={!canWrite}
                checkedChildren={t("admin.gatewayDefaultDenyOn")}
                unCheckedChildren={t("admin.gatewayDefaultDenyOff")}
              />
            </Form.Item>
            <Form.Item
              name="proxy_mode"
              label={t("admin.gatewayProxyModeLabel")}
              extra={t("admin.gatewayProxyModeHint")}
              rules={[{ required: true }]}
              style={{ minWidth: 0 }}
            >
              <Select
                disabled={!canWrite}
                style={{ width: "100%" }}
                optionRender={(option) => (
                  <div
                    style={{
                      whiteSpace: "normal",
                      wordBreak: "break-word",
                      lineHeight: 1.45,
                      paddingBlock: 2,
                    }}
                  >
                    {option.label}
                  </div>
                )}
                options={[
                  {
                    value: "nginx",
                    label: t("admin.gatewayProxyModeNginx"),
                  },
                  {
                    value: "traefik_caddy",
                    label: t("admin.gatewayProxyModeTraefikCaddy"),
                  },
                ]}
              />
            </Form.Item>
            <Form.Item
              name="shared_secret"
              label={t("admin.gatewaySharedSecretLabel")}
              extra={t("admin.gatewaySharedSecretHint")}
              style={{ minWidth: 0 }}
              rules={[
                {
                  validator: async (_, value: string | undefined) => {
                    const trimmed = (value || "").trim();
                    if (!trimmed) {
                      if (!config.shared_secret_configured) {
                        throw new Error(t("admin.gatewaySharedSecretMinError"));
                      }
                      return;
                    }
                    if (trimmed.length < 16) {
                      throw new Error(t("admin.gatewaySharedSecretMinError"));
                    }
                  },
                },
              ]}
            >
              <Input.Password
                disabled={!canWrite}
                style={{ width: "100%" }}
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
                  title={t("admin.gatewayRotateSecretConfirmTitle")}
                  description={t("admin.gatewayRotateSecretConfirmDesc")}
                  okText={t("admin.gatewayRotateSecretConfirmOk")}
                  okButtonProps={{ danger: true }}
                  onConfirm={() => void handleRotateSecret()}
                >
                  <Button
                    icon={<KeyOutlined />}
                    loading={rotatingSecret}
                  >
                    {t("admin.gatewayGenerateRandomSecret")}
                  </Button>
                </Popconfirm>
              ) : (
                <Button
                  icon={<KeyOutlined />}
                  loading={rotatingSecret}
                  onClick={() => void handleRotateSecret()}
                >
                  {t("admin.gatewayGenerateRandomSecret")}
                </Button>
              )}
            </Space>
          ) : null}
        </Form>
      </Card>

      <Card
        variant="borderless"
        style={{ borderRadius: 16 }}
        styles={{ body: { padding: isMobile ? 16 : 24 } }}
      >
        <div
          style={{
            display: "flex",
            flexDirection: isMobile ? "column" : "row",
            justifyContent: "space-between",
            alignItems: isMobile ? "stretch" : "center",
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
          <Space wrap size={8}>
            <Button
              size={isMobile ? "small" : "middle"}
              icon={<ReloadOutlined />}
              loading={loading}
              onClick={() => void load()}
            >
              {t("admin.refresh")}
            </Button>
            <Button
              size={isMobile ? "small" : "middle"}
              icon={<PlayCircleOutlined />}
              onClick={() => {
                setIntegrationDefaultTab("simulate");
                setIntegrationModalOpen(true);
              }}
            >
              {t("admin.gatewayPolicySimulator")}
            </Button>
            <Button
              size={isMobile ? "small" : "middle"}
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
                size={isMobile ? "small" : "middle"}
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
                    required_app_permissions: [],
                    required_audience: undefined,
                    allowed_token_types: "any",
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

        {isMobile ? (
          <List
            loading={loading}
            dataSource={policies}
            locale={{ emptyText: <Empty /> }}
            renderItem={(record) => (
              <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                <Card
                  size="small"
                  style={{
                    width: "100%",
                    borderRadius: 12,
                    border: "1px solid rgba(18, 38, 58, 0.08)",
                  }}
                >
                  <Space direction="vertical" size={10} style={{ width: "100%" }}>
                    <div
                      style={{
                        display: "flex",
                        justifyContent: "space-between",
                        alignItems: "flex-start",
                        gap: 8,
                      }}
                    >
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <Typography.Text strong style={{ wordBreak: "break-word" }}>
                          {record.name}
                        </Typography.Text>
                        {record.description ? (
                          <div>
                            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                              {record.description}
                            </Typography.Text>
                          </div>
                        ) : null}
                      </div>
                      <Switch
                        size="small"
                        disabled={!canWrite}
                        checked={record.enabled !== false}
                        loading={togglingId === record.id}
                        checkedChildren={t("admin.on")}
                        unCheckedChildren={t("admin.off")}
                        onChange={(checked) => void handleToggleEnabled(record, checked)}
                      />
                    </div>
                    <Space size={6} wrap>
                      <Tag color={METHOD_COLORS[record.method] || "default"} style={{ marginInlineEnd: 0 }}>
                        {record.method}
                      </Tag>
                      <Typography.Text code style={{ wordBreak: "break-all" }}>
                        {record.path}
                      </Typography.Text>
                    </Space>
                    {(record.scopes || []).length > 0 ? (
                      <Space wrap size={[4, 4]}>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          Scopes:
                        </Typography.Text>
                        {(record.scopes || []).map((s) => (
                          <Tag key={s} color="geekblue" style={{ marginInlineEnd: 0 }}>
                            {s}
                          </Tag>
                        ))}
                      </Space>
                    ) : null}
                    {(record.claims || []).length > 0 ? (
                      <Space wrap size={[4, 4]}>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          Claims:
                        </Typography.Text>
                        {(record.claims || []).map((c) => (
                          <Tag key={c} style={{ marginInlineEnd: 0 }}>
                            {c}
                          </Tag>
                        ))}
                      </Space>
                    ) : null}
                    {(record.required_app_permissions || []).length > 0 ? (
                      <Space wrap size={[4, 4]}>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {t("admin.gatewayRequiredAppPermissions")}:
                        </Typography.Text>
                        {(record.required_app_permissions || []).map((p) => (
                          <Tag key={p} color="purple" style={{ marginInlineEnd: 0 }}>
                            {p}
                          </Tag>
                        ))}
                      </Space>
                    ) : null}
                    {canWrite ? (
                      <div
                        style={{
                          display: "flex",
                          justifyContent: "flex-end",
                          gap: 8,
                          flexWrap: "wrap",
                          paddingTop: 6,
                          borderTop: "1px solid rgba(18, 38, 58, 0.06)",
                        }}
                      >
                        <Button
                          size="small"
                          onClick={() => {
                            setEditingPolicy(record);
                            policyForm.setFieldsValue({
                              id: record.id,
                              name: record.name,
                              method: record.method || "ANY",
                              path: record.path,
                              scopes: record.scopes || [],
                              claims: record.claims || [],
                              required_app_permissions: record.required_app_permissions || [],
                              required_audience: record.required_audience || undefined,
                              allowed_token_types: record.allowed_token_types || "any",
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
                          <Button size="small" danger icon={<DeleteOutlined />}>
                            {t("admin.delete")}
                          </Button>
                        </Popconfirm>
                      </div>
                    ) : null}
                  </Space>
                </Card>
              </List.Item>
            )}
          />
        ) : (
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
                title: t("admin.gatewayTokenAndAudience"),
                width: 190,
                render: (_: unknown, record: Policy) => (
                  <Space direction="vertical" size={4}>
                    <Tag
                      color={
                        record.allowed_token_types === "client_credentials"
                          ? "geekblue"
                          : record.allowed_token_types === "user"
                            ? "cyan"
                            : "default"
                      }
                    >
                      {record.allowed_token_types === "client_credentials"
                        ? t("admin.gatewayTokenTypeM2M")
                        : record.allowed_token_types === "user"
                          ? t("admin.gatewayTokenTypeUser")
                          : t("admin.gatewayTokenTypeAny")}
                    </Tag>
                    {record.required_audience ? (
                      <Typography.Text
                        code
                        style={{ fontSize: 11, wordBreak: "break-all" }}
                      >
                        aud: {record.required_audience}
                      </Typography.Text>
                    ) : null}
                    {(record.required_app_permissions || []).length > 0 ? (
                      <Space wrap size={4}>
                        {(record.required_app_permissions || []).map((p) => (
                          <Tag key={p} color="purple" style={{ marginInlineEnd: 0 }}>
                            {p}
                          </Tag>
                        ))}
                      </Space>
                    ) : null}
                  </Space>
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
                      fixed: "right" as const,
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
                                required_app_permissions: record.required_app_permissions || [],
                                required_audience: record.required_audience || undefined,
                                allowed_token_types: record.allowed_token_types || "any",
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
        )}
      </Card>
              </div>
            ),
          },
          {
            key: "api-resources",
            label: t("admin.apiResourcesTab"),
            children: (
              <APIResourcesTab
                apiPrefix={apiPrefix}
                scopes={loadedScopes}
                canWrite={canWrite}
                onResourcesChange={setApiResources}
              />
            ),
          },
        ]}
      />

      <GatewayPolicyDrawer
        open={drawerOpen}
        editingPolicy={editingPolicy}
        submitting={savingPolicy}
        scopes={loadedScopes}
        apiResources={apiResources}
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
        proxyMode={
          config.proxy_mode === "traefik_caddy" ? "traefik_caddy" : "nginx"
        }
        scopes={loadedScopes}
        apiPrefix={apiPrefix}
        verifyPath={verifyPath}
        onClose={() => setIntegrationModalOpen(false)}
      />

      <Modal
        open={Boolean(generatedSecret)}
        title={t("admin.gatewayGeneratedSecretModalTitle")}
        width={isMobile ? "calc(100vw - 24px)" : 520}
        onCancel={() => setGeneratedSecret("")}
        destroyOnHidden
        footer={[
          <Button
            key="copy"
            type="primary"
            icon={<CopyOutlined />}
            onClick={() => void handleCopyGeneratedSecret()}
          >
            {t("admin.gatewayCopySecret")}
          </Button>,
          <Button key="close" onClick={() => setGeneratedSecret("")}>
            {t("admin.gatewayCloseModal")}
          </Button>,
        ]}
      >
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Alert
            type="warning"
            showIcon
            message={t("admin.gatewayGeneratedSecretOneTimeNotice")}
          />
          <Input.TextArea
            value={generatedSecret}
            readOnly
            autoSize={{ minRows: 2, maxRows: 3 }}
          />
        </Space>
      </Modal>
    </div>
  );
}
