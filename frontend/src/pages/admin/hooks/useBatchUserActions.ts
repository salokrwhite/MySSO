import { Input, Modal } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { createElement, useCallback, useState } from "react";
import type { ChangeEvent } from "react";
import { useAdminI18n } from "../i18n";
import {
  batchDeleteUsers as batchDeleteUsersRequest,
  batchFreezeUsers as batchFreezeUsersRequest,
  freezeUser as freezeUserRequest,
  disableUserMFA as disableUserMFARequest,
  getUserSecurityPolicy as getUserSecurityPolicyRequest,
  updateUser as updateUserRequest,
  updateUserSecurityPolicy as updateUserSecurityPolicyRequest,
  updateUserAnnouncement as updateUserAnnouncementRequest
} from "../services/adminApi";
import type { UpdateUserInput, UpdateUserSecurityPolicyInput, User, UserSecurityPolicy } from "../types";

export type BatchUserActionType = "freeze" | "unfreeze" | "delete";

export function useBatchUserActions(
  selectedUserIds: string[],
  setSelectedUserIds: (value: string[]) => void,
  reload: () => Promise<void>,
  setError: (value?: string) => void,
  messageApi: MessageInstance
) {
  const { t } = useAdminI18n();
  const [activeBatchUserAction, setActiveBatchUserAction] =
    useState<BatchUserActionType | null>(null);
  const batchActingUsers = activeBatchUserAction !== null;
  const [announcingUser, setAnnouncingUser] = useState(false);
  const [editingUser, setEditingUser] = useState(false);
  const [securityPolicyUser, setSecurityPolicyUser] = useState<User>();
  const [securityPolicy, setSecurityPolicy] = useState<UserSecurityPolicy>();
  const [loadingSecurityPolicy, setLoadingSecurityPolicy] = useState(false);
  const [updatingSecurityPolicy, setUpdatingSecurityPolicy] = useState(false);
  const [disablingMFA, setDisablingMFA] = useState(false);

  const freezeUser = useCallback(
    async (id: string, frozen: boolean) => {
      if (frozen) {
        let reason = "";
        Modal.confirm({
          className: "freeze-user-confirm-modal",
          title: t("admin.freezeUser"),
          content: createElement(Input.TextArea, {
            rows: 4,
            maxLength: 500,
            showCount: true,
            placeholder: t("admin.optionalFreezeReasonItWill"),
            onChange: (event: ChangeEvent<HTMLTextAreaElement>) => {
              reason = event.target.value;
            }
          }),
          okText: t("admin.confirmFreeze"),
          okButtonProps: { danger: true },
          cancelText: t("admin.cancel"),
          onOk: async () => {
            try {
              await freezeUserRequest(id, true, reason);
              await reload();
            } catch (err) {
              setError(err instanceof Error ? err.message : t("admin.operationFailed"));
              throw err;
            }
          }
        });
        return;
      }
      try {
        await freezeUserRequest(id, frozen, "");
        await reload();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.operationFailed"));
      }
    },
    [reload, setError, t]
  );

  const batchFreezeUsers = useCallback(
    async (frozen: boolean) => {
      if (frozen) {
        let reason = "";
        Modal.confirm({
          className: "freeze-user-confirm-modal",
          title: t("admin.batchFreezeUsers"),
          content: createElement(Input.TextArea, {
            rows: 4,
            maxLength: 500,
            showCount: true,
            placeholder: t("admin.optionalSharedFreezeReasonIt"),
            onChange: (event: ChangeEvent<HTMLTextAreaElement>) => {
              reason = event.target.value;
            }
          }),
          okText: t("admin.confirmFreeze"),
          okButtonProps: { danger: true },
          cancelText: t("admin.cancel"),
          onOk: async () => {
            setActiveBatchUserAction("freeze");
            setError(undefined);
            try {
              await batchFreezeUsersRequest(selectedUserIds, true, reason);
              messageApi.success(t("admin.selectedUsersWereFrozen"));
              setSelectedUserIds([]);
              await reload();
            } catch (err) {
              setError(err instanceof Error ? err.message : t("admin.batchOperationFailed"));
              throw err;
            } finally {
              setActiveBatchUserAction(null);
            }
          }
        });
        return;
      }
      setActiveBatchUserAction("unfreeze");
      setError(undefined);
      try {
        await batchFreezeUsersRequest(selectedUserIds, frozen, "");
        messageApi.success(
          frozen ? t("admin.selectedUsersWereFrozen") : t("admin.selectedUsersWereUnfrozen"),
        );
        setSelectedUserIds([]);
        await reload();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.batchOperationFailed"));
      } finally {
        setActiveBatchUserAction(null);
      }
    },
    [messageApi, reload, selectedUserIds, setError, setSelectedUserIds, t]
  );

  const batchDeleteUsers = useCallback(async () => {
    setActiveBatchUserAction("delete");
    setError(undefined);
    try {
      await batchDeleteUsersRequest(selectedUserIds);
      messageApi.success(t("admin.selectedUsersWereDeleted"));
      setSelectedUserIds([]);
      await reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.deleteFailed"));
    } finally {
      setActiveBatchUserAction(null);
    }
  }, [messageApi, reload, selectedUserIds, setError, setSelectedUserIds, t]);

  const confirmBatchDeleteUsers = useCallback(() => {
    Modal.confirm({
      title: t("admin.deleteTheSelectedUsers"),
      content: t("admin.deletionAlsoRemovesTheseUsers"),
      okText: t("admin.confirmDelete"),
      okButtonProps: { danger: true },
      cancelText: t("admin.cancel"),
      onOk: () => batchDeleteUsers()
    });
  }, [batchDeleteUsers, t]);

  const updateUserAnnouncement = useCallback(
    async (userId: string, enabled: boolean, content: string) => {
      setAnnouncingUser(true);
      try {
        await updateUserAnnouncementRequest(userId, enabled, content);
        messageApi.success(enabled ? t("admin.userAnnouncementSaved") : t("admin.userAnnouncementDisabled"));
        await reload();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToSaveAnnouncement"));
        throw err;
      } finally {
        setAnnouncingUser(false);
      }
    },
    [messageApi, reload, setError, t]
  );

  const updateUser = useCallback(
    async (userId: string, input: UpdateUserInput) => {
      setEditingUser(true);
      try {
        await updateUserRequest(userId, input);
        messageApi.success(t("admin.userUpdated"));
        await reload();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToUpdateUser"));
        throw err;
      } finally {
        setEditingUser(false);
      }
    },
    [messageApi, reload, setError, t]
  );

  const openSecurityPolicy = useCallback(
    async (user: User) => {
      setSecurityPolicyUser(user);
      setSecurityPolicy(user.security_policy);
      setLoadingSecurityPolicy(true);
      try {
        const result = await getUserSecurityPolicyRequest(user.id);
        setSecurityPolicy(result);
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToLoadSecurityPolicy"));
      } finally {
        setLoadingSecurityPolicy(false);
      }
    },
    [setError, t]
  );

  const closeSecurityPolicy = useCallback(() => {
    setSecurityPolicyUser(undefined);
    setSecurityPolicy(undefined);
  }, []);

  const updateUserSecurityPolicy = useCallback(
    async (userId: string, input: UpdateUserSecurityPolicyInput) => {
      setUpdatingSecurityPolicy(true);
      try {
        const result = await updateUserSecurityPolicyRequest(userId, input);
        setSecurityPolicy(result);
        messageApi.success(t("admin.userSecurityPolicySaved"));
        await reload();
        closeSecurityPolicy();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToSaveSecurityPolicy"));
        throw err;
      } finally {
        setUpdatingSecurityPolicy(false);
      }
    },
    [closeSecurityPolicy, messageApi, reload, setError, t]
  );

  const disableUserMFA = useCallback(
    async (userId: string, requireReenrollNextLogin = false) => {
      setDisablingMFA(true);
      try {
        const result = await disableUserMFARequest(
          userId,
          requireReenrollNextLogin,
        );
        setSecurityPolicy(result);
        messageApi.success(t("admin.userMfaDisabledSuccess"));
        await reload();
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToDisableUserMfa"));
      } finally {
        setDisablingMFA(false);
      }
    },
    [messageApi, reload, setError, t]
  );

  return {
    batchActingUsers,
    activeBatchUserAction,
    announcingUser,
    editingUser,
    securityPolicyUser,
    securityPolicy,
    loadingSecurityPolicy,
    updatingSecurityPolicy,
    disablingMFA,
    freezeUser,
    batchFreezeUsers,
    confirmBatchDeleteUsers,
    updateUser,
    updateUserAnnouncement,
    openSecurityPolicy,
    closeSecurityPolicy,
    updateUserSecurityPolicy,
    disableUserMFA
  };
}
