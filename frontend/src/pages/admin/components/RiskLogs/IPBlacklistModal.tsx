import { Button, DatePicker, Form, Input, Modal, Table, Tag, Typography } from "antd";
import type { Dayjs } from "dayjs";
import { useCallback, useEffect, useState } from "react";
import type { RiskIPBlacklistEntry } from "../../types";
import { useAdminI18n } from "../../i18n";
import { formatAdminDateTime } from "../../utils/time";

type IPBlacklistModalProps = {
  open: boolean;
  onClose: () => void;
  onLoad: () => Promise<RiskIPBlacklistEntry[]>;
  onAdd: (ipAddress: string, reason: string, expiresAt?: string) => Promise<void>;
  onRemove: (ipAddress: string) => Promise<void>;
};

export function IPBlacklistModal({ open, onClose, onLoad, onAdd, onRemove }: IPBlacklistModalProps) {
  const { t } = useAdminI18n();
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
    if (open) {
      void refresh();
    }
  }, [open, refresh]);

  return (
    <Modal
      title={t("IP 黑名单管理")}
      open={open}
      width={820}
      footer={null}
      onCancel={onClose}
    >
      <Form
        form={form}
        layout="inline"
        style={{ marginBottom: 16, rowGap: 12 }}
        onFinish={(values) => {
          void (async () => {
            setSubmitting(true);
            try {
              await onAdd(
                values.ip_address.trim(),
                (values.reason || "").trim(),
                values.expires_at ? values.expires_at.toISOString() : undefined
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
          rules={[{ required: true, message: t("请输入 IP 或 CIDR") }]}
        >
          <Input placeholder={t("IP 或 CIDR，如 1.2.3.4/24")} style={{ width: 200 }} />
        </Form.Item>
        <Form.Item name="reason">
          <Input placeholder={t("封禁原因（可选）")} style={{ width: 180 }} />
        </Form.Item>
        <Form.Item name="expires_at">
          <DatePicker showTime placeholder={t("过期时间（留空永久）")} style={{ width: 190 }} />
        </Form.Item>
        <Form.Item>
          <Button type="primary" danger htmlType="submit" loading={submitting}>
            {t("加入黑名单")}
          </Button>
        </Form.Item>
      </Form>

      <Table<RiskIPBlacklistEntry>
        rowKey="id"
        size="small"
        loading={loading}
        dataSource={items}
        pagination={{ pageSize: 10 }}
        columns={[
          {
            title: "IP / CIDR",
            dataIndex: "ip_address",
            width: 180,
            render: (value: string) => <Typography.Text code>{value}</Typography.Text>
          },
          {
            title: t("封禁原因"),
            dataIndex: "reason",
            render: (value?: string) => value || "-"
          },
          {
            title: t("过期时间"),
            dataIndex: "expires_at",
            width: 170,
            render: (value?: string) => (value ? formatAdminDateTime(value) : <Tag>{t("永久")}</Tag>)
          },
          {
            title: t("创建时间"),
            dataIndex: "created_at",
            width: 170,
            render: (value: string) => formatAdminDateTime(value)
          },
          {
            title: t("操作"),
            width: 90,
            render: (_, record) => (
              <Button
                type="link"
                size="small"
                onClick={() => {
                  Modal.confirm({
                    title: t("确认解封该 IP？"),
                    content: record.ip_address,
                    okText: t("确认解封"),
                    cancelText: t("取消"),
                    onOk: async () => {
                      await onRemove(record.ip_address);
                      await refresh();
                    }
                  });
                }}
              >
                {t("解封")}
              </Button>
            )
          }
        ]}
      />
    </Modal>
  );
}
