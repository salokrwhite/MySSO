import {
  ApartmentOutlined,
  CheckCircleOutlined,
  CheckOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  CloseOutlined,
  DeleteOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Avatar,
  Badge,
  Button,
  Drawer,
  Empty,
  Grid,
  Popover,
  Space,
  Spin,
  Tabs,
  Tag,
  Tooltip,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  ApiError,
  api,
  forceLocalLogoutToLogin,
  getPreferredApiBase,
  getPreferredBackendOrigin,
} from "../api/client";
import {
  IDENTITY_CONTEXT_UPDATED_EVENT,
  fetchAndSyncIdentityContext,
  readIdentityContext,
  type OrgCreationApplication,
  type OrgInvitationItem,
  type StoredIdentityContext,
  type UserNotification,
} from "../identitySession";
import { formatOrgApiError } from "../utils/orgErrorMessage";
import { resolveSafeImageURL } from "../utils/safeRedirect";

export { IDENTITY_CONTEXT_UPDATED_EVENT };
const SSE_HIDDEN_CLOSE_DELAY_MS = 60_000;

export type SystemNotificationItem = {
  id: string;
  title: string;
  description: string;
  createdAt?: string;
  status?: "info" | "success" | "warning" | "error";
  isRead: boolean;
  deletable: boolean;
};

type NotificationTabKey = "all" | "invitations" | "system";

export function NotificationBell({ headless = false }: { headless?: boolean } = {}) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const hasMeasuredScreens = Object.keys(screens).length > 0;
  const isMobile = hasMeasuredScreens
    ? !screens.md
    : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [open, setOpen] = useState(false);
  const [activeTab, setActiveTab] = useState<NotificationTabKey>("all");
  const [loading, setLoading] = useState(false);
  const [actingInvitationKey, setActingInvitationKey] = useState("");
  const backendOrigin = getPreferredBackendOrigin();
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [drawerNotifications, setDrawerNotifications] = useState<UserNotification[] | null>(null);
  const [drawerInvitations, setDrawerInvitations] = useState<OrgInvitationItem[] | null>(null);
  const [drawerOrgApp, setDrawerOrgApp] = useState<OrgCreationApplication | null | undefined>(undefined);
  const inFlightReadIdsRef = useRef<Set<string>>(new Set());

  const loadDrawerNotifications = useCallback(async (silent = false) => {
    if (!silent) {
      setLoading(true);
    }
    try {
      const res = await api<{
        items?: UserNotification[];
        unread_count?: number;
        pending_invitations?: OrgInvitationItem[];
        org_creation_application?: OrgCreationApplication | null;
      }>("/me/notifications?page=1&page_size=50");
      setDrawerNotifications(res.items || []);
      if (Array.isArray(res.pending_invitations)) {
        setDrawerInvitations(res.pending_invitations);
      }
      if (res.org_creation_application !== undefined) {
        setDrawerOrgApp(res.org_creation_application);
      }
      setCtx((prev) =>
        prev
          ? {
              ...prev,
              unreadNotificationCount: res.unread_count ?? prev.unreadNotificationCount,
              pendingInvitationCount: Array.isArray(res.pending_invitations)
                ? res.pending_invitations.length
                : prev.pendingInvitationCount,
            }
          : prev,
      );
    } catch {
      // ignore transient network failures
    } finally {
      if (!silent) {
        setLoading(false);
      }
    }
  }, []);

  const refresh = useCallback(
    async (silent = false, options?: { force?: boolean; broadcastToPeers?: boolean }) => {
      if (!silent) {
        setLoading(true);
      }
      try {
        const next = await fetchAndSyncIdentityContext({
          force: options?.force ?? !silent,
          broadcastToPeers: options?.broadcastToPeers,
        });
        setCtx(next);
        if (open) {
          await loadDrawerNotifications(true);
        }
      } catch {
        // ignore transient network failures for background bell polling
      } finally {
        if (!silent) {
          setLoading(false);
        }
      }
    },
    [loadDrawerNotifications, open],
  );

  useEffect(() => {
    if (open && !headless) {
      void loadDrawerNotifications(false);
    }
  }, [headless, loadDrawerNotifications, open]);

  useEffect(() => {
    void refresh(true);
    const onUpdated = () => {
      setCtx(readIdentityContext());
    };
    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, onUpdated);
    return () => {
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, onUpdated);
    };
  }, [refresh]);

  const userId = ctx?.userId || "";

  useEffect(() => {
    if (!userId || typeof window === "undefined" || typeof EventSource === "undefined") {
      return;
    }

    const tabId = `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
    const channelName = "mysso_notifications";
    const leaseKey = `mysso_sse_leader_${userId}`;
    let es: EventSource | null = null;
    let hideTimer: number | null = null;
    let reconnectTimer: number | null = null;
    let leaseTimer: number | null = null;
    let pushJitterTimer: number | null = null;
    let closedDueToHidden = false;
    let unauthorizedClosed = false;
    let consecutiveErrors = 0;
    let isLeader = false;
    let disposed = false;
    let releaseWebLock: (() => void) | null = null;
    let bc: BroadcastChannel | null = null;

    if (typeof BroadcastChannel !== "undefined") {
      try {
        bc = new BroadcastChannel(channelName);
      } catch {
        bc = null;
      }
    }

    const clearTimers = () => {
      if (reconnectTimer !== null) {
        window.clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      if (pushJitterTimer !== null) {
        window.clearTimeout(pushJitterTimer);
        pushJitterTimer = null;
      }
    };

    const closeStream = () => {
      clearTimers();
      if (es) {
        es.close();
        es = null;
      }
    };

    const releaseLeadership = () => {
      closeStream();
      isLeader = false;
      if (releaseWebLock) {
        const rel = releaseWebLock;
        releaseWebLock = null;
        rel();
      }
      if (leaseTimer !== null) {
        window.clearInterval(leaseTimer);
        leaseTimer = null;
      }
      try {
        const raw = localStorage.getItem(leaseKey);
        if (raw) {
          const parsed = JSON.parse(raw) as { tabId?: string };
          if (parsed.tabId === tabId) {
            localStorage.removeItem(leaseKey);
          }
        }
      } catch {
        // ignore storage errors
      }
    };

    const handlePushEventFromLeader = () => {
      if (pushJitterTimer !== null) {
        return;
      }
      const jitterMs = 150 + Math.floor(Math.random() * 450);
      pushJitterTimer = window.setTimeout(() => {
        pushJitterTimer = null;
        if (disposed) {
          return;
        }
        // Leader fetches /me once and broadcasts the synced context to all follower tabs via BroadcastChannel (0 HTTP in followers).
        void refresh(true, { force: true, broadcastToPeers: true });
      }, jitterMs);
    };

    const handleSessionInvalidated = (broadcastToPeers: boolean) => {
      unauthorizedClosed = true;
      releaseLeadership();
      if (broadcastToPeers && bc) {
        try {
          bc.postMessage({ type: "auth_invalidated", userId, sender: tabId });
        } catch {
          // ignore BroadcastChannel errors
        }
      }
      forceLocalLogoutToLogin();
    };

    if (bc) {
      bc.onmessage = (
        ev: MessageEvent<{ type?: string; userId?: string; sender?: string }>,
      ) => {
        if (
          disposed ||
          !ev.data ||
          ev.data.userId !== userId ||
          ev.data.sender === tabId
        ) {
          return;
        }
        if (ev.data.type === "auth_invalidated") {
          handleSessionInvalidated(false);
        }
      };
    }

    const scheduleReconnect = () => {
      if (disposed || unauthorizedClosed || closedDueToHidden || !isLeader) {
        return;
      }
      clearTimers();
      const baseMs = Math.min(30_000, 2_000 * Math.pow(2, consecutiveErrors));
      const jitterMs = Math.floor(Math.random() * 1_000);
      reconnectTimer = window.setTimeout(() => {
        reconnectTimer = null;
        connectStream();
      }, baseMs + jitterMs);
    };

    const connectStream = () => {
      if (
        disposed ||
        unauthorizedClosed ||
        closedDueToHidden ||
        !isLeader ||
        es
      ) {
        return;
      }
      const streamUrl = `${getPreferredApiBase()}/me/notifications/stream`;
      const nextEs = new EventSource(streamUrl, { withCredentials: true });
      nextEs.onopen = () => {
        consecutiveErrors = 0;
      };
      nextEs.addEventListener("notification", (ev: MessageEvent<string>) => {
        if (disposed) return;
        try {
          const payload = JSON.parse(ev.data || "{}") as { type?: string };
          if (
            payload.type === "session_logout" ||
            payload.type === "auth_invalidated"
          ) {
            handleSessionInvalidated(true);
            return;
          }
          if (payload.type === "session_revoked") {
            void fetchAndSyncIdentityContext({ force: true, broadcastToPeers: true }).catch((err) => {
              if (
                err instanceof ApiError &&
                (err.status === 401 || err.status === 403)
              ) {
                handleSessionInvalidated(true);
              }
            });
            return;
          }
        } catch {
          // treat non-JSON event as standard notification refresh
        }
        handlePushEventFromLeader();
      });
      nextEs.onerror = () => {
        if (disposed) return;
        closeStream();
        consecutiveErrors += 1;
        void fetchAndSyncIdentityContext({ force: true, broadcastToPeers: true }).catch((err) => {
          if (
            err instanceof ApiError &&
            (err.status === 401 || err.status === 403)
          ) {
            handleSessionInvalidated(true);
          }
        });
        scheduleReconnect();
      };
      es = nextEs;
    };

    const acquireLeadership = () => {
      if (disposed || unauthorizedClosed || closedDueToHidden || isLeader) {
        return;
      }
      const locksApi = (
        navigator as Navigator & {
          locks?: {
            request: (
              name: string,
              callback: () => Promise<void>,
            ) => Promise<void>;
          };
        }
      ).locks;

      if (locksApi && typeof locksApi.request === "function") {
        void locksApi
          .request(`mysso_sse_leader_${userId}`, () => {
            if (disposed || unauthorizedClosed || closedDueToHidden) {
              return Promise.resolve();
            }
            isLeader = true;
            connectStream();
            return new Promise<void>((resolve) => {
              releaseWebLock = resolve;
            });
          })
          .catch(() => undefined);
        return;
      }

      // Fallback lease via localStorage when Web Locks API is unavailable
      const tryClaimLease = () => {
        if (disposed || unauthorizedClosed || closedDueToHidden) {
          return;
        }
        const now = Date.now();
        try {
          const raw = localStorage.getItem(leaseKey);
          const current = raw
            ? (JSON.parse(raw) as { tabId?: string; expiresAt?: number })
            : null;
          if (
            !current ||
            current.tabId === tabId ||
            !current.expiresAt ||
            current.expiresAt < now
          ) {
            localStorage.setItem(
              leaseKey,
              JSON.stringify({ tabId, expiresAt: now + 15_000 }),
            );
            if (!isLeader) {
              isLeader = true;
              connectStream();
            }
          } else if (isLeader) {
            closeStream();
            isLeader = false;
          }
        } catch {
          if (!isLeader) {
            isLeader = true;
            connectStream();
          }
        }
      };
      tryClaimLease();
      if (leaseTimer === null) {
        leaseTimer = window.setInterval(tryClaimLease, 6_000);
      }
    };

    const onVisibilityChange = () => {
      if (disposed) return;
      if (document.visibilityState === "hidden") {
        if (hideTimer !== null) {
          window.clearTimeout(hideTimer);
        }
        hideTimer = window.setTimeout(() => {
          hideTimer = null;
          if (!disposed && document.visibilityState === "hidden") {
            closedDueToHidden = true;
            releaseLeadership();
          }
        }, SSE_HIDDEN_CLOSE_DELAY_MS);
      } else if (document.visibilityState === "visible") {
        if (hideTimer !== null) {
          window.clearTimeout(hideTimer);
          hideTimer = null;
        }
        if (closedDueToHidden || !isLeader) {
          closedDueToHidden = false;
          acquireLeadership();
          void fetchAndSyncIdentityContext({ force: true, broadcastToPeers: true })
            .then((next) => {
              if (!disposed) setCtx(next);
            })
            .catch((err) => {
              if (
                err instanceof ApiError &&
                (err.status === 401 || err.status === 403)
              ) {
                handleSessionInvalidated(true);
              }
            });
        }
      }
    };

    if (document.visibilityState !== "hidden") {
      acquireLeadership();
    } else {
      closedDueToHidden = true;
    }

    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      disposed = true;
      document.removeEventListener("visibilitychange", onVisibilityChange);
      if (hideTimer !== null) {
        window.clearTimeout(hideTimer);
        hideTimer = null;
      }
      releaseLeadership();
      if (bc) {
        bc.close();
        bc = null;
      }
    };
  }, [refresh, userId]);

  const invitations: OrgInvitationItem[] = useMemo(
    () => drawerInvitations ?? ctx?.pendingInvitations ?? [],
    [ctx, drawerInvitations],
  );

  const systemMessages: SystemNotificationItem[] = useMemo(() => {
    const list: SystemNotificationItem[] = [];
    const app =
      drawerOrgApp !== undefined ? drawerOrgApp : ctx?.orgCreationApplication;
    if (app?.status === "pending") {
      list.push({
        id: `org-app-pending-${app.submitted_at}`,
        title: t("notifications.orgAppPendingTitle"),
        description: t("notifications.orgAppPendingDesc", {
          orgName: app.org_name,
        }),
        createdAt: app.submitted_at,
        status: "warning",
        isRead: true,
        deletable: false,
      });
    }
    for (const notif of drawerNotifications ?? ctx?.notifications ?? []) {
      const orgName = notif.org_name || notif.org_id || "";
      const isRead = Boolean(notif.read_at);
      if (notif.type === "org_member_removed") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberRemovedTitle"),
          description: t("notifications.orgMemberRemovedDesc", {
            orgName,
          }),
          createdAt: notif.created_at,
          status: "error",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_member_suspended") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberSuspendedTitle"),
          description: t("notifications.orgMemberSuspendedDesc", {
            orgName,
          }),
          createdAt: notif.created_at,
          status: "warning",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_member_enabled") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberEnabledTitle"),
          description: t("notifications.orgMemberEnabledDesc", {
            orgName,
          }),
          createdAt: notif.created_at,
          status: "success",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_creation_approved") {
        list.push({
          id: notif.id,
          title: t("notifications.orgAppApprovedTitle"),
          description:
            notif.body ||
            t("notifications.orgAppApprovedDesc", {
              orgName,
            }),
          createdAt: notif.created_at,
          status: "success",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_creation_rejected") {
        list.push({
          id: notif.id,
          title: t("notifications.orgAppRejectedTitle"),
          description:
            notif.body ||
            t("notifications.orgAppRejectedDesc", {
              orgName,
            }),
          createdAt: notif.created_at,
          status: "error",
          isRead,
          deletable: isRead,
        });
      } else {
        list.push({
          id: notif.id,
          title: notif.title || notif.type,
          description: notif.body || "",
          createdAt: notif.created_at,
          status: "info",
          isRead,
          deletable: isRead,
        });
      }
    }
    return list;
  }, [ctx, t]);

  const unreadServerIds = useMemo(
    () => (ctx?.notifications || []).filter((n) => !n.read_at).map((n) => n.id),
    [ctx?.notifications],
  );

  const readSystemIds = useMemo(
    () => systemMessages.filter((m) => m.deletable).map((m) => m.id),
    [systemMessages],
  );

  useEffect(() => {
    if (!open || unreadServerIds.length === 0) return;
    const pendingIds = unreadServerIds.filter(
      (id) => !inFlightReadIdsRef.current.has(id),
    );
    if (pendingIds.length === 0) return;
    pendingIds.forEach((id) => inFlightReadIdsRef.current.add(id));
    void api("/me/notifications/read", {
      method: "POST",
      body: JSON.stringify({ ids: pendingIds }),
    })
      .then(() => refresh(true, { force: true, broadcastToPeers: true }))
      .catch(() => {
        // ignore transient read-sync failure
      })
      .finally(() => {
        pendingIds.forEach((id) => inFlightReadIdsRef.current.delete(id));
      });
  }, [open, refresh, unreadServerIds]);

  async function handleDismissNotification(id: string) {
    try {
      await api(`/me/notifications/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      await refresh(true, { force: true, broadcastToPeers: true });
    } catch (err) {
      messageApi.error(
        formatOrgApiError(
          t,
          err,
          t("notifications.actionFailed"),
        ),
      );
    }
  }

  async function handleClearReadNotifications() {
    if (readSystemIds.length === 0) return;
    try {
      await api("/me/notifications/clear-read", {
        method: "POST",
      });
      await refresh(true, { force: true, broadcastToPeers: true });
      messageApi.success(
        t("notifications.clearedRead"),
      );
    } catch (err) {
      messageApi.error(
        formatOrgApiError(
          t,
          err,
          t("notifications.actionFailed"),
        ),
      );
    }
  }

  const badgeCount =
    (drawerInvitations !== null
      ? drawerInvitations.length
      : (ctx?.pendingInvitationCount ?? invitations.length)) +
    (ctx?.unreadNotificationCount ?? unreadServerIds.length);

  async function handleInvitationAction(
    inv: OrgInvitationItem,
    action: "accept" | "decline",
  ) {
    const key = inv.id || inv.token;
    if (!key) return;
    setActingInvitationKey(key);
    try {
      const endpoint = inv.id
        ? `/me/invitations/${encodeURIComponent(inv.id)}/${action}`
        : `/invitations/${encodeURIComponent(inv.token)}/${action}`;
      await api(endpoint, {
        method: "POST",
      });
      messageApi.success(
        action === "accept"
          ? t("orgSection.invitationAccepted")
          : t("orgSection.invitationDeclined"),
      );
      await refresh(false);
      window.dispatchEvent(new CustomEvent(IDENTITY_CONTEXT_UPDATED_EVENT));
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setActingInvitationKey("");
    }
  }

  function formatTime(value?: string) {
    if (!value) return "";
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return "";
    return d.toLocaleString();
  }

  function renderInvitationItem(inv: OrgInvitationItem) {
    const orgName = inv.org_name || inv.org_slug || inv.org_id;
    const invKey = inv.id || inv.token;
    const isActing = Boolean(invKey) && actingInvitationKey === invKey;
    const safeLogo = resolveSafeImageURL(inv.org_logo_url, backendOrigin);
    return (
      <div key={inv.id} className="notification-popover-item">
        <Avatar
          size={36}
          src={safeLogo || undefined}
          icon={<ApartmentOutlined />}
          style={{ flexShrink: 0, backgroundColor: "#e6f4ff", color: "#1677ff" }}
        />
        <div className="notification-popover-item-body">
          <div className="notification-popover-item-top">
            <Typography.Text strong ellipsis>
              {orgName}
            </Typography.Text>
            <Tag color="blue" style={{ marginInlineEnd: 0, flexShrink: 0 }}>
              {t("notifications.invitationTag")}
            </Tag>
          </div>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {t("notifications.invitationDesc", {
              orgName,
            })}
          </Typography.Text>
          {inv.expires_at ? (
            <Typography.Text type="secondary" style={{ fontSize: 11 }}>
              {t("orgWorkspace.expiresAt")}: {formatTime(inv.expires_at)}
            </Typography.Text>
          ) : null}
          <Space size={8} style={{ marginTop: 6 }}>
            <Button
              type="primary"
              size="small"
              icon={<CheckOutlined />}
              loading={isActing}
              disabled={Boolean(actingInvitationKey) && !isActing}
              onClick={() => void handleInvitationAction(inv, "accept")}
            >
              {t("orgSection.accept")}
            </Button>
            <Button
              size="small"
              icon={<CloseOutlined />}
              disabled={Boolean(actingInvitationKey)}
              onClick={() => void handleInvitationAction(inv, "decline")}
            >
              {t("orgSection.decline")}
            </Button>
          </Space>
        </div>
      </div>
    );
  }

  function renderSystemItem(item: SystemNotificationItem) {
    const icon =
      item.status === "success" ? (
        <CheckCircleOutlined style={{ color: "#52c41a", fontSize: 18 }} />
      ) : item.status === "error" ? (
        <CloseCircleOutlined style={{ color: "#ff4d4f", fontSize: 18 }} />
      ) : (
        <ClockCircleOutlined style={{ color: "#faad14", fontSize: 18 }} />
      );
    return (
      <div key={item.id} className="notification-popover-item">
        <div className="notification-popover-status-icon">{icon}</div>
        <div className="notification-popover-item-body">
          <div className="notification-popover-item-top">
            <Typography.Text strong>{item.title}</Typography.Text>
            {item.deletable ? (
              <Tooltip
                title={t("notifications.deleteMessage")}
              >
                <Button
                  type="text"
                  size="small"
                  icon={<DeleteOutlined />}
                  style={{ color: "#8c8c8c", flexShrink: 0 }}
                  onClick={(e) => {
                    e.stopPropagation();
                    void handleDismissNotification(item.id);
                  }}
                />
              </Tooltip>
            ) : null}
          </div>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {item.description}
          </Typography.Text>
          {item.createdAt ? (
            <Typography.Text type="secondary" style={{ fontSize: 11 }}>
              {formatTime(item.createdAt)}
            </Typography.Text>
          ) : null}
        </div>
      </div>
    );
  }

  const totalAll = invitations.length + systemMessages.length;

  function renderList(tab: NotificationTabKey) {
    const showInvitations = tab === "all" || tab === "invitations";
    const showSystem = tab === "all" || tab === "system";
    const hasItems =
      (showInvitations && invitations.length > 0) ||
      (showSystem && systemMessages.length > 0);

    if (loading && !hasItems) {
      return (
        <div className="notification-popover-empty">
          <Spin size="small" />
        </div>
      );
    }

    if (!hasItems) {
      const emptyText =
        tab === "invitations"
          ? t("notifications.emptyInvitations")
          : tab === "system"
            ? t("notifications.emptySystem")
            : t("notifications.emptyAll");
      return (
        <div className="notification-popover-empty">
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={emptyText} />
        </div>
      );
    }

    return (
      <div className="notification-popover-list">
        {showInvitations ? invitations.map(renderInvitationItem) : null}
        {showSystem ? systemMessages.map(renderSystemItem) : null}
      </div>
    );
  }

  const popoverContent = (
    <div
      className={`notification-popover${isMobile ? " notification-popover--mobile" : ""}`}
    >
      {isMobile ? (
        <div className="notification-mobile-handle" aria-hidden="true" />
      ) : null}
      <div className="notification-popover-header">
        <Space size={8}>
          <Typography.Text strong style={{ fontSize: isMobile ? 16 : 15 }}>
            {t("notifications.title")}
          </Typography.Text>
          {badgeCount > 0 ? (
            <Tag color="processing" style={{ marginInlineEnd: 0 }}>
              {t("notifications.pendingCount", {
                count: badgeCount,
              })}
            </Tag>
          ) : null}
        </Space>
        <Space size={4}>
          {readSystemIds.length > 0 ? (
            <Button
              type="text"
              size="small"
              onClick={handleClearReadNotifications}
            >
              {t("notifications.clearRead")}
            </Button>
          ) : null}
          <Button
            type="text"
            size="small"
            icon={<ReloadOutlined spin={loading} />}
            onClick={() => void refresh(false)}
            aria-label={t("notifications.refresh")}
          />
          {isMobile ? (
            <Button
              type="text"
              size="small"
              icon={<CloseOutlined />}
              onClick={() => setOpen(false)}
              aria-label={t("common.cancel")}
            />
          ) : null}
        </Space>
      </div>

      <Tabs
        activeKey={activeTab}
        onChange={(k) => setActiveTab(k as NotificationTabKey)}
        centered
        size={isMobile ? "middle" : "small"}
        className="notification-popover-tabs"
        items={[
          {
            key: "all",
            label: `${t("notifications.tabAll")}${totalAll > 0 ? ` (${totalAll})` : ""}`,
            children: renderList("all"),
          },
          {
            key: "invitations",
            label: `${t("notifications.tabInvitations")}${invitations.length > 0 ? ` (${invitations.length})` : ""}`,
            children: renderList("invitations"),
          },
          {
            key: "system",
            label: `${t("notifications.tabSystem")}${systemMessages.length > 0 ? ` (${systemMessages.length})` : ""}`,
            children: renderList("system"),
          },
        ]}
      />
    </div>
  );

  const triggerNode = (
    <span className="notification-bell-wrap">
      <Badge count={badgeCount} size="small" offset={[6, 2]}>
        <Button
          type="link"
          className="notification-bell-text-trigger"
          onClick={
            isMobile
              ? () => {
                  setOpen(true);
                  void refresh(false);
                }
              : undefined
          }
        >
          {t("notifications.title")}
        </Button>
      </Badge>
    </span>
  );

  if (headless) {
    return null;
  }

  return (
    <>
      {contextHolder}
      {isMobile ? (
        <>
          {triggerNode}
          <Drawer
            placement="bottom"
            open={open}
            onClose={() => setOpen(false)}
            closable={false}
            height="72vh"
            className="notification-mobile-drawer"
            styles={{
              wrapper: {
                borderRadius: "18px 18px 0 0",
                overflow: "hidden",
              },
              body: {
                padding: 0,
                display: "flex",
                flexDirection: "column",
                height: "100%",
              },
            }}
          >
            {popoverContent}
          </Drawer>
        </>
      ) : (
        <Popover
          open={open}
          onOpenChange={(nextOpen) => {
            setOpen(nextOpen);
            if (nextOpen) {
              void refresh(false);
            }
          }}
          trigger="click"
          placement="bottomRight"
          arrow={false}
          content={popoverContent}
          styles={{
            container: {
              padding: 0,
              width: 380,
              maxWidth: "calc(100vw - 24px)",
              borderRadius: 12,
              overflow: "hidden",
            },
          }}
        >
          {triggerNode}
        </Popover>
      )}
    </>
  );
}
