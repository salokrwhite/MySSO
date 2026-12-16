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
          {t("admin.appsSelected", { count: selectedCount })}
        </Typography.Text>
        <Space size={6} wrap>
          <Button size="small" type="primary" onClick={onCreate}>
            {t("admin.createApplication")}
          </Button>
          <Button size="small" loading={refreshing} onClick={onRefresh}>
            {t("admin.refresh")}
          </Button>
          <Button size="small" danger disabled={selectedCount === 0} loading={loading} onClick={onDelete}>
            {t("admin.batchDelete")}
          </Button>
        </Space>
      </div>
    );
  }
  return (
    <Space wrap>
      <Typography.Text type="secondary">{t("admin.appsSelected", { count: selectedCount })}</Typography.Text>
      <Button type="primary" onClick={onCreate}>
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
