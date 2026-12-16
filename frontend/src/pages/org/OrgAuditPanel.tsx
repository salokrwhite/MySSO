import { ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import { Alert, Button, Card, Empty, Grid, Input, List, Space, Table, Tag, Typography, message } from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { orgApi } from "./services/orgApi";
import {
  formatOrgAuditAction,
  formatOrgAuditDetail,
  getOrgAuditActionColor,
} from "./orgAuditFormat";
import type { OrgAccessLogItem } from "./types";

type OrgAuditPanelProps = {
  orgId: string;
};

export function OrgAuditPanel({ orgId }: OrgAuditPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<OrgAccessLogItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [keyword, setKeyword] = useState("");
  const reqSeqRef = useRef(0);

  useEffect(() => {
    setPage(1);
    setKeyword("");
    setLoadError(null);
  }, [orgId]);

  const load = useCallback(
    async (targetPage = page, targetPageSize = pageSize) => {
      const seq = ++reqSeqRef.current;
      setLoading(true);
      setLoadError(null);
      try {
        const res = await orgApi.listAccessLogs(
          orgId,
          targetPage,
          targetPageSize,
        );
        if (seq !== reqSeqRef.current) return;
        setItems(res.items || []);
        setTotal(res.total || 0);
      } catch (err) {
        if (seq !== reqSeqRef.current) return;
        const msg = formatOrgApiError(t, err, t("common.loadingFailed"));
        setLoadError(msg);
        messageApi.error(msg);
      } finally {
        if (seq === reqSeqRef.current) {
          setLoading(false);
        }
      }
    },
    [messageApi, orgId, page, pageSize, t],
  );

  useEffect(() => {
    void load(page, pageSize);
  }, [load, page, pageSize]);

  const filteredItems = useMemo(() => {
    const kw = keyword.trim().toLowerCase();
    if (!kw) return items;
    return items.filter((item) => {
      const actionLabel = formatOrgAuditAction(t, item.action).toLowerCase();
      return (
        item.action.toLowerCase().includes(kw) ||
        actionLabel.includes(kw) ||
        (item.actor_name || "").toLowerCase().includes(kw) ||
        (item.actor_email || "").toLowerCase().includes(kw) ||
        (item.target_id || "").toLowerCase().includes(kw)
      );
    });
  }, [items, keyword, t]);

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          flexDirection: isMobile ? "column" : "row",
          gap: 12,
          marginBottom: 16,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.auditTitle")}
        </Typography.Title>
        <Space
          direction={isMobile ? "vertical" : "horizontal"}
          wrap={!isMobile}
          size={isMobile ? 10 : 8}
          style={{ width: isMobile ? "100%" : undefined }}
        >
          <Input
            allowClear
            prefix={<SearchOutlined style={{ color: "#999" }} />}
            placeholder={t("orgWorkspace.auditSearchPlaceholder")}
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            style={{ width: isMobile ? "100%" : 240 }}
          />
          <Button
            icon={<ReloadOutlined />}
            block={isMobile}
            loading={loading}
            onClick={() => void load(page, pageSize)}
          >
            {t("common.refresh")}
          </Button>
        </Space>
      </div>
      {loadError ? (
        <Alert
          type="error"
          showIcon
          title={loadError}
          style={{ marginBottom: 16 }}
          action={
            <Button size="small" onClick={() => void load(page, pageSize)}>
              {t("common.refresh")}
            </Button>
          }
        />
      ) : null}
      {isMobile ? (
        <List<OrgAccessLogItem>
          loading={loading}
          dataSource={filteredItems}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            simple: true,
            onChange: (nextPage, nextSize) => {
              setPage(nextSize !== pageSize ? 1 : nextPage);
              setPageSize(nextSize);
            },
          }}
          renderItem={(record) => {
            const rows = formatOrgAuditDetail(t, record.detail, record.target_id);
            return (
              <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                <Card size="small" style={{ width: "100%" }}>
                  <Space direction="vertical" size={8} style={{ width: "100%" }}>
                    <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
                      <Tag color={getOrgAuditActionColor(record.action)} style={{ marginInlineEnd: 0 }}>
                        {formatOrgAuditAction(t, record.action)}
                      </Tag>
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {new Date(record.created_at).toLocaleString()}
                      </Typography.Text>
                    </div>

                    <div>
                      <Typography.Text type="secondary" style={{ fontSize: 12, marginRight: 6 }}>
                        {t("orgWorkspace.actorColumn")}:
                      </Typography.Text>
                      {record.actor_name || record.actor_email ? (
                        <Space size={4} wrap>
                          {record.actor_name ? <Typography.Text strong>{record.actor_name}</Typography.Text> : null}
                          {record.actor_email ? (
                            <Typography.Text type="secondary" style={{ fontSize: 12, wordBreak: "break-all" }}>
                              {record.actor_email}
                            </Typography.Text>
                          ) : null}
                        </Space>
                      ) : (
                        <Typography.Text type="secondary" style={{ wordBreak: "break-all" }}>
                          {record.actor_id || "-"}
                        </Typography.Text>
                      )}
                    </div>

                    {rows.length > 0 ? (
                      <Space direction="vertical" size={2} style={{ width: "100%" }}>
                        {rows.map((row, idx) => (
                          <div key={`${row.label}-${idx}`} style={{ fontSize: 12, wordBreak: "break-all" }}>
                            <Typography.Text type="secondary">{row.label}: </Typography.Text>
                            <Typography.Text>{row.value}</Typography.Text>
                          </div>
                        ))}
                      </Space>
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
          dataSource={filteredItems}
          scroll={{ x: "max-content" }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showQuickJumper: true,
            pageSizeOptions: [10, 20, 50, 100],
            showTotal: (count) =>
              t("orgAudit.totalCount", {
                count,
              }),
            onChange: (nextPage, nextSize) => {
              setPage(nextSize !== pageSize ? 1 : nextPage);
              setPageSize(nextSize);
            },
          }}
          columns={[
            {
              title: t("orgWorkspace.timeColumn"),
              dataIndex: "created_at",
              width: 180,
              render: (v: string) => new Date(v).toLocaleString(),
            },
            {
              title: t("orgWorkspace.actionColumn"),
              dataIndex: "action",
              width: 180,
              render: (action: string) => (
                <Tag color={getOrgAuditActionColor(action)}>
                  {formatOrgAuditAction(t, action)}
                </Tag>
              ),
            },
            {
              title: t("orgWorkspace.actorColumn"),
              width: 220,
              render: (_, record) => {
                if (record.actor_name || record.actor_email) {
                  return (
                    <div>
                      {record.actor_name ? (
                        <Typography.Text strong style={{ display: "block" }}>
                          {record.actor_name}
                        </Typography.Text>
                      ) : null}
                      {record.actor_email ? (
                        <Typography.Text
                          type="secondary"
                          style={{ fontSize: 12 }}
                        >
                          {record.actor_email}
                        </Typography.Text>
                      ) : null}
                    </div>
                  );
                }
                return (
                  <Typography.Text type="secondary">
                    {record.actor_id || "-"}
                  </Typography.Text>
                );
              },
            },
            {
              title: t("orgAudit.detailColumn"),
              render: (_, record) => {
                const rows = formatOrgAuditDetail(
                  t,
                  record.detail,
                  record.target_id,
                );
                if (rows.length === 0) {
                  return "-";
                }
                return (
                  <Space wrap size={[16, 4]}>
                    {rows.map((row, idx) => (
                      <span key={`${row.label}-${idx}`}>
                        <Typography.Text type="secondary">
                          {row.label}:{" "}
                        </Typography.Text>
                        <Typography.Text>{row.value}</Typography.Text>
                      </span>
                    ))}
                  </Space>
                );
              },
            },
          ]}
        />
      )}
    </Card>
  );
}
