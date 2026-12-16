import { DeleteOutlined, PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Drawer,
  Empty,
  Form,
  Grid,
  Input,
  Popconfirm,
  Select,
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
import type { APIResource, ScopeDefinition } from "../../types";

type APIResourcesTabProps = {
  apiPrefix: string;
  scopes: ScopeDefinition[];
  canWrite: boolean;
  onResourcesChange?: (items: APIResource[]) => void;
};

type APIResourceFormValues = {
  identifier: string;
  name: string;
  description?: string;
  scopes?: string[];
  enabled: boolean;
};

export function APIResourcesTab({
  apiPrefix,
  scopes,
  canWrite,
  onResourcesChange,
}: APIResourcesTabProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<APIResource[]>([]);
  const [loading, setLoading] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<APIResource | null>(null);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm<APIResourceFormValues>();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api<{ items: APIResource[] }>(`${apiPrefix}/api-resources`);
      const next = res.items || [];
      setItems(next);
      onResourcesChange?.(next);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setLoading(false);
    }
  }, [apiPrefix, messageApi, onResourcesChange, t]);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleSubmit(values: APIResourceFormValues) {
    setSaving(true);
    try {
      const targetUrl = editing
        ? `${apiPrefix}/api-resources/${encodeURIComponent(editing.id)}`
        : `${apiPrefix}/api-resources`;
      await api(targetUrl, {
        method: editing ? "PUT" : "POST",
        body: JSON.stringify({
          id: editing?.id || "",
          identifier: values.identifier,
          name: values.name,
          description: values.description || "",
          scopes: values.scopes || [],
          enabled: values.enabled !== false,
        }),
      });
      messageApi.success(t("admin.apiResourceSaved"));
      setDrawerOpen(false);
      setEditing(null);
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(id: string) {
    try {
      await api(`${apiPrefix}/api-resources/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      messageApi.success(t("admin.apiResourceDeleted"));
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.saveFailed"),
      );
    }
  }

  return (
    <>
      {contextHolder}
      <Card
        variant="borderless"
        style={{ borderRadius: 16 }}
        styles={{ body: { padding: isMobile ? 16 : 24 } }}
        title={t("admin.apiResourcesTitle")}
        extra={
          <Space wrap size={8}>
            <Button
              icon={<ReloadOutlined />}
              loading={loading}
              onClick={() => void load()}
            >
              {t("admin.refresh")}
            </Button>
            {canWrite ? (
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditing(null);
                  form.setFieldsValue({
                    identifier: "",
                    name: "",
                    description: "",
                    scopes: [],
                    enabled: true,
                  });
                  setDrawerOpen(true);
                }}
              >
                {t("admin.createApiResource")}
              </Button>
            ) : null}
          </Space>
        }
      >
        <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
          {t("admin.apiResourcesDesc")}
        </Typography.Paragraph>
        {items.length === 0 && !loading ? (
          <Empty description={t("admin.noApiResources")} />
        ) : (
          <Table
            rowKey="id"
            loading={loading}
            dataSource={items}
            scroll={{ x: "max-content" }}
            pagination={false}
            columns={[
              {
                title: t("admin.name"),
                dataIndex: "name",
                render: (v: string, record: APIResource) => (
                  <Space direction="vertical" size={2}>
                    <Typography.Text strong>{v}</Typography.Text>
                    {record.description ? (
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {record.description}
                      </Typography.Text>
                    ) : null}
                  </Space>
                ),
              },
              {
                title: t("admin.apiResourceIdentifier"),
                dataIndex: "identifier",
                render: (v: string) => <Typography.Text code>{v}</Typography.Text>,
              },
              {
                title: "Scopes",
                dataIndex: "scopes",
                render: (list: string[]) =>
                  (list || []).length > 0 ? (
                    <Space wrap size={4}>
                      {list.map((s) => (
                        <Tag key={s} color="blue">
                          {s}
                        </Tag>
                      ))}
                    </Space>
                  ) : (
                    "-"
                  ),
              },
              {
                title: t("admin.status"),
                dataIndex: "enabled",
                width: 100,
                render: (v: boolean) => (
                  <Tag color={v ? "green" : "default"}>
                    {v ? t("admin.on") : t("admin.off")}
                  </Tag>
                ),
              },
              ...(canWrite
                ? [
                    {
                      title: t("admin.actions"),
                      width: 170,
                      render: (_: unknown, record: APIResource) => (
                        <Space size={8}>
                          <Button
                            size="small"
                            onClick={() => {
                              setEditing(record);
                              form.setFieldsValue({
                                identifier: record.identifier,
                                name: record.name,
                                description: record.description || "",
                                scopes: record.scopes || [],
                                enabled: record.enabled !== false,
                              });
                              setDrawerOpen(true);
                            }}
                          >
                            {t("admin.edit")}
                          </Button>
                          <Popconfirm
                            title={t("admin.deleteApiResourceConfirm")}
                            onConfirm={() => void handleDelete(record.id)}
                          >
                            <Button
                              size="small"
                              danger
                              icon={<DeleteOutlined />}
                            >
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

      <Drawer
        open={drawerOpen}
        title={
          editing ? t("admin.editApiResource") : t("admin.createApiResource")
        }
        placement="right"
        width={isMobile ? "100%" : 500}
        styles={{ wrapper: { maxWidth: "100vw" } }}
        destroyOnHidden
        onClose={() => {
          setDrawerOpen(false);
          setEditing(null);
        }}
        footer={
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button
                disabled={saving}
                onClick={() => {
                  setDrawerOpen(false);
                  setEditing(null);
                }}
              >
                {t("admin.cancel")}
              </Button>
              <Button
                type="primary"
                loading={saving}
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
          onFinish={(v) => void handleSubmit(v)}
        >
          <Form.Item
            name="name"
            label={t("admin.name")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder="Orders API" />
          </Form.Item>
          <Form.Item
            name="identifier"
            label={t("admin.apiResourceIdentifier")}
            extra={t("admin.apiResourceIdentifierHint")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder="https://api.example.com/orders" />
          </Form.Item>
          <Form.Item
            name="scopes"
            label="Scopes"
            extra={t("admin.apiResourceScopesHint")}
          >
            <Select
              mode="tags"
              allowClear
              placeholder="orders:read, orders:write"
              options={scopes.map((s) => ({
                value: s.key,
                label: s.key,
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
    </>
  );
}
