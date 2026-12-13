import { Button, Drawer, Modal, Select, Space, Table, Tag, Tooltip, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useMemo, useState } from "react";
import type { RiskAccountSummary, RiskEvent, RiskEventListResponse } from "../../types";
import { useAdminI18n } from "../../i18n";
import { formatAdminDateTime } from "../../utils/time";

type UserRiskEventsDrawerProps = {
  target: RiskAccountSummary | null;
  onClose: () => void;
  onFetchEvents: (query: { userID: string; page: number; pageSize: number; eventType: string }) => Promise<RiskEventListResponse>;
  onBlockIP: (ipAddress: string, reason: string) => Promise<void>;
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

function locationText(record: Partial<RiskEvent>) {
  return [record.ip_country, record.ip_region, record.ip_city].filter(Boolean).join(" / ") || "-";
}

function formatSignalLabel(t: (key: string) => string, name: string, weight: number) {
  const label = name ? t(`risk.signal.${name}`) : "-";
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

export function UserRiskEventsDrawer({ target, onClose, onFetchEvents, onBlockIP }: UserRiskEventsDrawerProps) {
  const { t, tDynamic } = useAdminI18n();
  const [items, setItems] = useState<RiskEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [eventType, setEventType] = useState("all");
  const [loading, setLoading] = useState(false);

  const load = useCallback(
    async (userID: string, nextPage: number, nextPageSize: number, nextEventType: string) => {
      setLoading(true);
      try {
        const res = await onFetchEvents({
          userID,
          page: nextPage,
          pageSize: nextPageSize,
          eventType: nextEventType
        });
        setItems(res.items || []);
        setTotal(res.total || 0);
      } finally {
        setLoading(false);
      }
    },
    [onFetchEvents],
  );

  useEffect(() => {
    if (!target) {
      return;
    }
    setPage(1);
    setEventType("all");
    void load(target.user_id, 1, pageSize, "all");
  }, [target, load, pageSize]);

  const columns = useMemo<ColumnsType<RiskEvent>>(
    () => [
      {
        title: t("admin.time"),
        dataIndex: "created_at",
        width: 195,
        render: (value: string) => (
          <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value)}</span>
        )
      },
      {
        title: t("admin.event"),
        dataIndex: "event_type",
        width: 140,
        render: (value: string) => (
          <Tag color={eventColors[value] || "blue"}>{value ? tDynamic(`risk.event.${value}`) : "-"}</Tag>
        )
      },
      {
        title: t("admin.scoreLevel"),
        width: 130,
        render: (_, record) => (
          <Space size={6}>
            <Typography.Text strong>{record.risk_score}</Typography.Text>
            <Tag color={levelColors[record.risk_level] || "default"}>{tDynamic(record.risk_level || "none")}</Tag>
          </Space>
        )
      },
      {
        title: t("admin.action"),
        dataIndex: "action_taken",
        width: 110,
        render: (value: string) => (
          <Tag color={actionColors[value] || "default"}>{value ? tDynamic(`risk.action.${value}`) : "-"}</Tag>
        )
      },
      {
        title: "IP / Location",
        width: 340,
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
        title: t("admin.signals"),
        dataIndex: "signals",
        width: 280,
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
        width: 160,
        render: (value: string) => value || "-"
      }
    ],
    [onBlockIP, t],
  );

  return (
    <Drawer
      title={
        target ? (
          <Space size={8} wrap>
            <span>{t("admin.accountRiskEvents")}</span>
            <Typography.Text strong>{target.email || target.display_name || "-"}</Typography.Text>
            <Typography.Text type="secondary" code copyable={{ text: target.user_id }}>
              {target.user_id}
            </Typography.Text>
          </Space>
        ) : t("admin.accountRiskEvents")
      }
      open={Boolean(target)}
      width={960}
      placement="right"
      onClose={onClose}
      extra={
        target ? (
          <Button
            size="small"
            loading={loading}
            onClick={() => void load(target.user_id, page, pageSize, eventType)}
          >
            {t("admin.refresh")}
          </Button>
        ) : null
      }
    >
      <Space wrap style={{ width: "100%", marginBottom: 16 }}>
        <Select
          style={{ width: 180 }}
          value={eventType}
          onChange={(value) => {
            setEventType(value);
            setPage(1);
            if (target) {
              void load(target.user_id, 1, pageSize, value);
            }
          }}
          options={[
            { value: "all", label: t("admin.allEvents") },
            { value: "login", label: t("risk.event.login") },
            { value: "login_failed", label: t("risk.event.login_failed") },
            { value: "login_blocked", label: t("risk.event.login_blocked") },
            { value: "security_operation", label: t("risk.event.security_operation") },
            { value: "refresh_token_reuse", label: t("risk.event.refresh_token_reuse") }
          ]}
        />
      </Space>

      <Table<RiskEvent>
        rowKey="id"
        size="small"
        loading={loading}
        dataSource={items}
        columns={columns}
        scroll={{ x: 1360 }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          pageSizeOptions: ["10", "20", "50"],
          onChange: (nextPage, nextPageSize) => {
            setPage(nextPage);
            setPageSize(nextPageSize);
            if (target) {
              void load(target.user_id, nextPage, nextPageSize, eventType);
            }
          }
        }}
      />
    </Drawer>
  );
}
