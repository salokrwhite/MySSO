import { PlusOutlined } from "@ant-design/icons";
import {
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
import { orgApi, type OrgGroupItem, type OrgMemberItem } from "./orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";

type OrgGroupsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgGroupsPanel({ orgId, canWrite }: OrgGroupsPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [groups, setGroups] = useState<OrgGroupItem[]>([]);
  const [members, setMembers] = useState<OrgMemberItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrgGroupItem | null>(null);
  const [memberModalGroup, setMemberModalGroup] = useState<OrgGroupItem | null>(
    null,
  );
  const [selectedUserIds, setSelectedUserIds] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm<{ name: string; description?: string }>();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [gRes, mRes] = await Promise.all([
        orgApi.listGroups(orgId),
        orgApi.listMembers(orgId, 1, 200).catch(() => ({ items: [], total: 0 })),
      ]);
      setGroups(gRes.items || []);
      setMembers(mRes.items || []);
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

  async function handleSubmit(values: { name: string; description?: string }) {
    setSubmitting(true);
    try {
      if (editing) {
        await orgApi.updateGroup(orgId, editing.id, values);
      } else {
        await orgApi.createGroup(orgId, values);
      }
      messageApi.success(t("orgWorkspace.saved"));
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

  async function handleSaveMembers() {
    if (!memberModalGroup) return;
    setSubmitting(true);
    try {
      await orgApi.replaceGroupMembers(orgId, memberModalGroup.id, selectedUserIds);
      messageApi.success(t("orgWorkspace.saved"));
      setMemberModalGroup(null);
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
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
          {t("orgWorkspace.groupsTitle")}
        </Typography.Title>
        {canWrite ? (
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditing(null);
              form.resetFields();
              setModalOpen(true);
            }}
          >
            {t("orgWorkspace.createGroup")}
          </Button>
        ) : null}
      </div>

      <Table
        rowKey="id"
        loading={loading}
        dataSource={groups}
        pagination={false}
        columns={[
          { title: t("orgWorkspace.groupName"), dataIndex: "name" },
          { title: t("orgWorkspace.description"), dataIndex: "description" },
          {
            title: t("orgWorkspace.memberCount"),
            width: 120,
            render: (_, r) => <Tag>{(r.member_ids || []).length}</Tag>,
          },
          ...(canWrite
            ? [
                {
                  title: t("orgWorkspace.actionsColumn"),
                  width: 240,
                  render: (_: unknown, r: OrgGroupItem) => (
                    <Space size={6}>
                      <Button
                        size="small"
                        onClick={() => {
                          setMemberModalGroup(r);
                          setSelectedUserIds(r.member_ids || []);
                        }}
                      >
                        {t("orgWorkspace.manageMembers")}
                      </Button>
                      <Button
                        size="small"
                        onClick={() => {
                          setEditing(r);
                          form.setFieldsValue({
                            name: r.name,
                            description: r.description,
                          });
                          setModalOpen(true);
                        }}
                      >
                        {t("common.edit")}
                      </Button>
                      <Popconfirm
                        title={t("orgWorkspace.deleteGroupConfirm")}
                        onConfirm={() =>
                          void orgApi
                            .deleteGroup(orgId, r.id)
                            .then(() => load())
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
          editing ? t("orgWorkspace.editGroup") : t("orgWorkspace.createGroup")
        }
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={(v) => void handleSubmit(v)}>
          <Form.Item name="name" label={t("orgWorkspace.groupName")} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("orgWorkspace.description")}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        open={Boolean(memberModalGroup)}
        title={t("orgWorkspace.manageMembers")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => setMemberModalGroup(null)}
        onOk={() => void handleSaveMembers()}
      >
        <Select
          mode="multiple"
          style={{ width: "100%" }}
          value={selectedUserIds}
          onChange={setSelectedUserIds}
          options={members.map((m) => ({
            value: m.user_id,
            label: m.display_name ? `${m.display_name} (${m.email})` : m.email || m.user_id,
          }))}
        />
      </Modal>
    </Card>
  );
}
