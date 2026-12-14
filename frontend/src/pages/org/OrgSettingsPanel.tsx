import { Button, Card, Form, Input, Switch, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { OrgDeletionSection } from "./OrgDeletionSection";
import type { OrganizationItem } from "./types";

type OrgSettingsPanelProps = {
  orgId: string;
  organization: OrganizationItem | null;
  canWrite: boolean;
  onUpdated: () => Promise<void>;
};

export function OrgSettingsPanel({
  orgId,
  organization,
  canWrite,
  onUpdated,
}: OrgSettingsPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    if (!organization) return;
    form.setFieldsValue({
      name: organization.name,
      slug: organization.slug,
      description: organization.description,
      require_mfa: organization.settings?.require_mfa ?? false,
      enable_password_login:
        organization.settings?.enable_password_login ?? true,
      enable_email_otp_login:
        organization.settings?.enable_email_otp_login ?? true,
      enable_passkey_login: organization.settings?.enable_passkey_login ?? true,
      restrict_app_login_to_org:
        organization.settings?.restrict_app_login_to_org ?? false,
    });
  }, [form, organization]);

  return (
    <>
      <Card variant="borderless" style={{ borderRadius: 16 }}>
        {contextHolder}
        <Typography.Title level={4} style={{ marginTop: 0 }}>
          {t("orgWorkspace.settingsTitle")}
        </Typography.Title>
        <Form
          form={form}
          layout="vertical"
          style={{ maxWidth: 560 }}
          disabled={!canWrite}
          onFinish={async (values) => {
            setSaving(true);
            try {
              await orgApi.updateSettings(orgId, {
                name: values.name,
                slug: values.slug,
                description: values.description || "",
                settings: {
                  require_mfa: Boolean(values.require_mfa),
                  enable_password_login: Boolean(values.enable_password_login),
                  enable_email_otp_login: Boolean(values.enable_email_otp_login),
                  enable_passkey_login: Boolean(values.enable_passkey_login),
                  restrict_app_login_to_org: Boolean(
                    values.restrict_app_login_to_org,
                  ),
                },
              });
              messageApi.success(t("orgWorkspace.saved"));
              await onUpdated();
            } catch (err) {
              messageApi.error(
                formatOrgApiError(t, err, t("common.loadingFailed")),
              );
            } finally {
              setSaving(false);
            }
          }}
        >
          <Form.Item
            name="name"
            label={t("orgSection.orgName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="slug"
            label={t("orgSection.orgSlug")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("orgSection.orgDescription")}>
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item
            name="require_mfa"
            label={t("orgWorkspace.requireMFA")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          <Form.Item
            name="enable_password_login"
            label={t("orgWorkspace.enablePasswordLogin")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          <Form.Item
            name="enable_email_otp_login"
            label={t("orgWorkspace.enableEmailOTPLogin")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          <Form.Item
            name="enable_passkey_login"
            label={t("orgWorkspace.enablePasskeyLogin")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          <Form.Item
            name="restrict_app_login_to_org"
            label={t("orgWorkspace.restrictAppLoginToOrg")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          {canWrite ? (
            <Button type="primary" htmlType="submit" loading={saving}>
              {t("common.save")}
            </Button>
          ) : null}
        </Form>
        <OrgDeletionSection
          orgId={orgId}
          organization={organization}
          onUpdated={onUpdated}
        />
      </Card>
    </>
  );
}
