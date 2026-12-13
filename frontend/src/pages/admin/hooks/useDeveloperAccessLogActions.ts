import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { batchDeleteDeveloperAccessLogs as batchDeleteDeveloperAccessLogsRequest } from "../services/adminApi";
import { useAdminI18n } from "../i18n";

export function useDeveloperAccessLogActions(
  sessionToken: string,
  selectedDeveloperAccessLogIds: string[],
  setSelectedDeveloperAccessLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance,
) {
  const { t } = useAdminI18n();
  const [deletingDeveloperAccessLogs, setDeletingDeveloperAccessLogs] =
    useState(false);

  const batchDeleteDeveloperAccessLogs = useCallback(async () => {
    setDeletingDeveloperAccessLogs(true);
    setError(undefined);
    try {
      await batchDeleteDeveloperAccessLogsRequest(
        sessionToken,
        selectedDeveloperAccessLogIds,
      );
      messageApi.success(t("admin.selectedDeveloperAccessLogsWere"));
      setSelectedDeveloperAccessLogIds([]);
      await reload();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : t("admin.failedToDeleteDeveloperAccess"),
      );
    } finally {
      setDeletingDeveloperAccessLogs(false);
    }
  }, [
    messageApi,
    reload,
    selectedDeveloperAccessLogIds,
    sessionToken,
    setError,
    setSelectedDeveloperAccessLogIds,
    t,
  ]);

  const confirmBatchDeleteDeveloperAccessLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.permanentlyDeleteTheSelectedDeveloper"),
      content: t("admin.administratorHardDeletionCannotBe"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => batchDeleteDeveloperAccessLogs(),
    });
  }, [batchDeleteDeveloperAccessLogs, t]);

  return {
    deletingDeveloperAccessLogs,
    confirmBatchDeleteDeveloperAccessLogs,
  };
}
