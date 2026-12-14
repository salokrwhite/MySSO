import { Button, Checkbox, Drawer, Form, Input, Modal, Select, Space } from "antd";
import type { FormInstance } from "antd";
import { useTranslation } from "react-i18next";
import {
  formatBuiltinRoleLabel,
  formatPermissionLabel,
} from "../../utils/roleDisplay";
import type { PermissionMetaItem, RBACRoleItem } from "./types";

type OrgRoleModalsProps = {
  roles: RBACRoleItem[];
  catalog: PermissionMetaItem[];
  subjectOptions: Array<{ value: string; label: string }>;
  editingRole: RBACRoleItem | null;
  roleModalOpen: boolean;
  bindModalOpen: boolean;
  submitting: boolean;
  roleForm: FormInstance;
  bindForm: FormInstance;
  onSubjectTypeChange: (value: "user" | "group" | "department") => void;
  onCloseRoleModal: () => void;
  onCloseBindModal: () => void;
  onSubmitRole: (values: {
    code?: string;
    name: string;
    description?: string;
    data_scope?: "all" | "department_and_sub" | "self";
    permissions: string[];
  }) => void;
  onSubmitBind: (values: {
    subject_type: "user" | "group" | "department";
    subject_id: string;
    role_id: string;
  }) => void;
};

export function OrgRoleModals({
  roles,
  catalog,
  subjectOptions,
  editingRole,
  roleModalOpen,
  bindModalOpen,
  submitting,
  roleForm,
  bindForm,
  onSubjectTypeChange,
  onCloseRoleModal,
  onCloseBindModal,
  onSubmitRole,
  onSubmitBind,
}: OrgRoleModalsProps) {
  const { t } = useTranslation();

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
        width={560}
        styles={{ wrapper: { maxWidth: "100vw" } }}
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
              <Input placeholder="e.g. dept_manager" />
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
            <Checkbox.Group style={{ width: "100%" }}>
              <div
                style={{
                  display: "grid",
                  gridTemplateColumns: "repeat(auto-fill, minmax(220px, 1fr))",
                  gap: 10,
                }}
              >
                {catalog.map((p) => (
                  <Checkbox key={p.code} value={p.code}>
                    {formatPermissionLabel(t, p.code, p.label)}
                  </Checkbox>
                ))}
              </div>
            </Checkbox.Group>
          </Form.Item>
        </Form>
      </Drawer>

      <Modal
        open={bindModalOpen}
        title={t("orgWorkspace.bindRole")}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseBindModal}
        onOk={() => bindForm.submit()}
      >
        <Form form={bindForm} layout="vertical" onFinish={onSubmitBind}>
          <Form.Item
            name="subject_type"
            label={t("orgWorkspace.subjectType")}
            rules={[{ required: true }]}
          >
            <Select
              onChange={(val) => {
                onSubjectTypeChange(val);
                bindForm.setFieldValue("subject_id", undefined);
              }}
              options={[
                { value: "user", label: t("orgWorkspace.subjectUser") },
                { value: "group", label: t("orgWorkspace.subjectGroup") },
                {
                  value: "department",
                  label: t("orgWorkspace.subjectDepartment"),
                },
              ]}
            />
          </Form.Item>
          <Form.Item
            name="subject_id"
            label={t("orgWorkspace.subjectTarget")}
            rules={[{ required: true }]}
          >
            <Select showSearch optionFilterProp="label" options={subjectOptions} />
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
