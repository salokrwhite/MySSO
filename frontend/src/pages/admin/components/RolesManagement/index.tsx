import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Empty,
  Form,
  Grid,
  List,
  Popconfirm,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useRef, useState } from "react";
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
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [roles, setRoles] = useState<RBACRoleItem[]>([]);
  const [bindings, setBindings] = useState<RoleBindingItem[]>([]);
  const [bindingsTotal, setBindingsTotal] = useState(0);
  const [bindingPage, setBindingPage] = useState(1);
  const [bindingPageSize, setBindingPageSize] = useState(20);
  const [catalog, setCatalog] = useState<PermissionMetaItem[]>([]);
  const [users, setUsers] = useState<
    Array<{ id: string; email: string; display_name?: string }>
  >([]);
  const [searchingUsers, setSearchingUsers] = useState(false);
  const userSearchTimerRef = useRef<number | null>(null);
  const [loading, setLoading] = useState(false);

  const [roleModalOpen, setRoleModalOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<RBACRoleItem | null>(null);
  const [bindModalOpen, setBindModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const [roleForm] = Form.useForm();
  const [bindForm] = Form.useForm();

  const searchUsers = useCallback((kw: string) => {
    if (userSearchTimerRef.current !== null) {
      window.clearTimeout(userSearchTimerRef.current);
    }
    userSearchTimerRef.current = window.setTimeout(() => {
      setSearchingUsers(true);
      const qs = new URLSearchParams({
        page: "1",
        page_size: "20",
      });
      if (kw.trim()) {
        qs.set("email", kw.trim());
      }
      void api<{
        items: Array<{ id: string; email: string; display_name?: string }>;
      }>(`/admin/users?${qs.toString()}`)
        .then((res) => setUsers(res.items || []))
        .catch(() => setUsers([]))
        .finally(() => setSearchingUsers(false));
    }, 300);
  }, []);

  useEffect(() => {
    if (bindModalOpen) {
      searchUsers("");
    }
    return () => {
      if (userSearchTimerRef.current !== null) {
        window.clearTimeout(userSearchTimerRef.current);
      }
    };
  }, [bindModalOpen, searchUsers]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [rRes, bRes, cRes] = await Promise.all([
        api<{ items: RBACRoleItem[] }>("/admin/roles"),
        api<{ items: RoleBindingItem[]; total?: number }>(
          `/admin/role-bindings?page=${bindingPage}&page_size=${bindingPageSize}`,
        ),
        api<{ items: PermissionMetaItem[] }>("/admin/permissions"),
      ]);
      const bindingItems = bRes.items || [];
      setRoles(rRes.items || []);
      setBindings(bindingItems);
      setBindingsTotal(
        typeof bRes.total === "number" ? bRes.total : bindingItems.length,
      );
      setCatalog(cRes.items || []);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [bindingPage, bindingPageSize, messageApi, t]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <Card
      variant="borderless"
      style={{ borderRadius: 16 }}
      styles={{ body: { padding: isMobile ? 16 : 24 } }}
    >
      {contextHolder}
      <div
        style={{
          display: "flex",
          flexDirection: isMobile ? "column" : "row",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          marginBottom: 16,
          flexWrap: "wrap",
          gap: 12,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("adminNav.roles")}
        </Typography.Title>
        <Space
          wrap
          size={8}
          style={{
            width: isMobile ? "100%" : undefined,
            justifyContent: isMobile ? "flex-end" : undefined,
          }}
        >
          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void load()}
          >
            {t("orgWorkspace.refresh")}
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
            children: isMobile ? (
              <List
                loading={loading}
                dataSource={roles}
                locale={{ emptyText: <Empty /> }}
                renderItem={(r) => (
                  <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                    <Card
                      size="small"
                      style={{
                        width: "100%",
                        borderRadius: 12,
                        border: "1px solid rgba(18, 38, 58, 0.08)",
                      }}
                    >
                      <Space direction="vertical" size={8} style={{ width: "100%" }}>
                        <div
                          style={{
                            display: "flex",
                            justifyContent: "space-between",
                            alignItems: "flex-start",
                            gap: 8,
                          }}
                        >
                          <div style={{ minWidth: 0 }}>
                            <Space size={6} wrap>
                              <Typography.Text strong>
                                {formatBuiltinRoleLabel(t, r.code, r.name)}
                              </Typography.Text>
                              {r.is_builtin ? (
                                <Tag color="blue" style={{ marginInlineEnd: 0 }}>
                                  {t("orgWorkspace.builtin")}
                                </Tag>
                              ) : null}
                            </Space>
                            <div>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {r.code}
                              </Typography.Text>
                            </div>
                          </div>
                        </div>
                        <Space wrap size={[4, 4]}>
                          {(r.permissions || []).slice(0, 6).map((p) => (
                            <Tag key={p} style={{ marginInlineEnd: 0 }}>
                              {formatPermissionLabel(t, p)}
                            </Tag>
                          ))}
                          {(r.permissions || []).length > 6 ? (
                            <Tag style={{ marginInlineEnd: 0 }}>
                              +{(r.permissions || []).length - 6}
                            </Tag>
                          ) : null}
                        </Space>
                        {r.code !== "platform_super_admin" ? (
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
                                  })
                                    .then(() => load())
                                    .catch((e) =>
                                      messageApi.error(
                                        formatOrgApiError(t, e, t("common.loadingFailed")),
                                      ),
                                    )
                                }
                              >
                                <Button size="small" danger>
                                  {t("orgWorkspace.delete")}
                                </Button>
                              </Popconfirm>
                            ) : null}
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
                dataSource={roles}
                scroll={{ x: 760 }}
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
            label: `${t("orgWorkspace.roleBindingsTab")} (${bindingsTotal})`,
            children: isMobile ? (
              <List
                loading={loading}
                dataSource={bindings}
                locale={{ emptyText: <Empty /> }}
                pagination={{
                  current: bindingPage,
                  pageSize: bindingPageSize,
                  total: bindingsTotal,
                  simple: true,
                  onChange: (nextPage) => setBindingPage(nextPage),
                }}
                renderItem={(r) => (
                  <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                    <Card
                      size="small"
                      style={{
                        width: "100%",
                        borderRadius: 12,
                        border: "1px solid rgba(18, 38, 58, 0.08)",
                      }}
                    >
                      <div
                        style={{
                          display: "flex",
                          justifyContent: "space-between",
                          alignItems: "center",
                          gap: 10,
                          flexWrap: "wrap",
                        }}
                      >
                        <Space direction="vertical" size={4} style={{ minWidth: 0, flex: "1 1 160px" }}>
                          <Typography.Text strong style={{ wordBreak: "break-all" }}>
                            {r.subject_name || r.subject_id}
                          </Typography.Text>
                          <div>
                            <Tag color="geekblue" style={{ marginInlineEnd: 0 }}>
                              {formatBuiltinRoleLabel(t, r.role_code, r.role_name)}
                            </Tag>
                          </div>
                        </Space>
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
                          <Button size="small" danger>
                            {t("orgWorkspace.unbind")}
                          </Button>
                        </Popconfirm>
                      </div>
                    </Card>
                  </List.Item>
                )}
              />
            ) : (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={bindings}
                scroll={{ x: 560 }}
                pagination={{
                  current: bindingPage,
                  pageSize: bindingPageSize,
                  total: bindingsTotal,
                  showSizeChanger: true,
                  pageSizeOptions: ["10", "20", "50", "100"],
                  onChange: (nextPage, nextSize) => {
                    if (nextSize !== bindingPageSize) {
                      setBindingPage(1);
                      setBindingPageSize(nextSize);
                    } else {
                      setBindingPage(nextPage);
                    }
                  },
                }}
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
        searchingUsers={searchingUsers}
        onSearchUsers={searchUsers}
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
