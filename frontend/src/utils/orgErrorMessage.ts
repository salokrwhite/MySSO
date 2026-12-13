import type { TFunction } from "i18next";

const ORG_ERROR_KEYS: Record<string, string> = {
  "organization slug already exists": "orgSlugAlreadyExists",
  "organization creation permission required": "orgCreationPermRequired",
  "organization creation permission already granted": "orgCreationPermAlreadyGranted",
  "organization creation application is already pending review": "orgCreationAppAlreadyPending",
  "contact name and contact info are required": "contactInfoRequired",
  "application purpose and supporting materials are required": "applicationMaterialsRequired",
  "rejection reason is required": "rejectionReasonRequired",
  "organization creation application not found": "orgCreationAppNotFound",
  "attachment exceeds 10mb limit": "attachmentTooLarge",
  "unsupported attachment format; only pdf, png, jpg, and webp are allowed": "unsupportedAttachmentFormat",
  "unsupported attachment format; only pdf, png, jpg, webp, zip, rar, and 7z are allowed": "unsupportedAttachmentFormat",
  "invalid zip archive": "unsupportedAttachmentFormat",
  "zip archive contains too many files": "attachmentTooLarge",
  "zip archive uncompressed size exceeds limit": "attachmentTooLarge",
  "at most 3 attachments are allowed": "tooManyAttachments",
  "invalid attachment reference": "invalidAttachmentRef",
  "attachment file not found": "attachmentNotFound",
  "organization name is required": "orgNameRequired",
  "invalid organization slug": "invalidOrgSlug",
  "owner user not found": "ownerUserNotFound",
  "owner user must be active": "ownerUserMustBeActive",
  "managed accounts cannot self-create organizations": "managedCannotSelfCreateOrg",
  "managed accounts cannot switch to personal identity": "managedCannotSwitchPersonal",
  "no platform administrator permissions": "noPlatformAdminPerms",
  "organization not found or disabled": "orgNotFoundOrDisabled",
  "organization is not active": "orgNotActive",
  "not an active member of this organization": "notActiveOrgMember",
  "organization membership is suspended": "orgMembershipSuspended",
  "valid email is required": "validEmailRequired",
  "managed account belonging to another organization cannot be invited": "managedOtherOrgCannotInvite",
  "user is already a member of this organization": "userAlreadyOrgMember",
  "invitation not found": "invitationNotFound",
  "invitation is no longer pending": "invitationNoLongerPending",
  "invitation expired": "invitationExpired",
  "invitation email does not match current account": "invitationEmailMismatch",
  "managed account cannot join another organization": "managedCannotJoinAnotherOrg",
  "password must be at least 8 characters": "passwordTooShort",
  "email already registered; use invitation instead": "emailAlreadyRegisteredUseInvite",
  "only enterprise-managed accounts belonging to this organization can have their password reset": "onlyManagedResetPassword",
  "cannot remove the last organization owner": "cannotRemoveLastOrgOwner",
  "department name is required": "departmentNameRequired",
  "parent department not found": "parentDepartmentNotFound",
  "department not found": "departmentNotFound",
  "department cannot be its own parent": "departmentOwnParent",
  "cannot move department into its own descendant": "departmentMoveIntoDescendant",
  "cannot delete department that still has child departments": "departmentHasChildren",
  "application name is required": "appNameRequired",
  "at least one redirect_uri is required": "redirectUriRequired",
  "application not found in organization": "appNotFoundInOrg",
  "group name is required": "groupNameRequired",
  "group not found in organization": "groupNotFoundInOrg",
  "role code already exists": "roleCodeAlreadyExists",
  "role code and name are required": "roleCodeAndNameRequired",
  "role not found in this scope": "roleNotFoundInScope",
  "cannot modify super admin or owner role permissions": "cannotModifySuperAdminOrOwner",
  "cannot delete builtin role": "cannotDeleteBuiltinRole",
  "role does not belong to target scope": "roleScopeMismatch",
  "subject_id is required": "subjectIdRequired",
  "subject_type must be user, group, or department": "invalidSubjectType",
  "cannot remove the last super administrator or organization owner": "cannotRemoveLastAdminOrOwner",
};

export function formatOrgApiError(
  t: TFunction,
  err: unknown,
  fallbackMessage: string,
): string {
  const raw = err instanceof Error ? err.message.trim() : "";
  if (!raw) {
    return fallbackMessage;
  }
  const key = ORG_ERROR_KEYS[raw.toLowerCase()];
  if (key) {
    return t(`orgErrors.${key}`, { defaultValue: raw });
  }
  return raw;
}
