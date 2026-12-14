import { Button, Card, Input, Modal, Select, Space, Table, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useEffect, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteNotificationLogs,
  deleteAllNotificationLogs,
  fetchAdminNotificationLogs,
} from "../../services/adminApi";
import type { AdminUserNotificationLogItem } from "../../types";
import { formatAdminDateTime } from "../../utils/time";
import { BatchActions } from "../AuditLogs/BatchActions";

type Props = {
  sessionToken: string;
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

export function NotificationLogsPanel({ sessionToken, messageApi, setError }: Props) {
  const { t } = useAdminI18n();
  const [items, setItems] = useState<AdminUserNotificationLogItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState("");
  const [appliedKeyword, setAppliedKeyword] = useState("");
  const [typeFilter, setTypeFilter] = useState<string>("");
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [deleting, setDeleting] = useState(false);
  const [deletingAll, setDeletingAll] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminNotificationLogs(sessionToken, {
        page,
        pageSize,
        keyword: appliedKeyword,
        type: typeFilter,
        status: statusFilter,
      });
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToLoadData"));
    } finally {
      setLoading(false);
    }
  }, [appliedKeyword, page, pageSize, sessionToken, setError, statusFilter, t, typeFilter]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const confirmBatchDelete = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedAuditLogs"),
      content: t("admin.thisCannotBeUndoneOnly"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: async () => {
        setDeleting(true);
        try {
          await batchDeleteNotificationLogs(sessionToken, selectedIds);
          messageApi.success(t("admin.deletedSelectedAuditLogs"));
          setSelectedIds([]);
          await loadData();
        } catch (err) {
          setError(err instanceof Error ? err.message : t("admin.failedToDeleteAuditLogs"));
        } finally {
          setDeleting(false);
        }
      },
    });
  }, [loadData, messageApi, selectedIds, sessionToken, setError, t]);

  const confirmDeleteAll = useCallback(() => {
    Modal.confirm({
      title: t("admin.confirmDeleteAllLogsTitle"),
      content: t("admin.confirmDeleteAllLogsContent"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: async () => {
        setDeletingAll(true);
        try {
          const res = await deleteAllNotificationLogs(sessionToken);
          messageApi.success(t("admin.deletedAllLogsSuccess", { count: res.deleted ?? 0 }));
          setSelectedIds([]);
          setPage(1);
          await loadData();
        } catch (err) {
          setError(err instanceof Error ? err.message : t("admin.failedToDeleteAllLogs"));
        } finally {
          setDeletingAll(false);
        }
      },
    });
  }, [loadData, messageApi, sessionToken, setError, t]);

  function renderTypeLabel(type: string) {
    switch (type) {
      case "org_member_removed":
        return <Tag color="red">{t("admin.notifTypeOrgMemberRemoved")}</Tag>;
      case "org_member_suspended":
        return <Tag color="orange">{t("admin.notifTypeOrgMemberSuspended")}</Tag>;
      case "org_member_enabled":
        return <Tag color="green">{t("admin.notifTypeOrgMemberEnabled")}</Tag>;
      case "org_creation_approved":
        return <Tag color="green">{t("admin.notifTypeOrgCreationApproved")}</Tag>;
      case "org_creation_rejected":
        return <Tag color="red">{t("admin.notifTypeOrgCreationRejected")}</Tag>;
      default:
        return <Tag>{type}</Tag>;
    }
  }

  return (
    <Card>
      <div style={{ display: "flex", justifyContent: "space-between", flexWrap: "wrap", gap: 12, marginBottom: 16 }}>
        <Space wrap>
          <Input.Search
            allowClear
            style={{ width: 260 }}
            value={keyword}
            placeholder={t("admin.searchNotificationPlaceholder")}
            onChange={(e) => {
              setKeyword(e.target.value);
              if (!e.target.value) {
                setAppliedKeyword("");
                setPage(1);
              }
            }}
            onSearch={(val) => {
              setAppliedKeyword(val.trim());
              setPage(1);
            }}
          />
          <Select
            style={{ width: 180 }}
            value={typeFilter}
            onChange={(v) => {
              setTypeFilter(v);
              setPage(1);
            }}
            options={[
              { value: "", label: t("admin.all") },
              { value: "org_member_removed", label: t("admin.notifTypeOrgMemberRemoved") },
              { value: "org_member_suspended", label: t("admin.notifTypeOrgMemberSuspended") },
              { value: "org_member_enabled", label: t("admin.notifTypeOrgMemberEnabled") },
              { value: "org_creation_approved", label: t("admin.notifTypeOrgCreationApproved") },
              { value: "org_creation_rejected", label: t("admin.notifTypeOrgCreationRejected") },
            ]}
          />
          <Select
            style={{ width: 140 }}
            value={statusFilter}
            onChange={(v) => {
              setStatusFilter(v);
              setPage(1);
            }}
            options={[
              { value: "", label: t("admin.all") },
              { value: "unread", label: t("admin.notifStatusUnread") },
              { value: "read", label: t("admin.notifStatusRead") },
              { value: "deleted", label: t("admin.notifStatusDeleted") },
            ]}
          />
          <Button onClick={() => void loadData()} loading={loading}>
            {t("admin.refresh")}
          </Button>
        </Space>
        <BatchActions
          selectedCount={selectedIds.length}
          loading={deleting}
          onDelete={confirmBatchDelete}
          totalCount={total}
          deletingAll={deletingAll}
          onDeleteAll={confirmDeleteAll}
        />
      </div>

      <Table
        rowKey="id"
        loading={loading}
        dataSource={items}
        scroll={{ x: 1000 }}
        rowSelection={{
          selectedRowKeys: selectedIds,
          onChange: (keys) => setSelectedIds(keys.map(String)),
        }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showTotal: (count) => t("admin.totalRecords", { count }),
          onChange: (nextPage, nextSize) => {
            setPage(nextPage);
            setPageSize(nextSize);
          },
        }}
        columns={[
          {
            title: t("admin.time"),
            dataIndex: "created_at",
            width: 180,
            render: (v: string) => formatAdminDateTime(v),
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
            render: (_: unknown, r) => {
              if (r.deleted_at) {
                return <Tag color="default">{t("admin.notifStatusDeleted")}</Tag>;
              }
              if (r.read_at) {
                return <Tag color="blue">{t("admin.notifStatusRead")}</Tag>;
              }
              return <Tag color="gold">{t("admin.notifStatusUnread")}</Tag>;
            },
          },
          {
            title: t("admin.readAt"),
            dataIndex: "read_at",
            width: 180,
            render: (v?: string | null) => (v ? formatAdminDateTime(v) : "-"),
          },
        ]}
      />
    </Card>
  );
}
