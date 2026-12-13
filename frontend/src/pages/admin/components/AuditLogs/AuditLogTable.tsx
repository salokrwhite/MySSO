import { Button, Card, Descriptions, Divider, Drawer, Space, Table, Tag, Tooltip, Typography } from "antd";
import type { TablePaginationConfig, TableRowSelection } from "antd/es/table/interface";
import { useState } from "react";
import type { AuditLog } from "../../types";
import { getRoleLabel } from "../../utils/roleLabel";
import { formatAdminDateTime } from "../../utils/time";
import {
  formatDetailFieldLabel,
  formatDetailValue,
  formatLogAction,
  getLogActionColor,
  summarizeDetail
} from "../../utils/logFormat";
import { useAdminI18n, type AdminTranslationKey } from "../../i18n";

type AuditLogTableProps = {
  logs: AuditLog[];
  title?: AdminTranslationKey;
  pagination?: false | TablePaginationConfig;
  rowSelection?: TableRowSelection<AuditLog>;
  loading?: boolean;
  cardless?: boolean;
};

export function AuditLogTable({
  logs,
  title = "admin.recentAuditLogs",
  pagination,
  rowSelection,
  loading = false,
  cardless = false
}: AuditLogTableProps) {
  const { t, tDynamic } = useAdminI18n();
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);

  const table = (
    <>
      <Table<AuditLog>
        rowKey="id"
        dataSource={logs}
        rowSelection={rowSelection}
        loading={loading}
        scroll={{ x: 1180 }}
        pagination={pagination ?? { pageSize: 5 }}
        columns={[
          {
            title: t("admin.time"),
            dataIndex: "created_at",
            width: 195,
            render: (value: string) => (
              <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value)}</span>
            )
          },
          {
            title: t("admin.action2"),
            dataIndex: "action",
            width: 210,
            render: (value: string) => (
              <Tooltip title={value}>
                <Tag color={getLogActionColor(value)}>{formatLogAction(value, tDynamic)}</Tag>
              </Tooltip>
            )
          },
          {
            title: t("admin.actor"),
            dataIndex: "actor_id",
            width: 340,
            render: (value: string) =>
              value ? (
                <Typography.Text copyable={{ text: value }} style={{ whiteSpace: "nowrap" }}>
                  {value}
                </Typography.Text>
              ) : (
                "-"
              )
          },
          {
            title: t("admin.role"),
            dataIndex: "actor_role",
            width: 110,
            render: (value: string) => <Tag>{getRoleLabel(value, tDynamic)}</Tag>
          },
          {
            title: t("admin.summary"),
            dataIndex: "detail",
            ellipsis: true,
            render: (value: Record<string, unknown> | undefined) => (
              <Typography.Text type="secondary" ellipsis>
                {summarizeDetail(value, tDynamic)}
              </Typography.Text>
            )
          },
          {
            title: t("admin.actions"),
            fixed: "right",
            width: 90,
            render: (_, record) => (
              <Button type="link" size="small" style={{ padding: 0 }} onClick={() => setSelectedLog(record)}>
                {t("admin.details")}
              </Button>
            )
          }
        ]}
      />

      <Drawer
        title={t("admin.auditLogDetails")}
        open={Boolean(selectedLog)}
        width={680}
        placement="right"
        onClose={() => setSelectedLog(null)}
      >
        {selectedLog ? (
          <>
            <Descriptions bordered size="small" column={1}>
              <Descriptions.Item label={t("admin.logId")}>
                <Typography.Text copyable={{ text: selectedLog.id }}>
                  {selectedLog.id}
                </Typography.Text>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.time")}>
                {formatAdminDateTime(selectedLog.created_at)}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.action2")}>
                <Space wrap size={8}>
                  <Tag color={getLogActionColor(selectedLog.action)}>{formatLogAction(selectedLog.action, tDynamic)}</Tag>
                  <Typography.Text type="secondary">
                    {selectedLog.action}
                  </Typography.Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.actor")}>
                {selectedLog.actor_id ? (
                  <Typography.Text copyable={{ text: selectedLog.actor_id }}>
                    {selectedLog.actor_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.role")}>
                <Tag>{getRoleLabel(selectedLog.actor_role, tDynamic)}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.target")}>
                {selectedLog.target_id ? (
                  <Typography.Text copyable={{ text: selectedLog.target_id }}>
                    {selectedLog.target_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
            </Descriptions>

            {selectedLog.detail && Object.keys(selectedLog.detail).length > 0 ? (
              <>
                <Divider orientation="left" orientationMargin={0}>
                  {t("admin.keyFields")}
                </Divider>
                <Descriptions bordered size="small" column={1}>
                  {Object.entries(selectedLog.detail).map(([key, value]) => (
                    <Descriptions.Item key={key} label={formatDetailFieldLabel(key, tDynamic)}>
                      <Typography.Text style={{ wordBreak: "break-all" }}>
                        {formatDetailValue(value)}
                      </Typography.Text>
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </>
            ) : null}

            <Divider orientation="left" orientationMargin={0}>
              {t("admin.rawLogJson")}
            </Divider>
            <Typography.Paragraph
              copyable={{ text: JSON.stringify(selectedLog, null, 2) }}
              style={{ marginBottom: 0 }}
            >
              <pre
                style={{
                  margin: 0,
                  padding: 12,
                  borderRadius: 6,
                  background: "#f5f5f5",
                  fontSize: 12,
                  overflowX: "auto",
                  maxHeight: 320
                }}
              >
                {JSON.stringify(selectedLog, null, 2)}
              </pre>
            </Typography.Paragraph>
          </>
        ) : null}
      </Drawer>
    </>
  );

  if (cardless) {
    return table;
  }

  return <Card title={t(title)}>{table}</Card>;
}
