import { ReloadOutlined } from "@ant-design/icons";
import { Button, Card, Space, Table, Tag, Typography } from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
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
  const [items, setItems] = useState<OrgAccessLogItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);

  const load = useCallback(
    async (targetPage = page, targetPageSize = pageSize) => {
      setLoading(true);
      try {
        const res = await orgApi.listAccessLogs(
          orgId,
          targetPage,
          targetPageSize,
        );
        setItems(res.items || []);
        setTotal(res.total || 0);
      } catch {
        setItems([]);
        setTotal(0);
      } finally {
        setLoading(false);
      }
    },
    [orgId, page, pageSize],
  );

  useEffect(() => {
    void load(page, pageSize);
  }, [load, page, pageSize]);

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: 12,
          marginBottom: 16,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.auditTitle")}
        </Typography.Title>
        <Button
          icon={<ReloadOutlined />}
          loading={loading}
          onClick={() => void load(page, pageSize)}
        >
          {t("common.refresh")}
        </Button>
      </div>
      <Table
        rowKey="id"
        loading={loading}
        dataSource={items}
        scroll={{ x: "max-content" }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          pageSizeOptions: [10, 20, 50, 100],
          showTotal: (count) =>
            t("orgAudit.totalCount", {
              count,
              defaultValue: `Total ${count}`,
            }),
          onChange: (nextPage, nextSize) => {
            setPage(nextPage);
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
            title: t("orgAudit.detailColumn", { defaultValue: "Details" }),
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
    </Card>
  );
}
