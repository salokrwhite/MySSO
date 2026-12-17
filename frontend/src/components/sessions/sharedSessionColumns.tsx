import { Space, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useEffect } from "react";
import type { SessionViewItem } from "../../types/session";
import { formatDateTime } from "../../utils/dateTime";

export function useAutoRefreshWhenVisible(
  enabled: boolean,
  onTick: () => void,
  intervalMs = 10000,
) {
  useEffect(() => {
    if (!enabled) {
      return;
    }
    const timer = window.setInterval(() => {
      if (document.visibilityState === "visible") {
        onTick();
      }
    }, intervalMs);
    const onVisibilityChange = () => {
      if (document.visibilityState === "visible") {
        onTick();
      }
    };
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [enabled, intervalMs, onTick]);
}

export function renderSessionDeviceCell(
  row: SessionViewItem,
  currentSessionLabel?: string,
  maxWidth = 260,
) {
  return (
    <div>
      <Space size={6}>
        <Typography.Text strong>{row.ip_address || "-"}</Typography.Text>
        {row.is_current && currentSessionLabel ? (
          <Tag color="blue">{currentSessionLabel}</Tag>
        ) : null}
      </Space>
      <div>
        <Typography.Text
          type="secondary"
          style={{ fontSize: 12, maxWidth, display: "inline-block" }}
          ellipsis={{ tooltip: row.user_agent }}
        >
          {row.user_agent || row.client_type || "-"}
        </Typography.Text>
      </div>
    </div>
  );
}

export function buildSessionActivityColumns(labels: {
  deviceTitle: string;
  lastSeenTitle: string;
  authenticatedAtTitle?: string;
  expiresAtTitle?: string;
  currentSessionLabel?: string;
  locale?: string;
  maxUaWidth?: number;
}): ColumnsType<SessionViewItem> {
  const columns: ColumnsType<SessionViewItem> = [
    {
      title: labels.deviceTitle,
      key: "device",
      render: (_, row) =>
        renderSessionDeviceCell(
          row,
          labels.currentSessionLabel,
          labels.maxUaWidth ?? 260,
        ),
    },
    {
      title: labels.lastSeenTitle,
      dataIndex: "last_seen_at",
      width: 175,
      render: (value?: string, row?: SessionViewItem) =>
        formatDateTime(value || row?.authenticated_at, labels.locale),
    },
  ];

  if (labels.authenticatedAtTitle) {
    columns.push({
      title: labels.authenticatedAtTitle,
      dataIndex: "authenticated_at",
      width: 175,
      render: (value?: string) => formatDateTime(value, labels.locale),
    });
  }

  if (labels.expiresAtTitle) {
    columns.push({
      title: labels.expiresAtTitle,
      dataIndex: "expires_at",
      width: 175,
      render: (value?: string) => formatDateTime(value, labels.locale),
    });
  }

  return columns;
}
