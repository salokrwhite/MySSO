import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import {
  batchDeleteAuditLogs as batchDeleteAuditLogsRequest,
  deleteAllAuditLogs as deleteAllAuditLogsRequest,
} from "../services/adminApi";
import { useAdminI18n } from "../i18n";

export function useAuditLogActions(
  sessionToken: string,
  selectedAuditLogIds: string[],
  setSelectedAuditLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [deletingAuditLogs, setDeletingAuditLogs] = useState(false);
  const [deletingAllAuditLogs, setDeletingAllAuditLogs] = useState(false);

  const batchDeleteAuditLogs = useCallback(async () => {
    setDeletingAuditLogs(true);
    setError(undefined);
    try {
      await batchDeleteAuditLogsRequest(sessionToken, selectedAuditLogIds);
      messageApi.success(t("admin.deletedSelectedAuditLogs"));
      setSelectedAuditLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteAuditLogs"));
    } finally {
      setDeletingAuditLogs(false);
    }
  }, [messageApi, reload, selectedAuditLogIds, sessionToken, setError, setSelectedAuditLogIds, t]);

  const confirmBatchDeleteAuditLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedAuditLogs"),
      content: t("admin.thisCannotBeUndoneOnly"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => batchDeleteAuditLogs()
    });
  }, [batchDeleteAuditLogs, t]);

  const deleteAllAuditLogs = useCallback(async () => {
    setDeletingAllAuditLogs(true);
    setError(undefined);
    try {
      const res = await deleteAllAuditLogsRequest(sessionToken);
      messageApi.success(t("admin.deletedAllLogsSuccess", { count: res.deleted ?? 0 }));
      setSelectedAuditLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteAllLogs"));
    } finally {
      setDeletingAllAuditLogs(false);
    }
  }, [messageApi, reload, sessionToken, setError, setSelectedAuditLogIds, t]);

  const confirmDeleteAllAuditLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.confirmDeleteAllLogsTitle"),
      content: t("admin.confirmDeleteAllLogsContent"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => deleteAllAuditLogs()
    });
  }, [deleteAllAuditLogs, t]);

  return {
    deletingAuditLogs,
    confirmBatchDeleteAuditLogs,
    deletingAllAuditLogs,
    confirmDeleteAllAuditLogs
  };
}
