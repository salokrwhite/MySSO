import { Button, Card, Form, Input, Select, Spin, Switch, Tabs, Typography, message } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { OrgDeletionSection } from "./OrgDeletionSection";
import type { OrganizationItem } from "./types";

type OrgSettingsTabKey = "basic" | "security" | "email" | "danger";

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
  const [emailForm] = Form.useForm();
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
        key: "email",
        label: t("orgWorkspace.settingsEmailTab", { defaultValue: "企业邮箱" }),
        description: t("orgWorkspace.settingsEmailDesc", {
          defaultValue:
            "配置组织专属企业邮箱根域名及平台注册拦截策略，支持成员通过企业邮箱直登本组织。",
        }),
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
    if (activeTab === "basic") {
      basicForm.setFieldsValue({
        name: organization.name,
        slug: organization.slug,
        description: organization.description,
      });
    } else if (activeTab === "security") {
      securityForm.setFieldsValue({
        require_mfa: organization.settings?.require_mfa ?? false,
        enable_password_login:
          organization.settings?.enable_password_login ?? true,
        enable_email_otp_login:
          organization.settings?.enable_email_otp_login ?? true,
        enable_passkey_login:
          organization.settings?.enable_passkey_login ?? true,
        restrict_app_login_to_org:
          organization.settings?.restrict_app_login_to_org ?? false,
      });
    } else if (activeTab === "email") {
      emailForm.setFieldsValue({
        allowed_email_domains:
          organization.settings?.allowed_email_domains ?? [],
        restrict_email_domain_platform_register:
          organization.settings?.restrict_email_domain_platform_register ??
          false,
      });
    }
  }, [activeTab, basicForm, securityForm, emailForm, organization]);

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
          allowed_email_domains:
            organization?.settings?.allowed_email_domains ?? [],
          restrict_email_domain_platform_register:
            organization?.settings?.restrict_email_domain_platform_register ??
            false,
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
          allowed_email_domains:
            organization.settings?.allowed_email_domains ?? [],
          restrict_email_domain_platform_register:
            organization.settings?.restrict_email_domain_platform_register ??
            false,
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

  async function saveEmailDomains(values: {
    allowed_email_domains?: string[];
    restrict_email_domain_platform_register?: boolean;
  }) {
    if (!organization) return;
    setSaving(true);
    try {
      const cleanedDomains = (values.allowed_email_domains || [])
        .map((d) => String(d).trim().toLowerCase().replace(/^@+/, ""))
        .filter(Boolean);
      await orgApi.updateSettings(orgId, {
        name: organization.name,
        slug: organization.slug,
        description: organization.description || "",
        settings: {
          require_mfa: organization.settings?.require_mfa ?? false,
          enable_password_login:
            organization.settings?.enable_password_login ?? true,
          enable_email_otp_login:
            organization.settings?.enable_email_otp_login ?? true,
          enable_passkey_login:
            organization.settings?.enable_passkey_login ?? true,
          restrict_app_login_to_org:
            organization.settings?.restrict_app_login_to_org ?? false,
          allowed_email_domains: cleanedDomains,
          restrict_email_domain_platform_register:
            cleanedDomains.length > 0 &&
            Boolean(values.restrict_email_domain_platform_register),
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

        {!organization ? (
          <Card className="settings-panel-card">
            <div style={{ textAlign: "center", padding: 48 }}>
              <Spin />
            </div>
          </Card>
        ) : activeTab === "basic" ? (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsBasicTab")}
          >
            <Form
              key={`basic-${organization.id}`}
              form={basicForm}
              layout="vertical"
              style={{ maxWidth: 560 }}
              disabled={!canWrite}
              initialValues={{
                name: organization.name,
                slug: organization.slug,
                description: organization.description,
              }}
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
              key={`security-${organization.id}`}
              form={securityForm}
              layout="vertical"
              style={{ maxWidth: 560 }}
              disabled={!canWrite}
              initialValues={{
                require_mfa: organization.settings?.require_mfa ?? false,
                enable_password_login:
                  organization.settings?.enable_password_login ?? true,
                enable_email_otp_login:
                  organization.settings?.enable_email_otp_login ?? true,
                enable_passkey_login:
                  organization.settings?.enable_passkey_login ?? true,
                restrict_app_login_to_org:
                  organization.settings?.restrict_app_login_to_org ?? false,
              }}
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
        ) : activeTab === "email" ? (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsEmailTab", {
              defaultValue: "企业邮箱",
            })}
          >
            <Form
              key={`email-${organization.id}`}
              form={emailForm}
              layout="vertical"
              style={{ maxWidth: 560 }}
              disabled={!canWrite}
              initialValues={{
                allowed_email_domains:
                  organization.settings?.allowed_email_domains ?? [],
                restrict_email_domain_platform_register:
                  organization.settings
                    ?.restrict_email_domain_platform_register ?? false,
              }}
              onFinish={saveEmailDomains}
            >
              <Form.Item
                name="allowed_email_domains"
                label={t("orgWorkspace.enterpriseEmailDomainsLabel", {
                  defaultValue: "企业邮箱根域名",
                })}
                extra={t("orgWorkspace.enterpriseEmailDomainsHint", {
                  defaultValue:
                    "可选配置多个企业邮箱根域名（例如 acme.com），回车确认。配置后成员可直接使用企业邮箱走「组织登录」；不支持常见公共邮箱域名。",
                })}
              >
                <Select
                  mode="tags"
                  tokenSeparators={[",", " ", ";"]}
                  placeholder={t(
                    "orgWorkspace.enterpriseEmailDomainsPlaceholder",
                    {
                      defaultValue: "输入域名后按回车，如 acme.com",
                    },
                  )}
                  open={false}
                />
              </Form.Item>
              <Form.Item
                noStyle
                shouldUpdate={(prev, cur) =>
                  prev.allowed_email_domains !== cur.allowed_email_domains
                }
              >
                {({ getFieldValue }) => {
                  const domains: string[] =
                    getFieldValue("allowed_email_domains") || [];
                  const hasDomains = domains.length > 0;
                  return (
                    <Form.Item
                      name="restrict_email_domain_platform_register"
                      label={t(
                        "orgWorkspace.restrictEmailDomainPlatformRegisterLabel",
                        {
                          defaultValue: "禁止企业邮箱域名走平台注册",
                        },
                      )}
                      valuePropName="checked"
                      extra={t(
                        "orgWorkspace.restrictEmailDomainPlatformRegisterTooltip",
                        {
                          defaultValue:
                            "开启后，上述企业邮箱根域名的邮箱将无法通过平台注册页自助注册；未配置域名或关闭此开关时不限制。",
                        },
                      )}
                    >
                      <Switch disabled={!hasDomains} />
                    </Form.Item>
                  );
                }}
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
