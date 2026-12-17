const ACTION_KEY_MAP: Record<string, string> = {
  "admin.user.create": "log.action.admin.user.create",
  "admin.user.update": "log.action.admin.user.update",
  "admin.user.delete": "log.action.admin.user.delete",
  "admin.user.freeze": "log.action.admin.user.freeze",
  "admin.user.unfreeze": "log.action.admin.user.unfreeze",
  "admin.user.announcement.update": "log.action.admin.user.announcement.update",
  "admin.user.mfa.disable": "log.action.admin.user.mfa.disable",
  "admin.user.security_policy.update": "log.action.admin.user.security_policy.update",
  "admin.user_operation_log.delete": "log.action.admin.user_operation_log.delete",
  "admin.app.create": "log.action.admin.app.create",
  "admin.app.update": "log.action.admin.app.update",
  "admin.app.delete": "log.action.admin.app.delete",
  "admin.app.approve": "log.action.admin.app.approve",
  "admin.app.reject": "log.action.admin.app.reject",
  "admin.app.disable": "log.action.admin.app.disable",
  "admin.app.enable": "log.action.admin.app.enable",
  "admin.app.create_secret": "log.action.admin.app.create_secret",
  "admin.app.reset_secret": "log.action.admin.app.reset_secret",
  "admin.app.access_control.update": "log.action.admin.app.access_control.update",
  "admin.app_audit_log.delete": "log.action.admin.app_audit_log.delete",
  "admin.scope.create": "log.action.admin.scope.create",
  "admin.scope.update": "log.action.admin.scope.update",
  "admin.scope.delete": "log.action.admin.scope.delete",
  "admin.settings.update": "log.action.admin.settings.update",
  "admin.audit_log.batch_delete": "log.action.admin.audit_log.batch_delete",
  "admin.audit_log.delete_all": "log.action.admin.audit_log.delete_all",
  "admin.email_send_log.batch_delete": "log.action.admin.email_send_log.batch_delete",
  "admin.email_send_log.delete_all": "log.action.admin.email_send_log.delete_all",
  "admin.phone_send_log.batch_delete": "log.action.admin.phone_send_log.batch_delete",
  "admin.phone_send_log.delete_all": "log.action.admin.phone_send_log.delete_all",
  "admin.developer_access_log.batch_delete": "log.action.admin.developer_access_log.batch_delete",
  "admin.org_audit_log.delete_all": "log.action.admin.org_audit_log.delete_all",
  "admin.login_history.batch_delete": "log.action.admin.login_history.batch_delete",
  "admin.login_history.delete_all": "log.action.admin.login_history.delete_all",
  "admin.user_notification.batch_delete": "log.action.admin.user_notification.batch_delete",
  "admin.user_notification.delete_all": "log.action.admin.user_notification.delete_all",
  "admin.user_operation_log.batch_delete": "log.action.admin.user_operation_log.batch_delete",
  "admin.user_operation_log.delete_all": "log.action.admin.user_operation_log.delete_all",
  "admin.gateway_config.update": "log.action.admin.gateway_config.update",
  "admin.gateway_config.rotate_secret": "log.action.admin.gateway_config.rotate_secret",
  "admin.gateway_policy.upsert": "log.action.admin.gateway_policy.upsert",
  "admin.gateway_policy.delete": "log.action.admin.gateway_policy.delete",
  "admin.org.create": "log.action.admin.org.create",
  "admin.org.update": "log.action.admin.org.update",
  "admin.org.delete": "log.action.admin.org.delete",
  "admin.org_creation_application.review": "log.action.admin.org_creation_application.review",
  "admin.org_creation_application.delete": "log.action.admin.org_creation_application.delete",
  "admin.role.create": "log.action.admin.role.create",
  "admin.role.update": "log.action.admin.role.update",
  "admin.role.delete": "log.action.admin.role.delete",
  "admin.role_binding.create": "log.action.admin.role_binding.create",
  "admin.role_binding.delete": "log.action.admin.role_binding.delete",
  "admin.user.roles.update": "log.action.admin.user.roles.update",
  "admin.passkey.login_challenge.batch_delete": "log.action.admin.passkey.login_challenge.batch_delete",
  "admin.passkey.passkeys.batch_delete": "log.action.admin.passkey.passkeys.batch_delete",
  "admin.passkey.registration_challenge.batch_delete": "log.action.admin.passkey.registration_challenge.batch_delete",
  "admin.passkey.usage_log.batch_delete": "log.action.admin.passkey.usage_log.batch_delete",
  "admin.risk.events.delete": "log.action.admin.risk.events.delete",
  "admin.risk.profile.clear": "log.action.admin.risk.profile.clear",
  "admin.risk.profile.false_positive": "log.action.admin.risk.profile.false_positive",
  "admin.risk.ip_blacklist.add": "log.action.admin.risk.ip_blacklist.add",
  "admin.risk.ip_blacklist.remove": "log.action.admin.risk.ip_blacklist.remove",
  "developer.app.create": "log.action.developer.app.create",
  "developer.app.update": "log.action.developer.app.update",
  "developer.app.delete": "log.action.developer.app.delete",
  "developer.app.submit_review": "log.action.developer.app.submit_review",
  "developer.app.rotate_secret": "log.action.developer.app.rotate_secret",
  "developer.app.create_secret": "log.action.developer.app.create_secret",
  "developer.app.reset_secret": "log.action.developer.app.reset_secret",
  "developer.app.group_bindings.update": "log.action.developer.app.group_bindings.update",
  "developer.app.user_ban.create": "log.action.developer.app_user_ban.create",
  "developer.app.user_ban.delete": "log.action.developer.app_user_ban.remove",
  "developer.app_user_ban.create": "log.action.developer.app_user_ban.create",
  "developer.app_user_ban.remove": "log.action.developer.app_user_ban.remove",
  "developer.group.create": "log.action.developer.group.create",
  "developer.group.update": "log.action.developer.group.update",
  "developer.group.delete": "log.action.developer.group.delete",
  "developer.group.member.add": "log.action.developer.group.member.add",
  "developer.group.member.remove": "log.action.developer.group.member.remove",
  "developer.app_access_rule.update": "log.action.developer.app_access_rule.update",
  "developer.user.groups.update": "log.action.developer.user.groups.update",
  "developer.user.groups.batch_update": "log.action.developer.user.groups.batch_update",
  "oauth.authorize": "log.action.oauth.authorize",
  "oauth.token": "log.action.oauth.token",
  "oauth.logout": "log.action.oauth.logout",
  "oauth.consent.grant": "log.action.oauth.consent.grant",
  "oauth.consent.revoke": "log.action.oauth.consent.revoke",
  "oauth.refresh_token.reuse_detected": "log.action.oauth.refresh_token.reuse_detected",
  "auth.logout": "log.action.auth.logout",
  "auth.password_login.failed": "log.action.auth.password_login.failed",
  "auth.email_otp_login.failed": "log.action.auth.email_otp_login.failed",
  "auth.sms_otp_login.failed": "log.action.auth.sms_otp_login.failed",
  "auth.mfa_login.failed": "log.action.auth.mfa_login.failed",
  "auth.mfa_resend.sent": "log.action.auth.mfa_resend.sent",
  "auth.magic_link.send": "log.action.auth.magic_link.send",
  "auth.magic_link.approve": "log.action.auth.magic_link.approve",
  "auth.magic_link.reject": "log.action.auth.magic_link.reject",
  "auth.magic_link.login": "log.action.auth.magic_link.login",
  "auth.magic_link_verify.failed": "log.action.auth.magic_link_verify.failed",
  "user.login": "log.action.user.login",
  "user.register": "log.action.user.register",
  "user.email.verify": "log.action.user.email.verify",
  "user.qr_login.confirm": "log.action.user.qr_login.confirm",
  "user.account.deletion_requested": "log.action.user.account.deletion_requested",
  "user.account.deletion_cancelled": "log.action.user.account.deletion_cancelled",
  "user.passkey.create": "log.action.user.passkey.create",
  "user.passkey.delete": "log.action.user.passkey.delete",
  "user.password.reset_by_email": "log.action.user.password.reset_by_email",
  "user.privacy.export_data": "log.action.user.privacy.export_data",
  "user.profile.update_avatar": "log.action.user.profile.update_avatar",
  "user.profile.update_display_name": "log.action.user.profile.update_display_name",
  "user.profile.update_email": "log.action.user.profile.update_email",
  "user.profile.update_gender": "log.action.user.profile.update_gender",
  "user.profile.update_mfa": "log.action.user.profile.update_mfa",
  "user.mfa.totp.setup_initiated": "log.action.user.mfa.totp.setup_initiated",
  "user.mfa.recovery_codes.regenerate": "log.action.user.mfa.recovery_codes.regenerate",
  "user.mfa.recovery_code.used": "log.action.user.mfa.recovery_code.used",
  "user.profile.update_password": "log.action.user.profile.update_password",
  "user.profile.update_phone": "log.action.user.profile.update_phone",
  "user.profile.update_preferred_locale": "log.action.user.profile.update_preferred_locale",
  "user.risk.phone_binding_required": "log.action.user.risk.phone_binding_required",
  "user.risk.phone_bound": "log.action.user.risk.phone_bound",
  "user.security_policy.force_mfa_enrollment_completed": "log.action.user.security_policy.force_mfa_enrollment_completed",
  "user.security_policy.force_password_change_completed": "log.action.user.security_policy.force_password_change_completed",
  "risk.login_assessment_error": "log.action.risk.login_assessment_error",
  "risk.admin_step_up_unavailable": "log.action.risk.admin_step_up_unavailable",
  "org.create": "log.action.org.create",
  "org.creation_application.submit": "log.action.org.creation_application.submit",
  "org.settings.update": "log.action.org.settings.update",
  "org.email_domains.add": "log.action.org.email_domains.add",
  "org.email_domains.verify": "log.action.org.email_domains.verify",
  "org.email_domains.delete": "log.action.org.email_domains.delete",
  "org.email_domains.update": "log.action.org.email_domains.update",
  "org.email_domains.admin_update": "log.action.org.email_domains.admin_update",
  "org.email_domains.admin_unbind": "log.action.org.email_domains.admin_unbind",
  "admin.org_email_domains.update": "log.action.admin.org_email_domains.update",
  "admin.org_email_domains.unbind": "log.action.admin.org_email_domains.unbind",
  "org.deletion.request": "log.action.org.deletion.request",
  "org.deletion.cancel": "log.action.org.deletion.cancel",
  "org.app.create": "log.action.org.app.create",
  "org.app.update": "log.action.org.app.update",
  "org.app.delete": "log.action.org.app.delete",
  "org.app.reset_secret": "log.action.org.app.reset_secret",
  "org.app.access_groups.update": "log.action.org.app.access_groups.update",
  "org.group.create": "log.action.org.group.create",
  "org.group.update": "log.action.org.group.update",
  "org.group.delete": "log.action.org.group.delete",
  "org.group.members.add": "log.action.org.group.members.add",
  "org.group.members.remove": "log.action.org.group.members.remove",
  "org.group.members.transfer": "log.action.org.group.members.transfer",
  "org.group.members.update": "log.action.org.group.members.update",
  "org.invitation.create": "log.action.org.invitation.create",
  "org.invitation.batch_create": "log.action.org.invitation.batch_create",
  "org.invitation.revoke": "log.action.org.invitation.revoke",
  "org.invitation.delete": "log.action.org.invitation.delete",
  "org.invitation.batch_delete": "log.action.org.invitation.batch_delete",
  "org.member.managed.create": "log.action.org.member.managed.create",
  "org.member.managed.batch_create": "log.action.org.member.managed.batch_create",
  "org.member.update": "log.action.org.member.update",
  "org.member.suspend": "log.action.org.member.suspend",
  "org.member.enable": "log.action.org.member.enable",
  "org.member.remove": "log.action.org.member.remove",
  "org.member.leave": "log.action.org.member.leave",
  "org.member.reset_password": "log.action.org.member.reset_password",
  "org.department.create": "log.action.org.department.create",
  "org.department.update": "log.action.org.department.update",
  "org.department.delete": "log.action.org.department.delete",
  "org.role.create": "log.action.org.role.create",
  "org.role.update": "log.action.org.role.update",
  "org.role.delete": "log.action.org.role.delete",
  "org.role.bind": "log.action.org.role.bind",
  "org.role.unbind": "log.action.org.role.unbind",
  "org.gateway.policy.upsert": "log.action.org.gateway.policy.upsert",
  "org.gateway.policy.delete": "log.action.org.gateway.policy.delete",
  "org.gateway.config.update": "log.action.org.gateway.config.update",
  "org.gateway.config.rotate_secret": "log.action.org.gateway.config.rotate_secret",
  "org.gateway_policy.upsert": "log.action.org.gateway.policy.upsert",
  "org.gateway_policy.delete": "log.action.org.gateway.policy.delete",
  "org.gateway_config.update": "log.action.org.gateway.config.update",
  "org.gateway_config.rotate_secret": "log.action.org.gateway.config.rotate_secret"
};

const TARGET_TYPE_KEY_MAP: Record<string, string> = {
  app: "log.target.app",
  user: "log.target.user",
  user_batch: "log.target.user_batch",
  group: "log.target.group",
  group_member: "log.target.group_member",
  app_access: "log.target.app_access",
  app_access_rule: "log.target.app_access_rule",
  app_user_ban: "log.target.app_user_ban",
  user_ban: "log.target.app_user_ban",
  ban: "log.target.app_user_ban",
  member: "log.target.member",
  department: "log.target.department",
  invitation: "log.target.invitation",
  organization: "log.target.organization",
  email_domain: "log.target.email_domain",
  role: "log.target.role",
  role_binding: "log.target.role_binding",
  gateway_policy: "log.target.gateway_policy",
  gateway_config: "log.target.gateway_config"
};

const DETAIL_FIELD_KEY_MAP: Record<string, string> = {
  reason: "log.field.reason",
  grant_type: "log.field.grant_type",
  ip: "log.field.ip",
  count: "log.field.count",
  deleted: "log.field.deleted",
  status: "log.field.status",
  comment: "log.field.comment",
  scopes: "log.field.scopes",
  email: "log.field.email",
  phone: "log.field.phone",
  name: "log.field.name",
  client_id: "log.field.client_id",
  hours: "log.field.hours",
  note: "log.field.note",
  mode: "log.field.mode",
  error: "log.field.error",
  score: "log.field.score",
  level: "log.field.level",
  rotated_from: "log.field.rotated_from",
  refresh_token: "log.field.refresh_token",
  identifier_hash: "log.field.identifier_hash",
  device_hash: "log.field.device_hash",
  mitigated_until: "log.field.mitigated_until",
  mitigation_enabled: "log.field.mitigation_enabled",
  delete_all: "log.field.delete_all",
  start_at: "log.field.start_at",
  end_at: "log.field.end_at",
  app_name: "log.field.app_name",
  acr: "log.field.acr",
  frontend_base_url: "log.field.frontend_base_url",
  public_base_url: "log.field.public_base_url",
  site_name: "log.field.site_name",
  method: "log.field.method",
  mfa_enabled: "log.field.mfa_enabled",
  mfa_method: "log.field.mfa_method",
  display_name: "log.field.display_name",
  preferred_locale: "log.field.preferred_locale",
  gender: "log.field.gender",
  country: "log.field.country",
  device_name: "log.field.device_name",
  passkey_name: "log.field.passkey_name",
  domain: "log.field.domain",
  allowed_email_domains: "log.field.allowed_email_domains",
  restrict_email_domain_platform_register: "log.field.restrict_email_domain_platform_register",
  org_id: "log.field.org_id",
  org_name: "log.field.org_name",
  access_scope: "log.field.access_scope",
  group_ids: "log.field.group_ids",
  proxy_mode: "log.field.proxy_mode",
  secret_configured: "log.field.secret_configured",
  clear_secret: "log.field.clear_secret",
  role_id: "log.field.role_id",
  role_code: "log.field.role_code",
  subject_type: "log.field.subject_type",
  subject_id: "log.field.subject_id",
  path_prefix: "log.field.path_prefix",
  methods: "log.field.methods",
  required_scopes: "log.field.required_scopes",
  required_roles: "log.field.required_roles",
  enabled: "log.field.enabled",
  batch: "log.field.batch",
  changes: "log.field.changes",
  expires_at: "log.field.expires_at",
  user_id: "log.field.user_id",
  group_id: "log.field.group_id",
  app_id: "log.field.app_id",
  department_id: "log.field.department_id",
  added: "log.field.added",
  removed: "log.field.removed",
  failed: "log.field.failed",
  created: "log.field.created",
  updated: "log.field.updated",
  slug: "log.field.slug",
  decision: "log.field.decision",
  target_org_id: "log.field.target_org_id",
  request_ip: "log.field.request_ip",
  approved_ip: "log.field.approved_ip",
  rejected_ip: "log.field.rejected_ip",
  context: "log.field.context",
  remaining: "log.field.remaining"
};

function lookupOwnString(
  map: Record<string, string>,
  key: string,
): string | undefined {
  return Object.prototype.hasOwnProperty.call(map, key) ? map[key] : undefined;
}

export function formatLogAction(action: string, t: (key: string) => string): string {
  const key = lookupOwnString(ACTION_KEY_MAP, action);
  if (key) {
    const translated = t(key);
    if (translated && translated !== key) {
      return translated;
    }
  }
  return action || "-";
}

export function getLogActionColor(action: string): string {
  const lower = (action || "").toLowerCase();
  if (
    lower.includes("delete") ||
    lower.includes("ban") ||
    lower.includes("freeze") ||
    lower.includes("reject") ||
    lower.includes("disable") ||
    lower.includes("reuse_detected") ||
    lower.includes("error")
  ) {
    return "red";
  }
  if (lower.includes("failed") || lower.includes("revoke") || lower.includes("blacklist") || lower.includes("unavailable")) {
    return "orange";
  }
  if (
    lower.includes("create") ||
    lower.includes("register") ||
    lower.includes("approve") ||
    lower.includes("enable") ||
    lower.includes("unfreeze") ||
    lower.includes("unban") ||
    lower.includes("bound") ||
    lower.includes("confirm")
  ) {
    return "green";
  }
  if (lower.includes("update") || lower.includes("upsert") || lower.includes("rotate") || lower.includes("clear") || lower.includes("false_positive")) {
    return "blue";
  }
  if (lower.startsWith("oauth.") || lower.startsWith("auth.")) {
    return "cyan";
  }
  return "default";
}

export function formatTargetType(targetType: string | undefined, t: (key: string) => string): string {
  if (!targetType) {
    return "-";
  }
  const key = lookupOwnString(TARGET_TYPE_KEY_MAP, targetType);
  if (key) {
    const translated = t(key);
    if (translated && translated !== key) {
      return translated;
    }
  }
  return targetType;
}

export function formatDetailFieldLabel(field: string, t: (key: string) => string): string {
  const key = lookupOwnString(DETAIL_FIELD_KEY_MAP, field);
  if (key) {
    const translated = t(key);
    if (translated && translated !== key) {
      return translated;
    }
  }
  return field;
}

export function formatDetailValue(value: unknown): string {
  if (value === null || value === undefined || value === "") {
    return "-";
  }
  if (typeof value === "boolean") {
    return value ? "true" : "false";
  }
  if (typeof value === "string" || typeof value === "number") {
    return String(value);
  }
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

export function summarizeDetail(detail: Record<string, unknown> | undefined, t: (key: string) => string): string {
  if (!detail || Object.keys(detail).length === 0) {
    return "-";
  }
  const priorityKeys = ["reason", "grant_type", "name", "email", "status", "ip", "count", "deleted", "comment", "note", "error"];
  const allEntries = Object.entries(detail).filter(([, value]) => value !== undefined && value !== null && value !== "");
  if (allEntries.length === 0) {
    return "-";
  }
  allEntries.sort(([a], [b]) => {
    const ia = priorityKeys.indexOf(a);
    const ib = priorityKeys.indexOf(b);
    if (ia === -1 && ib === -1) return 0;
    if (ia === -1) return 1;
    if (ib === -1) return -1;
    return ia - ib;
  });
  const top = allEntries.slice(0, 2).map(([key, value]) => {
    const text = formatDetailValue(value);
    const shortText = text.length > 36 ? `${text.slice(0, 36)}...` : text;
    return `${formatDetailFieldLabel(key, t)}: ${shortText}`;
  });
  if (allEntries.length > 2) {
    top.push(`+${allEntries.length - 2}`);
  }
  return top.join(" · ");
}
