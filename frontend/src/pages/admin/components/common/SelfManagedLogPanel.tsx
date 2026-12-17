import {
  Button,
  Card,
  Checkbox,
  Empty,
  Grid,
  Input,
  List,
  Table,
} from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { useLogBulkActions } from "../../hooks/useLogBulkActions";
import { useAdminI18n, type AdminTranslationKey } from "../../i18n";
import { LogToolbarBatchActions } from "./LogToolbarBatchActions";

export type SelfManagedLogPanelProps<T extends { id: string }> = {
  messageApi: MessageInstance;
  setError: (value?: string) => void;
  searchPlaceholder: string;
  searchWidth?: number;
  filterKey?: string;
  renderExtraFilters?: (ctx: {
    isMobile: boolean;
    resetToFirstPage: () => void;
  }) => ReactNode;
  fetchPage: (query: {
    page: number;
    pageSize: number;
    keyword: string;
  }) => Promise<{ items?: T[]; total?: number }>;
  batchDeleteRequest: (logIds: string[]) => Promise<unknown>;
  deleteAllRequest: () => Promise<{ deleted?: number }>;
  bulkDeleteI18nKeys: {
    confirmBatchTitle: AdminTranslationKey;
    confirmBatchContent: AdminTranslationKey;
    batchSuccess: AdminTranslationKey;
    batchError: AdminTranslationKey;
  };
  columns: ColumnsType<T>;
  scrollX: number;
  renderMobileCardContent: (
    record: T,
    ctx: { checkbox: ReactNode; isMobile: boolean },
  ) => ReactNode;
  extraOverlay?: (ctx: { isMobile: boolean }) => ReactNode;
};

export function SelfManagedLogPanel<T extends { id: string }>({
  messageApi,
  setError,
  searchPlaceholder,
  searchWidth = 280,
  filterKey = "",
  renderExtraFilters,
  fetchPage,
  batchDeleteRequest,
  deleteAllRequest,
  bulkDeleteI18nKeys,
  columns,
  scrollX,
  renderMobileCardContent,
  extraOverlay,
}: SelfManagedLogPanelProps<T>) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const [items, setItems] = useState<T[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState("");
  const [appliedKeyword, setAppliedKeyword] = useState("");
  const [loading, setLoading] = useState(false);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  const resetToFirstPage = useCallback(() => {
    setPage(1);
  }, []);

  useEffect(() => {
    setSelectedIds([]);
  }, [appliedKeyword, filterKey, page, pageSize]);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchPage({
        page,
        pageSize,
        keyword: appliedKeyword,
      });
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : t("admin.failedToLoadData"),
      );
    } finally {
      setLoading(false);
    }
  }, [appliedKeyword, fetchPage, page, pageSize, setError, t]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  useEffect(() => {
    if (loading || page <= 1 || items.length > 0) {
      return;
    }
    const lastPage = Math.max(1, Math.ceil(total / pageSize));
    if (page > lastPage) {
      setPage(lastPage);
    }
  }, [items.length, loading, page, pageSize, total]);

  const {
    deletingLogs,
    confirmBatchDelete,
    deletingAllLogs,
    confirmDeleteAll,
  } = useLogBulkActions({
    selectedIds,
    setSelectedIds,
    reload: loadData,
    currentPage: page,
    setPage,
    setError,
    messageApi,
    batchDeleteRequest,
    deleteAllRequest,
    i18nKeys: bulkDeleteI18nKeys,
  });

  const selectedKeySet = new Set(selectedIds);
  const extraFiltersNode = renderExtraFilters?.({
    isMobile,
    resetToFirstPage,
  });

  return (
    <Card styles={{ body: { padding: isMobile ? 16 : 24 } }}>
      <div
        style={{
          display: "flex",
          flexDirection: isMobile ? "column" : "row",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          flexWrap: "wrap",
          gap: 12,
          marginBottom: isMobile ? 4 : 16,
        }}
      >
        <div
          style={{
            display: "flex",
            flexDirection: isMobile && extraFiltersNode ? "column" : "row",
            gap: 8,
            flexWrap: "wrap",
            width: isMobile ? "100%" : undefined,
          }}
        >
          <Input.Search
            allowClear
            style={{
              width: isMobile ? "100%" : searchWidth,
              flex: isMobile && !extraFiltersNode ? "1 1 200px" : undefined,
            }}
            value={keyword}
            placeholder={searchPlaceholder}
            onChange={(e) => {
              setKeyword(e.target.value);
              if (!e.target.value) {
                setAppliedKeyword("");
                setPage(1);
              }
            }}
            onSearch={(val) => {
              setAppliedKeyword(val.trim());
              setPage(1);
            }}
          />
          {extraFiltersNode ? (
            <div
              style={{
                display: "flex",
                gap: 8,
                flexWrap: "wrap",
                width: isMobile ? "100%" : undefined,
              }}
            >
              {extraFiltersNode}
              <Button onClick={() => void loadData()} loading={loading}>
                {t("admin.refresh")}
              </Button>
            </div>
          ) : (
            <Button onClick={() => void loadData()} loading={loading}>
              {t("admin.refresh")}
            </Button>
          )}
        </div>
        <LogToolbarBatchActions
          selectedCount={selectedIds.length}
          loading={deletingLogs}
          onDelete={confirmBatchDelete}
          totalCount={total}
          deletingAll={deletingAllLogs}
          onDeleteAll={confirmDeleteAll}
          noMarginBottom={!isMobile}
        />
      </div>

      {isMobile ? (
        <List<T>
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            simple: true,
            onChange: (nextPage, nextSize) => {
              if (nextSize && nextSize !== pageSize) {
                setPage(1);
                setPageSize(nextSize);
              } else {
                setPage(nextPage);
              }
            },
          }}
          renderItem={(record) => {
            const checked = selectedKeySet.has(record.id);
            const checkbox = (
              <Checkbox
                checked={checked}
                style={{ marginTop: 2 }}
                onChange={(event) => {
                  const nextKeys = event.target.checked
                    ? Array.from(new Set([...selectedIds, record.id]))
                    : selectedIds.filter((k) => k !== record.id);
                  setSelectedIds(nextKeys);
                }}
              />
            );
            return (
              <List.Item
                style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}
              >
                <Card
                  size="small"
                  style={{
                    width: "100%",
                    borderRadius: 12,
                    border: "1px solid rgba(18, 38, 58, 0.08)",
                  }}
                >
                  {renderMobileCardContent(record, { checkbox, isMobile })}
                </Card>
              </List.Item>
            );
          }}
        />
      ) : (
        <Table<T>
          rowKey="id"
          loading={loading}
          dataSource={items}
          scroll={{ x: scrollX }}
          rowSelection={{
            selectedRowKeys: selectedIds,
            onChange: (keys) => setSelectedIds(keys.map(String)),
          }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (count) => t("admin.totalRecords", { count }),
            onChange: (nextPage, nextSize) => {
              if (nextSize && nextSize !== pageSize) {
                setPage(1);
                setPageSize(nextSize);
              } else {
                setPage(nextPage);
              }
            },
          }}
          columns={columns}
        />
      )}

      {extraOverlay?.({ isMobile })}
    </Card>
  );
}
