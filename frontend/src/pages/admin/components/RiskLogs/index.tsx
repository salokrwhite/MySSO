import { Button, Card, Col, DatePicker, Form, Input, InputNumber, Modal, Progress, Row, Select, Space, Statistic, Table, Tabs, Tag, Tooltip, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";
import type { ColumnsType } from "antd/es/table";
import type { Dayjs } from "dayjs";
import dayjs from "dayjs";
import type { AdminRiskStats, RiskAccountSummary, RiskEvent, RiskEventListResponse, RiskIPBlacklistEntry } from "../../types";
import { useAdminI18n } from "../../i18n";
import { formatAdminDateTime } from "../../utils/time";
import { IPBlacklistModal } from "./IPBlacklistModal";
import { UserRiskEventsDrawer } from "./UserRiskEventsDrawer";

type RiskLogsPanelProps = {
  activeTab: "accounts" | "events";
  onTabChange: (tab: "accounts" | "events") => void;
  accountSummaries: RiskAccountSummary[];
  accountSummariesTotal: number;
  accountPage: number;
  accountPageSize: number;
  events: RiskEvent[];
  eventsTotal: number;
  eventPage: number;
  eventPageSize: number;
  stats: AdminRiskStats;
  userIDFilter: string;
  eventTypeFilter: string;
  levelFilter: string;
  refreshing: boolean;
  deletingEvents: boolean;
  onRefresh: () => void;
  onAccountPageChange: (page: number, pageSize: number) => void;
  onEventPageChange: (page: number, pageSize: number) => void;
  onUserIDFilterChange: (value: string) => void;
  onEventTypeFilterChange: (value: string) => void;
  onLevelFilterChange: (value: string) => void;
  onClearRiskProfile: (userID: string) => Promise<void>;
  onMarkFalsePositive: (userID: string, input: { note: string; hours: number }) => Promise<void>;
  onDeleteEvents: (input: { startAt: string; endAt: string }) => Promise<void>;
  onBlockIP: (ipAddress: string, reason: string, expiresAt?: string) => Promise<void>;
  onFetchUserEvents: (query: { userID: string; page: number; pageSize: number; eventType: string }) => Promise<RiskEventListResponse>;
  onLoadIPBlacklist: () => Promise<RiskIPBlacklistEntry[]>;
  onUnblockIP: (ipAddress: string) => Promise<void>;
};

const levelColors: Record<string, string> = {
  critical: "red",
  high: "volcano",
  medium: "gold",
  low: "green",
  none: "default"
};

const actionColors: Record<string, string> = {
  block: "red",
  step_up: "orange",
  captcha: "gold",
  allow: "green",
  logged: "blue"
};

const eventColors: Record<string, string> = {
  login: "green",
  login_success: "green",
  login_allowed: "green",
  login_failed: "orange",
  login_blocked: "red",
  security_operation: "purple",
  refresh_token_reuse: "magenta"
};

function locationText(record: Partial<RiskAccountSummary & RiskEvent>) {
  const country = record.last_ip_country || record.ip_country;
  const region = record.last_ip_region || record.ip_region;
  const city = record.last_ip_city || record.ip_city;
  return [country, region, city].filter(Boolean).join(" / ") || "-";
}

function scoreStatus(score: number) {
  if (score >= 80) {
    return "exception" as const;
  }
  if (score >= 60) {
    return "active" as const;
  }
  return "normal" as const;
}

function eventText(t: (key: string) => string, value?: string) {
  return value ? t(`risk.event.${value}`) : "-";
}

function actionText(t: (key: string) => string, value?: string) {
  return value ? t(`risk.action.${value}`) : "-";
}

function signalText(t: (key: string) => string, value?: string) {
  return value ? t(`risk.signal.${value}`) : "-";
}

function statusText(t: (key: string) => string, value?: string) {
  return value ? t(`account.status.${value}`) : "-";
}

function roleText(t: (key: string) => string, value?: string) {
  return value ? t(`account.role.${value}`) : "-";
}

function formatSignalLabel(t: (key: string) => string, name: string, weight: number) {
  const label = signalText(t, name);
  if (weight > 0) {
    return `${label} +${weight}`;
  }
  if (weight < 0) {
    return `${label} ${weight}`;
  }
  return label;
}

function signalTagColor(weight: number) {
  if (weight >= 20) {
    return "volcano";
  }
  if (weight > 0) {
    return "gold";
  }
  if (weight < 0) {
    return "green";
  }
  return "default";
}

export function RiskLogsPanel({
  activeTab,
  onTabChange,
  accountSummaries,
  accountSummariesTotal,
  accountPage,
  accountPageSize,
  events,
  eventsTotal,
  eventPage,
  eventPageSize,
  stats,
  userIDFilter,
  eventTypeFilter,
  levelFilter,
  refreshing,
  deletingEvents,
  onRefresh,
  onAccountPageChange,
  onEventPageChange,
  onUserIDFilterChange,
  onEventTypeFilterChange,
  onLevelFilterChange,
  onClearRiskProfile,
  onMarkFalsePositive,
  onDeleteEvents,
  onBlockIP,
  onFetchUserEvents,
  onLoadIPBlacklist,
  onUnblockIP
}: RiskLogsPanelProps) {
  const { t, tDynamic } = useAdminI18n();
  const levels24h = stats.levels_24h || {};
  const total24h = typeof stats.total_24h === "number"
    ? stats.total_24h
    : Object.values(levels24h).reduce((sum, count) => sum + (count || 0), 0);
  const [userSearch, setUserSearch] = useState(userIDFilter);
  const [deleteRange, setDeleteRange] = useState<[Dayjs | null, Dayjs | null] | null>(null);
  const [falsePositiveTarget, setFalsePositiveTarget] = useState<RiskAccountSummary | null>(null);
  const [falsePositiveForm] = Form.useForm<{ note: string; hours: number }>();
  const [blacklistModalOpen, setBlacklistModalOpen] = useState(false);
  const [drawerUserTarget, setDrawerUserTarget] = useState<RiskAccountSummary | null>(null);

  useEffect(() => {
    setUserSearch(userIDFilter);
  }, [userIDFilter]);

  const accountColumns = useMemo<ColumnsType<RiskAccountSummary>>(
    () => [
      {
        title: t("admin.account"),
        dataIndex: "email",
        width: 260,
        render: (_: string, record) => (
          <Space direction="vertical" size={0}>
            <Typography.Text strong>{record.email || record.display_name || "-"}</Typography.Text>
            <Typography.Text type="secondary" code copyable={{ text: record.user_id }}>
              {record.user_id}
            </Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.riskScore"),
        dataIndex: "comprehensive_score",
        width: 180,
        render: (score: number, record) => (
          <Space direction="vertical" size={2} style={{ minWidth: 140 }}>
            <Progress percent={score} size="small" status={scoreStatus(score)} />
            <Space size={6}>
              <Typography.Text strong>{score}</Typography.Text>
              <Tag color={levelColors[record.risk_level] || "default"}>{tDynamic(record.risk_level || "none")}</Tag>
            </Space>
          </Space>
        )
      },
      {
        title: t("admin.accountUsage"),
        width: 240,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Typography.Text>{t("admin.loginSuccess")} {record.login_success_count} / {t("admin.loginFailed")} {record.login_failure_count}</Typography.Text>
            <Typography.Text type="secondary">
              MFA {record.mfa_enabled ? t("admin.enabled3") : t("admin.disabled")} / {t("admin.devices")} {record.device_count}
            </Typography.Text>
            <Typography.Text type="secondary">
              {t("admin.lastLogin")} {record.last_login_at ? formatAdminDateTime(record.last_login_at) : "-"}
            </Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.latestRisk"),
        width: 260,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Space wrap size={6}>
              <Tag color={record.last_event_type ? (eventColors[record.last_event_type] || "blue") : "default"}>
                {record.last_event_type ? eventText(tDynamic, record.last_event_type) : t("admin.noEvent")}
              </Tag>
              <Tag color={actionColors[record.last_action_taken || ""] || "default"}>{actionText(tDynamic, record.last_action_taken)}</Tag>
            </Space>
            <Typography.Text type="secondary">{record.last_ip_address || "-"}</Typography.Text>
            <Typography.Text type="secondary">{locationText(record)}</Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.actionStats"),
        width: 180,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Typography.Text>{t("admin.blocked")} {record.blocked_count}</Typography.Text>
            <Typography.Text>{t("admin.stepUp")} {record.step_up_count}</Typography.Text>
            <Typography.Text>{t("admin.captcha")} {record.captcha_count}</Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.accountStatus"),
        width: 150,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Tag color={record.status === "active" ? "green" : record.status === "frozen" ? "red" : "gold"}>{statusText(tDynamic, record.status)}</Tag>
            <Typography.Text type="secondary">{roleText(tDynamic, record.role)}</Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.latestEventTime"),
        dataIndex: "last_event_at",
        width: 200,
        render: (value?: string) => (
          <span style={{ whiteSpace: "nowrap" }}>{value ? formatAdminDateTime(value) : "-"}</span>
        )
      },
      {
        title: t("admin.trustMitigation"),
        width: 220,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Typography.Text type="secondary">{t("admin.trustedUntil")} {record.trusted_until ? formatAdminDateTime(record.trusted_until) : "-"}</Typography.Text>
            <Typography.Text type="secondary">{t("admin.mitigatedUntil")} {record.mitigated_until ? formatAdminDateTime(record.mitigated_until) : "-"}</Typography.Text>
            <Typography.Text type="secondary">{t("admin.falsePositiveUntil")} {record.false_positive_until ? formatAdminDateTime(record.false_positive_until) : "-"}</Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.actions"),
        fixed: "right",
        width: 170,
        render: (_, record) => (
          <Space direction="vertical" size={6}>
            <Button size="small" type="link" style={{ padding: 0, height: "auto", textAlign: "left" }} onClick={() => setDrawerUserTarget(record)}>
              {t("admin.viewEvents")}
            </Button>
            <Button
              size="small"
              danger
              onClick={() => {
                Modal.confirm({
                  title: t("admin.resetThisAccountSRisk"),
                  content: t("admin.thisResetsTheRiskScore"),
                  okText: t("admin.confirmReset"),
                  cancelText: t("admin.cancel"),
                  okButtonProps: { danger: true },
                  onOk: () => onClearRiskProfile(record.user_id)
                });
              }}
            >
              {t("admin.resetProfile")}
            </Button>
            <Button
              size="small"
              onClick={() => {
                falsePositiveForm.setFieldsValue({ note: record.false_positive_note || "", hours: 72 });
                setFalsePositiveTarget(record);
              }}
            >
              {t("admin.markFalsePositive")}
            </Button>
          </Space>
        )
      }
    ],
    [falsePositiveForm, onClearRiskProfile, t],
  );

  const eventColumns = useMemo<ColumnsType<RiskEvent>>(
    () => [
      {
        title: t("admin.time"),
        dataIndex: "created_at",
        width: 200,
        render: (value: string) => (
          <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value)}</span>
        )
      },
      {
        title: t("admin.account"),
        dataIndex: "user_id",
        width: 260,
        render: (value: string, record) => (
          <Space direction="vertical" size={0}>
            <Typography.Text strong>{record.email || record.display_name || "-"}</Typography.Text>
            {value ? (
              <Typography.Text type="secondary" code copyable={{ text: value }}>
                {value}
              </Typography.Text>
            ) : (
              <Typography.Text type="secondary">-</Typography.Text>
            )}
          </Space>
        )
      },
      {
        title: t("admin.event"),
        dataIndex: "event_type",
        width: 150,
        render: (value: string) => (
          <Tag color={eventColors[value] || "blue"}>{eventText(tDynamic, value)}</Tag>
        )
      },
      {
        title: t("admin.scoreLevel"),
        width: 150,
        render: (_, record) => (
          <Space>
            <Typography.Text strong>{record.risk_score}</Typography.Text>
            <Tag color={levelColors[record.risk_level] || "default"}>{tDynamic(record.risk_level || "none")}</Tag>
          </Space>
        )
      },
      {
        title: t("admin.action"),
        dataIndex: "action_taken",
        width: 120,
        render: (value: string) => <Tag color={actionColors[value] || "default"}>{actionText(tDynamic, value)}</Tag>
      },
      {
        title: "IP / Location",
        width: 360,
        render: (_, record) => {
          const loc = locationText(record);
          return (
            <div style={{ display: "inline-flex", alignItems: "center", gap: 8, whiteSpace: "nowrap" }}>
              <Typography.Text>{record.ip_address || "-"}</Typography.Text>
              {loc !== "-" ? <Typography.Text type="secondary">· {loc}</Typography.Text> : null}
              {record.ip_address ? (
                <Button
                  type="link"
                  size="small"
                  danger
                  style={{ padding: 0, height: "auto" }}
                  onClick={() => {
                    Modal.confirm({
                      title: t("admin.addThisIpToThe"),
                      content: `${record.ip_address} (${loc})`,
                      okText: t("admin.confirmBlock"),
                      cancelText: t("admin.cancel"),
                      okButtonProps: { danger: true },
                      onOk: () => onBlockIP(record.ip_address, `risk_log:${record.event_type || "manual"}`)
                    });
                  }}
                >
                  {t("admin.blockIp")}
                </Button>
              ) : null}
            </div>
          );
        }
      },
      {
        title: t("admin.deviceClient"),
        width: 220,
        render: (_, record) => (
          <Space direction="vertical" size={0}>
            <Typography.Text>{record.client_type || "-"}</Typography.Text>
            <Typography.Text type="secondary" code ellipsis style={{ maxWidth: 180 }}>
              {record.device_fingerprint || record.device_key_id || "-"}
            </Typography.Text>
          </Space>
        )
      },
      {
        title: t("admin.signals"),
        dataIndex: "signals",
        width: 300,
        render: (signals?: RiskEvent["signals"]) => signals?.length ? (
          <Space wrap size={[4, 4]}>
            {signals.slice(0, 8).map((signal, index) => {
              const tag = (
                <Tag key={`${signal.category}:${signal.name}:${signal.weight}:${index}`} color={signalTagColor(signal.weight)}>
                  {formatSignalLabel(tDynamic, signal.name, signal.weight)}
                </Tag>
              );
              return signal.detail ? (
                <Tooltip key={`${signal.category}:${signal.name}:${signal.weight}:${index}`} title={signal.detail}>
                  {tag}
                </Tooltip>
              ) : tag;
            })}
          </Space>
        ) : "-"
      },
      {
        title: t("admin.failureReason"),
        dataIndex: "failure_reason",
        width: 180,
        render: (value: string) => value || "-"
      }
    ],
    [onBlockIP, t],
  );

  const confirmDeleteRange = () => {
    const [start, end] = deleteRange || [];
    if (!start || !end) {
      Modal.warning({
        title: t("admin.pleaseSelectAHistoricalTime"),
        okText: t("admin.confirm")
      });
      return;
    }
    const cutoff = dayjs().subtract(7, "day");
    if (end.isAfter(cutoff)) {
      Modal.warning({
        title: t("admin.onlyRiskLogsOlderThan"),
        okText: t("admin.confirm")
      });
      return;
    }
    Modal.confirm({
      title: t("admin.cleanHistoricalRiskLogsIn"),
      content: t("admin.onlyLogsOlderThan7"),
      okText: t("admin.confirmCleanup"),
      cancelText: t("admin.cancel"),
      okButtonProps: { danger: true },
      onOk: () => onDeleteEvents({
        startAt: start.toISOString(),
        endAt: end.toISOString()
      })
    });
  };

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      <Row gutter={[16, 16]}>
        <Col xs={24} md={6}>
          <Card>
            <Statistic title={t("admin.riskEvents")} value={eventsTotal} />
          </Card>
        </Col>
        <Col xs={24} md={6}>
          <Card>
            <Statistic title={t("admin.text24hRiskEvents")} value={total24h} />
          </Card>
        </Col>
        <Col xs={24} md={6}>
          <Card>
            <Statistic title={t("admin.highRiskEvents24h")} value={(levels24h.high || 0) + (levels24h.critical || 0)} />
          </Card>
        </Col>
        <Col xs={24} md={6}>
          <Card>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start" }}>
              <Statistic title={t("admin.ipBlacklist")} value={stats.ip_blacklist_count || 0} />
              <Button size="small" onClick={() => setBlacklistModalOpen(true)}>
                {t("admin.manage")}
              </Button>
            </div>
          </Card>
        </Col>
      </Row>

      <Card className="settings-shell-card">
        <div className="settings-tabs-header">
          <Tabs
            activeKey={activeTab}
            className="settings-tabs"
            onChange={(key) => onTabChange(key as "accounts" | "events")}
            tabBarExtraContent={
              <Button size="small" onClick={onRefresh} loading={refreshing}>
                {t("admin.refresh")}
              </Button>
            }
            items={[
              { key: "accounts", label: t("admin.accountRiskProfile") },
              { key: "events", label: t("admin.riskEventDetails") }
            ]}
          />
        </div>

        <div className="settings-scroll-body" style={{ paddingTop: 20 }}>
          {activeTab === "accounts" ? (
            <>
              <Space wrap style={{ width: "100%", marginBottom: 16 }}>
                <Input.Search
                  allowClear
                  style={{ width: 280 }}
                  placeholder={t("admin.filterByUserId")}
                  value={userSearch}
                  onChange={(event) => {
                    setUserSearch(event.target.value);
                    if (!event.target.value) {
                      onUserIDFilterChange("");
                    }
                  }}
                  onSearch={(value) => onUserIDFilterChange(value.trim())}
                />
                <Select
                  style={{ width: 160 }}
                  value={levelFilter}
                  onChange={onLevelFilterChange}
                  options={[
                    { value: "all", label: t("admin.allLevels") },
                    { value: "critical", label: t("critical") },
                    { value: "high", label: t("high") },
                    { value: "medium", label: t("medium") },
                    { value: "low", label: t("low") },
                    { value: "none", label: t("none") }
                  ]}
                />
              </Space>
              <Table
                rowKey="user_id"
                loading={refreshing}
                dataSource={accountSummaries}
                columns={accountColumns}
                scroll={{ x: 1450 }}
                pagination={{
                  current: accountPage,
                  pageSize: accountPageSize,
                  total: accountSummariesTotal,
                  showSizeChanger: true,
                  pageSizeOptions: ["10", "20", "50", "100"],
                  onChange: onAccountPageChange
                }}
              />
            </>
          ) : (
            <>
              <Space wrap style={{ width: "100%", marginBottom: 16, justifyContent: "space-between" }}>
                <Space wrap>
                  <Input.Search
                    allowClear
                    style={{ width: 280 }}
                    placeholder={t("admin.filterByUserId")}
                    value={userSearch}
                    onChange={(event) => {
                      setUserSearch(event.target.value);
                      if (!event.target.value) {
                        onUserIDFilterChange("");
                      }
                    }}
                    onSearch={(value) => onUserIDFilterChange(value.trim())}
                  />
                  <Select
                    style={{ width: 180 }}
                    value={eventTypeFilter}
                    onChange={onEventTypeFilterChange}
                    options={[
                      { value: "all", label: t("admin.allEvents") },
                      { value: "login", label: eventText(tDynamic, "login") },
                      { value: "login_failed", label: eventText(tDynamic, "login_failed") },
                      { value: "login_blocked", label: eventText(tDynamic, "login_blocked") },
                      { value: "security_operation", label: eventText(tDynamic, "security_operation") },
                      { value: "refresh_token_reuse", label: eventText(tDynamic, "refresh_token_reuse") }
                    ]}
                  />
                </Space>
                <Space wrap style={{ justifyContent: "flex-end" }}>
                  <DatePicker.RangePicker
                    showTime
                    value={deleteRange}
                    disabledDate={(current) => Boolean(current && current.isAfter(dayjs().subtract(7, "day").endOf("day")))}
                    onChange={(value) => setDeleteRange((value as [Dayjs | null, Dayjs | null]) ?? null)}
                    presets={[
                      { label: t("admin.text30To7DaysAgo"), value: [dayjs().subtract(30, "day"), dayjs().subtract(7, "day").subtract(1, "minute")] },
                      { label: t("admin.text90To7DaysAgo"), value: [dayjs().subtract(90, "day"), dayjs().subtract(7, "day").subtract(1, "minute")] }
                    ]}
                  />
                  <Button danger loading={deletingEvents} onClick={confirmDeleteRange}>
                    {t("admin.cleanLogs7d")}
                  </Button>
                </Space>
              </Space>
              <Table
                rowKey="id"
                loading={refreshing}
                dataSource={events}
                columns={eventColumns}
                scroll={{ x: 1780 }}
                pagination={{
                  current: eventPage,
                  pageSize: eventPageSize,
                  total: eventsTotal,
                  showSizeChanger: true,
                  pageSizeOptions: ["10", "20", "50", "100"],
                  onChange: onEventPageChange
                }}
              />
            </>
          )}
        </div>
      </Card>

      <Modal
        title={t("admin.markFalsePositive")}
        open={Boolean(falsePositiveTarget)}
        okText={t("admin.confirm")}
        cancelText={t("admin.cancel")}
        onCancel={() => setFalsePositiveTarget(null)}
        onOk={() => {
          void falsePositiveForm.validateFields().then(async (values) => {
            if (!falsePositiveTarget) {
              return;
            }
            await onMarkFalsePositive(falsePositiveTarget.user_id, values);
            setFalsePositiveTarget(null);
          });
        }}
      >
        <Form form={falsePositiveForm} layout="vertical" initialValues={{ note: "", hours: 72 }}>
          <Form.Item label={t("admin.mitigationHours")} name="hours" rules={[{ required: true, message: t("admin.enterHours") }]}>
            <InputNumber min={1} max={8760} precision={0} style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item label={t("admin.note")} name="note">
            <Input.TextArea rows={3} maxLength={500} showCount />
          </Form.Item>
        </Form>
      </Modal>
      <IPBlacklistModal
        open={blacklistModalOpen}
        onClose={() => setBlacklistModalOpen(false)}
        onLoad={onLoadIPBlacklist}
        onAdd={onBlockIP}
        onRemove={onUnblockIP}
      />

      <UserRiskEventsDrawer
        target={drawerUserTarget}
        onClose={() => setDrawerUserTarget(null)}
        onFetchEvents={onFetchUserEvents}
        onBlockIP={onBlockIP}
      />
    </Space>
  );
}
