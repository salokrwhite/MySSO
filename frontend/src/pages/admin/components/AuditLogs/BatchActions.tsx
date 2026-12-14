import { Button, Space, Typography } from "antd";
import { useAdminI18n } from "../../i18n";

type BatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  onDelete: () => void;
  totalCount?: number;
  deletingAll?: boolean;
  onDeleteAll?: () => void;
};

export function BatchActions({
  selectedCount,
  loading,
  onDelete,
  totalCount,
  deletingAll = false,
  onDeleteAll,
}: BatchActionsProps) {
  const { t } = useAdminI18n();
  return (
    <div style={{ display: "flex", justifyContent: "flex-end", marginBottom: 16 }}>
      <Space wrap style={{ justifyContent: "flex-end" }}>
        <Typography.Text type="secondary">{t("admin.logsSelected", { count: selectedCount })}</Typography.Text>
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
    </div>
  );
}
