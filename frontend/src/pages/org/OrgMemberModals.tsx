import { Alert, Button, Checkbox, Drawer, Form, Input, Modal, Select, Space, Tabs, TreeSelect, Typography } from "antd";
import type { FormInstance } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { buildDeptTreeSelectData } from "./groups/deptTreeUtils";
import {
  BatchInviteTab,
  BatchManagedImportTab,
} from "./OrgMemberBatchTabs";
import { orgApi } from "./services/orgApi";
import type {
  OrgDepartmentItem,
  OrgMemberItem,
  RBACRoleItem,
} from "./types";

const SIMPLE_EMAIL_RE = /^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/;

function isValidSimpleEmail(email: string): boolean {
  return email.length > 0 && email.length <= 254 && SIMPLE_EMAIL_RE.test(email);
}

type OrgMemberModalsProps = {
  orgId: string;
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
  onSwitchToInvite?: (email: string) => void;
  onBatchInviteDone?: () => Promise<void>;
  onBatchManagedDone?: () => Promise<void>;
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
    force_password_change?: boolean;
  }) => void;
  onSubmitEdit: (values: {
    status: "active" | "suspended";
    employee_no?: string;
    title?: string;
    department_ids?: string[];
    role_ids?: string[];
  }) => void;
  onSubmitResetPwd: (values: { password: string; force_password_change?: boolean }) => void;
};

export function OrgMemberModals({
  orgId,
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
  onSwitchToInvite,
  onBatchInviteDone,
  onBatchManagedDone,
  onCloseEdit,
  onCloseResetPwd,
  onSubmitInvite,
  onSubmitManaged,
  onSubmitEdit,
  onSubmitResetPwd,
}: OrgMemberModalsProps) {
  const { t } = useTranslation();
  const [inviteTab, setInviteTab] = useState<"single" | "batch">("single");
  const [managedTab, setManagedTab] = useState<"single" | "batch">("single");

  useEffect(() => {
    if (inviteOpen) {
      setInviteTab("single");
    }
  }, [inviteOpen]);

  useEffect(() => {
    if (managedOpen) {
      setManagedTab("single");
    }
  }, [managedOpen]);
  const [emailCheckState, setEmailCheckState] = useState<{
    email: string;
    checking: boolean;
    exists: boolean;
    isMember: boolean;
    domainVerified: boolean;
    checked: boolean;
  }>({
    email: "",
    checking: false,
    exists: false,
    isMember: false,
    domainVerified: true,
    checked: false,
  });
  const emailCheckSeqRef = useRef(0);
  const emailTimerRef = useRef<number | null>(null);
  const watchedManagedEmail = Form.useWatch("email", managedForm) as
    | string
    | undefined;

  useEffect(() => {
    if (!managedOpen) {
      setEmailCheckState({
        email: "",
        checking: false,
        exists: false,
        isMember: false,
        domainVerified: true,
        checked: false,
      });
      return;
    }
    const normalized = (watchedManagedEmail || "").trim().toLowerCase();
    if (!isValidSimpleEmail(normalized)) {
      setEmailCheckState({
        email: normalized,
        checking: false,
        exists: false,
        isMember: false,
        domainVerified: true,
        checked: false,
      });
      return;
    }
    if (emailTimerRef.current) {
      window.clearTimeout(emailTimerRef.current);
    }
    emailTimerRef.current = window.setTimeout(() => {
      const seq = ++emailCheckSeqRef.current;
      setEmailCheckState((prev) => ({
        ...prev,
        email: normalized,
        checking: true,
      }));
      void orgApi
        .checkManagedEmail(orgId, normalized)
        .then((res) => {
          if (seq !== emailCheckSeqRef.current) return;
          setEmailCheckState({
            email: normalized,
            checking: false,
            exists: Boolean(res.exists),
            isMember: Boolean(res.is_member),
            domainVerified: res.domain_verified !== false,
            checked: true,
          });
        })
        .catch(() => {
          if (seq !== emailCheckSeqRef.current) return;
          setEmailCheckState((prev) => ({
            ...prev,
            checking: false,
            checked: false,
          }));
        });
    }, 320);
    return () => {
      if (emailTimerRef.current) {
        window.clearTimeout(emailTimerRef.current);
      }
    };
  }, [managedOpen, orgId, watchedManagedEmail]);

  const managedEmailBlocked =
    emailCheckState.checked &&
    (emailCheckState.exists || !emailCheckState.domainVerified);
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
        width={680}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={onCloseInvite}
        onOk={inviteTab === "single" ? () => inviteForm.submit() : undefined}
        footer={inviteTab === "single" ? undefined : null}
      >
        <Tabs
          activeKey={inviteTab}
          onChange={(k) => setInviteTab(k as "single" | "batch")}
          items={[
            {
              key: "single",
              label: t("orgWorkspace.singleInviteTab"),
              children: (
                <Form
                  form={inviteForm}
                  layout="vertical"
                  onFinish={onSubmitInvite}
                >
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
                      treeDefaultExpandAll={departments.length <= 50}
                      treeData={deptTreeData}
                    />
                  </Form.Item>
                </Form>
              ),
            },
            {
              key: "batch",
              label: t("orgWorkspace.batchInviteTab"),
              children: (
                <BatchInviteTab
                  orgId={orgId}
                  roleOptions={roleOptions}
                  deptTreeData={deptTreeData}
                  onCancel={onCloseInvite}
                  onDone={async () => {
                    if (onBatchInviteDone) {
                      await onBatchInviteDone();
                    }
                  }}
                />
              ),
            },
          ]}
        />
      </Modal>

      <Drawer
        open={managedOpen}
        title={t("orgWorkspace.createManagedMember")}
        placement="right"
        width={720}
        styles={{ wrapper: { maxWidth: "100vw" } }}
        destroyOnHidden
        onClose={onCloseManaged}
        footer={
          managedTab === "single" ? (
            <div style={{ display: "flex", justifyContent: "flex-end" }}>
              <Space>
                <Button disabled={submitting} onClick={onCloseManaged}>
                  {t("common.cancel")}
                </Button>
                <Button
                  type="primary"
                  loading={submitting}
                  disabled={managedEmailBlocked || emailCheckState.checking}
                  onClick={() => managedForm.submit()}
                >
                  {t("common.save")}
                </Button>
              </Space>
            </div>
          ) : (
            <div style={{ display: "flex", justifyContent: "flex-end" }}>
              <Button onClick={onCloseManaged}>{t("common.cancel")}</Button>
            </div>
          )
        }
      >
        <Tabs
          activeKey={managedTab}
          onChange={(k) => setManagedTab(k as "single" | "batch")}
          items={[
            {
              key: "single",
              label: t("orgWorkspace.singleManagedTab"),
              children: (
                <Form
                  form={managedForm}
                  layout="vertical"
                  onFinish={onSubmitManaged}
                >
          <Form.Item
            name="email"
            label={t("profile.email")}
            rules={[{ required: true, type: "email" }]}
            validateStatus={
              emailCheckState.checking
                ? "validating"
                : managedEmailBlocked
                  ? "error"
                  : emailCheckState.checked && !emailCheckState.exists
                    ? "success"
                    : undefined
            }
            hasFeedback
          >
            <Input />
          </Form.Item>
          {emailCheckState.checked && emailCheckState.isMember ? (
            <Alert
              type="error"
              showIcon
              style={{ marginBottom: 16 }}
              title={t("orgWorkspace.managedEmailAlreadyMember")}
            />
          ) : emailCheckState.checked && emailCheckState.exists ? (
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 16 }}
              title={t("orgWorkspace.managedEmailRegisteredTitle")}
              description={t("orgWorkspace.managedEmailRegisteredDesc")}
              action={
                onSwitchToInvite ? (
                  <Button
                    size="small"
                    type="primary"
                    onClick={() => onSwitchToInvite(emailCheckState.email)}
                  >
                    {t("orgWorkspace.switchToInviteBtn")}
                  </Button>
                ) : null
              }
            />
          ) : emailCheckState.checked && !emailCheckState.domainVerified ? (
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 16 }}
              title={t("orgWorkspace.managedEmailDomainUnverifiedTitle")}
              description={t("orgWorkspace.managedEmailDomainUnverifiedDesc")}
              action={
                onSwitchToInvite ? (
                  <Button
                    size="small"
                    type="primary"
                    onClick={() => onSwitchToInvite(emailCheckState.email)}
                  >
                    {t("orgWorkspace.switchToInviteBtn")}
                  </Button>
                ) : null
              }
            />
          ) : emailCheckState.checked && !emailCheckState.exists ? (
            <Typography.Text
              type="success"
              style={{ display: "block", marginTop: -12, marginBottom: 16, fontSize: 12 }}
            >
              {t("orgWorkspace.managedEmailAvailable")}
            </Typography.Text>
          ) : null}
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
          <Form.Item name="force_password_change" valuePropName="checked" initialValue={true}>
            <Checkbox>{t("orgWorkspace.forcePasswordChangeOnFirstLogin")}</Checkbox>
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
              treeDefaultExpandAll={departments.length <= 50}
              treeData={deptTreeData}
            />
          </Form.Item>
        </Form>
              ),
            },
            {
              key: "batch",
              label: t("orgWorkspace.batchManagedTab"),
              children: (
                <BatchManagedImportTab
                  orgId={orgId}
                  roleOptions={roleOptions}
                  deptTreeData={deptTreeData}
                  onDone={async () => {
                    if (onBatchManagedDone) {
                      await onBatchManagedDone();
                    }
                  }}
                />
              ),
            },
          ]}
        />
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
              treeDefaultExpandAll={departments.length <= 50}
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
          <Form.Item name="force_password_change" valuePropName="checked" initialValue={true} style={{ marginBottom: 0 }}>
            <Checkbox>{t("orgWorkspace.forcePasswordChangeOnNextLogin")}</Checkbox>
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
