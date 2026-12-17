import { Button, Grid, Input, Select, Space, Typography } from "antd";
import { useEffect, useRef, useState } from "react";
import { useDebouncedValue } from "../../../../hooks/useDebouncedValue";
import type { BatchUserActionType } from "../../hooks/useBatchUserActions";
import { useAdminI18n } from "../../i18n";

type BatchActionsProps = {
  selectedCount: number;
  loading: boolean;
  activeAction?: BatchUserActionType | null;
  refreshing: boolean;
  statusFilter: string;
  onStatusFilterChange: (value: string) => void;
  accountTypeFilter: string;
  onAccountTypeFilterChange: (value: string) => void;
  emailKeyword: string;
  onEmailKeywordChange: (value: string) => void;
  userIDKeyword: string;
  onUserIDKeywordChange: (value: string) => void;
  onRefresh: () => void;
  onFreeze: () => void;
  onUnfreeze: () => void;
  onDelete: () => void;
};

export function BatchActions({
  selectedCount,
  loading,
  activeAction,
  refreshing,
  statusFilter,
  onStatusFilterChange,
  accountTypeFilter,
  onAccountTypeFilterChange,
  emailKeyword,
  onEmailKeywordChange,
  userIDKeyword,
  onUserIDKeywordChange,
  onRefresh,
  onFreeze,
  onUnfreeze,
  onDelete,
}: BatchActionsProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const [emailInput, setEmailInput] = useState(emailKeyword);
  const [userIDInput, setUserIDInput] = useState(userIDKeyword);
  const debouncedEmailInput = useDebouncedValue(emailInput, 300);
  const debouncedUserIDInput = useDebouncedValue(userIDInput, 300);
  const lastEmittedEmailRef = useRef(emailKeyword);
  const lastEmittedUserIDRef = useRef(userIDKeyword);
  const onEmailKeywordChangeRef = useRef(onEmailKeywordChange);
  onEmailKeywordChangeRef.current = onEmailKeywordChange;
  const onUserIDKeywordChangeRef = useRef(onUserIDKeywordChange);
  onUserIDKeywordChangeRef.current = onUserIDKeywordChange;

  useEffect(() => {
    if (emailKeyword !== lastEmittedEmailRef.current) {
      lastEmittedEmailRef.current = emailKeyword;
      setEmailInput(emailKeyword);
    }
  }, [emailKeyword]);

  useEffect(() => {
    if (userIDKeyword !== lastEmittedUserIDRef.current) {
      lastEmittedUserIDRef.current = userIDKeyword;
      setUserIDInput(userIDKeyword);
    }
  }, [userIDKeyword]);

  useEffect(() => {
    if (
      debouncedEmailInput === emailInput &&
      debouncedEmailInput !== lastEmittedEmailRef.current
    ) {
      lastEmittedEmailRef.current = debouncedEmailInput;
      onEmailKeywordChangeRef.current(debouncedEmailInput);
    }
  }, [debouncedEmailInput, emailInput]);

  useEffect(() => {
    if (
      debouncedUserIDInput === userIDInput &&
      debouncedUserIDInput !== lastEmittedUserIDRef.current
    ) {
      lastEmittedUserIDRef.current = debouncedUserIDInput;
      onUserIDKeywordChangeRef.current(debouncedUserIDInput);
    }
  }, [debouncedUserIDInput, userIDInput]);

  const isFreezeLoading = activeAction ? activeAction === "freeze" : loading;
  const isUnfreezeLoading = activeAction
    ? activeAction === "unfreeze"
    : loading;
  const isDeleteLoading = activeAction ? activeAction === "delete" : loading;

  return (
    <div
      style={{
        marginBottom: 16,
        width: "100%",
        display: "flex",
        justifyContent: "space-between",
        alignItems: isMobile ? "stretch" : "center",
        flexDirection: isMobile ? "column" : "row",
        gap: 12,
        flexWrap: "wrap",
      }}
    >
      <Space
        wrap={isMobile}
        size={8}
        direction={isMobile ? "vertical" : "horizontal"}
        style={{ width: isMobile ? "100%" : undefined }}
      >
        <Select
          value={statusFilter}
          style={{ width: isMobile ? "100%" : 128 }}
          onChange={onStatusFilterChange}
          options={[
            { label: t("admin.allStatuses"), value: "all" },
            { label: t("admin.active"), value: "active" },
            { label: t("admin.frozen"), value: "frozen" },
            { label: t("admin.pending"), value: "pending" },
            { label: t("admin.deleting"), value: "deleting" },
          ]}
        />
        <Select
          value={accountTypeFilter}
          style={{ width: isMobile ? "100%" : 140 }}
          onChange={onAccountTypeFilterChange}
          options={[
            { label: t("admin.allAccountTypes"), value: "all" },
            { label: t("admin.managedAccountType"), value: "managed" },
            { label: t("admin.personalAccountType"), value: "personal" },
          ]}
        />
        <Input.Search
          allowClear
          value={emailInput}
          placeholder={t("admin.searchUserEmail")}
          style={{ width: isMobile ? "100%" : 185 }}
          onChange={(event) => setEmailInput(event.target.value)}
          onSearch={(val) => {
            setEmailInput(val);
            if (val !== lastEmittedEmailRef.current) {
              lastEmittedEmailRef.current = val;
              onEmailKeywordChangeRef.current(val);
            }
          }}
        />
        <Input.Search
          allowClear
          value={userIDInput}
          placeholder={t("admin.enterExactUserId")}
          style={{ width: isMobile ? "100%" : 195 }}
          onChange={(event) => setUserIDInput(event.target.value)}
          onSearch={(val) => {
            setUserIDInput(val);
            if (val !== lastEmittedUserIDRef.current) {
              lastEmittedUserIDRef.current = val;
              onUserIDKeywordChangeRef.current(val);
            }
          }}
        />
      </Space>

      <Space
        wrap={isMobile}
        size={8}
        style={{
          width: isMobile ? "100%" : undefined,
          justifyContent: isMobile ? "flex-start" : "flex-end",
        }}
      >
        <Typography.Text type="secondary" style={{ whiteSpace: "nowrap" }}>
          {t("admin.usersSelected", { count: selectedCount })}
        </Typography.Text>
        <Button loading={refreshing} onClick={onRefresh}>
          {t("admin.refresh")}
        </Button>
        <Button
          disabled={selectedCount === 0 || (loading && !isFreezeLoading)}
          loading={isFreezeLoading}
          onClick={onFreeze}
        >
          {t("admin.batchFreeze")}
        </Button>
        <Button
          disabled={selectedCount === 0 || (loading && !isUnfreezeLoading)}
          loading={isUnfreezeLoading}
          onClick={onUnfreeze}
        >
          {t("admin.batchUnfreeze")}
        </Button>
        <Button
          danger
          disabled={selectedCount === 0 || (loading && !isDeleteLoading)}
          loading={isDeleteLoading}
          onClick={onDelete}
        >
          {t("admin.batchDelete")}
        </Button>
      </Space>
    </div>
  );
}
