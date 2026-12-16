import { Button, Card, Checkbox, Empty, Grid, Input, List, Modal, Select, Space, Table, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useEffect, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteLoginHistory,
  deleteAllLoginHistory,
  fetchAdminLoginHistory,
} from "../../services/adminApi";
import type { AdminLoginHistoryItem } from "../../types";
import { formatAdminDateTime } from "../../utils/time";
import { BatchActions } from "../AuditLogs/BatchActions";

type Props = {
  sessionToken: string;
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

const riskLevelColor: Record<string, string> = {
  low: "green",
  medium: "gold",
  high: "orange",
  critical: "red",
};

export function LoginHistoryPanel({ sessionToken, messageApi, setError }: Props) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [items, setItems] = useState<AdminLoginHistoryItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState("");
  const [appliedKeyword, setAppliedKeyword] = useState("");
  const [resultFilter, setResultFilter] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [deleting, setDeleting] = useState(false);
  const [deletingAll, setDeletingAll] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminLoginHistory(sessionToken, {
        page,
        pageSize,
        keyword: appliedKeyword,
        result: resultFilter,
      });
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToLoadData"));
    } finally {
      setLoading(false);
    }
  }, [appliedKeyword, page, pageSize, resultFilter, sessionToken, setError, t]);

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
          await batchDeleteLoginHistory(sessionToken, selectedIds);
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
          const res = await deleteAllLoginHistory(sessionToken);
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
            flexDirection: isMobile ? "column" : "row",
            gap: 8,
            flexWrap: "wrap",
            width: isMobile ? "100%" : undefined,
          }}
        >
          <Input.Search
            allowClear
            style={{ width: isMobile ? "100%" : 280 }}
            value={keyword}
            placeholder={t("admin.searchLoginHistoryPlaceholder")}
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
          <div style={{ display: "flex", gap: 8, width: isMobile ? "100%" : undefined }}>
            <Select
              style={{ width: isMobile ? undefined : 140, flex: isMobile ? 1 : undefined }}
              value={resultFilter}
              onChange={(v) => {
                setResultFilter(v);
                setPage(1);
              }}
              options={[
                { value: "", label: t("admin.all") },
                { value: "success", label: t("admin.loginSuccess") },
                { value: "failed", label: t("admin.loginFailed") },
              ]}
            />
            <Button onClick={() => void loadData()} loading={loading}>
              {t("admin.refresh")}
            </Button>
          </div>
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
        <List<AdminLoginHistoryItem>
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
            const loc = [record.ip_country, record.ip_region, record.ip_city].filter(Boolean).join(" / ");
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
                        <div style={{ minWidth: 0, flex: 1 }}>
                          <Typography.Text strong style={{ wordBreak: "break-all" }}>
                            {record.user_email || "-"}
                          </Typography.Text>
                          <div>
                            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                              {formatAdminDateTime(record.created_at)}
                            </Typography.Text>
                          </div>
                        </div>
                      </Space>
                      <Tag color={record.success ? "green" : "red"} style={{ marginInlineEnd: 0, flexShrink: 0 }}>
                        {record.success ? t("admin.loginSuccess") : t("admin.loginFailed")}
                      </Tag>
                    </div>
                    <Space size={6} wrap>
                      <Tag color={riskLevelColor[record.risk_level] || "default"} style={{ marginInlineEnd: 0 }}>
                        {record.risk_level || "low"} · {record.risk_score}
                      </Tag>
                      {record.client_type ? <Tag style={{ marginInlineEnd: 0 }}>{record.client_type}</Tag> : null}
                    </Space>
                    <div style={{ fontSize: 12 }}>
                      <Typography.Text type="secondary">IP: </Typography.Text>
                      <Typography.Text style={{ wordBreak: "break-all" }}>
                        {record.ip_address || "-"}
                      </Typography.Text>
                      {loc ? (
                        <Typography.Text type="secondary"> ({loc})</Typography.Text>
                      ) : null}
                    </div>
                    {record.device_fingerprint ? (
                      <div style={{ fontSize: 12 }}>
                        <Typography.Text type="secondary">Device: </Typography.Text>
                        <Typography.Text type="secondary" style={{ wordBreak: "break-all" }}>
                          {record.device_fingerprint}
                        </Typography.Text>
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
          scroll={{ x: 1050 }}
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
              title: t("admin.loginResult"),
              dataIndex: "success",
              width: 90,
              render: (ok: boolean) => (
                <Tag color={ok ? "green" : "red"}>
                  {ok ? t("admin.loginSuccess") : t("admin.loginFailed")}
                </Tag>
              ),
            },
            {
              title: "IP",
              dataIndex: "ip_address",
              width: 150,
              render: (ip: string, r) => {
                const loc = [r.ip_country, r.ip_region, r.ip_city].filter(Boolean).join(" / ");
                return (
                  <div>
                    <div>{ip || "-"}</div>
                    {loc ? (
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {loc}
                      </Typography.Text>
                    ) : null}
                  </div>
                );
              },
            },
            {
              title: t("admin.clientType"),
              dataIndex: "client_type",
              width: 110,
              render: (v: string) => v || "-",
            },
            {
              title: t("admin.riskScore"),
              dataIndex: "risk_score",
              width: 130,
              render: (score: number, r) => (
                <Space size={4}>
                  <Tag color={riskLevelColor[r.risk_level] || "default"}>{r.risk_level || "low"}</Tag>
                  <span>{score}</span>
                </Space>
              ),
            },
            {
              title: "Device Fingerprint",
              dataIndex: "device_fingerprint",
              width: 180,
              ellipsis: true,
              render: (v: string) => v || "-",
            },
          ]}
        />
      )}
    </Card>
  );
}
