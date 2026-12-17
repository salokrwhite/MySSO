import {
  DeleteOutlined,
  PlusOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Button,
  Card,
  Form,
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
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type {
  AppRoleBindingItem,
  AppRoleBindingSubjectType,
  AppRoleItem,
} from "./types";
import { usePermissionSubjectSearch } from "./usePermissionSubjectSearch";

type AppRoleBindingsTabProps = {
  apiBase: string;
  orgId?: string;
  canWrite: boolean;
  roles: AppRoleItem[];
  rolesLoading?: boolean;
};

type BindingFormValues = {
  role_id: string;
  subject_type: AppRoleBindingSubjectType;
  subject_id: string;
  include_sub_departments?: boolean;
};

const SUBJECT_TYPE_COLORS: Record<AppRoleBindingSubjectType, string> = {
  user: "blue",
  group: "purple",
  department: "cyan",
};

export function AppRoleBindingsTab({
  apiBase,
  orgId,
  canWrite,
  roles,
  rolesLoading = false,
}: AppRoleBindingsTabProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [bindings, setBindings] = useState<AppRoleBindingItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const reqSeqRef = useRef(0);

  const {
    userOptions,
    groupOptions,
    deptOptions,
    searchingUsers,
    searchUsers,
  } = usePermissionSubjectSearch(apiBase, true);

  const [form] = Form.useForm<BindingFormValues>();
  const subjectType =
    Form.useWatch("subject_type", form) || ("user" as AppRoleBindingSubjectType);

  const rolesById = useMemo(
    () => new Map(roles.map((role) => [role.id, role])),
    [roles],
  );

  // Clear selected role_id if that role was deleted in AppRolesTab
  const selectedRoleId = Form.useWatch("role_id", form);
  useEffect(() => {
    if (selectedRoleId && !rolesLoading && roles.length > 0 && !rolesById.has(selectedRoleId)) {
      form.setFieldValue("role_id", undefined);
    }
  }, [form, roles.length, rolesById, rolesLoading, selectedRoleId]);

  const loadBindings = useCallback(async () => {
    const seq = ++reqSeqRef.current;
    setLoading(true);
    try {
      const res = await api<{ items: AppRoleBindingItem[] }>(
        `${apiBase}/role-bindings`,
      );
      if (seq !== reqSeqRef.current) return;
      setBindings(res.items || []);
    } catch (err) {
      if (seq !== reqSeqRef.current) return;
      messageApi.error(
        err instanceof Error ? err.message : t("common.loadingFailed"),
      );
    } finally {
      if (seq === reqSeqRef.current) {
        setLoading(false);
      }
    }
  }, [apiBase, messageApi, t]);

  useEffect(() => {
    void loadBindings();
  }, [loadBindings]);

  // Filter out stale bindings whose role was deleted and reflect live role renames immediately
  const visibleBindings = useMemo(() => {
    if (rolesLoading || roles.length === 0) {
      return bindings;
    }
    return bindings
      .filter((b) => rolesById.has(b.role_id))
      .map((b) => {
        const liveRole = rolesById.get(b.role_id);
        if (!liveRole) return b;
        return {
          ...b,
          role_name: liveRole.name,
          role_code: liveRole.code,
        };
      });
  }, [bindings, roles.length, rolesById, rolesLoading]);

  async function handleAddBinding(values: BindingFormValues) {
    setSubmitting(true);
    try {
      await api(`${apiBase}/role-bindings`, {
        method: "POST",
        body: JSON.stringify({
          role_id: values.role_id,
          subject_type: values.subject_type,
          subject_id: values.subject_id,
          include_sub_departments:
            values.subject_type === "department"
              ? values.include_sub_departments !== false
              : false,
        }),
      });
      messageApi.success(t("appPermCenter.saved"));
      form.setFieldValue("subject_id", undefined);
      await loadBindings();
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
      await api(`${apiBase}/role-bindings/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      messageApi.success(t("appPermCenter.deleted"));
      await loadBindings();
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("appPermCenter.deleteFailed"),
      );
    }
  }

  const subjectTypeLabel = (st: AppRoleBindingSubjectType) => {
    if (st === "group") return t("appPermCenter.subjectGroup");
    if (st === "department") return t("appPermCenter.subjectDepartment");
    return t("appPermCenter.subjectUser");
  };

  const columns: ColumnsType<AppRoleBindingItem> = [
    {
      title: t("appPermCenter.roleName"),
      key: "role",
      width: 200,
      render: (_: unknown, record) => (
        <Space size={6} wrap>
          <Typography.Text strong>
            {record.role_name || record.role_id}
          </Typography.Text>
          {record.role_code ? (
            <Typography.Text code>{record.role_code}</Typography.Text>
          ) : null}
        </Space>
      ),
    },
    {
      title: t("appPermCenter.subjectType"),
      dataIndex: "subject_type",
      key: "subject_type",
      width: 120,
      render: (val: AppRoleBindingSubjectType) => (
        <Tag color={SUBJECT_TYPE_COLORS[val] || "default"}>
          {subjectTypeLabel(val)}
        </Tag>
      ),
    },
    {
      title: t("appPermCenter.subjectTarget"),
      key: "subject",
      width: 260,
      render: (_: unknown, record) => {
        const display = record.subject_name
          ? record.subject_email
            ? `${record.subject_name} (${record.subject_email})`
            : record.subject_name
          : record.subject_email || record.subject_id;
        return (
          <Space size={6} wrap>
            <Typography.Text>{display}</Typography.Text>
            {record.subject_type === "department" &&
            record.include_sub_departments ? (
              <Tag color="cyan">{t("appPermCenter.includeSubDepartments")}</Tag>
            ) : null}
          </Space>
        );
      },
    },
    ...(canWrite
      ? [
          {
            title: t("appPermCenter.actions"),
            key: "actions",
            width: 90,
            render: (_: unknown, record: AppRoleBindingItem) => (
              <Popconfirm
                title={t("appPermCenter.confirmDeleteBinding")}
                onConfirm={() => void handleDelete(record.id)}
              >
                <Button size="small" danger icon={<DeleteOutlined />} />
              </Popconfirm>
            ),
          },
        ]
      : []),
  ];

  const subjectTypeOptions = orgId
    ? [
        { value: "user", label: t("appPermCenter.subjectUser") },
        { value: "group", label: t("appPermCenter.subjectGroup") },
        { value: "department", label: t("appPermCenter.subjectDepartment") },
      ]
    : [{ value: "user", label: t("appPermCenter.subjectUser") }];

  const currentSubjectOptions =
    subjectType === "group"
      ? groupOptions
      : subjectType === "department"
        ? deptOptions
        : userOptions;

  return (
    <div>
      {contextHolder}
      {canWrite ? (
        <Card size="small" style={{ marginBottom: 16 }}>
          <Form
            form={form}
            layout="inline"
            initialValues={{
              subject_type: "user",
              include_sub_departments: true,
            }}
            onFinish={(vals) => void handleAddBinding(vals)}
            style={{
              display: "flex",
              flexWrap: "wrap",
              alignItems: "center",
              gap: 8,
              width: "100%",
            }}
          >
            <Form.Item
              name="role_id"
              style={{
                flex: "1 1 180px",
                minWidth: 160,
                marginInlineEnd: 0,
                marginBottom: 0,
              }}
              rules={[{ required: true, message: t("appPermCenter.selectRole") }]}
            >
              <Select
                style={{ width: "100%" }}
                placeholder={t("appPermCenter.selectRole")}
                loading={rolesLoading}
                options={roles.map((r) => ({
                  value: r.id,
                  label: `${r.name} (${r.code})`,
                }))}
              />
            </Form.Item>
            <Form.Item
              name="subject_type"
              style={{ flex: "0 0 120px", marginInlineEnd: 0, marginBottom: 0 }}
              rules={[{ required: true }]}
            >
              <Select
                style={{ width: "100%" }}
                options={subjectTypeOptions}
                onChange={() => form.setFieldValue("subject_id", undefined)}
              />
            </Form.Item>
            <Form.Item
              name="subject_id"
              style={{
                flex: "1.4 1 220px",
                minWidth: 180,
                marginInlineEnd: 0,
                marginBottom: 0,
              }}
              rules={[
                { required: true, message: t("appPermCenter.selectSubject") },
              ]}
            >
              <Select
                showSearch
                style={{ width: "100%" }}
                placeholder={t("appPermCenter.selectSubject")}
                loading={subjectType === "user" && searchingUsers}
                filterOption={subjectType !== "user"}
                optionFilterProp="label"
                onSearch={subjectType === "user" ? searchUsers : undefined}
                options={currentSubjectOptions}
              />
            </Form.Item>
            {subjectType === "department" && orgId ? (
              <Form.Item
                name="include_sub_departments"
                label={t("appPermCenter.includeSubDepartments")}
                valuePropName="checked"
                style={{ flex: "0 0 auto", marginInlineEnd: 0, marginBottom: 0 }}
              >
                <Switch size="small" />
              </Form.Item>
            ) : null}
            <Form.Item
              style={{ flex: "0 0 auto", marginInlineEnd: 0, marginBottom: 0 }}
            >
              <Button
                type="primary"
                htmlType="submit"
                icon={<PlusOutlined />}
                loading={submitting}
              >
                {t("appPermCenter.addBinding")}
              </Button>
            </Form.Item>
          </Form>
        </Card>
      ) : null}

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 12,
        }}
      >
        <Typography.Text type="secondary">
          {t("appPermCenter.bindingsHint")}
        </Typography.Text>
        <Button
          icon={<ReloadOutlined />}
          onClick={() => void loadBindings()}
          loading={loading}
        >
          {t("appPermCenter.refresh")}
        </Button>
      </div>

      <Table<AppRoleBindingItem>
        rowKey="id"
        size="small"
        loading={loading}
        dataSource={visibleBindings}
        columns={columns}
        pagination={false}
        scroll={{ x: 640 }}
      />
    </div>
  );
}
