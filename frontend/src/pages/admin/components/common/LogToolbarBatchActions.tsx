import { Button, Grid, Space, Typography } from "antd";
import { useAdminI18n } from "../../i18n";

export type LogToolbarBatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  onDelete: () => void;
  totalCount?: number;
  deletingAll?: boolean;
  onDeleteAll?: () => void;
  refreshing?: boolean;
  onRefresh?: () => void;
  align?: "start" | "end";
  selectedLabelKey?: "admin.logsSelected" | "admin.recordsSelected";
  noMarginBottom?: boolean;
};

export function LogToolbarBatchActions({
  selectedCount,
  loading,
  onDelete,
  totalCount,
  deletingAll = false,
  onDeleteAll,
  refreshing = false,
  onRefresh,
  align = "end",
  selectedLabelKey = "admin.logsSelected",
  noMarginBottom = false,
}: LogToolbarBatchActionsProps) {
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
          marginBottom: noMarginBottom ? 0 : 12,
        }}
      >
        <Typography.Text
          type="secondary"
          style={{ fontSize: 13, whiteSpace: "nowrap" }}
        >
          {t(selectedLabelKey, { count: selectedCount })}
        </Typography.Text>
        <Space size={6} wrap>
          {onRefresh ? (
            <Button size="small" loading={refreshing} onClick={onRefresh}>
              {t("admin.refresh")}
            </Button>
          ) : null}
          <Button
            size="small"
            danger
            disabled={selectedCount === 0}
            loading={loading}
            onClick={onDelete}
          >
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
    <Space
      wrap
      style={{
        marginBottom: noMarginBottom ? 0 : 16,
        width: align === "start" ? "100%" : undefined,
        justifyContent: align === "start" ? "flex-start" : "flex-end",
      }}
    >
      <Typography.Text type="secondary">
        {t(selectedLabelKey, { count: selectedCount })}
      </Typography.Text>
      {onRefresh ? (
        <Button loading={refreshing} onClick={onRefresh}>
          {t("admin.refresh")}
        </Button>
      ) : null}
      <Button
        danger
        disabled={selectedCount === 0}
        loading={loading}
        onClick={onDelete}
      >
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
