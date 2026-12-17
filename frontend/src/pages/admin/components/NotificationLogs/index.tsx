import { Select, Space, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteNotificationLogs,
  deleteAllNotificationLogs,
  fetchAdminNotificationLogs,
} from "../../services/adminApi";
import type { AdminUserNotificationLogItem } from "../../types";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";
import { SelfManagedLogPanel } from "../common/SelfManagedLogPanel";

type Props = {
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

const NOTIFICATION_LOGS_BULK_I18N_KEYS = {
  confirmBatchTitle: "admin.deleteTheSelectedNotificationLogs",
  confirmBatchContent: "admin.thisCannotBeUndoneOnly",
  batchSuccess: "admin.deletedSelectedNotificationLogs",
  batchError: "admin.failedToDeleteNotificationLogs",
} as const;

export function NotificationLogsPanel({
  messageApi,
  setError,
}: Props) {
  const { t, locale } = useAdminI18n();
  const [typeFilter, setTypeFilter] = useState<string>("");
  const [statusFilter, setStatusFilter] = useState<string>("");

  const fetchPage = useCallback(
    (query: { page: number; pageSize: number; keyword: string }) =>
      fetchAdminNotificationLogs({
        ...query,
        type: typeFilter,
        status: statusFilter,
      }),
    [statusFilter, typeFilter],
  );

  function renderTypeLabel(type: string) {
    switch (type) {
      case "org_member_removed":
        return <Tag color="red">{t("admin.notifTypeOrgMemberRemoved")}</Tag>;
      case "org_member_suspended":
        return (
          <Tag color="orange">{t("admin.notifTypeOrgMemberSuspended")}</Tag>
        );
      case "org_member_enabled":
        return <Tag color="green">{t("admin.notifTypeOrgMemberEnabled")}</Tag>;
      case "org_creation_approved":
        return (
          <Tag color="green">{t("admin.notifTypeOrgCreationApproved")}</Tag>
        );
      case "org_creation_rejected":
        return <Tag color="red">{t("admin.notifTypeOrgCreationRejected")}</Tag>;
      default:
        return <Tag>{type}</Tag>;
    }
  }

  function renderStatusTag(r: AdminUserNotificationLogItem) {
    if (r.deleted_at) {
      return (
        <Tag color="default" style={{ marginInlineEnd: 0 }}>
          {t("admin.notifStatusDeleted")}
        </Tag>
      );
    }
    if (r.read_at) {
      return (
        <Tag color="blue" style={{ marginInlineEnd: 0 }}>
          {t("admin.notifStatusRead")}
        </Tag>
      );
    }
    return (
      <Tag color="gold" style={{ marginInlineEnd: 0 }}>
        {t("admin.notifStatusUnread")}
      </Tag>
    );
  }

  return (
    <SelfManagedLogPanel<AdminUserNotificationLogItem>
      messageApi={messageApi}
      setError={setError}
      searchPlaceholder={t("admin.searchNotificationPlaceholder")}
      searchWidth={260}
      filterKey={`${typeFilter}|${statusFilter}`}
      renderExtraFilters={({ isMobile, resetToFirstPage }) => (
        <>
          <Select
            style={{
              width: isMobile ? undefined : 180,
              flex: isMobile ? "1 1 130px" : undefined,
            }}
            value={typeFilter}
            onChange={(v) => {
              setTypeFilter(v);
              resetToFirstPage();
            }}
            options={[
              { value: "", label: t("admin.all") },
              {
                value: "org_member_removed",
                label: t("admin.notifTypeOrgMemberRemoved"),
              },
              {
                value: "org_member_suspended",
                label: t("admin.notifTypeOrgMemberSuspended"),
              },
              {
                value: "org_member_enabled",
                label: t("admin.notifTypeOrgMemberEnabled"),
              },
              {
                value: "org_creation_approved",
                label: t("admin.notifTypeOrgCreationApproved"),
              },
              {
                value: "org_creation_rejected",
                label: t("admin.notifTypeOrgCreationRejected"),
              },
            ]}
          />
          <Select
            style={{
              width: isMobile ? undefined : 140,
              flex: isMobile ? "1 1 100px" : undefined,
            }}
            value={statusFilter}
            onChange={(v) => {
              setStatusFilter(v);
              resetToFirstPage();
            }}
            options={[
              { value: "", label: t("admin.all") },
              { value: "unread", label: t("admin.notifStatusUnread") },
              { value: "read", label: t("admin.notifStatusRead") },
              { value: "deleted", label: t("admin.notifStatusDeleted") },
            ]}
          />
        </>
      )}
      fetchPage={fetchPage}
      batchDeleteRequest={batchDeleteNotificationLogs}
      deleteAllRequest={deleteAllNotificationLogs}
      bulkDeleteI18nKeys={NOTIFICATION_LOGS_BULK_I18N_KEYS}
      scrollX={1000}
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
              <div style={{ minWidth: 0, flex: 1 }}>
                <Typography.Text strong style={{ wordBreak: "break-all" }}>
                  {record.user_email || "-"}
                </Typography.Text>
                <div>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {formatAdminDateTime(record.created_at, locale)}
                  </Typography.Text>
                </div>
              </div>
            </Space>
            <div style={{ flexShrink: 0 }}>{renderStatusTag(record)}</div>
          </div>
          <Space size={6} wrap>
            {renderTypeLabel(record.type)}
          </Space>
          {record.org_name || record.org_id ? (
            <div style={{ fontSize: 12 }}>
              <Typography.Text type="secondary">
                {t("admin.organizationName")}:{" "}
              </Typography.Text>
              <Typography.Text style={{ wordBreak: "break-word" }}>
                {record.org_name || record.org_id}
              </Typography.Text>
            </div>
          ) : null}
          {record.read_at ? (
            <div style={{ fontSize: 12 }}>
              <Typography.Text type="secondary">
                {t("admin.readAt")}:{" "}
                {formatAdminDateTime(record.read_at, locale)}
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
          title: t("admin.notificationType"),
          dataIndex: "type",
          width: 190,
          render: (v: string) => renderTypeLabel(v),
        },
        {
          title: t("admin.organizationName"),
          dataIndex: "org_name",
          width: 180,
          ellipsis: true,
          render: (v: string, r) => v || r.org_id || "-",
        },
        {
          title: t("admin.notificationStatus"),
          key: "status",
          width: 120,
          render: (_: unknown, r) => renderStatusTag(r),
        },
        {
          title: t("admin.readAt"),
          dataIndex: "read_at",
          width: 180,
          render: (v?: string | null) =>
            v ? formatAdminDateTime(v, locale) : "-",
        },
      ]}
    />
  );
}
