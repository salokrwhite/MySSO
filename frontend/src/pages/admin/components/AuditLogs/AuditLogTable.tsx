import { Button, Card, Checkbox, Descriptions, Divider, Drawer, Empty, Grid, List, Space, Table, Tag, Tooltip, Typography } from "antd";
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
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);

  const selectedKeys = new Set(
    (rowSelection?.selectedRowKeys || []).map((k) => String(k)),
  );
  const mobilePagination =
    pagination && typeof pagination === "object"
      ? {
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: pagination.total,
          simple: true,
          onChange: pagination.onChange,
        }
      : pagination === false
        ? false
        : { pageSize: 5, simple: true };

  const table = (
    <>
      {isMobile ? (
        <List<AuditLog>
          loading={loading}
          dataSource={logs}
          locale={{ emptyText: <Empty /> }}
          pagination={mobilePagination}
          renderItem={(record) => {
            const checked = selectedKeys.has(record.id);
            return (
              <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                <Card
                  size="small"
                  style={{
                    width: "100%",
                    borderRadius: 12,
                    border: "1px solid rgba(18, 38, 58, 0.08)",
                  }}
                >
                  <Space direction="vertical" size={8} style={{ width: "100%" }}>
                    <div
                      style={{
                        display: "flex",
                        justifyContent: "space-between",
                        alignItems: "flex-start",
                        gap: 8,
                      }}
                    >
                      <Space size={8} align="start" style={{ minWidth: 0, flex: 1 }}>
                        {rowSelection?.onChange ? (
                          <Checkbox
                            checked={checked}
                            style={{ marginTop: 2 }}
                            onChange={(event) => {
                              const nextKeys = event.target.checked
                                ? Array.from(new Set([...selectedKeys, record.id]))
                                : Array.from(selectedKeys).filter((k) => k !== record.id);
                              const nextRows = logs.filter((item) => nextKeys.includes(item.id));
                              rowSelection.onChange?.(nextKeys, nextRows, { type: "single" });
                            }}
                          />
                        ) : null}
                        <Space size={[4, 4]} wrap>
                          <Tag color={getLogActionColor(record.action)} style={{ marginInlineEnd: 0 }}>
                            {formatLogAction(record.action, tDynamic)}
                          </Tag>
                          <Tag style={{ marginInlineEnd: 0 }}>
                            {getRoleLabel(record.actor_role, tDynamic)}
                          </Tag>
                        </Space>
                      </Space>
                      <Button
                        type="link"
                        size="small"
                        style={{ padding: 0, flexShrink: 0 }}
                        onClick={() => setSelectedLog(record)}
                      >
                        {t("admin.details")}
                      </Button>
                    </div>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {formatAdminDateTime(record.created_at)}
                    </Typography.Text>
                    {record.actor_id ? (
                      <div style={{ fontSize: 12 }}>
                        <Typography.Text type="secondary">{t("admin.actor")}: </Typography.Text>
                        <Typography.Text copyable={{ text: record.actor_id }} style={{ wordBreak: "break-all" }}>
                          {record.actor_id}
                        </Typography.Text>
                      </div>
                    ) : null}
                    <Typography.Text type="secondary" style={{ fontSize: 12, wordBreak: "break-word" }}>
                      {summarizeDetail(record.detail, tDynamic)}
                    </Typography.Text>
                  </Space>
                </Card>
              </List.Item>
            );
          }}
        />
      ) : (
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
      )}

      <Drawer
        title={t("admin.auditLogDetails")}
        open={Boolean(selectedLog)}
        width={isMobile ? "100%" : 680}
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
                <Divider titlePlacement="start">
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

            <Divider titlePlacement="start">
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
