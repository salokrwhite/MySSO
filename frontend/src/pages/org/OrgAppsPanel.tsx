import { KeyOutlined, PlusOutlined } from "@ant-design/icons";
import {
  Alert,
  Avatar,
  Button,
  Card,
  Form,
  Grid,
  Modal,
  Popconfirm,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  orgApi,
  type AppAccessScope,
  type OrgAppItem,
  type OrgGroupItem,
  type OrgScopeOption,
} from "./orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { convertImageToSquareWebp } from "../admin/utils/imageConverter";
import { DeveloperSecretRevealModal } from "../developer/components/common/DeveloperSecretRevealModal";
import {
  OrgAppDrawers,
  resolveOrgAppIconUrl,
  type OrgAppFormValues,
} from "./OrgAppDrawers";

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
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : typeof window !== "undefined" && window.innerWidth < 768;
  const [messageApi, contextHolder] = message.useMessage();
  const [apps, setApps] = useState<OrgAppItem[]>([]);
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [scopes, setScopes] = useState<OrgScopeOption[]>(FALLBACK_SCOPES);
  const [loading, setLoading] = useState(false);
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

  function renderAccessScopeTag(scope?: AppAccessScope) {
    if (scope === "org_members") {
      return (
        <Tag color="cyan">
          {t("orgWorkspace.accessScopeOrgMembersShort", {
            defaultValue: "仅本组织成员",
          })}
        </Tag>
      );
    }
    if (scope === "restricted_groups") {
      return (
        <Tag color="purple">
          {t("orgWorkspace.accessScopeRestrictedGroupsShort", {
            defaultValue: "仅指定用户组",
          })}
        </Tag>
      );
    }
    return (
      <Tag color="blue">
        {t("orgWorkspace.accessScopeAllUsersShort", {
          defaultValue: "全平台公开",
        })}
      </Tag>
    );
  }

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
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 16,
          gap: 12,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.appsTitle")}
        </Typography.Title>
        {canWrite ? (
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={openCreateDrawer}
          >
            {t("orgWorkspace.createApp")}
          </Button>
        ) : null}
      </div>

      <Table
        rowKey="id"
        loading={loading}
        dataSource={apps}
        scroll={{ x: 960 }}
        pagination={false}
        columns={[
          {
            title: t("orgWorkspace.appName"),
            render: (_, r) => (
              <Space size={10} align="center">
                <Avatar
                  shape="square"
                  size={36}
                  src={resolveOrgAppIconUrl(r.icon_url)}
                  style={{
                    borderRadius: 10,
                    border: "1px solid rgba(18, 38, 58, 0.08)",
                    background: "#f8fafc",
                    color: "#94a3b8",
                    flexShrink: 0,
                  }}
                >
                  {!r.icon_url ? "APP" : null}
                </Avatar>
                <div style={{ minWidth: 0 }}>
                  <Typography.Text strong>{r.name}</Typography.Text>
                  <div>
                    <Typography.Text
                      copyable
                      type="secondary"
                      style={{ fontSize: 12 }}
                    >
                      {r.client_id}
                    </Typography.Text>
                  </div>
                </div>
              </Space>
            ),
          },
          {
            title: t("orgWorkspace.statusColumn"),
            dataIndex: "status",
            width: 140,
            render: (v: string) => renderStatusTag(v),
          },
          {
            title: t("orgWorkspace.accessScopeLabel", { defaultValue: "访问范围" }),
            dataIndex: "access_scope",
            width: 150,
            render: (v: AppAccessScope | undefined) => renderAccessScopeTag(v),
          },
          {
            title: "Scopes",
            render: (_, r) => (
              <Space wrap size={4}>
                {(r.scopes || []).map((s) => (
                  <Tag key={s}>{s}</Tag>
                ))}
              </Space>
            ),
          },
          {
            title: t("orgWorkspace.actionsColumn"),
            fixed: isMobile ? undefined : ("right" as const),
            width: canWrite ? 380 : 100,
            render: (_: unknown, r: OrgAppItem) => (
              <Space size={8} wrap>
                <Button onClick={() => setDetailApp(r)}>
                  {t("orgWorkspace.appDetails")}
                </Button>
                {canWrite ? (
                  <>
                    <Button onClick={() => openEditDrawer(r)}>
                      {t("common.edit")}
                    </Button>
                    <Button onClick={() => void openAccessGroupsModal(r)}>
                      {t("orgWorkspace.accessGroups")}
                    </Button>
                    <Popconfirm
                      title={t("orgWorkspace.resetSecretConfirm")}
                      onConfirm={() =>
                        void orgApi
                          .resetAppSecret(orgId, r.id)
                          .then((res) =>
                            setRevealedSecret({
                              title: t("orgWorkspace.resetSecret"),
                              clientId: r.client_id,
                              clientSecret: res.client_secret,
                            }),
                          )
                      }
                    >
                      <Button icon={<KeyOutlined />}>
                        {t("orgWorkspace.resetSecret")}
                      </Button>
                    </Popconfirm>
                    <Popconfirm
                      title={t("orgWorkspace.deleteAppConfirm")}
                      onConfirm={() =>
                        void orgApi.deleteApp(orgId, r.id).then(() => load())
                      }
                    >
                      <Button danger>{t("orgWorkspace.delete")}</Button>
                    </Popconfirm>
                  </>
                ) : null}
              </Space>
            ),
          },
        ]}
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

      <Modal
        open={Boolean(accessApp)}
        title={t("orgWorkspace.accessGroups")}
        destroyOnHidden
        confirmLoading={submitting}
        okButtonProps={{ disabled: accessLoading || Boolean(accessLoadError) }}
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
      >
        <Spin spinning={accessLoading}>
          {accessLoadError ? (
            <Alert
              type="error"
              showIcon
              title={accessLoadError}
              action={
                accessApp ? (
                  <Button
                    size="small"
                    onClick={() => void openAccessGroupsModal(accessApp)}
                  >
                    {t("orgWorkspace.refresh")}
                  </Button>
                ) : null
              }
            />
          ) : (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <div>
                <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
                  {t("orgWorkspace.accessScopeLabel", { defaultValue: "访问范围" })}
                </Typography.Text>
                <Select
                  style={{ width: "100%" }}
                  value={selectedAccessScope}
                  onChange={setSelectedAccessScope}
                  options={[
                    {
                      value: "org_members",
                      label: t("orgWorkspace.accessScopeOrgMembers", {
                        defaultValue: "仅本组织成员可登录（企业内部应用）",
                      }),
                    },
                    {
                      value: "all_users",
                      label: t("orgWorkspace.accessScopeAllUsers", {
                        defaultValue: "全平台用户可登录（对外开放应用）",
                      }),
                    },
                    {
                      value: "restricted_groups",
                      label: t("orgWorkspace.accessScopeRestrictedGroups", {
                        defaultValue: "仅指定访问控制组成员可登录",
                      }),
                    },
                  ]}
                />
              </div>
              {selectedAccessScope === "restricted_groups" ? (
                <div>
                  <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
                    {t("orgWorkspace.accessGroups")}
                  </Typography.Text>
                  <Select
                    mode="multiple"
                    showSearch
                    optionFilterProp="label"
                    style={{ width: "100%" }}
                    value={selectedAccessGroups}
                    onChange={setSelectedAccessGroups}
                    options={groups.map((g) => ({ value: g.id, label: g.name }))}
                  />
                  {selectedAccessGroups.length === 0 ? (
                    <Alert
                      type="warning"
                      showIcon
                      style={{ marginTop: 12 }}
                      title={t("orgWorkspace.restrictedGroupsEmptyWarning", {
                        defaultValue: "当前未选择任何用户组，保存后所有成员均将被禁止登录该应用。",
                      })}
                    />
                  ) : null}
                </div>
              ) : null}
            </Space>
          )}
        </Spin>
      </Modal>
    </Card>
  );
}
