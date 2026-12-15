import { useCallback, useMemo, useState } from "react";
import {
  fetchAdminApps,
  fetchAdminAuditLogs,
  fetchAdminDashboardSummary,
  fetchAdminDeveloperAccessLogs,
  fetchAdminEmailSendLogs,
  fetchAdminPhoneSendLogs,
  fetchAdminPolicies,
  fetchAdminRiskAccountSummaries,
  fetchAdminRiskEvents,
  fetchAdminRiskStats,
  fetchAdminScopes,
  fetchAdminSystemSettings,
  fetchAdminUsers,
} from "../services/adminApi";
import { defaultSettings } from "../constants";
import type {
  AdminPageType,
  AdminRiskStats,
  AdminDashboardSummary,
  AppItem,
  AuditLog,
  DeveloperAccessLog,
  EmailSendLog,
  PhoneSendLog,
  Policy,
  RiskAccountSummary,
  RiskEvent,
  ScopeDefinition,
  SystemSettings,
  User,
} from "../types";

export function useAdminData(
  sessionToken: string,
  pageType: AdminPageType,
  usersQuery?: {
    page: number;
    pageSize: number;
    emailKeyword: string;
    status: string;
    userID: string;
  },
  appsQuery?: {
    page: number;
    pageSize: number;
    status: string;
    ownerType: string;
    nameKeyword: string;
  },
  auditLogsQuery?: {
    page: number;
    pageSize: number;
  },
  developerAccessLogsQuery?: {
    page: number;
    pageSize: number;
  },
  riskLogsQuery?: {
    eventPage: number;
    eventPageSize: number;
    accountPage: number;
    accountPageSize: number;
    userID: string;
    eventType: string;
    level: string;
  },
  sendLogsQuery?: {
    emailPage: number;
    emailPageSize: number;
    emailKeyword: string;
    phonePage: number;
    phonePageSize: number;
    phoneKeyword: string;
  },
) {
  const [loading, setLoading] = useState(false);
  const [users, setUsers] = useState<User[]>([]);
  const [usersTotal, setUsersTotal] = useState(0);
  const [dashboardSummary, setDashboardSummary] = useState<AdminDashboardSummary>({
    total_users: 0,
    active_users: 0,
    pending_apps: 0,
    approved_apps: 0,
    audit_logs: 0,
    policies: 0,
  });
  const [apps, setApps] = useState<AppItem[]>([]);
  const [appsTotal, setAppsTotal] = useState(0);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [logsTotal, setLogsTotal] = useState(0);
  const [developerAccessLogs, setDeveloperAccessLogs] = useState<
    DeveloperAccessLog[]
  >([]);
  const [developerAccessLogsTotal, setDeveloperAccessLogsTotal] = useState(0);
  const [riskEvents, setRiskEvents] = useState<RiskEvent[]>([]);
  const [riskEventsTotal, setRiskEventsTotal] = useState(0);
  const [riskAccountSummaries, setRiskAccountSummaries] = useState<RiskAccountSummary[]>([]);
  const [riskAccountSummariesTotal, setRiskAccountSummariesTotal] = useState(0);
  const [riskStats, setRiskStats] = useState<AdminRiskStats>({});
  const [emailSendLogs, setEmailSendLogs] = useState<EmailSendLog[]>([]);
  const [emailSendLogsTotal, setEmailSendLogsTotal] = useState(0);
  const [phoneSendLogs, setPhoneSendLogs] = useState<PhoneSendLog[]>([]);
  const [phoneSendLogsTotal, setPhoneSendLogsTotal] = useState(0);
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [scopes, setScopes] = useState<ScopeDefinition[]>([]);
  const [settings, setSettings] = useState<SystemSettings>(defaultSettings);
  const [error, setError] = useState<string>();

  const load = useCallback(async (options?: { force?: boolean }) => {
    setLoading(true);
    try {
      if (pageType === "dashboard") {
        const [nextSummary, nextPolicies] =
          await Promise.all([
            fetchAdminDashboardSummary(sessionToken, options),
            fetchAdminPolicies(sessionToken, options),
          ]);
        setDashboardSummary(nextSummary);
        setPolicies(nextPolicies);
        return;
      }

      if (pageType === "users") {
        const nextUsers = await fetchAdminUsers(sessionToken, usersQuery, options);
        setUsers(nextUsers.items);
        setUsersTotal(nextUsers.total);
        return;
      }

      if (pageType === "apps") {
        const [nextApps, nextScopes] = await Promise.all([
          fetchAdminApps(sessionToken, appsQuery, options),
          fetchAdminScopes(sessionToken, options),
        ]);
        setApps(nextApps.items);
        setAppsTotal(nextApps.total);
        setScopes(nextScopes);
        return;
      }

      if (pageType === "auditLogs") {
        const nextLogs = await fetchAdminAuditLogs(sessionToken, auditLogsQuery, options);
        setLogs(nextLogs.items);
        setLogsTotal(nextLogs.total);
        return;
      }

      if (pageType === "developerAccessLogs") {
        const nextLogs = await fetchAdminDeveloperAccessLogs(sessionToken, developerAccessLogsQuery, options);
        setDeveloperAccessLogs(nextLogs.items);
        setDeveloperAccessLogsTotal(nextLogs.total);
        return;
      }

      if (pageType === "riskLogs") {
        const [eventsResult, summariesResult, nextStats] = await Promise.all([
          fetchAdminRiskEvents(sessionToken, {
            page: riskLogsQuery?.eventPage,
            pageSize: riskLogsQuery?.eventPageSize,
            userID: riskLogsQuery?.userID,
            eventType: riskLogsQuery?.eventType,
            level: riskLogsQuery?.level,
          }),
          fetchAdminRiskAccountSummaries(sessionToken, {
            page: riskLogsQuery?.accountPage,
            pageSize: riskLogsQuery?.accountPageSize,
            userID: riskLogsQuery?.userID,
            level: riskLogsQuery?.level,
          }),
          fetchAdminRiskStats(sessionToken),
        ]);
        setRiskEvents(eventsResult.items);
        setRiskEventsTotal(eventsResult.total);
        setRiskAccountSummaries(summariesResult.items);
        setRiskAccountSummariesTotal(summariesResult.total);
        setRiskStats(nextStats);
        return;
      }

      if (pageType === "emailSendLogs") {
        const res = await fetchAdminEmailSendLogs(sessionToken, {
          page: sendLogsQuery?.emailPage,
          pageSize: sendLogsQuery?.emailPageSize,
          keyword: sendLogsQuery?.emailKeyword,
        });
        setEmailSendLogs(res.items || []);
        setEmailSendLogsTotal(
          typeof res.total === "number" ? res.total : (res.items || []).length,
        );
        return;
      }

      if (pageType === "phoneSendLogs") {
        const res = await fetchAdminPhoneSendLogs(sessionToken, {
          page: sendLogsQuery?.phonePage,
          pageSize: sendLogsQuery?.phonePageSize,
          keyword: sendLogsQuery?.phoneKeyword,
        });
        setPhoneSendLogs(res.items || []);
        setPhoneSendLogsTotal(
          typeof res.total === "number" ? res.total : (res.items || []).length,
        );
        return;
      }

      if (pageType === "gatewayPolicies") {
        setScopes(await fetchAdminScopes(sessionToken, options));
        return;
      }

      if (pageType === "settings") {
        const [nextScopes, nextSettings] = await Promise.all([
          fetchAdminScopes(sessionToken, options),
          fetchAdminSystemSettings(sessionToken, options),
        ]);
        setScopes(nextScopes);
        setSettings(nextSettings);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [appsQuery, auditLogsQuery, developerAccessLogsQuery, pageType, riskLogsQuery, sendLogsQuery, sessionToken, usersQuery]);

  const activeUsers = useMemo(() => users.filter((item) => item.status === "active").length, [users]);
  const pendingApps = useMemo(() => apps.filter((item) => item.status === "pending_review").length, [apps]);
  const approvedApps = useMemo(() => apps.filter((item) => item.status === "approved").length, [apps]);

  return {
    users,
    usersTotal,
    dashboardSummary,
    setUsers,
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
    activeUsers,
    pendingApps,
    approvedApps
  };
}
