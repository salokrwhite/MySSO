import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Button,
  Drawer,
  Form,
  Grid,
  Input,
  InputNumber,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type {
  AppResourceItem,
  AppResourceNode,
  AppResourceType,
} from "./types";

type AppResourcesTabProps = {
  apiBase: string;
  canWrite: boolean;
  onResourcesChange?: (items: AppResourceItem[], tree: AppResourceNode[]) => void;
};

type ResourceFormValues = {
  parent_id?: string;
  code: string;
  name: string;
  type: AppResourceType;
  path?: string;
  http_method?: string;
  description?: string;
  sort_order: number;
  enabled: boolean;
};

const TYPE_COLORS: Record<AppResourceType, string> = {
  menu: "blue",
  button: "purple",
  api: "geekblue",
};

const HTTP_METHODS = ["", "GET", "POST", "PUT", "PATCH", "DELETE", "ANY"];

export function AppResourcesTab({
  apiBase,
  canWrite,
  onResourcesChange,
}: AppResourcesTabProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();

  const [items, setItems] = useState<AppResourceItem[]>([]);
  const [tree, setTree] = useState<AppResourceNode[]>([]);
  const [loading, setLoading] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<AppResourceItem | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm<ResourceFormValues>();
  const watchedType = Form.useWatch("type", form);
  const onResourcesChangeRef = useRef(onResourcesChange);
  onResourcesChangeRef.current = onResourcesChange;

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api<{
        items: AppResourceItem[];
        tree: AppResourceNode[];
      }>(`${apiBase}/resources`);
      const nextItems = res.items || [];
      const nextTree = res.tree || [];
      setItems(nextItems);
      setTree(nextTree);
      onResourcesChangeRef.current?.(nextItems, nextTree);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("common.loadingFailed"),
      );
    } finally {
      setLoading(false);
    }
  }, [apiBase, messageApi, t]);

  useEffect(() => {
    void load();
  }, [load]);

  function openCreate(parentId = "") {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({
      parent_id: parentId || undefined,
      code: "",
      name: "",
      type: "menu",
      path: "",
      http_method: "",
      description: "",
      sort_order: 0,
      enabled: true,
    });
    setDrawerOpen(true);
  }

  function openEdit(record: AppResourceItem) {
    setEditing(record);
    form.setFieldsValue({
      parent_id: record.parent_id || undefined,
      code: record.code,
      name: record.name,
      type: record.type,
      path: record.path || "",
      http_method: record.http_method || "",
      description: record.description || "",
      sort_order: record.sort_order || 0,
      enabled: record.enabled !== false,
    });
    setDrawerOpen(true);
  }

  async function handleSubmit(values: ResourceFormValues) {
    setSubmitting(true);
    try {
      const payload = {
        parent_id: values.parent_id || "",
        code: values.code.trim(),
        name: values.name.trim(),
        type: values.type,
        path: values.path?.trim() || "",
        http_method: values.http_method?.trim() || "",
        description: values.description?.trim() || "",
        sort_order: Number(values.sort_order) || 0,
        enabled: values.enabled !== false,
      };
      if (editing) {
        await api(`${apiBase}/resources/${encodeURIComponent(editing.id)}`, {
          method: "PUT",
          body: JSON.stringify(payload),
        });
      } else {
        await api(`${apiBase}/resources`, {
          method: "POST",
          body: JSON.stringify(payload),
        });
      }
      messageApi.success(t("appPermCenter.saved"));
      setDrawerOpen(false);
      setEditing(null);
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("appPermCenter.saveFailed"),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(id: string) {
    try {
      await api(`${apiBase}/resources/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      messageApi.success(t("appPermCenter.deleted"));
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("appPermCenter.deleteFailed"),
      );
    }
  }

  const typeLabel = (type: AppResourceType) => {
    if (type === "menu") return t("appPermCenter.typeMenu");
    if (type === "button") return t("appPermCenter.typeButton");
    return t("appPermCenter.typeApi");
  };

  const columns: ColumnsType<AppResourceNode> = [
    {
      title: t("appPermCenter.resourceName"),
      dataIndex: "name",
      key: "name",
      width: 220,
      render: (val: string, record) => (
        <Space size={6} wrap>
          <Typography.Text strong>{val}</Typography.Text>
          <Tag color={TYPE_COLORS[record.type] || "default"}>
            {typeLabel(record.type)}
          </Tag>
        </Space>
      ),
    },
    {
      title: t("appPermCenter.resourceCode"),
      dataIndex: "code",
      key: "code",
      width: 200,
      render: (val: string) => <Typography.Text code>{val}</Typography.Text>,
    },
    {
      title: t("appPermCenter.resourcePathMethod"),
      key: "path",
      width: 220,
      render: (_: unknown, record) =>
        record.path || record.http_method ? (
          <Space size={4} wrap>
            {record.http_method ? <Tag>{record.http_method}</Tag> : null}
            {record.path ? (
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {record.path}
              </Typography.Text>
            ) : null}
          </Space>
        ) : (
          "-"
        ),
    },
    {
      title: t("appPermCenter.sortOrder"),
      dataIndex: "sort_order",
      key: "sort_order",
      width: 80,
    },
    {
      title: t("appPermCenter.status"),
      dataIndex: "enabled",
      key: "enabled",
      width: 90,
      render: (enabled: boolean) => (
        <Tag color={enabled ? "green" : "default"}>
          {enabled ? t("appPermCenter.enabled") : t("appPermCenter.disabled")}
        </Tag>
      ),
    },
    ...(canWrite
      ? [
          {
            title: t("appPermCenter.actions"),
            key: "actions",
            width: 210,
            render: (_: unknown, record: AppResourceNode) => (
              <Space size={4} wrap>
                <Button
                  size="small"
                  icon={<PlusOutlined />}
                  onClick={() => openCreate(record.id)}
                >
                  {t("appPermCenter.addChild")}
                </Button>
                <Button
                  size="small"
                  icon={<EditOutlined />}
                  onClick={() => openEdit(record)}
                >
                  {t("appPermCenter.edit")}
                </Button>
                <Popconfirm
                  title={t("appPermCenter.confirmDeleteResource")}
                  onConfirm={() => void handleDelete(record.id)}
                >
                  <Button size="small" danger icon={<DeleteOutlined />} />
                </Popconfirm>
              </Space>
            ),
          },
        ]
      : []),
  ];

  const parentOptions = items
    .filter((item) => !editing || item.id !== editing.id)
    .map((item) => ({
      value: item.id,
      label: `${item.name} (${item.code})`,
    }));

  return (
    <div>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 12,
          gap: 8,
          flexWrap: "wrap",
        }}
      >
        <Typography.Text type="secondary">
          {t("appPermCenter.resourcesHint")}
        </Typography.Text>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>
            {t("appPermCenter.refresh")}
          </Button>
          {canWrite ? (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => openCreate("")}
            >
              {t("appPermCenter.createResource")}
            </Button>
          ) : null}
        </Space>
      </div>

      <Table<AppResourceNode>
        rowKey="id"
        size="small"
        loading={loading}
        dataSource={tree}
        columns={columns}
        pagination={false}
        scroll={{ x: 820 }}
        expandable={{ defaultExpandAllRows: true }}
      />

      <Drawer
        open={drawerOpen}
        title={
          editing
            ? t("appPermCenter.editResource")
            : t("appPermCenter.createResource")
        }
        width={isMobile ? "100%" : 460}
        destroyOnHidden
        onClose={() => {
          setDrawerOpen(false);
          setEditing(null);
        }}
        footer={
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button onClick={() => setDrawerOpen(false)} disabled={submitting}>
                {t("appPermCenter.cancel")}
              </Button>
              <Button
                type="primary"
                loading={submitting}
                onClick={() => form.submit()}
              >
                {t("appPermCenter.save")}
              </Button>
            </Space>
          </div>
        }
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(vals) => void handleSubmit(vals)}
        >
          <Form.Item
            name="parent_id"
            label={t("appPermCenter.parentResource")}
          >
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder={t("appPermCenter.topLevelPlaceholder")}
              options={parentOptions}
            />
          </Form.Item>
          <Form.Item
            name="name"
            label={t("appPermCenter.resourceName")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder={t("appPermCenter.resourceNamePlaceholder")} />
          </Form.Item>
          <Form.Item
            name="code"
            label={t("appPermCenter.resourceCode")}
            extra={t("appPermCenter.resourceCodeHint")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder="order:list" />
          </Form.Item>
          <Form.Item
            name="type"
            label={t("appPermCenter.resourceType")}
            rules={[{ required: true }]}
          >
            <Select
              options={[
                { value: "menu", label: t("appPermCenter.typeMenu") },
                { value: "button", label: t("appPermCenter.typeButton") },
                { value: "api", label: t("appPermCenter.typeApi") },
              ]}
            />
          </Form.Item>
          {watchedType === "api" ? (
            <Form.Item name="http_method" label={t("appPermCenter.httpMethod")}>
              <Select
                allowClear
                options={HTTP_METHODS.filter(Boolean).map((m) => ({
                  value: m,
                  label: m,
                }))}
              />
            </Form.Item>
          ) : null}
          <Form.Item name="path" label={t("appPermCenter.resourcePath")}>
            <Input placeholder="/orders or /api/v1/orders" />
          </Form.Item>
          <Form.Item name="description" label={t("appPermCenter.description")}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item name="sort_order" label={t("appPermCenter.sortOrder")}>
            <InputNumber style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item
            name="enabled"
            label={t("appPermCenter.status")}
            valuePropName="checked"
          >
            <Switch
              checkedChildren={t("appPermCenter.enabled")}
              unCheckedChildren={t("appPermCenter.disabled")}
            />
          </Form.Item>
        </Form>
      </Drawer>
    </div>
  );
}
