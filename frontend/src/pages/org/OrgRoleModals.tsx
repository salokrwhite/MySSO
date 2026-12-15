import { Button, Checkbox, Drawer, Form, Input, Modal, Select, Space, Spin, TreeSelect } from "antd";
import type { FormInstance } from "antd";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import {
  formatBuiltinRoleLabel,
  formatPermissionLabel,
} from "../../utils/roleDisplay";
import { buildDeptTreeSelectData } from "./groups/deptTreeUtils";
import type { OrgDepartmentItem, PermissionMetaItem, RBACRoleItem } from "./types";

type OrgRoleModalsProps = {
  roles: RBACRoleItem[];
  catalog: PermissionMetaItem[];
  departments: OrgDepartmentItem[];
  bindSubjectType: "user" | "group" | "department";
  subjectOptions: Array<{ value: string; label: string }>;
  subjectSearching?: boolean;
  onSearchSubjectUser?: (keyword: string) => void;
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
  departments,
  bindSubjectType,
  subjectOptions,
  subjectSearching = false,
  onSearchSubjectUser,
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
  const deptTreeData = useMemo(
    () => buildDeptTreeSelectData(departments),
    [departments],
  );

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
          <Form.Item
            name="data_scope"
            label={t("orgWorkspace.roleDataScope")}
            initialValue="all"
          >
            <Select
              options={[
                { value: "all", label: t("orgWorkspace.dataScopeAll") },
                {
                  value: "department_and_sub",
                  label: t("orgWorkspace.dataScopeDeptAndSub"),
                },
                { value: "self", label: t("orgWorkspace.dataScopeSelf") },
              ]}
            />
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
            {bindSubjectType === "department" ? (
              <TreeSelect
                showSearch
                treeNodeFilterProp="title"
                treeDefaultExpandAll={deptTreeData.length <= 50}
                treeData={deptTreeData}
              />
            ) : bindSubjectType === "user" ? (
              <Select
                showSearch
                filterOption={false}
                onSearch={(kw) => onSearchSubjectUser?.(kw)}
                notFoundContent={subjectSearching ? <Spin size="small" /> : null}
                placeholder={t("orgWorkspace.searchMembersPlaceholder")}
                options={subjectOptions}
              />
            ) : (
              <Select showSearch optionFilterProp="label" options={subjectOptions} />
            )}
          </Form.Item>
          <Form.Item
            name="role_id"
            label={t("orgWorkspace.roleName")}
            rules={[{ required: true }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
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
