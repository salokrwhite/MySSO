import { DeleteOutlined, UserAddOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Form,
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
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import { orgApi } from "../services/orgApi";
import type { OrgMemberItem, OrgResourceDelegateItem } from "../types";

type ResourceDelegatesModalProps = {
  open: boolean;
  orgId: string;
  resourceType: "app" | "group";
  resourceId: string;
  resourceName: string;
  onClose: () => void;
};

export function ResourceDelegatesModal({
  open,
  orgId,
  resourceType,
  resourceId,
  resourceName,
  onClose,
}: ResourceDelegatesModalProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<OrgResourceDelegateItem[]>([]);
  const [members, setMembers] = useState<OrgMemberItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm<{
    user_id: string;
    permission_level: "read" | "manage";
  }>();

  const load = useCallback(async () => {
    if (!open || !orgId || !resourceId) return;
    setLoading(true);
    try {
      const [delRes, memRes] = await Promise.all([
        resourceType === "app"
          ? orgApi.listAppDelegates(orgId, resourceId)
          : orgApi.listGroupDelegates(orgId, resourceId),
        orgApi.listMembers(orgId, 1, 200, "", "", "active").catch(() => ({
          items: [],
          total: 0,
        })),
      ]);
      setItems(delRes.items || []);
      setMembers(memRes.items || []);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setLoading(false);
    }
  }, [messageApi, open, orgId, resourceId, resourceType, t]);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleAdd(values: {
    user_id: string;
    permission_level: "read" | "manage";
  }) {
    setSaving(true);
    try {
      if (resourceType === "app") {
        await orgApi.upsertAppDelegate(orgId, resourceId, values);
      } else {
        await orgApi.upsertGroupDelegate(orgId, resourceId, values);
      }
      messageApi.success(t("orgWorkspace.saved"));
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.operationFailed")));
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(userId: string) {
    try {
      if (resourceType === "app") {
        await orgApi.deleteAppDelegate(orgId, resourceId, userId);
      } else {
        await orgApi.deleteGroupDelegate(orgId, resourceId, userId);
      }
      messageApi.success(t("orgWorkspace.deleted"));
      await load();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.operationFailed")));
    }
  }

  return (
    <Modal
      open={open}
      title={t("orgWorkspace.delegatesModalTitle", { name: resourceName })}
      width={680}
      destroyOnHidden
      footer={[
        <Button key="close" onClick={onClose}>
          {t("common.close")}
        </Button>,
      ]}
      onCancel={onClose}
    >
      {contextHolder}
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Alert
          type="info"
          showIcon
          message={
            resourceType === "app"
              ? t("orgWorkspace.appDelegatesHint")
              : t("orgWorkspace.groupDelegatesHint")
          }
        />

        <Form
          form={form}
          layout="inline"
          initialValues={{ permission_level: "manage" }}
          onFinish={(v) => void handleAdd(v)}
          style={{ display: "flex", flexWrap: "wrap", gap: 8 }}
        >
          <Form.Item
            name="user_id"
            rules={[{ required: true, message: t("orgWorkspace.selectMemberRequired") }]}
            style={{ flex: 1, minWidth: 220, marginInlineEnd: 0 }}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t("orgWorkspace.selectMemberPlaceholder")}
              options={members.map((m) => ({
                value: m.user_id,
                label: m.display_name
                  ? `${m.display_name} (${m.email || m.user_id})`
                  : m.email || m.user_id,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="permission_level"
            rules={[{ required: true }]}
            style={{ width: 140, marginInlineEnd: 0 }}
          >
            <Select
              options={[
                { value: "manage", label: t("orgWorkspace.delegateLevelManage") },
                { value: "read", label: t("orgWorkspace.delegateLevelRead") },
              ]}
            />
          </Form.Item>
          <Form.Item style={{ marginInlineEnd: 0 }}>
            <Button
              type="primary"
              htmlType="submit"
              icon={<UserAddOutlined />}
              loading={saving}
            >
              {t("orgWorkspace.addDelegate")}
            </Button>
          </Form.Item>
        </Form>

        <Table
          rowKey="user_id"
          loading={loading}
          dataSource={items}
          pagination={false}
          size="small"
          scroll={{ x: "max-content" }}
          columns={[
            {
              title: t("orgWorkspace.memberColumn"),
              render: (_: unknown, record: OrgResourceDelegateItem) => (
                <Space direction="vertical" size={0}>
                  <Typography.Text strong>
                    {record.user_display_name || record.user_email || record.user_id}
                  </Typography.Text>
                  {record.user_email ? (
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {record.user_email}
                    </Typography.Text>
                  ) : null}
                </Space>
              ),
            },
            {
              title: t("orgWorkspace.delegateLevelColumn"),
              dataIndex: "permission_level",
              width: 120,
              render: (lv: string) => (
                <Tag color={lv === "manage" ? "blue" : "default"}>
                  {lv === "manage"
                    ? t("orgWorkspace.delegateLevelManage")
                    : t("orgWorkspace.delegateLevelRead")}
                </Tag>
              ),
            },
            {
              title: t("common.action"),
              width: 90,
              render: (_: unknown, record: OrgResourceDelegateItem) => (
                <Popconfirm
                  title={t("orgWorkspace.removeDelegateConfirm")}
                  onConfirm={() => void handleDelete(record.user_id)}
                >
                  <Button size="small" danger icon={<DeleteOutlined />} />
                </Popconfirm>
              ),
            },
          ]}
        />
      </Space>
    </Modal>
  );
}
