import type { TFunction } from "i18next";
import { translateCaptchaError } from "./captcha";

export type TranslateFn = TFunction;

const FROZEN_ZH_PREFIX = "该账户已冻结，理由 ";
const FROZEN_EN_PREFIXES = [
  "this account has been frozen. reason:",
  "this account has been frozen, reason:",
];
const IP_BLOCKED_PREFIX = "ip blocked:";

export function translateCommonBackendError(
  rawMessage: string,
  t: TranslateFn,
): string | null {
  const normalized = rawMessage.trim();
  if (!normalized) {
    return null;
  }
  const lower = normalized.toLowerCase();

  if (lower === "login is not allowed from this ip address") {
    return t("errors.loginIPNotAllowed");
  }
  if (lower === "login is not allowed outside the configured time window") {
    return t("errors.loginOutsideTimeWindow");
  }

  if (
    normalized === "该账户已冻结" ||
    lower === "this account has been frozen" ||
    lower === "account has been suspended by administrator"
  ) {
    return t("errors.accountFrozen");
  }
  if (normalized.startsWith(FROZEN_ZH_PREFIX)) {
    return t("errors.accountFrozenWithReason", {
      reason: normalized.slice(FROZEN_ZH_PREFIX.length).trim(),
    });
  }
  for (const prefix of FROZEN_EN_PREFIXES) {
    if (lower.startsWith(prefix)) {
      return t("errors.accountFrozenWithReason", {
        reason: normalized.slice(prefix.length).trim(),
      });
    }
  }

  const captchaTranslated = translateCaptchaError(normalized, t);
  if (captchaTranslated) {
    return captchaTranslated;
  }

  const waitMatch = normalized.match(
    /^please wait (\d+) seconds before requesting another verification code$/i,
  );
  if (waitMatch?.[1]) {
    return t("errors.verificationCodeCooldown", {
      seconds: Number(waitMatch[1]),
    });
  }

  if (lower.startsWith(IP_BLOCKED_PREFIX)) {
    const reason = normalized.slice(IP_BLOCKED_PREFIX.length).trim();
    return reason
      ? t("errors.ipBlockedWithReason", { reason })
      : t("errors.ipBlocked");
  }

  if (
    normalized.includes("'email' is required") ||
    lower.includes('"email" is required') ||
    lower === "email is required" ||
    lower === "valid email is required"
  ) {
    return t("errors.emailRequiredByServer");
  }
  if (
    normalized.includes("'password' is required") ||
    lower.includes('"password" is required') ||
    lower === "password is required"
  ) {
    return t("errors.passwordRequiredByServer");
  }
  if (lower.startsWith("api endpoint returned html instead of json")) {
    return t("auth.authorize.errors.apiReturnedHtml");
  }
  if (lower.startsWith("user status is ")) {
    return t("errors.userStatusInvalid");
  }
  const minLenMatch = normalized.match(/^(?:new )?password must be at least (\d+) characters$/i);
  if (minLenMatch?.[1]) {
    return t("errors.passwordTooShort", { min: Number(minLenMatch[1]) });
  }
  const maxLenMatch = normalized.match(/^(?:new )?password must be at most (\d+) characters$/i);
  if (maxLenMatch?.[1]) {
    return t("errors.passwordTooLong", { max: Number(maxLenMatch[1]) });
  }
  const historyMatch = normalized.match(/^new password must not match any of your last (\d+) passwords$/i);
  if (historyMatch?.[1]) {
    return t("errors.passwordHistoryReused", { count: Number(historyMatch[1]) });
  }

  switch (lower) {
    case "password must contain at least one uppercase letter":
      return t("errors.passwordRequireUppercase");
    case "password must contain at least one lowercase letter":
      return t("errors.passwordRequireLowercase");
    case "password must contain at least one digit":
      return t("errors.passwordRequireDigit");
    case "password must contain at least one special character":
      return t("errors.passwordRequireSpecial");
    case "password must not contain your email username":
      return t("errors.passwordForbidEmailSubstring");
    case "password change challenge is invalid or expired":
      return t("errors.passwordChangeChallengeExpired");
    case "challenge token and new password are required":
      return t("errors.passwordChangeChallengeExpired");
    case "email and password are required":
      return t("errors.emailAndPasswordRequired");
    case "invalid credentials":
      return t("errors.invalidCredentials");
    case "invalid otp code":
      return t("errors.invalidOtpCode");
    case "user not found":
      return t("errors.userNotFound");
    case "user already exists":
      return t("errors.userAlreadyExists");
    case "account is unavailable":
      return t("errors.userStatusInvalid");
    case "sms not configured":
      return t("errors.smsNotConfigured");
    case "smtp not configured":
      return t("errors.smtpNotConfigured");
    case "phone verification is disabled":
      return t("errors.phoneVerificationDisabled");
    case "password login is disabled":
      return t("errors.passwordLoginDisabled");
    case "password login is disabled by organization policy":
      return t("errors.orgPasswordLoginDisabled");
    case "email otp login is disabled":
      return t("errors.emailOtpLoginDisabled");
    case "magic link login is disabled":
    case "magic link login is disabled by organization policy":
      return t("auth.magicLinkDisabledError");
    case "magic link is invalid or expired":
      return t("auth.magicLinkInvalidOrExpired");
    case "passkey login is disabled":
      return t("errors.passkeyLoginDisabled");
    case "passkey login is disabled by organization policy":
      return t("errors.orgPasskeyLoginDisabled");
    case "qr login is disabled":
      return t("errors.qrLoginDisabled");
    case "qr login is disabled by organization policy":
      return t("orgErrors.orgQrLoginDisabled");
    case "current login method is not allowed by organization policy":
      return t("orgErrors.orgLoginMethodNotAllowed");
    case "qr login session expired":
    case "qr login challenge expired or invalid":
    case "qr login result expired or invalid":
    case "qr login challenge is not pending":
    case "qr login challenge must be scanned before confirmation":
    case "qr login user mismatch":
      return t("errors.qrLoginExpired");
    case "totp mfa is disabled":
      return t("security.totpDisabledError");
    case "totp is not configured":
      return t("errors.totpNotConfigured");
    case "authenticator app codes do not need to be resent":
      return t("errors.totpCodeNotResendable");
    case "totp setup token is required":
    case "totp setup session expired, please generate a new qr code":
    case "invalid totp setup secret":
      return t("security.totpSetupExpired");
    case "mfa is disabled for admin accounts":
      return t("errors.mfaDisabledForAdmin");
    case "invalid mfa code":
    case "invalid current mfa code":
    case "invalid or expired totp verification code":
    case "invalid or expired mfa verification code":
      return t("errors.invalidMfaCode");
    case "mfa challenge expired or invalid":
    case "mfa challenge token is required":
      return t("errors.mfaChallengeExpiredOrInvalid");
    case "unsupported mfa method":
      return t("errors.unsupportedMfaMethod");
    case "mfa is not enabled":
    case "totp mfa is not enabled":
      return t("errors.mfaNotEnabled");
    case "current account uses a manual mfa code":
      return t("errors.manualMfaCodeNotSendable");
    case "email is not bound":
      return t("errors.emailNotBound");
    case "phone is not bound":
      return t("errors.phoneNotBound");
    case "email verification code is required":
      return t("errors.emailVerificationCodeRequired");
    case "invalid or expired email verification code":
    case "invalid or expired verification code":
      return t("errors.invalidEmailVerificationCode");
    case "phone verification code is required":
      return t("errors.phoneVerificationCodeRequired");
    case "invalid or expired phone verification code":
      return t("errors.invalidPhoneVerificationCode");
    case "phone binding challenge expired or invalid":
    case "phone binding challenge token is required":
    case "phone binding is not required":
      return t("errors.phoneBindingChallengeExpired");
    case "phone already bound":
      return t("errors.phoneAlreadyBound");
    case "phone and verification code are required":
    case "phone and new phone verification code are required":
      return t("errors.phoneAndVerificationCodeRequired");
    case "cooldown_active":
      return t("errors.cooldownActive");
    case "verification code daily send limit exceeded":
      return t("errors.verificationCodeDailyLimit");
    case "too many requests, please try again later":
    case "too many qr login requests":
      return t("errors.tooManyRequests");
    case "too many failed attempts, please try again later":
      return t("errors.tooManyFailedAttempts");
    case "ip blocked":
      return t("errors.ipBlocked");
    case "service unavailable":
      return t("errors.serviceUnavailable");
    case "request timed out":
      return t("errors.requestTimedOut");
    case "network request failed":
    case "failed to fetch":
      return t("auth.authorize.errors.networkRequestFailed");
    case "passkey challenge expired":
      return t("errors.passkeyChallengeExpired");
    case "passkey verification failed":
      return t("errors.passkeyVerificationFailed");
    case "passkey already exists":
      return t("errors.passkeyAlreadyExists");
    case "passkey not found":
      return t("errors.passkeyNotFound");
    case "passkey browser unsupported":
      return t("errors.passkeyBrowserUnsupported");
    case "passkey user handle invalid":
      return t("errors.passkeyUserHandleInvalid");
    case "invalid login step-up verification code":
      return t("errors.invalidLoginStepUpVerificationCode");
    case "login step-up challenge expired or invalid":
    case "email login step-up is not required":
    case "sms login step-up is not required":
    case "unsupported login step-up channel":
    case "unsupported login step-up mode":
      return t("errors.loginStepUpChallengeExpiredOrInvalid");
    case "invalid mfa enrollment verification code":
      return t("errors.invalidMfaEnrollmentVerificationCode");
    case "mfa enrollment challenge expired or invalid":
      return t("errors.mfaEnrollmentChallengeExpiredOrInvalid");
    case "no available mfa method for current account":
      return t("errors.noAvailableMfaMethodForCurrentAccount");
    case "no available login verification target for current account":
      return t("errors.noAvailableLoginVerificationTargetForCurrentAccount");
    case "deletion login challenge expired or invalid":
    case "no deletion is pending":
      return t("auth.deletionConfirmExpired");
    case "managed account must sign in via organization login":
      return t("errors.managedAccountMustUseOrgLogin");
    case "organization not found for email domain":
      return t("errors.orgNotFoundForEmailDomain");
    case "organization not found":
      return t("errors.orgNotFound");
    case "organization is disabled":
      return t("errors.orgDisabled");
    case "account is not a member of this organization":
      return t("errors.notOrgMember");
    case "organization membership is suspended":
      return t("errors.orgMembershipSuspended");
    case "org_slug is required":
    case "organization slug is required":
      return t("auth.orgSlugRequired");
    case "email domain is restricted by organization policy":
      return t("errors.emailDomainRestrictedByOrg");
    case "email is managed by an enterprise organization":
      return t("errors.emailManagedByEnterprise");
    case "managed account password must be reset by organization administrator":
      return t("errors.managedAccountResetByOrgAdmin");
    case "administrator password cannot be reset via public email verification":
      return t("errors.adminPasswordResetForbidden");
    case "current system does not allow registration":
      return t("auth.registerDisabled");
    case "agreement and privacy policy must be accepted":
      return t("auth.legalConsentRequired");
    case "password must be at least 8 characters":
    case "new password must be at least 8 characters":
      return t("errors.passwordTooShort");
    case "new password must be different from current password":
      return t("errors.newPasswordMustBeDifferentFromCurrentPassword");
    case "registration country does not match verification code":
      return t("errors.registrationCountryMismatch");
    case "country is required":
    case "country, email, password and verification code are required":
      return t("errors.registerFieldsRequired");
    case "email, verification code and new password are required":
      return t("errors.resetPasswordFieldsRequired");
    case "missing avatar file":
      return t("errors.missingAvatarFile");
    case "no profile changes provided":
      return t("errors.noProfileChanges");
    case "display name is required":
      return t("errors.displayNameRequired");
    case "email is already verified":
      return t("errors.emailAlreadyVerified");
    case "email must be verified before enabling email mfa":
      return t("errors.emailMustBeVerifiedForMfa");
    case "new email must be different from current email":
      return t("errors.newEmailMustBeDifferent");
    case "mfa verification is required to export user data":
      return t("errors.mfaRequiredForExport");
    case "too many data export requests; please try again later":
      return t("errors.tooManyDataExports");
    case "cannot delete the last active super administrator":
      return t("errors.cannotDeleteLastSuperAdmin");
    case "image dimensions exceed limit":
    case "image resolution exceeds limit":
      return t("errors.imageDimensionsExceedLimit");
    case "image file is too large":
    case "normalized image is too large":
      return t("errors.imageTooLarge");
    case "image file is empty":
    case "unsupported image content type":
    case "invalid image file":
    case "unsupported image format":
    case "invalid image dimensions":
    case "invalid png image file":
    case "invalid jpeg image file":
    case "invalid webp image file":
      return t("errors.imageInvalid");
    case "failed to normalize image":
      return t("errors.imageNormalizeFailed");
    case "organization requires multi-factor authentication (mfa) to be enabled":
    case "organization requires multi-factor authentication (mfa)":
      return t("errors.orgMfaRequired");
    case "organization identity is required":
      return t("errors.orgIdentityRequired");
    case "organization is disabled or unavailable":
      return t("bindings.restrictionReasonOrgUnavailable");
    case "organization membership is inactive":
    case "organization membership is suspended or inactive":
      return t("bindings.restrictionReasonOrgMemberInactive");
    case "only active members of this organization can access this application":
      return t("bindings.restrictionReasonOrgMembersOnly");
    case "no access control groups are assigned to this application":
      return t("bindings.restrictionReasonNoAccessGroups");
    case "managed account has no home organization":
      return t("bindings.restrictionReasonManagedNoHomeOrg");
    case "unverified managed account can only access applications within its home organization":
      return t("bindings.restrictionReasonManagedUnverifiedEmail");
    case "organization owner cannot leave; please delete the organization first":
    case "organization owner cannot leave organization; transfer ownership or delete the organization instead":
      return t("errors.orgOwnerCannotLeave");
    case "you are not a member of this organization":
      return t("errors.notOrgMember");
    case "suspended members cannot leave the organization":
      return t("errors.suspendedCannotLeaveOrg");
    case "managed enterprise account cannot leave its home organization":
      return t("errors.managedCannotLeaveHomeOrg");
    case "managed enterprise account cannot own an organization":
      return t("errors.managedCannotOwnOrg");
    case "active identity context changed in another tab, please confirm authorization again":
      return t("errors.identityContextChanged");
    case "pkce s256 code_challenge is required":
      return t("errors.pkceRequired");
    case "access_denied":
      return t("errors.accessDenied");
    case "session expired":
    case "missing session token":
    case "session token required":
      return t("errors.sessionExpired");
    case "invalid logout confirmation token":
    case "logout confirmation expired or invalid":
    case "logout confirmation user mismatch":
      return t("errors.logoutConfirmationInvalid");
    case "phone is required":
      return t("auth.phoneRequired");
    case "preferred locale is required":
    case "preferred locale is invalid":
      return t("errors.preferredLocaleInvalid");
    case "invalid gender":
      return t("errors.invalidGender");
    case "consent not found":
      return t("errors.consentNotFound");
    case "no consents selected":
      return t("errors.noConsentsSelected");
    case "user inactive":
      return t("errors.userStatusInvalid");
    case "too many token requests":
      return t("errors.tooManyRequests");
    default:
      if (lower.startsWith("forbidden:")) {
        return t("errors.orgPolicyForbidden");
      }
      return null;
  }
}

export function translateAuthError(
  rawMessage: string,
  t: TranslateFn,
  fallback?: string,
): string {
  const translated = translateCommonBackendError(rawMessage, t);
  if (translated) {
    return translated;
  }
  const normalized = rawMessage.trim();
  return normalized || fallback || "";
}
