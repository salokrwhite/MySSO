import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { batchDeletePasskeyLogs } from "../services/adminApi";
import { useAdminI18n, type AdminTranslationKey } from "../i18n";

function tableLabelKey(table: string): AdminTranslationKey {
  switch (table) {
    case "passkeys":
      return "admin.boundPasskeys";
    case "passkey_registration_challenges":
      return "admin.registrationChallenges";
    case "passkey_login_challenges":
      return "admin.loginChallenges";
    default:
      return "admin.passkeyData";
  }
}

export function usePasskeyLogActions(
  sessionToken: string,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [deletingPasskeyTable, setDeletingPasskeyTable] = useState<string>();

  const performDelete = useCallback(async (table: string, recordIds: string[]) => {
    setDeletingPasskeyTable(table);
    setError(undefined);
    try {
      await batchDeletePasskeyLogs(sessionToken, table, recordIds);
      messageApi.success(t("admin.deletedSelectedRecords", { label: t(tableLabelKey(table)) }));
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeletePasskeyLogs"));
    } finally {
      setDeletingPasskeyTable(undefined);
    }
  }, [messageApi, reload, sessionToken, setError, t]);

  const confirmBatchDeletePasskeyLogs = useCallback((table: string, recordIds: string[]) => {
    Modal.confirm({
      title: t("admin.confirmDeletingSelectedRecords", { label: t(tableLabelKey(table)) }),
      content: t("admin.thisCannotBeUndonePlease"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDelete(table, recordIds)
    });
  }, [performDelete, t]);

  return {
    deletingPasskeyTable,
    confirmBatchDeletePasskeyLogs
  };
}
