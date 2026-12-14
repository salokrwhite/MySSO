import { Alert, Button, Divider, Form, Switch, Typography } from "antd";
import type { FormInstance } from "antd";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";
import { useAdminI18n, type AdminTranslationKey } from "../../../i18n";

type NotificationSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

type NotificationTypeMeta = {
  key: string;
  labelKey: AdminTranslationKey;
  descKey: AdminTranslationKey;
};

const NOTIFICATION_TYPE_OPTIONS: NotificationTypeMeta[] = [
  {
    key: "org_invitation_received",
    labelKey: "admin.notifTypeOrgInvitation",
    descKey: "admin.notifTypeOrgInvitationDesc",
  },
  {
    key: "org_member_removed",
    labelKey: "admin.notifTypeOrgMemberRemoved",
    descKey: "admin.notifTypeOrgMemberRemovedDesc",
  },
  {
    key: "org_member_suspended",
    labelKey: "admin.notifTypeOrgMemberSuspended",
    descKey: "admin.notifTypeOrgMemberSuspendedDesc",
  },
  {
    key: "org_member_enabled",
    labelKey: "admin.notifTypeOrgMemberEnabled",
    descKey: "admin.notifTypeOrgMemberEnabledDesc",
  },
  {
    key: "org_creation_approved",
    labelKey: "admin.notifTypeOrgCreationApproved",
    descKey: "admin.notifTypeOrgCreationApprovedDesc",
  },
  {
    key: "org_creation_rejected",
    labelKey: "admin.notifTypeOrgCreationRejected",
    descKey: "admin.notifTypeOrgCreationRejectedDesc",
  },
];

export function NotificationSettings({
  form,
  initialValues,
  saving,
  onSave,
}: NotificationSettingsProps) {
  const { t } = useAdminI18n();
  const masterEnabled =
    Form.useWatch("user_notification_enabled", form) ??
    initialValues.user_notification_enabled;
  const enabledTypes: string[] =
    Form.useWatch("user_notification_enabled_types", form) ??
    initialValues.user_notification_enabled_types ??
    [];

  function handleToggleType(typeKey: string, checked: boolean) {
    const current = Array.isArray(enabledTypes) ? enabledTypes : [];
    const next = checked
      ? Array.from(new Set([...current, typeKey]))
      : current.filter((item) => item !== typeKey);
    form.setFieldValue("user_notification_enabled_types", next);
  }

  return (
    <SettingsCard
      title={t("admin.notificationSettings")}
      description={t("admin.configureInAppNotificationSwitches")}
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={initialValues}
        className="settings-form"
      >
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 20 }}
          message={t("admin.userNotificationSettingsIntro")}
        />

        <Form.Item
          label={t("admin.enableInAppNotifications")}
          name="user_notification_enabled"
          valuePropName="checked"
          extra={t("admin.enableInAppNotificationsDesc")}
        >
          <Switch />
        </Form.Item>

        <Form.Item name="user_notification_enabled_types" hidden>
          <input type="hidden" />
        </Form.Item>

        <Divider style={{ margin: "12px 0 16px" }} />

        <Typography.Text strong style={{ display: "block", marginBottom: 12 }}>
          {t("admin.notificationEventSwitches")}
        </Typography.Text>

        <div
          style={{
            display: "flex",
            flexDirection: "column",
            gap: 12,
            marginBottom: 20,
          }}
        >
          {NOTIFICATION_TYPE_OPTIONS.map((item) => {
            const checked =
              Array.isArray(enabledTypes) && enabledTypes.includes(item.key);
            return (
              <div
                key={item.key}
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: 16,
                  padding: "12px 16px",
                  borderRadius: 8,
                  border: "1px solid #f0f0f0",
                  background: masterEnabled ? "#fafafa" : "#f5f5f5",
                  opacity: masterEnabled ? 1 : 0.65,
                }}
              >
                <div style={{ minWidth: 0 }}>
                  <Typography.Text strong style={{ display: "block" }}>
                    {t(item.labelKey)}
                  </Typography.Text>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {t(item.descKey)}
                  </Typography.Text>
                </div>
                <Switch
                  checked={checked}
                  disabled={!masterEnabled}
                  onChange={(nextChecked) =>
                    handleToggleType(item.key, nextChecked)
                  }
                />
              </div>
            );
          })}
        </div>

        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveNotificationSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
