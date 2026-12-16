import type { PublicSettings } from "../publicSettings";
import type { TranslateFn } from "./authErrors";

export type PasswordPolicyRules = {
  minLength: number;
  maxLength: number;
  requireUppercase: boolean;
  requireLowercase: boolean;
  requireDigit: boolean;
  requireSpecial: boolean;
  forbidEmailSubstring: boolean;
};

export function extractPasswordPolicy(
  settings?: Partial<PublicSettings> | null,
): PasswordPolicyRules {
  return {
    minLength:
      typeof settings?.password_min_length === "number" && settings.password_min_length >= 6
        ? settings.password_min_length
        : 8,
    maxLength:
      typeof settings?.password_max_length === "number" && settings.password_max_length >= 16
        ? settings.password_max_length
        : 72,
    requireUppercase: Boolean(settings?.password_require_uppercase),
    requireLowercase: Boolean(settings?.password_require_lowercase),
    requireDigit: Boolean(settings?.password_require_digit),
    requireSpecial: Boolean(settings?.password_require_special),
    forbidEmailSubstring: Boolean(settings?.password_forbid_email_substring),
  };
}

export function buildPasswordPolicyHints(
  policy: PasswordPolicyRules,
  t: TranslateFn,
): string[] {
  const hints: string[] = [
    t("passwordPolicy.lengthRange", {
      min: policy.minLength,
      max: policy.maxLength,
    }),
  ];
  if (policy.requireUppercase) {
    hints.push(t("passwordPolicy.requireUppercase"));
  }
  if (policy.requireLowercase) {
    hints.push(t("passwordPolicy.requireLowercase"));
  }
  if (policy.requireDigit) {
    hints.push(t("passwordPolicy.requireDigit"));
  }
  if (policy.requireSpecial) {
    hints.push(t("passwordPolicy.requireSpecial"));
  }
  if (policy.forbidEmailSubstring) {
    hints.push(t("passwordPolicy.forbidEmailSubstring"));
  }
  return hints;
}

export function validatePasswordAgainstPolicy(
  rawPassword: string,
  policy: PasswordPolicyRules,
  t: TranslateFn,
  email?: string,
): string | null {
  const pwd = (rawPassword || "").trim();
  const len = Array.from(pwd).length;
  if (len < policy.minLength) {
    return t("errors.passwordTooShort", { min: policy.minLength });
  }
  if (len > policy.maxLength || new TextEncoder().encode(pwd).length > 72) {
    return t("errors.passwordTooLong", { max: policy.maxLength });
  }
  if (policy.requireUppercase && !/[A-Z]/.test(pwd)) {
    return t("errors.passwordRequireUppercase");
  }
  if (policy.requireLowercase && !/[a-z]/.test(pwd)) {
    return t("errors.passwordRequireLowercase");
  }
  if (policy.requireDigit && !/\d/.test(pwd)) {
    return t("errors.passwordRequireDigit");
  }
  if (policy.requireSpecial && !/[^A-Za-z0-9\s]/.test(pwd)) {
    return t("errors.passwordRequireSpecial");
  }
  if (policy.forbidEmailSubstring && email) {
    const local = email.trim().toLowerCase().split("@")[0] || "";
    if (local.length >= 3 && pwd.toLowerCase().includes(local)) {
      return t("errors.passwordForbidEmailSubstring");
    }
  }
  return null;
}
