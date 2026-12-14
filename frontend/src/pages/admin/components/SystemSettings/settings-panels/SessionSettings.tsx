import { Button, Checkbox, Form, Select } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type SessionSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function SessionSettings({ form, initialValues, saving, onSave }: SessionSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.userSessions")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          name="allow_user_registration"
          valuePropName="checked"
          extra={t("admin.whenDisabledTheRegistrationPage")}
        >
          <Checkbox>{t("admin.allowNewUserRegistration")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_password_login"
          valuePropName="checked"
          extra={t("admin.whenDisabledPasswordLoginIs")}
        >
          <Checkbox>{t("admin.enablePasswordLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_email_otp_login"
          valuePropName="checked"
          extra={t("admin.whenDisabledEmailOtpLogin")}
        >
          <Checkbox>{t("admin.enableEmailOtpLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_passkey_login"
          valuePropName="checked"
          extra={t("admin.whenDisabledPasskeyLoginIs")}
        >
          <Checkbox>{t("admin.enablePasskeyLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_phone_verification"
          valuePropName="checked"
          extra={t("admin.whenDisabledTheLoginPage")}
        >
          <Checkbox>{t("admin.enablePhoneVerification")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="require_phone_code_for_account_deletion"
          valuePropName="checked"
          extra={t("admin.requirePhoneCodeForAccountDeletionDesc")}
        >
          <Checkbox>{t("admin.requirePhoneCodeForAccountDeletion")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_qr_login"
          valuePropName="checked"
          extra={t("admin.whenEnabledLoginPageDisplays")}
        >
          <Checkbox>{t("admin.enableQrLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="org_blocked_email_domains"
          label={t("admin.orgBlockedEmailDomains")}
          extra={t("admin.orgBlockedEmailDomainsDesc")}
        >
          <Select
            mode="tags"
            open={false}
            tokenSeparators={[",", " ", ";"]}
            placeholder={t("admin.orgBlockedEmailDomainsPlaceholder")}
          />
        </Form.Item>
        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveUserSessionSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
