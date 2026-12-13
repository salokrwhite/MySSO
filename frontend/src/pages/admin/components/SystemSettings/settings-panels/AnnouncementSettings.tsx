import { Button, Form, Input, Switch, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type AnnouncementSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function AnnouncementSettings({ form, initialValues, saving, onSave }: AnnouncementSettingsProps) {
  const { t } = useAdminI18n();
  const userCenterEnabled = Form.useWatch("user_center_announcement_enabled", form);
  const developerEnabled = Form.useWatch("developer_announcement_enabled", form);

  return (
    <SettingsCard title={t("admin.announcements")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          label={t("admin.enableUserCenterAnnouncement")}
          name="user_center_announcement_enabled"
          valuePropName="checked"
          extra={t("admin.whenEnabledThisAnnouncementWill")}
        >
          <Switch checkedChildren={t("admin.enabled")} unCheckedChildren={t("admin.disabled3")} />
        </Form.Item>
        <Form.Item
          label={t("admin.userCenterAnnouncementContent")}
          name="user_center_announcement_content"
          rules={[
            {
              validator(_, value) {
                if (!userCenterEnabled || String(value || "").trim()) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error(t("admin.pleaseEnterTheAnnouncementContent")));
              }
            }
          ]}
          extra={t("admin.multilineContentIsSupportedYou")}
        >
          <Input.TextArea rows={6} placeholder={t("admin.forExampleTheSystemWill")} />
        </Form.Item>
        <Form.Item
          label={t("admin.enableDeveloperConsoleAnnouncement")}
          name="developer_announcement_enabled"
          valuePropName="checked"
          extra={t("admin.whenEnabledThisAnnouncementWillBeShownAt")}
        >
          <Switch checkedChildren={t("admin.enabled")} unCheckedChildren={t("admin.disabled3")} />
        </Form.Item>
        <Form.Item
          label={t("admin.developerConsoleAnnouncementContent")}
          name="developer_announcement_content"
          rules={[
            {
              validator(_, value) {
                if (!developerEnabled || String(value || "").trim()) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error(t("admin.pleaseEnterTheAnnouncementContentAfterEnablingThe")));
              }
            }
          ]}
          extra={t("admin.multilineContentIsSupportedIt")}
        >
          <Input.TextArea rows={6} placeholder={t("admin.forExampleTheDeveloperConsole")} />
        </Form.Item>
        <Typography.Paragraph type="secondary" style={{ marginTop: 4 }}>
          {t("admin.userCenterAndDeveloperConsole")}
        </Typography.Paragraph>
        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveAnnouncementSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
