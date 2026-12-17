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
import { useCallback, useEffect, useMemo, useState } from "react";
import {
  buildSessionActivityColumns,
  useAutoRefreshWhenVisible,
} from "../../../../components/sessions/sharedSessionColumns";
import type { SessionViewItem } from "../../../../types/session";
import { useAdminI18n } from "../../i18n";
import {
  fetchAdminSessions,
  revokeAdminSession,
  revokeAdminUserSessions,
} from "../../services/sessionsApi";

export function SessionManagement() {
  const { t, locale } = useAdminI18n();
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

  const load = useCallback(
    async (silent = false) => {
      if (!silent) {
        setLoading(true);
      }
      try {
        const res = await fetchAdminSessions({
          page,
          pageSize,
          userId: userIdFilter,
          ip: ipFilter,
        });
        setItems(res.items || []);
        setTotal(res.total || 0);
      } catch (err) {
        if (!silent) {
          message.error(
            err instanceof Error ? err.message : t("admin.sessions.loadFailed"),
          );
        }
      } finally {
        if (!silent) {
          setLoading(false);
        }
      }
    },
    [ipFilter, page, pageSize, t, userIdFilter],
  );

  useEffect(() => {
    void load();
  }, [load]);

  const handleAutoRefreshTick = useCallback(() => {
    void load(true);
  }, [load]);

  useAutoRefreshWhenVisible(autoRefresh, handleAutoRefreshTick, 10000);

  const revokeOne = useCallback(
    async (sessionId: string) => {
      try {
        await revokeAdminSession(sessionId);
        message.success(t("admin.sessions.revokeOneSuccess"));
        await load();
      } catch (err) {
        message.error(
          err instanceof Error ? err.message : t("admin.sessions.actionFailed"),
        );
      }
    },
    [load, t],
  );

  const revokeAllForUser = useCallback(
    async (userId: string) => {
      try {
        await revokeAdminUserSessions(userId);
        message.success(t("admin.sessions.revokeAllSuccess"));
        await load();
      } catch (err) {
        message.error(
          err instanceof Error ? err.message : t("admin.sessions.actionFailed"),
        );
      }
    },
    [load, t],
  );

  const activityColumns = useMemo(
    () =>
      buildSessionActivityColumns({
        deviceTitle: t("admin.sessions.colIpClient"),
        lastSeenTitle: t("admin.sessions.colLastSeen"),
        authenticatedAtTitle: t("admin.sessions.colAuthenticatedAt"),
        expiresAtTitle: t("admin.sessions.colExpiresAt"),
        locale,
        maxUaWidth: 260,
      }),
    [locale, t],
  );

  return (
    <Card
      variant="borderless"
      style={{ borderRadius: 16 }}
      title={t("admin.sessions.title")}
      extra={
        <Space size={12}>
          <Space size={6}>
            <Typography.Text type="secondary" style={{ fontSize: 13 }}>
              {t("admin.sessions.autoRefresh")}
            </Typography.Text>
            <Switch
              size="small"
              checked={autoRefresh}
              onChange={setAutoRefresh}
            />
          </Space>
          <Button
            icon={<ReloadOutlined />}
            onClick={() => void load()}
            loading={loading}
          >
            {t("admin.sessions.refresh")}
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
          placeholder={t("admin.sessions.filterByUserId")}
          style={{ width: isMobile ? "100%" : 240 }}
          onSearch={(v) => {
            setUserIdFilter(v);
            setPage(1);
          }}
        />
        <Input.Search
          allowClear
          placeholder={t("admin.sessions.filterByIp")}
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
            title: t("admin.sessions.colUser"),
            key: "user",
            render: (_, row) => (
              <div>
                <Space size={6} wrap>
                  <Typography.Text strong>
                    {row.user_email || row.user_id}
                  </Typography.Text>
                  {row.is_current ? (
                    <Tag color="blue">{t("admin.sessions.currentTag")}</Tag>
                  ) : null}
                  {row.user_account_type === "managed" ? (
                    <Tag color="purple">{t("admin.sessions.managedTag")}</Tag>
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
          ...activityColumns,
          {
            title: t("admin.sessions.colActions"),
            key: "actions",
            width: 220,
            render: (_, row) => (
              <Space size={4}>
                <Popconfirm
                  title={t("admin.sessions.revokeOneConfirm")}
                  onConfirm={() => void revokeOne(row.session_id)}
                >
                  <Button
                    type="link"
                    danger
                    size="small"
                    disabled={row.is_current}
                  >
                    {t("admin.sessions.revokeOneBtn")}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  title={t("admin.sessions.revokeAllConfirm")}
                  onConfirm={() => void revokeAllForUser(row.user_id)}
                >
                  <Button
                    type="link"
                    danger
                    size="small"
                    disabled={row.is_current}
                  >
                    {t("admin.sessions.revokeAllBtn")}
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
