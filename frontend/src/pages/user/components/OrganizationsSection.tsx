import {
  ApartmentOutlined,
  CheckOutlined,
  CloseOutlined,
  PlusOutlined,
  RightOutlined,
} from "@ant-design/icons";
import {
  Avatar,
  Button,
  Card,
  Empty,
  Form,
  Input,
  Modal,
  Space,
  Tag,
  Typography,
  message,
} from "antd";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import { formatBuiltinRoleLabel } from "../../../utils/roleDisplay";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  switchActiveIdentity,
  type StoredIdentityContext,
} from "../../../identitySession";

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
  const [actingToken, setActingToken] = useState("");
  const [form] = Form.useForm<{
    name: string;
    slug?: string;
    description?: string;
  }>();

  async function reload() {
    setLoading(true);
    try {
      const next = await fetchAndSyncIdentityContext();
      setCtx(next);
    } catch {
      // ignore
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void reload();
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
      await reload();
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

  async function handleAccept(token: string) {
    setActingToken(token);
    try {
      await api(`/invitations/${encodeURIComponent(token)}/accept`, {
        method: "POST",
      });
      messageApi.success(t("orgSection.invitationAccepted"));
      await reload();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setActingToken("");
    }
  }

  async function handleDecline(token: string) {
    setActingToken(token);
    try {
      await api(`/invitations/${encodeURIComponent(token)}/decline`, {
        method: "POST",
      });
      messageApi.success(t("orgSection.invitationDeclined"));
      await reload();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setActingToken("");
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

  const orgs = ctx?.organizations || [];
  const pendingInvitations = ctx?.pendingInvitations || [];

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
          {ctx?.accountType !== "managed" ? (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setCreateOpen(true)}
            >
              {t("orgSection.createOrg")}
            </Button>
          ) : null}
        </div>

        {pendingInvitations.length > 0 ? (
          <Card
            size="small"
            title={t("orgSection.pendingInvitations")}
            style={{ marginBottom: 20, borderRadius: 14 }}
          >
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              {pendingInvitations.map((inv) => (
                <div
                  key={inv.id}
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 12,
                    flexWrap: "wrap",
                  }}
                >
                  <div>
                    <Typography.Text strong>
                      {inv.org_name || inv.org_id}
                    </Typography.Text>
                    {inv.org_slug ? (
                      <Typography.Text
                        type="secondary"
                        style={{ marginLeft: 8 }}
                      >
                        @{inv.org_slug}
                      </Typography.Text>
                    ) : null}
                  </div>
                  <Space>
                    <Button
                      size="small"
                      type="primary"
                      icon={<CheckOutlined />}
                      loading={actingToken === inv.token}
                      onClick={() => void handleAccept(inv.token)}
                    >
                      {t("orgSection.accept")}
                    </Button>
                    <Button
                      size="small"
                      icon={<CloseOutlined />}
                      loading={actingToken === inv.token}
                      onClick={() => void handleDecline(inv.token)}
                    >
                      {t("orgSection.decline")}
                    </Button>
                  </Space>
                </div>
              ))}
            </Space>
          </Card>
        ) : null}

        {orgs.length === 0 && !loading ? (
          <Card style={{ borderRadius: 14 }}>
            <Empty description={t("orgSection.empty")} />
          </Card>
        ) : (
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fill, minmax(300px, 1fr))",
              gap: 16,
            }}
          >
            {orgs.map((item) => (
              <Card
                key={item.org_id}
                hoverable
                style={{ borderRadius: 14 }}
                onClick={() => void handleEnterOrg(item.org_id)}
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
                      src={item.logo_url || undefined}
                      icon={<ApartmentOutlined />}
                      style={{ backgroundColor: "#0f766e", flexShrink: 0 }}
                    />
                    <div style={{ minWidth: 0 }}>
                      <Typography.Text strong ellipsis style={{ display: "block" }}>
                        {item.name}
                      </Typography.Text>
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        @{item.slug}
                      </Typography.Text>
                    </div>
                  </div>
                  <RightOutlined style={{ color: "#9ca3af" }} />
                </div>
                <div style={{ marginTop: 12, display: "flex", gap: 6, flexWrap: "wrap" }}>
                  {item.role_names?.map((rn, idx) => (
                    <Tag key={`${item.roles?.[idx] || rn}-${idx}`} style={{ margin: 0 }}>
                      {formatBuiltinRoleLabel(t, item.roles?.[idx], rn)}
                    </Tag>
                  ))}
                </div>
              </Card>
            ))}
          </div>
        )}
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
