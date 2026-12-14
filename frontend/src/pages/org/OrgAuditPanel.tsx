import { Card, Table, Typography } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import type { OrgAccessLogItem } from "./types";

type OrgAuditPanelProps = {
  orgId: string;
};

export function OrgAuditPanel({ orgId }: OrgAuditPanelProps) {
  const { t } = useTranslation();
  const [items, setItems] = useState<OrgAccessLogItem[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    setLoading(true);
    void orgApi
      .listAccessLogs(orgId, 1, 50)
      .then((res) => setItems(res.items || []))
      .catch(() => setItems([]))
      .finally(() => setLoading(false));
  }, [orgId]);

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      <Typography.Title level={4} style={{ marginTop: 0 }}>
        {t("orgWorkspace.auditTitle")}
      </Typography.Title>
      <Table
        rowKey="id"
        loading={loading}
        dataSource={items}
        scroll={{ x: "max-content" }}
        pagination={false}
        columns={[
          {
            title: t("orgWorkspace.timeColumn"),
            dataIndex: "created_at",
            render: (v: string) => new Date(v).toLocaleString(),
          },
          { title: t("orgWorkspace.actionColumn"), dataIndex: "action" },
          { title: t("orgWorkspace.actorColumn"), dataIndex: "actor_id" },
          { title: t("orgWorkspace.targetColumn"), dataIndex: "target_id" },
        ]}
      />
    </Card>
  );
}
