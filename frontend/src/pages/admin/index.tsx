import { Space, Spin } from "antd";
import { Suspense, useCallback, useEffect, useMemo, useState } from "react";
import { useLocation, useSearchParams } from "react-router";
import { lazyWithRetry } from "../../utils/lazyWithRetry";
import { getSettingsTabs } from "./constants";
import { Dashboard } from "./components/Dashboard";

const AppReview = lazyWithRetry(() =>
  import("./components/AppReview").then((m) => ({ default: m.AppReview })),
);
const SessionManagement = lazyWithRetry(() =>
  import("./components/SessionManagement").then((m) => ({
    default: m.SessionManagement,
  })),
);
const AuditLogsPanel = lazyWithRetry(() =>
  import("./components/AuditLogs").then((m) => ({ default: m.AuditLogsPanel })),
);
const DeveloperAccessLogsPanel = lazyWithRetry(() =>
  import("./components/DeveloperAccessLogs").then((m) => ({
    default: m.DeveloperAccessLogsPanel,
  })),
);
const UserOperationLogsPanel = lazyWithRetry(() =>
  import("./components/UserOperationLogs").then((m) => ({
    default: m.UserOperationLogsPanel,
  })),
);
const LoginHistoryPanel = lazyWithRetry(() =>
  import("./components/LoginHistory").then((m) => ({
    default: m.LoginHistoryPanel,
  })),
);
const NotificationLogsPanel = lazyWithRetry(() =>
  import("./components/NotificationLogs").then((m) => ({
    default: m.NotificationLogsPanel,
  })),
);
const GatewayPoliciesManagement = lazyWithRetry(() =>
  import("./components/GatewayPolicies").then((m) => ({
    default: m.GatewayPoliciesManagement,
  })),
);
const OrganizationsManagement = lazyWithRetry(() =>
  import("./components/OrganizationsManagement").then((m) => ({
    default: m.OrganizationsManagement,
  })),
);
const OrgEmailDomainsManagement = lazyWithRetry(() =>
  import("./components/OrgEmailDomainsManagement").then((m) => ({
    default: m.OrgEmailDomainsManagement,
  })),
);
const RiskLogsPanel = lazyWithRetry(() =>
  import("./components/RiskLogs").then((m) => ({ default: m.RiskLogsPanel })),
);
const RolesManagement = lazyWithRetry(() =>
  import("./components/RolesManagement").then((m) => ({
    default: m.RolesManagement,
  })),
);
const EmailSendLogsPanel = lazyWithRetry(() =>
  import("./components/SendLogs").then((m) => ({
    default: m.EmailSendLogsPanel,
  })),
);
const PhoneSendLogsPanel = lazyWithRetry(() =>
  import("./components/SendLogs").then((m) => ({
    default: m.PhoneSendLogsPanel,
  })),
);
const SystemSettingsPanel = lazyWithRetry(() =>
  import("./components/SystemSettings").then((m) => ({
    default: m.SystemSettingsPanel,
  })),
);
const UserManagement = lazyWithRetry(() =>
  import("./components/UserManagement").then((m) => ({
    default: m.UserManagement,
  })),
);
import { useAdminData } from "./hooks/useAdminData";
import { useAuditLogActions } from "./hooks/useAuditLogActions";
import { useAppReview } from "./hooks/useAppReview";
import { useBatchAppActions } from "./hooks/useBatchAppActions";
import { useBatchUserActions } from "./hooks/useBatchUserActions";
import { useDeveloperAccessLogActions } from "./hooks/useDeveloperAccessLogActions";
import {
  useEmailSendLogActions,
  usePhoneSendLogActions,
} from "./hooks/useSendLogActions";
import { useSystemSettings } from "./hooks/useSystemSettings";
import { useUserCreateActions } from "./hooks/useUserCreateActions";
import {
  addAdminRiskIPBlacklist,
  clearAdminUserRiskProfile,
  deleteAdminRiskEvents,
  deleteScope as deleteScopeRequest,
  fetchAdminAppAuditLogs,
  fetchAdminRiskEvents,
  fetchAdminRiskIPBlacklist,
  markAdminUserRiskFalsePositive,
  removeAdminRiskIPBlacklist,
  upsertScope as upsertScopeRequest,
} from "./services/adminApi";
import type { AdminPageType, ScopeDefinition, SettingsTabKey } from "./types";
import { readSessionToken } from "../../authSession";
import { useAdminI18n } from "./i18n";

function useResetSelectionOnDeps(
  active: boolean,
  setSelectedIds: (ids: string[]) => void,
  deps: readonly unknown[],
) {
  useEffect(() => {
    if (!active) {
      return;
    }
    setSelectedIds([]);
  }, [active, setSelectedIds, ...deps]);
}

function useClampPage(
  active: boolean,
  loading: boolean,
  page: number,
  pageSize: number,
  itemCount: number,
  total: number,
  setPage: (page: number) => void,
) {
  useEffect(() => {
    if (!active || loading || page <= 1 || itemCount > 0) {
      return;
    }
    const lastPage = Math.max(1, Math.ceil(total / pageSize));
    if (page > lastPage) {
      setPage(lastPage);
    }
  }, [active, itemCount, loading, page, pageSize, setPage, total]);
}

export function AdminPage() {
  const { t } = useAdminI18n();
  const location = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const sessionToken = readSessionToken();
  const [selectedUserIds, setSelectedUserIds] = useState<string[]>([]);
  const [selectedAppIds, setSelectedAppIds] = useState<string[]>([]);
  const [selectedAuditLogIds, setSelectedAuditLogIds] = useState<string[]>([]);
  const [selectedDeveloperAccessLogIds, setSelectedDeveloperAccessLogIds] =
    useState<string[]>([]);
  const [selectedEmailSendLogIds, setSelectedEmailSendLogIds] = useState<
    string[]
  >([]);
  const [selectedPhoneSendLogIds, setSelectedPhoneSendLogIds] = useState<
    string[]
  >([]);
  const [userPage, setUserPage] = useState(1);
  const [userPageSize, setUserPageSize] = useState(10);
  const [appPage, setAppPage] = useState(1);
  const [appPageSize, setAppPageSize] = useState(10);
  const [auditLogPage, setAuditLogPage] = useState(1);
  const [auditLogPageSize, setAuditLogPageSize] = useState(10);
  const [developerAccessLogPage, setDeveloperAccessLogPage] = useState(1);
  const [developerAccessLogPageSize, setDeveloperAccessLogPageSize] = useState(10);
  const [riskEventPage, setRiskEventPage] = useState(1);
  const [riskEventPageSize, setRiskEventPageSize] = useState(10);
  const [riskAccountPage, setRiskAccountPage] = useState(1);
  const [riskAccountPageSize, setRiskAccountPageSize] = useState(10);
  const [riskUserIDFilter, setRiskUserIDFilter] = useState("");
  const [riskEventTypeFilter, setRiskEventTypeFilter] = useState("all");
  const [riskLevelFilter, setRiskLevelFilter] = useState("all");
  const [deletingRiskEvents, setDeletingRiskEvents] = useState(false);
  const [userStatusFilter, setUserStatusFilter] = useState("all");
  const [userAccountTypeFilter, setUserAccountTypeFilter] = useState("all");
  const [userEmailKeyword, setUserEmailKeyword] = useState("");
  const [userIDKeyword, setUserIDKeyword] = useState("");
  const [appStatusFilter, setAppStatusFilter] = useState("all");
  const [appOwnerTypeFilter, setAppOwnerTypeFilter] = useState("all");
  const [appNameKeyword, setAppNameKeyword] = useState("");
  const [emailSendLogPage, setEmailSendLogPage] = useState(1);
  const [emailSendLogPageSize, setEmailSendLogPageSize] = useState(10);
  const [emailSendLogKeyword, setEmailSendLogKeyword] = useState("");
  const [phoneSendLogPage, setPhoneSendLogPage] = useState(1);
  const [phoneSendLogPageSize, setPhoneSendLogPageSize] = useState(10);
  const [phoneSendLogKeyword, setPhoneSendLogKeyword] = useState("");
  const settingsTabs = useMemo(() => getSettingsTabs(t), [t]);

  const pageType = useMemo<AdminPageType>(() => {
    if (location.pathname === "/admin/users") {
      return "users";
    }
    if (location.pathname === "/admin/sessions") {
      return "sessions";
    }
    if (location.pathname === "/admin/apps") {
      return "apps";
    }
    if (location.pathname === "/admin/gateway-policies") {
      return "gatewayPolicies";
    }
    if (location.pathname === "/admin/organizations") {
      return "organizations";
    }
    if (location.pathname === "/admin/org-email-domains") {
      return "orgEmailDomains";
    }
    if (location.pathname === "/admin/roles") {
      return "roles";
    }
    if (location.pathname === "/admin/send-logs/emails") {
      return "emailSendLogs";
    }
    if (location.pathname === "/admin/send-logs/phones") {
      return "phoneSendLogs";
    }
    if (location.pathname === "/admin/audit-logs") {
      return "auditLogs";
    }
    if (location.pathname === "/admin/org-access-logs") {
      return "developerAccessLogs";
    }
    if (location.pathname === "/admin/user-operation-logs") {
      return "userOperationLogs";
    }
    if (location.pathname === "/admin/login-history") {
      return "loginHistory";
    }
    if (location.pathname === "/admin/notification-logs") {
      return "notificationLogs";
    }
    if (location.pathname === "/admin/risk-logs") {
      return "riskLogs";
    }
    if (location.pathname === "/admin/settings") {
      return "settings";
    }
    return "dashboard";
  }, [location.pathname]);

  const activeSettingsTab = useMemo<SettingsTabKey>(() => {
    const tab = searchParams.get("tab");
    return settingsTabs.some((item) => item.key === tab)
      ? (tab as SettingsTabKey)
      : "site";
  }, [searchParams, settingsTabs]);

  const activeRiskTab = useMemo<"accounts" | "events" | "blacklist">(() => {
    const tab = searchParams.get("tab");
    if (tab === "events" || tab === "blacklist") {
      return tab;
    }
    return "accounts";
  }, [searchParams]);

  useEffect(() => {
    if (pageType !== "riskLogs") {
      return;
    }
    const current = searchParams.get("tab");
    if (current !== "accounts" && current !== "events" && current !== "blacklist") {
      setSearchParams({ tab: "accounts" }, { replace: true });
    }
  }, [pageType, searchParams, setSearchParams]);
  const usersQuery = useMemo(
    () => ({
      page: userPage,
      pageSize: userPageSize,
      emailKeyword: userEmailKeyword,
      status: userStatusFilter,
      userID: userIDKeyword,
      accountType: userAccountTypeFilter,
    }),
    [userAccountTypeFilter, userEmailKeyword, userIDKeyword, userPage, userPageSize, userStatusFilter],
  );
  const appsQuery = useMemo(
    () => ({
      page: appPage,
      pageSize: appPageSize,
      status: appStatusFilter,
      ownerType: appOwnerTypeFilter,
      nameKeyword: appNameKeyword,
    }),
    [appNameKeyword, appOwnerTypeFilter, appPage, appPageSize, appStatusFilter],
  );
  const auditLogsQuery = useMemo(
    () => ({
      page: auditLogPage,
      pageSize: auditLogPageSize,
    }),
    [auditLogPage, auditLogPageSize],
  );
  const developerAccessLogsQuery = useMemo(
    () => ({
      page: developerAccessLogPage,
      pageSize: developerAccessLogPageSize,
    }),
    [developerAccessLogPage, developerAccessLogPageSize],
  );
  const riskLogsQuery = useMemo(
    () => ({
      eventPage: riskEventPage,
      eventPageSize: riskEventPageSize,
      accountPage: riskAccountPage,
      accountPageSize: riskAccountPageSize,
      userID: riskUserIDFilter,
      eventType: riskEventTypeFilter,
      level: riskLevelFilter,
    }),
    [
      riskAccountPage,
      riskAccountPageSize,
      riskEventPage,
      riskEventPageSize,
      riskEventTypeFilter,
      riskLevelFilter,
      riskUserIDFilter,
    ],
  );

  const sendLogsQuery = useMemo(
    () => ({
      emailPage: emailSendLogPage,
      emailPageSize: emailSendLogPageSize,
      emailKeyword: emailSendLogKeyword,
      phonePage: phoneSendLogPage,
      phonePageSize: phoneSendLogPageSize,
      phoneKeyword: phoneSendLogKeyword,
    }),
    [
      emailSendLogKeyword,
      emailSendLogPage,
      emailSendLogPageSize,
      phoneSendLogKeyword,
      phoneSendLogPage,
      phoneSendLogPageSize,
    ],
  );

  const {
    users,
    usersTotal,
    dashboardSummary,
    apps,
    appsTotal,
    logs,
    logsTotal,
    developerAccessLogs,
    developerAccessLogsTotal,
    riskEvents,
    riskEventsTotal,
    riskAccountSummaries,
    riskAccountSummariesTotal,
    riskStats,
    emailSendLogs,
    emailSendLogsTotal,
    phoneSendLogs,
    phoneSendLogsTotal,
    policies,
    scopes,
    settings,
    setSettings,
    loading,
    error,
    setError,
    load,
  } = useAdminData(
    sessionToken,
    pageType,
    usersQuery,
    appsQuery,
    auditLogsQuery,
    developerAccessLogsQuery,
    riskLogsQuery,
    sendLogsQuery,
  );

  const ensureCurrentPageLoaded = useCallback(() => load(), [load]);
  const reloadCurrentPage = useCallback(
    () => load({ force: true }),
    [load],
  );

  const systemSettings = useSystemSettings(
    settings,
    setSettings,
    reloadCurrentPage,
    setError,
    pageType,
    activeSettingsTab,
  );

  const { createApp, reviewApp, deleteApp, updateApp, resetSecret, setDisabled } = useAppReview(
    reloadCurrentPage,
    setError,
  );
  const { deletingApps, confirmBatchDeleteApps } = useBatchAppActions(
    selectedAppIds,
    setSelectedAppIds,
    reloadCurrentPage,
    setError,
    systemSettings.messageApi,
  );
  const { creatingUser, createUser } = useUserCreateActions(
    reloadCurrentPage,
    setError,
    systemSettings.messageApi,
  );
  const {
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
    disableUserMFA,
  } = useBatchUserActions(
    selectedUserIds,
    setSelectedUserIds,
    reloadCurrentPage,
    setError,
    systemSettings.messageApi,
  );
  const {
    deletingAuditLogs,
    confirmBatchDeleteAuditLogs,
    deletingAllAuditLogs,
    confirmDeleteAllAuditLogs,
  } = useAuditLogActions(
    selectedAuditLogIds,
    setSelectedAuditLogIds,
    reloadCurrentPage,
    setError,
    systemSettings.messageApi,
    setAuditLogPage,
    auditLogPage,
  );
  const {
    deletingDeveloperAccessLogs,
    confirmBatchDeleteDeveloperAccessLogs,
    deletingAllDeveloperAccessLogs,
    confirmDeleteAllDeveloperAccessLogs,
  } = useDeveloperAccessLogActions(
    selectedDeveloperAccessLogIds,
    setSelectedDeveloperAccessLogIds,
    reloadCurrentPage,
    setError,
    systemSettings.messageApi,
    setDeveloperAccessLogPage,
    developerAccessLogPage,
  );
  const {
    deletingEmailSendLogs,
    confirmBatchDeleteEmailSendLogs,
    deletingAllEmailSendLogs,
    confirmDeleteAllEmailSendLogs,
  } =
    useEmailSendLogActions(
      selectedEmailSendLogIds,
      setSelectedEmailSendLogIds,
      reloadCurrentPage,
      setError,
      systemSettings.messageApi,
      setEmailSendLogPage,
      emailSendLogPage,
    );
  const {
    deletingPhoneSendLogs,
    confirmBatchDeletePhoneSendLogs,
    deletingAllPhoneSendLogs,
    confirmDeleteAllPhoneSendLogs,
  } =
    usePhoneSendLogActions(
      selectedPhoneSendLogIds,
      setSelectedPhoneSendLogIds,
      reloadCurrentPage,
      setError,
      systemSettings.messageApi,
      setPhoneSendLogPage,
      phoneSendLogPage,
    );
  const [savingScopeKey, setSavingScopeKey] = useState<string>();
  const [deletingScopeKey, setDeletingScopeKey] = useState<string>();

  const saveScope = useCallback(
    async (input: ScopeDefinition) => {
      setSavingScopeKey(input.key || "__new__");
      try {
        await upsertScopeRequest(input);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.scopeSettingsSaved"));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToSaveScope"));
      } finally {
        setSavingScopeKey(undefined);
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const deleteScope = useCallback(
    async (key: string) => {
      setDeletingScopeKey(key);
      try {
        await deleteScopeRequest(key);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.scopeDeleted"));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToDeleteScope"));
      } finally {
        setDeletingScopeKey(undefined);
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const clearRiskProfile = useCallback(
    async (userID: string) => {
      try {
        await clearAdminUserRiskProfile(userID);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.riskProfileCleared"));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToClearRiskProfile"));
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const markRiskFalsePositive = useCallback(
    async (userID: string, input: { note: string; hours: number }) => {
      try {
        await markAdminUserRiskFalsePositive(userID, input);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.markedAsFalsePositive"));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToMarkFalsePositive"));
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const deleteRiskEvents = useCallback(
    async (input: { startAt: string; endAt: string }) => {
      setDeletingRiskEvents(true);
      try {
        const result = await deleteAdminRiskEvents({
          delete_all: false,
          start_at: input.startAt,
          end_at: input.endAt,
        });
        setRiskEventPage(1);
        setRiskAccountPage(1);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.cleanedHistoricalRiskEventLogs", { count: result.deleted }));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToDeleteRiskEvent"));
      } finally {
        setDeletingRiskEvents(false);
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const blockRiskIP = useCallback(
    async (ipAddress: string, reason: string, expiresAt?: string) => {
      try {
        await addAdminRiskIPBlacklist({
          ip_address: ipAddress,
          reason,
          ...(expiresAt ? { expires_at: expiresAt } : {}),
        });
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.addedToIpBlacklist", { ip: ipAddress }));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToAddIpTo"));
        throw err;
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  const fetchUserRiskEvents = useCallback(
    async (query: { userID: string; page: number; pageSize: number; eventType: string }) => {
      try {
        return await fetchAdminRiskEvents(query);
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToLoadRiskEvents"));
        return { items: [], total: 0, page: query.page, page_size: query.pageSize };
      }
    },
    [setError, t],
  );

  const loadRiskIPBlacklist = useCallback(async () => {
    try {
      return await fetchAdminRiskIPBlacklist();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("admin.failedToLoadIpBlacklist"));
      return [];
    }
  }, [setError, t]);

  const unblockRiskIP = useCallback(
    async (ipAddress: string) => {
      try {
        await removeAdminRiskIPBlacklist(ipAddress);
        await reloadCurrentPage();
        systemSettings.messageApi.success(t("admin.removedFromIpBlacklist", { ip: ipAddress }));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("admin.failedToRemoveIpFrom"));
        throw err;
      }
    },
    [reloadCurrentPage, setError, systemSettings.messageApi, t],
  );

  useEffect(() => {
    if (!error) {
      return;
    }
    systemSettings.messageApi.error(error);
    setError(undefined);
  }, [error, setError, systemSettings.messageApi]);

  useEffect(() => {
    void ensureCurrentPageLoaded();
  }, [activeSettingsTab, ensureCurrentPageLoaded, location.pathname]);

  useResetSelectionOnDeps(pageType === "users", setSelectedUserIds, [
    userAccountTypeFilter,
    userEmailKeyword,
    userIDKeyword,
    userStatusFilter,
    userPage,
    userPageSize,
  ]);
  useClampPage(
    pageType === "users",
    loading,
    userPage,
    userPageSize,
    users.length,
    usersTotal,
    setUserPage,
  );

  useResetSelectionOnDeps(pageType === "apps", setSelectedAppIds, [
    appNameKeyword,
    appOwnerTypeFilter,
    appPage,
    appPageSize,
    appStatusFilter,
  ]);
  useClampPage(
    pageType === "apps",
    loading,
    appPage,
    appPageSize,
    apps.length,
    appsTotal,
    setAppPage,
  );

  useResetSelectionOnDeps(pageType === "auditLogs", setSelectedAuditLogIds, [
    auditLogPage,
    auditLogPageSize,
  ]);
  useClampPage(
    pageType === "auditLogs",
    loading,
    auditLogPage,
    auditLogPageSize,
    logs.length,
    logsTotal,
    setAuditLogPage,
  );

  useResetSelectionOnDeps(
    pageType === "developerAccessLogs",
    setSelectedDeveloperAccessLogIds,
    [developerAccessLogPage, developerAccessLogPageSize],
  );
  useClampPage(
    pageType === "developerAccessLogs",
    loading,
    developerAccessLogPage,
    developerAccessLogPageSize,
    developerAccessLogs.length,
    developerAccessLogsTotal,
    setDeveloperAccessLogPage,
  );

  useResetSelectionOnDeps(
    pageType === "emailSendLogs",
    setSelectedEmailSendLogIds,
    [emailSendLogKeyword, emailSendLogPage, emailSendLogPageSize],
  );
  useClampPage(
    pageType === "emailSendLogs",
    loading,
    emailSendLogPage,
    emailSendLogPageSize,
    emailSendLogs.length,
    emailSendLogsTotal,
    setEmailSendLogPage,
  );

  useResetSelectionOnDeps(
    pageType === "phoneSendLogs",
    setSelectedPhoneSendLogIds,
    [phoneSendLogKeyword, phoneSendLogPage, phoneSendLogPageSize],
  );
  useClampPage(
    pageType === "phoneSendLogs",
    loading,
    phoneSendLogPage,
    phoneSendLogPageSize,
    phoneSendLogs.length,
    phoneSendLogsTotal,
    setPhoneSendLogPage,
  );

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      {systemSettings.contextHolder}
      <Suspense
        fallback={
          <div style={{ textAlign: "center", padding: 64 }}>
            <Spin />
          </div>
        }
      >

      {pageType === "dashboard" ? (
        <Dashboard
          userCount={dashboardSummary.total_users}
          activeUsers={dashboardSummary.active_users}
          pendingApps={dashboardSummary.pending_apps}
          approvedApps={dashboardSummary.approved_apps}
          logCount={dashboardSummary.audit_logs}
          policies={policies}
          policyCount={dashboardSummary.policies}
        />
      ) : null}

      {pageType === "users" ? (
        <UserManagement
          users={users}
          usersTotal={usersTotal}
          currentPage={userPage}
          pageSize={userPageSize}
          statusFilter={userStatusFilter}
          accountTypeFilter={userAccountTypeFilter}
          emailKeyword={userEmailKeyword}
          userIDKeyword={userIDKeyword}
          onPageChange={(page, pageSize) => {
            setUserPage(page);
            setUserPageSize(pageSize);
          }}
          onStatusFilterChange={(value) => {
            setUserStatusFilter(value);
            setUserPage(1);
          }}
          onAccountTypeFilterChange={(value) => {
            setUserAccountTypeFilter(value);
            setUserPage(1);
          }}
          onEmailKeywordChange={(value) => {
            setUserEmailKeyword(value);
            setUserPage(1);
          }}
          onUserIDKeywordChange={(value) => {
            setUserIDKeyword(value);
            setUserPage(1);
          }}
          selectedUserIds={selectedUserIds}
          setSelectedUserIds={setSelectedUserIds}
          loading={batchActingUsers}
          activeBatchAction={activeBatchUserAction}
          refreshing={loading}
          creatingUser={creatingUser}
          announcingUser={announcingUser}
          editingUser={editingUser}
          onRefresh={() => void reloadCurrentPage()}
          onBatchFreeze={() => void batchFreezeUsers(true)}
          onBatchUnfreeze={() => void batchFreezeUsers(false)}
          onBatchDelete={confirmBatchDeleteUsers}
          onToggleFreeze={(id, frozen) => void freezeUser(id, frozen)}
          onCreateUser={(values) => createUser(values)}
          onUpdateUser={(userId, values) => updateUser(userId, values)}
          onUpdateAnnouncement={(userId, enabled, content) =>
            updateUserAnnouncement(userId, enabled, content)
          }
          securityPolicyUser={securityPolicyUser}
          securityPolicy={securityPolicy}
          loadingSecurityPolicy={loadingSecurityPolicy}
          updatingSecurityPolicy={updatingSecurityPolicy}
          disablingMFA={disablingMFA}
          onOpenSecurityPolicy={(user) => void openSecurityPolicy(user)}
          onCloseSecurityPolicy={closeSecurityPolicy}
          onUpdateSecurityPolicy={(userId, values) =>
            updateUserSecurityPolicy(userId, values)
          }
          onDisableUserMFA={(userId, requireReenrollNextLogin) =>
            disableUserMFA(userId, requireReenrollNextLogin)
          }
        />
      ) : null}

      {pageType === "sessions" ? <SessionManagement /> : null}

      {pageType === "apps" ? (
        <AppReview
          apps={apps}
          appsTotal={appsTotal}
          currentPage={appPage}
          pageSize={appPageSize}
          statusFilter={appStatusFilter}
          ownerTypeFilter={appOwnerTypeFilter}
          nameKeyword={appNameKeyword}
          scopes={scopes}
          selectedAppIds={selectedAppIds}
          setSelectedAppIds={setSelectedAppIds}
          deletingApps={deletingApps}
          refreshing={loading}
          onPageChange={(page, pageSize) => {
            setAppPage(page);
            setAppPageSize(pageSize);
          }}
          onStatusFilterChange={(value) => {
            setAppStatusFilter(value);
            setAppPage(1);
          }}
          onOwnerTypeFilterChange={(value) => {
            setAppOwnerTypeFilter(value);
            setAppPage(1);
          }}
          onNameKeywordChange={(value) => {
            setAppNameKeyword(value);
            setAppPage(1);
          }}
          onLoadHistory={(appID) => fetchAdminAppAuditLogs(appID)}
          onCreate={(values) => void createApp(values)}
          onReview={(id, approved, comment) =>
            void reviewApp(id, approved, comment)
          }
          onUpdate={(id, values) => void updateApp(id, values)}
          onResetSecret={(id) => resetSecret(id)}
          onSetDisabled={(id, disabled) => void setDisabled(id, disabled)}
          onDelete={(id) => void deleteApp(id)}
          onRefresh={() => void reloadCurrentPage()}
          onBatchDelete={confirmBatchDeleteApps}
        />
      ) : null}

      {pageType === "auditLogs" ? (
        <AuditLogsPanel
          logs={logs}
          logsTotal={logsTotal}
          currentPage={auditLogPage}
          pageSize={auditLogPageSize}
          selectedAuditLogIds={selectedAuditLogIds}
          setSelectedAuditLogIds={setSelectedAuditLogIds}
          deletingAuditLogs={deletingAuditLogs}
          deletingAllAuditLogs={deletingAllAuditLogs}
          refreshing={loading}
          onPageChange={(page, pageSize) => {
            setAuditLogPage(page);
            setAuditLogPageSize(pageSize);
          }}
          onBatchDelete={confirmBatchDeleteAuditLogs}
          onDeleteAll={confirmDeleteAllAuditLogs}
        />
      ) : null}

      {pageType === "developerAccessLogs" ? (
        <DeveloperAccessLogsPanel
          logs={developerAccessLogs}
          logsTotal={developerAccessLogsTotal}
          currentPage={developerAccessLogPage}
          pageSize={developerAccessLogPageSize}
          selectedLogIds={selectedDeveloperAccessLogIds}
          setSelectedLogIds={setSelectedDeveloperAccessLogIds}
          deletingLogs={deletingDeveloperAccessLogs}
          deletingAllLogs={deletingAllDeveloperAccessLogs}
          refreshing={loading}
          onPageChange={(page, pageSize) => {
            setDeveloperAccessLogPage(page);
            setDeveloperAccessLogPageSize(pageSize);
          }}
          onBatchDelete={confirmBatchDeleteDeveloperAccessLogs}
          onDeleteAll={confirmDeleteAllDeveloperAccessLogs}
        />
      ) : null}

      {pageType === "userOperationLogs" ? (
        <UserOperationLogsPanel
          messageApi={systemSettings.messageApi}
          setError={setError}
        />
      ) : null}

      {pageType === "loginHistory" ? (
        <LoginHistoryPanel
          messageApi={systemSettings.messageApi}
          setError={setError}
        />
      ) : null}

      {pageType === "notificationLogs" ? (
        <NotificationLogsPanel
          messageApi={systemSettings.messageApi}
          setError={setError}
        />
      ) : null}

      {pageType === "riskLogs" ? (
        <RiskLogsPanel
          activeTab={activeRiskTab}
          onTabChange={(nextTab) => setSearchParams({ tab: nextTab }, { replace: true })}
          accountSummaries={riskAccountSummaries}
          accountSummariesTotal={riskAccountSummariesTotal}
          accountPage={riskAccountPage}
          accountPageSize={riskAccountPageSize}
          events={riskEvents}
          eventsTotal={riskEventsTotal}
          eventPage={riskEventPage}
          eventPageSize={riskEventPageSize}
          stats={riskStats}
          userIDFilter={riskUserIDFilter}
          eventTypeFilter={riskEventTypeFilter}
          levelFilter={riskLevelFilter}
          refreshing={loading}
          deletingEvents={deletingRiskEvents}
          onRefresh={() => void reloadCurrentPage()}
          onAccountPageChange={(page, pageSize) => {
            setRiskAccountPage(page);
            setRiskAccountPageSize(pageSize);
          }}
          onEventPageChange={(page, pageSize) => {
            setRiskEventPage(page);
            setRiskEventPageSize(pageSize);
          }}
          onUserIDFilterChange={(value) => {
            setRiskUserIDFilter(value);
            setRiskAccountPage(1);
            setRiskEventPage(1);
          }}
          onEventTypeFilterChange={(value) => {
            setRiskEventTypeFilter(value);
            setRiskEventPage(1);
          }}
          onLevelFilterChange={(value) => {
            setRiskLevelFilter(value);
            setRiskAccountPage(1);
            setRiskEventPage(1);
          }}
          onClearRiskProfile={clearRiskProfile}
          onMarkFalsePositive={markRiskFalsePositive}
          onDeleteEvents={deleteRiskEvents}
          onBlockIP={blockRiskIP}
          onFetchUserEvents={fetchUserRiskEvents}
          onLoadIPBlacklist={loadRiskIPBlacklist}
          onUnblockIP={unblockRiskIP}
        />
      ) : null}

      {pageType === "emailSendLogs" ? (
        <EmailSendLogsPanel
          logs={emailSendLogs}
          totalCount={emailSendLogsTotal}
          currentPage={emailSendLogPage}
          pageSize={emailSendLogPageSize}
          keyword={emailSendLogKeyword}
          onPageChange={(page, pageSize) => {
            setEmailSendLogPage(page);
            setEmailSendLogPageSize(pageSize);
            setSelectedEmailSendLogIds([]);
          }}
          onKeywordChange={(kw) => {
            setEmailSendLogKeyword(kw);
            setEmailSendLogPage(1);
            setSelectedEmailSendLogIds([]);
          }}
          selectedLogIds={selectedEmailSendLogIds}
          setSelectedLogIds={setSelectedEmailSendLogIds}
          deletingLogs={deletingEmailSendLogs}
          deletingAllLogs={deletingAllEmailSendLogs}
          refreshing={loading}
          onRefresh={() => void reloadCurrentPage()}
          onBatchDelete={confirmBatchDeleteEmailSendLogs}
          onDeleteAll={confirmDeleteAllEmailSendLogs}
        />
      ) : null}

      {pageType === "phoneSendLogs" ? (
        <PhoneSendLogsPanel
          logs={phoneSendLogs}
          totalCount={phoneSendLogsTotal}
          currentPage={phoneSendLogPage}
          pageSize={phoneSendLogPageSize}
          keyword={phoneSendLogKeyword}
          onPageChange={(page, pageSize) => {
            setPhoneSendLogPage(page);
            setPhoneSendLogPageSize(pageSize);
            setSelectedPhoneSendLogIds([]);
          }}
          onKeywordChange={(kw) => {
            setPhoneSendLogKeyword(kw);
            setPhoneSendLogPage(1);
            setSelectedPhoneSendLogIds([]);
          }}
          selectedLogIds={selectedPhoneSendLogIds}
          setSelectedLogIds={setSelectedPhoneSendLogIds}
          deletingLogs={deletingPhoneSendLogs}
          deletingAllLogs={deletingAllPhoneSendLogs}
          refreshing={loading}
          onRefresh={() => void reloadCurrentPage()}
          onBatchDelete={confirmBatchDeletePhoneSendLogs}
          onDeleteAll={confirmDeleteAllPhoneSendLogs}
        />
      ) : null}

      {pageType === "settings" ? (
        <SystemSettingsPanel
          activeSettingsTab={activeSettingsTab}
          onTabChange={(key) => setSearchParams({ tab: key })}
          tabs={settingsTabs}
          settings={settings}
          siteForm={systemSettings.siteForm}
          smtpForm={systemSettings.smtpForm}
          verificationForm={systemSettings.verificationForm}
          intlForm={systemSettings.intlForm}
          sessionForm={systemSettings.sessionForm}
          appVersionForm={systemSettings.appVersionForm}
          smsForm={systemSettings.smsForm}
          announcementForm={systemSettings.announcementForm}
          riskForm={systemSettings.riskForm}
          rateLimitForm={systemSettings.rateLimitForm}
          logRetentionForm={systemSettings.logRetentionForm}
          notificationForm={systemSettings.notificationForm}
          redisForm={systemSettings.redisForm}
          scopes={scopes}
          savingSettings={systemSettings.savingSettings}
          savingScopeKey={savingScopeKey}
          deletingScopeKey={deletingScopeKey}
          testingEmail={systemSettings.testingEmail}
          testingSMS={systemSettings.testingSMS}
          testingRedis={systemSettings.testingRedis}
          testEmail={systemSettings.testEmail}
          setTestEmail={systemSettings.setTestEmail}
          testSMSProvider={systemSettings.testSMSProvider}
          setTestSMSProvider={systemSettings.setTestSMSProvider}
          testSMSPhone={systemSettings.testSMSPhone}
          setTestSMSPhone={systemSettings.setTestSMSPhone}
          testSMSContent={systemSettings.testSMSContent}
          setTestSMSContent={systemSettings.setTestSMSContent}
          siteLogoFieldValue={systemSettings.siteLogoFieldValue}
          backendOrigin={systemSettings.backendOrigin}
          smsProvider={
            systemSettings.smsProviderFieldValue ?? settings.sms_provider
          }
          smsTemplateProvider={
            systemSettings.smsTemplateProviderFieldValue ??
            settings.sms_template_provider
          }
          onSaveSite={() => void systemSettings.saveSiteSettings()}
          onSaveEmail={() => void systemSettings.saveEmailSettings()}
          onSaveVerification={() =>
            void systemSettings.saveVerificationSettings()
          }
          onSaveIntl={() => void systemSettings.saveIntlSettings()}
          onSaveSession={() => void systemSettings.saveSessionSettings()}
          onSaveAppVersion={() => void systemSettings.saveAppVersionSettings()}
          onSaveSMS={() => void systemSettings.saveSMSSettings()}
          onSaveAnnouncement={() =>
            void systemSettings.saveAnnouncementSettings()
          }
          onSaveRisk={() => void systemSettings.saveRiskSettings()}
          onSaveRateLimit={() => void systemSettings.saveRateLimitSettings()}
          onSaveLogRetention={() => void systemSettings.saveLogRetentionSettings()}
          onSaveNotifications={() => void systemSettings.saveNotificationSettings()}
          onSaveRedis={() => void systemSettings.saveRedisSettings()}
          onSaveScope={(scope) => void saveScope(scope)}
          onDeleteScope={(key) => void deleteScope(key)}
          onUploadSiteLogo={(file) =>
            void systemSettings.handleSiteLogoUpload(file)
          }
          onClearSiteLogo={systemSettings.clearSiteLogo}
          onSendTestEmail={() => void systemSettings.sendTestEmail()}
          onSendTestSMS={() => void systemSettings.sendTestSMS()}
          onTestRedis={() => void systemSettings.testRedis()}
        />
      ) : null}
      {pageType === "organizations" ? <OrganizationsManagement /> : null}
      {pageType === "orgEmailDomains" ? <OrgEmailDomainsManagement /> : null}
      {pageType === "roles" ? <RolesManagement /> : null}
      {pageType === "gatewayPolicies" ? (
        <GatewayPoliciesManagement scopes={scopes} />
      ) : null}
      </Suspense>
    </Space>
  );
}
