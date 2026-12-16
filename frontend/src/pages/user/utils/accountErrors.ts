import {
  translateCommonBackendError,
  type TranslateFn,
} from "../../../utils/authErrors";

export function translateAccountError(rawMessage: string, t: TranslateFn) {
  const normalized = rawMessage.trim();
  const lower = normalized.toLowerCase();
  switch (lower) {
    case "invalid or expired current phone verification code":
      return t("errors.invalidCurrentPhoneVerificationCode");
    case "invalid or expired new phone verification code":
      return t("errors.invalidNewPhoneVerificationCode");
    case "current phone verification code is required":
      return t("errors.currentPhoneVerificationCodeRequired");
    case "current phone is not bound":
      return t("errors.currentPhoneNotBound");
    case "phone does not match current bound phone":
      return t("errors.phoneDoesNotMatchCurrentBoundPhone");
    case "new phone must be different from current phone":
      return t("errors.newPhoneMustBeDifferent");
    case "current password is incorrect":
      return t("security.currentPasswordIncorrect");
    case "current password is required":
    case "current password and new password are required":
      return t("security.currentPasswordPlaceholder");
    case "email and verification code are required":
    case "verification code is required":
      return t("errors.emailVerificationCodeRequired");
    case "current mfa code is required":
    case "mfa verification code is required":
    case "totp verification code is required":
      return t("security.currentMfaCodePlaceholder");
    case "managed account email cannot be changed":
      return t("errors.managedAccountEmailImmutable");
    case "cannot delete account while owning organizations":
    case "must delete owned organizations before deleting account":
      return t("errors.cannotDeleteOwningOrgs");
    case "cannot delete account while belonging to organizations":
    case "must leave all joined organizations before deleting account":
      return t("errors.cannotDeleteJoinedOrgs");
    case "organization owner cannot leave; please delete the organization first":
    case "organization owner cannot leave organization; transfer ownership or delete the organization instead":
      return t("errors.orgOwnerCannotLeave");
    default: {
      const commonTranslated = translateCommonBackendError(normalized, t);
      return commonTranslated || rawMessage;
    }
  }
}
