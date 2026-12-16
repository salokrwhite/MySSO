import {
  ApartmentOutlined,
  LogoutOutlined,
  PlusOutlined,
  RightOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Avatar,
  Button,
  Card,
  Empty,
  Form,
  Input,
  Modal,
  Popconfirm,
  Space,
  Tag,
  Typography,
  message,
} from "antd";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { api, getPreferredBackendOrigin } from "../../../api/client";
import { resolveSafeImageURL } from "../../../utils/safeRedirect";
import { formatBuiltinRoleLabel } from "../../../utils/roleDisplay";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import {
  OrgCreationApplicationPanel,
  type OrgCreationApplicationFormValues,
} from "./OrgCreationApplicationPanel";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  switchActiveIdentity,
  type OrgCreationApplication,
  type OrgCreationAttachment,
  type OrgInvitationItem,
  type StoredIdentityContext,
  type UserOrgSummary,
} from "../../../identitySession";
import { IDENTITY_CONTEXT_UPDATED_EVENT } from "../../../components/NotificationBell";

export function OrganizationsSection() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [messageApi, contextHolder] = message.useMessage();
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [applyOpen, setApplyOpen] = useState(false);
  const [applying, setApplying] = useState(false);
  const [leavingOrgId, setLeavingOrgId] = useState<string | null>(null);
  const [attachments, setAttachments] = useState<OrgCreationAttachment[]>([]);
  const [form] = Form.useForm<{
    name: string;
    slug?: string;
    description?: string;
  }>();
  const [applyForm] = Form.useForm<OrgCreationApplicationFormValues>();

  async function reload(syncGlobal = false) {
    setLoading(true);
    try {
      const res = await api<{
        can_create_org?: boolean;
        org_creation_application?: OrgCreationApplication | null;
        organizations?: UserOrgSummary[];
        pending_invitations?: OrgInvitationItem[];
      }>("/me/organizations");
      setCtx((prev) => {
        const base = prev || readIdentityContext();
        return {
          userId: base?.userId || "",
          accountType: base?.accountType || "personal",
          homeOrgId: base?.homeOrgId || "",
          canCreateOrg: Boolean(res.can_create_org),
          orgCreationApplication: res.org_creation_application ?? null,
          activeOrgId: base?.activeOrgId || "",
          platformPermissions: base?.platformPermissions || [],
          organizations: res.organizations || [],
          identities: base?.identities || [],
          pendingInvitations: res.pending_invitations || [],
          pendingInvitationCount: (res.pending_invitations || []).length,
          notifications: base?.notifications || [],
          unreadNotificationCount: base?.unreadNotificationCount ?? 0,
        };
      });
      if (syncGlobal) {
        const synced = await fetchAndSyncIdentityContext({ force: true });
        setCtx((prev) =>
          prev
            ? {
                ...synced,
                canCreateOrg: prev.canCreateOrg,
                orgCreationApplication: prev.orgCreationApplication,
                pendingInvitations: prev.pendingInvitations,
                pendingInvitationCount: prev.pendingInvitationCount,
              }
            : synced,
        );
        window.dispatchEvent(new CustomEvent(IDENTITY_CONTEXT_UPDATED_EVENT));
      }
    } catch {
      // ignore
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void reload();
    const onUpdated = () => {
      setCtx(readIdentityContext());
    };
    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, onUpdated);
    return () => {
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, onUpdated);
    };
  }, []);

  async function handleCreate(values: {
    name: string;
    slug?: string;
    description?: string;
  }) {
    setCreating(true);
    try {
      const res = await api<{ organization: { id: string } }>("/orgs", {
        method: "POST",
        body: JSON.stringify(values),
      });
      messageApi.success(t("orgSection.createSuccess"));
      setCreateOpen(false);
      form.resetFields();
      await reload(true);
      if (res.organization?.id) {
        await switchActiveIdentity(res.organization.id);
        navigate(`/org/${res.organization.id}/overview`);
      }
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("orgSection.createFailed")),
      );
    } finally {
      setCreating(false);
    }
  }

  async function handleEnterOrg(orgId: string) {
    try {
      await switchActiveIdentity(orgId);
      navigate(`/org/${orgId}/overview`);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    }
  }

  async function handleLeaveOrg(orgId: string) {
    setLeavingOrgId(orgId);
    try {
      await api(`/me/organizations/${encodeURIComponent(orgId)}/leave`, {
        method: "POST",
      });
      messageApi.success(
        t("orgSection.leaveSuccess"),
      );
      await reload();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(
          t,
          err,
          t("orgSection.leaveFailed"),
        ),
      );
    } finally {
      setLeavingOrgId(null);
    }
  }

  async function handleSubmitApplication(
    values: OrgCreationApplicationFormValues,
  ) {
    setApplying(true);
    try {
      await api("/me/org-creation-application", {
        method: "POST",
        body: JSON.stringify({
          ...values,
          attachments,
        }),
      });
      messageApi.success(t("orgApplication.submitSuccess"));
      setApplyOpen(false);
      applyForm.resetFields();
      setAttachments([]);
      const next = await fetchAndSyncIdentityContext();
      setCtx(next);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("orgApplication.submitFailed")),
      );
    } finally {
      setApplying(false);
    }
  }

  const orgs = ctx?.organizations || [];
  const canCreateOrg = Boolean(ctx?.canCreateOrg);
  const application = ctx?.orgCreationApplication || null;

  function openInlineApplication() {
    if (application) {
      applyForm.setFieldsValue({
        org_name: application.org_name,
        entity_type: application.entity_type || "company",
        contact_name: application.contact_name,
        contact_info: application.contact_info,
        purpose: application.purpose,
        material_note: application.material_note,
      });
      setAttachments(application.attachments || []);
    }
    setApplyOpen(true);
  }

  return (
    <div className="account-panel">
      {contextHolder}
      <div className="account-section">
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 12,
            marginBottom: 16,
            flexWrap: "wrap",
          }}
        >
          <div>
            <Typography.Title level={3} style={{ marginBottom: 4 }}>
              {t("orgSection.title")}
            </Typography.Title>
            <Typography.Text type="secondary">
              {t("orgSection.subtitle")}
            </Typography.Text>
          </div>
          {ctx?.accountType !== "managed" && canCreateOrg ? (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setCreateOpen(true)}
            >
              {t("orgSection.createOrg")}
            </Button>
          ) : null}
        </div>

        {orgs.length === 0 && !loading ? (
          <Card style={{ borderRadius: 14 }}>
            <Empty description={t("orgSection.empty")} />
            {!canCreateOrg && ctx?.accountType !== "managed" ? (
              <div
                style={{
                  marginTop: 20,
                  paddingTop: 20,
                  borderTop: "1px solid #f0f0f0",
                  textAlign: "center",
                }}
              >
                {application?.status === "pending" ? (
                  <Alert
                    type="info"
                    showIcon
                    style={{ textAlign: "left" }}
                    message={t("orgApplication.pendingTitle")}
                    description={t("orgApplication.pendingDesc", {
                      orgName: application.org_name,
                    })}
                  />
                ) : (
                  <>
                    {application?.status === "rejected" ? (
                      <Alert
                        type="warning"
                        showIcon
                        style={{ textAlign: "left", marginBottom: 16 }}
                        message={t("orgApplication.rejectedTitle")}
                        description={t("orgApplication.rejectedDesc", {
                          reason: application.review_comment || "-",
                        })}
                      />
                    ) : (
                      <>
                        <Typography.Title level={5} style={{ marginBottom: 6 }}>
                          {t("orgApplication.noPermissionTitle")}
                        </Typography.Title>
                        <Typography.Paragraph
                          type="secondary"
                          style={{ marginBottom: 16 }}
                        >
                          {t("orgApplication.noPermissionDesc")}
                        </Typography.Paragraph>
                      </>
                    )}
                    <Button type="primary" onClick={openInlineApplication}>
                      {application?.status === "rejected"
                        ? t("orgApplication.reapplyButton")
                        : t("orgApplication.applyButton")}
                    </Button>
                  </>
                )}
              </div>
            ) : null}
          </Card>
        ) : (
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fill, minmax(300px, 1fr))",
              gap: 16,
            }}
          >
            {orgs.map((item) => {
              const isSuspended = item.member_status === "suspended";
              return (
                <Card
                  key={item.org_id}
                  hoverable={!isSuspended}
                  style={{
                    borderRadius: 14,
                    ...(isSuspended
                      ? {
                          background: "#fafafa",
                          opacity: 0.85,
                          cursor: "not-allowed",
                        }
                      : {}),
                  }}
                  onClick={
                    isSuspended
                      ? undefined
                      : () => void handleEnterOrg(item.org_id)
                  }
                >
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      gap: 12,
                    }}
                  >
                    <div
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 12,
                        minWidth: 0,
                      }}
                    >
                      <Avatar
                        size={42}
                        src={
                          resolveSafeImageURL(
                            item.logo_url,
                            getPreferredBackendOrigin(),
                          ) || undefined
                        }
                        icon={<ApartmentOutlined />}
                        style={{
                          backgroundColor: isSuspended ? "#8c8c8c" : "#0f766e",
                          flexShrink: 0,
                        }}
                      />
                      <div style={{ minWidth: 0 }}>
                        <Space size={6} wrap align="center">
                          <Typography.Text strong ellipsis>
                            {item.name}
                          </Typography.Text>
                          {isSuspended ? (
                            <Tag color="error" style={{ marginInlineEnd: 0 }}>
                              {t("orgWorkspace.statusSuspended")}
                            </Tag>
                          ) : null}
                        </Space>
                        <Typography.Text
                          type="secondary"
                          style={{ fontSize: 12, display: "block" }}
                        >
                          @{item.slug}
                        </Typography.Text>
                      </div>
                    </div>
                    {!isSuspended ? (
                      <RightOutlined style={{ color: "#9ca3af" }} />
                    ) : null}
                  </div>
                  {isSuspended ? (
                    <Typography.Paragraph
                      type="danger"
                      style={{ marginTop: 10, marginBottom: 0, fontSize: 12 }}
                    >
                      {t("orgWorkspace.myOrgSuspendedHint")}
                    </Typography.Paragraph>
                  ) : null}
                  <div
                    style={{
                      marginTop: 12,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      gap: 8,
                      flexWrap: "wrap",
                    }}
                  >
                    <div
                      style={{
                        display: "flex",
                        gap: 6,
                        flexWrap: "wrap",
                      }}
                    >
                      {item.role_names?.map((rn, idx) => (
                        <Tag
                          key={`${item.roles?.[idx] || rn}-${idx}`}
                          style={{ margin: 0 }}
                        >
                          {formatBuiltinRoleLabel(t, item.roles?.[idx], rn)}
                        </Tag>
                      ))}
                    </div>
                    {!item.roles?.includes("owner") ? (
                      <div onClick={(e) => e.stopPropagation()}>
                        <Popconfirm
                          title={t("orgSection.leaveConfirmTitle")}
                          description={t("orgSection.leaveConfirmDesc")}
                          okText={t("orgSection.leaveConfirmOk")}
                          cancelText={t("common.cancel")}
                          okButtonProps={{
                            danger: true,
                            loading: leavingOrgId === item.org_id,
                          }}
                          onConfirm={() => void handleLeaveOrg(item.org_id)}
                        >
                          <Button
                            size="small"
                            type="text"
                            danger
                            icon={<LogoutOutlined />}
                            loading={leavingOrgId === item.org_id}
                          >
                            {t("orgSection.leaveAction")}
                          </Button>
                        </Popconfirm>
                      </div>
                    ) : null}
                  </div>
                </Card>
              );
            })}
          </div>
        )}

        {orgs.length > 0 && !canCreateOrg && ctx?.accountType !== "managed" ? (
          <Card size="small" style={{ marginTop: 16, borderRadius: 14 }}>
            {application?.status === "pending" ? (
              <Alert
                type="info"
                showIcon
                message={t("orgApplication.pendingTitle")}
                description={t("orgApplication.pendingDesc", {
                  orgName: application.org_name,
                })}
              />
            ) : (
              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: 12,
                  flexWrap: "wrap",
                }}
              >
                <div>
                  <Typography.Text strong style={{ display: "block" }}>
                    {application?.status === "rejected"
                      ? t("orgApplication.rejectedTitle")
                      : t("orgApplication.noPermissionTitle")}
                  </Typography.Text>
                  <Typography.Text type="secondary">
                    {application?.status === "rejected"
                      ? t("orgApplication.rejectedDesc", {
                          reason: application.review_comment || "-",
                        })
                      : t("orgApplication.noPermissionDesc")}
                  </Typography.Text>
                </div>
                <Button type="primary" onClick={openInlineApplication}>
                  {application?.status === "rejected"
                    ? t("orgApplication.reapplyButton")
                    : t("orgApplication.applyButton")}
                </Button>
              </div>
            )}
          </Card>
        ) : null}

        <OrgCreationApplicationPanel
          open={applyOpen && !canCreateOrg && ctx?.accountType !== "managed"}
          submitting={applying}
          form={applyForm}
          attachments={attachments}
          onAttachmentsChange={setAttachments}
          onCancel={() => setApplyOpen(false)}
          onSubmit={(values) => void handleSubmitApplication(values)}
        />
      </div>

      <Modal
        open={createOpen}
        title={t("orgSection.createOrg")}
        destroyOnHidden
        confirmLoading={creating}
        onCancel={() => setCreateOpen(false)}
        onOk={() => form.submit()}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => void handleCreate(values)}
        >
          <Form.Item
            name="name"
            label={t("orgSection.orgName")}
            rules={[{ required: true }]}
          >
            <Input placeholder={t("orgSection.orgNamePlaceholder")} />
          </Form.Item>
          <Form.Item name="slug" label={t("orgSection.orgSlug")}>
            <Input placeholder={t("orgSection.orgSlugPlaceholder")} />
          </Form.Item>
          <Form.Item name="description" label={t("orgSection.orgDescription")}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
