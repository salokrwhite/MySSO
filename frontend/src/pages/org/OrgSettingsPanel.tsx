import { ApartmentOutlined } from "@ant-design/icons";
import { Button, Card, Form, Grid, Input, InputNumber, Spin, Switch, Tabs, Typography, message } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { API_BASE } from "../../api/client";
import { AvatarUploader } from "../../components/AvatarUploader";
import { fetchAndSyncIdentityContext } from "../../identitySession";
import { fetchPublicSettings } from "../../publicSettings";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { OrgDeletionSection } from "./OrgDeletionSection";
import { OrgEmailDomainsSection } from "./OrgEmailDomainsSection";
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
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [searchParams, setSearchParams] = useSearchParams();
  const [messageApi, contextHolder] = message.useMessage();
  const [saving, setSaving] = useState(false);
  const [uploadingAvatar, setUploadingAvatar] = useState(false);
  const [clearingAvatar, setClearingAvatar] = useState(false);
  const [platformLoginSwitches, setPlatformLoginSwitches] = useState({
    password: true,
    magicLink: true,
    passkey: true,
    qrLogin: false,
  });
  const backendOrigin = API_BASE.replace(/\/api$/, "");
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
        key: "email",
        label: t("orgWorkspace.settingsEmailTab"),
        description: t("orgWorkspace.settingsEmailDesc"),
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
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (active) {
          setPlatformLoginSwitches({
            password: settings.enable_password_login !== false,
            magicLink: settings.enable_magic_link_login !== false,
            passkey: settings.enable_passkey_login !== false,
            qrLogin: settings.enable_qr_login === true,
          });
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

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
        enable_magic_link_login:
          organization.settings?.enable_magic_link_login ?? true,
        enable_passkey_login:
          organization.settings?.enable_passkey_login ?? true,
        enable_qr_login:
          organization.settings?.enable_qr_login ?? false,
        restrict_app_login_to_org:
          organization.settings?.restrict_app_login_to_org ?? false,
        password_max_age_days:
          organization.settings?.password_max_age_days ?? 0,
      });
    }
  }, [activeTab, basicForm, securityForm, organization]);

  function handleTabChange(key: string) {
    const next = new URLSearchParams(searchParams);
    next.set("tab", key);
    setSearchParams(next, { replace: true });
  }

  async function handleUploadOrgAvatar(file: File) {
    setUploadingAvatar(true);
    try {
      await orgApi.uploadOrgAvatar(orgId, file);
      messageApi.success(
        t("orgWorkspace.avatarUpdated"),
      );
      await onUpdated();
      void fetchAndSyncIdentityContext({ force: true }).catch(() => undefined);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.avatarUploadFailed")),
      );
    } finally {
      setUploadingAvatar(false);
    }
  }

  async function handleClearOrgAvatar() {
    setClearingAvatar(true);
    try {
      await orgApi.deleteOrgAvatar(orgId);
      messageApi.success(
        t("orgWorkspace.avatarCleared"),
      );
      await onUpdated();
      void fetchAndSyncIdentityContext({ force: true }).catch(() => undefined);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setClearingAvatar(false);
    }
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
          enable_magic_link_login:
            organization?.settings?.enable_magic_link_login ?? true,
          enable_passkey_login:
            organization?.settings?.enable_passkey_login ?? true,
          enable_qr_login:
            organization?.settings?.enable_qr_login ?? false,
          restrict_app_login_to_org:
            organization?.settings?.restrict_app_login_to_org ?? false,
          password_max_age_days:
            organization?.settings?.password_max_age_days ?? 0,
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
    enable_magic_link_login?: boolean;
    enable_passkey_login?: boolean;
    enable_qr_login?: boolean;
    restrict_app_login_to_org?: boolean;
    password_max_age_days?: number;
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
          enable_magic_link_login: Boolean(values.enable_magic_link_login),
          enable_passkey_login: Boolean(values.enable_passkey_login),
          enable_qr_login: Boolean(values.enable_qr_login),
          restrict_app_login_to_org: Boolean(values.restrict_app_login_to_org),
          password_max_age_days: Number(values.password_max_age_days || 0),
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
            <div style={{ marginBottom: 24, maxWidth: 560 }}>
              <Typography.Text strong style={{ display: "block", marginBottom: 4 }}>
                {t("orgWorkspace.orgAvatar")}
              </Typography.Text>
              <Typography.Paragraph type="secondary" style={{ marginBottom: 12 }}>
                {t("orgWorkspace.orgAvatarDesc")}
              </Typography.Paragraph>
              <AvatarUploader
                avatarUrl={resolveSafeImageURL(organization.logo_url, backendOrigin)}
                size={56}
                showEmptyAvatar
                defaultIcon={<ApartmentOutlined />}
                defaultAvatarStyle={{ backgroundColor: "#0f766e", color: "#ffffff" }}
                uploading={uploadingAvatar}
                clearing={clearingAvatar}
                disabled={!canWrite}
                uploadLabel={t("orgWorkspace.uploadAvatar")}
                clearLabel={t("orgWorkspace.clearAvatar")}
                invalidFileMessage={t("profile.cropInvalidFile")}
                onUpload={(file) => void handleUploadOrgAvatar(file)}
                onClear={() => void handleClearOrgAvatar()}
              />
            </div>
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
                <Button type="primary" htmlType="submit" block={isMobile} loading={saving}>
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
                enable_magic_link_login:
                  organization.settings?.enable_magic_link_login ?? true,
                enable_passkey_login:
                  organization.settings?.enable_passkey_login ?? true,
                enable_qr_login:
                  organization.settings?.enable_qr_login ?? false,
                restrict_app_login_to_org:
                  organization.settings?.restrict_app_login_to_org ?? false,
                password_max_age_days:
                  organization.settings?.password_max_age_days ?? 0,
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
                extra={
                  !platformLoginSwitches.password
                    ? t("orgWorkspace.loginMethodDisabledByPlatform")
                    : undefined
                }
              >
                <Switch disabled={!platformLoginSwitches.password} />
              </Form.Item>
              <Form.Item
                name="enable_magic_link_login"
                label={t("orgWorkspace.enableMagicLinkLogin")}
                valuePropName="checked"
                extra={
                  !platformLoginSwitches.magicLink
                    ? t("orgWorkspace.loginMethodDisabledByPlatform")
                    : undefined
                }
              >
                <Switch disabled={!platformLoginSwitches.magicLink} />
              </Form.Item>
              <Form.Item
                name="enable_passkey_login"
                label={t("orgWorkspace.enablePasskeyLogin")}
                valuePropName="checked"
                extra={
                  !platformLoginSwitches.passkey
                    ? t("orgWorkspace.loginMethodDisabledByPlatform")
                    : undefined
                }
              >
                <Switch disabled={!platformLoginSwitches.passkey} />
              </Form.Item>
              <Form.Item
                name="enable_qr_login"
                label={t("orgWorkspace.enableQRLogin")}
                valuePropName="checked"
                extra={
                  !platformLoginSwitches.qrLogin
                    ? t("orgWorkspace.loginMethodDisabledByPlatform")
                    : undefined
                }
              >
                <Switch disabled={!platformLoginSwitches.qrLogin} />
              </Form.Item>
              <Form.Item
                name="restrict_app_login_to_org"
                label={t("orgWorkspace.restrictAppLoginToOrg")}
                valuePropName="checked"
              >
                <Switch />
              </Form.Item>
              <Form.Item
                name="password_max_age_days"
                label={t("orgWorkspace.passwordMaxAgeDays")}
                extra={t("orgWorkspace.passwordMaxAgeDaysDesc")}
                rules={[{ type: "number", min: 0, max: 3650 }]}
              >
                <InputNumber min={0} max={3650} precision={0} style={{ width: isMobile ? "100%" : 200 }} />
              </Form.Item>
              {canWrite ? (
                <Button type="primary" htmlType="submit" block={isMobile} loading={saving}>
                  {t("common.save")}
                </Button>
              ) : null}
            </Form>
          </Card>
        ) : activeTab === "email" ? (
          <Card
            className="settings-panel-card"
            title={t("orgWorkspace.settingsEmailTab")}
          >
            <OrgEmailDomainsSection
              orgId={orgId}
              organization={organization}
              canWrite={canWrite}
              onUpdated={onUpdated}
            />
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
