import { Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useState } from "react";
import { batchDeleteApps as batchDeleteAppsRequest } from "../services/adminApi";
import { useAdminI18n } from "../i18n";

export function useBatchAppActions(
  selectedAppIds: string[],
  setSelectedAppIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [deletingApps, setDeletingApps] = useState(false);

  const batchDeleteApps = useCallback(async () => {
    setDeletingApps(true);
    setError(undefined);
    try {
      await batchDeleteAppsRequest(selectedAppIds);
      messageApi.success(t("admin.deletedSelectedApplications"));
      setSelectedAppIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToDeleteApplication"));
    } finally {
      setDeletingApps(false);
    }
  }, [messageApi, reload, selectedAppIds, setError, setSelectedAppIds, t]);

  const confirmBatchDeleteApps = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedApplications"),
      content: t("admin.thisPermanentlyDeletesTheSelected"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => batchDeleteApps()
    });
  }, [batchDeleteApps, t]);

  return {
    deletingApps,
    confirmBatchDeleteApps
  };
}
