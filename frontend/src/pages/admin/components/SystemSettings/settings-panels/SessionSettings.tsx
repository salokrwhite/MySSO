import { Button, Card, Checkbox, Form, InputNumber, Select } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";
import { ALL_COUNTRY_CODES, getCountries } from "../../../../../utils/countries";

type SessionSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

export function SessionSettings({ form, initialValues, saving, onSave }: SessionSettingsProps) {
  const { t, locale } = useAdminI18n();
  const allCountryOptions = getCountries(locale).map((item) => ({
    label: `${item.label} (${item.value})`,
    value: item.value
  }));

  const smsProviderConfigured = Boolean(
    initialValues.sms_provider && initialValues.sms_provider !== "disabled"
  );

  const resolvedInitialValues = {
    ...initialValues,
    allowed_countries:
      Array.isArray(initialValues.allowed_countries) && initialValues.allowed_countries.length > 0
        ? initialValues.allowed_countries
        : [...ALL_COUNTRY_CODES]
  };

  return (
    <SettingsCard title={t("admin.userSessions")}>
      <Form form={form} layout="vertical" initialValues={resolvedInitialValues}>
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
          name="enable_magic_link_login"
          valuePropName="checked"
          extra={t("admin.whenDisabledMagicLinkLogin")}
        >
          <Checkbox>{t("admin.enableMagicLinkLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="magic_link_ttl_minutes"
          label={t("admin.magicLinkTtlMinutes")}
          extra={t("admin.magicLinkTtlMinutesDesc")}
          rules={[{ required: true, type: "number", min: 1, max: 60, message: t("admin.magicLinkTtlMinutesRange") }]}
        >
          <InputNumber min={1} max={60} precision={0} style={{ width: 200 }} />
        </Form.Item>
        <Form.Item
          name="enable_passkey_login"
          valuePropName="checked"
          extra={t("admin.whenDisabledPasskeyLoginIs")}
        >
          <Checkbox>{t("admin.enablePasskeyLogin")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_totp_mfa"
          valuePropName="checked"
          extra={t("admin.whenDisabledTotpMfa")}
        >
          <Checkbox>{t("admin.enableTotpMfa")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="enable_phone_verification"
          valuePropName="checked"
          extra={
            smsProviderConfigured
              ? t("admin.whenDisabledTheLoginPage")
              : t("admin.enablePhoneVerificationRequiresSms")
          }
        >
          <Checkbox disabled={!smsProviderConfigured}>
            {t("admin.enablePhoneVerification")}
          </Checkbox>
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
        <Card
          size="small"
          style={{ marginBottom: 16 }}
          title={t("admin.allowedCountriesRegions")}
          extra={
            <Button
              size="small"
              onClick={() => form.setFieldValue("allowed_countries", [...ALL_COUNTRY_CODES])}
            >
              {t("admin.selectAll")}
            </Button>
          }
        >
          <Form.Item
            label={t("admin.selectableCountriesRegionsForRegistration")}
            name="allowed_countries"
            rules={[{ required: true, type: "array", min: 1, message: t("admin.pleaseSelectAtLeastOneCountryRegion") }]}
            extra={t("admin.frontendDropdownsWillOnlyDisplay")}
            style={{ marginBottom: 0 }}
          >
            <Select
              mode="multiple"
              showSearch
              optionFilterProp="label"
              placeholder={t("admin.searchCountryRegionNameOr")}
              options={allCountryOptions}
              maxTagCount="responsive"
            />
          </Form.Item>
        </Card>
        <Card
          size="small"
          style={{ marginBottom: 16 }}
          title={t("admin.passwordPolicyTitle")}
        >
          <Form.Item
            name="password_min_length"
            label={t("admin.passwordMinLength")}
            extra={t("admin.passwordMinLengthDesc")}
            rules={[{ required: true, type: "number", min: 6, max: 64 }]}
          >
            <InputNumber min={6} max={64} precision={0} style={{ width: 200 }} />
          </Form.Item>
          <Form.Item
            name="password_max_length"
            label={t("admin.passwordMaxLength")}
            extra={t("admin.passwordMaxLengthDesc")}
            rules={[{ required: true, type: "number", min: 16, max: 72 }]}
          >
            <InputNumber min={16} max={72} precision={0} style={{ width: 200 }} />
          </Form.Item>
          <Form.Item name="password_require_uppercase" valuePropName="checked" style={{ marginBottom: 8 }}>
            <Checkbox>{t("admin.passwordRequireUppercase")}</Checkbox>
          </Form.Item>
          <Form.Item name="password_require_lowercase" valuePropName="checked" style={{ marginBottom: 8 }}>
            <Checkbox>{t("admin.passwordRequireLowercase")}</Checkbox>
          </Form.Item>
          <Form.Item name="password_require_digit" valuePropName="checked" style={{ marginBottom: 8 }}>
            <Checkbox>{t("admin.passwordRequireDigit")}</Checkbox>
          </Form.Item>
          <Form.Item name="password_require_special" valuePropName="checked" style={{ marginBottom: 8 }}>
            <Checkbox>{t("admin.passwordRequireSpecial")}</Checkbox>
          </Form.Item>
          <Form.Item name="password_forbid_email_substring" valuePropName="checked" style={{ marginBottom: 16 }}>
            <Checkbox>{t("admin.passwordForbidEmailSubstring")}</Checkbox>
          </Form.Item>
          <Form.Item
            name="password_history_count"
            label={t("admin.passwordHistoryCount")}
            extra={t("admin.passwordHistoryCountDesc")}
            rules={[{ required: true, type: "number", min: 0, max: 20 }]}
          >
            <InputNumber min={0} max={20} precision={0} style={{ width: 200 }} />
          </Form.Item>
          <Form.Item
            name="password_max_age_days"
            label={t("admin.passwordMaxAgeDays")}
            extra={t("admin.passwordMaxAgeDaysDesc")}
            rules={[{ required: true, type: "number", min: 0, max: 3650 }]}
            style={{ marginBottom: 0 }}
          >
            <InputNumber min={0} max={3650} precision={0} style={{ width: 200 }} />
          </Form.Item>
        </Card>
        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveUserSessionSettings")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
