import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import {
  batchDeleteEmailSendLogs,
  batchDeletePhoneSendLogs,
  deleteAllEmailSendLogs,
  deleteAllPhoneSendLogs,
} from "../services/adminApi";
import { useAdminI18n } from "../i18n";

export function useEmailSendLogActions(
  sessionToken: string,
  selectedLogIds: string[],
  setSelectedLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [deletingEmailSendLogs, setDeletingEmailSendLogs] = useState(false);
  const [deletingAllEmailSendLogs, setDeletingAllEmailSendLogs] = useState(false);

  const performDelete = useCallback(async () => {
    setDeletingEmailSendLogs(true);
    setError(undefined);
    try {
      await batchDeleteEmailSendLogs(sessionToken, selectedLogIds);
      messageApi.success(t("admin.deletedSelectedEmailSendLogs"));
      setSelectedLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteEmailSend"));
    } finally {
      setDeletingEmailSendLogs(false);
    }
  }, [messageApi, reload, selectedLogIds, sessionToken, setError, setSelectedLogIds, t]);

  const confirmBatchDeleteEmailSendLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedEmailSend"),
      content: t("admin.thisCannotBeUndonePlease"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDelete()
    });
  }, [performDelete, t]);

  const performDeleteAll = useCallback(async () => {
    setDeletingAllEmailSendLogs(true);
    setError(undefined);
    try {
      const res = await deleteAllEmailSendLogs(sessionToken);
      messageApi.success(t("admin.deletedAllLogsSuccess", { count: res.deleted ?? 0 }));
      setSelectedLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteAllLogs"));
    } finally {
      setDeletingAllEmailSendLogs(false);
    }
  }, [messageApi, reload, sessionToken, setError, setSelectedLogIds, t]);

  const confirmDeleteAllEmailSendLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.confirmDeleteAllLogsTitle"),
      content: t("admin.confirmDeleteAllLogsContent"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDeleteAll()
    });
  }, [performDeleteAll, t]);

  return {
    deletingEmailSendLogs,
    confirmBatchDeleteEmailSendLogs,
    deletingAllEmailSendLogs,
    confirmDeleteAllEmailSendLogs
  };
}

export function usePhoneSendLogActions(
  sessionToken: string,
  selectedLogIds: string[],
  setSelectedLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [deletingPhoneSendLogs, setDeletingPhoneSendLogs] = useState(false);
  const [deletingAllPhoneSendLogs, setDeletingAllPhoneSendLogs] = useState(false);

  const performDelete = useCallback(async () => {
    setDeletingPhoneSendLogs(true);
    setError(undefined);
    try {
      await batchDeletePhoneSendLogs(sessionToken, selectedLogIds);
      messageApi.success(t("admin.deletedSelectedSmsSendLogs"));
      setSelectedLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteSmsSend"));
    } finally {
      setDeletingPhoneSendLogs(false);
    }
  }, [messageApi, reload, selectedLogIds, sessionToken, setError, setSelectedLogIds, t]);

  const confirmBatchDeletePhoneSendLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedPhoneSend"),
      content: t("admin.thisCannotBeUndonePlease"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDelete()
    });
  }, [performDelete, t]);

  const performDeleteAll = useCallback(async () => {
    setDeletingAllPhoneSendLogs(true);
    setError(undefined);
    try {
      const res = await deleteAllPhoneSendLogs(sessionToken);
      messageApi.success(t("admin.deletedAllLogsSuccess", { count: res.deleted ?? 0 }));
      setSelectedLogIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteAllLogs"));
    } finally {
      setDeletingAllPhoneSendLogs(false);
    }
  }, [messageApi, reload, sessionToken, setError, setSelectedLogIds, t]);

  const confirmDeleteAllPhoneSendLogs = useCallback(() => {
    Modal.confirm({
      title: t("admin.confirmDeleteAllLogsTitle"),
      content: t("admin.confirmDeleteAllLogsContent"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDeleteAll()
    });
  }, [performDeleteAll, t]);

  return {
    deletingPhoneSendLogs,
    confirmBatchDeletePhoneSendLogs,
    deletingAllPhoneSendLogs,
    confirmDeleteAllPhoneSendLogs
  };
}
