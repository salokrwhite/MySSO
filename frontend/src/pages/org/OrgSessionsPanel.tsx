import { ReloadOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Grid,
  Input,
  Popconfirm,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import type { SessionViewItem } from "../admin/components/SessionManagement";

type OrgSessionsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgSessionsPanel({ orgId, canWrite }: OrgSessionsPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const [items, setItems] = useState<SessionViewItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [ipFilter, setIpFilter] = useState("");
  const [loading, setLoading] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(false);

  const load = useCallback(async (silent = false) => {
    if (!silent) setLoading(true);
    try {
      const qs = new URLSearchParams({
        page: String(page),
        page_size: String(pageSize),
      });
      if (ipFilter.trim()) qs.set("ip", ipFilter.trim());
      const res = await api<{ items?: SessionViewItem[]; total?: number }>(
        `/orgs/${encodeURIComponent(orgId)}/sessions?${qs.toString()}`,
      );
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      if (!silent) {
        message.error(
          err instanceof Error ? err.message : t("orgWorkspace.sessionsLoadFailed"),
        );
      }
    } finally {
      if (!silent) setLoading(false);
    }
  }, [orgId, page, pageSize, ipFilter, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (!autoRefresh) return;
    const timer = window.setInterval(() => {
      if (document.visibilityState === "visible") {
        void load(true);
      }
    }, 10000);
    const onVisibilityChange = () => {
      if (document.visibilityState === "visible") {
        void load(true);
      }
    };
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [autoRefresh, load]);

  async function handleRevoke(row: SessionViewItem) {
    try {
      const res = await api<{ action?: string }>(
        `/orgs/${encodeURIComponent(orgId)}/sessions/${encodeURIComponent(row.session_id)}`,
        { method: "DELETE" },
      );
      if (res.action === "org_context_cleared") {
        message.success(t("orgWorkspace.sessionsPersonalCleared"));
      } else {
        message.success(t("orgWorkspace.sessionsManagedRevoked"));
      }
      await load();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : t("common.operationFailed"),
      );
    }
  }

  return (
    <Card
      variant="borderless"
      style={{ borderRadius: 16 }}
      title={t("orgWorkspace.sessionsTitle")}
      extra={
        <Space size={12}>
          <Space size={6}>
            <Typography.Text type="secondary" style={{ fontSize: 13 }}>
              {t("orgWorkspace.sessionsAutoRefresh")}
            </Typography.Text>
            <Switch size="small" checked={autoRefresh} onChange={setAutoRefresh} />
          </Space>
          <Button icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>
            {t("orgWorkspace.refresh")}
          </Button>
        </Space>
      }
    >
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        title={t("orgWorkspace.sessionsFeatureNotice")}
      />

      <Space
        wrap
        direction={isMobile ? "vertical" : "horizontal"}
        style={{ width: "100%", marginBottom: 16 }}
      >
        <Input.Search
          allowClear
          placeholder={t("orgWorkspace.sessionsFilterByIP")}
          style={{ width: isMobile ? "100%" : 240 }}
          onSearch={(v) => {
            setIpFilter(v);
            setPage(1);
          }}
        />
      </Space>

      <Table<SessionViewItem>
        rowKey="session_id"
        loading={loading}
        dataSource={items}
        scroll={{ x: "max-content" }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: !isMobile,
          onChange: (p, ps) => {
            setPage(p);
            setPageSize(ps);
          },
        }}
        columns={[
          {
            title: t("orgWorkspace.sessionsMemberCol"),
            key: "member",
            render: (_, row) => (
              <div>
                <Space size={6} wrap>
                  <Typography.Text strong>
                    {row.user_email || row.user_id}
                  </Typography.Text>
                  {row.user_account_type === "managed" ? (
                    <Tag color="purple">{t("orgWorkspace.sessionsAccountManaged")}</Tag>
                  ) : (
                    <Tag>{t("orgWorkspace.sessionsAccountPersonal")}</Tag>
                  )}
                  {row.is_current ? (
                    <Tag color="blue">{t("security.currentSessionTag")}</Tag>
                  ) : null}
                </Space>
                {row.user_display_name ? (
                  <div>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {row.user_display_name}
                    </Typography.Text>
                  </div>
                ) : null}
              </div>
            ),
          },
          {
            title: t("security.sessionDeviceCol"),
            key: "client",
            render: (_, row) => (
              <div>
                <div>{row.ip_address || "-"}</div>
                <Typography.Text
                  type="secondary"
                  style={{ fontSize: 12, maxWidth: 260, display: "inline-block" }}
                  ellipsis={{ tooltip: row.user_agent }}
                >
                  {row.user_agent || row.client_type || "-"}
                </Typography.Text>
              </div>
            ),
          },
          {
            title: t("security.sessionLastSeenCol"),
            dataIndex: "last_seen_at",
            width: 170,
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
            width: 170,
            render: (v: string) => (v ? new Date(v).toLocaleString() : "-"),
          },
          ...(canWrite
            ? [
                {
                  title: t("common.action"),
                  key: "action",
                  width: 120,
                  render: (_: unknown, row: SessionViewItem) => (
                    <Popconfirm
                      title={
                        row.user_account_type === "managed"
                          ? t("orgWorkspace.sessionsRevokeManagedConfirm")
                          : t("orgWorkspace.sessionsClearPersonalConfirm")
                      }
                      onConfirm={() => void handleRevoke(row)}
                    >
                      <Button type="link" danger size="small" disabled={row.is_current}>
                        {row.user_account_type === "managed"
                          ? t("orgWorkspace.sessionsRevokeManagedBtn")
                          : t("orgWorkspace.sessionsClearPersonalBtn")}
                      </Button>
                    </Popconfirm>
                  ),
                },
              ]
            : []),
        ]}
      />
    </Card>
  );
}
