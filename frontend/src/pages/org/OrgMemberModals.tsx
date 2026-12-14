import { Button, Drawer, Form, Input, Modal, Select, Space, TreeSelect } from "antd";
import type { FormInstance } from "antd";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { buildDeptTreeSelectData } from "./groups/deptTreeUtils";
import type {
  OrgDepartmentItem,
  OrgMemberItem,
  RBACRoleItem,
} from "./types";

type OrgMemberModalsProps = {
  roles: RBACRoleItem[];
  departments: OrgDepartmentItem[];
  submitting: boolean;
  inviteOpen: boolean;
  managedOpen: boolean;
  editingMember: OrgMemberItem | null;
  resetPwdMember: OrgMemberItem | null;
  inviteForm: FormInstance;
  managedForm: FormInstance;
  editForm: FormInstance;
  pwdForm: FormInstance;
  onCloseInvite: () => void;
  onCloseManaged: () => void;
  onCloseEdit: () => void;
  onCloseResetPwd: () => void;
  onSubmitInvite: (values: {
    email: string;
    role_id?: string;
    department_id?: string;
  }) => void;
  onSubmitManaged: (values: {
    email: string;
    display_name: string;
    password: string;
    employee_no?: string;
    title?: string;
    role_id?: string;
    department_ids?: string[];
  }) => void;
  onSubmitEdit: (values: {
    status: "active" | "suspended";
    employee_no?: string;
    title?: string;
    department_ids?: string[];
    role_ids?: string[];
  }) => void;
  onSubmitResetPwd: (values: { password: string }) => void;
};

export function OrgMemberModals({
  roles,
  departments,
  submitting,
  inviteOpen,
  managedOpen,
  editingMember,
  resetPwdMember,
  inviteForm,
  managedForm,
  editForm,
  pwdForm,
  onCloseInvite,
  onCloseManaged,
  onCloseEdit,
  onCloseResetPwd,
  onSubmitInvite,
  onSubmitManaged,
  onSubmitEdit,
  onSubmitResetPwd,
}: OrgMemberModalsProps) {
  const { t } = useTranslation();
  const roleOptions = useMemo(
    () =>
      roles.map((r) => ({
        value: r.id,
        label: formatBuiltinRoleLabel(t, r.code, r.name),
      })),
    [roles, t],
  );
  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );

  return (
    <>
      <Modal
        open={inviteOpen}
        title={t("orgWorkspace.inviteMember")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseInvite}
        onOk={() => inviteForm.submit()}
      >
        <Form form={inviteForm} layout="vertical" onFinish={onSubmitInvite}>
          <Form.Item
            name="email"
            label={t("profile.email")}
            rules={[{ required: true, type: "email" }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="role_id" label={t("orgWorkspace.rolesColumn")}>
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              options={roleOptions}
            />
          </Form.Item>
          <Form.Item
            name="department_id"
            label={t("orgWorkspace.departmentsColumn")}
          >
            <TreeSelect
              allowClear
              showSearch
              treeNodeFilterProp="title"
              treeDefaultExpandAll
              treeData={deptTreeData}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        open={managedOpen}
        title={t("orgWorkspace.createManagedMember")}
        placement="right"
        width={520}
        styles={{ wrapper: { maxWidth: "100vw" } }}
        destroyOnHidden
        onClose={onCloseManaged}
        footer={
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button disabled={submitting} onClick={onCloseManaged}>
                {t("common.cancel")}
              </Button>
              <Button
                type="primary"
                loading={submitting}
                onClick={() => managedForm.submit()}
              >
                {t("common.save")}
              </Button>
            </Space>
          </div>
        }
      >
        <Form form={managedForm} layout="vertical" onFinish={onSubmitManaged}>
          <Form.Item
            name="email"
            label={t("profile.email")}
            rules={[{ required: true, type: "email" }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="display_name"
            label={t("profile.nickname")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="password"
            label={t("orgWorkspace.initialPassword")}
            rules={[{ required: true, min: 8 }]}
          >
            <Input.Password />
          </Form.Item>
          <Form.Item name="employee_no" label={t("orgWorkspace.employeeNo")}>
            <Input />
          </Form.Item>
          <Form.Item name="title" label={t("orgWorkspace.jobTitle")}>
            <Input />
          </Form.Item>
          <Form.Item name="role_id" label={t("orgWorkspace.rolesColumn")}>
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              options={roleOptions}
            />
          </Form.Item>
          <Form.Item
            name="department_ids"
            label={t("orgWorkspace.departmentsColumn")}
          >
            <TreeSelect
              multiple
              allowClear
              showSearch
              treeNodeFilterProp="title"
              treeDefaultExpandAll
              treeData={deptTreeData}
            />
          </Form.Item>
        </Form>
      </Drawer>

      <Modal
        open={Boolean(editingMember)}
        title={t("orgWorkspace.editMember")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseEdit}
        onOk={() => editForm.submit()}
      >
        <Form form={editForm} layout="vertical" onFinish={onSubmitEdit}>
          <Form.Item name="status" label={t("orgWorkspace.statusColumn")}>
            <Select
              options={[
                { value: "active", label: t("orgWorkspace.statusActive") },
                { value: "suspended", label: t("orgWorkspace.statusSuspended") },
              ]}
            />
          </Form.Item>
          <Form.Item name="employee_no" label={t("orgWorkspace.employeeNo")}>
            <Input />
          </Form.Item>
          <Form.Item name="title" label={t("orgWorkspace.jobTitle")}>
            <Input />
          </Form.Item>
          <Form.Item
            name="department_ids"
            label={t("orgWorkspace.departmentsColumn")}
          >
            <TreeSelect
              multiple
              allowClear
              showSearch
              treeNodeFilterProp="title"
              treeDefaultExpandAll
              treeData={deptTreeData}
            />
          </Form.Item>
          <Form.Item name="role_ids" label={t("orgWorkspace.rolesColumn")}>
            <Select
              mode="multiple"
              allowClear
              showSearch
              optionFilterProp="label"
              options={roleOptions}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        open={Boolean(resetPwdMember)}
        title={t("orgWorkspace.resetPassword")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseResetPwd}
        onOk={() => pwdForm.submit()}
      >
        <Form form={pwdForm} layout="vertical" onFinish={onSubmitResetPwd}>
          <Form.Item
            name="password"
            label={t("orgWorkspace.newPassword")}
            rules={[{ required: true, min: 8 }]}
          >
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
