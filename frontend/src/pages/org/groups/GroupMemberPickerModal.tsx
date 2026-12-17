import {
  ApartmentOutlined,
  CheckCircleOutlined,
  CloseOutlined,
  DownloadOutlined,
  InboxOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import {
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
import { useDebouncedValue } from "../../../hooks/useDebouncedValue";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import { orgApi } from "../services/orgApi";
import type {
  OrgDepartmentItem,
  OrgGroupItem,
  OrgMemberItem,
} from "../types";
import {
  CSV_TEMPLATE_FILENAME,
  CSV_TEMPLATE_URL,
  MAX_CSV_FILE_BYTES,
  parseGroupMembersCsv,
} from "./csvImport";
import { buildDeptPathMap, buildDeptTreeSelectData } from "./deptTreeUtils";
import { MemberIdentityCell } from "./MemberIdentityCell";
import {
  ResolvedIdentifierResultList,
  useResolvedIdentifierSelection,
} from "./useResolvedIdentifierSelection";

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
  const [activeTab, setActiveTab] = useState<"browse" | "paste" | "csv">(
    "browse",
  );

  // Browse tab state
  const [keywordInput, setKeywordInput] = useState("");
  const keyword = useDebouncedValue(keywordInput.trim(), 300);
  const [appliedKeyword, setAppliedKeyword] = useState("");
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

  // Paste & CSV shared resolution hooks
  const [pasteText, setPasteText] = useState("");
  const pasteResolution = useResolvedIdentifierSelection(
    orgId,
    group?.id,
    messageApi,
  );

  const [csvFileName, setCsvFileName] = useState("");
  const [csvParsedCount, setCsvParsedCount] = useState(0);
  const csvResolution = useResolvedIdentifierSelection(
    orgId,
    group?.id,
    messageApi,
  );

  const [submitting, setSubmitting] = useState(false);
  const reqSeqRef = useRef(0);

  if (keyword !== appliedKeyword) {
    setAppliedKeyword(keyword);
    if (page !== 1) {
      setPage(1);
    }
  }

  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );
  const deptPathMap = useMemo(
    () => buildDeptPathMap(departments),
    [departments],
  );

  const resetPaste = pasteResolution.reset;
  const resetCsv = csvResolution.reset;

  const sessionKey = open && group ? `${orgId}:${group.id}` : "";
  const [appliedSessionKey, setAppliedSessionKey] = useState(sessionKey);
  if (sessionKey !== appliedSessionKey) {
    setAppliedSessionKey(sessionKey);
    if (sessionKey) {
      setActiveTab("browse");
      setKeywordInput("");
      setAppliedKeyword("");
      setDepartmentId("");
      setAccountTypeFilter("all");
      setPage(1);
      setSelectedMap(new Map());
      setPasteText("");
      setCsvFileName("");
      setCsvParsedCount(0);
    }
  }

  useEffect(() => {
    if (!open) return;
    resetPaste();
    resetCsv();
  }, [open, group?.id, resetCsv, resetPaste]);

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
        "",
        accountTypeFilter === "all" ? "" : accountTypeFilter,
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
  }, [
    accountTypeFilter,
    departmentId,
    group,
    keyword,
    messageApi,
    open,
    orgId,
    page,
    pageSize,
    t,
  ]);

  useEffect(() => {
    void loadCandidates();
  }, [loadCandidates]);

  const selectableOnPage = useMemo(
    () => candidates.filter((m) => !existingSet.has(m.user_id)),
    [candidates, existingSet],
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
    await pasteResolution.resolveIdentifiers(rawList);
  }

  async function handleCsvFile(file: File) {
    if (!group) return false;
    if (file.size > MAX_CSV_FILE_BYTES) {
      messageApi.warning(t("orgWorkspace.csvFileTooLarge"));
      return false;
    }
    try {
      const text = await file.text();
      const parsed = parseGroupMembersCsv(text);
      if (parsed.identifiers.length === 0) {
        messageApi.warning(t("orgWorkspace.groupCsvEmptyError"));
        setCsvFileName(file.name);
        setCsvParsedCount(0);
        csvResolution.reset();
        return false;
      }
      if (parsed.identifiers.length > 1000) {
        messageApi.warning(t("orgWorkspace.groupCsvLimitError"));
        return false;
      }
      setCsvFileName(file.name);
      setCsvParsedCount(parsed.identifiers.length);
      await csvResolution.resolveIdentifiers(parsed.identifiers);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    }
    return false;
  }

  async function handleConfirm() {
    if (!group) return;
    const targetUserIds =
      activeTab === "browse"
        ? Array.from(selectedMap.keys())
        : activeTab === "paste"
          ? pasteResolution.selectedIds
          : csvResolution.selectedIds;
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
        ? pasteResolution.selectedIds.length
        : csvResolution.selectedIds.length;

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
                      onChange={(v) => {
                        setAccountTypeFilter(v);
                        setPage(1);
                      }}
                      style={{
                        flex: isMobile ? "1 1 calc(50% - 4px)" : "0 0 132px",
                        minWidth: isMobile ? 120 : 132,
                      }}
                      options={[
                        {
                          value: "all",
                          label: t("orgWorkspace.allAccountTypes"),
                        },
                        {
                          value: "managed",
                          label: t("orgWorkspace.managedAccount"),
                        },
                        {
                          value: "personal",
                          label: t("orgWorkspace.personalAccount"),
                        },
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
                        selectableOnPage.some((m) =>
                          selectedMap.has(m.user_id),
                        ) && !allPageSelected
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

                  <div
                    style={{
                      flex: 1,
                      overflowY: "auto",
                      maxHeight: isMobile ? 240 : 340,
                    }}
                  >
                    <Spin spinning={loadingCandidates}>
                      {candidates.length === 0 ? (
                        <Empty
                          image={Empty.PRESENTED_IMAGE_SIMPLE}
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
                          {candidates.map((m) => {
                            const alreadyIn = existingSet.has(m.user_id);
                            const checked =
                              alreadyIn || selectedMap.has(m.user_id);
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
                                    style={{
                                      marginInlineEnd: 0,
                                      flexShrink: 0,
                                    }}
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

                  <div
                    style={{
                      display: "flex",
                      justifyContent: "flex-end",
                      paddingTop: 6,
                    }}
                  >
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
                        {t("orgWorkspace.selectedCount", {
                          count: selectedList.length,
                        })}
                      </Typography.Text>
                      {selectedList.length > 0 ? (
                        <Typography.Text
                          type="secondary"
                          style={{ fontSize: 12 }}
                        >
                          ({t("orgWorkspace.managedAccount")}{" "}
                          {selectedManagedCount} /{" "}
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

                  <div
                    style={{
                      flex: 1,
                      overflowY: "auto",
                      maxHeight: isMobile ? 180 : 410,
                    }}
                  >
                    {selectedList.length === 0 ? (
                      <Empty
                        image={Empty.PRESENTED_IMAGE_SIMPLE}
                        description={t("orgWorkspace.groupPickerEmptySelected")}
                        style={{ margin: "48px 0" }}
                      />
                    ) : (
                      <div
                        style={{
                          display: "flex",
                          flexDirection: "column",
                          gap: 6,
                        }}
                      >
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
                  onChange={(e) => {
                    setPasteText(e.target.value);
                    pasteResolution.reset();
                  }}
                  placeholder={t("orgWorkspace.groupPastePlaceholder")}
                />
                <Space>
                  <Button
                    type="primary"
                    ghost
                    loading={pasteResolution.resolving}
                    onClick={() => void handleResolveIdentifiers()}
                  >
                    {t("orgWorkspace.groupPasteResolveBtn")}
                  </Button>
                  {pasteResolution.hasResolved ? (
                    <Typography.Text type="secondary">
                      {t("orgWorkspace.groupPasteSummary", {
                        ready: pasteResolution.newItems.length,
                        existing: pasteResolution.existingItems.length,
                        missing: pasteResolution.notFound.length,
                      })}
                    </Typography.Text>
                  ) : null}
                </Space>

                {pasteResolution.hasResolved ? (
                  <ResolvedIdentifierResultList
                    readyItems={pasteResolution.newItems}
                    notFoundItems={pasteResolution.notFound}
                    selectedIds={pasteResolution.selectedIds}
                    onSelectIds={pasteResolution.setSelectedIds}
                    messageApi={messageApi}
                  />
                ) : null}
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
                  disabled={csvResolution.resolving}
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

                <Spin spinning={csvResolution.resolving}>
                  {csvFileName ? (
                    <Space wrap>
                      <Tag color="blue">{csvFileName}</Tag>
                      <Typography.Text type="secondary">
                        {t("orgWorkspace.groupCsvParsedInfo", {
                          count: csvParsedCount,
                        })}
                      </Typography.Text>
                      {csvResolution.hasResolved ? (
                        <Typography.Text type="secondary">
                          {t("orgWorkspace.groupPasteSummary", {
                            ready: csvResolution.newItems.length,
                            existing: csvResolution.existingItems.length,
                            missing: csvResolution.notFound.length,
                          })}
                        </Typography.Text>
                      ) : null}
                    </Space>
                  ) : null}

                  {csvResolution.hasResolved ? (
                    <div style={{ marginTop: 12 }}>
                      <ResolvedIdentifierResultList
                        readyItems={csvResolution.newItems}
                        notFoundItems={csvResolution.notFound}
                        selectedIds={csvResolution.selectedIds}
                        onSelectIds={csvResolution.setSelectedIds}
                        messageApi={messageApi}
                      />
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
