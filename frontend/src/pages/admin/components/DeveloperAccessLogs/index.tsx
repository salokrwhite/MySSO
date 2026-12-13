import { Button, Card, Descriptions, Divider, Drawer, Space, Table, Tag, Tooltip, Typography } from "antd";
import { useState } from "react";
import type { DeveloperAccessLog } from "../../types";
import { BatchActions } from "../AuditLogs/BatchActions";
import { formatAdminDateTime } from "../../utils/time";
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
  refreshing: boolean;
  onPageChange: (page: number, pageSize: number) => void;
  onBatchDelete: () => void;
};

export function DeveloperAccessLogsPanel({
  logs,
  logsTotal,
  currentPage,
  pageSize,
  selectedLogIds,
  setSelectedLogIds,
  deletingLogs,
  refreshing,
  onPageChange,
  onBatchDelete
}: DeveloperAccessLogsPanelProps) {
  const { t } = useAdminI18n();
  const [selectedLog, setSelectedLog] = useState<DeveloperAccessLog | null>(null);

  return (
    <Card title={t("开发者访问日志列表")}>
      <BatchActions
        selectedCount={selectedLogIds.length}
        loading={deletingLogs}
        onDelete={onBatchDelete}
      />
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
            title: t("时间"),
            dataIndex: "created_at",
            width: 195,
            render: (value: string) => (
              <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value)}</span>
            )
          },
          {
            title: t("动作"),
            dataIndex: "action",
            width: 210,
            render: (value: string) => (
              <Tooltip title={value}>
                <Tag color={getLogActionColor(value)}>{formatLogAction(value, t)}</Tag>
              </Tooltip>
            )
          },
          {
            title: t("目标类型"),
            dataIndex: "target_type",
            width: 130,
            render: (value: string) => <Tag>{formatTargetType(value, t)}</Tag>
          },
          {
            title: t("操作者"),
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
            title: t("摘要"),
            dataIndex: "detail",
            ellipsis: true,
            render: (value: Record<string, unknown> | undefined) => (
              <Typography.Text type="secondary" ellipsis>
                {summarizeDetail(value, t)}
              </Typography.Text>
            )
          },
          {
            title: t("操作"),
            fixed: "right",
            width: 90,
            render: (_, record) => (
              <Button type="link" size="small" style={{ padding: 0 }} onClick={() => setSelectedLog(record)}>
                {t("详情")}
              </Button>
            )
          }
        ]}
      />

      <Drawer
        title={t("开发者访问日志详情")}
        open={Boolean(selectedLog)}
        width={680}
        placement="right"
        onClose={() => setSelectedLog(null)}
      >
        {selectedLog ? (
          <>
            <Descriptions bordered size="small" column={1}>
              <Descriptions.Item label={t("日志 ID")}>
                <Typography.Text copyable={{ text: selectedLog.id }}>
                  {selectedLog.id}
                </Typography.Text>
              </Descriptions.Item>
              <Descriptions.Item label={t("时间")}>
                {formatAdminDateTime(selectedLog.created_at)}
              </Descriptions.Item>
              <Descriptions.Item label={t("动作")}>
                <Space wrap size={8}>
                  <Tag color={getLogActionColor(selectedLog.action)}>{formatLogAction(selectedLog.action, t)}</Tag>
                  <Typography.Text type="secondary">
                    {selectedLog.action}
                  </Typography.Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label={t("目标类型")}>
                <Space size={8}>
                  <Tag>{formatTargetType(selectedLog.target_type, t)}</Tag>
                  {selectedLog.target_type ? (
                    <Typography.Text type="secondary">
                      {selectedLog.target_type}
                    </Typography.Text>
                  ) : null}
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label={t("目标")}>
                {selectedLog.target_id ? (
                  <Typography.Text copyable={{ text: selectedLog.target_id }}>
                    {selectedLog.target_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("归属开发者")}>
                {selectedLog.owner_user_id ? (
                  <Typography.Text copyable={{ text: selectedLog.owner_user_id }}>
                    {selectedLog.owner_user_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("操作者")}>
                {selectedLog.actor_id ? (
                  <Typography.Text copyable={{ text: selectedLog.actor_id }}>
                    {selectedLog.actor_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("应用")}>
                {selectedLog.app_id ? (
                  <Typography.Text copyable={{ text: selectedLog.app_id }}>
                    {selectedLog.app_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("用户")}>
                {selectedLog.user_id ? (
                  <Typography.Text copyable={{ text: selectedLog.user_id }}>
                    {selectedLog.user_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("用户组")}>
                {selectedLog.group_id ? (
                  <Typography.Text copyable={{ text: selectedLog.group_id }}>
                    {selectedLog.group_id}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("删除时间")}>
                {selectedLog.deleted_at ? formatAdminDateTime(selectedLog.deleted_at) : "-"}
              </Descriptions.Item>
            </Descriptions>

            {selectedLog.detail && Object.keys(selectedLog.detail).length > 0 ? (
              <>
                <Divider orientation="left" orientationMargin={0}>
                  {t("关键字段")}
                </Divider>
                <Descriptions bordered size="small" column={1}>
                  {Object.entries(selectedLog.detail).map(([key, value]) => (
                    <Descriptions.Item key={key} label={formatDetailFieldLabel(key, t)}>
                      <Typography.Text style={{ wordBreak: "break-all" }}>
                        {formatDetailValue(value)}
                      </Typography.Text>
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </>
            ) : null}

            <Divider orientation="left" orientationMargin={0}>
              {t("原始日志")}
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
