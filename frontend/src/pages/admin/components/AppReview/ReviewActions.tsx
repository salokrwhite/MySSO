import { Button } from "antd";
import { useAdminI18n } from "../../i18n";

type ReviewActionsProps = {
  adminOwned?: boolean;
  adminCreated?: boolean;
  hasSecret?: boolean;
  disabled?: boolean;
  onDetail: () => void;
  onEdit: () => void;
  onHistory: () => void;
  onResetSecret: () => void;
  onSetDisabled: (disabled: boolean) => void;
  onApprove: () => void;
  onReject: () => void;
  onDelete: () => void;
};

export function ReviewActions({
  adminOwned,
  adminCreated,
  hasSecret,
  disabled,
  onDetail,
  onEdit,
  onHistory,
  onResetSecret,
  onSetDisabled,
  onApprove,
  onReject,
  onDelete
}: ReviewActionsProps) {
  const { t } = useAdminI18n();
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "repeat(3, max-content)",
        gap: 8,
        justifyContent: "start",
        alignItems: "start",
      }}
    >
      <Button onClick={onDetail}>
        {t("admin.details")}
      </Button>
      <Button onClick={onEdit}>
        {t("admin.edit")}
      </Button>
      <Button onClick={onHistory}>
        {t("admin.history")}
      </Button>
      {adminCreated ? (
        <>
          <Button disabled={!adminOwned || disabled} onClick={onResetSecret}>
            {hasSecret ? t("admin.resetSecret") : t("admin.createSecret")}
          </Button>
          <Button disabled={!adminOwned} danger={!disabled} onClick={() => onSetDisabled(!disabled)}>
            {disabled ? t("admin.on") : t("admin.disable")}
          </Button>
        </>
      ) : (
        <>
          <Button onClick={onApprove}>
            {t("admin.approve")}
          </Button>
          <Button onClick={onReject}>
            {t("admin.reject")}
          </Button>
        </>
      )}
      <Button onClick={onDelete}>
        {t("admin.delete")}
      </Button>
    </div>
  );
}
