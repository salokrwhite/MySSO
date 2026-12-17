import type { MessageInstance } from "antd/es/message/interface";
import {
  batchDeleteDeveloperAccessLogs,
  deleteAllDeveloperAccessLogs,
} from "../services/adminApi";
import { useLogBulkActions } from "./useLogBulkActions";

export function useDeveloperAccessLogActions(
  selectedDeveloperAccessLogIds: string[],
  setSelectedDeveloperAccessLogIds: (value: string[]) => void,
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
    selectedIds: selectedDeveloperAccessLogIds,
    setSelectedIds: setSelectedDeveloperAccessLogIds,
    reload,
    currentPage,
    setPage,
    setError,
    messageApi,
    batchDeleteRequest: batchDeleteDeveloperAccessLogs,
    deleteAllRequest: deleteAllDeveloperAccessLogs,
    i18nKeys: {
      confirmBatchTitle: "admin.permanentlyDeleteTheSelectedDeveloper",
      confirmBatchContent: "admin.administratorHardDeletionCannotBe",
      batchSuccess: "admin.selectedDeveloperAccessLogsWere",
      batchError: "admin.failedToDeleteDeveloperAccess",
    },
  });

  return {
    deletingDeveloperAccessLogs: deletingLogs,
    confirmBatchDeleteDeveloperAccessLogs: confirmBatchDelete,
    deletingAllDeveloperAccessLogs: deletingAllLogs,
    confirmDeleteAllDeveloperAccessLogs: confirmDeleteAll,
  };
}
