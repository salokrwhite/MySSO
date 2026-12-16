import { Button, Card, Checkbox, Descriptions, Drawer, Empty, Grid, Input, List, Modal, Space, Table, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useEffect, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteUserOperationLogs,
  deleteAllUserOperationLogs,
  fetchAdminUserOperationLogs,
} from "../../services/adminApi";
import type { AdminUserOperationLogItem } from "../../types";
import { formatAdminDateTime } from "../../utils/time";
import { formatLogAction, getLogActionColor } from "../../utils/logFormat";
import { BatchActions } from "../AuditLogs/BatchActions";

type Props = {
  sessionToken: string;
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

export function UserOperationLogsPanel({ sessionToken, messageApi, setError }: Props) {
  const { t, tDynamic } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [items, setItems] = useState<AdminUserOperationLogItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState("");
  const [appliedKeyword, setAppliedKeyword] = useState("");
  const [loading, setLoading] = useState(false);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [deleting, setDeleting] = useState(false);
  const [deletingAll, setDeletingAll] = useState(false);
  const [selectedLog, setSelectedLog] = useState<AdminUserOperationLogItem | null>(null);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminUserOperationLogs(sessionToken, {
        page,
        pageSize,
        keyword: appliedKeyword,
      });
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToLoadData"));
    } finally {
      setLoading(false);
    }
  }, [appliedKeyword, page, pageSize, sessionToken, setError, t]);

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
          await batchDeleteUserOperationLogs(sessionToken, selectedIds);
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
          const res = await deleteAllUserOperationLogs(sessionToken);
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

  const selectedKeySet = new Set(selectedIds);

  return (
    <Card styles={{ body: { padding: isMobile ? 16 : 24 } }}>
      <div
        style={{
          display: "flex",
          flexDirection: isMobile ? "column" : "row",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          flexWrap: "wrap",
          gap: 12,
          marginBottom: isMobile ? 4 : 16,
        }}
      >
        <div
          style={{
            display: "flex",
            gap: 8,
            flexWrap: "wrap",
            width: isMobile ? "100%" : undefined,
          }}
        >
          <Input.Search
            allowClear
            style={{ width: isMobile ? "100%" : 320, flex: isMobile ? "1 1 200px" : undefined }}
            value={keyword}
            placeholder={t("admin.searchUserActionPlaceholder")}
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
          <Button onClick={() => void loadData()} loading={loading}>
            {t("admin.refresh")}
          </Button>
        </div>
        <BatchActions
          selectedCount={selectedIds.length}
          loading={deleting}
          onDelete={confirmBatchDelete}
          totalCount={total}
          deletingAll={deletingAll}
          onDeleteAll={confirmDeleteAll}
        />
      </div>

      {isMobile ? (
        <List<AdminUserOperationLogItem>
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            simple: true,
            onChange: (nextPage, nextSize) => {
              setPage(nextPage);
              setPageSize(nextSize);
            },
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
                              ? Array.from(new Set([...selectedIds, record.id]))
                              : selectedIds.filter((k) => k !== record.id);
                            setSelectedIds(nextKeys);
                          }}
                        />
                        <Tag color={getLogActionColor(record.action)} style={{ marginInlineEnd: 0 }}>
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
                      {formatAdminDateTime(record.created_at)}
                    </Typography.Text>
                    <div style={{ fontSize: 13 }}>
                      <Typography.Text strong style={{ wordBreak: "break-all" }}>
                        {record.user_email || "-"}
                      </Typography.Text>
                      <div>
                        <Typography.Text type="secondary" style={{ fontSize: 12, wordBreak: "break-all" }}>
                          {record.user_id}
                        </Typography.Text>
                      </div>
                    </div>
                    {record.target_id ? (
                      <div style={{ fontSize: 12 }}>
                        <Typography.Text type="secondary">{t("admin.targetId")}: </Typography.Text>
                        <Typography.Text style={{ wordBreak: "break-all" }}>{record.target_id}</Typography.Text>
                      </div>
                    ) : null}
                  </Space>
                </Card>
              </List.Item>
            );
          }}
        />
      ) : (
        <Table
          rowKey="id"
          loading={loading}
          dataSource={items}
          scroll={{ x: 900 }}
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
              title: t("admin.action2"),
              dataIndex: "action",
              width: 240,
              render: (v: string) => (
                <Tag color={getLogActionColor(v)}>{formatLogAction(v, tDynamic)}</Tag>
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
                <Button type="link" size="small" onClick={() => setSelectedLog(record)}>
                  {t("admin.details")}
                </Button>
              ),
            },
          ]}
        />
      )}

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
              <Typography.Text copyable={{ text: selectedLog.id }}>{selectedLog.id}</Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.time")}>{formatAdminDateTime(selectedLog.created_at)}</Descriptions.Item>
            <Descriptions.Item label={t("admin.userEmail")}>
              {selectedLog.user_email || "-"} ({selectedLog.user_id})
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.action2")}>
              <Space wrap size={8}>
                <Tag color={getLogActionColor(selectedLog.action)}>
                  {formatLogAction(selectedLog.action, tDynamic)}
                </Tag>
                <Typography.Text type="secondary">{selectedLog.action}</Typography.Text>
              </Space>
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.targetId")}>{selectedLog.target_id || "-"}</Descriptions.Item>
            <Descriptions.Item label={t("admin.details")}>
              <pre style={{ margin: 0, maxHeight: 420, overflow: "auto", fontSize: 12 }}>
                {JSON.stringify(selectedLog.detail || {}, null, 2)}
              </pre>
            </Descriptions.Item>
          </Descriptions>
        ) : null}
      </Drawer>
    </Card>
  );
}
