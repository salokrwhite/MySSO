import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Card, Form, Input, Modal, Space, Switch, Table, Tag, Typography } from "antd";
import { useState } from "react";
import { useAdminI18n, type AdminTranslationKey } from "../../../i18n";
import type { ScopeDefinition } from "../../../types";
import { SettingsCard } from "../../common/SettingsCard";

type BuiltinScopeLocaleMeta = {
  nameKey: AdminTranslationKey;
  descKey: AdminTranslationKey;
  defaultNames: string[];
  defaultDescs: string[];
};

const BUILTIN_SCOPE_I18N: Record<string, BuiltinScopeLocaleMeta> = {
  openid: {
    nameKey: "admin.builtinScopeOpenidName",
    descKey: "admin.builtinScopeOpenidDesc",
    defaultNames: ["基础登录", "basic sign-in"],
    defaultDescs: [
      "确认用户身份并建立 oidc 登录会话。",
      "confirm user identity and establish an oidc login session.",
    ],
  },
  profile: {
    nameKey: "admin.builtinScopeProfileName",
    descKey: "admin.builtinScopeProfileDesc",
    defaultNames: ["公开资料", "public profile"],
    defaultDescs: [
      "允许读取昵称、头像等公开资料。",
      "allow reading public profile information such as display name and avatar.",
    ],
  },
  email: {
    nameKey: "admin.builtinScopeEmailName",
    descKey: "admin.builtinScopeEmailDesc",
    defaultNames: ["邮箱资料", "email address"],
    defaultDescs: [
      "允许读取账号邮箱地址。",
      "allow reading the account email address.",
    ],
  },
  phone: {
    nameKey: "admin.builtinScopePhoneName",
    descKey: "admin.builtinScopePhoneDesc",
    defaultNames: ["手机号资料", "phone number", "phone number information"],
    defaultDescs: [
      "允许读取账号绑定手机号。",
      "allow reading the bound phone number.",
    ],
  },
  country: {
    nameKey: "admin.builtinScopeCountryName",
    descKey: "admin.builtinScopeCountryDesc",
    defaultNames: ["国家/地区资料", "country / region"],
    defaultDescs: [
      "允许读取账号注册的国家/地区。",
      "allow reading the registered country or region.",
    ],
  },
  role: {
    nameKey: "admin.builtinScopeRoleName",
    descKey: "admin.builtinScopeRoleDesc",
    defaultNames: ["账号角色信息", "account role"],
    defaultDescs: [
      "允许读取账号当前角色标识，例如 user、developer、admin。",
      "allow reading the account role identifier (e.g., user, developer, admin).",
    ],
  },
  "gateway.read": {
    nameKey: "admin.builtinScopeGatewayReadName",
    descKey: "admin.builtinScopeGatewayReadDesc",
    defaultNames: ["网关受保护资源读取", "protected gateway read", "protected gateway resource read"],
    defaultDescs: [
      "允许访问系统里受 scope 保护的网关或 api 资源。",
      "allow accessing scope-protected gateway or api resources.",
    ],
  },
  org: {
    nameKey: "admin.builtinScopeOrgName",
    descKey: "admin.builtinScopeOrgDesc",
    defaultNames: ["组织信息", "organization info"],
    defaultDescs: [
      "允许读取当前组织的 id、标识与名称。",
      "access active organization id, slug, and name",
      "access active organization id, slug, and name.",
    ],
  },
  groups: {
    nameKey: "admin.builtinScopeGroupsName",
    descKey: "admin.builtinScopeGroupsDesc",
    defaultNames: ["组织用户组", "organization groups"],
    defaultDescs: [
      "允许读取用户在当前组织内所属的自定义用户组。",
      "access user's custom group memberships in the active organization",
      "access user's custom group memberships in the active organization.",
    ],
  },
  roles: {
    nameKey: "admin.builtinScopeRolesName",
    descKey: "admin.builtinScopeRolesDesc",
    defaultNames: ["组织角色", "organization roles"],
    defaultDescs: [
      "允许读取用户在当前组织内被分配的角色。",
      "access user's assigned roles in the active organization",
      "access user's assigned roles in the active organization.",
    ],
  },
};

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

  function formatScopeDisplayName(record: ScopeDefinition) {
    const meta = BUILTIN_SCOPE_I18N[record.key];
    const trimmed = (record.display_name || "").trim();
    if (meta && (!trimmed || meta.defaultNames.includes(trimmed.toLowerCase()))) {
      return t(meta.nameKey);
    }
    return tDynamic(trimmed);
  }

  function formatScopeDescription(record: ScopeDefinition) {
    const meta = BUILTIN_SCOPE_I18N[record.key];
    const trimmed = (record.description || "").trim();
    if (meta && (!trimmed || meta.defaultDescs.includes(trimmed.toLowerCase()))) {
      return t(meta.descKey);
    }
    return tDynamic(trimmed);
  }

  function openEditModal(scope: ScopeDefinition) {
    setEditingScope(scope);
    form.setFieldsValue({
      ...scope,
      display_name: formatScopeDisplayName(scope),
      description: formatScopeDescription(scope),
    });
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
        scroll={{ x: 1120 }}
        columns={[
          {
            title: "Scope Key",
            dataIndex: "key",
            width: 190,
            render: (value: string, record: ScopeDefinition) => (
              <Space>
                <Typography.Text code className="scope-key-code">{value}</Typography.Text>
                {record.system ? <Tag color="blue">{t("admin.system")}</Tag> : null}
              </Space>
            )
          },
          {
            title: t("admin.displayName"),
            dataIndex: "display_name",
            width: 210,
            render: (_: string, record: ScopeDefinition) => formatScopeDisplayName(record),
          },
          {
            title: t("admin.description2"),
            dataIndex: "description",
            width: 340,
            render: (_: string, record: ScopeDefinition) => (
              <Typography.Text type="secondary">
                {formatScopeDescription(record)}
              </Typography.Text>
            ),
          },
          {
            title: t("admin.status"),
            width: 200,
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
            width: 190,
            fixed: "right" as const,
            render: (_, record: ScopeDefinition) => (
              <Space size={8}>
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
