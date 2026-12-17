import { Card, Grid, Input, Space } from "antd";
import { useEffect, useRef, useState } from "react";
import { useDebouncedValue } from "../../../../hooks/useDebouncedValue";
import { BatchActions } from "./BatchActions";
import { SendLogsTable, type BaseSendLogItem } from "./SendLogsTable";

export type SendLogsPanelProps<T extends BaseSendLogItem> = {
  cardTitle: string;
  searchPlaceholder: string;
  targetColumnTitle: string;
  targetDataIndex: keyof T & string;
  getTargetValue: (record: T) => string;
  shouldShowMobileAccountEmail?: (record: T) => boolean;
  logs: T[];
  totalCount: number;
  currentPage: number;
  pageSize: number;
  keyword: string;
  onPageChange: (page: number, pageSize: number) => void;
  onKeywordChange: (keyword: string) => void;
  selectedLogIds: string[];
  setSelectedLogIds: (value: string[]) => void;
  deletingLogs: boolean;
  deletingAllLogs: boolean;
  refreshing: boolean;
  onRefresh: () => void;
  onBatchDelete: () => void;
  onDeleteAll: () => void;
};

export function SendLogsPanel<T extends BaseSendLogItem>({
  cardTitle,
  searchPlaceholder,
  targetColumnTitle,
  targetDataIndex,
  getTargetValue,
  shouldShowMobileAccountEmail,
  logs,
  totalCount,
  currentPage,
  pageSize,
  keyword,
  onPageChange,
  onKeywordChange,
  selectedLogIds,
  setSelectedLogIds,
  deletingLogs,
  deletingAllLogs,
  refreshing,
  onRefresh,
  onBatchDelete,
  onDeleteAll,
}: SendLogsPanelProps<T>) {
  const [keywordInput, setKeywordInput] = useState(keyword);
  const debouncedKeyword = useDebouncedValue(keywordInput, 300);
  const lastEmittedRef = useRef(keyword);
  const onKeywordChangeRef = useRef(onKeywordChange);
  onKeywordChangeRef.current = onKeywordChange;
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  useEffect(() => {
    if (keyword !== lastEmittedRef.current) {
      lastEmittedRef.current = keyword;
      setKeywordInput(keyword);
    }
  }, [keyword]);

  useEffect(() => {
    if (
      debouncedKeyword === keywordInput &&
      debouncedKeyword !== lastEmittedRef.current
    ) {
      lastEmittedRef.current = debouncedKeyword;
      onKeywordChangeRef.current(debouncedKeyword);
    }
  }, [debouncedKeyword, keywordInput]);

  return (
    <Card title={cardTitle} styles={{ body: { padding: isMobile ? 16 : 24 } }}>
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Input.Search
          allowClear
          placeholder={searchPlaceholder}
          value={keywordInput}
          onChange={(event) => {
            setKeywordInput(event.target.value);
          }}
          onSearch={(val) => {
            setKeywordInput(val);
            if (val !== lastEmittedRef.current) {
              lastEmittedRef.current = val;
              onKeywordChangeRef.current(val);
            }
          }}
          style={{ width: isMobile ? "100%" : 280, maxWidth: "100%" }}
        />
        <BatchActions
          selectedCount={selectedLogIds.length}
          loading={deletingLogs}
          refreshing={refreshing}
          onRefresh={onRefresh}
          onDelete={onBatchDelete}
          totalCount={totalCount}
          deletingAll={deletingAllLogs}
          onDeleteAll={onDeleteAll}
          align={isMobile ? "start" : "end"}
        />
        <SendLogsTable<T>
          logs={logs}
          targetColumnTitle={targetColumnTitle}
          targetDataIndex={targetDataIndex}
          getTargetValue={getTargetValue}
          shouldShowMobileAccountEmail={shouldShowMobileAccountEmail}
          pagination={{
            current: currentPage,
            pageSize,
            total: totalCount,
            showSizeChanger: true,
            pageSizeOptions: ["10", "20", "50", "100"],
            onChange: (page, nextPageSize) => {
              onPageChange(
                nextPageSize && nextPageSize !== pageSize ? 1 : page,
                nextPageSize || pageSize,
              );
            },
          }}
          rowSelection={{
            selectedRowKeys: selectedLogIds,
            onChange: (selectedRowKeys) =>
              setSelectedLogIds(selectedRowKeys as string[]),
          }}
        />
      </Space>
    </Card>
  );
}
