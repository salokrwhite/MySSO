import { Button, Modal, Popconfirm, Space, Table, Tag, Typography, message } from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type { SessionViewItem } from "../../admin/components/SessionManagement";

type ActiveSessionsModalProps = {
  open: boolean;
  onClose: () => void;
};

export function ActiveSessionsModal({ open, onClose }: ActiveSessionsModalProps) {
  const { t } = useTranslation();
  const [items, setItems] = useState<SessionViewItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [revokingOthers, setRevokingOthers] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api<{ items?: SessionViewItem[] }>("/me/sessions");
      setItems(res.items || []);
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("common.loadingFailed"));
    } finally {
      setLoading(false);
    }
  }, [t]);

  useEffect(() => {
    if (open) {
      void load();
    }
  }, [open, load]);

  async function handleRevokeOne(sessionId: string) {
    try {
      const res = await api<{ revoked_current?: boolean }>(
        `/me/sessions/${encodeURIComponent(sessionId)}`,
        { method: "DELETE" },
      );
      message.success(t("security.sessionRevoked"));
      if (res.revoked_current) {
        window.location.href = "/login";
        return;
      }
      await load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("common.operationFailed"));
    }
  }

  async function handleRevokeOthers() {
    setRevokingOthers(true);
    try {
      await api("/me/sessions/revoke-others", { method: "POST" });
      message.success(t("security.otherSessionsRevoked"));
      await load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("common.operationFailed"));
    } finally {
      setRevokingOthers(false);
    }
  }

  const hasOtherSessions = items.some((item) => !item.is_current);

  return (
    <Modal
      open={open}
      title={t("security.activeSessionsTitle")}
      width={720}
      destroyOnHidden
      onCancel={onClose}
      footer={
        <Space>
          {hasOtherSessions ? (
            <Popconfirm
              title={t("security.revokeOtherSessionsConfirm")}
              onConfirm={() => void handleRevokeOthers()}
            >
              <Button danger loading={revokingOthers}>
                {t("security.revokeOtherSessions")}
              </Button>
            </Popconfirm>
          ) : null}
          <Button onClick={onClose}>{t("common.close")}</Button>
        </Space>
      }
    >
      <Typography.Paragraph type="secondary" style={{ marginBottom: 12 }}>
        {t("security.activeSessionsDesc")}
      </Typography.Paragraph>
      <Table<SessionViewItem>
        rowKey="session_id"
        size="small"
        loading={loading}
        dataSource={items}
        pagination={false}
        scroll={{ x: "max-content" }}
        columns={[
          {
            title: t("security.sessionDeviceCol"),
            key: "device",
            render: (_, row) => (
              <div>
                <Space size={6}>
                  <Typography.Text strong>{row.ip_address || "-"}</Typography.Text>
                  {row.is_current ? (
                    <Tag color="blue">{t("security.currentSessionTag")}</Tag>
                  ) : null}
                </Space>
                <div>
                  <Typography.Text
                    type="secondary"
                    style={{ fontSize: 12, maxWidth: 260, display: "inline-block" }}
                    ellipsis={{ tooltip: row.user_agent }}
                  >
                    {row.user_agent || row.client_type || "-"}
                  </Typography.Text>
                </div>
              </div>
            ),
          },
          {
            title: t("security.sessionLastSeenCol"),
            dataIndex: "last_seen_at",
            width: 165,
            render: (v?: string, row?: SessionViewItem) =>
              v
                ? new Date(v).toLocaleString()
                : row?.authenticated_at
                  ? new Date(row.authenticated_at).toLocaleString()
                  : "-",
          },
          {
            title: t("security.sessionExpiresCol"),
            dataIndex: "expires_at",
            width: 165,
            render: (v: string) => (v ? new Date(v).toLocaleString() : "-"),
          },
          {
            title: t("common.action"),
            key: "action",
            width: 90,
            render: (_, row) => (
              <Popconfirm
                title={t("security.revokeSessionConfirm")}
                onConfirm={() => void handleRevokeOne(row.session_id)}
              >
                <Button type="link" danger size="small">
                  {t("security.revokeSessionBtn")}
                </Button>
              </Popconfirm>
            ),
          },
        ]}
      />
    </Modal>
  );
}
