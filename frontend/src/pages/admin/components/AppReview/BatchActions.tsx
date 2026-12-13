import { Button, Space, Typography } from "antd";
import { useAdminI18n } from "../../i18n";

type BatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  refreshing: boolean;
  isMobile?: boolean;
  onCreate: () => void;
  onRefresh: () => void;
  onDelete: () => void;
};

export function BatchActions({ selectedCount, loading, refreshing, isMobile = false, onCreate, onRefresh, onDelete }: BatchActionsProps) {
  const { t } = useAdminI18n();
  return (
    <Space wrap style={{ width: isMobile ? "100%" : undefined, justifyContent: isMobile ? "stretch" : undefined }}>
      <Typography.Text type="secondary">{t("admin.appsSelected", { count: selectedCount })}</Typography.Text>
      <Button type="primary" onClick={onCreate} block={isMobile}>
        {t("admin.createApplication")}
      </Button>
      <Button loading={refreshing} onClick={onRefresh}>
        {t("admin.refresh")}
      </Button>
      <Button danger disabled={selectedCount === 0} loading={loading} onClick={onDelete}>
        {t("admin.batchDelete")}
      </Button>
    </Space>
  );
}
