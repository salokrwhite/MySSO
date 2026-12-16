import { Card, Grid, Input, Space } from "antd";
import { useEffect, useState } from "react";
import { useAdminI18n } from "../../i18n";
import type { EmailSendLog } from "../../types";
import { BatchActions } from "./BatchActions";
import { EmailSendLogsTable } from "./EmailSendLogsTable";

type EmailSendLogsPanelProps = {
  logs: EmailSendLog[];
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

export function EmailSendLogsPanel({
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
  onDeleteAll
}: EmailSendLogsPanelProps) {
  const { t } = useAdminI18n();
  const [keywordInput, setKeywordInput] = useState(keyword);
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.md;

  useEffect(() => {
    setKeywordInput(keyword);
  }, [keyword]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (keywordInput !== keyword) {
        onKeywordChange(keywordInput);
      }
    }, 300);
    return () => window.clearTimeout(timer);
  }, [keyword, keywordInput, onKeywordChange]);

  return (
    <Card
      title={t("admin.emailSendLogs")}
      styles={{ body: { padding: isMobile ? 16 : 24 } }}
    >
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Input.Search
          allowClear
          placeholder={t("admin.searchByTargetEmail")}
          value={keywordInput}
          onChange={(event) => {
            setKeywordInput(event.target.value);
          }}
          onSearch={(val) => {
            setKeywordInput(val);
            onKeywordChange(val);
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
        <EmailSendLogsTable
          logs={logs}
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
            onChange: (selectedRowKeys) => setSelectedLogIds(selectedRowKeys as string[])
          }}
        />
      </Space>
    </Card>
  );
}
