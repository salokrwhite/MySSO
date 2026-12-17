import { Form } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useState } from "react";
import { useVerificationCodeSender } from "../../auth/hooks/useVerificationCodeSender";
import type { CaptchaContext, CaptchaPayload } from "../../../utils/captcha";
import { useEmailCodeCooldown } from "../../../utils/emailCodeCooldown";
import {
  parseFilenameFromContentDisposition,
  triggerBlobDownload,
} from "../../../utils/fileDownload";
import {
  deleteAccountRequest,
  exportUserDataRequest,
  sendEmailCode,
  sendPhoneCode,
} from "../services/userApi";
import type { CurrentUser } from "../types";
import type { TranslateFn } from "../../../utils/authErrors";
import { translateAccountError } from "../utils/accountErrors";
import type { DeleteAccountValues, ExportUserDataValues } from "./userControllerUtils";

type UseUserPrivacyActionsArgs = {
  user?: CurrentUser | null;
  t: TranslateFn;
  messageApi: MessageInstance;
  requestCaptcha: (input: CaptchaContext) => Promise<CaptchaPayload>;
  setError: (value?: string) => void;
  redirectToLogin: () => Promise<void>;
};

export function useUserPrivacyActions({
  user,
  t,
  messageApi,
  requestCaptcha,
  setError,
  redirectToLogin,
}: UseUserPrivacyActionsArgs) {
  const [confirmingAccountDeletion, setConfirmingAccountDeletion] = useState(false);
  const [deletingAccount, setDeletingAccount] = useState(false);
  const [confirmingExportUserData, setConfirmingExportUserData] = useState(false);
  const [exportingUserData, setExportingUserData] = useState(false);
  const [sendingDeleteEmailCode, setSendingDeleteEmailCode] = useState(false);
  const [sendingDeletePhoneCode, setSendingDeletePhoneCode] = useState(false);
  const [deleteAccountForm] = Form.useForm<DeleteAccountValues>();
  const [exportUserDataForm] = Form.useForm<ExportUserDataValues>();
  const sendVerificationCode = useVerificationCodeSender(requestCaptcha);

  const deleteAccountEmailTarget = (user?.email || "").trim().toLowerCase();
  const deleteAccountPhoneTarget = (user?.phone || "").trim();
  const {
    remainingSeconds: deleteEmailRemainingSeconds,
    startCooldown: startDeleteEmailCooldown,
  } = useEmailCodeCooldown(deleteAccountEmailTarget, "delete_account");
  const {
    remainingSeconds: deletePhoneRemainingSeconds,
    startCooldown: startDeletePhoneCooldown,
  } = useEmailCodeCooldown(deleteAccountPhoneTarget, "delete_account");

  async function sendDeleteAccountEmailCode() {
    if (!deleteAccountEmailTarget) {
      messageApi.error(t("errors.emailNotBound"));
      return;
    }
    await sendVerificationCode({
      setSending: setSendingDeleteEmailCode,
      captchaContext: {
        flow: "email_code",
        purpose: "delete_account",
        target: deleteAccountEmailTarget,
      },
      send: (captchaPayload) =>
        sendEmailCode({
          email: deleteAccountEmailTarget,
          purpose: "delete_account",
          ...captchaPayload,
        }),
      onCooldown: (seconds) => {
        startDeleteEmailCooldown(seconds, deleteAccountEmailTarget);
      },
      onSuccess: () => {
        messageApi.success(t("privacy.sendDeleteEmailCodeSuccess"));
      },
      onError: (err) => {
        messageApi.error(
          translateAccountError(
            err instanceof Error
              ? err.message
              : t("privacy.sendDeleteEmailCodeFailed"),
            t,
          ),
        );
      },
    });
  }

  async function sendDeleteAccountPhoneCode() {
    if (!deleteAccountPhoneTarget) {
      messageApi.error(t("errors.phoneNotBound"));
      return;
    }
    await sendVerificationCode({
      setSending: setSendingDeletePhoneCode,
      captchaContext: {
        flow: "sms_code",
        purpose: "delete_account",
        target: deleteAccountPhoneTarget,
      },
      send: (captchaPayload) =>
        sendPhoneCode({
          phone: deleteAccountPhoneTarget,
          purpose: "delete_account",
          ...captchaPayload,
        }),
      onCooldown: (seconds) => {
        startDeletePhoneCooldown(seconds, deleteAccountPhoneTarget);
      },
      onSuccess: () => {
        messageApi.success(t("privacy.sendDeletePhoneCodeSuccess"));
      },
      onError: (err) => {
        messageApi.error(
          translateAccountError(
            err instanceof Error
              ? err.message
              : t("privacy.sendDeletePhoneCodeFailed"),
            t,
          ),
        );
      },
    });
  }

  async function requestAccountDeletion(values: DeleteAccountValues) {
    try {
      setDeletingAccount(true);
      setError(undefined);
      await deleteAccountRequest({
        current_password: values.current_password.trim(),
        email_code: values.email_code.trim(),
        phone_code: values.phone_code?.trim() || "",
      });
      setConfirmingAccountDeletion(false);
      deleteAccountForm.resetFields();
      messageApi.success(t("privacy.deleteSuccess"));
      window.setTimeout(() => {
        void redirectToLogin();
      }, 800);
    } catch (err) {
      messageApi.error(
        err instanceof Error
          ? translateAccountError(err.message, t)
          : t("privacy.deleteFailed"),
      );
    } finally {
      setDeletingAccount(false);
    }
  }

  async function exportUserData(values: ExportUserDataValues) {
    try {
      setExportingUserData(true);
      const { blob, contentDisposition } = await exportUserDataRequest({
        current_password: values.current_password.trim(),
      });
      const fileName = parseFilenameFromContentDisposition(
        contentDisposition,
        "user-data.csv",
      );
      triggerBlobDownload(blob, fileName);
      exportUserDataForm.resetFields();
      setConfirmingExportUserData(false);
      messageApi.success(t("privacy.exportSuccess"));
    } catch (err) {
      messageApi.error(
        err instanceof Error
          ? translateAccountError(err.message, t)
          : t("privacy.exportFailed"),
      );
    } finally {
      setExportingUserData(false);
    }
  }

  return {
    confirmingAccountDeletion,
    setConfirmingAccountDeletion,
    deletingAccount,
    confirmingExportUserData,
    setConfirmingExportUserData,
    exportingUserData,
    sendingDeleteEmailCode,
    sendingDeletePhoneCode,
    deleteAccountForm,
    exportUserDataForm,
    deleteEmailRemainingSeconds,
    deletePhoneRemainingSeconds,
    sendDeleteAccountEmailCode,
    sendDeleteAccountPhoneCode,
    requestAccountDeletion,
    exportUserData,
  };
}
