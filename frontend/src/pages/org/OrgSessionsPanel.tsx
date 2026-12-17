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
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import {
  buildSessionActivityColumns,
  useAutoRefreshWhenVisible,
} from "../../components/sessions/sharedSessionColumns";
import type { SessionViewItem } from "../../types/session";

type OrgSessionsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgSessionsPanel({ orgId, canWrite }: OrgSessionsPanelProps) {
  const { t, i18n } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const [items, setItems] = useState<SessionViewItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [ipFilter, setIpFilter] = useState("");
  const [appliedOrgId, setAppliedOrgId] = useState(orgId);
  const [loading, setLoading] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(false);
  const reqSeqRef = useRef(0);

  if (orgId !== appliedOrgId) {
    setAppliedOrgId(orgId);
    setPage(1);
    setIpFilter("");
  }

  const load = useCallback(
    async (silent = false) => {
      const seq = ++reqSeqRef.current;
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
        if (seq !== reqSeqRef.current) return;
        setItems(res.items || []);
        setTotal(res.total || 0);
      } catch (err) {
        if (seq !== reqSeqRef.current) return;
        if (!silent) {
          message.error(
            err instanceof Error
              ? err.message
              : t("orgWorkspace.sessionsLoadFailed"),
          );
        }
      } finally {
        if (!silent && seq === reqSeqRef.current) setLoading(false);
      }
    },
    [orgId, page, pageSize, ipFilter, t],
  );

  useEffect(() => {
    void load();
  }, [load]);

  const handleAutoRefreshTick = useCallback(() => {
    void load(true);
  }, [load]);

  useAutoRefreshWhenVisible(autoRefresh, handleAutoRefreshTick, 10000);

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

  const activityColumns = useMemo(
    () =>
      buildSessionActivityColumns({
        deviceTitle: t("security.sessionDeviceCol"),
        lastSeenTitle: t("security.sessionLastSeenCol"),
        expiresAtTitle: t("security.sessionExpiresCol"),
        locale: i18n.language,
      }),
    [i18n.language, t],
  );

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
          key={orgId}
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
            setPage(ps !== pageSize ? 1 : p);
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
                    <Tag color="purple">
                      {t("orgWorkspace.sessionsAccountManaged")}
                    </Tag>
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
          ...activityColumns,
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
                      <Button
                        type="link"
                        danger
                        size="small"
                        disabled={row.is_current}
                      >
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
