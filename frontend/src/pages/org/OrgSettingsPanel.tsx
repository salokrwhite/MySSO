import { Button, Card, Form, Input, Switch, Tabs, Typography, message } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { OrgDeletionSection } from "./OrgDeletionSection";
import type { OrganizationItem } from "./types";

type OrgSettingsTabKey = "basic" | "security" | "danger";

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
  const [searchParams, setSearchParams] = useSearchParams();
  const [messageApi, contextHolder] = message.useMessage();
  const [saving, setSaving] = useState(false);
  const [basicForm] = Form.useForm();
  const [securityForm] = Form.useForm();
  const scrollBodyRef = useRef<HTMLDivElement>(null);

  const tabs = useMemo<
    Array<{ key: OrgSettingsTabKey; label: string; description: string }>
  >(
    () => [
      {
        key: "basic",
        label: t("orgWorkspace.settingsBasicTab"),
        description: t("orgWorkspace.settingsBasicDesc"),
      },
      {
        key: "security",
        label: t("orgWorkspace.settingsSecurityTab"),
        description: t("orgWorkspace.settingsSecurityDesc"),
      },
      {
        key: "danger",
        label: t("orgWorkspace.settingsDangerTab"),
        description: t("orgWorkspace.settingsDangerDesc"),
      },
    ],
    [t],
  );

  const activeTab = useMemo<OrgSettingsTabKey>(() => {
    const tab = searchParams.get("tab");
    return tabs.some((item) => item.key === tab)
      ? (tab as OrgSettingsTabKey)
      : "basic";
  }, [searchParams, tabs]);

  const activeMeta =
    tabs.find((item) => item.key === activeTab) ?? tabs[0];

  useEffect(() => {
    if (scrollBodyRef.current) {
      scrollBodyRef.current.scrollTop = 0;
    }
  }, [activeTab]);

  useEffect(() => {
    if (!organization) return;
    basicForm.setFieldsValue({
      name: organization.name,
      slug: organization.slug,
      description: organization.description,
    });
    securityForm.setFieldsValue({
      require_mfa: organization.settings?.require_mfa ?? false,
      enable_password_login:
        organization.settings?.enable_password_login ?? true,
      enable_email_otp_login:
        organization.settings?.enable_email_otp_login ?? true,
      enable_passkey_login: organization.settings?.enable_passkey_login ?? true,
      restrict_app_login_to_org:
        organization.settings?.restrict_app_login_to_org ?? false,
    });
  }, [basicForm, securityForm, organization]);

  function handleTabChange(key: string) {
    const next = new URLSearchParams(searchParams);
    next.set("tab", key);
    setSearchParams(next, { replace: true });
  }

  async function saveBasic(values: {
    name: string;
    slug: string;
    description?: string;
  }) {
    setSaving(true);
    try {
      await orgApi.updateSettings(orgId, {
        name: values.name,
        slug: values.slug,
        description: values.description || "",
        settings: {
          require_mfa: organization?.settings?.require_mfa ?? false,
          enable_password_login:
            organization?.settings?.enable_password_login ?? true,
          enable_email_otp_login:
            organization?.settings?.enable_email_otp_login ?? true,
          enable_passkey_login:
            organization?.settings?.enable_passkey_login ?? true,
          restrict_app_login_to_org:
            organization?.settings?.restrict_app_login_to_org ?? false,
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
  }

  async function saveSecurity(values: {
    require_mfa?: boolean;
    enable_password_login?: boolean;
    enable_email_otp_login?: boolean;
    enable_passkey_login?: boolean;
    restrict_app_login_to_org?: boolean;
  }) {
    if (!organization) return;
    setSaving(true);
    try {
      await orgApi.updateSettings(orgId, {
        name: organization.name,
        slug: organization.slug,
        description: organization.description || "",
        settings: {
          require_mfa: Boolean(values.require_mfa),
          enable_password_login: Boolean(values.enable_password_login),
          enable_email_otp_login: Boolean(values.enable_email_otp_login),
          enable_passkey_login: Boolean(values.enable_passkey_login),
          restrict_app_login_to_org: Boolean(values.restrict_app_login_to_org),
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
  }

  return (
    <Card className="settings-shell-card">
      {contextHolder}
      <div className="settings-tabs-header">
        <Tabs
          activeKey={activeTab}
          className="settings-tabs"
          items={tabs.map((item) => ({
            key: item.key,
            label: item.label,
          }))}
          onChange={handleTabChange}
        />
      </div>

      <div ref={scrollBodyRef} className="settings-scroll-body">
        <div className="settings-section-head">
          <Typography.Title level={5} style={{ marginBottom: 4 }}>
            {activeMeta.label}
          </Typography.Title>
          <Typography.Text type="secondary">
            {activeMeta.description}
          </Typography.Text>
        </div>

        {activeTab === "basic" ? (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsBasicTab")}
          >
            <Form
              form={basicForm}
              layout="vertical"
              style={{ maxWidth: 560 }}
              disabled={!canWrite}
              onFinish={saveBasic}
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
              <Form.Item
                name="description"
                label={t("orgSection.orgDescription")}
              >
                <Input.TextArea rows={3} />
              </Form.Item>
              {canWrite ? (
                <Button type="primary" htmlType="submit" loading={saving}>
                  {t("common.save")}
                </Button>
              ) : null}
            </Form>
          </Card>
        ) : activeTab === "security" ? (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsSecurityTab")}
          >
            <Form
              form={securityForm}
              layout="vertical"
              style={{ maxWidth: 560 }}
              disabled={!canWrite}
              onFinish={saveSecurity}
            >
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
          </Card>
        ) : (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsDangerTab")}
          >
            <OrgDeletionSection
              orgId={orgId}
              organization={organization}
              onUpdated={onUpdated}
              hideDivider
            />
          </Card>
        )}
      </div>
    </Card>
  );
}
