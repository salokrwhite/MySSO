import { Card, Grid, Input, Space } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useAdminI18n } from "../../i18n";
import type { EmailSendLog } from "../../types";
import { BatchActions } from "./BatchActions";
import { EmailSendLogsTable } from "./EmailSendLogsTable";

type EmailSendLogsPanelProps = {
  logs: EmailSendLog[];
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
  const [keyword, setKeyword] = useState("");
  const [current, setCurrent] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.md;

  const filteredLogs = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase();
    if (!normalizedKeyword) {
      return logs;
    }
    return logs.filter((item) => item.target_email.toLowerCase().includes(normalizedKeyword));
  }, [keyword, logs]);

  useEffect(() => {
    const maxPage = Math.max(1, Math.ceil(filteredLogs.length / pageSize));
    if (current > maxPage) {
      setCurrent(maxPage);
    }
  }, [current, filteredLogs.length, pageSize]);

  return (
    <Card title={t("admin.emailSendLogs")}>
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Input.Search
          allowClear
          placeholder={t("admin.searchByTargetEmail")}
          value={keyword}
          onChange={(event) => {
            setKeyword(event.target.value);
            setCurrent(1);
          }}
          style={{ width: isMobile ? "100%" : 280, maxWidth: "100%" }}
        />
        <BatchActions
          selectedCount={selectedLogIds.length}
          loading={deletingLogs}
          refreshing={refreshing}
          onRefresh={onRefresh}
          onDelete={onBatchDelete}
          totalCount={logs.length}
          deletingAll={deletingAllLogs}
          onDeleteAll={onDeleteAll}
          align={isMobile ? "start" : "end"}
        />
        <EmailSendLogsTable
          logs={filteredLogs}
          pagination={{
            current,
            pageSize,
            showSizeChanger: true,
            pageSizeOptions: ["10", "20", "50", "100"],
            onChange: (page, nextPageSize) => {
              setCurrent(page);
              if (nextPageSize && nextPageSize !== pageSize) {
                setPageSize(nextPageSize);
              }
            },
            onShowSizeChange: (_, nextPageSize) => {
              setCurrent(1);
              setPageSize(nextPageSize);
            }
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
