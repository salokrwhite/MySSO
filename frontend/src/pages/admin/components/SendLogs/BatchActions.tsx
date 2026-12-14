import { Button, Space, Typography } from "antd";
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
