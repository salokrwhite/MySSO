import { Button, Grid, Input, Select, Space, Typography } from "antd";
import { useAdminI18n } from "../../i18n";

type BatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  refreshing: boolean;
  statusFilter: string;
  onStatusFilterChange: (value: string) => void;
  accountTypeFilter: string;
  onAccountTypeFilterChange: (value: string) => void;
  emailKeyword: string;
  onEmailKeywordChange: (value: string) => void;
  userIDKeyword: string;
  onUserIDKeywordChange: (value: string) => void;
  onRefresh: () => void;
  onFreeze: () => void;
  onUnfreeze: () => void;
  onDelete: () => void;
};

export function BatchActions({
  selectedCount,
  loading,
  refreshing,
  statusFilter,
  onStatusFilterChange,
  accountTypeFilter,
  onAccountTypeFilterChange,
  emailKeyword,
  onEmailKeywordChange,
  userIDKeyword,
  onUserIDKeywordChange,
  onRefresh,
  onFreeze,
  onUnfreeze,
  onDelete
}: BatchActionsProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.md;

  return (
    <div
      style={{
        marginBottom: 16,
        width: "100%",
        display: "flex",
        justifyContent: "space-between",
        alignItems: isMobile ? "stretch" : "center",
        flexDirection: isMobile ? "column" : "row",
        gap: 12,
        flexWrap: "wrap"
      }}
    >
      <Space
        wrap={isMobile}
        size={8}
        direction={isMobile ? "vertical" : "horizontal"}
        style={{ width: isMobile ? "100%" : undefined }}
      >
        <Select
          value={statusFilter}
          style={{ width: isMobile ? "100%" : 128 }}
          onChange={onStatusFilterChange}
          options={[
            { label: t("admin.allStatuses"), value: "all" },
            { label: t("admin.active"), value: "active" },
            { label: t("admin.frozen"), value: "frozen" },
            { label: t("admin.pending"), value: "pending" },
            { label: t("admin.deleting"), value: "deleting" }
          ]}
        />
        <Select
          value={accountTypeFilter}
          style={{ width: isMobile ? "100%" : 140 }}
          onChange={onAccountTypeFilterChange}
          options={[
            { label: t("admin.allAccountTypes"), value: "all" },
            { label: t("admin.managedAccountType"), value: "managed" },
            { label: t("admin.personalAccountType"), value: "personal" }
          ]}
        />
        <Input.Search
          allowClear
          value={emailKeyword}
          placeholder={t("admin.searchUserEmail")}
          style={{ width: isMobile ? "100%" : 185 }}
          onChange={(event) => onEmailKeywordChange(event.target.value)}
        />
        <Input.Search
          allowClear
          value={userIDKeyword}
          placeholder={t("admin.enterExactUserId")}
          style={{ width: isMobile ? "100%" : 195 }}
          onChange={(event) => onUserIDKeywordChange(event.target.value)}
        />
      </Space>

      <Space
        wrap={isMobile}
        size={8}
        style={{ width: isMobile ? "100%" : undefined, justifyContent: isMobile ? "flex-start" : "flex-end" }}
      >
        <Typography.Text type="secondary" style={{ whiteSpace: "nowrap" }}>
          {t("admin.usersSelected", { count: selectedCount })}
        </Typography.Text>
        <Button loading={refreshing} onClick={onRefresh}>
          {t("admin.refresh")}
        </Button>
        <Button disabled={selectedCount === 0} loading={loading} onClick={onFreeze}>
          {t("admin.batchFreeze")}
        </Button>
        <Button disabled={selectedCount === 0} loading={loading} onClick={onUnfreeze}>
          {t("admin.batchUnfreeze")}
        </Button>
        <Button danger disabled={selectedCount === 0} loading={loading} onClick={onDelete}>
          {t("admin.batchDelete")}
        </Button>
      </Space>
    </div>
  );
}
