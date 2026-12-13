import { Tag } from "antd";
import { useAdminI18n } from "../../i18n";

type UserStatusTagProps = {
  status: string;
  deletionScheduledAt?: string;
};

export function getUserStatusMeta(status: string, deletionScheduledAt?: string, t: (key: string) => string = (key) => key) {
  if (deletionScheduledAt) {
    return { label: t("admin.deleting"), color: "gold", value: "deleting" };
  }
  if (status === "active") {
    return { label: t("admin.active"), color: "green", value: status };
  }
  if (status === "frozen") {
    return { label: t("admin.frozen"), color: "red", value: status };
  }
  if (status === "pending") {
    return { label: t("admin.pending"), color: "blue", value: status };
  }
  return { label: status, color: "default", value: status };
}

export function UserStatusTag({ status, deletionScheduledAt }: UserStatusTagProps) {
  const { tDynamic } = useAdminI18n();
  const meta = getUserStatusMeta(status, deletionScheduledAt, tDynamic);
  return <Tag color={meta.color}>{meta.label}</Tag>;
}
