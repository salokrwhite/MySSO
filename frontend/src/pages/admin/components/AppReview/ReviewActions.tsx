import { Button } from "antd";
import { useAdminI18n } from "../../i18n";

type ReviewActionsProps = {
  adminOwned?: boolean;
  adminCreated?: boolean;
  hasSecret?: boolean;
  disabled?: boolean;
  onDetail: () => void;
  onEdit: () => void;
  onAccessControl: () => void;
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
  onAccessControl,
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
        justifyItems: "stretch",
        alignItems: "stretch",
      }}
    >
      <Button block onClick={onDetail}>
        {t("admin.details")}
      </Button>
      <Button block onClick={onEdit}>
        {t("admin.edit")}
      </Button>
      <Button block onClick={onAccessControl}>
        {t("admin.accessGroups")}
      </Button>
      <Button block onClick={onHistory}>
        {t("admin.history")}
      </Button>
      {adminCreated ? (
        <>
          <Button block disabled={!adminOwned || disabled} onClick={onResetSecret}>
            {hasSecret ? t("admin.resetSecret") : t("admin.createSecret")}
          </Button>
          <Button block disabled={!adminOwned} danger={!disabled} onClick={() => onSetDisabled(!disabled)}>
            {disabled ? t("admin.on") : t("admin.disable")}
          </Button>
        </>
      ) : (
        <>
          <Button block onClick={onApprove}>
            {t("admin.approve")}
          </Button>
          <Button block onClick={onReject}>
            {t("admin.reject")}
          </Button>
        </>
      )}
      <Button block onClick={onDelete}>
        {t("admin.delete")}
      </Button>
    </div>
  );
}
