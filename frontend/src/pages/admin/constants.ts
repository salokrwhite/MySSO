import type { AdminPageMeta, SettingsTab, SettingsTabKey, SystemSettings } from "./types";
import type { AdminTranslationKey } from "./i18n";

export const defaultSettings: SystemSettings = {
  allow_user_registration: true,
  enable_password_login: true,
  enable_email_otp_login: true,
  enable_passkey_login: true,
  enable_phone_verification: true,
  require_phone_code_for_account_deletion: true,
  org_blocked_email_domains: [],
  enable_qr_login: false,
  app_current_version_code: 1,
  app_current_version_name: "1.0.0",
  app_download_url: "",
  app_force_update: false,
  site_name: "MySSO",
  site_name_en: "MySSO",
  site_browser_title: "",
  site_browser_title_en: "",
  site_logo_data_url: "",
  site_footer_text: "",
  site_icp_record_number: "",
  site_public_security_record_number: "",
  home_page_announcement_enabled: false,
  home_page_announcement_content: "",
  user_center_announcement_enabled: false,
  user_center_announcement_content: "",
  developer_announcement_enabled: false,
  developer_announcement_content: "",
  public_base_url: "",
  frontend_base_url: "",
  oidc_first_party_client_id: "",
  oidc_first_party_client_secret: "",
  oidc_first_party_client_secret_configured: false,
  oidc_first_party_scope: "",
  oidc_auto_approve_client_ids: "",
  oidc_auto_approve_redirect_hosts: "",
  smtp_host: "",
  smtp_port: "587",
  smtp_username: "",
  smtp_password: "",
  smtp_password_configured: false,
  smtp_from: "",
  smtp_force_ssl: false,
  smtp_verification_code_ttl_minutes: 10,
  smtp_verification_code_cooldown_seconds: 60,
  email_verification_code_daily_limit: 0,
  sms_verification_code_daily_limit: 0,
  captcha_enabled: false,
  captcha_mode: 3,
  captcha_ComplexOfNoiseText: 0,
  captcha_ComplexOfNoiseDot: 0,
  captcha_IsShowHollowLine: false,
  captcha_IsShowNoiseDot: true,
  captcha_IsShowNoiseText: false,
  captcha_IsShowSlimeLine: true,
  captcha_IsShowSineLine: false,
  captcha_CaptchaLen: 6,
  captcha_ttl_seconds: 300,
  captcha_image_rate_limit_per_minute: 60,
  captcha_precheck_rate_limit_per_minute: 120,
  captcha_target_rate_limit_per_minute: 20,
  login_code_subject_template: "MySSO 登录验证码",
  login_code_body_template:
    "你好，\n\n你的登录验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n邮箱：{{email}}\n\n如果这不是你的操作，请忽略此邮件。",
  login_code_subject_template_en: "MySSO Login Verification Code",
  login_code_body_template_en:
    "Hello,\n\nYour login verification code is {{code}}. It is valid for {{minutes}} minutes.\n\nEmail: {{email}}\n\nIf this was not you, please ignore this email.",
  register_code_subject_template: "MySSO 注册验证码",
  register_code_body_template:
    "你好，\n\n你的注册验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n邮箱：{{email}}\n国家：{{country}}\n\n如果这不是你的操作，请忽略此邮件。",
  register_code_subject_template_en: "MySSO Registration Verification Code",
  register_code_body_template_en:
    "Hello,\n\nYour registration verification code is {{code}}. It is valid for {{minutes}} minutes.\n\nEmail: {{email}}\nCountry/Region: {{country}}\n\nIf this was not you, please ignore this email.",
  reset_password_code_subject_template: "MySSO 找回密码验证码",
  reset_password_code_body_template:
    "你好，\n\n你正在通过邮箱验证码重置 MySSO 账号密码，验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n邮箱：{{email}}\n\n如果这不是你的操作，请忽略此邮件。",
  reset_password_code_subject_template_en: "MySSO Password Reset Verification Code",
  reset_password_code_body_template_en:
    "Hello,\n\nYou are resetting the password for your MySSO account by email verification code. Your code is {{code}} and it is valid for {{minutes}} minutes.\n\nEmail: {{email}}\n\nIf this was not you, please ignore this email.",
  delete_account_code_subject_template: "MySSO 账号注销验证码",
  delete_account_code_body_template:
    "你好，\n\n你正在申请注销 MySSO 账号，验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n账号邮箱：{{email}}\n\n如果这不是你的操作，请立即检查账号安全。",
  delete_account_code_subject_template_en: "MySSO Account Deletion Verification Code",
  delete_account_code_body_template_en:
    "Hello,\n\nYou are requesting deletion of your MySSO account. Your verification code is {{code}} and it is valid for {{minutes}} minutes.\n\nAccount email: {{email}}\n\nIf this was not you, please review your account security immediately.",
  change_email_code_subject_template: "MySSO 邮箱变更验证码",
  change_email_code_body_template:
    "你好，\n\n你正在修改 MySSO 账号绑定邮箱，验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n新邮箱：{{email}}\n\n如果这不是你的操作，请忽略此邮件。",
  change_email_code_subject_template_en: "MySSO Email Change Verification Code",
  change_email_code_body_template_en:
    "Hello,\n\nYou are changing the email address bound to your MySSO account. Your verification code is {{code}} and it is valid for {{minutes}} minutes.\n\nNew email: {{email}}\n\nIf this was not you, please ignore this email.",
  sms_provider: "disabled",
  sms_template_provider: "disabled",
  sms_api_base: "http://api.smsbao.com/",
  sms_username: "",
  sms_password: "",
  sms_password_configured: false,
  sms_signature: "",
  sms_login_template: "【{{signature}}】你的登录验证码是 {{code}}，{{minutes}} 分钟内有效。",
  sms_register_template: "【{{signature}}】你的验证码是 {{code}}，{{minutes}} 分钟内有效。",
  sms_reset_password_template: "【{{signature}}】你正在重置密码，验证码是 {{code}}，{{minutes}} 分钟内有效。",
  sms_bind_phone_template: "【{{signature}}】你正在绑定手机号，验证码是 {{code}}，{{minutes}} 分钟内有效。",
  sms_delete_account_template: "【{{signature}}】你正在申请注销账号，验证码是 {{code}}，{{minutes}} 分钟内有效。",
  aliyun_sms_access_key_id: "",
  aliyun_sms_access_key_secret: "",
  aliyun_sms_access_key_secret_configured: false,
  aliyun_sms_endpoint: "dypnsapi.aliyuncs.com",
  aliyun_sms_region_id: "cn-hangzhou",
  aliyun_sms_sign_name: "",
  aliyun_sms_login_template_code: "",
  aliyun_sms_register_template_code: "",
  aliyun_sms_reset_template_code: "",
  aliyun_sms_bind_phone_template_code: "",
  aliyun_sms_delete_template_code: "",
  risk_control_enabled: false,
  risk_phone_binding_enabled: false,
  risk_immediate_bind_probability: 50,
  risk_delayed_bind_probability: 50,
  risk_delayed_bind_login_count: 3,
  risk_medium_threshold: 30,
  risk_high_threshold: 60,
  risk_critical_threshold: 80,
  risk_auto_block_threshold: 90,
  risk_max_failed_logins: 5,
  risk_lockout_minutes: 15,
  risk_score_window_days: 30,
  risk_failed_login_score_weight: 5,
  risk_failed_login_score_cap: 30,
  risk_enable_geo_check: true,
  risk_enable_device_check: true,
  risk_enable_behavior_check: true,
  risk_enable_ip_blacklist: true,
  risk_enable_mitigation: true,
  risk_allow_block_step_up: true,
  risk_trusted_device_days: 30,
  risk_mitigation_hours: 72,
  risk_trusted_device_score_discount: 20,
  risk_mitigation_score_discount: 15,
  risk_high_risk_geo_discount: 20,
  risk_new_device_discount: 10,
  risk_ip_change_discount: 8,
  risk_trusted_ips: "[]",
  risk_high_risk_countries: "[]",
  developer_managed_users_search_window_seconds: 10,
  developer_managed_users_search_limit: 5,
  log_auto_cleanup_enabled: true,
  log_audit_retention_days: 180,
  log_org_audit_retention_days: 180,
  log_risk_retention_days: 90,
  log_send_retention_days: 90,
  log_revoked_consent_retention_days: 365,
  log_user_notification_retention_days: 90,
  user_notification_enabled: true,
  user_notification_enabled_types: [
    "org_invitation_received",
    "org_member_removed",
    "org_member_suspended",
    "org_member_enabled",
    "org_creation_approved",
    "org_creation_rejected"
  ],
  redis_enabled: false,
  redis_addr: "127.0.0.1:6379",
  redis_username: "",
  redis_password: "",
  redis_password_configured: false,
  redis_clear_password: false,
  redis_db: 0,
  redis_tls_enabled: false,
  redis_key_prefix: "mysso:",
  redis_runtime_active: false
};

export function getSettingsTabs(t: (key: AdminTranslationKey) => string): SettingsTab[] {
  return [
    { key: "site", label: t("admin.siteInformation") },
    { key: "session", label: t("admin.userSessions") },
    { key: "appVersion", label: t("admin.appVersion") },
    { key: "verification", label: t("admin.verificationCodes") },
    { key: "intl", label: t("admin.internationalization") },
    { key: "sms", label: t("admin.messagingSettings") },
    { key: "media", label: t("admin.announcements") },
    { key: "notifications", label: t("admin.notificationSettings") },
    { key: "addons", label: t("admin.riskControl") },
    { key: "rateLimit", label: t("admin.rateLimiting") },
    { key: "logRetention", label: t("admin.logRetention") },
    { key: "email", label: t("admin.email") },
    { key: "redis", label: t("admin.redisSettingsTab") },
    { key: "scope", label: t("admin.scopeSettings") }
  ];
}

export function getSettingsTabMeta(t: (key: AdminTranslationKey) => string): Record<SettingsTabKey, AdminPageMeta> {
  return {
    site: { title: t("admin.siteInformation"), description: t("admin.configureSiteNameDomainsAnd") },
    session: { title: t("admin.userSessions"), description: t("admin.configureLoginSessionsTimeoutAnd") },
    appVersion: { title: t("admin.appVersion"), description: t("admin.configureTheMinimumMobileApp") },
    verification: { title: t("admin.verificationCodes"), description: t("admin.manageEmailSmsVerificationCode") },
    intl: { title: t("admin.internationalization"), description: t("admin.configureBilingualEmailVerificationTemplates") },
    sms: { title: t("admin.messagingSettings"), description: t("admin.manageSmsProviderAndTemplate") },
    media: { title: t("admin.announcements"), description: t("admin.configureTopAnnouncementsForThe") },
    notifications: { title: t("admin.notificationSettings"), description: t("admin.configureInAppNotificationSwitches") },
    addons: { title: t("admin.riskControl"), description: t("admin.configureLoginRiskScoringThresholds") },
    rateLimit: { title: t("admin.rateLimiting"), description: t("admin.limitShortTermRepeatedCalls") },
    logRetention: { title: t("admin.logRetention"), description: t("admin.configureAutomaticCleanupRetentionDays") },
    email: { title: t("admin.email"), description: t("admin.manageSmtpConnectivitySenderIdentity") },
    redis: { title: t("admin.redisSettingsTab"), description: t("admin.redisSettingsTabDesc") },
    scope: { title: t("admin.scopeSettings"), description: t("admin.manageAvailableScopesWhetherThey") }
  };
}

export function getAdminPageMeta(t: (key: AdminTranslationKey) => string) {
  return {
    dashboard: {
      title: t("admin.dashboard"),
      description: t("admin.viewPlatformOverviewRecentAudits")
    },
    profile: {
      title: t("admin.administratorProfile"),
      description: t("admin.manageTheCurrentAdministratorAccount")
    },
    users: {
      title: t("admin.userManagement"),
      description: t("admin.reviewAccountStatusRolesAnd")
    },
    apps: {
      title: t("admin.applicationManagement"),
      description: t("admin.reviewApplicationsCentrallyAndTrack")
    },
    emailSendLogs: {
      title: t("admin.emailSendLogs"),
      description: t("admin.inspectEmailSendTimeContent")
    },
    phoneSendLogs: {
      title: t("admin.smsSendLogs"),
      description: t("admin.inspectSmsSendTimeContent")
    },
    auditLogs: {
      title: t("admin.auditLogs"),
      description: t("admin.reviewImportantPlatformActionsAnd")
    },
    developerAccessLogs: {
      title: t("admin.developerAccessLogs"),
      description: t("admin.reviewDeveloperSideUserGroup")
    },
    userOperationLogs: {
      title: t("admin.userOperationLogs"),
      description: t("admin.reviewPlatformUserOperations")
    },
    loginHistory: {
      title: t("admin.loginHistory"),
      description: t("admin.reviewPlatformLoginHistory")
    },
    notificationLogs: {
      title: t("admin.notificationLogs"),
      description: t("admin.reviewPlatformNotificationLogs")
    },
    riskLogs: {
      title: t("admin.riskLogs"),
      description: t("admin.reviewComprehensiveRiskScoresAccount")
    },
    settings: {
      title: t("admin.systemSettings"),
      description: t("admin.manageDifferentSystemSectionsWith")
    }
  } satisfies Record<"dashboard" | "profile" | "users" | "apps" | "emailSendLogs" | "phoneSendLogs" | "auditLogs" | "developerAccessLogs" | "userOperationLogs" | "loginHistory" | "notificationLogs" | "riskLogs" | "settings", AdminPageMeta>;
}
