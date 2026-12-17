import {
  KeyOutlined,
  MailOutlined,
  ReloadOutlined,
  SearchOutlined,
  UserAddOutlined,
} from "@ant-design/icons";
import {
  Button,
  Card,
  Checkbox,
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
  Tooltip,
  TreeSelect,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useDebouncedValue } from "../../hooks/useDebouncedValue";
import { formatDateTime } from "../../utils/dateTime";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { buildDeptTreeSelectData } from "./groups/deptTreeUtils";
import { OrgMemberModals } from "./OrgMemberModals";
import { orgApi } from "./services/orgApi";
import type {
  OrgDepartmentItem,
  OrgInvitationRecord,
  OrgMemberItem,
  RBACRoleItem,
} from "./types";

type OrgMembersPanelProps = {
  orgId: string;
  ownerUserId?: string;
  canWrite: boolean;
};

export function OrgMembersPanel({
  orgId,
  ownerUserId = "",
  canWrite,
}: OrgMembersPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [members, setMembers] = useState<OrgMemberItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keywordInput, setKeywordInput] = useState("");
  const keyword = useDebouncedValue(keywordInput.trim(), 300);
  const [appliedOrgId, setAppliedOrgId] = useState(orgId);
  const [appliedKeyword, setAppliedKeyword] = useState("");
  const [departmentFilter, setDepartmentFilter] = useState<string>("");
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [invitations, setInvitations] = useState<OrgInvitationRecord[]>([]);
  const [invTotal, setInvTotal] = useState(0);
  const [invPage, setInvPage] = useState(1);
  const [invPageSize, setInvPageSize] = useState(20);
  const [selectedInvIds, setSelectedInvIds] = useState<string[]>([]);
  const [batchDeleting, setBatchDeleting] = useState(false);
  const [roles, setRoles] = useState<RBACRoleItem[]>([]);
  const [departments, setDepartments] = useState<OrgDepartmentItem[]>([]);
  const [membersLoading, setMembersLoading] = useState(false);
  const [invLoading, setInvLoading] = useState(false);
  const memberReqSeqRef = useRef(0);
  const invReqSeqRef = useRef(0);
  const metaReqSeqRef = useRef(0);

  if (orgId !== appliedOrgId) {
    setAppliedOrgId(orgId);
    setPage(1);
    setKeywordInput("");
    setAppliedKeyword("");
    setDepartmentFilter("");
    setStatusFilter("");
    setInvPage(1);
    setSelectedInvIds([]);
  } else if (keyword !== appliedKeyword) {
    setAppliedKeyword(keyword);
    if (page !== 1) {
      setPage(1);
    }
  }

  const [inviteOpen, setInviteOpen] = useState(false);
  const [managedOpen, setManagedOpen] = useState(false);
  const [editingMember, setEditingMember] = useState<OrgMemberItem | null>(null);
  const [resetPwdMember, setResetPwdMember] = useState<OrgMemberItem | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [inviteForm] = Form.useForm();
  const [managedForm] = Form.useForm();
  const [editForm] = Form.useForm();
  const [pwdForm] = Form.useForm();

  const loadMeta = useCallback(async () => {
    const seq = ++metaReqSeqRef.current;
    try {
      const [rRes, dRes] = await Promise.all([
        orgApi.listRoles(orgId).catch(() => ({ items: [] })),
        orgApi.listDepartments(orgId).catch(() => ({ items: [] })),
      ]);
      if (seq !== metaReqSeqRef.current) return;
      setRoles(rRes.items || []);
      setDepartments(dRes.items || []);
    } catch {
      // ignore meta load errors
    }
  }, [orgId]);

  const loadMembers = useCallback(async () => {
    const seq = ++memberReqSeqRef.current;
    setMembersLoading(true);
    try {
      const mRes = await orgApi.listMembers(
        orgId,
        page,
        pageSize,
        keyword,
        departmentFilter,
        statusFilter,
      );
      if (seq !== memberReqSeqRef.current) return;
      setMembers(mRes.items || []);
      setTotal(mRes.total || 0);
    } catch (err) {
      if (seq !== memberReqSeqRef.current) return;
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      if (seq === memberReqSeqRef.current) {
        setMembersLoading(false);
      }
    }
  }, [departmentFilter, keyword, messageApi, orgId, page, pageSize, statusFilter, t]);

  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );

  const loadInvitations = useCallback(async () => {
    const seq = ++invReqSeqRef.current;
    setInvLoading(true);
    try {
      const iRes = await orgApi.listInvitations(orgId, invPage, invPageSize);
      if (seq !== invReqSeqRef.current) return;
      setInvitations(iRes.items || []);
      setInvTotal(iRes.total || 0);
    } catch (err) {
      if (seq !== invReqSeqRef.current) return;
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      if (seq === invReqSeqRef.current) {
        setInvLoading(false);
      }
    }
  }, [invPage, invPageSize, messageApi, orgId, t]);

  const refreshAll = useCallback(async () => {
    await Promise.all([loadMeta(), loadMembers(), loadInvitations()]);
  }, [loadInvitations, loadMembers, loadMeta]);

  useEffect(() => {
    void loadMeta();
  }, [loadMeta]);

  useEffect(() => {
    void loadMembers();
  }, [loadMembers]);

  useEffect(() => {
    void loadInvitations();
  }, [loadInvitations]);

  const loading = membersLoading || invLoading;

  const deptMap = useMemo(
    () => Object.fromEntries(departments.map((d) => [d.id, d.name])),
    [departments],
  );

  const renderInvitationStatusTag = (v: string) => {
    if (v === "pending") {
      return (
        <Tag color="processing">
          {t("orgWorkspace.invitationStatusPending")}
        </Tag>
      );
    }
    if (v === "accepted") {
      return (
        <Tag color="green">
          {t("orgWorkspace.invitationStatusAccepted")}
        </Tag>
      );
    }
    if (v === "revoked") {
      return (
        <Tag>
          {t("orgWorkspace.invitationStatusRevoked")}
        </Tag>
      );
    }
    if (v === "expired") {
      return (
        <Tag color="red">
          {t("orgWorkspace.invitationStatusExpired")}
        </Tag>
      );
    }
    return <Tag>{v}</Tag>;
  };

  const renderMemberActions = (r: OrgMemberItem, compact = false) => {
    const isOwner = Boolean(
      (ownerUserId && r.user_id === ownerUserId) ||
        (r.role_names || []).some(
          (n) => n === "org_owner" || n === "组织所有者",
        ),
    );
    const isSuspended = r.status === "suspended";
    const btnSize = compact ? "small" : undefined;
    return (
      <Space size={8} wrap>
        <Button
          size={btnSize}
          onClick={() => {
            setEditingMember(r);
            editForm.setFieldsValue({
              status: r.status,
              employee_no: r.employee_no,
              title: r.title,
              department_ids: r.department_ids || [],
              role_ids: r.direct_role_ids ?? r.role_ids ?? [],
            });
          }}
        >
          {t("common.edit")}
        </Button>
        {isOwner ? (
          <Tooltip title={t("orgWorkspace.ownerCannotBeSuspended")}>
            <Button size={btnSize} disabled>
              {t("orgWorkspace.disable")}
            </Button>
          </Tooltip>
        ) : isSuspended ? (
          <Popconfirm
            title={t("orgWorkspace.enableMemberConfirm")}
            onConfirm={() =>
              orgApi
                .updateMember(orgId, r.user_id, {
                  status: "active",
                  employee_no: r.employee_no,
                  title: r.title,
                })
                .then(() => {
                  messageApi.success(t("orgWorkspace.memberEnabled"));
                  return loadMembers();
                })
                .catch((e) => {
                  messageApi.error(
                    formatOrgApiError(t, e, t("common.loadingFailed")),
                  );
                })
            }
          >
            <Button size={btnSize} type="primary" ghost>
              {t("orgWorkspace.enable")}
            </Button>
          </Popconfirm>
        ) : (
          <Popconfirm
            title={t("orgWorkspace.suspendMemberConfirm")}
            onConfirm={() =>
              orgApi
                .updateMember(orgId, r.user_id, {
                  status: "suspended",
                  employee_no: r.employee_no,
                  title: r.title,
                })
                .then(() => {
                  messageApi.success(t("orgWorkspace.memberSuspended"));
                  return loadMembers();
                })
                .catch((e) => {
                  messageApi.error(
                    formatOrgApiError(t, e, t("common.loadingFailed")),
                  );
                })
            }
          >
            <Button size={btnSize}>{t("orgWorkspace.disable")}</Button>
          </Popconfirm>
        )}
        {r.account_type === "managed" ? (
          <Button
            size={btnSize}
            icon={<KeyOutlined />}
            onClick={() => setResetPwdMember(r)}
          >
            {t("orgWorkspace.resetPassword")}
          </Button>
        ) : null}
        {isOwner ? (
          <Tooltip title={t("orgWorkspace.ownerCannotBeRemoved")}>
            <Button size={btnSize} danger disabled>
              {t("orgWorkspace.remove")}
            </Button>
          </Tooltip>
        ) : (
          <Popconfirm
            title={t("orgWorkspace.removeMemberConfirm")}
            onConfirm={() =>
              orgApi
                .removeMember(orgId, r.user_id)
                .then(() => {
                  messageApi.success(t("orgWorkspace.memberRemoved"));
                  return loadMembers();
                })
                .catch((e) => {
                  messageApi.error(
                    formatOrgApiError(t, e, t("common.loadingFailed")),
                  );
                })
            }
          >
            <Button size={btnSize} danger>
              {t("orgWorkspace.remove")}
            </Button>
          </Popconfirm>
        )}
      </Space>
    );
  };

  const renderInvitationActions = (r: OrgInvitationRecord, compact = false) => {
    const btnSize = compact ? "small" : undefined;
    return (
      <Space size={8} wrap>
        {r.status === "pending" ? (
          <Button
            size={btnSize}
            onClick={() =>
              void orgApi
                .revokeInvitation(orgId, r.id)
                .then(() => {
                  messageApi.success(t("orgWorkspace.saved"));
                  return loadInvitations();
                })
                .catch((e) =>
                  messageApi.error(
                    formatOrgApiError(t, e, t("common.loadingFailed")),
                  ),
                )
            }
          >
            {t("orgWorkspace.revoke")}
          </Button>
        ) : null}
        <Popconfirm
          title={t("orgWorkspace.deleteInvitationConfirm")}
          onConfirm={() =>
            void orgApi
              .deleteInvitation(orgId, r.id)
              .then(() => {
                messageApi.success(t("orgWorkspace.deleted"));
                setSelectedInvIds((prev) => prev.filter((id) => id !== r.id));
                if (invitations.length <= 1 && invPage > 1) {
                  setInvPage(invPage - 1);
                  return undefined;
                }
                return loadInvitations();
              })
              .catch((e) =>
                messageApi.error(
                  formatOrgApiError(t, e, t("common.loadingFailed")),
                ),
              )
          }
        >
          <Button size={btnSize} danger>
            {t("orgWorkspace.delete")}
          </Button>
        </Popconfirm>
      </Space>
    );
  };

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          flexDirection: isMobile ? "column" : "row",
          gap: 12,
          marginBottom: 16,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.membersTitle")}
        </Typography.Title>
        <Space
          direction={isMobile ? "vertical" : "horizontal"}
          wrap={!isMobile}
          size={isMobile ? 10 : 8}
          style={{ width: isMobile ? "100%" : undefined }}
        >
          <Input
            allowClear
            prefix={<SearchOutlined style={{ color: "#999" }} />}
            placeholder={t("orgWorkspace.searchMembersPlaceholder")}
            style={{ width: isMobile ? "100%" : 220 }}
            value={keywordInput}
            onChange={(e) => setKeywordInput(e.target.value)}
          />
          <TreeSelect
            allowClear
            showSearch
            treeNodeFilterProp="title"
            treeDefaultExpandAll={departments.length <= 50}
            placeholder={t("orgWorkspace.filterByDepartment")}
            value={departmentFilter || undefined}
            onChange={(v) => {
              setDepartmentFilter(v || "");
              setPage(1);
            }}
            treeData={deptTreeData}
            style={{ width: isMobile ? "100%" : 170 }}
          />
          <Select
            allowClear
            placeholder={t("orgWorkspace.statusColumn")}
            value={statusFilter || undefined}
            onChange={(v) => {
              setStatusFilter(v || "");
              setPage(1);
            }}
            style={{ width: isMobile ? "100%" : 120 }}
            options={[
              { value: "active", label: t("orgWorkspace.statusActive") },
              { value: "suspended", label: t("orgWorkspace.statusSuspended") },
            ]}
          />
          <Space wrap style={{ width: isMobile ? "100%" : undefined }}>
            <Button
              icon={<ReloadOutlined />}
              loading={loading}
              onClick={() => void refreshAll()}
            >
              {t("orgWorkspace.refresh")}
            </Button>
            {canWrite ? (
              <>
                <Button icon={<MailOutlined />} onClick={() => setInviteOpen(true)}>
                  {t("orgWorkspace.inviteMember")}
                </Button>
                <Button
                  type="primary"
                  icon={<UserAddOutlined />}
                  onClick={() => setManagedOpen(true)}
                >
                  {t("orgWorkspace.createManagedMember")}
                </Button>
              </>
            ) : null}
          </Space>
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: "members",
            label: `${t("orgWorkspace.membersTab")} (${total})`,
            children: isMobile ? (
              <List
                loading={membersLoading}
                dataSource={members}
                locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                pagination={{
                  current: page,
                  pageSize,
                  total,
                  simple: true,
                  onChange: (next, nextSize) => {
                    setPage(nextSize !== pageSize ? 1 : next);
                    setPageSize(nextSize);
                  },
                }}
                renderItem={(r) => {
                  const isOwner = Boolean(
                    (ownerUserId && r.user_id === ownerUserId) ||
                      (r.role_names || []).some(
                        (n) => n === "org_owner" || n === "组织所有者",
                      ),
                  );
                  return (
                    <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                      <Card size="small" style={{ width: "100%" }}>
                        <Space direction="vertical" size={8} style={{ width: "100%" }}>
                          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}>
                            <div style={{ minWidth: 0 }}>
                              <Space size={6} wrap align="center">
                                <Typography.Text strong style={{ wordBreak: "break-all" }}>
                                  {r.display_name || r.email}
                                </Typography.Text>
                                {isOwner ? (
                                  <Tag color="gold" style={{ marginInlineEnd: 0 }}>
                                    {t("orgWorkspace.ownerBadge")}
                                  </Tag>
                                ) : null}
                              </Space>
                              <div>
                                <Typography.Text type="secondary" style={{ fontSize: 12, wordBreak: "break-all" }}>
                                  {r.email}
                                </Typography.Text>
                              </div>
                            </div>
                            <Space size={4} wrap style={{ justifyContent: "flex-end" }}>
                              <Tag color={r.account_type === "managed" ? "purple" : "blue"} style={{ marginInlineEnd: 0 }}>
                                {r.account_type === "managed"
                                  ? t("orgWorkspace.managedAccount")
                                  : t("orgWorkspace.personalAccount")}
                              </Tag>
                              <Tag color={r.status === "active" ? "green" : "red"} style={{ marginInlineEnd: 0 }}>
                                {r.status === "active"
                                  ? t("orgWorkspace.statusActive")
                                  : t("orgWorkspace.statusSuspended")}
                              </Tag>
                            </Space>
                          </div>

                          {(r.department_ids || []).length > 0 ? (
                            <div>
                              <Typography.Text type="secondary" style={{ fontSize: 12, marginRight: 6 }}>
                                {t("orgWorkspace.departmentsColumn")}:
                              </Typography.Text>
                              <Space wrap size={4}>
                                {(r.department_ids || []).map((id) => (
                                  <Tag key={id} style={{ marginInlineEnd: 0 }}>{deptMap[id] || id}</Tag>
                                ))}
                              </Space>
                            </div>
                          ) : null}

                          {(r.role_names || []).length > 0 ? (
                            <div>
                              <Typography.Text type="secondary" style={{ fontSize: 12, marginRight: 6 }}>
                                {t("orgWorkspace.rolesColumn")}:
                              </Typography.Text>
                              <Space wrap size={4}>
                                {(r.role_names || []).map((name) => (
                                  <Tag key={name} color="geekblue" style={{ marginInlineEnd: 0 }}>
                                    {formatBuiltinRoleLabel(t, name)}
                                  </Tag>
                                ))}
                              </Space>
                            </div>
                          ) : null}

                          {canWrite ? renderMemberActions(r, true) : null}
                        </Space>
                      </Card>
                    </List.Item>
                  );
                }}
              />
            ) : (
              <Table
                rowKey="id"
                loading={membersLoading}
                dataSource={members}
                scroll={{ x: 960 }}
                pagination={{
                  current: page,
                  pageSize,
                  total,
                  showSizeChanger: true,
                  showQuickJumper: true,
                  pageSizeOptions: ["20", "50", "100"],
                  showTotal: (tot) =>
                    t("orgWorkspace.totalMembersCount", { count: tot }),
                  onChange: (next, nextSize) => {
                    setPage(nextSize !== pageSize ? 1 : next);
                    setPageSize(nextSize);
                  },
                }}
                columns={[
                  {
                    title: t("orgWorkspace.memberColumn"),
                    render: (_, r) => {
                      const isOwner = Boolean(
                        (ownerUserId && r.user_id === ownerUserId) ||
                          (r.role_names || []).some(
                            (n) => n === "org_owner" || n === "组织所有者",
                          ),
                      );
                      return (
                        <div>
                          <Space size={6} wrap align="center">
                            <Typography.Text strong>
                              {r.display_name || r.email}
                            </Typography.Text>
                            {isOwner ? (
                              <Tag color="gold" style={{ marginInlineEnd: 0 }}>
                                {t("orgWorkspace.ownerBadge")}
                              </Tag>
                            ) : null}
                          </Space>
                          <div>
                            <Typography.Text
                              type="secondary"
                              style={{ fontSize: 12 }}
                            >
                              {r.email}
                            </Typography.Text>
                          </div>
                        </div>
                      );
                    },
                  },
                  {
                    title: t("orgWorkspace.accountTypeColumn"),
                    width: 130,
                    render: (_, r) => (
                      <Tag color={r.account_type === "managed" ? "purple" : "blue"}>
                        {r.account_type === "managed"
                          ? t("orgWorkspace.managedAccount")
                          : t("orgWorkspace.personalAccount")}
                      </Tag>
                    ),
                  },
                  {
                    title: t("orgWorkspace.departmentsColumn"),
                    render: (_, r) =>
                      (r.department_ids || []).length > 0 ? (
                        <Space wrap size={4}>
                          {(r.department_ids || []).map((id) => (
                            <Tag key={id}>{deptMap[id] || id}</Tag>
                          ))}
                        </Space>
                      ) : (
                        "-"
                      ),
                  },
                  {
                    title: t("orgWorkspace.rolesColumn"),
                    render: (_, r) =>
                      (r.role_names || []).length > 0 ? (
                        <Space wrap size={4}>
                          {(r.role_names || []).map((name) => (
                            <Tag key={name} color="geekblue">
                              {formatBuiltinRoleLabel(t, name)}
                            </Tag>
                          ))}
                        </Space>
                      ) : (
                        "-"
                      ),
                  },
                  {
                    title: t("orgWorkspace.statusColumn"),
                    width: 100,
                    render: (_, r) => (
                      <Tag color={r.status === "active" ? "green" : "red"}>
                        {r.status === "active"
                          ? t("orgWorkspace.statusActive")
                          : t("orgWorkspace.statusSuspended")}
                      </Tag>
                    ),
                  },
                  ...(canWrite
                    ? [
                        {
                          title: t("orgWorkspace.actionsColumn"),
                          fixed: "right" as const,
                          width: 340,
                          render: (_: unknown, r: OrgMemberItem) => renderMemberActions(r, false),
                        },
                      ]
                    : []),
                ]}
              />
            ),
          },
          {
            key: "invitations",
            label: `${t("orgWorkspace.invitationsTab")} (${invTotal})`,
            children: (
              <>
                {canWrite && selectedInvIds.length > 0 ? (
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      gap: 12,
                      padding: "8px 12px",
                      marginBottom: 12,
                      borderRadius: 8,
                      background: "#f5f7fa",
                      flexWrap: "wrap",
                    }}
                  >
                    <Typography.Text>
                      {t("orgWorkspace.selectedCount", {
                        count: selectedInvIds.length,
                      })}
                    </Typography.Text>
                    <Space size={8} wrap>
                      <Button size={isMobile ? "small" : undefined} onClick={() => setSelectedInvIds([])}>
                        {t("orgWorkspace.clearSelection")}
                      </Button>
                      <Popconfirm
                        title={t("orgWorkspace.batchDeleteInvitationsConfirm", {
                          count: selectedInvIds.length,
                        })}
                        onConfirm={async () => {
                          setBatchDeleting(true);
                          try {
                            await orgApi.batchDeleteInvitations(
                              orgId,
                              selectedInvIds,
                            );
                            messageApi.success(t("orgWorkspace.deleted"));
                            const remainingOnPage =
                              invitations.length - selectedInvIds.length;
                            setSelectedInvIds([]);
                            if (remainingOnPage <= 0 && invPage > 1) {
                              setInvPage(invPage - 1);
                            } else {
                              await loadInvitations();
                            }
                          } catch (e) {
                            messageApi.error(
                              formatOrgApiError(t, e, t("common.loadingFailed")),
                            );
                          } finally {
                            setBatchDeleting(false);
                          }
                        }}
                      >
                        <Button size={isMobile ? "small" : undefined} danger loading={batchDeleting}>
                          {t("orgWorkspace.batchDelete")}
                        </Button>
                      </Popconfirm>
                    </Space>
                  </div>
                ) : null}
                {isMobile ? (
                  <List
                    loading={invLoading}
                    dataSource={invitations}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                    pagination={{
                      current: invPage,
                      pageSize: invPageSize,
                      total: invTotal,
                      simple: true,
                      onChange: (nextPage, nextSize) => {
                        setSelectedInvIds([]);
                        if (nextSize !== invPageSize) {
                          setInvPage(1);
                          setInvPageSize(nextSize);
                        } else {
                          setInvPage(nextPage);
                        }
                      },
                    }}
                    renderItem={(r) => {
                      const checked = selectedInvIds.includes(r.id);
                      return (
                        <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                          <Card size="small" style={{ width: "100%" }}>
                            <Space direction="vertical" size={8} style={{ width: "100%" }}>
                              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}>
                                <Space size={8} align="start" style={{ minWidth: 0, flex: 1 }}>
                                  {canWrite ? (
                                    <Checkbox
                                      checked={checked}
                                      onChange={(event) => {
                                        setSelectedInvIds((prev) =>
                                          event.target.checked
                                            ? Array.from(new Set([...prev, r.id]))
                                            : prev.filter((id) => id !== r.id),
                                        );
                                      }}
                                    />
                                  ) : null}
                                  <Typography.Text strong style={{ wordBreak: "break-all" }}>
                                    {r.email}
                                  </Typography.Text>
                                </Space>
                                {renderInvitationStatusTag(r.status)}
                              </div>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {t("orgWorkspace.expiresAt")}: {formatDateTime(r.expires_at)}
                              </Typography.Text>
                              {canWrite ? renderInvitationActions(r, true) : null}
                            </Space>
                          </Card>
                        </List.Item>
                      );
                    }}
                  />
                ) : (
                  <Table
                    rowKey="id"
                    loading={invLoading}
                    dataSource={invitations}
                    scroll={{ x: "max-content" }}
                    rowSelection={
                      canWrite
                        ? {
                            selectedRowKeys: selectedInvIds,
                            onChange: (keys) =>
                              setSelectedInvIds(keys.map((k) => String(k))),
                          }
                        : undefined
                    }
                    pagination={{
                      current: invPage,
                      pageSize: invPageSize,
                      total: invTotal,
                      showSizeChanger: true,
                      pageSizeOptions: ["10", "20", "50", "100"],
                      onChange: (nextPage, nextSize) => {
                        setSelectedInvIds([]);
                        if (nextSize !== invPageSize) {
                          setInvPage(1);
                          setInvPageSize(nextSize);
                        } else {
                          setInvPage(nextPage);
                        }
                      },
                    }}
                    columns={[
                      { title: t("profile.email"), dataIndex: "email" },
                      {
                        title: t("orgWorkspace.statusColumn"),
                        dataIndex: "status",
                        width: 120,
                        render: (v: string) => renderInvitationStatusTag(v),
                      },
                      {
                        title: t("orgWorkspace.expiresAt"),
                        dataIndex: "expires_at",
                        render: (v: string) => formatDateTime(v),
                      },
                      ...(canWrite
                        ? [
                            {
                              title: t("orgWorkspace.actionsColumn"),
                              width: 200,
                              render: (_: unknown, r: OrgInvitationRecord) => renderInvitationActions(r, false),
                            },
                          ]
                        : []),
                    ]}
                  />
                )}
              </>
            ),
          },
        ]}
      />

      <OrgMemberModals
        orgId={orgId}
        roles={roles}
        departments={departments}
        submitting={submitting}
        inviteOpen={inviteOpen}
        managedOpen={managedOpen}
        editingMember={editingMember}
        resetPwdMember={resetPwdMember}
        inviteForm={inviteForm}
        managedForm={managedForm}
        editForm={editForm}
        pwdForm={pwdForm}
        onCloseInvite={() => setInviteOpen(false)}
        onCloseManaged={() => setManagedOpen(false)}
        onSwitchToInvite={(email) => {
          setManagedOpen(false);
          managedForm.resetFields();
          inviteForm.setFieldsValue({ email });
          setInviteOpen(true);
        }}
        onBatchInviteDone={async () => {
          if (invPage !== 1) {
            setInvPage(1);
          } else {
            await loadInvitations();
          }
        }}
        onBatchManagedDone={async () => {
          if (page !== 1) {
            setPage(1);
          } else {
            await loadMembers();
          }
        }}
        onCloseEdit={() => setEditingMember(null)}
        onCloseResetPwd={() => setResetPwdMember(null)}
        onSubmitInvite={async (values) => {
          setSubmitting(true);
          try {
            await orgApi.inviteMember(orgId, values);
            messageApi.success(t("orgWorkspace.inviteSent"));
            setInviteOpen(false);
            inviteForm.resetFields();
            if (invPage !== 1) {
              setInvPage(1);
            } else {
              await loadInvitations();
            }
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitManaged={async (values) => {
          setSubmitting(true);
          try {
            await orgApi.createManagedMember(orgId, values);
            messageApi.success(t("orgWorkspace.managedCreated"));
            setManagedOpen(false);
            managedForm.resetFields();
            await loadMembers();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitEdit={async (values) => {
          if (!editingMember) return;
          setSubmitting(true);
          try {
            await orgApi.updateMember(orgId, editingMember.user_id, values);
            messageApi.success(t("orgWorkspace.saved"));
            setEditingMember(null);
            await loadMembers();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitResetPwd={async (values) => {
          if (!resetPwdMember) return;
          setSubmitting(true);
          try {
            await orgApi.resetManagedPassword(
              orgId,
              resetPwdMember.user_id,
              values.password,
              values.force_password_change !== false,
            );
            messageApi.success(t("orgWorkspace.passwordResetSuccess"));
            setResetPwdMember(null);
            pwdForm.resetFields();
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
