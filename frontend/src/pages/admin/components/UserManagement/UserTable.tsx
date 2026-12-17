import { Button, Grid, Space, Table, Typography } from "antd";
import type { TablePaginationConfig } from "antd";
import { useMemo } from "react";
import { getCountries } from "../../../../utils/countries";
import { formatDateTime } from "../../../../utils/dateTime";
import { useAdminI18n, type AdminTranslationKey } from "../../i18n";
import type { User } from "../../types";
import { getRoleLabel } from "../../utils/roleLabel";
import { UserStatusTag } from "./UserStatusTag";

export function formatAdminUserGender(
  value: string | undefined,
  t: (key: AdminTranslationKey) => string,
) {
  switch ((value || "").trim().toLowerCase()) {
    case "male":
      return t("admin.male");
    case "female":
      return t("admin.female");
    case "other":
      return t("admin.other");
    default:
      return value || "-";
  }
}

type UserTableProps = {
  users: User[];
  pagination?: false | TablePaginationConfig;
  selectedUserIds: string[];
  setSelectedUserIds: (value: string[]) => void;
  onToggleFreeze: (id: string, frozen: boolean) => void;
  onOpenDetail: (user: User) => void;
  onOpenAuthorizedApps: (user: User) => void;
  onOpenEdit: (user: User) => void;
  onOpenSecurityPolicy: (user: User) => void;
  onOpenAnnouncement: (user: User) => void;
  onOpenOperationLogs: (user: User) => void;
};

export function UserTable({
  users,
  pagination,
  selectedUserIds,
  setSelectedUserIds,
  onToggleFreeze,
  onOpenDetail,
  onOpenAuthorizedApps,
  onOpenEdit,
  onOpenSecurityPolicy,
  onOpenAnnouncement,
  onOpenOperationLogs,
}: UserTableProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const countryLabelByCode = useMemo(
    () => new Map(getCountries(locale).map((item) => [item.value, item.label])),
    [locale],
  );

  return (
    <Table
      rowKey="id"
      dataSource={users}
      pagination={pagination ?? false}
      scroll={{ x: "max-content" }}
      rowSelection={{
        selectedRowKeys: selectedUserIds,
        onChange: (selectedRowKeys) =>
          setSelectedUserIds(selectedRowKeys as string[]),
        fixed: !isMobile,
        getCheckboxProps: (record: User) => ({
          disabled: record.role === "admin",
        }),
      }}
      columns={[
        {
          title: t("admin.userId"),
          dataIndex: "id",
          width: 260,
          render: (value: string) => (
            <Space size={6}>
              <Typography.Text ellipsis style={{ maxWidth: 170 }}>
                {value}
              </Typography.Text>
              <Typography.Text
                copyable={{ text: value }}
                style={{ marginInlineStart: 0 }}
              />
            </Space>
          ),
        },
        {
          title: t("admin.email2"),
          dataIndex: "email",
          width: 220,
          ellipsis: true,
        },
        {
          title: t("admin.displayName"),
          dataIndex: "display_name",
          width: 150,
          render: (value?: string) => value || "-",
        },
        {
          title: t("admin.gender"),
          dataIndex: "gender",
          width: 100,
          render: (value?: string) => formatAdminUserGender(value, t),
        },
        {
          title: t("admin.countryRegion"),
          dataIndex: "country",
          width: 120,
          render: (value?: string) =>
            value ? countryLabelByCode.get(value) || value : "-",
        },
        {
          title: t("admin.locale"),
          dataIndex: "preferred_locale",
          width: 120,
          render: (value?: string) => value || "-",
        },
        {
          title: t("admin.lastLoginIp"),
          dataIndex: "last_device_ip",
          width: 160,
          render: (value?: string) => value || "-",
        },
        {
          title: t("admin.createdAt2"),
          dataIndex: "created_at",
          width: 190,
          render: (value?: string) => formatDateTime(value, locale),
        },
        {
          title: t("admin.role"),
          dataIndex: "role",
          width: 110,
          render: (value: string) => getRoleLabel(value, tDynamic),
        },
        {
          title: t("admin.status"),
          dataIndex: "status",
          width: 140,
          render: (value: string, record: User) => (
            <UserStatusTag
              status={value}
              deletionScheduledAt={record.deletion_scheduled_at}
            />
          ),
        },
        {
          title: t("MFA"),
          dataIndex: "mfa_enabled",
          width: 100,
          render: (value: boolean) =>
            value ? t("admin.enabled") : t("admin.disabled2"),
        },
        {
          title: t("admin.passkeys"),
          dataIndex: "passkey_count",
          width: 130,
          render: (value: number | undefined, record: User) => {
            const count = value || 0;
            return record.passkey_enabled
              ? t("admin.configured", { count })
              : t("admin.notConfigured");
          },
        },
        {
          title: t("admin.authorizedApps"),
          dataIndex: "authorized_app_count",
          width: 140,
          render: (value: number | undefined, record: User) => (
            <Space size={8}>
              <span>{value || 0}</span>
              <Button
                size="small"
                type="link"
                onClick={() => onOpenAuthorizedApps(record)}
              >
                {t("admin.details")}
              </Button>
            </Space>
          ),
        },
        {
          title: t("admin.actions"),
          key: "actions",
          fixed: isMobile ? undefined : "right",
          render: (_, record: User) => (
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "repeat(3, max-content)",
                gap: 8,
                justifyContent: "start",
                alignItems: "start",
              }}
            >
              <Button onClick={() => onOpenDetail(record)}>
                {t("admin.details")}
              </Button>
              <Button onClick={() => onOpenEdit(record)}>
                {t("admin.edit")}
              </Button>
              <Button onClick={() => onOpenSecurityPolicy(record)}>
                {t("admin.securityPolicy")}
              </Button>
              <Button
                disabled={
                  record.role === "admin" ||
                  Boolean(record.deletion_scheduled_at)
                }
                onClick={() =>
                  onToggleFreeze(record.id, record.status === "active")
                }
              >
                {record.status === "active"
                  ? t("admin.frozen")
                  : record.status === "frozen"
                    ? t("admin.unfreeze")
                    : t("admin.activate")}
              </Button>
              <Button onClick={() => onOpenAnnouncement(record)}>
                {t("admin.announce")}
              </Button>
              <Button onClick={() => onOpenOperationLogs(record)}>
                {t("admin.operationLogs")}
              </Button>
            </div>
          ),
        },
      ]}
    />
  );
}
