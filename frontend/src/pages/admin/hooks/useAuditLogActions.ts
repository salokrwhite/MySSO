import type { MessageInstance } from "antd/es/message/interface";
import {
  batchDeleteAuditLogs,
  deleteAllAuditLogs,
} from "../services/adminApi";
import { useLogBulkActions } from "./useLogBulkActions";

export function useAuditLogActions(
  selectedAuditLogIds: string[],
  setSelectedAuditLogIds: (value: string[]) => void,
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
    selectedIds: selectedAuditLogIds,
    setSelectedIds: setSelectedAuditLogIds,
    reload,
    currentPage,
    setPage,
    setError,
    messageApi,
    batchDeleteRequest: batchDeleteAuditLogs,
    deleteAllRequest: deleteAllAuditLogs,
    i18nKeys: {
      confirmBatchTitle: "admin.deleteTheSelectedAuditLogs",
      confirmBatchContent: "admin.thisCannotBeUndoneOnly",
      batchSuccess: "admin.deletedSelectedAuditLogs",
      batchError: "admin.failedToDeleteAuditLogs",
    },
  });

  return {
    deletingAuditLogs: deletingLogs,
    confirmBatchDeleteAuditLogs: confirmBatchDelete,
    deletingAllAuditLogs: deletingAllLogs,
    confirmDeleteAllAuditLogs: confirmDeleteAll,
  };
}
