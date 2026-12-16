import { Checkbox, Form, Input, Modal, Select } from "antd";
import { useEffect, useState } from "react";
import { fetchPublicSettings } from "../../../../publicSettings";
import { getAllowedCountries } from "../../../../utils/countries";
import { useAdminI18n } from "../../i18n";
import type { CreateUserInput } from "../../types";

type CreateUserModalProps = {
  open: boolean;
  loading: boolean;
  onCancel: () => void;
  onSubmit: (values: CreateUserInput) => Promise<boolean>;
};

const initialValues: CreateUserInput = {
  email: "",
  display_name: "",
  password: "",
  role: "user",
  status: "active",
  country: "CN",
  freeze_reason: "",
};

export function CreateUserModal({
  open,
  loading,
  onCancel,
  onSubmit,
}: CreateUserModalProps) {
  const [form] = Form.useForm<CreateUserInput>();
  const { t, locale } = useAdminI18n();
  const [allowedCountries, setAllowedCountries] = useState<string[] | undefined>(undefined);
  const countryOptions = getAllowedCountries(locale, allowedCountries);
  const status = Form.useWatch("status", form);

  useEffect(() => {
    if (open) {
      form.setFieldsValue(initialValues);
      void fetchPublicSettings().then((settings) => {
        if (Array.isArray(settings.allowed_countries) && settings.allowed_countries.length > 0) {
          setAllowedCountries(settings.allowed_countries);
        }
      }).catch(() => undefined);
    }
  }, [form, open]);

  return (
    <Modal
      title={t("admin.createUser")}
      open={open}
      okText={t("admin.createUser2")}
      cancelText={t("admin.cancel")}
      confirmLoading={loading}
      onCancel={() => {
        form.resetFields();
        onCancel();
      }}
      onOk={() => {
        void form.validateFields().then(async (values) => {
          const success = await onSubmit({
            ...values,
            display_name: values.display_name.trim(),
            freeze_reason:
              values.status === "frozen"
                ? values.freeze_reason?.trim() || ""
                : "",
          });
          if (success) {
            form.resetFields();
            onCancel();
          }
        });
      }}
    >
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          name="email"
          label={t("admin.email2")}
          rules={[
            { required: true, message: t("admin.pleaseEnterAnEmailAddress") },
            { type: "email", message: t("admin.invalidEmailFormat") },
          ]}
        >
          <Input placeholder="user@example.com" />
        </Form.Item>
        <Form.Item name="display_name" label={t("admin.displayName")}>
          <Input placeholder={t("admin.leaveBlankToGenerateAutomatically")} />
        </Form.Item>
        <Form.Item
          name="password"
          label={t("admin.initialPassword")}
          rules={[
            { required: true, message: t("admin.pleaseEnterTheInitialPassword") },
            { min: 8, message: t("admin.passwordMustBeAtLeast") },
          ]}
        >
          <Input.Password placeholder={t("admin.pleaseEnterTheInitialPassword")} />
        </Form.Item>
        <Form.Item name="force_password_change" valuePropName="checked" initialValue={false}>
          <Checkbox>{t("admin.forcePasswordChangeCheckbox")}</Checkbox>
        </Form.Item>
        <Form.Item
          name="role"
          label={t("admin.role")}
          rules={[{ required: true, message: t("admin.pleaseSelectARole") }]}
          extra={t("admin.userBaseRoleSemanticsHint")}
        >
          <Select
            options={[
              { label: t("admin.user2"), value: "user" },
              { label: t("admin.platformSuperAdministrator"), value: "admin" },
            ]}
          />
        </Form.Item>
        <Form.Item
          name="status"
          label={t("admin.status")}
          rules={[{ required: true, message: t("admin.pleaseSelectAStatus") }]}
        >
          <Select
            options={[
              { label: t("admin.active"), value: "active" },
              { label: t("admin.frozen"), value: "frozen" },
            ]}
          />
        </Form.Item>
        {status === "frozen" ? (
          <Form.Item name="freeze_reason" label={t("admin.freezeReason")}>
            <Input.TextArea
              rows={4}
              maxLength={500}
              showCount
              placeholder={t("admin.optionalItWillBeShown")}
            />
          </Form.Item>
        ) : null}
        <Form.Item
          name="country"
          label={t("admin.countryRegion")}
          rules={[{ required: true, message: t("admin.pleaseSelectACountryOr") }]}
        >
          <Select
            showSearch
            placeholder={t("admin.pleaseSelectACountryOr")}
            optionFilterProp="label"
            options={countryOptions}
          />
        </Form.Item>
      </Form>
    </Modal>
  );
}
