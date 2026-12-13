import { Button, Card, Form, Input, Select, Space, Typography } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n, type AdminTranslationKey } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";
import { ALL_COUNTRY_CODES, getCountries } from "../../../../../utils/countries";

type InternationalizationSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  saving: boolean;
  onSave: () => void;
};

const templateSections: Array<{
  key: string;
  title: AdminTranslationKey;
  subjectField: keyof SystemSettings;
  bodyField: keyof SystemSettings;
  subjectFieldEn: keyof SystemSettings;
  bodyFieldEn: keyof SystemSettings;
}> = [
  {
    key: "login",
    title: "admin.loginVerificationEmail",
    subjectField: "login_code_subject_template",
    bodyField: "login_code_body_template",
    subjectFieldEn: "login_code_subject_template_en",
    bodyFieldEn: "login_code_body_template_en"
  },
  {
    key: "register",
    title: "admin.registrationVerificationEmail",
    subjectField: "register_code_subject_template",
    bodyField: "register_code_body_template",
    subjectFieldEn: "register_code_subject_template_en",
    bodyFieldEn: "register_code_body_template_en"
  },
  {
    key: "reset-password",
    title: "admin.passwordResetVerificationEmail",
    subjectField: "reset_password_code_subject_template",
    bodyField: "reset_password_code_body_template",
    subjectFieldEn: "reset_password_code_subject_template_en",
    bodyFieldEn: "reset_password_code_body_template_en"
  },
  {
    key: "delete-account",
    title: "admin.accountDeletionVerificationEmail",
    subjectField: "delete_account_code_subject_template",
    bodyField: "delete_account_code_body_template",
    subjectFieldEn: "delete_account_code_subject_template_en",
    bodyFieldEn: "delete_account_code_body_template_en"
  },
  {
    key: "change-email",
    title: "admin.emailChangeVerificationEmail",
    subjectField: "change_email_code_subject_template",
    bodyField: "change_email_code_body_template",
    subjectFieldEn: "change_email_code_subject_template_en",
    bodyFieldEn: "change_email_code_body_template_en"
  }
];

export function InternationalizationSettings({
  form,
  initialValues,
  saving,
  onSave
}: InternationalizationSettingsProps) {
  const { t, locale } = useAdminI18n();
  const allCountryOptions = getCountries(locale).map((item) => ({
    label: `${item.label} (${item.value})`,
    value: item.value
  }));

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Card size="small">
        <Typography.Paragraph style={{ marginBottom: 8 }}>
          {t("admin.theLoginEmailVerificationMessage")}
        </Typography.Paragraph>
        <Typography.Paragraph style={{ marginBottom: 8 }}>
          {t("admin.mainlandChinaHongKongSar")}
        </Typography.Paragraph>
        <Typography.Text type="secondary">
          {t("admin.isTheVerificationCodeIs")}
        </Typography.Text>
      </Card>

      <SettingsCard title={t("admin.internationalizationAllowedCountriesRegions")}>
        <Form form={form} layout="vertical" initialValues={initialValues}>
          <Space direction="vertical" size={20} style={{ width: "100%" }}>
            <Card
              size="small"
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

            {templateSections.map((section) => (
              <Card key={section.key} size="small" title={t(section.title)}>
                <Form.Item
                  label={t("admin.chineseSubjectTemplate")}
                  name={section.subjectField}
                  rules={[{ required: true, message: t("admin.pleaseEnterTheChineseSubject") }]}
                >
                  <Input placeholder={t("admin.pleaseEnterTheChineseSubject")} />
                </Form.Item>
                <Form.Item
                  label={t("admin.chineseBodyTemplate")}
                  name={section.bodyField}
                  rules={[{ required: true, message: t("admin.pleaseEnterTheChineseBody") }]}
                >
                  <Input.TextArea rows={5} placeholder={t("admin.pleaseEnterTheChineseBody")} />
                </Form.Item>
                <Form.Item
                  label={t("admin.englishSubjectTemplate")}
                  name={section.subjectFieldEn}
                  rules={[{ required: true, message: t("admin.pleaseEnterTheEnglishSubject") }]}
                >
                  <Input placeholder={t("admin.pleaseEnterTheEnglishSubject")} />
                </Form.Item>
                <Form.Item
                  label={t("admin.englishBodyTemplate")}
                  name={section.bodyFieldEn}
                  rules={[{ required: true, message: t("admin.pleaseEnterTheEnglishBody") }]}
                >
                  <Input.TextArea rows={5} placeholder={t("admin.pleaseEnterTheEnglishBody")} />
                </Form.Item>
              </Card>
            ))}

            <Space>
              <Button type="primary" onClick={onSave} loading={saving}>
                {t("admin.saveInternationalizationSettings")}
              </Button>
            </Space>
          </Space>
        </Form>
      </SettingsCard>
    </Space>
  );
}
