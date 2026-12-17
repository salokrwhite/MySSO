import { Button, Drawer, Form, Grid, Input, Modal, Select, Space, Spin } from "antd";
import type { FormInstance } from "antd";
import { useTranslation } from "react-i18next";
import { PermissionMatrixPicker } from "../../../../components/PermissionMatrixPicker";
import type { PermissionMetaItem } from "../../../../types/rbac";
import { formatBuiltinRoleLabel } from "../../../../utils/roleDisplay";
import type { AdminRBACRoleItem } from "../../services/adminRolesApi";

type AdminRoleModalsProps = {
  roles: AdminRBACRoleItem[];
  catalog: PermissionMetaItem[];
  users: Array<{ id: string; email: string; display_name?: string }>;
  searchingUsers?: boolean;
  onSearchUsers?: (keyword: string) => void;
  editingRole: AdminRBACRoleItem | null;
  roleModalOpen: boolean;
  bindModalOpen: boolean;
  submitting: boolean;
  roleForm: FormInstance;
  bindForm: FormInstance;
  onCloseRoleModal: () => void;
  onCloseBindModal: () => void;
  onSubmitRole: (values: {
    code?: string;
    name: string;
    description?: string;
    permissions: string[];
  }) => void;
  onSubmitBind: (values: { user_id: string; role_id: string }) => void;
};

export function AdminRoleModals({
  roles,
  catalog,
  users,
  searchingUsers = false,
  onSearchUsers,
  editingRole,
  roleModalOpen,
  bindModalOpen,
  submitting,
  roleForm,
  bindForm,
  onCloseRoleModal,
  onCloseBindModal,
  onSubmitRole,
  onSubmitBind,
}: AdminRoleModalsProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  return (
    <>
      <Drawer
        open={roleModalOpen}
        title={
          editingRole
            ? t("orgWorkspace.editRole")
            : t("orgWorkspace.createRole")
        }
        placement="right"
        width={isMobile ? "100%" : 640}
        styles={{
          wrapper: { maxWidth: "100vw" },
          body: { padding: isMobile ? 16 : 24 },
        }}
        destroyOnHidden
        onClose={onCloseRoleModal}
        footer={
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button disabled={submitting} onClick={onCloseRoleModal}>
                {t("common.cancel")}
              </Button>
              <Button
                type="primary"
                loading={submitting}
                onClick={() => roleForm.submit()}
              >
                {t("common.save")}
              </Button>
            </Space>
          </div>
        }
      >
        <Form form={roleForm} layout="vertical" onFinish={onSubmitRole}>
          {!editingRole ? (
            <Form.Item
              name="code"
              label={t("orgWorkspace.roleCode")}
              rules={[{ required: true }]}
            >
              <Input placeholder="e.g. platform_auditor" />
            </Form.Item>
          ) : null}
          <Form.Item
            name="name"
            label={t("orgWorkspace.roleName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("orgWorkspace.description")}>
            <Input />
          </Form.Item>
          <Form.Item name="permissions" label={t("orgWorkspace.permissions")}>
            <PermissionMatrixPicker catalog={catalog} />
          </Form.Item>
        </Form>
      </Drawer>

      <Modal
        open={bindModalOpen}
        title={t("orgWorkspace.bindRole")}
        width={isMobile ? "calc(100vw - 24px)" : 480}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseBindModal}
        onOk={() => bindForm.submit()}
      >
        <Form form={bindForm} layout="vertical" onFinish={onSubmitBind}>
          <Form.Item
            name="user_id"
            label={t("orgWorkspace.subjectUser")}
            rules={[{ required: true }]}
          >
            <Select
              showSearch
              filterOption={onSearchUsers ? false : undefined}
              optionFilterProp={onSearchUsers ? undefined : "label"}
              onSearch={onSearchUsers}
              notFoundContent={searchingUsers ? <Spin size="small" /> : null}
              options={users.map((u) => ({
                value: u.id,
                label: u.display_name
                  ? `${u.display_name} (${u.email})`
                  : u.email,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="role_id"
            label={t("orgWorkspace.roleName")}
            rules={[{ required: true }]}
          >
            <Select
              options={roles.map((r) => ({
                value: r.id,
                label: formatBuiltinRoleLabel(t, r.code, r.name),
              }))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
