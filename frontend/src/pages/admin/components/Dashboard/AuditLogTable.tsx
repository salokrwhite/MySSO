import { Card, Table } from "antd";
import type { AuditLog } from "../../types";
import { useAdminI18n } from "../../i18n";

type AuditLogTableProps = {
  logs: AuditLog[];
};

export function AuditLogTable({ logs }: AuditLogTableProps) {
  const { t } = useAdminI18n();
  return (
    <Card title={t("admin.recentAuditLogs")}>
      <Table
        rowKey="id"
        dataSource={logs}
        scroll={{ x: 720 }}
        pagination={{ pageSize: 5 }}
        columns={[
          { title: t("admin.action2"), dataIndex: "action", width: 180, ellipsis: true },
          { title: t("admin.role"), dataIndex: "actor_role", width: 120 },
          { title: t("admin.target"), dataIndex: "target_id", width: 220, ellipsis: true },
          { title: t("admin.time"), dataIndex: "created_at", width: 180, ellipsis: true }
        ]}
      />
    </Card>
  );
}
