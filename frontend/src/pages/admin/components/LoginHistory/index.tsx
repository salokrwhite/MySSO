import { Select, Space, Tag, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { useAdminI18n } from "../../i18n";
import {
  batchDeleteLoginHistory,
  deleteAllLoginHistory,
  fetchAdminLoginHistory,
} from "../../services/adminApi";
import type { AdminLoginHistoryItem } from "../../types";
import { formatDateTime as formatAdminDateTime } from "../../../../utils/dateTime";
import { SelfManagedLogPanel } from "../common/SelfManagedLogPanel";

type Props = {
  messageApi: MessageInstance;
  setError: (value?: string) => void;
};

const riskLevelColor: Record<string, string> = {
  low: "green",
  medium: "gold",
  high: "orange",
  critical: "red",
};

const LOGIN_HISTORY_BULK_I18N_KEYS = {
  confirmBatchTitle: "admin.deleteTheSelectedLoginHistory",
  confirmBatchContent: "admin.thisCannotBeUndoneOnly",
  batchSuccess: "admin.deletedSelectedLoginHistory",
  batchError: "admin.failedToDeleteLoginHistory",
} as const;

export function LoginHistoryPanel({
  messageApi,
  setError,
}: Props) {
  const { t, locale } = useAdminI18n();
  const [resultFilter, setResultFilter] = useState<string>("");

  const fetchPage = useCallback(
    (query: { page: number; pageSize: number; keyword: string }) =>
      fetchAdminLoginHistory({
        ...query,
        result: resultFilter,
      }),
    [resultFilter],
  );

  return (
    <SelfManagedLogPanel<AdminLoginHistoryItem>
      messageApi={messageApi}
      setError={setError}
      searchPlaceholder={t("admin.searchLoginHistoryPlaceholder")}
      searchWidth={280}
      filterKey={resultFilter}
      renderExtraFilters={({ isMobile, resetToFirstPage }) => (
        <Select
          style={{
            width: isMobile ? undefined : 140,
            flex: isMobile ? 1 : undefined,
          }}
          value={resultFilter}
          onChange={(v) => {
            setResultFilter(v);
            resetToFirstPage();
          }}
          options={[
            { value: "", label: t("admin.all") },
            { value: "success", label: t("admin.loginSuccess") },
            { value: "failed", label: t("admin.loginFailed") },
          ]}
        />
      )}
      fetchPage={fetchPage}
      batchDeleteRequest={batchDeleteLoginHistory}
      deleteAllRequest={deleteAllLoginHistory}
      bulkDeleteI18nKeys={LOGIN_HISTORY_BULK_I18N_KEYS}
      scrollX={1050}
      renderMobileCardContent={(record, { checkbox }) => {
        const loc = [record.ip_country, record.ip_region, record.ip_city]
          .filter(Boolean)
          .join(" / ");
        return (
          <Space direction="vertical" size={8} style={{ width: "100%" }}>
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "flex-start",
                gap: 8,
              }}
            >
              <Space size={8} align="start" style={{ minWidth: 0, flex: 1 }}>
                {checkbox}
                <div style={{ minWidth: 0, flex: 1 }}>
                  <Typography.Text strong style={{ wordBreak: "break-all" }}>
                    {record.user_email || "-"}
                  </Typography.Text>
                  <div>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {formatAdminDateTime(record.created_at, locale)}
                    </Typography.Text>
                  </div>
                </div>
              </Space>
              <Tag
                color={record.success ? "green" : "red"}
                style={{ marginInlineEnd: 0, flexShrink: 0 }}
              >
                {record.success
                  ? t("admin.loginSuccess")
                  : t("admin.loginFailed")}
              </Tag>
            </div>
            <Space size={6} wrap>
              <Tag
                color={riskLevelColor[record.risk_level] || "default"}
                style={{ marginInlineEnd: 0 }}
              >
                {record.risk_level || "low"} · {record.risk_score}
              </Tag>
              {record.client_type ? (
                <Tag style={{ marginInlineEnd: 0 }}>{record.client_type}</Tag>
              ) : null}
            </Space>
            <div style={{ fontSize: 12 }}>
              <Typography.Text type="secondary">IP: </Typography.Text>
              <Typography.Text style={{ wordBreak: "break-all" }}>
                {record.ip_address || "-"}
              </Typography.Text>
              {loc ? (
                <Typography.Text type="secondary"> ({loc})</Typography.Text>
              ) : null}
            </div>
            {record.device_fingerprint ? (
              <div style={{ fontSize: 12 }}>
                <Typography.Text type="secondary">
                  {t("admin.deviceLabel")}:{" "}
                </Typography.Text>
                <Typography.Text
                  type="secondary"
                  style={{ wordBreak: "break-all" }}
                >
                  {record.device_fingerprint}
                </Typography.Text>
              </div>
            ) : null}
          </Space>
        );
      }}
      columns={[
        {
          title: t("admin.time"),
          dataIndex: "created_at",
          width: 180,
          render: (v: string) => formatAdminDateTime(v, locale),
        },
        {
          title: t("admin.userEmail"),
          dataIndex: "user_email",
          width: 220,
          render: (v: string, r) => (
            <div>
              <div>{v || "-"}</div>
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {r.user_id}
              </Typography.Text>
            </div>
          ),
        },
        {
          title: t("admin.loginResult"),
          dataIndex: "success",
          width: 90,
          render: (ok: boolean) => (
            <Tag color={ok ? "green" : "red"}>
              {ok ? t("admin.loginSuccess") : t("admin.loginFailed")}
            </Tag>
          ),
        },
        {
          title: "IP",
          dataIndex: "ip_address",
          width: 150,
          render: (ip: string, r) => {
            const loc = [r.ip_country, r.ip_region, r.ip_city]
              .filter(Boolean)
              .join(" / ");
            return (
              <div>
                <div>{ip || "-"}</div>
                {loc ? (
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {loc}
                  </Typography.Text>
                ) : null}
              </div>
            );
          },
        },
        {
          title: t("admin.clientType"),
          dataIndex: "client_type",
          width: 110,
          render: (v: string) => v || "-",
        },
        {
          title: t("admin.riskScore"),
          dataIndex: "risk_score",
          width: 130,
          render: (score: number, r) => (
            <Space size={4}>
              <Tag color={riskLevelColor[r.risk_level] || "default"}>
                {r.risk_level || "low"}
              </Tag>
              <span>{score}</span>
            </Space>
          ),
        },
        {
          title: t("admin.deviceFingerprint"),
          dataIndex: "device_fingerprint",
          width: 180,
          ellipsis: true,
          render: (v: string) => v || "-",
        },
      ]}
    />
  );
}
