import { Form } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useState } from "react";
import { ApiError } from "../../../api/client";
import { useEmailCodeCooldown } from "../../../utils/emailCodeCooldown";
import {
  deleteAccountRequest,
  exportUserDataRequest,
  sendEmailCode,
  sendPhoneCode,
} from "../services/userApi";
import type { CurrentUser } from "../types";
import { translateAccountError } from "../utils/accountErrors";
import type { DeleteAccountValues, ExportUserDataValues } from "./userControllerUtils";

type UseUserPrivacyActionsArgs = {
  sessionToken: string;
  user?: CurrentUser | null;
  t: (key: string, options?: Record<string, unknown>) => string;
  messageApi: MessageInstance;
  requestCaptcha: (input: {
    flow: string;
    purpose: string;
    target: string;
  }) => Promise<Record<string, unknown>>;
  setError: (value?: string) => void;
  redirectToLogin: () => Promise<void>;
};

export function useUserPrivacyActions({
  sessionToken,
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
    try {
      setSendingDeleteEmailCode(true);
      const captchaPayload = await requestCaptcha({
        flow: "email_code",
        purpose: "delete_account",
        target: deleteAccountEmailTarget,
      });
      const result = await sendEmailCode({
        email: deleteAccountEmailTarget,
        purpose: "delete_account",
        ...captchaPayload,
      });
      startDeleteEmailCooldown(
        Number(result.cooldown_seconds || 0),
        deleteAccountEmailTarget,
      );
      messageApi.success(t("privacy.sendDeleteEmailCodeSuccess"));
    } catch (err) {
      if (err instanceof ApiError) {
        const retryAfterSeconds = Number(err.payload.retry_after_seconds || 0);
        if (retryAfterSeconds > 0) {
          startDeleteEmailCooldown(retryAfterSeconds, deleteAccountEmailTarget);
          return;
        }
      }
      messageApi.error(
        translateAccountError(
          err instanceof Error
            ? err.message
            : t("privacy.sendDeleteEmailCodeFailed"),
          t,
        ),
      );
    } finally {
      setSendingDeleteEmailCode(false);
    }
  }

  async function sendDeleteAccountPhoneCode() {
    if (!deleteAccountPhoneTarget) {
      messageApi.error(t("errors.phoneNotBound"));
      return;
    }
    try {
      setSendingDeletePhoneCode(true);
      const captchaPayload = await requestCaptcha({
        flow: "sms_code",
        purpose: "delete_account",
        target: deleteAccountPhoneTarget,
      });
      const result = await sendPhoneCode(sessionToken, {
        phone: deleteAccountPhoneTarget,
        purpose: "delete_account",
        ...captchaPayload,
      });
      startDeletePhoneCooldown(
        Number(result.cooldown_seconds || 0),
        deleteAccountPhoneTarget,
      );
      messageApi.success(t("privacy.sendDeletePhoneCodeSuccess"));
    } catch (err) {
      if (err instanceof ApiError) {
        const retryAfterSeconds = Number(err.payload.retry_after_seconds || 0);
        if (retryAfterSeconds > 0) {
          startDeletePhoneCooldown(retryAfterSeconds, deleteAccountPhoneTarget);
          return;
        }
      }
      messageApi.error(
        translateAccountError(
          err instanceof Error
            ? err.message
            : t("privacy.sendDeletePhoneCodeFailed"),
          t,
        ),
      );
    } finally {
      setSendingDeletePhoneCode(false);
    }
  }

  async function requestAccountDeletion(values: DeleteAccountValues) {
    try {
      setDeletingAccount(true);
      setError(undefined);
      await deleteAccountRequest(sessionToken, {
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
      const response = await exportUserDataRequest({
        current_password: values.current_password.trim(),
      });
      const blob = await response.blob();
      const disposition = response.headers.get("Content-Disposition") || "";
      const fileNameMatch = disposition.match(/filename\*=UTF-8''([^;]+)/i);
      const fileName = fileNameMatch
        ? decodeURIComponent(fileNameMatch[1])
        : "user-data.csv";
      const downloadUrl = window.URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = downloadUrl;
      anchor.download = fileName;
      document.body.appendChild(anchor);
      anchor.click();
      anchor.remove();
      window.URL.revokeObjectURL(downloadUrl);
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
