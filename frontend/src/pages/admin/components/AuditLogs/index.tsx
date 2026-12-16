import { Card, Grid } from "antd";
import type { AuditLog } from "../../types";
import { BatchActions } from "./BatchActions";
import { AuditLogTable } from "./AuditLogTable";
import { useAdminI18n } from "../../i18n";

type AuditLogsPanelProps = {
  logs: AuditLog[];
  logsTotal: number;
  currentPage: number;
  pageSize: number;
  selectedAuditLogIds: string[];
  setSelectedAuditLogIds: (value: string[]) => void;
  deletingAuditLogs: boolean;
  deletingAllAuditLogs: boolean;
  refreshing: boolean;
  onPageChange: (page: number, pageSize: number) => void;
  onBatchDelete: () => void;
  onDeleteAll: () => void;
};

export function AuditLogsPanel({
  logs,
  logsTotal,
  currentPage,
  pageSize,
  selectedAuditLogIds,
  setSelectedAuditLogIds,
  deletingAuditLogs,
  deletingAllAuditLogs,
  refreshing,
  onPageChange,
  onBatchDelete,
  onDeleteAll
}: AuditLogsPanelProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  return (
    <Card
      title={t("admin.auditLogList")}
      styles={{ body: { padding: isMobile ? 16 : 24 } }}
    >
      <BatchActions
        selectedCount={selectedAuditLogIds.length}
        loading={deletingAuditLogs}
        onDelete={onBatchDelete}
        totalCount={logsTotal}
        deletingAll={deletingAllAuditLogs}
        onDeleteAll={onDeleteAll}
      />
      <AuditLogTable
        logs={logs}
        cardless
        pagination={{
          current: currentPage,
          pageSize,
          total: logsTotal,
          showSizeChanger: true,
          pageSizeOptions: ["10", "20", "50", "100"],
          showTotal: (total, range) => `${range[0]}-${range[1]} / ${total}`,
          onChange: (page, nextPageSize) => onPageChange(page, nextPageSize || pageSize),
          onShowSizeChange: (_, nextPageSize) => onPageChange(1, nextPageSize)
        }}
        loading={refreshing}
        rowSelection={{
          selectedRowKeys: selectedAuditLogIds,
          onChange: (selectedRowKeys) => setSelectedAuditLogIds(selectedRowKeys as string[])
        }}
      />
    </Card>
  );
}
