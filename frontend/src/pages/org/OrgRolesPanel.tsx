import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Empty,
  Form,
  Grid,
  Input,
  List,
  Popconfirm,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { OrgRoleModals } from "./OrgRoleModals";
import { orgApi } from "./services/orgApi";
import {
  formatBuiltinRoleDescription,
  formatBuiltinRoleLabel,
  formatPermissionLabel,
} from "../../utils/roleDisplay";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import type {
  OrgDepartmentItem,
  OrgGroupItem,
  OrgMemberItem,
  PermissionMetaItem,
  RBACRoleItem,
  RoleBindingItem,
} from "./types";

type OrgRolesPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgRolesPanel({ orgId, canWrite }: OrgRolesPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [roles, setRoles] = useState<RBACRoleItem[]>([]);
  const [bindings, setBindings] = useState<RoleBindingItem[]>([]);
  const [catalog, setCatalog] = useState<PermissionMetaItem[]>([]);
  const [members, setMembers] = useState<OrgMemberItem[]>([]);
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [departments, setDepartments] = useState<OrgDepartmentItem[]>([]);
  const [loading, setLoading] = useState(false);

  const [roleModalOpen, setRoleModalOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<RBACRoleItem | null>(null);
  const [bindModalOpen, setBindModalOpen] = useState(false);
  const [bindSubjectType, setBindSubjectType] = useState<
    "user" | "group" | "department"
  >("user");
  const [subjectSearching, setSubjectSearching] = useState(false);
  const [bindingSearch, setBindingSearch] = useState("");
  const [bindingTypeFilter, setBindingTypeFilter] = useState<string>("");
  const [submitting, setSubmitting] = useState(false);
  const searchTimerRef = useRef<number | null>(null);

  const [roleForm] = Form.useForm();
  const [bindForm] = Form.useForm();

  const searchSubjectUsers = useCallback(
    async (kw: string) => {
      setSubjectSearching(true);
      try {
        const res = await orgApi.listMembers(orgId, 1, 20, kw.trim());
        setMembers(res.items || []);
      } catch {
        // ignore transient search errors
      } finally {
        setSubjectSearching(false);
      }
    },
    [orgId],
  );

  const handleDebouncedUserSearch = useCallback(
    (kw: string) => {
      if (searchTimerRef.current) {
        window.clearTimeout(searchTimerRef.current);
      }
      searchTimerRef.current = window.setTimeout(() => {
        void searchSubjectUsers(kw);
      }, 280);
    },
    [searchSubjectUsers],
  );

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [rRes, bRes, cRes, gRes, dRes] = await Promise.all([
        orgApi.listRoles(orgId),
        orgApi.listRoleBindings(orgId),
        orgApi.listPermissionCatalog(orgId),
        orgApi.listGroups(orgId).catch(() => ({ items: [] })),
        orgApi.listDepartments(orgId).catch(() => ({ items: [] })),
      ]);
      setRoles(rRes.items || []);
      setBindings(bRes.items || []);
      setCatalog(cRes.items || []);
      setGroups(gRes.items || []);
      setDepartments(dRes.items || []);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (bindModalOpen && bindSubjectType === "user") {
      void searchSubjectUsers("");
    }
  }, [bindModalOpen, bindSubjectType, searchSubjectUsers]);

  const filteredBindings = useMemo(() => {
    const kw = bindingSearch.trim().toLowerCase();
    return bindings.filter((b) => {
      if (bindingTypeFilter && b.subject_type !== bindingTypeFilter) {
        return false;
      }
      if (!kw) return true;
      return (
        (b.subject_name || "").toLowerCase().includes(kw) ||
        (b.subject_id || "").toLowerCase().includes(kw) ||
        (b.role_name || "").toLowerCase().includes(kw) ||
        (b.role_code || "").toLowerCase().includes(kw)
      );
    });
  }, [bindingSearch, bindingTypeFilter, bindings]);

  const subjectOptions =
    bindSubjectType === "user"
      ? members.map((m) => ({
          value: m.user_id,
          label: m.display_name
            ? `${m.display_name} (${m.email})`
            : m.email || m.user_id,
        }))
      : bindSubjectType === "group"
        ? groups.map((g) => ({ value: g.id, label: g.name }))
        : departments.map((d) => ({ value: d.id, label: d.name }));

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
          {t("orgWorkspace.rolesTitle")}
        </Typography.Title>
        <Space wrap>
          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void load()}
          >
            {t("orgWorkspace.refresh")}
          </Button>
          {canWrite ? (
            <>
              <Button
                onClick={() => {
                  setBindSubjectType("user");
                  bindForm.setFieldsValue({ subject_type: "user" });
                  setBindModalOpen(true);
                }}
              >
                {t("orgWorkspace.bindRole")}
              </Button>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingRole(null);
                  roleForm.setFieldsValue({ data_scope: "all", permissions: [] });
                  setRoleModalOpen(true);
                }}
              >
                {t("orgWorkspace.createRole")}
              </Button>
            </>
          ) : null}
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: "roles",
            label: t("orgWorkspace.rolesListTab"),
            children: isMobile ? (
              <List<RBACRoleItem>
                loading={loading}
                dataSource={roles}
                locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                pagination={{ pageSize: 20, simple: true, hideOnSinglePage: true }}
                renderItem={(r) => (
                  <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                    <Card size="small" style={{ width: "100%" }}>
                      <Space direction="vertical" size={8} style={{ width: "100%" }}>
                        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8, flexWrap: "wrap" }}>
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
                          <Typography.Text type="secondary" code style={{ fontSize: 12 }}>
                            {r.code}
                          </Typography.Text>
                        </div>
                        <Space wrap size={[4, 4]}>
                          {(r.permissions || []).slice(0, 6).map((p) => (
                            <Tag key={p} style={{ marginInlineEnd: 0 }}>
                              {formatPermissionLabel(t, p)}
                            </Tag>
                          ))}
                          {(r.permissions || []).length > 6 ? (
                            <Tag style={{ marginInlineEnd: 0 }}>+{(r.permissions || []).length - 6}</Tag>
                          ) : null}
                        </Space>
                        {canWrite && r.code !== "org_owner" ? (
                          <Space size={8} wrap>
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
                                  data_scope: r.data_scope,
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
                                  void orgApi
                                    .deleteRole(orgId, r.id)
                                    .then(() => load())
                                }
                              >
                                <Button size="small" danger>
                                  {t("orgWorkspace.delete")}
                                </Button>
                              </Popconfirm>
                            ) : null}
                          </Space>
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
                scroll={{ x: "max-content" }}
                pagination={{ pageSize: 20, showSizeChanger: true, hideOnSinglePage: true }}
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
                  ...(canWrite
                    ? [
                        {
                          title: t("orgWorkspace.actionsColumn"),
                          width: 200,
                          render: (_: unknown, r: RBACRoleItem) =>
                            r.code === "org_owner" ? null : (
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
                                      data_scope: r.data_scope,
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
                                      void orgApi
                                        .deleteRole(orgId, r.id)
                                        .then(() => load())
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
                      ]
                    : []),
                ]}
              />
            ),
          },
          {
            key: "bindings",
            label: `${t("orgWorkspace.roleBindingsTab")} (${bindings.length})`,
            children: (
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Space
                  direction={isMobile ? "vertical" : "horizontal"}
                  wrap={!isMobile}
                  size={isMobile ? 10 : 8}
                  style={{ width: isMobile ? "100%" : undefined }}
                >
                  <Input
                    allowClear
                    placeholder={t("orgWorkspace.searchBindingsPlaceholder")}
                    value={bindingSearch}
                    onChange={(e) => setBindingSearch(e.target.value)}
                    style={{ width: isMobile ? "100%" : 240 }}
                  />
                  <Select
                    allowClear
                    placeholder={t("orgWorkspace.subjectType")}
                    value={bindingTypeFilter || undefined}
                    onChange={(v) => setBindingTypeFilter(v || "")}
                    style={{ width: isMobile ? "100%" : 160 }}
                    options={[
                      { value: "user", label: t("orgWorkspace.subjectUser") },
                      { value: "group", label: t("orgWorkspace.subjectGroup") },
                      {
                        value: "department",
                        label: t("orgWorkspace.subjectDepartment"),
                      },
                    ]}
                  />
                </Space>
                {isMobile ? (
                  <List<RoleBindingItem>
                    loading={loading}
                    dataSource={filteredBindings}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                    pagination={{ defaultPageSize: 20, simple: true, hideOnSinglePage: true }}
                    renderItem={(r) => (
                      <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                        <Card size="small" style={{ width: "100%" }}>
                          <Space direction="vertical" size={8} style={{ width: "100%" }}>
                            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8, flexWrap: "wrap" }}>
                              <Space size={6} wrap>
                                <Tag
                                  color={
                                    r.subject_type === "department"
                                      ? "purple"
                                      : r.subject_type === "group"
                                        ? "cyan"
                                        : "blue"
                                  }
                                  style={{ marginInlineEnd: 0 }}
                                >
                                  {r.subject_type === "department"
                                    ? t("orgWorkspace.subjectDepartment")
                                    : r.subject_type === "group"
                                      ? t("orgWorkspace.subjectGroup")
                                      : r.subject_type === "user"
                                        ? t("orgWorkspace.subjectUser")
                                        : r.subject_type}
                                </Tag>
                                <Typography.Text strong style={{ wordBreak: "break-all" }}>
                                  {r.subject_name || r.subject_id}
                                </Typography.Text>
                              </Space>
                              <Tag color="geekblue" style={{ marginInlineEnd: 0 }}>
                                {formatBuiltinRoleLabel(t, r.role_code, r.role_name)}
                              </Tag>
                            </div>
                            {canWrite ? (
                              <div>
                                <Popconfirm
                                  title={t("orgWorkspace.unbindConfirm")}
                                  onConfirm={() =>
                                    void orgApi
                                      .deleteRoleBinding(orgId, r.id)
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
                    dataSource={filteredBindings}
                    scroll={{ x: "max-content" }}
                    pagination={{
                      defaultPageSize: 20,
                      showSizeChanger: true,
                      showQuickJumper: true,
                      pageSizeOptions: ["20", "50", "100"],
                      showTotal: (tot) =>
                        t("orgWorkspace.totalMembersCount", { count: tot }),
                    }}
                    columns={[
                      {
                        title: t("orgWorkspace.subjectType"),
                        dataIndex: "subject_type",
                        width: 130,
                        render: (v: string) => (
                          <Tag
                            color={
                              v === "department"
                                ? "purple"
                                : v === "group"
                                  ? "cyan"
                                  : "blue"
                            }
                          >
                            {v === "department"
                              ? t("orgWorkspace.subjectDepartment")
                              : v === "group"
                                ? t("orgWorkspace.subjectGroup")
                                : v === "user"
                                  ? t("orgWorkspace.subjectUser")
                                  : v}
                          </Tag>
                        ),
                      },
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
                      ...(canWrite
                        ? [
                            {
                              title: t("orgWorkspace.actionsColumn"),
                              width: 140,
                              render: (_: unknown, r: RoleBindingItem) => (
                                <Popconfirm
                                  title={t("orgWorkspace.unbindConfirm")}
                                  onConfirm={() =>
                                    void orgApi
                                      .deleteRoleBinding(orgId, r.id)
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
                          ]
                        : []),
                    ]}
                  />
                )}
              </Space>
            ),
          },
        ]}
      />

      <OrgRoleModals
        roles={roles}
        catalog={catalog}
        departments={departments}
        bindSubjectType={bindSubjectType}
        subjectOptions={subjectOptions}
        subjectSearching={subjectSearching}
        onSearchSubjectUser={handleDebouncedUserSearch}
        editingRole={editingRole}
        roleModalOpen={roleModalOpen}
        bindModalOpen={bindModalOpen}
        submitting={submitting}
        roleForm={roleForm}
        bindForm={bindForm}
        onSubjectTypeChange={setBindSubjectType}
        onCloseRoleModal={() => {
          setRoleModalOpen(false);
          setEditingRole(null);
        }}
        onCloseBindModal={() => setBindModalOpen(false)}
        onSubmitRole={async (values) => {
          setSubmitting(true);
          try {
            if (editingRole) {
              await orgApi.updateRole(orgId, editingRole.id, values);
            } else {
              await orgApi.createRole(orgId, {
                code: values.code || "",
                name: values.name,
                description: values.description,
                data_scope: values.data_scope,
                permissions: values.permissions || [],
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
            await orgApi.createRoleBinding(orgId, values);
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
