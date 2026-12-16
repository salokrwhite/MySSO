import { Tag } from "antd";
import type { AppItem } from "../../types";
import { ReviewActions } from "./ReviewActions";
import { useAdminI18n } from "../../i18n";
import { SharedAppTable } from "../../../../components/apps/SharedAppTable";

type AppTableProps = {
  apps: AppItem[];
  total: number;
  currentPage: number;
  pageSize: number;
  selectedAppIds: string[];
  setSelectedAppIds: (value: string[]) => void;
  loading: boolean;
  onPageChange: (page: number, pageSize: number) => void;
  onReview: (id: string, approved: boolean) => void;
  onDelete: (app: AppItem) => void;
  onDetail: (app: AppItem) => void;
  onEdit: (app: AppItem) => void;
  onAccessControl: (app: AppItem) => void;
  onPermissionCenter: (app: AppItem) => void;
  onHistory: (app: AppItem) => void;
  onResetSecret: (app: AppItem) => void;
  onSetDisabled: (app: AppItem, disabled: boolean) => void;
};

function getStatusText(status: string, t: (key: string) => string) {
  switch (status) {
    case "approved":
      return t("admin.approved");
    case "rejected":
      return t("admin.rejected");
    case "pending_review":
      return t("admin.pendingReview");
    case "disabled":
      return t("admin.disabled5");
    default:
      return status;
  }
}

function getStatusColor(status: string) {
  switch (status) {
    case "approved":
      return "green";
    case "rejected":
      return "red";
    case "disabled":
      return "default";
    default:
      return "gold";
  }
}

export function AppTable({
  apps,
  total,
  currentPage,
  pageSize,
  selectedAppIds,
  setSelectedAppIds,
  loading,
  onPageChange,
  onReview,
  onDelete,
  onDetail,
  onEdit,
  onAccessControl,
  onPermissionCenter,
  onHistory,
  onResetSecret,
  onSetDisabled,
}: AppTableProps) {
  const { t, tDynamic, locale } = useAdminI18n();

  return (
    <SharedAppTable<AppItem>
      apps={apps}
      loading={loading}
      showOrgTag
      scrollX={1120}
      actionsWidth={locale === "en-US" ? 330 : 290}
      labels={{
        nameColumn: t("admin.appNameColumn"),
        statusColumn: t("admin.status"),
        accessScopeColumn: t("admin.accessScope"),
        actionsColumn: t("admin.actions"),
        orgTagFallback: t("admin.orgAppTag"),
        accessScopeAllUsersShort: t("admin.accessScopeAllUsersShort"),
        accessScopeOrgMembersShort: t("admin.accessScopeOrgMembersShort"),
        accessScopeRestrictedGroupsShort: t("admin.accessScopeRestrictedGroupsShort"),
      }}
      pagination={{
        current: currentPage,
        pageSize,
        total,
        showSizeChanger: true,
        pageSizeOptions: [10, 20, 50, 100],
        onChange: onPageChange,
        showTotal: (count) => t("admin.totalItems", { count: String(count) }),
      }}
      rowSelection={{
        selectedRowKeys: selectedAppIds,
        onChange: (selectedRowKeys) => setSelectedAppIds(selectedRowKeys as string[]),
      }}
      renderStatusTag={(value) => (
        <Tag color={getStatusColor(value)}>{getStatusText(value, tDynamic)}</Tag>
      )}
      renderActions={(record) => (
        <ReviewActions
          adminOwned={Boolean(record.admin_owned)}
          adminCreated={Boolean(record.admin_created)}
          hasSecret={Boolean(record.has_client_secret)}
          disabled={record.status === "disabled"}
          onDetail={() => onDetail(record)}
          onEdit={() => onEdit(record)}
          onAccessControl={() => onAccessControl(record)}
          onPermissionCenter={() => onPermissionCenter(record)}
          onHistory={() => onHistory(record)}
          onResetSecret={() => onResetSecret(record)}
          onSetDisabled={(disabled) => onSetDisabled(record, disabled)}
          onApprove={() => onReview(record.id, true)}
          onReject={() => onReview(record.id, false)}
          onDelete={() => onDelete(record)}
        />
      )}
    />
  );
}
