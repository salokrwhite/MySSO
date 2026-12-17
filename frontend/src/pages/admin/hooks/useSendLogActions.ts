import type { MessageInstance } from "antd/es/message/interface";
import {
  batchDeleteEmailSendLogs,
  batchDeletePhoneSendLogs,
  deleteAllEmailSendLogs,
  deleteAllPhoneSendLogs,
} from "../services/adminApi";
import { useLogBulkActions } from "./useLogBulkActions";

export function useEmailSendLogActions(
  selectedLogIds: string[],
  setSelectedLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance,
  setPage?: (page: number) => void,
  currentPage?: number,
) {
  const {
    deletingLogs,
    confirmBatchDelete,
    deletingAllLogs,
    confirmDeleteAll,
  } = useLogBulkActions({
    selectedIds: selectedLogIds,
    setSelectedIds: setSelectedLogIds,
    reload,
    currentPage,
    setPage,
    setError,
    messageApi,
    batchDeleteRequest: batchDeleteEmailSendLogs,
    deleteAllRequest: deleteAllEmailSendLogs,
    i18nKeys: {
      confirmBatchTitle: "admin.deleteTheSelectedEmailSend",
      confirmBatchContent: "admin.thisCannotBeUndonePlease",
      batchSuccess: "admin.deletedSelectedEmailSendLogs",
      batchError: "admin.failedToDeleteEmailSend",
    },
  });

  return {
    deletingEmailSendLogs: deletingLogs,
    confirmBatchDeleteEmailSendLogs: confirmBatchDelete,
    deletingAllEmailSendLogs: deletingAllLogs,
    confirmDeleteAllEmailSendLogs: confirmDeleteAll,
  };
}

export function usePhoneSendLogActions(
  selectedLogIds: string[],
  setSelectedLogIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance,
  setPage?: (page: number) => void,
  currentPage?: number,
) {
  const {
    deletingLogs,
    confirmBatchDelete,
    deletingAllLogs,
    confirmDeleteAll,
  } = useLogBulkActions({
    selectedIds: selectedLogIds,
    setSelectedIds: setSelectedLogIds,
    reload,
    currentPage,
    setPage,
    setError,
    messageApi,
    batchDeleteRequest: batchDeletePhoneSendLogs,
    deleteAllRequest: deleteAllPhoneSendLogs,
    i18nKeys: {
      confirmBatchTitle: "admin.deleteTheSelectedPhoneSend",
      confirmBatchContent: "admin.thisCannotBeUndonePlease",
      batchSuccess: "admin.deletedSelectedSmsSendLogs",
      batchError: "admin.failedToDeleteSmsSend",
    },
  });

  return {
    deletingPhoneSendLogs: deletingLogs,
    confirmBatchDeletePhoneSendLogs: confirmBatchDelete,
    deletingAllPhoneSendLogs: deletingAllLogs,
    confirmDeleteAllPhoneSendLogs: confirmDeleteAll,
  };
}
