import {
  ApartmentOutlined,
  CheckCircleOutlined,
  CloseOutlined,
  CopyOutlined,
  DownloadOutlined,
  InboxOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Checkbox,
  Empty,
  Grid,
  Input,
  Modal,
  Pagination,
  Popconfirm,
  Select,
  Space,
  Spin,
  Tabs,
  Tag,
  TreeSelect,
  Typography,
  Upload,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import { orgApi } from "../services/orgApi";
import type {
  OrgDepartmentItem,
  OrgGroupItem,
  OrgGroupResolveItem,
  OrgMemberItem,
} from "../types";
import { buildDeptPathMap, buildDeptTreeSelectData } from "./deptTreeUtils";
import {
  CSV_TEMPLATE_FILENAME,
  CSV_TEMPLATE_URL,
  MAX_CSV_FILE_BYTES,
  parseGroupMembersCsv,
} from "./csvImport";
import { MemberIdentityCell } from "./MemberIdentityCell";

type GroupMemberPickerModalProps = {
  open: boolean;
  orgId: string;
  group: OrgGroupItem | null;
  departments: OrgDepartmentItem[];
  onClose: () => void;
  onAdded: () => Promise<void>;
};

export function GroupMemberPickerModal({
  open,
  orgId,
  group,
  departments,
  onClose,
  onAdded,
}: GroupMemberPickerModalProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [activeTab, setActiveTab] = useState<"browse" | "paste" | "csv">("browse");

  // Browse tab state
  const [keywordInput, setKeywordInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [departmentId, setDepartmentId] = useState<string>("");
  const [accountTypeFilter, setAccountTypeFilter] = useState<string>("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [candidates, setCandidates] = useState<OrgMemberItem[]>([]);
  const [total, setTotal] = useState(0);
  const [existingSet, setExistingSet] = useState<Set<string>>(new Set());
  const [loadingCandidates, setLoadingCandidates] = useState(false);
  const [selectedMap, setSelectedMap] = useState<Map<string, OrgMemberItem>>(
    new Map(),
  );
  const [addingDept, setAddingDept] = useState(false);

  // Paste tab state
  const [pasteText, setPasteText] = useState("");
  const [resolving, setResolving] = useState(false);
  const [resolvedMatched, setResolvedMatched] = useState<OrgGroupResolveItem[]>(
    [],
  );
  const [resolvedNotFound, setResolvedNotFound] = useState<string[]>([]);
  const [pasteSelectedIds, setPasteSelectedIds] = useState<string[]>([]);
  const [hasResolved, setHasResolved] = useState(false);

  // CSV tab state
  const [csvFileName, setCsvFileName] = useState("");
  const [csvParsedCount, setCsvParsedCount] = useState(0);
  const [csvResolving, setCsvResolving] = useState(false);
  const [csvMatched, setCsvMatched] = useState<OrgGroupResolveItem[]>([]);
  const [csvNotFound, setCsvNotFound] = useState<string[]>([]);
  const [csvSelectedIds, setCsvSelectedIds] = useState<string[]>([]);
  const [csvHasResolved, setCsvHasResolved] = useState(false);

  const [submitting, setSubmitting] = useState(false);
  const reqSeqRef = useRef(0);

  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );
  const deptPathMap = useMemo(
    () => buildDeptPathMap(departments),
    [departments],
  );

  // Reset modal state on open/group change
  useEffect(() => {
    if (!open) return;
    setActiveTab("browse");
    setKeywordInput("");
    setKeyword("");
    setDepartmentId("");
    setAccountTypeFilter("all");
    setPage(1);
    setSelectedMap(new Map());
    setPasteText("");
    setResolvedMatched([]);
    setResolvedNotFound([]);
    setPasteSelectedIds([]);
    setHasResolved(false);
    setCsvFileName("");
    setCsvParsedCount(0);
    setCsvMatched([]);
    setCsvNotFound([]);
    setCsvSelectedIds([]);
    setCsvHasResolved(false);
  }, [open, group?.id]);

  // Debounce keyword search
  useEffect(() => {
    const timer = window.setTimeout(() => {
      setKeyword(keywordInput.trim());
      setPage(1);
    }, 280);
    return () => window.clearTimeout(timer);
  }, [keywordInput]);

  const loadCandidates = useCallback(async () => {
    if (!open || !group) return;
    const seq = ++reqSeqRef.current;
    setLoadingCandidates(true);
    try {
      const res = await orgApi.listMembers(
        orgId,
        page,
        pageSize,
        keyword,
        departmentId,
      );
      if (seq !== reqSeqRef.current) return;
      const items = res.items || [];
      setCandidates(items);
      setTotal(res.total || 0);
      if (items.length > 0) {
        const checkRes = await orgApi.checkGroupMembership(
          orgId,
          group.id,
          items.map((m) => m.user_id),
        );
        if (seq !== reqSeqRef.current) return;
        setExistingSet(new Set(checkRes.existing_user_ids || []));
      } else {
        setExistingSet(new Set());
      }
    } catch (err) {
      if (seq !== reqSeqRef.current) return;
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      if (seq === reqSeqRef.current) {
        setLoadingCandidates(false);
      }
    }
  }, [departmentId, group, keyword, messageApi, open, orgId, page, pageSize, t]);

  useEffect(() => {
    void loadCandidates();
  }, [loadCandidates]);

  const visibleCandidates = useMemo(() => {
    if (accountTypeFilter === "all") return candidates;
    return candidates.filter((m) =>
      accountTypeFilter === "managed"
        ? m.account_type === "managed"
        : m.account_type !== "managed",
    );
  }, [accountTypeFilter, candidates]);

  const selectableOnPage = useMemo(
    () => visibleCandidates.filter((m) => !existingSet.has(m.user_id)),
    [existingSet, visibleCandidates],
  );

  const allPageSelected =
    selectableOnPage.length > 0 &&
    selectableOnPage.every((m) => selectedMap.has(m.user_id));

  function toggleMember(member: OrgMemberItem) {
    setSelectedMap((prev) => {
      const next = new Map(prev);
      if (next.has(member.user_id)) {
        next.delete(member.user_id);
      } else {
        next.set(member.user_id, member);
      }
      return next;
    });
  }

  function toggleSelectPage(checked: boolean) {
    setSelectedMap((prev) => {
      const next = new Map(prev);
      for (const m of selectableOnPage) {
        if (checked) {
          next.set(m.user_id, m);
        } else {
          next.delete(m.user_id);
        }
      }
      return next;
    });
  }

  const selectedList = useMemo(
    () => Array.from(selectedMap.values()),
    [selectedMap],
  );
  const selectedManagedCount = useMemo(
    () => selectedList.filter((m) => m.account_type === "managed").length,
    [selectedList],
  );

  async function handleAddWholeDepartment() {
    if (!group || !departmentId) return;
    setAddingDept(true);
    try {
      const res = await orgApi.batchAddGroupMembers(orgId, group.id, {
        department_id: departmentId,
        include_sub_departments: true,
      });
      messageApi.success(
        t("orgWorkspace.groupBatchAddResult", {
          added: res.added,
          skipped: res.skipped,
        }),
      );
      await onAdded();
      onClose();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setAddingDept(false);
    }
  }

  async function handleResolveIdentifiers() {
    if (!group) return;
    const rawList = pasteText
      .split(/[\r\n,;\s]+/)
      .map((s) => s.trim())
      .filter(Boolean);
    if (rawList.length === 0) {
      messageApi.warning(t("orgWorkspace.groupPasteEmptyHint"));
      return;
    }
    if (rawList.length > 1000) {
      messageApi.warning(t("orgWorkspace.groupCsvTooManyRows", { max: 1000 }));
      return;
    }
    setResolving(true);
    try {
      const res = await orgApi.resolveGroupMemberIdentifiers(
        orgId,
        group.id,
        rawList,
      );
      const matched = res.matched || [];
      setResolvedMatched(matched);
      setResolvedNotFound(res.not_found || []);
      setPasteSelectedIds(
        matched.filter((item) => !item.already_in_group).map((item) => item.member.user_id),
      );
      setHasResolved(true);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setResolving(false);
    }
  }

  async function handleCsvFile(file: File) {
    if (!group) return false;
    if (file.size > MAX_CSV_FILE_BYTES) {
      messageApi.warning(t("orgWorkspace.csvFileTooLarge"));
      return false;
    }
    setCsvResolving(true);
    try {
      const text = await file.text();
      const parsed = parseGroupMembersCsv(text);
      if (parsed.identifiers.length === 0) {
        messageApi.warning(t("orgWorkspace.groupCsvEmptyError"));
        setCsvFileName(file.name);
        setCsvParsedCount(0);
        setCsvMatched([]);
        setCsvNotFound([]);
        setCsvSelectedIds([]);
        setCsvHasResolved(false);
        return false;
      }
      if (parsed.identifiers.length > 1000) {
        messageApi.warning(t("orgWorkspace.groupCsvLimitError"));
        return false;
      }
      setCsvFileName(file.name);
      setCsvParsedCount(parsed.identifiers.length);
      const res = await orgApi.resolveGroupMemberIdentifiers(
        orgId,
        group.id,
        parsed.identifiers,
      );
      const matched = res.matched || [];
      setCsvMatched(matched);
      setCsvNotFound(res.not_found || []);
      setCsvSelectedIds(
        matched
          .filter((item) => !item.already_in_group)
          .map((item) => item.member.user_id),
      );
      setCsvHasResolved(true);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setCsvResolving(false);
    }
    return false;
  }

  async function handleConfirm() {
    if (!group) return;
    const targetUserIds =
      activeTab === "browse"
        ? Array.from(selectedMap.keys())
        : activeTab === "paste"
          ? pasteSelectedIds
          : csvSelectedIds;
    if (targetUserIds.length === 0) return;

    setSubmitting(true);
    try {
      const res = await orgApi.batchAddGroupMembers(orgId, group.id, {
        user_ids: targetUserIds,
      });
      messageApi.success(
        t("orgWorkspace.groupBatchAddResult", {
          added: res.added,
          skipped: res.skipped,
        }),
      );
      await onAdded();
      onClose();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmitting(false);
    }
  }

  const confirmCount =
    activeTab === "browse"
      ? selectedList.length
      : activeTab === "paste"
        ? pasteSelectedIds.length
        : csvSelectedIds.length;

  const newResolvedItems = useMemo(
    () => resolvedMatched.filter((i) => !i.already_in_group),
    [resolvedMatched],
  );
  const existingResolvedItems = useMemo(
    () => resolvedMatched.filter((i) => i.already_in_group),
    [resolvedMatched],
  );
  const newCsvItems = useMemo(
    () => csvMatched.filter((i) => !i.already_in_group),
    [csvMatched],
  );
  const existingCsvItems = useMemo(
    () => csvMatched.filter((i) => i.already_in_group),
    [csvMatched],
  );

  function renderResolvedResult(
    readyItems: OrgGroupResolveItem[],
    notFoundItems: string[],
    selectedIds: string[],
    onSelectIds: (ids: string[]) => void,
  ) {
    return (
      <Space direction="vertical" size={10} style={{ width: "100%" }}>
        {notFoundItems.length > 0 ? (
          <Alert
            type="warning"
            showIcon
            title={t("orgWorkspace.groupPasteNotFoundTitle", {
              count: notFoundItems.length,
            })}
            description={
              <Space direction="vertical" size={6} style={{ width: "100%" }}>
                <Typography.Text style={{ wordBreak: "break-all" }}>
                  {notFoundItems.slice(0, 20).join(", ")}
                  {notFoundItems.length > 20 ? " ..." : ""}
                </Typography.Text>
                <div>
                  <Button
                    size="small"
                    icon={<CopyOutlined />}
                    onClick={() => {
                      const escaped = notFoundItems.map((cell) => {
                        const s = String(cell ?? "");
                        return /^[=+\-@\t\r]/.test(s) ? `'${s}` : s;
                      });
                      void navigator.clipboard.writeText(escaped.join("\n"));
                      messageApi.success(t("orgWorkspace.copied"));
                    }}
                  >
                    {t("orgWorkspace.groupCopyNotFound")}
                  </Button>
                </div>
              </Space>
            }
          />
        ) : null}

        {readyItems.length > 0 ? (
          <div
            style={{
              border: "1px solid #f0f0f0",
              borderRadius: 10,
              padding: 10,
              maxHeight: 220,
              overflowY: "auto",
            }}
          >
            <Checkbox.Group
              value={selectedIds}
              onChange={(vals) => onSelectIds(vals as string[])}
              style={{ width: "100%" }}
            >
              <Space direction="vertical" size={8} style={{ width: "100%" }}>
                {readyItems.map((item) => (
                  <Checkbox key={item.member.user_id} value={item.member.user_id}>
                    <MemberIdentityCell
                      displayName={item.member.display_name}
                      email={item.member.email}
                      userId={item.member.user_id}
                      employeeNo={item.member.employee_no}
                      accountType={item.member.account_type}
                      status={item.member.status}
                      compact
                    />
                  </Checkbox>
                ))}
              </Space>
            </Checkbox.Group>
          </div>
        ) : (
          <Alert
            type="info"
            showIcon
            title={t("orgWorkspace.groupPasteNoNewMembers")}
          />
        )}
      </Space>
    );
  }

  return (
    <Modal
      open={open}
      title={
        group
          ? t("orgWorkspace.groupAddMembersTitle", { name: group.name })
          : t("orgWorkspace.groupAddMembers")
      }
      width={isMobile ? "calc(100vw - 24px)" : 1120}
      centered
      style={{ maxWidth: "calc(100vw - 24px)" }}
      styles={{ body: { paddingTop: 4 } }}
      destroyOnHidden
      maskClosable={!submitting && !addingDept}
      onCancel={onClose}
      footer={
        <Space>
          <Button onClick={onClose} disabled={submitting || addingDept}>
            {t("common.cancel")}
          </Button>
          <Button
            type="primary"
            disabled={confirmCount === 0}
            loading={submitting}
            onClick={() => void handleConfirm()}
          >
            {t("orgWorkspace.groupConfirmAddCount", { count: confirmCount })}
          </Button>
        </Space>
      }
    >
      {contextHolder}
      <Tabs
        activeKey={activeTab}
        onChange={(k) => setActiveTab(k as "browse" | "paste" | "csv")}
        items={[
          {
            key: "browse",
            label: t("orgWorkspace.groupPickerBrowseTab"),
            children: (
              <div
                style={{
                  display: "grid",
                  gridTemplateColumns: isMobile
                    ? "minmax(0, 1fr)"
                    : "minmax(0, 1.55fr) minmax(0, 1fr)",
                  gap: isMobile ? 12 : 16,
                  minHeight: isMobile ? undefined : 460,
                }}
              >
                {/* Left pane: filter + paginated candidates */}
                <div
                  style={{
                    border: "1px solid #f0f0f0",
                    borderRadius: 12,
                    padding: 12,
                    display: "flex",
                    flexDirection: "column",
                    gap: 10,
                    minWidth: 0,
                  }}
                >
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 8,
                      flexWrap: isMobile ? "wrap" : "nowrap",
                      width: "100%",
                    }}
                  >
                    <Input
                      allowClear
                      prefix={<SearchOutlined style={{ color: "#999" }} />}
                      placeholder={t("orgWorkspace.searchMembersPlaceholder")}
                      value={keywordInput}
                      onChange={(e) => setKeywordInput(e.target.value)}
                      style={{
                        flex: isMobile ? "1 1 100%" : "1 1 0",
                        minWidth: isMobile ? "100%" : 160,
                      }}
                    />
                    <TreeSelect
                      allowClear
                      showSearch
                      treeNodeFilterProp="title"
                      treeDefaultExpandAll={departments.length <= 50}
                      placeholder={t("orgWorkspace.filterByDepartment")}
                      value={departmentId || undefined}
                      onChange={(v) => {
                        setDepartmentId(v || "");
                        setPage(1);
                      }}
                      treeData={deptTreeData}
                      style={{
                        flex: isMobile ? "1 1 calc(50% - 4px)" : "0 0 180px",
                        minWidth: isMobile ? 130 : 180,
                      }}
                    />
                    <Select
                      value={accountTypeFilter}
                      onChange={setAccountTypeFilter}
                      style={{
                        flex: isMobile ? "1 1 calc(50% - 4px)" : "0 0 132px",
                        minWidth: isMobile ? 120 : 132,
                      }}
                      options={[
                        { value: "all", label: t("orgWorkspace.allAccountTypes") },
                        { value: "managed", label: t("orgWorkspace.managedAccount") },
                        { value: "personal", label: t("orgWorkspace.personalAccount") },
                      ]}
                    />
                  </div>

                  {departmentId ? (
                    <div
                      style={{
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "space-between",
                        gap: 8,
                        padding: "6px 10px",
                        borderRadius: 8,
                        background: "#f5f8ff",
                      }}
                    >
                      <Typography.Text style={{ fontSize: 12 }}>
                        <ApartmentOutlined style={{ marginInlineEnd: 6 }} />
                        {deptPathMap.get(departmentId) || departmentId}
                      </Typography.Text>
                      <Popconfirm
                        title={t("orgWorkspace.groupAddDeptConfirm")}
                        onConfirm={() => handleAddWholeDepartment()}
                      >
                        <Button
                          size="small"
                          type="primary"
                          ghost
                          loading={addingDept}
                        >
                          {t("orgWorkspace.groupAddWholeDept")}
                        </Button>
                      </Popconfirm>
                    </div>
                  ) : null}

                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      paddingBottom: 6,
                      borderBottom: "1px solid #f5f5f5",
                    }}
                  >
                    <Checkbox
                      checked={allPageSelected}
                      indeterminate={
                        selectableOnPage.some((m) => selectedMap.has(m.user_id)) &&
                        !allPageSelected
                      }
                      disabled={selectableOnPage.length === 0}
                      onChange={(e) => toggleSelectPage(e.target.checked)}
                    >
                      {t("orgWorkspace.selectCurrentPage")}
                    </Checkbox>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {t("orgWorkspace.totalMembersCount", { count: total })}
                    </Typography.Text>
                  </div>

                  <div style={{ flex: 1, overflowY: "auto", maxHeight: isMobile ? 240 : 340 }}>
                    <Spin spinning={loadingCandidates}>
                      {visibleCandidates.length === 0 ? (
                        <Empty
                          image={Empty.PRESENTED_IMAGE_SIMPLE}
                          style={{ margin: "32px 0" }}
                        />
                      ) : (
                        <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                          {visibleCandidates.map((m) => {
                            const alreadyIn = existingSet.has(m.user_id);
                            const checked = alreadyIn || selectedMap.has(m.user_id);
                            return (
                              <div
                                key={m.user_id}
                                onClick={() => {
                                  if (!alreadyIn) toggleMember(m);
                                }}
                                style={{
                                  display: "flex",
                                  alignItems: "flex-start",
                                  gap: 10,
                                  padding: "8px 10px",
                                  borderRadius: 8,
                                  cursor: alreadyIn ? "not-allowed" : "pointer",
                                  background: alreadyIn
                                    ? "#fafafa"
                                    : checked
                                      ? "#f0f7ff"
                                      : "transparent",
                                  opacity: alreadyIn ? 0.65 : 1,
                                }}
                              >
                                <Checkbox
                                  checked={checked}
                                  disabled={alreadyIn}
                                  style={{ marginTop: 2 }}
                                />
                                <div style={{ flex: 1, minWidth: 0 }}>
                                  <MemberIdentityCell
                                    displayName={m.display_name}
                                    email={m.email}
                                    userId={m.user_id}
                                    employeeNo={m.employee_no}
                                    title={m.title}
                                    accountType={m.account_type}
                                    status={m.status}
                                    departmentIds={m.department_ids}
                                    deptPathMap={deptPathMap}
                                    compact
                                  />
                                </div>
                                {alreadyIn ? (
                                  <Tag
                                    icon={<CheckCircleOutlined />}
                                    color="default"
                                    style={{ marginInlineEnd: 0, flexShrink: 0 }}
                                  >
                                    {t("orgWorkspace.groupAlreadyMember")}
                                  </Tag>
                                ) : null}
                              </div>
                            );
                          })}
                        </div>
                      )}
                    </Spin>
                  </div>

                  <div style={{ display: "flex", justifyContent: "flex-end", paddingTop: 6 }}>
                    <Pagination
                      size="small"
                      simple={isMobile}
                      current={page}
                      pageSize={pageSize}
                      total={total}
                      showSizeChanger={!isMobile}
                      pageSizeOptions={["20", "50"]}
                      onChange={(p, ps) => {
                        setPage(ps !== pageSize ? 1 : p);
                        setPageSize(ps);
                      }}
                    />
                  </div>
                </div>

                {/* Right pane: selected queue */}
                <div
                  style={{
                    border: "1px solid #f0f0f0",
                    borderRadius: 12,
                    padding: 12,
                    display: "flex",
                    flexDirection: "column",
                    gap: 10,
                    minWidth: 0,
                  }}
                >
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                    }}
                  >
                    <Space size={6}>
                      <Typography.Text strong>
                        {t("orgWorkspace.selectedCount", { count: selectedList.length })}
                      </Typography.Text>
                      {selectedList.length > 0 ? (
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          ({t("orgWorkspace.managedAccount")} {selectedManagedCount} /{" "}
                          {t("orgWorkspace.personalAccount")}{" "}
                          {selectedList.length - selectedManagedCount})
                        </Typography.Text>
                      ) : null}
                    </Space>
                    {selectedList.length > 0 ? (
                      <Button
                        type="link"
                        size="small"
                        onClick={() => setSelectedMap(new Map())}
                      >
                        {t("orgWorkspace.clearSelection")}
                      </Button>
                    ) : null}
                  </div>

                  <div style={{ flex: 1, overflowY: "auto", maxHeight: isMobile ? 180 : 410 }}>
                    {selectedList.length === 0 ? (
                      <Empty
                        image={Empty.PRESENTED_IMAGE_SIMPLE}
                        description={t("orgWorkspace.groupPickerEmptySelected")}
                        style={{ margin: "48px 0" }}
                      />
                    ) : (
                      <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                        {selectedList.map((m) => (
                          <div
                            key={m.user_id}
                            style={{
                              display: "flex",
                              alignItems: "center",
                              justifyContent: "space-between",
                              gap: 8,
                              padding: "6px 10px",
                              borderRadius: 8,
                              background: "#fafafa",
                            }}
                          >
                            <div style={{ flex: 1, minWidth: 0 }}>
                              <MemberIdentityCell
                                displayName={m.display_name}
                                email={m.email}
                                userId={m.user_id}
                                employeeNo={m.employee_no}
                                accountType={m.account_type}
                                status={m.status}
                                compact
                              />
                            </div>
                            <Button
                              type="text"
                              size="small"
                              icon={<CloseOutlined />}
                              onClick={() => toggleMember(m)}
                            />
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            ),
          },
          {
            key: "paste",
            label: t("orgWorkspace.groupPickerPasteTab"),
            children: (
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Text type="secondary">
                  {t("orgWorkspace.groupPasteDesc")}
                </Typography.Text>
                <Input.TextArea
                  rows={5}
                  value={pasteText}
                  onChange={(e) => setPasteText(e.target.value)}
                  placeholder={t("orgWorkspace.groupPastePlaceholder")}
                />
                <Space>
                  <Button
                    type="primary"
                    ghost
                    loading={resolving}
                    onClick={() => void handleResolveIdentifiers()}
                  >
                    {t("orgWorkspace.groupPasteResolveBtn")}
                  </Button>
                  {hasResolved ? (
                    <Typography.Text type="secondary">
                      {t("orgWorkspace.groupPasteSummary", {
                        ready: newResolvedItems.length,
                        existing: existingResolvedItems.length,
                        missing: resolvedNotFound.length,
                      })}
                    </Typography.Text>
                  ) : null}
                </Space>

                {hasResolved
                  ? renderResolvedResult(
                      newResolvedItems,
                      resolvedNotFound,
                      pasteSelectedIds,
                      setPasteSelectedIds,
                    )
                  : null}
              </Space>
            ),
          },
          {
            key: "csv",
            label: t("orgWorkspace.groupPickerCsvTab"),
            children: (
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 12,
                    flexWrap: "wrap",
                  }}
                >
                  <Typography.Text type="secondary">
                    {t("orgWorkspace.groupCsvDesc")}
                  </Typography.Text>
                  <Button
                    icon={<DownloadOutlined />}
                    href={CSV_TEMPLATE_URL}
                    download={CSV_TEMPLATE_FILENAME}
                  >
                    {t("orgWorkspace.groupCsvDownloadTemplate")}
                  </Button>
                </div>

                <Upload.Dragger
                  accept=".csv,text/csv"
                  maxCount={1}
                  showUploadList={false}
                  disabled={csvResolving}
                  beforeUpload={(file) => handleCsvFile(file)}
                >
                  <p className="ant-upload-drag-icon">
                    <InboxOutlined />
                  </p>
                  <p className="ant-upload-text">
                    {t("orgWorkspace.groupCsvUploadTitle")}
                  </p>
                  <p className="ant-upload-hint">
                    {t("orgWorkspace.groupCsvUploadHint")}
                  </p>
                </Upload.Dragger>

                <Spin spinning={csvResolving}>
                  {csvFileName ? (
                    <Space wrap>
                      <Tag color="blue">{csvFileName}</Tag>
                      <Typography.Text type="secondary">
                        {t("orgWorkspace.groupCsvParsedInfo", {
                          count: csvParsedCount,
                        })}
                      </Typography.Text>
                      {csvHasResolved ? (
                        <Typography.Text type="secondary">
                          {t("orgWorkspace.groupPasteSummary", {
                            ready: newCsvItems.length,
                            existing: existingCsvItems.length,
                            missing: csvNotFound.length,
                          })}
                        </Typography.Text>
                      ) : null}
                    </Space>
                  ) : null}

                  {csvHasResolved ? (
                    <div style={{ marginTop: 12 }}>
                      {renderResolvedResult(
                        newCsvItems,
                        csvNotFound,
                        csvSelectedIds,
                        setCsvSelectedIds,
                      )}
                    </div>
                  ) : null}
                </Spin>
              </Space>
            ),
          },
        ]}
      />
    </Modal>
  );
}
