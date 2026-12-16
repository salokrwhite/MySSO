import { Form, message } from "antd";
import type { FormInstance } from "antd";
import { useCallback, useEffect, useMemo, useState, type Dispatch, type SetStateAction } from "react";
import { API_BASE } from "../../../api/client";
import { mergePublicSettingsCache } from "../../../publicSettings";
import { ALL_COUNTRY_CODES } from "../../../utils/countries";
import { useAdminI18n, type AdminTranslationKey } from "../i18n";
import {
  sendTestEmail as sendTestEmailRequest,
  sendTestSMS as sendTestSMSRequest,
  testRedisConnection as testRedisConnectionRequest,
  updateSystemSettings,
} from "../services/adminApi";
import { convertImageToWebp, uploadSiteLogo } from "../utils/imageConverter";
import type { SettingsTabKey, SystemSettings } from "../types";

export function useSystemSettings(
  sessionToken: string,
  settings: SystemSettings,
  setSettings: Dispatch<SetStateAction<SystemSettings>>,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  pageType: string,
  activeSettingsTab: SettingsTabKey
) {
  const { t } = useAdminI18n();
  const backendOrigin = useMemo(() => API_BASE.replace(/\/api$/, ""), []);
  const [messageApi, contextHolder] = message.useMessage();
  const [savingSettings, setSavingSettings] = useState(false);
  const [testingEmail, setTestingEmail] = useState(false);
  const [testingSMS, setTestingSMS] = useState(false);
  const [testingRedis, setTestingRedis] = useState(false);
  const [testEmail, setTestEmail] = useState("");
  const [testSMSProvider, setTestSMSProvider] = useState(settings.sms_provider || "disabled");
  const [testSMSPhone, setTestSMSPhone] = useState("");
  const [testSMSContent, setTestSMSContent] = useState(() => t("admin.defaultTestSmsContent"));
  const [siteForm] = Form.useForm<SystemSettings>();
  const [smtpForm] = Form.useForm<SystemSettings>();
  const [verificationForm] = Form.useForm<SystemSettings>();
  const [intlForm] = Form.useForm<SystemSettings>();
  const [sessionForm] = Form.useForm<SystemSettings>();
  const [appVersionForm] = Form.useForm<SystemSettings>();
  const [smsForm] = Form.useForm<SystemSettings>();
  const [announcementForm] = Form.useForm<SystemSettings>();
  const [riskForm] = Form.useForm<SystemSettings>();
  const [rateLimitForm] = Form.useForm<SystemSettings>();
  const [logRetentionForm] = Form.useForm<SystemSettings>();
  const [notificationForm] = Form.useForm<SystemSettings>();
  const [redisForm] = Form.useForm<SystemSettings>();

  const siteLogoFieldValue = Form.useWatch("site_logo_data_url", siteForm);
  const smsProviderFieldValue = Form.useWatch("sms_provider", smsForm);
  const smsTemplateProviderFieldValue = Form.useWatch("sms_template_provider", smsForm);

  const handleValidationError = useCallback(
    (form: FormInstance<SystemSettings>, err: unknown) => {
      const firstError = (err as { errorFields?: Array<{ name: (string | number)[]; errors?: string[] }> })?.errorFields?.[0];
      if (!firstError) {
        return;
      }
      form.scrollToField(firstError.name, { behavior: "smooth", block: "center" });
      const firstMessage = firstError.errors?.[0];
      if (firstMessage) {
        messageApi.error(firstMessage);
      }
    },
    [messageApi]
  );

  useEffect(() => {
    setTestSMSProvider(settings.sms_provider || "disabled");
  }, [settings.sms_provider]);

  useEffect(() => {
    if (pageType !== "settings") {
      return;
    }
    if (activeSettingsTab === "site") {
      siteForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "session") {
      sessionForm.setFieldsValue({
        ...settings,
        allowed_countries:
          Array.isArray(settings.allowed_countries) && settings.allowed_countries.length > 0
            ? settings.allowed_countries
            : [...ALL_COUNTRY_CODES],
      });
      return;
    }
    if (activeSettingsTab === "appVersion") {
      appVersionForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "email") {
      smtpForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "sms") {
      smsForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "media") {
      announcementForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "addons") {
      riskForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "rateLimit") {
      rateLimitForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "logRetention") {
      logRetentionForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "notifications") {
      notificationForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "redis") {
      redisForm.setFieldsValue({
        ...settings,
        redis_password: "",
        redis_clear_password: false,
      });
      return;
    }
    if (activeSettingsTab === "verification") {
      verificationForm.setFieldsValue(settings);
      return;
    }
    if (activeSettingsTab === "intl") {
      intlForm.setFieldsValue(settings);
      return;
    }
  }, [activeSettingsTab, announcementForm, appVersionForm, intlForm, logRetentionForm, notificationForm, pageType, rateLimitForm, redisForm, riskForm, settings, siteForm, smtpForm, verificationForm, sessionForm, smsForm]);

  const saveSystemSettings = useCallback(
    async (values: Partial<SystemSettings>, successKey: AdminTranslationKey) => {
      setSavingSettings(true);
      setError(undefined);
      try {
        const nextSettings = { ...settings, ...values };
        await updateSystemSettings(sessionToken, nextSettings);
        const sanitizedSettings = {
          ...nextSettings,
          oidc_first_party_client_secret: "",
          oidc_first_party_client_secret_configured:
            settings.oidc_first_party_client_secret_configured || Boolean(nextSettings.oidc_first_party_client_secret),
          smtp_password: "",
          smtp_password_configured: settings.smtp_password_configured || Boolean(nextSettings.smtp_password),
          sms_password: "",
          sms_password_configured: settings.sms_password_configured || Boolean(nextSettings.sms_password),
          aliyun_sms_access_key_secret: "",
          aliyun_sms_access_key_secret_configured:
            settings.aliyun_sms_access_key_secret_configured || Boolean(nextSettings.aliyun_sms_access_key_secret),
          redis_password: "",
          redis_clear_password: false,
          redis_password_configured: nextSettings.redis_clear_password
            ? false
            : settings.redis_password_configured || Boolean(nextSettings.redis_password),
        };
        setSettings(sanitizedSettings);
        localStorage.setItem("site_name", nextSettings.site_name);
        localStorage.setItem("site_name_en", nextSettings.site_name_en || "");
        localStorage.setItem("site_browser_title", nextSettings.site_browser_title || "");
        localStorage.setItem("site_browser_title_en", nextSettings.site_browser_title_en || "");
        localStorage.setItem("site_logo_data_url", nextSettings.site_logo_data_url || "");
        localStorage.setItem("site_footer_text", nextSettings.site_footer_text || "");
        localStorage.setItem("site_icp_record_number", nextSettings.site_icp_record_number || "");
        localStorage.setItem("site_public_security_record_number", nextSettings.site_public_security_record_number || "");
        window.dispatchEvent(
          new CustomEvent("site-name-updated", {
            detail: {
              siteName: nextSettings.site_name,
              siteNameEn: nextSettings.site_name_en || "",
              siteBrowserTitle: nextSettings.site_browser_title || "",
              siteBrowserTitleEn: nextSettings.site_browser_title_en || "",
              siteLogoDataUrl: nextSettings.site_logo_data_url || "",
              siteFooterText: nextSettings.site_footer_text || "",
              siteICPRecordNumber: nextSettings.site_icp_record_number || "",
              sitePublicSecurityRecordNumber: nextSettings.site_public_security_record_number || ""
            }
          })
        );
        messageApi.success(t(successKey));
        await reload();
      } catch (err) {
        messageApi.error(err instanceof Error ? err.message : t("admin.saveFailed"));
        setError(err instanceof Error ? err.message : t("admin.saveFailed"));
      } finally {
        setSavingSettings(false);
      }
    },
    [messageApi, reload, sessionToken, setError, setSettings, settings, t]
  );

  const saveEmailSettings = useCallback(async () => {
    const values = await smtpForm.validateFields([
      "smtp_host",
      "smtp_port",
      "smtp_username",
      "smtp_password",
      "smtp_from",
      "smtp_force_ssl",
      "smtp_verification_code_ttl_minutes"
    ]);
    await saveSystemSettings(values, "admin.emailSettingsSaved");
  }, [saveSystemSettings, smtpForm]);

  const saveSiteSettings = useCallback(async () => {
    try {
      const values = await siteForm.validateFields([
        "site_name",
        "site_name_en",
        "site_browser_title",
        "site_browser_title_en",
        "site_logo_data_url",
        "site_footer_text",
        "site_icp_record_number",
        "site_public_security_record_number",
        "public_base_url",
        "frontend_base_url",
        "oidc_first_party_client_id",
        "oidc_first_party_client_secret",
        "oidc_first_party_scope",
        "oidc_auto_approve_client_ids",
        "oidc_auto_approve_redirect_hosts"
      ]);
      await saveSystemSettings(values, "admin.siteSettingsSaved");
    } catch (err) {
      handleValidationError(siteForm, err);
    }
  }, [handleValidationError, saveSystemSettings, siteForm]);

  const saveVerificationSettings = useCallback(async () => {
    const values = await verificationForm.validateFields([
      "smtp_verification_code_ttl_minutes",
      "smtp_verification_code_cooldown_seconds",
      "captcha_enabled",
      "captcha_mode",
      "captcha_ComplexOfNoiseText",
      "captcha_ComplexOfNoiseDot",
      "captcha_IsShowHollowLine",
      "captcha_IsShowNoiseDot",
      "captcha_IsShowNoiseText",
      "captcha_IsShowSlimeLine",
      "captcha_IsShowSineLine",
      "captcha_CaptchaLen",
      "captcha_ttl_seconds"
    ]);
    await saveSystemSettings(values, "admin.verificationPolicySaved");
  }, [saveSystemSettings, verificationForm]);

  const saveIntlSettings = useCallback(async () => {
    const values = await intlForm.validateFields([
      "login_code_subject_template",
      "login_code_body_template",
      "login_code_subject_template_en",
      "login_code_body_template_en",
      "register_code_subject_template",
      "register_code_body_template",
      "register_code_subject_template_en",
      "register_code_body_template_en",
      "reset_password_code_subject_template",
      "reset_password_code_body_template",
      "reset_password_code_subject_template_en",
      "reset_password_code_body_template_en",
      "delete_account_code_subject_template",
      "delete_account_code_body_template",
      "delete_account_code_subject_template_en",
      "delete_account_code_body_template_en",
      "change_email_code_subject_template",
      "change_email_code_body_template",
      "change_email_code_subject_template_en",
      "change_email_code_body_template_en",
      "magic_link_subject_template",
      "magic_link_body_template",
      "magic_link_subject_template_en",
      "magic_link_body_template_en"
    ]);
    await saveSystemSettings(values, "admin.internationalizationSettingsSaved");
  }, [intlForm, saveSystemSettings]);

  const saveSMSSettings = useCallback(async () => {
    const values = await smsForm.validateFields();
    await saveSystemSettings(values, "admin.messagingSettingsSaved");
  }, [saveSystemSettings, smsForm]);

  const saveSessionSettings = useCallback(async () => {
    const values = await sessionForm.validateFields([
      "allow_user_registration",
      "enable_password_login",
      "password_min_length",
      "password_max_length",
      "password_require_uppercase",
      "password_require_lowercase",
      "password_require_digit",
      "password_require_special",
      "password_forbid_email_substring",
      "password_history_count",
      "password_max_age_days",
      "enable_email_otp_login",
      "enable_magic_link_login",
      "magic_link_ttl_minutes",
      "enable_passkey_login",
      "enable_totp_mfa",
      "enable_phone_verification",
      "org_blocked_email_domains",
      "allowed_countries",
      "enable_qr_login",
    ]);
    if (
      !values.enable_password_login &&
      !values.enable_email_otp_login &&
      !values.enable_magic_link_login &&
      !values.enable_passkey_login &&
      !values.enable_phone_verification &&
      !values.enable_qr_login
    ) {
      messageApi.error(t("admin.atLeastOneLoginMethod"));
      return;
    }
    await saveSystemSettings(values, "admin.userSessionSettingsSaved");
    mergePublicSettingsCache({
      allow_user_registration: values.allow_user_registration,
      enable_password_login: values.enable_password_login,
      password_min_length: values.password_min_length,
      password_max_length: values.password_max_length,
      password_require_uppercase: values.password_require_uppercase,
      password_require_lowercase: values.password_require_lowercase,
      password_require_digit: values.password_require_digit,
      password_require_special: values.password_require_special,
      password_forbid_email_substring: values.password_forbid_email_substring,
      enable_email_otp_login: values.enable_email_otp_login,
      enable_magic_link_login: values.enable_magic_link_login,
      magic_link_ttl_minutes: values.magic_link_ttl_minutes,
      enable_passkey_login: values.enable_passkey_login,
      enable_totp_mfa: values.enable_totp_mfa,
      enable_phone_verification: values.enable_phone_verification,
      enable_qr_login: values.enable_qr_login,
      ...(Array.isArray(values.allowed_countries) ? { allowed_countries: values.allowed_countries } : {}),
    });
  }, [messageApi, saveSystemSettings, sessionForm, t]);

  const saveAppVersionSettings = useCallback(async () => {
    try {
      const values = await appVersionForm.validateFields(["app_current_version_code", "app_current_version_name", "app_download_url", "app_force_update"]);
      await saveSystemSettings(values, "admin.appVersionSettingsSaved");
    } catch (err) {
      handleValidationError(appVersionForm, err);
    }
  }, [appVersionForm, handleValidationError, saveSystemSettings]);

  const saveAnnouncementSettings = useCallback(async () => {
    const values = await announcementForm.validateFields([
      "user_center_announcement_enabled",
      "user_center_announcement_content",
      "developer_announcement_enabled",
      "developer_announcement_content"
    ]);
    await saveSystemSettings(values, "admin.announcementSettingsSaved");
  }, [announcementForm, saveSystemSettings]);

  const saveRiskSettings = useCallback(async () => {
    const values = await riskForm.validateFields([
      "risk_control_enabled",
      "risk_medium_threshold",
      "risk_high_threshold",
      "risk_critical_threshold",
      "risk_auto_block_threshold",
      "risk_max_failed_logins",
      "risk_lockout_minutes",
      "risk_enable_geo_check",
      "risk_enable_device_check",
      "risk_enable_behavior_check",
      "risk_enable_ip_blacklist",
      "risk_enable_mitigation",
      "risk_allow_block_step_up",
      "risk_trusted_device_days",
      "risk_mitigation_hours",
      "risk_trusted_ips",
      "risk_high_risk_countries"
    ]);
    await saveSystemSettings(values, "admin.riskControlSettingsSaved");
  }, [riskForm, saveSystemSettings]);

  const saveRateLimitSettings = useCallback(async () => {
    const values = await rateLimitForm.validateFields([
      "developer_managed_users_search_window_seconds",
      "developer_managed_users_search_limit",
      "email_verification_code_daily_limit",
      "sms_verification_code_daily_limit",
      "captcha_image_rate_limit_per_minute",
      "captcha_precheck_rate_limit_per_minute",
      "captcha_target_rate_limit_per_minute"
    ]);
    await saveSystemSettings(values, "admin.rateLimitingSettingsSaved");
  }, [rateLimitForm, saveSystemSettings]);

  const saveLogRetentionSettings = useCallback(async () => {
    const values = await logRetentionForm.validateFields([
      "log_auto_cleanup_enabled",
      "log_audit_retention_days",
      "log_org_audit_retention_days",
      "log_risk_retention_days",
      "log_send_retention_days",
      "log_revoked_consent_retention_days",
      "log_user_notification_retention_days"
    ]);
    await saveSystemSettings(values, "admin.logRetentionPolicySaved");
  }, [logRetentionForm, saveSystemSettings]);

  const saveNotificationSettings = useCallback(async () => {
    const values = await notificationForm.validateFields([
      "user_notification_enabled",
      "user_notification_enabled_types"
    ]);
    await saveSystemSettings(values, "admin.notificationSettingsSaved");
  }, [notificationForm, saveSystemSettings]);

  const saveRedisSettings = useCallback(async () => {
    const values = await redisForm.validateFields([
      "redis_enabled",
      "redis_addr",
      "redis_username",
      "redis_password",
      "redis_clear_password",
      "redis_db",
      "redis_tls_enabled",
      "redis_key_prefix",
    ]);
    await saveSystemSettings(values, "admin.redisSettingsSaved");
  }, [redisForm, saveSystemSettings]);

  const handleSiteLogoUpload = useCallback(
    async (file: File) => {
      setError(undefined);
      try {
        const dataUrl = await convertImageToWebp(file);
        const fileUrl = await uploadSiteLogo(dataUrl, sessionToken);
        siteForm.setFieldValue("site_logo_data_url", fileUrl);
        setSettings((current) => ({ ...current, site_logo_data_url: fileUrl }));
        messageApi.success(t("admin.theIconHasBeenConverted"));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToProcessIcon"));
      }
    },
    [messageApi, sessionToken, setError, setSettings, siteForm, t]
  );

  const clearSiteLogo = useCallback(() => {
    siteForm.setFieldValue("site_logo_data_url", "");
    setSettings((current) => ({ ...current, site_logo_data_url: "" }));
  }, [setSettings, siteForm]);

  const sendTestEmail = useCallback(async () => {
    setTestingEmail(true);
    setError(undefined);
    try {
      await sendTestEmailRequest(sessionToken, testEmail);
      messageApi.success(t("admin.testEmailSent"));
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.testEmailSendFailed"));
    } finally {
      setTestingEmail(false);
    }
  }, [messageApi, sessionToken, setError, t, testEmail]);

  const sendTestSMS = useCallback(async () => {
    setTestingSMS(true);
    setError(undefined);
    try {
      await sendTestSMSRequest(sessionToken, testSMSProvider, testSMSPhone, testSMSContent);
      messageApi.success(t("admin.testSmsSent"));
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.testSmsFailed"));
    } finally {
      setTestingSMS(false);
    }
  }, [messageApi, sessionToken, setError, t, testSMSContent, testSMSPhone, testSMSProvider]);

  const testRedis = useCallback(async () => {
    setTestingRedis(true);
    setError(undefined);
    try {
      const values = await redisForm.validateFields([
        "redis_addr",
        "redis_username",
        "redis_password",
        "redis_clear_password",
        "redis_db",
        "redis_tls_enabled",
        "redis_key_prefix",
      ]);
      const res = await testRedisConnectionRequest(sessionToken, {
        redis_addr: values.redis_addr || "",
        redis_username: values.redis_username || "",
        redis_password: values.redis_password || "",
        redis_clear_password: Boolean(values.redis_clear_password),
        redis_db: typeof values.redis_db === "number" ? values.redis_db : 0,
        redis_tls_enabled: Boolean(values.redis_tls_enabled),
        redis_key_prefix: values.redis_key_prefix || "mysso:",
      });
      messageApi.success(t("admin.redisTestSuccess", { ms: res.latency_ms }));
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.redisTestFailed"));
    } finally {
      setTestingRedis(false);
    }
  }, [messageApi, redisForm, sessionToken, setError, t]);

  return {
    backendOrigin,
    contextHolder,
    messageApi,
    savingSettings,
    testingEmail,
    testingSMS,
    testingRedis,
    testEmail,
    setTestEmail,
    testSMSProvider,
    setTestSMSProvider,
    testSMSPhone,
    setTestSMSPhone,
    testSMSContent,
    setTestSMSContent,
    siteForm,
    smtpForm,
    verificationForm,
    intlForm,
    sessionForm,
    appVersionForm,
    smsForm,
    announcementForm,
    riskForm,
    rateLimitForm,
    logRetentionForm,
    notificationForm,
    redisForm,
    siteLogoFieldValue,
    smsProviderFieldValue,
    smsTemplateProviderFieldValue,
    saveEmailSettings,
    saveSiteSettings,
    saveVerificationSettings,
    saveIntlSettings,
    saveSMSSettings,
    saveSessionSettings,
    saveAppVersionSettings,
    saveAnnouncementSettings,
    saveRiskSettings,
    saveRateLimitSettings,
    saveLogRetentionSettings,
    saveNotificationSettings,
    saveRedisSettings,
    handleSiteLogoUpload,
    clearSiteLogo,
    sendTestEmail,
    sendTestSMS,
    testRedis
  };
}
