import { Button, Grid } from "antd";
import { useAdminI18n } from "../../i18n";

type ReviewActionsProps = {
  adminOwned?: boolean;
  adminCreated?: boolean;
  hasSecret?: boolean;
  disabled?: boolean;
  onDetail: () => void;
  onEdit: () => void;
  onAccessControl: () => void;
  onPermissionCenter: () => void;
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
  onPermissionCenter,
  onHistory,
  onResetSecret,
  onSetDisabled,
  onApprove,
  onReject,
  onDelete
}: ReviewActionsProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const buttonSize = isMobile ? "small" : "middle";
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: isMobile ? "repeat(2, minmax(0, 1fr))" : "repeat(3, max-content)",
        gap: 8,
        justifyContent: isMobile ? "stretch" : "start",
        justifyItems: "stretch",
        alignItems: "stretch",
      }}
    >
      <Button block size={buttonSize} onClick={onDetail}>
        {t("admin.details")}
      </Button>
      <Button block size={buttonSize} onClick={onEdit}>
        {t("admin.edit")}
      </Button>
      <Button block size={buttonSize} onClick={onAccessControl}>
        {t("admin.accessGroups")}
      </Button>
      <Button block size={buttonSize} onClick={onPermissionCenter}>
        {t("admin.appPermissionCenter")}
      </Button>
      <Button block size={buttonSize} onClick={onHistory}>
        {t("admin.history")}
      </Button>
      {adminCreated ? (
        <>
          <Button block size={buttonSize} disabled={!adminOwned || disabled} onClick={onResetSecret}>
            {hasSecret ? t("admin.resetSecret") : t("admin.createSecret")}
          </Button>
          <Button block size={buttonSize} disabled={!adminOwned} danger={!disabled} onClick={() => onSetDisabled(!disabled)}>
            {disabled ? t("admin.on") : t("admin.disable")}
          </Button>
        </>
      ) : (
        <>
          <Button block size={buttonSize} onClick={onApprove}>
            {t("admin.approve")}
          </Button>
          <Button block size={buttonSize} onClick={onReject}>
            {t("admin.reject")}
          </Button>
        </>
      )}
      <Button block size={buttonSize} onClick={onDelete}>
        {t("admin.delete")}
      </Button>
    </div>
  );
}
