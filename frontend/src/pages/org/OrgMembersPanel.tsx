import {
  KeyOutlined,
  MailOutlined,
  UserAddOutlined,
} from "@ant-design/icons";
import {
  Button,
  Card,
  Form,
  Input,
  Popconfirm,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { OrgMemberModals } from "./OrgMemberModals";
import { orgApi } from "./services/orgApi";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import type {
  OrgDepartmentItem,
  OrgInvitationRecord,
  OrgMemberItem,
  RBACRoleItem,
} from "./types";

type OrgMembersPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgMembersPanel({ orgId, canWrite }: OrgMembersPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [members, setMembers] = useState<OrgMemberItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState("");
  const [invitations, setInvitations] = useState<OrgInvitationRecord[]>([]);
  const [roles, setRoles] = useState<RBACRoleItem[]>([]);
  const [departments, setDepartments] = useState<OrgDepartmentItem[]>([]);
  const [loading, setLoading] = useState(false);

  const [inviteOpen, setInviteOpen] = useState(false);
  const [managedOpen, setManagedOpen] = useState(false);
  const [editingMember, setEditingMember] = useState<OrgMemberItem | null>(null);
  const [resetPwdMember, setResetPwdMember] = useState<OrgMemberItem | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [inviteForm] = Form.useForm();
  const [managedForm] = Form.useForm();
  const [editForm] = Form.useForm();
  const [pwdForm] = Form.useForm();

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const [mRes, iRes, rRes, dRes] = await Promise.all([
        orgApi.listMembers(orgId, page, 20, keyword),
        orgApi.listInvitations(orgId).catch(() => ({ items: [] })),
        orgApi.listRoles(orgId).catch(() => ({ items: [] })),
        orgApi.listDepartments(orgId).catch(() => ({ items: [] })),
      ]);
      setMembers(mRes.items || []);
      setTotal(mRes.total || 0);
      setInvitations(iRes.items || []);
      setRoles(rRes.items || []);
      setDepartments(dRes.items || []);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [keyword, messageApi, orgId, page, t]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const deptMap = Object.fromEntries(departments.map((d) => [d.id, d.name]));

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: 12,
          marginBottom: 16,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.membersTitle")}
        </Typography.Title>
        <Space wrap>
          <Input.Search
            allowClear
            placeholder={t("orgWorkspace.searchMembersPlaceholder")}
            style={{ width: 220 }}
            onSearch={(val) => {
              setPage(1);
              setKeyword(val);
            }}
          />
          {canWrite ? (
            <>
              <Button icon={<MailOutlined />} onClick={() => setInviteOpen(true)}>
                {t("orgWorkspace.inviteMember")}
              </Button>
              <Button
                type="primary"
                icon={<UserAddOutlined />}
                onClick={() => setManagedOpen(true)}
              >
                {t("orgWorkspace.createManagedMember")}
              </Button>
            </>
          ) : null}
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: "members",
            label: `${t("orgWorkspace.membersTab")} (${total})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={members}
                scroll={{ x: 900 }}
                pagination={{
                  current: page,
                  pageSize: 20,
                  total,
                  onChange: (next) => setPage(next),
                }}
                columns={[
                  {
                    title: t("orgWorkspace.memberColumn"),
                    render: (_, r) => (
                      <div>
                        <Typography.Text strong>
                          {r.display_name || r.email}
                        </Typography.Text>
                        <div>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            {r.email}
                          </Typography.Text>
                        </div>
                      </div>
                    ),
                  },
                  {
                    title: t("orgWorkspace.accountTypeColumn"),
                    width: 130,
                    render: (_, r) => (
                      <Tag color={r.account_type === "managed" ? "purple" : "blue"}>
                        {r.account_type === "managed"
                          ? t("orgWorkspace.managedAccount")
                          : t("orgWorkspace.personalAccount")}
                      </Tag>
                    ),
                  },
                  {
                    title: t("orgWorkspace.departmentsColumn"),
                    render: (_, r) =>
                      (r.department_ids || []).length > 0 ? (
                        <Space wrap size={4}>
                          {(r.department_ids || []).map((id) => (
                            <Tag key={id}>{deptMap[id] || id}</Tag>
                          ))}
                        </Space>
                      ) : (
                        "-"
                      ),
                  },
                  {
                    title: t("orgWorkspace.rolesColumn"),
                    render: (_, r) =>
                      (r.role_names || []).length > 0 ? (
                        <Space wrap size={4}>
                          {(r.role_names || []).map((name) => (
                            <Tag key={name} color="geekblue">
                              {formatBuiltinRoleLabel(t, name)}
                            </Tag>
                          ))}
                        </Space>
                      ) : (
                        "-"
                      ),
                  },
                  {
                    title: t("orgWorkspace.statusColumn"),
                    width: 100,
                    render: (_, r) => (
                      <Tag color={r.status === "active" ? "green" : "red"}>
                        {r.status === "active"
                          ? t("orgWorkspace.statusActive")
                          : t("orgWorkspace.statusSuspended")}
                      </Tag>
                    ),
                  },
                  ...(canWrite
                    ? [
                        {
                          title: t("orgWorkspace.actionsColumn"),
                          fixed: "right" as const,
                          width: 240,
                          render: (_: unknown, r: OrgMemberItem) => (
                            <Space size={6} wrap>
                              <Button
                                size="small"
                                onClick={() => {
                                  setEditingMember(r);
                                  editForm.setFieldsValue({
                                    status: r.status,
                                    employee_no: r.employee_no,
                                    title: r.title,
                                    department_ids: r.department_ids || [],
                                    role_ids: r.role_ids || [],
                                  });
                                }}
                              >
                                {t("common.edit")}
                              </Button>
                              {r.account_type === "managed" ? (
                                <Button
                                  size="small"
                                  icon={<KeyOutlined />}
                                  onClick={() => setResetPwdMember(r)}
                                >
                                  {t("orgWorkspace.resetPassword")}
                                </Button>
                              ) : null}
                              <Popconfirm
                                title={t("orgWorkspace.removeMemberConfirm")}
                                onConfirm={() =>
                                  void orgApi
                                    .removeMember(orgId, r.user_id)
                                    .then(() => {
                                      messageApi.success(
                                        t("orgWorkspace.memberRemoved"),
                                      );
                                      return loadData();
                                    })
                                    .catch((e) =>
                                      messageApi.error(
                                        formatOrgApiError(t, e, t("common.loadingFailed")),
                                      ),
                                    )
                                }
                              >
                                <Button size="small" danger>
                                  {t("orgWorkspace.remove")}
                                </Button>
                              </Popconfirm>
                            </Space>
                          ),
                        },
                      ]
                    : []),
                ]}
              />
            ),
          },
          {
            key: "invitations",
            label: `${t("orgWorkspace.invitationsTab")} (${invitations.length})`,
            children: (
              <Table
                rowKey="id"
                dataSource={invitations}
                pagination={false}
                columns={[
                  { title: t("profile.email"), dataIndex: "email" },
                  {
                    title: t("orgWorkspace.statusColumn"),
                    dataIndex: "status",
                    render: (v: string) => <Tag>{v}</Tag>,
                  },
                  {
                    title: t("orgWorkspace.expiresAt"),
                    dataIndex: "expires_at",
                    render: (v: string) => new Date(v).toLocaleString(),
                  },
                  ...(canWrite
                    ? [
                        {
                          title: t("orgWorkspace.actionsColumn"),
                          render: (_: unknown, r: OrgInvitationRecord) =>
                            r.status === "pending" ? (
                              <Button
                                size="small"
                                danger
                                onClick={() =>
                                  void orgApi
                                    .revokeInvitation(orgId, r.id)
                                    .then(() => loadData())
                                }
                              >
                                {t("orgWorkspace.revoke")}
                              </Button>
                            ) : null,
                        },
                      ]
                    : []),
                ]}
              />
            ),
          },
        ]}
      />

      <OrgMemberModals
        roles={roles}
        departments={departments}
        submitting={submitting}
        inviteOpen={inviteOpen}
        managedOpen={managedOpen}
        editingMember={editingMember}
        resetPwdMember={resetPwdMember}
        inviteForm={inviteForm}
        managedForm={managedForm}
        editForm={editForm}
        pwdForm={pwdForm}
        onCloseInvite={() => setInviteOpen(false)}
        onCloseManaged={() => setManagedOpen(false)}
        onCloseEdit={() => setEditingMember(null)}
        onCloseResetPwd={() => setResetPwdMember(null)}
        onSubmitInvite={async (values) => {
          setSubmitting(true);
          try {
            await orgApi.inviteMember(orgId, values);
            messageApi.success(t("orgWorkspace.inviteSent"));
            setInviteOpen(false);
            inviteForm.resetFields();
            await loadData();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitManaged={async (values) => {
          setSubmitting(true);
          try {
            await orgApi.createManagedMember(orgId, values);
            messageApi.success(t("orgWorkspace.managedCreated"));
            setManagedOpen(false);
            managedForm.resetFields();
            await loadData();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitEdit={async (values) => {
          if (!editingMember) return;
          setSubmitting(true);
          try {
            await orgApi.updateMember(orgId, editingMember.user_id, values);
            messageApi.success(t("orgWorkspace.saved"));
            setEditingMember(null);
            await loadData();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
        onSubmitResetPwd={async (values) => {
          if (!resetPwdMember) return;
          setSubmitting(true);
          try {
            await orgApi.resetManagedPassword(
              orgId,
              resetPwdMember.user_id,
              values.password,
            );
            messageApi.success(t("orgWorkspace.passwordResetSuccess"));
            setResetPwdMember(null);
            pwdForm.resetFields();
          } catch (err) {
            messageApi.error(
              formatOrgApiError(t, err, t("common.loadingFailed")),
            );
          } finally {
            setSubmitting(false);
          }
        }}
      />
    </Card>
  );
}
