import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { useAdminI18n, type AdminTranslationKey } from "../i18n";
import { dashboardSummaryCache, resetSessionScopedCache } from "../services/cache";

export type UseLogBulkActionsOptions = {
  selectedIds: string[];
  setSelectedIds: (value: string[]) => void;
  reload: () => Promise<void>;
  currentPage?: number;
  setPage?: (page: number) => void;
  setError: (value?: string) => void;
  messageApi: MessageInstance;
  batchDeleteRequest: (logIds: string[]) => Promise<unknown>;
  deleteAllRequest: () => Promise<{ deleted?: number }>;
  i18nKeys: {
    confirmBatchTitle: AdminTranslationKey;
    confirmBatchContent: AdminTranslationKey;
    batchSuccess: AdminTranslationKey;
    batchError: AdminTranslationKey;
  };
};

export function useLogBulkActions({
  selectedIds,
  setSelectedIds,
  reload,
  currentPage,
  setPage,
  setError,
  messageApi,
  batchDeleteRequest,
  deleteAllRequest,
  i18nKeys,
}: UseLogBulkActionsOptions) {
  const { t } = useAdminI18n();
  const [deletingLogs, setDeletingLogs] = useState(false);
  const [deletingAllLogs, setDeletingAllLogs] = useState(false);

  const performBatchDelete = useCallback(async () => {
    setDeletingLogs(true);
    setError(undefined);
    try {
      await batchDeleteRequest(selectedIds);
      resetSessionScopedCache(dashboardSummaryCache);
      messageApi.success(t(i18nKeys.batchSuccess));
      setSelectedIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t(i18nKeys.batchError));
    } finally {
      setDeletingLogs(false);
    }
  }, [
    batchDeleteRequest,
    i18nKeys.batchError,
    i18nKeys.batchSuccess,
    messageApi,
    reload,
    selectedIds,
    setError,
    setSelectedIds,
    t,
  ]);

  const confirmBatchDelete = useCallback(() => {
    Modal.confirm({
      title: t(i18nKeys.confirmBatchTitle),
      content: t(i18nKeys.confirmBatchContent),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performBatchDelete(),
    });
  }, [
    i18nKeys.confirmBatchContent,
    i18nKeys.confirmBatchTitle,
    performBatchDelete,
    t,
  ]);

  const performDeleteAll = useCallback(async () => {
    setDeletingAllLogs(true);
    setError(undefined);
    try {
      const res = await deleteAllRequest();
      resetSessionScopedCache(dashboardSummaryCache);
      messageApi.success(
        t("admin.deletedAllLogsSuccess", { count: res.deleted ?? 0 }),
      );
      setSelectedIds([]);
      if (setPage && currentPage && currentPage > 1) {
        setPage(1);
      } else {
        setPage?.(1);
        await reload();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteAllLogs"));
    } finally {
      setDeletingAllLogs(false);
    }
  }, [
    currentPage,
    deleteAllRequest,
    messageApi,
    reload,
    setError,
    setPage,
    setSelectedIds,
    t,
  ]);

  const confirmDeleteAll = useCallback(() => {
    Modal.confirm({
      title: t("admin.confirmDeleteAllLogsTitle"),
      content: t("admin.confirmDeleteAllLogsContent"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => performDeleteAll(),
    });
  }, [performDeleteAll, t]);

  return {
    deletingLogs,
    confirmBatchDelete,
    deletingAllLogs,
    confirmDeleteAll,
  };
}
