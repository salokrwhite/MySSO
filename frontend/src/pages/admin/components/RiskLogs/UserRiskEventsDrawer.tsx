import { Button, Card, Drawer, Empty, Grid, List, Modal, Select, Space, Table, Tag, Tooltip, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { RiskAccountSummary, RiskEvent, RiskEventListResponse } from "../../types";
import { useAdminI18n } from "../../i18n";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";
import {
  actionColors,
  actionText,
  clientTypeText,
  eventColors,
  eventText,
  failureReasonText,
  formatSignalLabel,
  levelColors,
  locationText,
  signalTagColor,
} from "./riskFormat";

type UserRiskEventsDrawerProps = {
  target: RiskAccountSummary | null;
  onClose: () => void;
  onFetchEvents: (query: { userID: string; page: number; pageSize: number; eventType: string }) => Promise<RiskEventListResponse>;
  onBlockIP: (ipAddress: string, reason: string) => Promise<void>;
};

export function UserRiskEventsDrawer({ target, onClose, onFetchEvents, onBlockIP }: UserRiskEventsDrawerProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [items, setItems] = useState<RiskEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [eventType, setEventType] = useState("all");
  const [loading, setLoading] = useState(false);
  const onFetchEventsRef = useRef(onFetchEvents);
  const pageSizeRef = useRef(pageSize);
  const reqSeqRef = useRef(0);

  useEffect(() => {
    onFetchEventsRef.current = onFetchEvents;
  }, [onFetchEvents]);

  useEffect(() => {
    pageSizeRef.current = pageSize;
  }, [pageSize]);

  const load = useCallback(
    async (userID: string, nextPage: number, nextPageSize: number, nextEventType: string) => {
      const seq = ++reqSeqRef.current;
      setLoading(true);
      try {
        const res = await onFetchEventsRef.current({
          userID,
          page: nextPage,
          pageSize: nextPageSize,
          eventType: nextEventType,
        });
        if (seq !== reqSeqRef.current) {
          return;
        }
        setItems(res.items || []);
        setTotal(res.total || 0);
      } finally {
        if (seq === reqSeqRef.current) {
          setLoading(false);
        }
      }
    },
    [],
  );

  const targetUserId = target?.user_id ?? "";

  useEffect(() => {
    if (!targetUserId) {
      return;
    }
    setPage(1);
    setEventType("all");
    void load(targetUserId, 1, pageSizeRef.current, "all");
  }, [targetUserId, load]);

  const confirmBlockIP = useCallback(
    (record: RiskEvent) => {
      const loc = locationText(record);
      Modal.confirm({
        title: t("admin.addThisIpToThe"),
        content: `${record.ip_address} (${loc})`,
        okText: t("admin.confirmBlock"),
        cancelText: t("admin.cancel"),
        okButtonProps: { danger: true },
        onOk: () => onBlockIP(record.ip_address, `risk_log:${record.event_type || "manual"}`),
      });
    },
    [onBlockIP, t],
  );

  const columns = useMemo<ColumnsType<RiskEvent>>(
    () => [
      {
        title: t("admin.time"),
        dataIndex: "created_at",
        width: 195,
        render: (value: string) => (
          <span style={{ whiteSpace: "nowrap" }}>{formatAdminDateTime(value, locale)}</span>
        ),
      },
      {
        title: t("admin.event"),
        dataIndex: "event_type",
        width: 140,
        render: (value: string) => (
          <Tag color={eventColors[value] || "blue"}>{eventText(tDynamic, value)}</Tag>
        ),
      },
      {
        title: t("admin.scoreLevel"),
        width: 130,
        render: (_, record) => (
          <Space size={6}>
            <Typography.Text strong>{record.risk_score}</Typography.Text>
            <Tag color={levelColors[record.risk_level] || "default"}>{tDynamic(record.risk_level || "none")}</Tag>
          </Space>
        ),
      },
      {
        title: t("admin.action"),
        dataIndex: "action_taken",
        width: 110,
        render: (value: string) => (
          <Tag color={actionColors[value] || "default"}>{actionText(tDynamic, value)}</Tag>
        ),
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
                  onClick={() => confirmBlockIP(record)}
                >
                  {t("admin.blockIp")}
                </Button>
              ) : null}
            </div>
          );
        },
      },
      {
        title: t("admin.deviceClient"),
        width: 280,
        render: (_, record) => {
          const deviceId = record.device_fingerprint || record.device_key_id;
          return (
            <Space direction="vertical" size={2} style={{ width: "100%" }}>
              <Typography.Text>{clientTypeText(tDynamic, record.client_type)}</Typography.Text>
              {deviceId ? (
                <Typography.Text type="secondary" code copyable={{ text: deviceId }} style={{ wordBreak: "break-all" }}>
                  {deviceId}
                </Typography.Text>
              ) : (
                <Typography.Text type="secondary">-</Typography.Text>
              )}
            </Space>
          );
        },
      },
      {
        title: t("admin.signals"),
        dataIndex: "signals",
        width: 280,
        render: (signals?: RiskEvent["signals"]) =>
          signals?.length ? (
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
                ) : (
                  tag
                );
              })}
            </Space>
          ) : (
            "-"
          ),
      },
      {
        title: t("admin.failureReason"),
        dataIndex: "failure_reason",
        width: 180,
        render: (value: string) => failureReasonText(tDynamic, value),
      },
    ],
    [confirmBlockIP, locale, t, tDynamic],
  );

  return (
    <Drawer
      title={
        target ? (
          <Space size={8} wrap>
            <span>{t("admin.accountRiskEvents")}</span>
            <Typography.Text strong style={{ wordBreak: "break-all" }}>
              {target.email || target.display_name || "-"}
            </Typography.Text>
            <Typography.Text type="secondary" code copyable={{ text: target.user_id }} style={{ wordBreak: "break-all" }}>
              {target.user_id}
            </Typography.Text>
          </Space>
        ) : (
          t("admin.accountRiskEvents")
        )
      }
      open={Boolean(target)}
      width={isMobile ? "100%" : 960}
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
          style={{ width: isMobile ? "100%" : 180 }}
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
            { value: "login", label: eventText(tDynamic, "login") },
            { value: "login_failed", label: eventText(tDynamic, "login_failed") },
            { value: "login_blocked", label: eventText(tDynamic, "login_blocked") },
            { value: "security_operation", label: eventText(tDynamic, "security_operation") },
            { value: "refresh_token_reuse", label: eventText(tDynamic, "refresh_token_reuse") },
          ]}
        />
      </Space>

      {isMobile ? (
        <List
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            simple: true,
            onChange: (nextPage, nextPageSize) => {
              setPage(nextPage);
              setPageSize(nextPageSize);
              if (target) {
                void load(target.user_id, nextPage, nextPageSize, eventType);
              }
            },
          }}
          renderItem={(record) => {
            const loc = locationText(record);
            const deviceId = record.device_fingerprint || record.device_key_id;
            return (
              <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                <Card size="small" style={{ width: "100%" }}>
                  <Space direction="vertical" size={8} style={{ width: "100%" }}>
                    <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
                      <Space wrap size={4}>
                        <Tag color={eventColors[record.event_type] || "blue"}>{eventText(tDynamic, record.event_type)}</Tag>
                        <Tag color={actionColors[record.action_taken] || "default"}>{actionText(tDynamic, record.action_taken)}</Tag>
                      </Space>
                      <Space size={4}>
                        <Typography.Text strong>{record.risk_score}</Typography.Text>
                        <Tag color={levelColors[record.risk_level] || "default"}>{tDynamic(record.risk_level || "none")}</Tag>
                      </Space>
                    </div>

                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {t("admin.time")}: {formatAdminDateTime(record.created_at, locale)}
                    </Typography.Text>

                    <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8, flexWrap: "wrap" }}>
                      <Space direction="vertical" size={0}>
                        <Typography.Text style={{ fontSize: 13, wordBreak: "break-all" }}>
                          {record.ip_address || "-"}
                        </Typography.Text>
                        {loc !== "-" ? (
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            {loc}
                          </Typography.Text>
                        ) : null}
                      </Space>
                      {record.ip_address ? (
                        <Button size="small" danger onClick={() => confirmBlockIP(record)}>
                          {t("admin.blockIp")}
                        </Button>
                      ) : null}
                    </div>

                    <div>
                      <Typography.Text type="secondary" style={{ fontSize: 12, display: "block" }}>
                        {t("admin.deviceClient")}: {clientTypeText(tDynamic, record.client_type)}
                      </Typography.Text>
                      {deviceId ? (
                        <Typography.Text
                          type="secondary"
                          code
                          copyable={{ text: deviceId }}
                          style={{ fontSize: 12, wordBreak: "break-all" }}
                        >
                          {deviceId}
                        </Typography.Text>
                      ) : null}
                    </div>

                    {record.signals?.length ? (
                      <Space wrap size={[4, 4]}>
                        {record.signals.slice(0, 8).map((signal, index) => (
                          <Tag
                            key={`${signal.category}:${signal.name}:${signal.weight}:${index}`}
                            color={signalTagColor(signal.weight)}
                            style={{ marginInlineEnd: 0 }}
                          >
                            {formatSignalLabel(tDynamic, signal.name, signal.weight)}
                          </Tag>
                        ))}
                      </Space>
                    ) : null}

                    {record.failure_reason ? (
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {t("admin.failureReason")}: {failureReasonText(tDynamic, record.failure_reason)}
                      </Typography.Text>
                    ) : null}
                  </Space>
                </Card>
              </List.Item>
            );
          }}
        />
      ) : (
        <Table<RiskEvent>
          rowKey="id"
          size="small"
          loading={loading}
          dataSource={items}
          columns={columns}
          scroll={{ x: 1620 }}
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
            },
          }}
        />
      )}
    </Drawer>
  );
}
