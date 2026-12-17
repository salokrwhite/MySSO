import { Button, Card, DatePicker, Empty, Form, Grid, Input, List, Modal, Space, Table, Tag, Typography } from "antd";
import type { Dayjs } from "dayjs";
import { useCallback, useEffect, useState } from "react";
import type { RiskIPBlacklistEntry } from "../../types";
import { useAdminI18n } from "../../i18n";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";

type IPBlacklistTabProps = {
  active: boolean;
  refreshKey?: number;
  onLoad: () => Promise<RiskIPBlacklistEntry[]>;
  onAdd: (ipAddress: string, reason: string, expiresAt?: string) => Promise<void>;
  onRemove: (ipAddress: string) => Promise<void>;
};

export function IPBlacklistTab({ active, refreshKey = 0, onLoad, onAdd, onRemove }: IPBlacklistTabProps) {
  const { t, locale } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [items, setItems] = useState<RiskIPBlacklistEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm<{ ip_address: string; reason?: string; expires_at?: Dayjs | null }>();

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const list = await onLoad();
      setItems(list);
    } finally {
      setLoading(false);
    }
  }, [onLoad]);

  useEffect(() => {
    if (active) {
      void refresh();
    }
  }, [active, refresh, refreshKey]);

  function confirmUnblock(record: RiskIPBlacklistEntry) {
    Modal.confirm({
      title: t("admin.removeThisIpFromThe"),
      content: record.ip_address,
      okText: t("admin.confirmUnblock"),
      cancelText: t("admin.cancel"),
      onOk: async () => {
        await onRemove(record.ip_address);
        await refresh();
      },
    });
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Form
        form={form}
        layout={isMobile ? "vertical" : "inline"}
        style={{ rowGap: 12 }}
        onFinish={(values) => {
          void (async () => {
            setSubmitting(true);
            try {
              await onAdd(
                values.ip_address.trim(),
                (values.reason || "").trim(),
                values.expires_at ? values.expires_at.toISOString() : undefined,
              );
              form.resetFields();
              await refresh();
            } finally {
              setSubmitting(false);
            }
          })();
        }}
      >
        <Form.Item
          name="ip_address"
          rules={[{ required: true, message: t("admin.pleaseEnterAnIpOr") }]}
          style={{ width: isMobile ? "100%" : undefined, marginBottom: isMobile ? 10 : undefined }}
        >
          <Input placeholder={t("admin.ipOrCidrEG")} style={{ width: isMobile ? "100%" : 220 }} />
        </Form.Item>
        <Form.Item
          name="reason"
          style={{ width: isMobile ? "100%" : undefined, marginBottom: isMobile ? 10 : undefined }}
        >
          <Input placeholder={t("admin.reasonOptional")} style={{ width: isMobile ? "100%" : 200 }} />
        </Form.Item>
        <Form.Item
          name="expires_at"
          style={{ width: isMobile ? "100%" : undefined, marginBottom: isMobile ? 12 : undefined }}
        >
          <DatePicker
            showTime
            placeholder={t("admin.expiresAtEmptyPermanent")}
            style={{ width: isMobile ? "100%" : 210 }}
          />
        </Form.Item>
        <Form.Item style={{ width: isMobile ? "100%" : undefined, marginBottom: 0 }}>
          <Button type="primary" danger htmlType="submit" loading={submitting} block={isMobile}>
            {t("admin.addToBlacklist")}
          </Button>
        </Form.Item>
      </Form>

      {isMobile ? (
        <List<RiskIPBlacklistEntry>
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty /> }}
          pagination={{ pageSize: 10, simple: true }}
          renderItem={(record) => (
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
                      alignItems: "center",
                      gap: 8,
                    }}
                  >
                    <Typography.Text code copyable={{ text: record.ip_address }} style={{ wordBreak: "break-all" }}>
                      {record.ip_address}
                    </Typography.Text>
                    <Button size="small" type="link" onClick={() => confirmUnblock(record)}>
                      {t("admin.unblock")}
                    </Button>
                  </div>
                  <div style={{ fontSize: 12 }}>
                    <Typography.Text type="secondary">{t("admin.reason")}: </Typography.Text>
                    <Typography.Text style={{ wordBreak: "break-word" }}>{record.reason || "-"}</Typography.Text>
                  </div>
                  <Space size={8} wrap>
                    {record.expires_at ? (
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {t("admin.expiresAt")}: {formatAdminDateTime(record.expires_at, locale)}
                      </Typography.Text>
                    ) : (
                      <Tag style={{ marginInlineEnd: 0 }}>{t("admin.permanent")}</Tag>
                    )}
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {formatAdminDateTime(record.created_at, locale)}
                    </Typography.Text>
                  </Space>
                </Space>
              </Card>
            </List.Item>
          )}
        />
      ) : (
        <Table<RiskIPBlacklistEntry>
          rowKey="id"
          size="small"
          loading={loading}
          dataSource={items}
          scroll={{ x: 760 }}
          pagination={{ pageSize: 10 }}
          columns={[
            {
              title: "IP / CIDR",
              dataIndex: "ip_address",
              width: 200,
              render: (value: string) => <Typography.Text code copyable={{ text: value }}>{value}</Typography.Text>,
            },
            {
              title: t("admin.reason"),
              dataIndex: "reason",
              render: (value?: string) => value || "-",
            },
            {
              title: t("admin.expiresAt"),
              dataIndex: "expires_at",
              width: 180,
              render: (value?: string) => (value ? formatAdminDateTime(value, locale) : <Tag>{t("admin.permanent")}</Tag>),
            },
            {
              title: t("admin.createdAt"),
              dataIndex: "created_at",
              width: 180,
              render: (value: string) => formatAdminDateTime(value, locale),
            },
            {
              title: t("admin.actions"),
              width: 90,
              render: (_, record) => (
                <Button type="link" size="small" onClick={() => confirmUnblock(record)}>
                  {t("admin.unblock")}
                </Button>
              ),
            },
          ]}
        />
      )}
    </Space>
  );
}
