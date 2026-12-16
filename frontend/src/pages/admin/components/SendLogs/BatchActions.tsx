import { Button, Grid, Space, Typography } from "antd";
import { useAdminI18n } from "../../i18n";

type BatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  refreshing: boolean;
  onRefresh: () => void;
  onDelete: () => void;
  totalCount?: number;
  deletingAll?: boolean;
  onDeleteAll?: () => void;
  align?: "start" | "end";
};

export function BatchActions({
  selectedCount,
  loading,
  refreshing,
  onRefresh,
  onDelete,
  totalCount,
  deletingAll = false,
  onDeleteAll,
  align = "end",
}: BatchActionsProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  if (isMobile) {
    return (
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          flexWrap: "wrap",
          gap: 8,
          width: "100%",
        }}
      >
        <Typography.Text type="secondary" style={{ fontSize: 13, whiteSpace: "nowrap" }}>
          {t("admin.recordsSelected", { count: selectedCount })}
        </Typography.Text>
        <Space size={6} wrap>
          <Button size="small" loading={refreshing} onClick={onRefresh}>
            {t("admin.refresh")}
          </Button>
          <Button size="small" danger disabled={selectedCount === 0} loading={loading} onClick={onDelete}>
            {t("admin.batchDelete")}
          </Button>
          {onDeleteAll ? (
            <Button
              size="small"
              danger
              type="primary"
              disabled={totalCount !== undefined && totalCount === 0}
              loading={deletingAll}
              onClick={onDeleteAll}
            >
              {t("admin.deleteAllLogs")}
            </Button>
          ) : null}
        </Space>
      </div>
    );
  }

  return (
    <Space wrap style={{ marginBottom: 16, width: "100%", justifyContent: align === "start" ? "flex-start" : "flex-end" }}>
      <Typography.Text type="secondary">
        {t("admin.recordsSelected", { count: selectedCount })}
      </Typography.Text>
      <Button loading={refreshing} onClick={onRefresh}>
        {t("admin.refresh")}
      </Button>
      <Button danger disabled={selectedCount === 0} loading={loading} onClick={onDelete}>
        {t("admin.batchDelete")}
      </Button>
      {onDeleteAll ? (
        <Button
          danger
          type="primary"
          disabled={totalCount !== undefined && totalCount === 0}
          loading={deletingAll}
          onClick={onDeleteAll}
        >
          {t("admin.deleteAllLogs")}
        </Button>
      ) : null}
    </Space>
  );
}
