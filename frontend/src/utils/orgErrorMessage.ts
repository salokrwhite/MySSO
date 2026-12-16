import { translateCommonBackendError, type TranslateFn } from "./authErrors";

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
  "attachment file is empty or corrupted": "attachmentEmptyOrCorrupted",
  "attachment file is required": "attachmentFileRequired",
  "failed to parse upload form": "uploadFormParseFailed",
  "failed to prepare attachment storage": "attachmentStorageFailed",
  "failed to read uploaded file": "attachmentReadFailed",
  "failed to save attachment": "attachmentSaveFailed",
  "invalid png image file": "invalidImageFile",
  "invalid jpeg image file": "invalidImageFile",
  "invalid webp image file": "invalidImageFile",
  "invalid review decision": "invalidReviewDecision",
  "missing session": "missingSession",
  "organization id is required": "orgIdRequired",
  "user not found": "userNotFound",
  "not found": "recordNotFound",
  "record not found": "recordNotFound",
  "organization name is required": "orgNameRequired",
  "invalid organization slug": "invalidOrgSlug",
  "owner user not found": "ownerUserNotFound",
  "owner user must be active": "ownerUserMustBeActive",
  "managed accounts cannot self-create organizations": "managedCannotSelfCreateOrg",
  "managed accounts cannot switch to personal identity": "managedCannotSwitchPersonal",
  "no platform administrator permissions": "noPlatformAdminPerms",
  "forbidden: missing required organization permission": "missingOrgPermission",
  "forbidden: missing required platform permission": "missingPlatformPermission",
  "forbidden": "forbidden",
  "organization not found or disabled": "orgNotFoundOrDisabled",
  "organization is not active": "orgNotActive",
  "not an active member of this organization": "notActiveOrgMember",
  "organization membership is suspended": "orgMembershipSuspended",
  "valid email is required": "validEmailRequired",
  "user with this email does not exist": "inviteUserNotFound",
  "at least one invitation id is required": "invitationIdsRequired",
  "at most 200 invitations can be deleted at once": "tooManyInvitationIds",
  "managed account belonging to another organization cannot be invited": "managedOtherOrgCannotInvite",
  "user is already a member of this organization": "userAlreadyOrgMember",
  "invitation not found": "invitationNotFound",
  "invitation is no longer pending": "invitationNoLongerPending",
  "invitation is no longer available": "invitationNoLongerPending",
  "invitation expired": "invitationExpired",
  "invitation email does not match current account": "invitationEmailMismatch",
  "managed account cannot join another organization": "managedCannotJoinAnotherOrg",
  "password must be at least 8 characters": "passwordTooShort",
  "email already registered; use invitation instead": "emailAlreadyRegisteredUseInvite",
  "managed accounts can only be created under verified organization email domains; use invitation instead":
    "managedDomainUnverifiedUseInvite",
  "only enterprise-managed accounts belonging to this organization can have their password reset": "onlyManagedResetPassword",
  "cannot remove the last organization owner": "cannotRemoveLastOrgOwner",
  "organization owner cannot be removed": "cannotRemoveOrgOwner",
  "organization owner cannot be suspended": "cannotSuspendOrgOwner",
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
  "only organization owner can delete organization": "onlyOrgOwnerCanDelete",
  "organization deletion is already scheduled": "orgDeletionAlreadyScheduled",
  "organization confirmation name does not match": "orgDeletionConfirmMismatch",
  "cannot delete organization while applications still exist": "orgDeleteHasApps",
  "cannot delete organization while other members still exist": "orgDeleteHasMembers",
  "organization is not scheduled for deletion": "orgDeletionNotScheduled",
  "organization is scheduled for deletion": "orgScheduledForDeletion",
  "organization not found": "orgNotFound",
  "domain is required": "domainRequired",
  "valid email root domain is required": "domainRequired",
  "domain not bound to this organization": "domainNotBound",
  "current login method is not allowed by organization policy": "orgLoginMethodNotAllowed",
  "qr login is disabled by organization policy": "orgQrLoginDisabled",
  "passkey login is disabled by organization policy": "orgPasskeyLoginDisabled",
  "enable mfa on your own account before requiring mfa for organization members": "orgRequireMfaSelfFirst",
  "login method is disabled by platform settings": "orgLoginMethodDisabledByPlatform",
  "at least one organization login method enabled by platform must remain active": "orgAtLeastOnePlatformLoginMethod",
  "at least one initial login method (password or magic link) must remain enabled": "orgAtLeastOneInitialLoginMethod",
};

export function formatOrgApiError(
  t: TranslateFn,
  err: unknown,
  fallbackMessage: string,
): string {
  const raw = err instanceof Error ? err.message.trim() : "";
  if (!raw) {
    return fallbackMessage;
  }
  const lower = raw.toLowerCase();
  const key = ORG_ERROR_KEYS[lower];
  if (key) {
    return t(`orgErrors.${key}`, { defaultValue: raw });
  }
  const publicDomainMatch = raw.match(
    /^public email domain cannot be bound to an organization:\s*(.+)$/i,
  );
  if (publicDomainMatch?.[1]) {
    return t("orgErrors.publicEmailDomainBlocked", {
      domain: publicDomainMatch[1].trim(),
    });
  }
  const invalidDomainMatch = raw.match(/^invalid email root domain:\s*(.+)$/i);
  if (invalidDomainMatch?.[1]) {
    return t("orgErrors.invalidEmailRootDomain", {
      domain: invalidDomainMatch[1].trim(),
    });
  }
  const boundDomainMatch = raw.match(
    /^email domain\s+(.+?)\s+is (?:already bound|already verified and bound|verified and claimed|currently pending verification)\s+(?:to|by) another organization$/i,
  );
  if (boundDomainMatch?.[1]) {
    return t("orgErrors.emailDomainAlreadyBound", {
      domain: boundDomainMatch[1].trim(),
    });
  }
  const alreadyAddedMatch = raw.match(
    /^email domain\s+(.+?)\s+is already added to this organization$/i,
  );
  if (alreadyAddedMatch?.[1]) {
    return t("orgErrors.emailDomainAlreadyAdded", {
      domain: alreadyAddedMatch[1].trim(),
    });
  }
  const dnsLookupFailedMatch = raw.match(/^DNS TXT lookup failed for\s+([^:;]+)[:;]/i);
  if (dnsLookupFailedMatch?.[1]) {
    return t("orgErrors.dnsTxtLookupFailed", {
      host: dnsLookupFailedMatch[1].trim(),
    });
  }
  const dnsMismatchMatch = raw.match(
    /^DNS TXT record mismatch on\s+([^:]+):\s*expected\s+(.+)$/i,
  );
  if (dnsMismatchMatch?.[1]) {
    return t("orgErrors.dnsTxtRecordMismatch", {
      host: dnsMismatchMatch[1].trim(),
      expected: (dnsMismatchMatch[2] || "").trim(),
    });
  }
  const commonTranslated = translateCommonBackendError(raw, t);
  if (commonTranslated) {
    return commonTranslated;
  }
  return raw;
}
