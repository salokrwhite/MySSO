import { Suspense } from "react";
import { MenuOutlined } from "@ant-design/icons";
import { Alert, Button, Card, Drawer, Spin } from "antd";
import { BatchRevokeModal } from "./components/BatchRevokeModal";
import { EditDisplayNameModal } from "./components/EditDisplayNameModal";
import { EditEmailModal } from "./components/EditEmailModal";
import { EditGenderModal } from "./components/EditGenderModal";
import { EditMFAModal } from "./components/EditMFAModal";
import { EditPasswordModal } from "./components/EditPasswordModal";
import { EditPhoneModal } from "./components/EditPhoneModal";
import { PasskeyManagementModals } from "./components/PasskeyManagementModals";
import { PrivacyActionModals } from "./components/PrivacyActionModals";
import { RegenerateRecoveryCodesModal } from "./components/RegenerateRecoveryCodesModal";
import { UserSectionContent } from "./components/UserSectionContent";
import { UserSidebar } from "./components/UserSidebar";
import { RecoveryCodesModal } from "../../components/RecoveryCodesModal";
import { useUserPageController } from "./hooks/useUserPageController";
import { lazyWithRetry } from "../../utils/lazyWithRetry";

const HelpSection = lazyWithRetry(() =>
  import("./components/HelpSection").then((m) => ({ default: m.HelpSection })),
);

export function UserPage() {
  const controller = useUserPageController();

  if (!controller.sessionToken) {
    return null;
  }

  if (controller.activeSection === "help") {
    const hasFilingFooter = Boolean(
      controller.siteICPRecordNumber ||
        controller.sitePublicSecurityRecordNumber,
    );
    return (
      <div className="account-page account-page--help">
        {controller.contextHolder}
        {controller.captchaModal}
        <Card className="account-content-card account-help-card" variant="borderless">
          <Suspense fallback={<div style={{ padding: 48, textAlign: "center" }}><Spin /></div>}>
            <HelpSection
              siteName={controller.siteName}
              sharedSearch={controller.sharedSearch}
              bottomOffset={56}
              onBackToAccount={() => controller.openSection("security")}
            />
          </Suspense>
        </Card>
        {hasFilingFooter ? (
          <div className="account-footer-note account-help-footer">
            {controller.siteICPRecordNumber ? (
              <a
                href="https://beian.miit.gov.cn/"
                target="_blank"
                rel="noreferrer"
                className="account-footer-link"
              >
                {controller.siteICPRecordNumber}
              </a>
            ) : null}
            {controller.sitePublicSecurityRecordNumber ? (
              <a
                href={`https://beian.mps.gov.cn/#/query/webSearch?code=${controller.publicSecurityRecordQueryCode}`}
                target="_blank"
                rel="noreferrer"
                className="account-footer-link"
              >
                {controller.sitePublicSecurityRecordNumber}
              </a>
            ) : null}
          </div>
        ) : null}
      </div>
    );
  }

  const effectiveMFAMethod =
    controller.user?.mfa_method === "sms" && !controller.phoneVerificationEnabled
      ? "email"
      : controller.user?.mfa_method;

  return (
    <div className="account-page">
      {controller.contextHolder}
      {controller.captchaModal}

      <div className="account-layout">
        {!controller.isMobile ? (
          <UserSidebar
            activeSection={controller.activeSection}
            avatarUrl={controller.avatarUrl}
            displayName={
              controller.effectiveDisplayName || controller.t("common.unsetShort")
            }
            contactLines={controller.contactLines}
            sectionItems={controller.sectionItems}
            onSectionChange={controller.openSection}
            loading={!controller.user}
          />
        ) : null}

        <main className="account-main">
          {controller.user?.personal_announcement_enabled &&
          controller.user.personal_announcement_content ? (
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 16 }}
              message={
                <div style={{ whiteSpace: "pre-wrap" }}>
                  {controller.user.personal_announcement_content}
                </div>
              }
            />
          ) : null}
          {controller.userCenterAnnouncementEnabled &&
          controller.userCenterAnnouncementContent ? (
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 16 }}
              message={
                <div style={{ whiteSpace: "pre-wrap" }}>
                  {controller.userCenterAnnouncementContent}
                </div>
              }
            />
          ) : null}
          {controller.isMobile ? (
            <div className="account-mobile-toolbar">
              <Button
                icon={<MenuOutlined />}
                className="account-mobile-nav-button"
                onClick={() => controller.setMobileNavOpen(true)}
              >
                {controller.t("common.menu", { defaultValue: "菜单" })}
              </Button>
            </div>
          ) : null}
          <Card className="account-content-card" variant="borderless">
            <UserSectionContent
              activeSection={controller.activeSection}
              user={controller.user}
              phoneVerificationEnabled={controller.phoneVerificationEnabled}
              totpMFAEnabled={controller.totpMFAEnabled}
              passkeys={controller.passkeys}
              passkeySupported={controller.passkeySupported}
              passkeyLoginEnabled={controller.passkeyLoginEnabled}
              avatarUrl={controller.avatarUrl}
              effectiveDisplayName={controller.effectiveDisplayName}
              genderLabel={controller.genderLabel}
              preferredLocale={controller.preferredLocaleDraft}
              uploadingAvatar={controller.uploadingAvatar}
              clearingAvatar={controller.clearingAvatar}
              savingPreferredLocale={controller.savingPreferredLocale}
              exportingUserData={controller.exportingUserData}
              deletingAccount={controller.deletingAccount}
              consents={controller.consents}
              revokingConsentId={controller.revokingConsentId}
              selectedConsentIds={controller.selectedConsentIds}
              batchRevoking={controller.batchRevoking}
              onEditPhone={() => controller.setEditingPhone(true)}
              onEditEmail={() => controller.setEditingEmail(true)}
              onEditPassword={() => controller.setEditingPassword(true)}
              onToggleMFA={controller.toggleMFA}
              onChangeMFAMethod={controller.openChangeMFAMethod}
              onRegenerateRecoveryCodes={() =>
                controller.setRegeneratingRecoveryCodes(true)
              }
              mfaUpdating={controller.savingMFA}
              onAddPasskey={() => {
                if (!controller.passkeyLoginEnabled) {
                  return;
                }
                controller.setCreatingPasskey(true);
              }}
              onDeletePasskey={(id) => {
                if (!controller.passkeyLoginEnabled) {
                  return;
                }
                const nextItem =
                  controller.passkeys.find((item) => item.id === id) || null;
                controller.setDeletingPasskeyItem(nextItem);
              }}
              onUploadAvatar={controller.handleAvatarUpload}
              onClearAvatar={() => void controller.clearUserAvatar()}
              onEditDisplayName={() => {
                controller.setDisplayNameDraft(
                  controller.user?.display_name || "",
                );
                controller.setEditingDisplayName(true);
              }}
              onEditGender={() => {
                controller.setGenderDraft(controller.user?.gender || "");
                controller.setEditingGender(true);
              }}
              onPreferredLocaleChange={controller.setPreferredLocaleDraft}
              onSavePreferredLocale={() => {
                void controller.savePreferredLocale();
              }}
              onRequestExportUserData={() =>
                controller.setConfirmingExportUserData(true)
              }
              onRequestDeleteAccount={() =>
                controller.setConfirmingAccountDeletion(true)
              }
              onSelectionChange={controller.setSelectedConsentIds}
              onRevokeConsent={(id) => {
                void controller.revokeConsent(id);
              }}
              onOpenBatchRevoke={() => controller.setConfirmingBatchRevoke(true)}
            />
          </Card>
          <div className="account-footer-note">
            {controller.siteFooterText.trim() ? (
              <div className="account-footer-text">
                {controller.siteFooterText}
              </div>
            ) : null}
            {controller.siteICPRecordNumber ? (
              <a
                href="https://beian.miit.gov.cn/"
                target="_blank"
                rel="noreferrer"
                className="account-footer-link"
              >
                {controller.siteICPRecordNumber}
              </a>
            ) : null}
            {controller.sitePublicSecurityRecordNumber ? (
              <a
                href={`https://beian.mps.gov.cn/#/query/webSearch?code=${controller.publicSecurityRecordQueryCode}`}
                target="_blank"
                rel="noreferrer"
                className="account-footer-link"
              >
                {controller.sitePublicSecurityRecordNumber}
              </a>
            ) : null}
          </div>
        </main>
      </div>

      <Drawer
        placement="left"
        open={controller.isMobile && controller.mobileNavOpen}
        onClose={() => controller.setMobileNavOpen(false)}
        width={320}
        className="account-mobile-drawer"
        closable
      >
        <UserSidebar
          activeSection={controller.activeSection}
          avatarUrl={controller.avatarUrl}
          displayName={
            controller.effectiveDisplayName || controller.t("common.unsetShort")
          }
          contactLines={controller.contactLines}
          sectionItems={controller.sectionItems}
          loading={!controller.user}
          drawerMode
          onSectionChange={(nextSection) => {
            controller.setMobileNavOpen(false);
            controller.openSection(nextSection);
          }}
        />
      </Drawer>

      <EditDisplayNameModal
        open={controller.editingDisplayName}
        value={controller.displayNameDraft}
        saving={controller.savingDisplayName}
        onChange={controller.setDisplayNameDraft}
        onSave={() => void controller.saveDisplayName()}
        onCancel={() => {
          if (controller.savingDisplayName) {
            return;
          }
          controller.setDisplayNameDraft(controller.user?.display_name || "");
          controller.setEditingDisplayName(false);
        }}
      />

      <EditGenderModal
        open={controller.editingGender}
        value={controller.genderDraft}
        saving={controller.savingGender}
        onChange={controller.setGenderDraft}
        onSave={() => void controller.saveGender()}
        onCancel={() => {
          if (controller.savingGender) {
            return;
          }
          controller.setGenderDraft(controller.user?.gender || "");
          controller.setEditingGender(false);
        }}
      />

      <EditEmailModal
        open={controller.editingEmail}
        saving={controller.savingEmail}
        sendingCode={controller.sendingEmailCode}
        requiresCurrentCode={Boolean(controller.user?.mfa_enabled)}
        currentMFAMethod={effectiveMFAMethod}
        sendingCurrentCode={controller.sendingCurrentMFACode}
        currentCodeRemainingSeconds={controller.currentMFACodeRemainingSeconds}
        onSendCurrentCode={(currentPassword) => {
          void controller.sendCurrentMFACode(currentPassword);
        }}
        onSave={(values) => {
          void controller.saveEmail(values);
        }}
        onSendCode={(email) => {
          void controller.sendEmailChangeCode(email);
        }}
        onCancel={() => {
          if (
            controller.savingEmail ||
            controller.sendingEmailCode ||
            controller.sendingCurrentMFACode
          ) {
            return;
          }
          controller.setEditingEmail(false);
        }}
      />

      {controller.phoneVerificationEnabled ? (
        <EditPhoneModal
          open={controller.editingPhone}
          hasBoundPhone={Boolean(controller.user?.phone)}
          currentPhone={controller.user?.phone}
          saving={controller.savingPhone}
          sendingCurrentPhoneCode={controller.sendingCurrentPhoneCode}
          sendingNewPhoneCode={controller.sendingNewPhoneCode}
          requiresCurrentMFACode={Boolean(
            controller.user?.mfa_enabled &&
              controller.user?.mfa_method !== "sms",
          )}
          currentMFAMethod={controller.user?.mfa_method}
          sendingCurrentMFACode={controller.sendingCurrentMFACode}
          currentMFACodeRemainingSeconds={
            controller.currentMFACodeRemainingSeconds
          }
          onSendCurrentMFACode={(currentPassword) => {
            void controller.sendCurrentMFACode(currentPassword);
          }}
          onSave={(values) => {
            void controller.savePhone(values);
          }}
          onSendCurrentPhoneCode={() => {
            void controller.sendCurrentPhoneVerificationCode();
          }}
          onSendNewPhoneCode={(phone) => {
            void controller.sendPhoneChangeCode(phone);
          }}
          onCancel={() => {
            if (
              controller.savingPhone ||
              controller.sendingCurrentPhoneCode ||
              controller.sendingNewPhoneCode ||
              controller.sendingCurrentMFACode
            ) {
              return;
            }
            controller.setEditingPhone(false);
          }}
        />
      ) : null}

      <EditPasswordModal
        open={controller.editingPassword}
        saving={controller.savingPassword}
        requiresCurrentCode={Boolean(controller.user?.mfa_enabled)}
        currentMFAMethod={effectiveMFAMethod}
        sendingCurrentCode={controller.sendingCurrentMFACode}
        currentCodeRemainingSeconds={controller.currentMFACodeRemainingSeconds}
        onSendCurrentCode={(currentPassword) => {
          void controller.sendCurrentMFACode(currentPassword);
        }}
        onSave={(values) => {
          void controller.savePassword(values);
        }}
        onCancel={() => {
          if (controller.savingPassword || controller.sendingCurrentMFACode) {
            return;
          }
          controller.setEditingPassword(false);
        }}
      />

      <EditMFAModal
        open={controller.editingMFA}
        mode={controller.mfaAction}
        saving={controller.savingMFA}
        requiresCurrentCode={Boolean(controller.user?.mfa_enabled)}
        sendingCurrentCode={controller.sendingCurrentMFACode}
        currentCodeRemainingSeconds={controller.currentMFACodeRemainingSeconds}
        sendingTargetCode={controller.sendingTargetMFACode}
        getTargetCodeRemainingSeconds={
          controller.getTargetMFACodeRemainingSeconds
        }
        hasEmail={Boolean(controller.user?.email)}
        hasPhone={Boolean(controller.phoneVerificationEnabled && controller.user?.phone)}
        totpEnabled={controller.totpMFAEnabled}
        totpSetup={controller.totpSetup}
        loadingTotpSetup={controller.loadingTOTPSetup}
        currentMethod={effectiveMFAMethod}
        onSave={(values) => {
          void controller.saveMFA(values);
        }}
        onSendCurrentCode={(currentPassword) => {
          void controller.sendCurrentMFACode(currentPassword);
        }}
        onSendTargetCode={(currentPassword, method) => {
          void controller.sendTargetMFACode(currentPassword, method);
        }}
        onPrepareTOTPSetup={(currentPassword) => {
          void controller.prepareTOTPSetup(currentPassword);
        }}
        onCancel={() => {
          if (
            controller.savingMFA ||
            controller.loadingTOTPSetup ||
            controller.sendingCurrentMFACode ||
            controller.sendingTargetMFACode
          ) {
            return;
          }
          controller.setTotpSetup(null);
          controller.setEditingMFA(false);
        }}
      />

      <RegenerateRecoveryCodesModal
        open={controller.regeneratingRecoveryCodes}
        saving={controller.savingRegenerateRecoveryCodes}
        onSubmit={(values) => {
          void controller.regenerateRecoveryCodes(values);
        }}
        onCancel={() => {
          if (controller.savingRegenerateRecoveryCodes) {
            return;
          }
          controller.setRegeneratingRecoveryCodes(false);
        }}
      />

      <RecoveryCodesModal
        open={controller.pendingRecoveryCodes.length > 0}
        codes={controller.pendingRecoveryCodes}
        siteName={controller.siteName}
        accountEmail={controller.user?.email}
        onConfirmSaved={controller.confirmRecoveryCodesSaved}
      />

      <PasskeyManagementModals
        t={controller.t}
        userMfaEnabled={controller.user?.mfa_enabled}
        userMfaMethod={effectiveMFAMethod}
        creatingPasskey={controller.creatingPasskey}
        savingPasskey={controller.savingPasskey}
        deletingPasskey={controller.deletingPasskey}
        deletingPasskeyItem={controller.deletingPasskeyItem}
        sendingCurrentMFACode={controller.sendingCurrentMFACode}
        currentMFACodeRemainingSeconds={
          controller.currentMFACodeRemainingSeconds
        }
        createPasskeyForm={controller.createPasskeyForm}
        deletePasskeyForm={controller.deletePasskeyForm}
        onAddPasskey={(values) => {
          void controller.addPasskey(values);
        }}
        onRemovePasskey={(values) => {
          void controller.removePasskey(values);
        }}
        onSendCurrentMFACode={(currentPassword) => {
          void controller.sendCurrentMFACode(currentPassword);
        }}
        onCloseCreate={() => {
          if (controller.savingPasskey) {
            return;
          }
          controller.createPasskeyForm.resetFields();
          controller.setCreatingPasskey(false);
        }}
        onCloseDelete={() => {
          if (controller.deletingPasskey) {
            return;
          }
          controller.deletePasskeyForm.resetFields();
          controller.setDeletingPasskeyItem(null);
        }}
      />

      <PrivacyActionModals
        t={controller.t}
        userPhone={controller.user?.phone}
        confirmingExportUserData={controller.confirmingExportUserData}
        exportingUserData={controller.exportingUserData}
        confirmingAccountDeletion={controller.confirmingAccountDeletion}
        deletingAccount={controller.deletingAccount}
        sendingDeleteEmailCode={controller.sendingDeleteEmailCode}
        sendingDeletePhoneCode={controller.sendingDeletePhoneCode}
        deleteEmailRemainingSeconds={controller.deleteEmailRemainingSeconds}
        deletePhoneRemainingSeconds={controller.deletePhoneRemainingSeconds}
        exportUserDataForm={controller.exportUserDataForm}
        deleteAccountForm={controller.deleteAccountForm}
        onExportUserData={(values) => {
          void controller.exportUserData(values);
        }}
        onDeleteAccount={(values) => {
          void controller.requestAccountDeletion(values);
        }}
        onSendDeleteEmailCode={() => {
          void controller.sendDeleteAccountEmailCode();
        }}
        onSendDeletePhoneCode={() => {
          void controller.sendDeleteAccountPhoneCode();
        }}
        onCloseExport={() => {
          if (controller.exportingUserData) {
            return;
          }
          controller.exportUserDataForm.resetFields();
          controller.setConfirmingExportUserData(false);
        }}
        onCloseDelete={() => {
          if (controller.deletingAccount) {
            return;
          }
          controller.deleteAccountForm.resetFields();
          controller.setConfirmingAccountDeletion(false);
        }}
      />

      <BatchRevokeModal
        open={controller.confirmingBatchRevoke}
        count={controller.selectedConsentIds.length}
        confirming={controller.batchRevoking}
        onConfirm={() => void controller.revokeSelectedConsents()}
        onCancel={() => {
          if (controller.batchRevoking) {
            return;
          }
          controller.setConfirmingBatchRevoke(false);
        }}
      />
    </div>
  );
}
