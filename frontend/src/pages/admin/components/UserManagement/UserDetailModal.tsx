import { Descriptions, Drawer, Tag, Typography } from "antd";
import { getCountries } from "../../../../utils/countries";
import { useAdminI18n } from "../../i18n";
import type { User } from "../../types";
import { getRoleLabel } from "../../utils/roleLabel";
import { UserStatusTag } from "./UserStatusTag";

function formatCountry(value?: string, locale?: string) {
  if (!value) {
    return "-";
  }
  const countryLabelByCode = new Map(
    getCountries(locale).map((item) => [item.value, item.label]),
  );
  return countryLabelByCode.get(value) || value;
}

type UserDetailModalProps = {
  open: boolean;
  user?: User;
  isMobile?: boolean;
  onCancel: () => void;
};

function formatDateTime(value: string | undefined, locale: "zh-CN" | "en-US") {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return new Intl.DateTimeFormat(locale, {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  }).format(date);
}

export function UserDetailModal({
  open,
  user,
  isMobile,
  onCancel,
}: UserDetailModalProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const isManagedAccount = Boolean(
    user && (user.is_managed_account || user.account_type === "managed"),
  );
  const managedOrgDisplay = user
    ? user.managed_org_name
      ? user.managed_org_slug
        ? `${user.managed_org_name} (${user.managed_org_slug})`
        : user.managed_org_name
      : user.home_org_id || "-"
    : "-";
  const managedOrgOwnerDisplay = user
    ? user.managed_org_owner_name && user.managed_org_owner_email
      ? `${user.managed_org_owner_name} (${user.managed_org_owner_email})`
      : user.managed_org_owner_email ||
        user.managed_org_owner_name ||
        user.managed_org_owner_id ||
        "-"
    : "-";

  return (
    <Drawer
      title={t("admin.userDetails")}
      open={open}
      width={isMobile ? "100vw" : 720}
      placement="right"
      onClose={onCancel}
      destroyOnHidden
    >
      {user ? (
        <>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
            {t("admin.reviewTheCurrentAccountStatus")}
          </Typography.Paragraph>
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label={t("admin.userId")}>{user.id}</Descriptions.Item>
            <Descriptions.Item label={t("admin.email2")}>{user.email}</Descriptions.Item>
            <Descriptions.Item label={t("admin.displayName")}>
              {user.display_name || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.phone")}>
              {user.phone || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.countryRegion")}>
              {formatCountry(user.country, locale)}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.locale")}>
              {user.preferred_locale || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.gender")}>
              {user.gender === "male"
                ? t("admin.male")
                : user.gender === "female"
                  ? t("admin.female")
                  : user.gender === "other"
                    ? t("admin.other")
                    : user.gender || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.role")}>
              {getRoleLabel(user.role, tDynamic)}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.managedAccountFlag")}>
              <Tag color={isManagedAccount ? "blue" : "default"}>
                {isManagedAccount
                  ? t("admin.managedAccountYes")
                  : t("admin.managedAccountNo")}
              </Tag>
            </Descriptions.Item>
            {isManagedAccount ? (
              <>
                <Descriptions.Item label={t("admin.managedOrganization")}>
                  {managedOrgDisplay}
                </Descriptions.Item>
                <Descriptions.Item label={t("admin.organizationOwner")}>
                  {managedOrgOwnerDisplay}
                </Descriptions.Item>
              </>
            ) : null}
            <Descriptions.Item label={t("admin.status")}>
              <UserStatusTag
                status={user.status}
                deletionScheduledAt={user.deletion_scheduled_at}
              />
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.freezeReason")}>
              {user.status === "frozen" ? user.freeze_reason || "-" : "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("MFA")}>
              {user.mfa_enabled ? t("admin.enabled") : t("admin.disabled2")}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.passkeys")}>
              {user.passkey_enabled
                ? t("admin.configured", { count: user.passkey_count || 0 })
                : t("admin.notConfigured")}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.authorizedAppCount")}>
              {user.authorized_app_count || 0}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.createdAt2")}>
              {formatDateTime(user.created_at, locale)}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.deletionRequestedAt")}>
              {formatDateTime(user.deletion_requested_at, locale)}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.scheduledDeletionAt")}>
              {formatDateTime(user.deletion_scheduled_at, locale)}
            </Descriptions.Item>
          </Descriptions>
        </>
      ) : null}
    </Drawer>
  );
}
