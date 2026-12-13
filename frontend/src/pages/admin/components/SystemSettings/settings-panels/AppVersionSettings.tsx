import { Button, Checkbox, Form, Input, InputNumber } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type AppVersionSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function AppVersionSettings({ form, initialValues, saving, onSave }: AppVersionSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.appVersion")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          label={t("admin.currentAppVersionCode")}
          name="app_current_version_code"
          extra={t("admin.whenTheAndroidVersioncodeIs")}
          rules={[{ required: true, type: "number", min: 1, message: t("admin.pleaseEnterAVersionCode") }]}
        >
          <InputNumber min={1} precision={0} style={{ width: "100%" }} placeholder="1" />
        </Form.Item>
        <Form.Item
          label={t("admin.currentAppVersionName")}
          name="app_current_version_name"
          extra={t("admin.aVersionNameForAdministrators")}
        >
          <Input placeholder="1.0.0" maxLength={64} />
        </Form.Item>
        <Form.Item
          label={t("admin.appDownloadLink")}
          name="app_download_url"
          extra={t("admin.theLoginPageDownloadButton")}
          rules={[
            {
              validator: (_, value?: string) => {
                const nextValue = value?.trim();
                if (!nextValue) {
                  return Promise.resolve();
                }
                try {
                  const url = new URL(nextValue);
                  if (url.protocol === "http:" || url.protocol === "https:") {
                    return Promise.resolve();
                  }
                } catch {
                  return Promise.reject(new Error(t("admin.pleaseEnterAValidHttp")));
                }
                return Promise.reject(new Error(t("admin.pleaseEnterAValidHttp")));
              }
            }
          ]}
        >
          <Input placeholder="https://example.com/download/mysso.apk" />
        </Form.Item>
        <Form.Item
          name="app_force_update"
          valuePropName="checked"
          extra={t("admin.whenEnabledTheExpiredVersion")}
        >
          <Checkbox>{t("admin.forceUpdate")}</Checkbox>
        </Form.Item>
        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveAppVersionSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
