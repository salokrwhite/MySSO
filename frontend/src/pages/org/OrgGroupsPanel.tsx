import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  SwapOutlined,
  TeamOutlined,
  UserAddOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Empty,
  Form,
  Grid,
  Input,
  List,
  Modal,
  Popconfirm,
  Radio,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  TreeSelect,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { GroupMemberPickerModal } from "./groups/GroupMemberPickerModal";
import { MemberIdentityCell } from "./groups/MemberIdentityCell";
import { ResourceDelegatesModal } from "./components/ResourceDelegatesModal";
import {
  buildDeptPathMap,
  buildDeptTreeSelectData,
} from "./groups/deptTreeUtils";
import { orgApi } from "./services/orgApi";
import type {
  OrgDepartmentItem,
  OrgGroupItem,
  OrgGroupMemberItem,
  OrgGroupMemberSummary,
} from "./types";

type OrgGroupsPanelProps = {
  orgId: string;
  canWrite: boolean;
  delegatedGroups?: Record<string, "read" | "manage">;
};

const EMPTY_SUMMARY: OrgGroupMemberSummary = {
  total: 0,
  managed_count: 0,
  personal_count: 0,
  suspended_count: 0,
};

export function OrgGroupsPanel({
  orgId,
  canWrite,
  delegatedGroups = {},
}: OrgGroupsPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isNarrow = !screens.lg;
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();

  // Left pane: groups list
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [departments, setDepartments] = useState<OrgDepartmentItem[]>([]);
  const [groupsLoading, setGroupsLoading] = useState(true);
  const [groupSearch, setGroupSearch] = useState("");
  const [activeGroupId, setActiveGroupId] = useState<string>("");

  // Create/Edit group modal
  const [groupModalOpen, setGroupModalOpen] = useState(false);
  const [editingGroup, setEditingGroup] = useState<OrgGroupItem | null>(null);
  const [submittingGroup, setSubmittingGroup] = useState(false);
  const [groupForm] = Form.useForm<{ name: string; description?: string }>();

  // Right pane: paginated group members
  const [members, setMembers] = useState<OrgGroupMemberItem[]>([]);
  const [membersTotal, setMembersTotal] = useState(0);
  const [summary, setSummary] = useState<OrgGroupMemberSummary>(EMPTY_SUMMARY);
  const [membersLoading, setMembersLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [memberKeywordInput, setMemberKeywordInput] = useState("");
  const [memberKeyword, setMemberKeyword] = useState("");
  const [deptFilter, setDeptFilter] = useState<string>("");
  const [accountTypeFilter, setAccountTypeFilter] = useState<string>("");
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [selectedUserIds, setSelectedUserIds] = useState<string[]>([]);
  const [removing, setRemoving] = useState(false);
  const [pickerOpen, setPickerOpen] = useState(false);
  const [delegateModalOpen, setDelegateModalOpen] = useState(false);

  // Batch transfer modal
  const [transferOpen, setTransferOpen] = useState(false);
  const [transferTargetId, setTransferTargetId] = useState<string>("");
  const [transferMode, setTransferMode] = useState<"move" | "copy">("move");
  const [transferring, setTransferring] = useState(false);

  const memberReqSeq = useRef(0);

  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );
  const deptPathMap = useMemo(
    () => buildDeptPathMap(departments),
    [departments],
  );

  // Reset on orgId change
  useEffect(() => {
    setActiveGroupId("");
    setGroupSearch("");
    setMembers([]);
    setMembersTotal(0);
    setSummary(EMPTY_SUMMARY);
    setSelectedUserIds([]);
    setPickerOpen(false);
    setTransferOpen(false);
    setTransferTargetId("");
    setGroupModalOpen(false);
  }, [orgId]);

  const loadGroupsAndDepts = useCallback(async () => {
    setGroupsLoading(true);
    try {
      const [gRes, dRes] = await Promise.all([
        orgApi.listGroups(orgId),
        orgApi.listDepartments(orgId).catch(() => ({ items: [] })),
      ]);
      const items = gRes.items || [];
      setGroups(items);
      setDepartments(dRes.items || []);
      setActiveGroupId((prev) => {
        if (prev && items.some((g) => g.id === prev)) return prev;
        return items[0]?.id || "";
      });
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setGroupsLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void loadGroupsAndDepts();
  }, [loadGroupsAndDepts]);

  // Debounce member search
  useEffect(() => {
    const timer = window.setTimeout(() => {
      setMemberKeyword(memberKeywordInput.trim());
      setPage(1);
    }, 280);
    return () => window.clearTimeout(timer);
  }, [memberKeywordInput]);

  // Reset filters when switching active group
  useEffect(() => {
    setPage(1);
    setMemberKeywordInput("");
    setMemberKeyword("");
    setDeptFilter("");
    setAccountTypeFilter("");
    setStatusFilter("");
    setSelectedUserIds([]);
  }, [activeGroupId]);

  const loadGroupMembers = useCallback(async () => {
    if (!activeGroupId) {
      setMembers([]);
      setMembersTotal(0);
      setSummary(EMPTY_SUMMARY);
      return;
    }
    const seq = ++memberReqSeq.current;
    setMembersLoading(true);
    try {
      const res = await orgApi.listGroupMembers(orgId, activeGroupId, {
        page,
        pageSize,
        keyword: memberKeyword,
        departmentId: deptFilter,
        accountType: accountTypeFilter,
        status: statusFilter,
      });
      if (seq !== memberReqSeq.current) return;
      setMembers(res.items || []);
      setMembersTotal(res.total || 0);
      setSummary(res.summary || EMPTY_SUMMARY);
    } catch (err) {
      if (seq !== memberReqSeq.current) return;
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      if (seq === memberReqSeq.current) {
        setMembersLoading(false);
      }
    }
  }, [
    accountTypeFilter,
    activeGroupId,
    deptFilter,
    memberKeyword,
    messageApi,
    orgId,
    page,
    pageSize,
    statusFilter,
    t,
  ]);

  useEffect(() => {
    void loadGroupMembers();
  }, [loadGroupMembers]);

  const filteredGroups = useMemo(() => {
    const kw = groupSearch.trim().toLowerCase();
    if (!kw) return groups;
    return groups.filter(
      (g) =>
        g.name.toLowerCase().includes(kw) ||
        (g.description || "").toLowerCase().includes(kw),
    );
  }, [groupSearch, groups]);

  const activeGroup = useMemo(
    () => groups.find((g) => g.id === activeGroupId) || null,
    [activeGroupId, groups],
  );
  const canManageActiveGroup = Boolean(
    canWrite || (activeGroup && delegatedGroups[activeGroup.id] === "manage"),
  );

  const otherGroups = useMemo(
    () =>
      groups.filter(
        (g) =>
          g.id !== activeGroupId &&
          (canWrite || delegatedGroups[g.id] === "manage"),
      ),
    [activeGroupId, canWrite, delegatedGroups, groups],
  );

  async function handleSaveGroup(values: { name: string; description?: string }) {
    setSubmittingGroup(true);
    try {
      if (editingGroup) {
        await orgApi.updateGroup(orgId, editingGroup.id, values);
      } else {
        const res = await orgApi.createGroup(orgId, values);
        if (res.group?.id) {
          setActiveGroupId(res.group.id);
        }
      }
      messageApi.success(t("orgWorkspace.saved"));
      setGroupModalOpen(false);
      setEditingGroup(null);
      groupForm.resetFields();
      await loadGroupsAndDepts();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmittingGroup(false);
    }
  }

  async function handleDeleteGroup(groupId: string) {
    try {
      await orgApi.deleteGroup(orgId, groupId);
      messageApi.success(t("orgWorkspace.deleted"));
      await loadGroupsAndDepts();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    }
  }

  async function handleRemoveUsers(userIds: string[]) {
    if (!activeGroup || userIds.length === 0) return;
    setRemoving(true);
    try {
      const res = await orgApi.batchRemoveGroupMembers(orgId, activeGroup.id, {
        user_ids: userIds,
      });
      messageApi.success(
        t("orgWorkspace.groupBatchRemoveResult", { removed: res.removed }),
      );
      setSelectedUserIds((prev) => prev.filter((id) => !userIds.includes(id)));
      await Promise.all([loadGroupMembers(), loadGroupsAndDepts()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setRemoving(false);
    }
  }

  async function handleCleanSuspended() {
    if (!activeGroup) return;
    setRemoving(true);
    try {
      const res = await orgApi.batchRemoveGroupMembers(orgId, activeGroup.id, {
        remove_suspended: true,
      });
      messageApi.success(
        t("orgWorkspace.groupBatchRemoveResult", { removed: res.removed }),
      );
      setSelectedUserIds([]);
      await Promise.all([loadGroupMembers(), loadGroupsAndDepts()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setRemoving(false);
    }
  }

  async function handleBatchTransfer() {
    if (!activeGroup || !transferTargetId || selectedUserIds.length === 0) return;
    setTransferring(true);
    try {
      const res = await orgApi.batchTransferGroupMembers(orgId, activeGroup.id, {
        target_group_id: transferTargetId,
        user_ids: selectedUserIds,
        mode: transferMode,
      });
      if (transferMode === "move") {
        messageApi.success(
          t("orgWorkspace.groupTransferMoveResult", {
            added: res.added,
            removed: res.removed,
            skipped: res.skipped,
          }),
        );
        setSelectedUserIds([]);
      } else {
        messageApi.success(
          t("orgWorkspace.groupTransferCopyResult", {
            added: res.added,
            skipped: res.skipped,
          }),
        );
      }
      setTransferOpen(false);
      setTransferTargetId("");
      await Promise.all([loadGroupMembers(), loadGroupsAndDepts()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setTransferring(false);
    }
  }

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: isNarrow ? "minmax(0, 1fr)" : "300px minmax(0, 1fr)",
        gap: 16,
        alignItems: "stretch",
        height: isNarrow ? undefined : "calc(100vh - 112px)",
        minHeight: isNarrow ? undefined : 520,
      }}
    >
      {contextHolder}

      {/* Master: Left Group List */}
      <Card
        variant="borderless"
        style={{
          borderRadius: 16,
          height: isNarrow ? undefined : "100%",
          display: "flex",
          flexDirection: "column",
          overflow: "hidden",
        }}
        styles={{
          body: {
            padding: 16,
            flex: 1,
            minHeight: 0,
            display: "flex",
            flexDirection: "column",
            overflow: "hidden",
          },
        }}
      >
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            gap: 8,
            marginBottom: 12,
          }}
        >
          <Typography.Title level={5} style={{ margin: 0 }}>
            {t("orgWorkspace.groupsTitle")}
          </Typography.Title>
          {canWrite ? (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingGroup(null);
                groupForm.resetFields();
                setGroupModalOpen(true);
              }}
            >
              {t("orgWorkspace.createGroup")}
            </Button>
          ) : null}
        </div>

        <Input
          allowClear
          prefix={<SearchOutlined style={{ color: "#999" }} />}
          placeholder={t("orgWorkspace.groupSearchPlaceholder")}
          value={groupSearch}
          onChange={(e) => setGroupSearch(e.target.value)}
          style={{ marginBottom: 12 }}
        />

        <div
          style={{
            flex: 1,
            minHeight: 0,
            overflowY: "auto",
            maxHeight: isNarrow ? 260 : undefined,
          }}
        >
          <Spin spinning={groupsLoading}>
            {filteredGroups.length === 0 ? (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={t("orgWorkspace.groupEmptyList")}
                style={{ margin: "32px 0" }}
              />
            ) : (
              <div
                style={{
                  display: "flex",
                  flexDirection: "column",
                  gap: 6,
                }}
              >
              {filteredGroups.map((g) => {
                const isActive = g.id === activeGroupId;
                return (
                  <div
                    key={g.id}
                    onClick={() => setActiveGroupId(g.id)}
                    style={{
                      padding: "10px 12px",
                      borderRadius: 10,
                      cursor: "pointer",
                      border: isActive
                        ? "1px solid #1677ff"
                        : "1px solid #f0f0f0",
                      background: isActive ? "#f0f7ff" : "#ffffff",
                      transition: "all 0.15s ease",
                    }}
                  >
                    <div
                      style={{
                        display: "flex",
                        justifyContent: "space-between",
                        alignItems: "center",
                        gap: 8,
                      }}
                    >
                      <Typography.Text
                        strong
                        ellipsis
                        style={{
                          flex: 1,
                          minWidth: 0,
                          color: isActive ? "#1677ff" : undefined,
                        }}
                      >
                        {g.name}
                      </Typography.Text>
                      <Tag
                        color={isActive ? "processing" : "default"}
                        style={{ marginInlineEnd: 0, flexShrink: 0 }}
                      >
                        {g.member_count ?? 0}
                      </Tag>
                    </div>
                    {g.description ? (
                      <Typography.Paragraph
                        type="secondary"
                        ellipsis={{ rows: 1 }}
                        style={{ margin: "4px 0 0", fontSize: 12 }}
                      >
                        {g.description}
                      </Typography.Paragraph>
                    ) : null}
                    <div style={{ marginTop: 6, display: "flex", gap: 6, flexWrap: "wrap" }}>
                      <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                        {t("orgWorkspace.managedAccount")} {g.managed_count ?? 0} ·{" "}
                        {t("orgWorkspace.personalAccount")} {g.personal_count ?? 0}
                      </Typography.Text>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
          </Spin>
        </div>
      </Card>

      {/* Detail: Right Group Members Management */}
      <Card
        variant="borderless"
        style={{
          borderRadius: 16,
          height: isNarrow ? undefined : "100%",
          display: "flex",
          flexDirection: "column",
          overflow: "hidden",
        }}
        styles={{
          body: {
            flex: 1,
            minHeight: 0,
            display: "flex",
            flexDirection: "column",
            overflow: "hidden",
          },
        }}
      >
        {!activeGroup ? (
          <div
            style={{
              flex: 1,
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Empty description={t("orgWorkspace.groupSelectPrompt")} />
          </div>
        ) : (
          <div
            style={{
              flex: 1,
              minHeight: 0,
              display: "flex",
              flexDirection: "column",
              gap: 16,
              overflow: "hidden",
            }}
          >
            {/* Group Header */}
            <div
              style={{
                display: "flex",
                flexDirection: isMobile ? "column" : "row",
                justifyContent: "space-between",
                alignItems: isMobile ? "stretch" : "flex-start",
                gap: 12,
                flexWrap: isMobile ? "nowrap" : "wrap",
              }}
            >
              <div style={{ minWidth: 0, flex: isMobile ? undefined : 1, width: isMobile ? "100%" : undefined }}>
                <Space size={8} wrap align="center">
                  <TeamOutlined style={{ color: "#1677ff", fontSize: 18 }} />
                  <Typography.Title level={4} style={{ margin: 0 }}>
                    {activeGroup.name}
                  </Typography.Title>
                </Space>
                {activeGroup.description ? (
                  <Typography.Paragraph
                    type="secondary"
                    style={{ margin: "4px 0 0" }}
                  >
                    {activeGroup.description}
                  </Typography.Paragraph>
                ) : null}
                <Space size={8} wrap style={{ marginTop: 10 }}>
                  <Tag>{t("orgWorkspace.groupStatTotal", { count: summary.total })}</Tag>
                  <Tag color="blue">
                    {t("orgWorkspace.managedAccount")} {summary.managed_count}
                  </Tag>
                  <Tag color="purple">
                    {t("orgWorkspace.personalAccount")} {summary.personal_count}
                  </Tag>
                  {summary.suspended_count > 0 ? (
                    <Tag color="error">
                      {t("orgWorkspace.statusSuspended")} {summary.suspended_count}
                    </Tag>
                  ) : null}
                </Space>
              </div>

              {canManageActiveGroup ? (
                <Space wrap>
                  <Button
                    type="primary"
                    icon={<UserAddOutlined />}
                    onClick={() => setPickerOpen(true)}
                  >
                    {t("orgWorkspace.groupAddMembers")}
                  </Button>
                  <Button
                    icon={<EditOutlined />}
                    onClick={() => {
                      setEditingGroup(activeGroup);
                      groupForm.setFieldsValue({
                        name: activeGroup.name,
                        description: activeGroup.description,
                      });
                      setGroupModalOpen(true);
                    }}
                  >
                    {t("common.edit")}
                  </Button>
                  {canWrite ? (
                    <>
                      <Button
                        icon={<SafetyCertificateOutlined />}
                        onClick={() => setDelegateModalOpen(true)}
                      >
                        {t("orgWorkspace.delegatesBtn")}
                      </Button>
                      <Popconfirm
                        title={t("orgWorkspace.deleteGroupConfirm")}
                        onConfirm={() => handleDeleteGroup(activeGroup.id)}
                      >
                        <Button danger icon={<DeleteOutlined />}>
                          {t("orgWorkspace.delete")}
                        </Button>
                      </Popconfirm>
                    </>
                  ) : null}
                </Space>
              ) : null}
            </div>

            {/* Filter Toolbar */}
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: isMobile ? "stretch" : "center",
                flexDirection: isMobile ? "column" : "row",
                gap: 10,
                flexWrap: "wrap",
              }}
            >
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
                  value={memberKeywordInput}
                  onChange={(e) => setMemberKeywordInput(e.target.value)}
                  style={{ width: isMobile ? "100%" : 220 }}
                />
                <TreeSelect
                  allowClear
                  showSearch
                  treeNodeFilterProp="title"
                  treeDefaultExpandAll={departments.length <= 50}
                  placeholder={t("orgWorkspace.filterByDepartment")}
                  value={deptFilter || undefined}
                  onChange={(v) => {
                    setDeptFilter(v || "");
                    setPage(1);
                  }}
                  treeData={deptTreeData}
                  style={{ width: isMobile ? "100%" : 170 }}
                />
                <Select
                  allowClear
                  placeholder={t("orgWorkspace.accountTypeColumn")}
                  value={accountTypeFilter || undefined}
                  onChange={(v) => {
                    setAccountTypeFilter(v || "");
                    setPage(1);
                  }}
                  style={{ width: isMobile ? "100%" : 130 }}
                  options={[
                    { value: "managed", label: t("orgWorkspace.managedAccount") },
                    { value: "personal", label: t("orgWorkspace.personalAccount") },
                  ]}
                />
                <Select
                  allowClear
                  placeholder={t("orgWorkspace.statusColumn")}
                  value={statusFilter || undefined}
                  onChange={(v) => {
                    setStatusFilter(v || "");
                    setPage(1);
                  }}
                  style={{ width: isMobile ? "100%" : 115 }}
                  options={[
                    { value: "active", label: t("orgWorkspace.statusActive") },
                    { value: "suspended", label: t("orgWorkspace.statusSuspended") },
                  ]}
                />
                <Button
                  icon={<ReloadOutlined />}
                  block={isMobile}
                  onClick={() => void loadGroupMembers()}
                >
                  {t("orgWorkspace.refresh")}
                </Button>
              </Space>

              {canManageActiveGroup && summary.suspended_count > 0 ? (
                <Popconfirm
                  title={t("orgWorkspace.groupCleanSuspendedConfirm", {
                    count: summary.suspended_count,
                  })}
                  onConfirm={() => handleCleanSuspended()}
                >
                  <Button danger size="small" block={isMobile} loading={removing}>
                    {t("orgWorkspace.groupCleanSuspendedBtn", {
                      count: summary.suspended_count,
                    })}
                  </Button>
                </Popconfirm>
              ) : null}
            </div>

            {/* Batch Selection Bar */}
            {canManageActiveGroup && selectedUserIds.length > 0 ? (
              <Alert
                type="info"
                showIcon
                title={
                  <Space wrap>
                    <span>
                      {t("orgWorkspace.selectedCount", {
                        count: selectedUserIds.length,
                      })}
                    </span>
                    <Button
                      size="small"
                      type="primary"
                      ghost
                      icon={<SwapOutlined />}
                      disabled={otherGroups.length === 0}
                      onClick={() => {
                        setTransferTargetId(otherGroups[0]?.id || "");
                        setTransferMode("move");
                        setTransferOpen(true);
                      }}
                    >
                      {t("orgWorkspace.groupBatchTransferBtn")}
                    </Button>
                    <Popconfirm
                      title={t("orgWorkspace.groupBatchRemoveConfirm", {
                        count: selectedUserIds.length,
                      })}
                      onConfirm={() => handleRemoveUsers(selectedUserIds)}
                    >
                      <Button danger size="small" loading={removing}>
                        {t("orgWorkspace.groupBatchRemoveBtn")}
                      </Button>
                    </Popconfirm>
                    <Button
                      size="small"
                      type="link"
                      onClick={() => setSelectedUserIds([])}
                    >
                      {t("orgWorkspace.clearSelection")}
                    </Button>
                  </Space>
                }
              />
            ) : null}

            {/* Paginated Members Table / Mobile Cards */}
            <div style={{ flex: 1, minHeight: 0, overflowY: isNarrow ? "visible" : "auto" }}>
              {isMobile ? (
                <List<OrgGroupMemberItem>
                  loading={membersLoading}
                  dataSource={members}
                  locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                  pagination={{
                    current: page,
                    pageSize,
                    total: membersTotal,
                    simple: true,
                    onChange: (p, ps) => {
                      setPage(ps !== pageSize ? 1 : p);
                      setPageSize(ps);
                    },
                  }}
                  renderItem={(r) => {
                    const checked = selectedUserIds.includes(r.user_id);
                    return (
                      <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                        <Card size="small" style={{ width: "100%" }}>
                          <Space direction="vertical" size={8} style={{ width: "100%" }}>
                            <div style={{ display: "flex", alignItems: "flex-start", gap: 8 }}>
                              {canManageActiveGroup ? (
                                <Checkbox
                                  checked={checked}
                                  style={{ marginTop: 2 }}
                                  onChange={(event) => {
                                    setSelectedUserIds((prev) =>
                                      event.target.checked
                                        ? Array.from(new Set([...prev, r.user_id]))
                                        : prev.filter((id) => id !== r.user_id),
                                    );
                                  }}
                                />
                              ) : null}
                              <div style={{ flex: 1, minWidth: 0 }}>
                                <MemberIdentityCell
                                  displayName={r.display_name}
                                  email={r.email}
                                  userId={r.user_id}
                                  employeeNo={r.employee_no}
                                  title={r.title}
                                  accountType={r.account_type}
                                  status={r.status}
                                  departmentIds={r.department_ids}
                                  deptPathMap={deptPathMap}
                                />
                              </div>
                            </div>
                            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {t("orgWorkspace.groupAddedAtColumn")}: {r.added_at ? new Date(r.added_at).toLocaleString() : "-"}
                              </Typography.Text>
                              {canManageActiveGroup ? (
                                <Popconfirm
                                  title={t("orgWorkspace.groupRemoveSingleConfirm")}
                                  onConfirm={() => handleRemoveUsers([r.user_id])}
                                >
                                  <Button danger size="small">
                                    {t("orgWorkspace.remove")}
                                  </Button>
                                </Popconfirm>
                              ) : null}
                            </div>
                          </Space>
                        </Card>
                      </List.Item>
                    );
                  }}
                />
              ) : (
                <Table<OrgGroupMemberItem>
                  rowKey="user_id"
                  loading={membersLoading}
                  dataSource={members}
                  scroll={{ x: "max-content" }}
                  rowSelection={
                    canManageActiveGroup
                      ? {
                          selectedRowKeys: selectedUserIds,
                          preserveSelectedRowKeys: true,
                          onChange: (keys) => setSelectedUserIds(keys.map(String)),
                        }
                      : undefined
                  }
                  pagination={{
                    current: page,
                    pageSize,
                    total: membersTotal,
                    showSizeChanger: true,
                    showQuickJumper: true,
                    pageSizeOptions: ["20", "50", "100"],
                    showTotal: (tot) =>
                      t("orgWorkspace.totalMembersCount", { count: tot }),
                    onChange: (p, ps) => {
                      setPage(ps !== pageSize ? 1 : p);
                      setPageSize(ps);
                    },
                  }}
                  columns={[
                    {
                      title: t("orgWorkspace.memberColumn"),
                      render: (_, r) => (
                        <MemberIdentityCell
                          displayName={r.display_name}
                          email={r.email}
                          userId={r.user_id}
                          employeeNo={r.employee_no}
                          title={r.title}
                          accountType={r.account_type}
                          status={r.status}
                          departmentIds={r.department_ids}
                          deptPathMap={deptPathMap}
                        />
                      ),
                    },
                    {
                      title: t("orgWorkspace.groupAddedAtColumn"),
                      dataIndex: "added_at",
                      width: 170,
                      render: (v: string) =>
                        v ? new Date(v).toLocaleString() : "-",
                    },
                    ...(canManageActiveGroup
                      ? [
                          {
                            title: t("orgWorkspace.actionsColumn"),
                            width: 110,
                            render: (_: unknown, r: OrgGroupMemberItem) => (
                              <Popconfirm
                                title={t("orgWorkspace.groupRemoveSingleConfirm")}
                                onConfirm={() => handleRemoveUsers([r.user_id])}
                              >
                                <Button danger size="small">
                                  {t("orgWorkspace.remove")}
                                </Button>
                              </Popconfirm>
                            ),
                          },
                        ]
                      : []),
                  ]}
                />
              )}
            </div>
          </div>
        )}
      </Card>

      {/* Batch Transfer Modal */}
      <Modal
        open={transferOpen}
        title={t("orgWorkspace.groupBatchTransferTitle")}
        destroyOnHidden
        confirmLoading={transferring}
        okButtonProps={{ disabled: !transferTargetId || selectedUserIds.length === 0 }}
        onCancel={() => {
          if (transferring) return;
          setTransferOpen(false);
        }}
        onOk={() => void handleBatchTransfer()}
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Typography.Text>
            {t("orgWorkspace.groupBatchTransferSummary", {
              count: selectedUserIds.length,
              source: activeGroup?.name || "",
            })}
          </Typography.Text>
          <div>
            <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
              {t("orgWorkspace.groupTransferTargetLabel")}
            </Typography.Text>
            <Select
              showSearch
              optionFilterProp="label"
              style={{ width: "100%" }}
              placeholder={t("orgWorkspace.groupTransferTargetPlaceholder")}
              value={transferTargetId || undefined}
              onChange={setTransferTargetId}
              options={otherGroups.map((g) => ({
                value: g.id,
                label: `${g.name} (${g.member_count ?? 0})`,
              }))}
            />
          </div>
          <div>
            <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
              {t("orgWorkspace.groupTransferModeLabel")}
            </Typography.Text>
            <Radio.Group
              value={transferMode}
              onChange={(e) => setTransferMode(e.target.value)}
            >
              <Space direction="vertical" size={8}>
                <Radio value="move">
                  {t("orgWorkspace.groupTransferModeMove")}
                </Radio>
                <Radio value="copy">
                  {t("orgWorkspace.groupTransferModeCopy")}
                </Radio>
              </Space>
            </Radio.Group>
          </div>
        </Space>
      </Modal>

      {/* Create / Edit Group Modal */}
      <Modal
        open={groupModalOpen}
        title={
          editingGroup
            ? t("orgWorkspace.editGroup")
            : t("orgWorkspace.createGroup")
        }
        destroyOnHidden
        confirmLoading={submittingGroup}
        onCancel={() => {
          setGroupModalOpen(false);
          setEditingGroup(null);
        }}
        onOk={() => groupForm.submit()}
      >
        <Form
          form={groupForm}
          layout="vertical"
          onFinish={(v) => void handleSaveGroup(v)}
        >
          <Form.Item
            name="name"
            label={t("orgWorkspace.groupName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("orgWorkspace.description")}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>

      {/* Org People Picker Modal */}
      <GroupMemberPickerModal
        open={pickerOpen}
        orgId={orgId}
        group={activeGroup}
        departments={departments}
        onClose={() => setPickerOpen(false)}
        onAdded={async () => {
          await Promise.all([loadGroupMembers(), loadGroupsAndDepts()]);
        }}
      />

      <ResourceDelegatesModal
        open={delegateModalOpen && Boolean(activeGroup)}
        orgId={orgId}
        resourceType="group"
        resourceId={activeGroup?.id || ""}
        resourceName={activeGroup?.name || ""}
        onClose={() => setDelegateModalOpen(false)}
      />
    </div>
  );
}
