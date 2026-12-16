import { KeyOutlined, PlusOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Form,
  Grid,
  Popconfirm,
  Space,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import type {
  AppAccessScope,
  OrgAppItem,
  OrgGroupItem,
  OrgScopeOption,
} from "./types";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { convertImageToSquareWebp } from "../admin/utils/imageConverter";
import { DeveloperSecretRevealModal } from "../developer/components/common/DeveloperSecretRevealModal";
import {
  OrgAppDrawers,
  type OrgAppFormValues,
} from "./OrgAppDrawers";
import { SharedAppToolbar } from "../../components/apps/SharedAppToolbar";
import { SharedAppTable } from "../../components/apps/SharedAppTable";
import { SharedAppAccessControlModal } from "../../components/apps/SharedAppAccessControlModal";

type OrgAppsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

const FALLBACK_SCOPES: OrgScopeOption[] = [
  { key: "openid", display_name: "OpenID", enabled: true },
  { key: "profile", display_name: "Profile", enabled: true },
  { key: "email", display_name: "Email", enabled: true },
  { key: "phone", display_name: "Phone", enabled: true },
  { key: "org", display_name: "Organization", enabled: true },
  { key: "groups", display_name: "Groups", enabled: true },
  { key: "roles", display_name: "Roles", enabled: true },
  { key: "gateway.read", display_name: "Gateway Read", enabled: true },
];

export function OrgAppsPanel({ orgId, canWrite }: OrgAppsPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile =
    Object.keys(screens).length > 0
      ? !screens.md
      : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [apps, setApps] = useState<OrgAppItem[]>([]);
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [scopes, setScopes] = useState<OrgScopeOption[]>(FALLBACK_SCOPES);
  const [loading, setLoading] = useState(false);
  const [statusFilter, setStatusFilter] = useState("all");
  const [searchKeyword, setSearchKeyword] = useState("");
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<OrgAppItem | null>(null);
  const [detailApp, setDetailApp] = useState<OrgAppItem | null>(null);
  const [revealedSecret, setRevealedSecret] = useState<{
    title: string;
    clientId: string;
    clientSecret: string;
  } | null>(null);
  const [accessApp, setAccessApp] = useState<OrgAppItem | null>(null);
  const [selectedAccessScope, setSelectedAccessScope] =
    useState<AppAccessScope>("all_users");
  const [selectedAccessGroups, setSelectedAccessGroups] = useState<string[]>([]);
  const [accessLoading, setAccessLoading] = useState(false);
  const [accessLoadError, setAccessLoadError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [uploadingIcon, setUploadingIcon] = useState(false);
  const [form] = Form.useForm<OrgAppFormValues>();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [aRes, gRes, sRes] = await Promise.all([
        orgApi.listApps(orgId),
        orgApi.listGroups(orgId).catch(() => ({ items: [] })),
        orgApi.listScopes(orgId).catch(() => ({ items: [] })),
      ]);
      setApps(aRes.items || []);
      setGroups(gRes.items || []);
      if (sRes.items && sRes.items.length > 0) {
        setScopes(sRes.items);
      }
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void load();
  }, [load]);

  const filteredApps = useMemo(() => {
    const keyword = searchKeyword.trim().toLowerCase();
    return apps.filter((item) => {
      if (statusFilter !== "all" && item.status !== statusFilter) {
        return false;
      }
      if (keyword) {
        const nameMatch = (item.name || "").toLowerCase().includes(keyword);
        const clientIdMatch = (item.client_id || "").toLowerCase().includes(keyword);
        if (!nameMatch && !clientIdMatch) {
          return false;
        }
      }
      return true;
    });
  }, [apps, searchKeyword, statusFilter]);

  function renderStatusTag(v: string) {
    const statusMap: Record<string, { color: string; label: string }> = {
      approved: {
        color: "green",
        label: t("orgWorkspace.appStatusApproved", { defaultValue: "Approved" }),
      },
      pending_review: {
        color: "gold",
        label: t("orgWorkspace.appStatusPendingReview", {
          defaultValue: "Pending Review",
        }),
      },
      draft: {
        color: "default",
        label: t("orgWorkspace.appStatusDraft", { defaultValue: "Draft" }),
      },
      rejected: {
        color: "red",
        label: t("orgWorkspace.appStatusRejected", { defaultValue: "Rejected" }),
      },
      disabled: {
        color: "red",
        label: t("orgWorkspace.appStatusDisabled", { defaultValue: "Disabled" }),
      },
    };
    const item = statusMap[v] || { color: "gold", label: v };
    return <Tag color={item.color}>{item.label}</Tag>;
  }

  async function handleIconUpload(file: File) {
    setUploadingIcon(true);
    try {
      const dataUrl = await convertImageToSquareWebp(file, 64);
      const iconUrl = await orgApi.uploadAppIcon(orgId, dataUrl);
      form.setFieldValue("icon_url", iconUrl);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("orgWorkspace.iconUploadFailed")),
      );
    } finally {
      setUploadingIcon(false);
    }
  }

  async function handleSaveApp(values: OrgAppFormValues) {
    setSubmitting(true);
    const redirectURIs = (values.redirect_uris_text || "")
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean);
    const postLogoutRedirectURIs = (values.post_logout_redirect_uris_text || "")
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean);
    const payload = {
      name: values.name.trim(),
      icon_url: values.icon_url?.trim() || "",
      description: values.description?.trim() || "",
      redirect_uris: redirectURIs,
      post_logout_redirect_uris: postLogoutRedirectURIs,
      frontchannel_logout_uri: values.frontchannel_logout_uri?.trim() || "",
      allow_get_session_logout: Boolean(values.allow_get_session_logout),
      scopes: values.scopes || [],
      access_scope: values.access_scope || "all_users",
    };
    try {
      if (editing) {
        await orgApi.updateApp(orgId, editing.id, payload);
        messageApi.success(t("orgWorkspace.saved"));
      } else {
        const res = await orgApi.createApp(orgId, payload);
        setRevealedSecret({
          title: t("orgWorkspace.createApp"),
          clientId: res.app?.client_id || "",
          clientSecret: res.client_secret,
        });
      }
      setDrawerOpen(false);
      setEditing(null);
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function openAccessGroupsModal(app: OrgAppItem) {
    setAccessApp(app);
    setSelectedAccessScope(app.access_scope || "all_users");
    setSelectedAccessGroups([]);
    setAccessLoadError(null);
    setAccessLoading(true);
    try {
      const [res, gRes] = await Promise.all([
        orgApi.listAppAccessGroups(orgId, app.id),
        orgApi.listGroups(orgId),
      ]);
      setGroups(gRes.items || []);
      setSelectedAccessGroups((res.items || []).map((i) => i.group_id));
      if (res.access_scope) {
        setSelectedAccessScope(res.access_scope);
      }
    } catch (err) {
      setSelectedAccessGroups([]);
      setAccessLoadError(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setAccessLoading(false);
    }
  }

  function openCreateDrawer() {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({
      icon_url: "",
      post_logout_redirect_uris_text: "",
      frontchannel_logout_uri: "",
      allow_get_session_logout: false,
      scopes: ["openid", "profile", "email", "org"],
      access_scope: "org_members",
    });
    setDrawerOpen(true);
  }

  function openEditDrawer(app: OrgAppItem) {
    setEditing(app);
    form.setFieldsValue({
      name: app.name,
      icon_url: app.icon_url || "",
      description: app.description || "",
      redirect_uris_text: (app.redirect_uris || []).join("\n"),
      post_logout_redirect_uris_text: (app.post_logout_redirect_uris || []).join(
        "\n",
      ),
      frontchannel_logout_uri: app.frontchannel_logout_uri || "",
      allow_get_session_logout: Boolean(app.allow_get_session_logout),
      scopes: app.scopes || [],
      access_scope: app.access_scope || "all_users",
    });
    setDrawerOpen(true);
  }

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div style={{ marginBottom: 16 }}>
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.appsTitle")}
        </Typography.Title>
      </div>

      <SharedAppToolbar
        isMobile={isMobile}
        statusValue={statusFilter}
        onStatusChange={(value) => {
          setStatusFilter(value);
          setCurrentPage(1);
        }}
        statusOptions={[
          {
            label: t("orgWorkspace.appStatusAll", { defaultValue: "全部状态" }),
            value: "all",
          },
          {
            label: t("orgWorkspace.appStatusPendingReview", { defaultValue: "待审核" }),
            value: "pending_review",
          },
          {
            label: t("orgWorkspace.appStatusApproved", { defaultValue: "已通过" }),
            value: "approved",
          },
          {
            label: t("orgWorkspace.appStatusRejected", { defaultValue: "已驳回" }),
            value: "rejected",
          },
          {
            label: t("orgWorkspace.appStatusDisabled", { defaultValue: "已禁用" }),
            value: "disabled",
          },
        ]}
        searchValue={searchKeyword}
        onSearchChange={(value) => {
          setSearchKeyword(value);
          setCurrentPage(1);
        }}
        searchPlaceholder={t("orgWorkspace.appSearchPlaceholder", {
          defaultValue: "按应用名称或 Client ID 搜索",
        })}
        onCreate={canWrite ? openCreateDrawer : undefined}
        createLabel={canWrite ? t("orgWorkspace.createApp") : undefined}
        createIcon={<PlusOutlined />}
        onRefresh={() => void load()}
        refreshing={loading}
        refreshLabel={t("orgWorkspace.refresh")}
      />

      <SharedAppTable<OrgAppItem>
        apps={filteredApps}
        loading={loading}
        scrollX={960}
        actionsWidth={canWrite ? 380 : 100}
        fixedActionsRight={!isMobile}
        pagination={{
          current: currentPage,
          pageSize,
          total: filteredApps.length,
          showSizeChanger: true,
          pageSizeOptions: [10, 20, 50, 100],
          onChange: (page, nextPageSize) => {
            setCurrentPage(page);
            setPageSize(nextPageSize);
          },
          showTotal: (count) =>
            t("orgWorkspace.totalMembersCount", { count }),
        }}
        labels={{
          nameColumn: t("orgWorkspace.appName"),
          statusColumn: t("orgWorkspace.statusColumn"),
          accessScopeColumn: t("orgWorkspace.accessScopeLabel", {
            defaultValue: "访问范围",
          }),
          actionsColumn: t("orgWorkspace.actionsColumn"),
          accessScopeAllUsersShort: t("orgWorkspace.accessScopeAllUsersShort", {
            defaultValue: "全平台公开",
          }),
          accessScopeOrgMembersShort: t("orgWorkspace.accessScopeOrgMembersShort", {
            defaultValue: "仅本组织成员",
          }),
          accessScopeRestrictedGroupsShort: t(
            "orgWorkspace.accessScopeRestrictedGroupsShort",
            { defaultValue: "仅指定用户组" },
          ),
        }}
        renderStatusTag={renderStatusTag}
        renderActions={(r) => (
          <Space size={8} wrap>
            <Button onClick={() => setDetailApp(r)}>
              {t("orgWorkspace.appDetails")}
            </Button>
            {canWrite ? (
              <>
                <Button onClick={() => openEditDrawer(r)}>
                  {t("orgWorkspace.edit")}
                </Button>
                <Button onClick={() => void openAccessGroupsModal(r)}>
                  {t("orgWorkspace.accessGroups")}
                </Button>
                <Popconfirm
                  title={t("orgWorkspace.confirmResetSecret")}
                  onConfirm={async () => {
                    try {
                      const res = await orgApi.resetAppSecret(orgId, r.id);
                      setRevealedSecret({
                        title: t("orgWorkspace.resetSecret"),
                        clientId: r.client_id,
                        clientSecret: res.client_secret,
                      });
                    } catch (err) {
                      messageApi.error(
                        formatOrgApiError(t, err, t("common.loadingFailed")),
                      );
                    }
                  }}
                >
                  <Button
                    icon={<KeyOutlined />}
                    disabled={r.status !== "approved"}
                  >
                    {t("orgWorkspace.resetSecret")}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  title={t("orgWorkspace.confirmDelete")}
                  onConfirm={async () => {
                    try {
                      await orgApi.deleteApp(orgId, r.id);
                      messageApi.success(t("orgWorkspace.deleted"));
                      await load();
                    } catch (err) {
                      messageApi.error(
                        formatOrgApiError(t, err, t("common.loadingFailed")),
                      );
                    }
                  }}
                >
                  <Button danger>{t("orgWorkspace.delete")}</Button>
                </Popconfirm>
              </>
            ) : null}
          </Space>
        )}
      />

      <OrgAppDrawers
        formOpen={drawerOpen}
        editing={editing}
        detailApp={detailApp}
        form={form}
        scopes={scopes}
        submitting={submitting}
        uploadingIcon={uploadingIcon}
        onCloseForm={() => {
          setDrawerOpen(false);
          setEditing(null);
          form.resetFields();
        }}
        onCloseDetail={() => setDetailApp(null)}
        onSubmit={(v) => void handleSaveApp(v)}
        onUploadIcon={handleIconUpload}
        renderStatusTag={renderStatusTag}
      />

      <DeveloperSecretRevealModal
        open={Boolean(revealedSecret)}
        title={revealedSecret?.title || ""}
        clientId={revealedSecret?.clientId || ""}
        clientSecret={revealedSecret?.clientSecret || ""}
        onClose={() => setRevealedSecret(null)}
      />

      <SharedAppAccessControlModal
        open={Boolean(accessApp)}
        title={t("orgWorkspace.accessGroups")}
        allowOrgMembers
        loading={accessLoading}
        saving={submitting}
        loadError={accessLoadError}
        accessScope={selectedAccessScope}
        onAccessScopeChange={setSelectedAccessScope}
        selectedGroupIds={selectedAccessGroups}
        onSelectedGroupIdsChange={setSelectedAccessGroups}
        availableGroups={groups}
        onRetry={accessApp ? () => void openAccessGroupsModal(accessApp) : undefined}
        onCancel={() => {
          setAccessApp(null);
          setSelectedAccessGroups([]);
          setAccessLoadError(null);
        }}
        onOk={async () => {
          if (!accessApp || accessLoading || accessLoadError) return;
          setSubmitting(true);
          try {
            await orgApi.updateAppAccessGroups(
              orgId,
              accessApp.id,
              selectedAccessScope === "restricted_groups"
                ? selectedAccessGroups
                : [],
              selectedAccessScope,
            );
            messageApi.success(t("orgWorkspace.saved"));
            setAccessApp(null);
            setSelectedAccessGroups([]);
            await load();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        labels={{
          accessScopeLabel: t("orgWorkspace.accessScopeLabel", {
            defaultValue: "访问范围",
          }),
          accessScopeOrgMembers: t("orgWorkspace.accessScopeOrgMembers", {
            defaultValue: "仅本组织成员可登录（企业内部应用）",
          }),
          accessScopeAllUsers: t("orgWorkspace.accessScopeAllUsers", {
            defaultValue: "全平台用户可登录（对外开放应用）",
          }),
          accessScopeRestrictedGroups: t(
            "orgWorkspace.accessScopeRestrictedGroups",
            { defaultValue: "仅指定访问控制组成员可登录" },
          ),
          accessGroupsLabel: t("orgWorkspace.accessGroups"),
          emptyGroupsWarning: t("orgWorkspace.restrictedGroupsEmptyWarning", {
            defaultValue:
              "当前未选择任何用户组，保存后所有成员均将被禁止登录该应用。",
          }),
          retryLabel: t("orgWorkspace.refresh"),
        }}
      />
    </Card>
  );
}
