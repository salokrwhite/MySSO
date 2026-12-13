import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Card, Form, Input, Modal, Space, Switch, Table, Tag, Typography } from "antd";
import { useState } from "react";
import { useAdminI18n } from "../../../i18n";
import type { ScopeDefinition } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type ScopeSettingsProps = {
  scopes: ScopeDefinition[];
  savingScopeKey?: string;
  deletingScopeKey?: string;
  onSave: (scope: ScopeDefinition) => void | Promise<void>;
  onDelete: (key: string) => void | Promise<void>;
};

type ScopeFormValues = ScopeDefinition;

export function ScopeSettings({ scopes, savingScopeKey, deletingScopeKey, onSave, onDelete }: ScopeSettingsProps) {
  const { t, tDynamic } = useAdminI18n();
  const [form] = Form.useForm<ScopeFormValues>();
  const [editingScope, setEditingScope] = useState<ScopeDefinition>();
  const [modalOpen, setModalOpen] = useState(false);

  function openCreateModal() {
    setEditingScope(undefined);
    form.resetFields();
    form.setFieldsValue({
      key: "",
      display_name: "",
      description: "",
      enabled: true,
      developer_selectable: true,
      system: false
    });
    setModalOpen(true);
  }

  function openEditModal(scope: ScopeDefinition) {
    setEditingScope(scope);
    form.setFieldsValue(scope);
    setModalOpen(true);
  }

  async function handleSubmit() {
    const values = await form.validateFields();
    await onSave({
      ...values,
      key: values.key.trim()
    });
    setModalOpen(false);
    setEditingScope(undefined);
    form.resetFields();
  }

  return (
    <SettingsCard
      title={t("admin.scopeSettings")}
      extra={(
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>
          {t("admin.addScope")}
        </Button>
      )}
    >
      <Card size="small" style={{ marginBottom: 16 }}>
        <Typography.Text type="secondary">
          {t("admin.manageTheScopesSupportedBy")}
        </Typography.Text>
      </Card>

      <Table
        rowKey="key"
        pagination={false}
        dataSource={scopes}
        scroll={{ x: 960 }}
        columns={[
          {
            title: "Scope Key",
            dataIndex: "key",
            render: (value: string, record: ScopeDefinition) => (
              <Space>
                <Typography.Text code className="scope-key-code">{value}</Typography.Text>
                {record.system ? <Tag color="blue">{t("admin.system")}</Tag> : null}
              </Space>
            )
          },
          { title: t("admin.displayName"), dataIndex: "display_name", render: (value: string) => tDynamic(value) },
          {
            title: t("admin.description2"),
            dataIndex: "description",
            render: (value: string) => <Typography.Text type="secondary">{tDynamic(value)}</Typography.Text>
          },
          {
            title: t("admin.status"),
            render: (_, record: ScopeDefinition) => (
              <Space wrap>
                <Tag color={record.enabled ? "green" : "default"}>{record.enabled ? t("admin.enabled3") : t("admin.disabled3")}</Tag>
                <Tag color={record.developer_selectable ? "gold" : "default"}>
                  {record.developer_selectable ? t("admin.developerSelectable") : t("admin.adminOnly")}
                </Tag>
              </Space>
            )
          },
          {
            title: t("admin.actions"),
            render: (_, record: ScopeDefinition) => (
              <Space wrap>
                <Button onClick={() => openEditModal(record)} loading={savingScopeKey === record.key}>
                  {t("admin.edit")}
                </Button>
                <Button
                  danger
                  ghost
                  icon={<DeleteOutlined />}
                  disabled={record.system}
                  loading={deletingScopeKey === record.key}
                  onClick={() => {
                    Modal.confirm({
                      title: t("admin.deleteScope"),
                      content: t("admin.afterDeletionDevelopersWillNo", { key: record.key }),
                      okText: t("admin.confirmDelete"),
                      cancelText: t("admin.cancel"),
                      okButtonProps: { danger: true },
                      onOk: () => onDelete(record.key)
                    });
                  }}
                >
                  {t("admin.delete")}
                </Button>
              </Space>
            )
          }
        ]}
      />

      <Modal
        title={editingScope ? t("admin.editScope", { key: editingScope.key }) : t("admin.addScope")}
        open={modalOpen}
        okText={t("admin.save")}
        cancelText={t("admin.cancel")}
        confirmLoading={savingScopeKey === (editingScope?.key || form.getFieldValue("key") || "__new__")}
        onOk={() => void handleSubmit()}
        onCancel={() => {
          if (savingScopeKey) {
            return;
          }
          setModalOpen(false);
          setEditingScope(undefined);
          form.resetFields();
        }}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            label="Scope Key"
            name="key"
            rules={[
              { required: true, whitespace: true, message: t("admin.pleaseEnterTheScopeKey") },
              { pattern: /^[a-z0-9._-]+$/, message: t("admin.onlyLowercaseLettersNumbersDots") }
            ]}
          >
            <Input disabled={Boolean(editingScope)} placeholder={t("admin.forExampleGatewayRead")} />
          </Form.Item>
          <Form.Item label={t("admin.displayName")} name="display_name" rules={[{ required: true, whitespace: true, message: t("admin.pleaseEnterTheDisplayName") }]}>
            <Input placeholder={t("admin.exampleReadProtectedGatewayResources")} />
          </Form.Item>
          <Form.Item label={t("admin.description2")} name="description" rules={[{ required: true, whitespace: true, message: t("admin.pleaseEnterTheDescription") }]}>
            <Input.TextArea rows={4} />
          </Form.Item>
          <Form.Item label={t("admin.enabled2")} name="enabled" valuePropName="checked">
            <Switch checkedChildren={t("admin.on")} unCheckedChildren={t("admin.off")} />
          </Form.Item>
          <Form.Item label={t("admin.allowDeveloperSelection")} name="developer_selectable" valuePropName="checked">
            <Switch checkedChildren={t("admin.open")} unCheckedChildren={t("admin.restricted")} />
          </Form.Item>
        </Form>
      </Modal>
    </SettingsCard>
  );
}
