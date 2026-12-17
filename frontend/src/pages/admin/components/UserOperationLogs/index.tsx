import { Button, Descriptions, Drawer, Space, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteUserOperationLogs,
  deleteAllUserOperationLogs,
  fetchAdminUserOperationLogs,
} from "../../services/adminApi";
import type { AdminUserOperationLogItem } from "../../types";
import { formatLogAction, getLogActionColor } from "../../utils/logFormat";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";
import { SelfManagedLogPanel } from "../common/SelfManagedLogPanel";

type Props = {
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

const USER_OP_LOGS_BULK_I18N_KEYS = {
  confirmBatchTitle: "admin.deleteTheSelectedUserOperationLogs",
  confirmBatchContent: "admin.thisCannotBeUndoneOnly",
  batchSuccess: "admin.deletedSelectedUserOperationLogs",
  batchError: "admin.failedToDeleteUserOperationLogs",
} as const;

export function UserOperationLogsPanel({
  messageApi,
  setError,
}: Props) {
  const { t, tDynamic, locale } = useAdminI18n();
  const [selectedLog, setSelectedLog] =
    useState<AdminUserOperationLogItem | null>(null);

  const fetchPage = useCallback(
    (query: { page: number; pageSize: number; keyword: string }) =>
      fetchAdminUserOperationLogs(query),
    [],
  );

  return (
    <SelfManagedLogPanel<AdminUserOperationLogItem>
      messageApi={messageApi}
      setError={setError}
      searchPlaceholder={t("admin.searchUserActionPlaceholder")}
      searchWidth={320}
      fetchPage={fetchPage}
      batchDeleteRequest={batchDeleteUserOperationLogs}
      deleteAllRequest={deleteAllUserOperationLogs}
      bulkDeleteI18nKeys={USER_OP_LOGS_BULK_I18N_KEYS}
      scrollX={900}
      renderMobileCardContent={(record, { checkbox }) => (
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
              {checkbox}
              <Tag
                color={getLogActionColor(record.action)}
                style={{ marginInlineEnd: 0 }}
              >
                {formatLogAction(record.action, tDynamic)}
              </Tag>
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
          <div style={{ fontSize: 13 }}>
            <Typography.Text strong style={{ wordBreak: "break-all" }}>
              {record.user_email || "-"}
            </Typography.Text>
            <div>
              <Typography.Text
                type="secondary"
                style={{ fontSize: 12, wordBreak: "break-all" }}
              >
                {record.user_id}
              </Typography.Text>
            </div>
          </div>
          {record.target_id ? (
            <div style={{ fontSize: 12 }}>
              <Typography.Text type="secondary">
                {t("admin.targetId")}:{" "}
              </Typography.Text>
              <Typography.Text style={{ wordBreak: "break-all" }}>
                {record.target_id}
              </Typography.Text>
            </div>
          ) : null}
        </Space>
      )}
      columns={[
        {
          title: t("admin.time"),
          dataIndex: "created_at",
          width: 180,
          render: (v: string) => formatAdminDateTime(v, locale),
        },
        {
          title: t("admin.userEmail"),
          dataIndex: "user_email",
          width: 220,
          render: (v: string, r) => (
            <div>
              <div>{v || "-"}</div>
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {r.user_id}
              </Typography.Text>
            </div>
          ),
        },
        {
          title: t("admin.action2"),
          dataIndex: "action",
          width: 240,
          render: (v: string) => (
            <Tag color={getLogActionColor(v)}>
              {formatLogAction(v, tDynamic)}
            </Tag>
          ),
        },
        {
          title: t("admin.targetId"),
          dataIndex: "target_id",
          width: 200,
          ellipsis: true,
          render: (v: string) => v || "-",
        },
        {
          title: t("admin.actions"),
          key: "ops",
          width: 100,
          render: (_: unknown, record) => (
            <Button
              type="link"
              size="small"
              onClick={() => setSelectedLog(record)}
            >
              {t("admin.details")}
            </Button>
          ),
        },
      ]}
      extraOverlay={({ isMobile }) => (
        <Drawer
          open={Boolean(selectedLog)}
          onClose={() => setSelectedLog(null)}
          title={t("admin.details")}
          placement="right"
          width={isMobile ? "100%" : 680}
        >
          {selectedLog ? (
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="ID">
                <Typography.Text copyable={{ text: selectedLog.id }}>
                  {selectedLog.id}
                </Typography.Text>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.time")}>
                {formatAdminDateTime(selectedLog.created_at, locale)}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.userEmail")}>
                {selectedLog.user_email || "-"} ({selectedLog.user_id})
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.action2")}>
                <Space wrap size={8}>
                  <Tag color={getLogActionColor(selectedLog.action)}>
                    {formatLogAction(selectedLog.action, tDynamic)}
                  </Tag>
                  <Typography.Text type="secondary">
                    {selectedLog.action}
                  </Typography.Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.targetId")}>
                {selectedLog.target_id || "-"}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.details")}>
                <pre
                  style={{
                    margin: 0,
                    maxHeight: 420,
                    overflow: "auto",
                    fontSize: 12,
                  }}
                >
                  {JSON.stringify(selectedLog.detail || {}, null, 2)}
                </pre>
              </Descriptions.Item>
            </Descriptions>
          ) : null}
        </Drawer>
      )}
    />
  );
}
