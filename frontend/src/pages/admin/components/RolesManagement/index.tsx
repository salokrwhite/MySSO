import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Form,
  Popconfirm,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../../api/client";
import {
  formatBuiltinRoleDescription,
  formatBuiltinRoleLabel,
  formatPermissionLabel,
} from "../../../../utils/roleDisplay";
import { formatOrgApiError } from "../../../../utils/orgErrorMessage";
import type {
  PermissionMetaItem,
  RBACRoleItem,
  RoleBindingItem,
} from "../../../org/types";
import { AdminRoleModals } from "./AdminRoleModals";

export function RolesManagement() {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [roles, setRoles] = useState<RBACRoleItem[]>([]);
  const [bindings, setBindings] = useState<RoleBindingItem[]>([]);
  const [catalog, setCatalog] = useState<PermissionMetaItem[]>([]);
  const [users, setUsers] = useState<
    Array<{ id: string; email: string; display_name?: string }>
  >([]);
  const [loading, setLoading] = useState(false);

  const [roleModalOpen, setRoleModalOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<RBACRoleItem | null>(null);
  const [bindModalOpen, setBindModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const [roleForm] = Form.useForm();
  const [bindForm] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [rRes, bRes, cRes, uRes] = await Promise.all([
        api<{ items: RBACRoleItem[] }>("/admin/roles"),
        api<{ items: RoleBindingItem[] }>("/admin/role-bindings"),
        api<{ items: PermissionMetaItem[] }>("/admin/permissions"),
        api<{
          items: Array<{ id: string; email: string; display_name?: string }>;
        }>("/admin/users?page=1&page_size=200").catch(() => ({ items: [] })),
      ]);
      setRoles(rRes.items || []);
      setBindings(bRes.items || []);
      setCatalog(cRes.items || []);
      setUsers(uRes.items || []);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, t]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 16,
          flexWrap: "wrap",
          gap: 12,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("adminNav.roles")}
        </Typography.Title>
        <Space wrap>
          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void load()}
          >
            {t("orgWorkspace.refresh", { defaultValue: "刷新" })}
          </Button>
          <Button onClick={() => setBindModalOpen(true)}>
            {t("orgWorkspace.bindRole")}
          </Button>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditingRole(null);
              roleForm.setFieldsValue({ permissions: [] });
              setRoleModalOpen(true);
            }}
          >
            {t("orgWorkspace.createRole")}
          </Button>
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: "roles",
            label: t("orgWorkspace.rolesListTab"),
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={roles}
                pagination={false}
                columns={[
                  {
                    title: t("orgWorkspace.roleName"),
                    render: (_, r) => (
                      <Space>
                        <Typography.Text strong>
                          {formatBuiltinRoleLabel(t, r.code, r.name)}
                        </Typography.Text>
                        {r.is_builtin ? (
                          <Tag color="blue">{t("orgWorkspace.builtin")}</Tag>
                        ) : null}
                      </Space>
                    ),
                  },
                  { title: t("orgWorkspace.roleCode"), dataIndex: "code" },
                  {
                    title: t("orgWorkspace.permissions"),
                    render: (_, r) => (
                      <Space wrap size={4}>
                        {(r.permissions || []).slice(0, 6).map((p) => (
                          <Tag key={p}>{formatPermissionLabel(t, p)}</Tag>
                        ))}
                        {(r.permissions || []).length > 6 ? (
                          <Tag>+{(r.permissions || []).length - 6}</Tag>
                        ) : null}
                      </Space>
                    ),
                  },
                  {
                    title: t("orgWorkspace.actionsColumn"),
                    width: 200,
                    render: (_, r) =>
                      r.code === "platform_super_admin" ? null : (
                        <Space size={8}>
                          <Button
                            onClick={() => {
                              setEditingRole(r);
                              roleForm.setFieldsValue({
                                code: r.code,
                                name: formatBuiltinRoleLabel(t, r.code, r.name),
                                description: formatBuiltinRoleDescription(
                                  t,
                                  r.code,
                                  r.description,
                                ),
                                permissions: r.permissions,
                              });
                              setRoleModalOpen(true);
                            }}
                          >
                            {t("common.edit")}
                          </Button>
                          {!r.is_builtin ? (
                            <Popconfirm
                              title={t("orgWorkspace.deleteRoleConfirm")}
                              onConfirm={() =>
                                void api(`/admin/roles/${r.id}`, {
                                  method: "DELETE",
                                }).then(() => load())
                              }
                            >
                              <Button danger>
                                {t("orgWorkspace.delete")}
                              </Button>
                            </Popconfirm>
                          ) : null}
                        </Space>
                      ),
                  },
                ]}
              />
            ),
          },
          {
            key: "bindings",
            label: `${t("orgWorkspace.roleBindingsTab")} (${bindings.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={bindings}
                pagination={false}
                columns={[
                  {
                    title: t("orgWorkspace.subjectTarget"),
                    render: (_, r) => r.subject_name || r.subject_id,
                  },
                  {
                    title: t("orgWorkspace.roleName"),
                    render: (_, r) => (
                      <Tag color="geekblue">
                        {formatBuiltinRoleLabel(t, r.role_code, r.role_name)}
                      </Tag>
                    ),
                  },
                  {
                    title: t("orgWorkspace.actionsColumn"),
                    width: 140,
                    render: (_, r) => (
                      <Popconfirm
                        title={t("orgWorkspace.unbindConfirm")}
                        onConfirm={() =>
                          void api(`/admin/role-bindings/${r.id}`, {
                            method: "DELETE",
                          })
                            .then(() => load())
                            .catch((e) =>
                              messageApi.error(
                                formatOrgApiError(t, e, t("common.loadingFailed")),
                              ),
                            )
                        }
                      >
                        <Button danger>
                          {t("orgWorkspace.unbind")}
                        </Button>
                      </Popconfirm>
                    ),
                  },
                ]}
              />
            ),
          },
        ]}
      />

      <AdminRoleModals
        roles={roles}
        catalog={catalog}
        users={users}
        editingRole={editingRole}
        roleModalOpen={roleModalOpen}
        bindModalOpen={bindModalOpen}
        submitting={submitting}
        roleForm={roleForm}
        bindForm={bindForm}
        onCloseRoleModal={() => {
          setRoleModalOpen(false);
          setEditingRole(null);
        }}
        onCloseBindModal={() => setBindModalOpen(false)}
        onSubmitRole={async (values) => {
          setSubmitting(true);
          try {
            if (editingRole) {
              await api(`/admin/roles/${editingRole.id}`, {
                method: "PUT",
                body: JSON.stringify(values),
              });
            } else {
              await api("/admin/roles", {
                method: "POST",
                body: JSON.stringify(values),
              });
            }
            messageApi.success(t("orgWorkspace.saved"));
            setRoleModalOpen(false);
            setEditingRole(null);
            roleForm.resetFields();
            await load();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitBind={async (values) => {
          setSubmitting(true);
          try {
            await api("/admin/role-bindings", {
              method: "POST",
              body: JSON.stringify(values),
            });
            messageApi.success(t("orgWorkspace.saved"));
            setBindModalOpen(false);
            bindForm.resetFields();
            await load();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
      />
    </Card>
  );
}
