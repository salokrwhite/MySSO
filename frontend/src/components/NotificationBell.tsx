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
  getPreferredApiBase,
  getPreferredBackendOrigin,
} from "../api/client";
import {
  IDENTITY_CONTEXT_UPDATED_EVENT,
  fetchAndSyncIdentityContext,
  readIdentityContext,
  type OrgInvitationItem,
  type StoredIdentityContext,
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

export function NotificationBell() {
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
  const inFlightReadIdsRef = useRef<Set<string>>(new Set());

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
      } catch {
        // ignore transient network failures for background bell polling
      } finally {
        if (!silent) {
          setLoading(false);
        }
      }
    },
    [],
  );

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
        } catch {
          // treat non-JSON event as standard notification refresh
        }
        handlePushEventFromLeader();
      });
      nextEs.onerror = () => {
        if (disposed) return;
        closeStream();
        consecutiveErrors += 1;
        if (consecutiveErrors >= 3) {
          void fetchAndSyncIdentityContext({ force: true, broadcastToPeers: true }).catch((err) => {
            if (
              err instanceof ApiError &&
              (err.status === 401 || err.status === 403)
            ) {
              handleSessionInvalidated(true);
            }
          });
        }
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
          void refresh(true);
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
    () => ctx?.pendingInvitations || [],
    [ctx],
  );

  const systemMessages: SystemNotificationItem[] = useMemo(() => {
    const list: SystemNotificationItem[] = [];
    const app = ctx?.orgCreationApplication;
    if (app?.status === "pending") {
      list.push({
        id: `org-app-pending-${app.submitted_at}`,
        title: t("notifications.orgAppPendingTitle", {
          defaultValue: "组织创建权限审核中",
        }),
        description: t("notifications.orgAppPendingDesc", {
          orgName: app.org_name,
          defaultValue: `您提交的「${app.org_name}」创建权限申请正在等待管理员审核。`,
        }),
        createdAt: app.submitted_at,
        status: "warning",
        isRead: true,
        deletable: false,
      });
    }
    for (const notif of ctx?.notifications || []) {
      const orgName = notif.org_name || notif.org_id || "";
      const isRead = Boolean(notif.read_at);
      if (notif.type === "org_member_removed") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberRemovedTitle", {
            defaultValue: "您已被移出组织",
          }),
          description: t("notifications.orgMemberRemovedDesc", {
            orgName,
            defaultValue: `您已被管理员移出「${orgName}」，相关组织访问权限已同步回收。`,
          }),
          createdAt: notif.created_at,
          status: "error",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_member_suspended") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberSuspendedTitle", {
            defaultValue: "组织成员身份已被禁用",
          }),
          description: t("notifications.orgMemberSuspendedDesc", {
            orgName,
            defaultValue: `您在「${orgName}」的成员身份已被管理员禁用，暂时无法进入组织工作台或访问本组织应用。`,
          }),
          createdAt: notif.created_at,
          status: "warning",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_member_enabled") {
        list.push({
          id: notif.id,
          title: t("notifications.orgMemberEnabledTitle", {
            defaultValue: "组织成员身份已恢复启用",
          }),
          description: t("notifications.orgMemberEnabledDesc", {
            orgName,
            defaultValue: `您在「${orgName}」的成员身份已被管理员重新启用，相关组织与应用访问权限已恢复。`,
          }),
          createdAt: notif.created_at,
          status: "success",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_creation_approved") {
        list.push({
          id: notif.id,
          title: t("notifications.orgAppApprovedTitle", {
            defaultValue: "组织创建权限已通过",
          }),
          description:
            notif.body ||
            t("notifications.orgAppApprovedDesc", {
              orgName,
              defaultValue: `您提交的「${orgName}」创建权限申请已审核通过，现在可以创建企业组织。`,
            }),
          createdAt: notif.created_at,
          status: "success",
          isRead,
          deletable: isRead,
        });
      } else if (notif.type === "org_creation_rejected") {
        list.push({
          id: notif.id,
          title: t("notifications.orgAppRejectedTitle", {
            defaultValue: "组织创建权限申请未通过",
          }),
          description:
            notif.body ||
            t("notifications.orgAppRejectedDesc", {
              orgName,
              defaultValue: `您提交的「${orgName}」创建权限申请未通过审核，可修改材料后重新提交。`,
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
          t("notifications.actionFailed", { defaultValue: "操作失败，请重试" }),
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
        t("notifications.clearedRead", { defaultValue: "已清空已读消息" }),
      );
    } catch (err) {
      messageApi.error(
        formatOrgApiError(
          t,
          err,
          t("notifications.actionFailed", { defaultValue: "操作失败，请重试" }),
        ),
      );
    }
  }

  const badgeCount =
    invitations.length + (ctx?.unreadNotificationCount ?? unreadServerIds.length);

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
              {t("notifications.invitationTag", { defaultValue: "企业邀请" })}
            </Tag>
          </div>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {t("notifications.invitationDesc", {
              orgName,
              defaultValue: `邀请您加入「${orgName}」企业工作台`,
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
                title={t("notifications.deleteMessage", {
                  defaultValue: "删除消息",
                })}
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
          ? t("notifications.emptyInvitations", { defaultValue: "暂无企业邀请" })
          : tab === "system"
            ? t("notifications.emptySystem", { defaultValue: "暂无系统通知" })
            : t("notifications.emptyAll", { defaultValue: "暂无新消息" });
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
            {t("notifications.title", { defaultValue: "消息通知" })}
          </Typography.Text>
          {badgeCount > 0 ? (
            <Tag color="processing" style={{ marginInlineEnd: 0 }}>
              {t("notifications.pendingCount", {
                count: badgeCount,
                defaultValue: `${badgeCount} 条待处理`,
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
              {t("notifications.clearRead", { defaultValue: "清空已读" })}
            </Button>
          ) : null}
          <Button
            type="text"
            size="small"
            icon={<ReloadOutlined spin={loading} />}
            onClick={() => void refresh(false)}
            aria-label={t("notifications.refresh", { defaultValue: "刷新消息" })}
          />
          {isMobile ? (
            <Button
              type="text"
              size="small"
              icon={<CloseOutlined />}
              onClick={() => setOpen(false)}
              aria-label={t("common.cancel", { defaultValue: "关闭" })}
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
            label: `${t("notifications.tabAll", { defaultValue: "全部" })}${totalAll > 0 ? ` (${totalAll})` : ""}`,
            children: renderList("all"),
          },
          {
            key: "invitations",
            label: `${t("notifications.tabInvitations", { defaultValue: "企业邀请" })}${invitations.length > 0 ? ` (${invitations.length})` : ""}`,
            children: renderList("invitations"),
          },
          {
            key: "system",
            label: `${t("notifications.tabSystem", { defaultValue: "系统通知" })}${systemMessages.length > 0 ? ` (${systemMessages.length})` : ""}`,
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
          {t("notifications.title", { defaultValue: "消息通知" })}
        </Button>
      </Badge>
    </span>
  );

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
