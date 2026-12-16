import { Suspense } from "react";
import { Spin } from "antd";
import { BindingsSection } from "./BindingsSection";
import { OrganizationsSection } from "./OrganizationsSection";
import { PrivacySection } from "./PrivacySection";
import { ProfileSection } from "./ProfileSection";
import { SecuritySection } from "./SecuritySection";
import { lazyWithRetry } from "../../../utils/lazyWithRetry";

const HelpSection = lazyWithRetry(() =>
  import("./HelpSection").then((m) => ({ default: m.HelpSection })),
);
import type {
  Consent,
  CurrentUser,
  PasskeyItem,
  UserSectionKey,
} from "../types";
import type { AccountLocale } from "../../../i18n/accountLocale";

type UserSectionContentProps = {
  activeSection: UserSectionKey;
  user?: CurrentUser;
  phoneVerificationEnabled: boolean;
  totpMFAEnabled?: boolean;
  passkeys: PasskeyItem[];
  passkeySupported: boolean;
  passkeyLoginEnabled: boolean;
  avatarUrl: string;
  effectiveDisplayName: string;
  genderLabel: string;
  preferredLocale: AccountLocale;
  uploadingAvatar: boolean;
  clearingAvatar?: boolean;
  savingPreferredLocale: boolean;
  exportingUserData: boolean;
  deletingAccount: boolean;
  consents: Consent[];
  revokingConsentId?: string;
  selectedConsentIds: string[];
  batchRevoking: boolean;
  onEditPhone: () => void;
  onEditEmail: () => void;
  onEditPassword: () => void;
  onToggleMFA: (checked: boolean) => void;
  onChangeMFAMethod?: () => void;
  onRegenerateRecoveryCodes?: () => void;
  mfaUpdating: boolean;
  onAddPasskey: () => void;
  onDeletePasskey: (id: string) => void;
  onUploadAvatar: (file: File) => boolean;
  onClearAvatar?: () => void;
  onEditDisplayName: () => void;
  onEditGender: () => void;
  onPreferredLocaleChange: (value: AccountLocale) => void;
  onSavePreferredLocale: () => void;
  onRequestExportUserData: () => void;
  onRequestDeleteAccount: () => void;
  onSelectionChange: (value: string[]) => void;
  onRevokeConsent: (id: string) => void;
  onOpenBatchRevoke: () => void;
};

export function UserSectionContent({
  activeSection,
  user,
  phoneVerificationEnabled,
  totpMFAEnabled,
  passkeys,
  passkeySupported,
  passkeyLoginEnabled,
  avatarUrl,
  effectiveDisplayName,
  genderLabel,
  preferredLocale,
  uploadingAvatar,
  clearingAvatar,
  savingPreferredLocale,
  exportingUserData,
  deletingAccount,
  consents,
  revokingConsentId,
  selectedConsentIds,
  batchRevoking,
  onEditPhone,
  onEditEmail,
  onEditPassword,
  onToggleMFA,
  onChangeMFAMethod,
  onRegenerateRecoveryCodes,
  mfaUpdating,
  onAddPasskey,
  onDeletePasskey,
  onUploadAvatar,
  onClearAvatar,
  onEditDisplayName,
  onEditGender,
  onPreferredLocaleChange,
  onSavePreferredLocale,
  onRequestExportUserData,
  onRequestDeleteAccount,
  onSelectionChange,
  onRevokeConsent,
  onOpenBatchRevoke,
}: UserSectionContentProps) {
  if (activeSection === "security") {
    return (
      <SecuritySection
        user={user}
        phoneVerificationEnabled={phoneVerificationEnabled}
        totpMFAEnabled={totpMFAEnabled}
        onEditPhone={onEditPhone}
        onEditEmail={onEditEmail}
        onEditPassword={onEditPassword}
        onToggleMFA={onToggleMFA}
        onChangeMFAMethod={onChangeMFAMethod}
        onRegenerateRecoveryCodes={onRegenerateRecoveryCodes}
        mfaUpdating={mfaUpdating}
        passkeys={passkeys}
        passkeySupported={passkeySupported}
        passkeyLoginEnabled={passkeyLoginEnabled}
        onAddPasskey={onAddPasskey}
        onDeletePasskey={onDeletePasskey}
      />
    );
  }

  if (activeSection === "profile") {
    return (
      <ProfileSection
        user={user}
        avatarUrl={avatarUrl}
        effectiveDisplayName={effectiveDisplayName}
        genderLabel={genderLabel}
        preferredLocale={preferredLocale}
        uploadingAvatar={uploadingAvatar}
        clearingAvatar={clearingAvatar}
        savingPreferredLocale={savingPreferredLocale}
        onUploadAvatar={onUploadAvatar}
        onClearAvatar={onClearAvatar}
        onEditDisplayName={onEditDisplayName}
        onEditGender={onEditGender}
        onPreferredLocaleChange={onPreferredLocaleChange}
        onSavePreferredLocale={onSavePreferredLocale}
      />
    );
  }

  if (activeSection === "privacy") {
    return (
      <PrivacySection
        user={user}
        exportingUserData={exportingUserData}
        deletingAccount={deletingAccount}
        onRequestExportUserData={onRequestExportUserData}
        onRequestDeleteAccount={onRequestDeleteAccount}
      />
    );
  }

  if (activeSection === "bindings") {
    return (
      <BindingsSection
        consents={consents}
        revokingConsentId={revokingConsentId}
        selectedConsentIds={selectedConsentIds}
        batchRevoking={batchRevoking}
        onSelectionChange={onSelectionChange}
        onRevokeConsent={onRevokeConsent}
        onOpenBatchRevoke={onOpenBatchRevoke}
      />
    );
  }

  if (activeSection === "organizations") {
    return <OrganizationsSection />;
  }

  return (
    <Suspense fallback={<div style={{ padding: 48, textAlign: "center" }}><Spin /></div>}>
      <HelpSection />
    </Suspense>
  );
}

