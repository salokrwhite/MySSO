import {
  ApartmentOutlined,
  CheckCircleOutlined,
  CheckOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  CloseOutlined,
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
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../api/client";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  type OrgInvitationItem,
  type StoredIdentityContext,
} from "../identitySession";
import { formatOrgApiError } from "../utils/orgErrorMessage";

export const IDENTITY_CONTEXT_UPDATED_EVENT = "mysso:identity-context-updated";

export type SystemNotificationItem = {
  id: string;
  title: string;
  description: string;
  createdAt?: string;
  status?: "info" | "success" | "warning" | "error";
  targetPath?: string;
};

type NotificationTabKey = "all" | "invitations" | "system";

export function NotificationBell() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const screens = Grid.useBreakpoint();
  const hasMeasuredScreens = Object.keys(screens).length > 0;
  const isMobile = hasMeasuredScreens
    ? !screens.md
    : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [open, setOpen] = useState(false);
  const [activeTab, setActiveTab] = useState<NotificationTabKey>("all");
  const [loading, setLoading] = useState(false);
  const [actingToken, setActingToken] = useState("");
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );

  const refresh = useCallback(async (silent = false) => {
    if (!silent) {
      setLoading(true);
    }
    try {
      const next = await fetchAndSyncIdentityContext();
      setCtx(next);
    } catch {
      // ignore transient network failures for background bell polling
    } finally {
      if (!silent) {
        setLoading(false);
      }
    }
  }, []);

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

  const invitations: OrgInvitationItem[] = useMemo(
    () => ctx?.pendingInvitations || [],
    [ctx],
  );

  const systemMessages: SystemNotificationItem[] = useMemo(() => {
    const list: SystemNotificationItem[] = [];
    const app = ctx?.orgCreationApplication;
    if (app) {
      if (app.status === "approved") {
        list.push({
          id: `org-app-approved-${app.reviewed_at || app.submitted_at}`,
          title: t("notifications.orgAppApprovedTitle", {
            defaultValue: "组织创建权限已通过",
          }),
          description:
            app.review_comment ||
            t("notifications.orgAppApprovedDesc", {
              orgName: app.org_name,
              defaultValue: `您提交的「${app.org_name}」创建权限申请已审核通过，现在可以创建企业组织。`,
            }),
          createdAt: app.reviewed_at || app.submitted_at,
          status: "success",
          targetPath: "/me/organizations",
        });
      } else if (app.status === "rejected") {
        list.push({
          id: `org-app-rejected-${app.reviewed_at || app.submitted_at}`,
          title: t("notifications.orgAppRejectedTitle", {
            defaultValue: "组织创建权限申请未通过",
          }),
          description:
            app.review_comment ||
            t("notifications.orgAppRejectedDesc", {
              orgName: app.org_name,
              defaultValue: `您提交的「${app.org_name}」创建权限申请未通过审核，可修改材料后重新提交。`,
            }),
          createdAt: app.reviewed_at || app.submitted_at,
          status: "error",
          targetPath: "/me/organizations",
        });
      } else if (app.status === "pending") {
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
          targetPath: "/me/organizations",
        });
      }
    }
    return list;
  }, [ctx, t]);

  const badgeCount = invitations.length;

  async function handleInvitationAction(
    token: string,
    action: "accept" | "decline",
  ) {
    setActingToken(token);
    try {
      await api(`/invitations/${encodeURIComponent(token)}/${action}`, {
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
      setActingToken("");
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
    const isActing = actingToken === inv.token;
    return (
      <div key={inv.id} className="notification-popover-item">
        <Avatar
          size={36}
          src={inv.org_logo_url || undefined}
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
              disabled={Boolean(actingToken) && !isActing}
              onClick={() => void handleInvitationAction(inv.token, "accept")}
            >
              {t("orgSection.accept")}
            </Button>
            <Button
              size="small"
              icon={<CloseOutlined />}
              disabled={Boolean(actingToken)}
              onClick={() => void handleInvitationAction(inv.token, "decline")}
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
      <div
        key={item.id}
        className="notification-popover-item notification-popover-item--clickable"
        onClick={() => {
          if (item.targetPath) {
            setOpen(false);
            navigate(item.targetPath);
          }
        }}
      >
        <div className="notification-popover-status-icon">{icon}</div>
        <div className="notification-popover-item-body">
          <div className="notification-popover-item-top">
            <Typography.Text strong>{item.title}</Typography.Text>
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
