import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  SafetyOutlined,
} from "@ant-design/icons";
import {
  Button,
  Drawer,
  Empty,
  Form,
  Grid,
  Input,
  Popconfirm,
  Space,
  Switch,
  Table,
  Tag,
  Tree,
  Typography,
  message,
} from "antd";
import type { DataNode } from "antd/es/tree";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type { AppResourceNode, AppRoleItem } from "./types";

type AppRolesTabProps = {
  apiBase: string;
  canWrite: boolean;
  resourceTree: AppResourceNode[];
  onRolesChange?: (roles: AppRoleItem[]) => void;
};

type RoleFormValues = {
  code: string;
  name: string;
  description?: string;
  enabled: boolean;
};

function toTreeData(nodes: AppResourceNode[]): DataNode[] {
  return nodes.map((node) => ({
    key: node.id,
    title: `${node.name} (${node.code})`,
    children: node.children ? toTreeData(node.children) : undefined,
  }));
}

export function AppRolesTab({
  apiBase,
  canWrite,
  resourceTree,
  onRolesChange,
}: AppRolesTabProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();

  const [roles, setRoles] = useState<AppRoleItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<AppRoleItem | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm<RoleFormValues>();

  const [assignRole, setAssignRole] = useState<AppRoleItem | null>(null);
  const [checkedResourceIds, setCheckedResourceIds] = useState<string[]>([]);
  const [savingAssign, setSavingAssign] = useState(false);

  const treeData = useMemo(() => toTreeData(resourceTree), [resourceTree]);
  const onRolesChangeRef = useRef(onRolesChange);
  onRolesChangeRef.current = onRolesChange;

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api<{ items: AppRoleItem[] }>(`${apiBase}/roles`);
      const next = res.items || [];
      setRoles(next);
      onRolesChangeRef.current?.(next);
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

  function openCreate() {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({
      code: "",
      name: "",
      description: "",
      enabled: true,
    });
    setDrawerOpen(true);
  }

  function openEdit(record: AppRoleItem) {
    setEditing(record);
    form.setFieldsValue({
      code: record.code,
      name: record.name,
      description: record.description || "",
      enabled: record.enabled !== false,
    });
    setDrawerOpen(true);
  }

  async function handleSubmit(values: RoleFormValues) {
    setSubmitting(true);
    try {
      const payload = {
        code: values.code.trim(),
        name: values.name.trim(),
        description: values.description?.trim() || "",
        enabled: values.enabled !== false,
      };
      if (editing) {
        await api(`${apiBase}/roles/${encodeURIComponent(editing.id)}`, {
          method: "PUT",
          body: JSON.stringify(payload),
        });
      } else {
        await api(`${apiBase}/roles`, {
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
      await api(`${apiBase}/roles/${encodeURIComponent(id)}`, {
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

  function openAssignDrawer(role: AppRoleItem) {
    setAssignRole(role);
    setCheckedResourceIds(role.resource_ids || []);
  }

  async function handleSaveAssign() {
    if (!assignRole) return;
    setSavingAssign(true);
    try {
      await api(
        `${apiBase}/roles/${encodeURIComponent(assignRole.id)}/resources`,
        {
          method: "PUT",
          body: JSON.stringify({ resource_ids: checkedResourceIds }),
        },
      );
      messageApi.success(t("appPermCenter.saved"));
      setAssignRole(null);
      await load();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("appPermCenter.saveFailed"),
      );
    } finally {
      setSavingAssign(false);
    }
  }

  const columns: ColumnsType<AppRoleItem> = [
    {
      title: t("appPermCenter.roleName"),
      dataIndex: "name",
      key: "name",
      width: 200,
      render: (val: string, record) => (
        <div>
          <Typography.Text strong>{val}</Typography.Text>
          {record.description ? (
            <div>
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {record.description}
              </Typography.Text>
            </div>
          ) : null}
        </div>
      ),
    },
    {
      title: t("appPermCenter.roleCode"),
      dataIndex: "code",
      key: "code",
      width: 160,
      render: (val: string) => <Typography.Text code>{val}</Typography.Text>,
    },
    {
      title: t("appPermCenter.resourceCount"),
      key: "resource_count",
      width: 100,
      render: (_: unknown, record) => (
        <Tag color="blue">{(record.resource_ids || []).length}</Tag>
      ),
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
    {
      title: t("appPermCenter.actions"),
      key: "actions",
      width: 240,
      render: (_: unknown, record) => (
        <Space size={4} wrap>
          <Button
            size="small"
            icon={<SafetyOutlined />}
            onClick={() => openAssignDrawer(record)}
          >
            {t("appPermCenter.assignResources")}
          </Button>
          {canWrite ? (
            <>
              <Button
                size="small"
                icon={<EditOutlined />}
                onClick={() => openEdit(record)}
              >
                {t("appPermCenter.edit")}
              </Button>
              <Popconfirm
                title={t("appPermCenter.confirmDeleteRole")}
                onConfirm={() => void handleDelete(record.id)}
              >
                <Button size="small" danger icon={<DeleteOutlined />} />
              </Popconfirm>
            </>
          ) : null}
        </Space>
      ),
    },
  ];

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
          {t("appPermCenter.rolesHint")}
        </Typography.Text>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>
            {t("appPermCenter.refresh")}
          </Button>
          {canWrite ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
              {t("appPermCenter.createRole")}
            </Button>
          ) : null}
        </Space>
      </div>

      <Table<AppRoleItem>
        rowKey="id"
        size="small"
        loading={loading}
        dataSource={roles}
        columns={columns}
        pagination={false}
        scroll={{ x: 760 }}
      />

      <Drawer
        open={drawerOpen}
        title={
          editing ? t("appPermCenter.editRole") : t("appPermCenter.createRole")
        }
        width={isMobile ? "100%" : 440}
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
            name="name"
            label={t("appPermCenter.roleName")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder={t("appPermCenter.roleNamePlaceholder")} />
          </Form.Item>
          <Form.Item
            name="code"
            label={t("appPermCenter.roleCode")}
            extra={t("appPermCenter.roleCodeHint")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input placeholder="order_manager" />
          </Form.Item>
          <Form.Item name="description" label={t("appPermCenter.description")}>
            <Input.TextArea rows={3} />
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

      <Drawer
        open={Boolean(assignRole)}
        title={
          assignRole
            ? `${t("appPermCenter.assignResources")} - ${assignRole.name}`
            : t("appPermCenter.assignResources")
        }
        width={isMobile ? "100%" : 460}
        destroyOnHidden
        onClose={() => setAssignRole(null)}
        footer={
          canWrite ? (
            <div style={{ display: "flex", justifyContent: "flex-end" }}>
              <Space>
                <Button
                  onClick={() => setAssignRole(null)}
                  disabled={savingAssign}
                >
                  {t("appPermCenter.cancel")}
                </Button>
                <Button
                  type="primary"
                  loading={savingAssign}
                  onClick={() => void handleSaveAssign()}
                >
                  {t("appPermCenter.save")}
                </Button>
              </Space>
            </div>
          ) : null
        }
      >
        {treeData.length === 0 ? (
          <Empty description={t("appPermCenter.noResourcesYet")} />
        ) : (
          <Tree
            checkable
            checkStrictly
            disabled={!canWrite}
            defaultExpandAll
            treeData={treeData}
            checkedKeys={checkedResourceIds}
            onCheck={(checked) => {
              if (Array.isArray(checked)) {
                setCheckedResourceIds(checked.map(String));
              } else {
                setCheckedResourceIds(checked.checked.map(String));
              }
            }}
          />
        )}
      </Drawer>
    </div>
  );
}
