import { Button, Card, Checkbox, Descriptions, Divider, Drawer, Empty, Grid, List, Space, Table, Tag, Tooltip, Typography } from "antd";
import { useState } from "react";
import type { DeveloperAccessLog } from "../../types";
import { BatchActions } from "../AuditLogs/BatchActions";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";
import {
  formatDetailFieldLabel,
  formatDetailValue,
  formatLogAction,
  formatTargetType,
  getLogActionColor,
  summarizeDetail
} from "../../utils/logFormat";
import { useAdminI18n } from "../../i18n";

type DeveloperAccessLogsPanelProps = {
  logs: DeveloperAccessLog[];
  logsTotal: number;
  currentPage: number;
  pageSize: number;
  selectedLogIds: string[];
  setSelectedLogIds: (value: string[]) => void;
  deletingLogs: boolean;
  deletingAllLogs: boolean;
  refreshing: boolean;
  onPageChange: (page: number, pageSize: number) => void;
  onBatchDelete: () => void;
  onDeleteAll: () => void;
};

export function DeveloperAccessLogsPanel({
  logs,
  logsTotal,
  currentPage,
  pageSize,
  selectedLogIds,
  setSelectedLogIds,
  deletingLogs,
  deletingAllLogs,
  refreshing,
  onPageChange,
  onBatchDelete,
  onDeleteAll
}: DeveloperAccessLogsPanelProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [selectedLog, setSelectedLog] = useState<DeveloperAccessLog | null>(null);
  const selectedKeySet = new Set(selectedLogIds);

  return (
    <Card
      title={t("admin.developerAccessLogs")}
      styles={{ body: { padding: isMobile ? 16 : 24 } }}
    >
      <BatchActions
        selectedCount={selectedLogIds.length}
        loading={deletingLogs}
        onDelete={onBatchDelete}
        totalCount={logsTotal}
        deletingAll={deletingAllLogs}
        onDeleteAll={onDeleteAll}
      />
      {isMobile ? (
        <List<DeveloperAccessLog>
          loading={refreshing}
          dataSource={logs}
          locale={{ emptyText: <Empty /> }}
          pagination={{
            current: currentPage,
            pageSize,
            total: logsTotal,
            simple: true,
            onChange: (page, nextPageSize) => onPageChange(page, nextPageSize || pageSize),
          }}
          renderItem={(record) => {
            const checked = selectedKeySet.has(record.id);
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
                        <Checkbox
                          checked={checked}
                          style={{ marginTop: 2 }}
                          onChange={(event) => {
                            const nextKeys = event.target.checked
                              ? Array.from(new Set([...selectedLogIds, record.id]))
                              : selectedLogIds.filter((k) => k !== record.id);
                            setSelectedLogIds(nextKeys);
                          }}
                        />
                        <Space size={[4, 4]} wrap>
                          <Tag color={getLogActionColor(record.action)} style={{ marginInlineEnd: 0 }}>
                            {formatLogAction(record.action, tDynamic)}
                          </Tag>
                          <Tag style={{ marginInlineEnd: 0 }}>
                            {formatTargetType(record.target_type, tDynamic)}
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
                      {formatAdminDateTime(record.created_at, locale)}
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
        <Table<DeveloperAccessLog>
          rowKey="id"
          dataSource={logs}
          loading={refreshing}
          scroll={{ x: 1220 }}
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
          rowSelection={{
            selectedRowKeys: selectedLogIds,
            onChange: (selectedRowKeys) => setSelectedLogIds(selectedRowKeys as string[])
          }}
          columns={[
            {
              title: t("admin.time"),
              dataIndex: "created_at",
              width: 195,
              render: (value: string) => (
                <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value, locale)}</span>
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
              title: t("admin.targetType"),
              dataIndex: "target_type",
              width: 130,
              render: (value: string) => <Tag>{formatTargetType(value, tDynamic)}</Tag>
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
        title={t("admin.developerAccessLogDetails")}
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
                {formatAdminDateTime(selectedLog.created_at, locale)}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.action2")}>
                <Space wrap size={8}>
                  <Tag color={getLogActionColor(selectedLog.action)}>{formatLogAction(selectedLog.action, tDynamic)}</Tag>
                  <Typography.Text type="secondary">
                    {selectedLog.action}
                  </Typography.Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.targetType")}>
                <Space size={8}>
                  <Tag>{formatTargetType(selectedLog.target_type, tDynamic)}</Tag>
                  {selectedLog.target_type ? (
                    <Typography.Text type="secondary">
                      {selectedLog.target_type}
                    </Typography.Text>
                  ) : null}
                </Space>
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
              <Descriptions.Item label={t("admin.ownerDeveloper")}>
                {selectedLog.owner_user_id ? (
                  <Typography.Text copyable={{ text: selectedLog.owner_user_id }}>
                    {selectedLog.owner_user_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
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
              <Descriptions.Item label={t("admin.application")}>
                {selectedLog.app_id ? (
                  <Typography.Text copyable={{ text: selectedLog.app_id }}>
                    {selectedLog.app_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.user")}>
                {selectedLog.user_id ? (
                  <Typography.Text copyable={{ text: selectedLog.user_id }}>
                    {selectedLog.user_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.group")}>
                {selectedLog.group_id ? (
                  <Typography.Text copyable={{ text: selectedLog.group_id }}>
                    {selectedLog.group_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.deletedAt")}>
                {selectedLog.deleted_at ? formatAdminDateTime(selectedLog.deleted_at, locale) : "-"}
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
    </Card>
  );
}
