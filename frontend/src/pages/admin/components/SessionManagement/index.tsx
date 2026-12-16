import { ReloadOutlined } from "@ant-design/icons";
import {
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
import { api } from "../../../../api/client";
import { useAdminI18n } from "../../i18n";

export type SessionViewItem = {
  session_id: string;
  user_id: string;
  user_email?: string;
  user_display_name?: string;
  user_account_type?: "personal" | "managed";
  role: string;
  active_org_id?: string;
  ip_address?: string;
  user_agent?: string;
  client_type?: string;
  acr?: string;
  authenticated_at: string;
  last_seen_at?: string;
  expires_at: string;
  is_current?: boolean;
};

export function SessionManagement() {
  const { locale } = useAdminI18n();
  const isZh = locale.toLowerCase().startsWith("zh");
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const [items, setItems] = useState<SessionViewItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [userIdFilter, setUserIdFilter] = useState("");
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
      if (userIdFilter.trim()) qs.set("user_id", userIdFilter.trim());
      if (ipFilter.trim()) qs.set("ip", ipFilter.trim());
      const res = await api<{ items?: SessionViewItem[]; total?: number }>(
        `/admin/sessions?${qs.toString()}`,
      );
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      if (!silent) {
        message.error(
          err instanceof Error ? err.message : isZh ? "加载在线会话失败" : "Failed to load sessions",
        );
      }
    } finally {
      if (!silent) setLoading(false);
    }
  }, [page, pageSize, userIdFilter, ipFilter, isZh]);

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

  async function revokeOne(sessionId: string) {
    try {
      await api(`/admin/sessions/${encodeURIComponent(sessionId)}`, {
        method: "DELETE",
      });
      message.success(isZh ? "已强制下线该会话" : "Session revoked");
      await load();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : isZh ? "操作失败" : "Action failed",
      );
    }
  }

  async function revokeAllForUser(userId: string) {
    try {
      await api(`/admin/users/${encodeURIComponent(userId)}/sessions`, {
        method: "DELETE",
      });
      message.success(isZh ? "已强制下线该用户全部会话" : "All user sessions revoked");
      await load();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : isZh ? "操作失败" : "Action failed",
      );
    }
  }

  return (
    <Card
      variant="borderless"
      style={{ borderRadius: 16 }}
      title={isZh ? "在线会话管理" : "Online Sessions"}
      extra={
        <Space size={12}>
          <Space size={6}>
            <Typography.Text type="secondary" style={{ fontSize: 13 }}>
              {isZh ? "自动刷新 (10s)" : "Auto-refresh (10s)"}
            </Typography.Text>
            <Switch size="small" checked={autoRefresh} onChange={setAutoRefresh} />
          </Space>
          <Button icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>
            {isZh ? "刷新" : "Refresh"}
          </Button>
        </Space>
      }
    >
      <Space
        wrap
        direction={isMobile ? "vertical" : "horizontal"}
        style={{ width: "100%", marginBottom: 16 }}
      >
        <Input.Search
          allowClear
          placeholder={isZh ? "按用户 ID 筛选" : "Filter by User ID"}
          style={{ width: isMobile ? "100%" : 240 }}
          onSearch={(v) => {
            setUserIdFilter(v);
            setPage(1);
          }}
        />
        <Input.Search
          allowClear
          placeholder={isZh ? "按 IP 地址筛选" : "Filter by IP"}
          style={{ width: isMobile ? "100%" : 220 }}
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
            title: isZh ? "用户" : "User",
            key: "user",
            render: (_, row) => (
              <div>
                <Space size={6} wrap>
                  <Typography.Text strong>
                    {row.user_email || row.user_id}
                  </Typography.Text>
                  {row.is_current ? (
                    <Tag color="blue">{isZh ? "当前会话" : "Current"}</Tag>
                  ) : null}
                  {row.user_account_type === "managed" ? (
                    <Tag color="purple">{isZh ? "企业托管" : "Managed"}</Tag>
                  ) : null}
                </Space>
                <div>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {row.user_display_name ? `${row.user_display_name} · ` : ""}
                    {row.user_id}
                  </Typography.Text>
                </div>
              </div>
            ),
          },
          {
            title: isZh ? "登录 IP / 客户端" : "IP / Client",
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
            title: isZh ? "认证时间" : "Authenticated",
            dataIndex: "authenticated_at",
            width: 170,
            render: (v: string) => (v ? new Date(v).toLocaleString() : "-"),
          },
          {
            title: isZh ? "最近活跃" : "Last Seen",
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
            title: isZh ? "过期时间" : "Expires",
            dataIndex: "expires_at",
            width: 170,
            render: (v: string) => (v ? new Date(v).toLocaleString() : "-"),
          },
          {
            title: isZh ? "操作" : "Actions",
            key: "actions",
            width: 220,
            render: (_, row) => (
              <Space size={4}>
                <Popconfirm
                  title={isZh ? "确认下线此会话？" : "Sign out this session?"}
                  onConfirm={() => void revokeOne(row.session_id)}
                >
                  <Button type="link" danger size="small" disabled={row.is_current}>
                    {isZh ? "下线此会话" : "Sign Out Session"}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  title={
                    isZh
                      ? "确认下线该用户的全部会话？"
                      : "Sign out all sessions for this user?"
                  }
                  onConfirm={() => void revokeAllForUser(row.user_id)}
                >
                  <Button type="link" danger size="small" disabled={row.is_current}>
                    {isZh ? "下线该用户全部" : "Sign Out All"}
                  </Button>
                </Popconfirm>
              </Space>
            ),
          },
        ]}
      />
    </Card>
  );
}
