import { Button, Checkbox, Drawer, Form, Input, Select, Space, Switch } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetchPublicSettings } from "../../../../publicSettings";
import { getAllowedCountries } from "../../../../utils/countries";
import { useAdminI18n } from "../../i18n";
import type { UpdateUserInput, User } from "../../types";

type EditUserModalProps = {
  open: boolean;
  user?: User;
  loading: boolean;
  isMobile?: boolean;
  onCancel: () => void;
  onSubmit: (userId: string, values: UpdateUserInput) => Promise<void>;
};

function toInitialValues(user?: User): UpdateUserInput {
  return {
    email: user?.email || "",
    display_name: user?.display_name || "",
    freeze_reason: user?.freeze_reason || "",
    phone: user?.phone || "",
    password: "",
    role: user?.role || "user",
    status: user?.status || "active",
    country: user?.country || "CN",
    gender: user?.gender || undefined,
    can_create_org: Boolean(user?.can_create_org),
  };
}

export function EditUserModal({
  open,
  user,
  loading,
  isMobile,
  onCancel,
  onSubmit,
}: EditUserModalProps) {
  const [form] = Form.useForm<UpdateUserInput>();
  const { t, locale } = useAdminI18n();
  const { t: globalT } = useTranslation();
  const [allowedCountries, setAllowedCountries] = useState<string[] | undefined>(undefined);
  const countryOptions = getAllowedCountries(locale, allowedCountries, user?.country ? [user.country] : undefined);
  const status = Form.useWatch("status", form);

  useEffect(() => {
    if (open) {
      form.setFieldsValue(toInitialValues(user));
      void fetchPublicSettings().then((settings) => {
        if (Array.isArray(settings.allowed_countries) && settings.allowed_countries.length > 0) {
          setAllowedCountries(settings.allowed_countries);
        }
      }).catch(() => undefined);
    } else {
      form.resetFields();
    }
  }, [form, open, user]);

  function handleClose() {
    if (loading) {
      return;
    }
    onCancel();
  }

  function handleSubmit() {
    if (!user) {
      return;
    }
    void form.validateFields().then(async (values) => {
      await onSubmit(user.id, {
        ...values,
        display_name: values.display_name.trim(),
        freeze_reason:
          values.status === "frozen"
            ? values.freeze_reason?.trim() || ""
            : "",
        phone: values.phone.trim(),
        password: values.password?.trim() || undefined,
        country: values.country,
        gender: values.gender || undefined,
        can_create_org:
          user.account_type === "managed" ? false : Boolean(values.can_create_org),
      });
      onCancel();
    });
  }

  return (
    <Drawer
      title={t("admin.editUser")}
      open={open}
      width={isMobile ? "100vw" : 560}
      placement="right"
      forceRender
      destroyOnHidden
      maskClosable={!loading}
      onClose={handleClose}
      footer={
        <Space style={{ width: "100%", justifyContent: "flex-end" }}>
          <Button disabled={loading} onClick={handleClose}>
            {t("admin.cancel")}
          </Button>
          <Button type="primary" loading={loading} onClick={handleSubmit}>
            {t("admin.save")}
          </Button>
        </Space>
      }
    >
      <Form form={form} layout="vertical">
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
        <Form.Item name="phone" label={t("admin.phone")}>
          <Input placeholder={t("admin.optional")} />
        </Form.Item>
        <Form.Item
          name="password"
          label={t("admin.newPassword")}
          rules={[{ min: 8, message: t("admin.passwordMustBeAtLeast") }]}
          extra={t("admin.leaveBlankToKeepThe")}
        >
          <Input.Password placeholder={t("admin.leaveBlankToKeepUnchanged")} />
        </Form.Item>
        <Form.Item name="force_password_change" valuePropName="checked" initialValue={false}>
          <Checkbox>{t("admin.forcePasswordChangeCheckbox")}</Checkbox>
        </Form.Item>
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
        <Form.Item name="gender" label={t("admin.gender")}>
          <Select
            allowClear
            placeholder={t("admin.pleaseSelect")}
            options={[
              { label: t("admin.male"), value: "male" },
              { label: t("admin.female"), value: "female" },
              { label: t("admin.other"), value: "other" },
            ]}
          />
        </Form.Item>
        <Form.Item
          name="role"
          label={t("admin.role")}
          rules={[{ required: true, message: t("admin.pleaseSelectARole") }]}
          extra={t("admin.userBaseRoleSemanticsHint")}
        >
          <Select
            disabled={user?.role === "admin"}
            options={[
              { label: t("admin.user2"), value: "user" },
              ...(user?.role === "developer"
                ? [{ label: t("admin.developerLegacy"), value: "developer" }]
                : []),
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
              { label: t("admin.pending"), value: "pending" },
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
        {user?.account_type !== "managed" ? (
          <Form.Item
            name="can_create_org"
            label={globalT("orgApplication.canCreateOrgLabel")}
            valuePropName="checked"
            extra={globalT("orgApplication.canCreateOrgHint")}
          >
            <Switch />
          </Form.Item>
        ) : null}
      </Form>
    </Drawer>
  );
}
