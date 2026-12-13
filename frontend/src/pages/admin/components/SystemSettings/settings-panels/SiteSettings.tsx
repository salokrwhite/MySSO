import { Button, Form, Input } from "antd";
import type { FormInstance } from "antd";
import { useAdminI18n } from "../../../i18n";
import type { SystemSettings } from "../../../types";
import { ImageUploadPreview } from "../../common/ImageUploadPreview";
import { SettingsCard } from "../../common/SettingsCard";

type SiteSettingsProps = {
  form: FormInstance<SystemSettings>;
  initialValues: SystemSettings;
  siteLogoFieldValue?: string;
  backendOrigin: string;
  saving: boolean;
  onSave: () => void;
  onUpload: (file: File) => void;
  onClearLogo: () => void;
};

export function SiteSettings({
  form,
  initialValues,
  siteLogoFieldValue,
  backendOrigin,
  saving,
  onSave,
  onUpload,
  onClearLogo
}: SiteSettingsProps) {
  const { t } = useAdminI18n();

  return (
    <SettingsCard title={t("admin.siteInformation")}>
      <Form form={form} layout="vertical" initialValues={initialValues}>
        <Form.Item
          label={t("admin.siteNameChinese")}
          name="site_name"
          rules={[{ required: true, message: t("admin.pleaseEnterTheSiteName") }]}
          extra={t("admin.thisNameIsShownWhen")}
        >
          <Input placeholder={t("admin.forExampleUnifiedAuthenticationCenter")} />
        </Form.Item>
        <Form.Item
          label={t("admin.siteNameEnglish")}
          name="site_name_en"
          rules={[{ required: true, message: t("admin.pleaseEnterTheEnglishSite") }]}
          extra={t("admin.thisNameIsShownFor")}
        >
          <Input placeholder={t("admin.forExampleMysso")} />
        </Form.Item>
        <Form.Item
          label={t("admin.browserTabTitleChinese")}
          name="site_browser_title"
          extra={t("admin.thisTabTitleIsShown")}
        >
          <Input placeholder={t("admin.forExampleUnifiedAuthenticationCenter")} />
        </Form.Item>
        <Form.Item
          label={t("admin.browserTabTitleEnglish")}
          name="site_browser_title_en"
          extra={t("admin.thisTabTitleIsShownForAllNon")}
        >
          <Input placeholder={t("admin.forExampleMyssoConsole")} />
        </Form.Item>
        <Form.Item
          label={t("admin.icpRecordNumber")}
          name="site_icp_record_number"
          extra={t("admin.afterSavingItWillBe")}
        >
          <Input placeholder={t("admin.forExampleJingIcpNo")} />
        </Form.Item>
        <Form.Item
          label={t("admin.authPageFooterText")}
          name="site_footer_text"
          extra={t("admin.multilineInputIsSupportedAfter")}
        >
          <Input.TextArea rows={4} placeholder={t("admin.forExampleCopyrightUnifiedAuthentication")} />
        </Form.Item>
        <Form.Item
          label={t("admin.publicSecurityRecordNumber")}
          name="site_public_security_record_number"
          extra={t("admin.forExampleZhePublicSecurity")}
        >
          <Input placeholder={t("admin.forExampleZhePublicSecurityNo33021202002887")} />
        </Form.Item>
        <Form.Item label={t("admin.applicationIcon")} extra={t("admin.afterUploadItWillBe")}>
          <ImageUploadPreview
            value={siteLogoFieldValue}
            backendOrigin={backendOrigin}
            onUpload={onUpload}
            onClear={onClearLogo}
          />
        </Form.Item>
        <Form.Item
          label={t("admin.authServicePublicUrl")}
          name="public_base_url"
          rules={[{ required: true, message: t("admin.pleaseEnterTheAuthService") }]}
          extra={t("admin.usedForOidcIssuerWebauthn")}
        >
          <Input placeholder={t("admin.exampleUrl")} />
        </Form.Item>
        <Form.Item
          label={t("admin.unifiedAuthClientId")}
          name="oidc_first_party_client_id"
          rules={[{ required: true, message: t("admin.pleaseEnterTheUnifiedAuth") }]}
          extra={t("admin.usedByTheSiteS")}
        >
          <Input placeholder={t("admin.forExampleDemoClient")} />
        </Form.Item>
        <Form.Item
          label={t("admin.unifiedAuthClientSecret")}
          name="oidc_first_party_client_secret"
          extra={
            initialValues.oidc_first_party_client_secret_configured
              ? t("admin.onlyUsedByTheSite")
              : t("admin.onlyUsedByTheSiteSOwnFirst")
          }
        >
          <Input.Password
            placeholder={initialValues.oidc_first_party_client_secret_configured ? t("admin.leaveEmptyToKeepThe") : t("admin.forExampleDemoSecret")}
          />
        </Form.Item>
        <Form.Item
          label={t("admin.unifiedAuthScope")}
          name="oidc_first_party_scope"
          rules={[{ required: true, message: t("admin.pleaseEnterTheUnifiedAuthScope") }]}
          extra={t("admin.separateMultipleScopesWithSpaces")}
        >
          <Input placeholder="openid profile email gateway.read" />
        </Form.Item>
        <Form.Item
          label={t("admin.frontendPortalUrl")}
          name="frontend_base_url"
          rules={[{ required: true, message: t("admin.pleaseEnterTheFrontendPortal") }]}
          extra={t("admin.usedToGenerateFirstParty")}
        >
          <Input placeholder={t("admin.forExampleUrl")} />
        </Form.Item>
        <Form.Item
          label={t("admin.autoApproveClientIdAllowlist")}
          name="oidc_auto_approve_client_ids"
          extra={t("admin.matchedClientsAreGrantedDirectly")}
        >
          <Input.TextArea rows={4} placeholder={t("admin.forExamplePortalWebAdmin")} />
        </Form.Item>
        <Form.Item
          label={t("admin.autoApproveRedirectHostAllowlist")}
          name="oidc_auto_approve_redirect_hosts"
          extra={t("admin.matchedRedirectUriHostnamesAre")}
        >
          <Input.TextArea rows={4} placeholder={t("admin.forExampleLocalhostAppExample")} />
        </Form.Item>
        <Button type="primary" onClick={onSave} loading={saving}>
          {t("admin.saveSiteInformation")}
        </Button>
      </Form>
    </SettingsCard>
  );
}
