import { KeyOutlined, PlusOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Form,
  Input,
  Modal,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { orgApi, type OrgAppItem, type OrgGroupItem } from "./orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";

type OrgAppsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

const DEFAULT_SCOPES = [
  "openid",
  "profile",
  "email",
  "phone",
  "org",
  "groups",
  "roles",
  "gateway.read",
];

export function OrgAppsPanel({ orgId, canWrite }: OrgAppsPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [apps, setApps] = useState<OrgAppItem[]>([]);
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrgAppItem | null>(null);
  const [secretModalValue, setSecretModalValue] = useState("");
  const [accessApp, setAccessApp] = useState<OrgAppItem | null>(null);
  const [selectedAccessGroups, setSelectedAccessGroups] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [aRes, gRes] = await Promise.all([
        orgApi.listApps(orgId),
        orgApi.listGroups(orgId).catch(() => ({ items: [] })),
      ]);
      setApps(aRes.items || []);
      setGroups(gRes.items || []);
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

  async function handleSaveApp(values: {
    name: string;
    description?: string;
    redirect_uris_text: string;
    scopes: string[];
  }) {
    setSubmitting(true);
    const redirectURIs = values.redirect_uris_text
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean);
    try {
      if (editing) {
        await orgApi.updateApp(orgId, editing.id, {
          name: values.name,
          description: values.description,
          redirect_uris: redirectURIs,
          scopes: values.scopes,
        });
        messageApi.success(t("orgWorkspace.saved"));
      } else {
        const res = await orgApi.createApp(orgId, {
          name: values.name,
          description: values.description,
          redirect_uris: redirectURIs,
          scopes: values.scopes,
        });
        setSecretModalValue(res.client_secret);
      }
      setModalOpen(false);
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
    try {
      const res = await orgApi.listAppAccessGroups(orgId, app.id);
      setSelectedAccessGroups((res.items || []).map((i) => i.group_id));
    } catch {
      setSelectedAccessGroups([]);
    }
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
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.appsTitle")}
        </Typography.Title>
        {canWrite ? (
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditing(null);
              form.setFieldsValue({
                scopes: ["openid", "profile", "email", "org"],
              });
              setModalOpen(true);
            }}
          >
            {t("orgWorkspace.createApp")}
          </Button>
        ) : null}
      </div>

      <Table
        rowKey="id"
        loading={loading}
        dataSource={apps}
        scroll={{ x: 860 }}
        pagination={false}
        columns={[
          {
            title: t("orgWorkspace.appName"),
            render: (_, r) => (
              <div>
                <Typography.Text strong>{r.name}</Typography.Text>
                <div>
                  <Typography.Text copyable type="secondary" style={{ fontSize: 12 }}>
                    {r.client_id}
                  </Typography.Text>
                </div>
              </div>
            ),
          },
          {
            title: t("orgWorkspace.statusColumn"),
            dataIndex: "status",
            width: 130,
            render: (v: string) => (
              <Tag
                color={
                  v === "approved"
                    ? "green"
                    : v === "rejected" || v === "disabled"
                      ? "red"
                      : "gold"
                }
              >
                {v}
              </Tag>
            ),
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
          ...(canWrite
            ? [
                {
                  title: t("orgWorkspace.actionsColumn"),
                  fixed: "right" as const,
                  width: 280,
                  render: (_: unknown, r: OrgAppItem) => (
                    <Space size={6} wrap>
                      <Button
                        size="small"
                        onClick={() => {
                          setEditing(r);
                          form.setFieldsValue({
                            name: r.name,
                            description: r.description,
                            redirect_uris_text: (r.redirect_uris || []).join("\n"),
                            scopes: r.scopes || [],
                          });
                          setModalOpen(true);
                        }}
                      >
                        {t("common.edit")}
                      </Button>
                      <Button
                        size="small"
                        onClick={() => void openAccessGroupsModal(r)}
                      >
                        {t("orgWorkspace.accessGroups")}
                      </Button>
                      <Popconfirm
                        title={t("orgWorkspace.resetSecretConfirm")}
                        onConfirm={() =>
                          void orgApi
                            .resetAppSecret(orgId, r.id)
                            .then((res) => setSecretModalValue(res.client_secret))
                        }
                      >
                        <Button size="small" icon={<KeyOutlined />}>
                          {t("orgWorkspace.resetSecret")}
                        </Button>
                      </Popconfirm>
                      <Popconfirm
                        title={t("orgWorkspace.deleteAppConfirm")}
                        onConfirm={() =>
                          void orgApi.deleteApp(orgId, r.id).then(() => load())
                        }
                      >
                        <Button size="small" danger>
                          {t("orgWorkspace.delete")}
                        </Button>
                      </Popconfirm>
                    </Space>
                  ),
                },
              ]
            : []),
        ]}
      />

      <Modal
        open={modalOpen}
        title={
          editing ? t("orgWorkspace.editApp") : t("orgWorkspace.createApp")
        }
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={(v) => void handleSaveApp(v)}>
          <Form.Item name="name" label={t("orgWorkspace.appName")} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("orgWorkspace.description")}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item
            name="redirect_uris_text"
            label="Redirect URIs (one per line)"
            rules={[{ required: true }]}
          >
            <Input.TextArea rows={3} placeholder="https://app.example.com/callback" />
          </Form.Item>
          <Form.Item name="scopes" label="Scopes">
            <Select
              mode="multiple"
              options={DEFAULT_SCOPES.map((s) => ({ value: s, label: s }))}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        open={Boolean(secretModalValue)}
        title="Client Secret"
        footer={
          <Button type="primary" onClick={() => setSecretModalValue("")}>
            {t("common.confirm")}
          </Button>
        }
        onCancel={() => setSecretModalValue("")}
      >
        <Alert
          type="warning"
          showIcon
          title={t("orgWorkspace.secretOnceNotice")}
          style={{ marginBottom: 12 }}
        />
        <Typography.Paragraph copyable code>
          {secretModalValue}
        </Typography.Paragraph>
      </Modal>

      <Modal
        open={Boolean(accessApp)}
        title={t("orgWorkspace.accessGroups")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => setAccessApp(null)}
        onOk={async () => {
          if (!accessApp) return;
          setSubmitting(true);
          try {
            await orgApi.updateAppAccessGroups(
              orgId,
              accessApp.id,
              selectedAccessGroups,
            );
            messageApi.success(t("orgWorkspace.saved"));
            setAccessApp(null);
          } finally {
            setSubmitting(false);
          }
        }}
      >
        <Select
          mode="multiple"
          style={{ width: "100%" }}
          value={selectedAccessGroups}
          onChange={setSelectedAccessGroups}
          options={groups.map((g) => ({ value: g.id, label: g.name }))}
        />
      </Modal>
    </Card>
  );
}
