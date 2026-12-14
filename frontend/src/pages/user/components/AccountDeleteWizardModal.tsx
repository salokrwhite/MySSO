import {
  ApartmentOutlined,
  CheckCircleFilled,
  CloseCircleFilled,
  InfoCircleFilled,
  LogoutOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Checkbox,
  Form,
  Input,
  List,
  Modal,
  Popconfirm,
  Space,
  Spin,
  Steps,
  Tag,
  Typography,
  message,
} from "antd";
import type { FormInstance } from "antd/es/form";
import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../../../api/client";
import {
  fetchAndSyncIdentityContext,
  switchActiveIdentity,
} from "../../../identitySession";
import { IDENTITY_CONTEXT_UPDATED_EVENT } from "../../../components/NotificationBell";

type DeleteAccountValues = {
  current_password: string;
  email_code: string;
  phone_code?: string;
};

type UserDeletionOrgRef = {
  org_id: string;
  name: string;
  slug: string;
  is_owner: boolean;
};

type UserDeletionCheckResult = {
  can_delete: boolean;
  owned_organizations: UserDeletionOrgRef[];
  joined_organizations: UserDeletionOrgRef[];
  authorized_app_count: number;
  require_phone_code?: boolean;
};

type AccountDeleteWizardModalProps = {
  t: (key: string, options?: Record<string, unknown>) => string;
  open: boolean;
  userPhone?: string;
  deletingAccount: boolean;
  sendingDeleteEmailCode: boolean;
  sendingDeletePhoneCode: boolean;
  deleteEmailRemainingSeconds: number;
  deletePhoneRemainingSeconds: number;
  deleteAccountForm: FormInstance<DeleteAccountValues>;
  onDeleteAccount: (values: DeleteAccountValues) => void;
  onSendDeleteEmailCode: () => void;
  onSendDeletePhoneCode: () => void;
  onClose: () => void;
};

export function AccountDeleteWizardModal({
  t,
  open,
  userPhone,
  deletingAccount,
  sendingDeleteEmailCode,
  sendingDeletePhoneCode,
  deleteEmailRemainingSeconds,
  deletePhoneRemainingSeconds,
  deleteAccountForm,
  onDeleteAccount,
  onSendDeleteEmailCode,
  onSendDeletePhoneCode,
  onClose,
}: AccountDeleteWizardModalProps) {
  const navigate = useNavigate();
  const [messageApi, contextHolder] = message.useMessage();
  const [step, setStep] = useState(0);
  const [acknowledged, setAcknowledged] = useState(false);
  const [checking, setChecking] = useState(false);
  const [checkResult, setCheckResult] = useState<UserDeletionCheckResult | null>(
    null,
  );
  const [checkError, setCheckError] = useState<string | null>(null);
  const [leavingOrgId, setLeavingOrgId] = useState<string | null>(null);

  const runCheck = useCallback(async () => {
    setChecking(true);
    setCheckError(null);
    try {
      const res = await api<UserDeletionCheckResult>("/me/deletion-check");
      setCheckResult(res);
    } catch (err) {
      setCheckError(
        err instanceof Error
          ? err.message
          : t("privacy.deleteWizardCheckFailed", {
              defaultValue: "前置条件检测失败，请重试",
            }),
      );
    } finally {
      setChecking(false);
    }
  }, [t]);

  useEffect(() => {
    if (!open) {
      setStep(0);
      setAcknowledged(false);
      setCheckResult(null);
      setCheckError(null);
      setLeavingOrgId(null);
    }
  }, [open]);

  async function handleGoDeleteOrg(orgId: string) {
    try {
      await switchActiveIdentity(orgId);
      onClose();
      navigate(`/org/${orgId}/settings?tab=danger`);
    } catch (err) {
      messageApi.error(
        err instanceof Error
          ? err.message
          : t("common.loadingFailed", { defaultValue: "操作失败" }),
      );
    }
  }

  async function handleLeaveOrg(orgId: string) {
    setLeavingOrgId(orgId);
    try {
      await api(`/me/organizations/${encodeURIComponent(orgId)}/leave`, {
        method: "POST",
      });
      messageApi.success(
        t("orgSection.leaveSuccess", { defaultValue: "已退出该组织" }),
      );
      await fetchAndSyncIdentityContext();
      window.dispatchEvent(new CustomEvent(IDENTITY_CONTEXT_UPDATED_EVENT));
      await runCheck();
    } catch (err) {
      messageApi.error(
        err instanceof Error
          ? err.message
          : t("orgSection.leaveFailed", { defaultValue: "退出组织失败" }),
      );
    } finally {
      setLeavingOrgId(null);
    }
  }

  function renderFooter() {
    if (step === 0) {
      return (
        <Space>
          <Button onClick={onClose}>{t("common.cancel")}</Button>
          <Button
            type="primary"
            danger
            disabled={!acknowledged}
            onClick={() => {
              setStep(1);
              void runCheck();
            }}
          >
            {t("privacy.deleteWizardNextCheck", {
              defaultValue: "下一步：前置检查",
            })}
          </Button>
        </Space>
      );
    }
    if (step === 1) {
      return (
        <Space>
          <Button onClick={() => setStep(0)}>
            {t("privacy.deleteWizardPrev", { defaultValue: "上一步" })}
          </Button>
          <Button
            icon={<ReloadOutlined />}
            loading={checking}
            onClick={() => void runCheck()}
          >
            {t("privacy.deleteWizardRecheck", { defaultValue: "重新检测" })}
          </Button>
          <Button
            type="primary"
            danger
            disabled={checking || !checkResult?.can_delete}
            onClick={() => setStep(2)}
          >
            {t("privacy.deleteWizardNextVerify", {
              defaultValue: "下一步：安全验证",
            })}
          </Button>
        </Space>
      );
    }
    return (
      <Space>
        <Button onClick={() => setStep(1)} disabled={deletingAccount}>
          {t("privacy.deleteWizardPrev", { defaultValue: "上一步" })}
        </Button>
        <Button
          type="primary"
          danger
          loading={deletingAccount}
          onClick={() => {
            void deleteAccountForm.submit();
          }}
        >
          {t("privacy.confirmDeleteNow")}
        </Button>
      </Space>
    );
  }

  return (
    <>
      {contextHolder}
      <Modal
        open={open}
        width={620}
        title={t("privacy.deleteWizardTitle", { defaultValue: "注销账号向导" })}
        onCancel={onClose}
        footer={renderFooter()}
        destroyOnHidden
      >
        <Space direction="vertical" size={20} style={{ width: "100%" }}>
          <Steps
            size="small"
            current={step}
            items={[
              {
                title: t("privacy.deleteWizardStep1Title", {
                  defaultValue: "风险确认",
                }),
              },
              {
                title: t("privacy.deleteWizardStep2Title", {
                  defaultValue: "前置条件检测",
                }),
              },
              {
                title: t("privacy.deleteWizardStep3Title", {
                  defaultValue: "安全验证",
                }),
              },
            ]}
          />

          {step === 0 ? (
            <Space direction="vertical" size={14} style={{ width: "100%" }}>
              <Alert
                type="error"
                showIcon
                message={t("privacy.deleteWizardRiskTitle", {
                  defaultValue: "注销账号为永久不可逆操作，请仔细阅读以下影响",
                })}
                description={
                  <ul style={{ margin: "6px 0 0", paddingLeft: 18 }}>
                    <li>
                      {t("privacy.deleteWizardRiskItem1", {
                        defaultValue:
                          "您的账号资料、登录会话、MFA、通行密钥与站内通知将被永久删除且无法恢复。",
                      })}
                    </li>
                    <li>
                      {t("privacy.deleteWizardRiskItem2", {
                        defaultValue:
                          "您已授权的所有第三方应用将在注销后自动解绑，并清理对应授权记录与刷新令牌。",
                      })}
                    </li>
                    <li>
                      {t("privacy.deleteWizardRiskItem3", {
                        defaultValue:
                          "若您仍拥有组织或加入了其他组织，需先完成组织注销或退出后方可继续。",
                      })}
                    </li>
                  </ul>
                }
              />
              <Checkbox
                checked={acknowledged}
                onChange={(e) => setAcknowledged(e.target.checked)}
              >
                {t("privacy.deleteWizardAcknowledge", {
                  defaultValue:
                    "我已知晓上述风险，并同意在注销账号时自动解绑全部第三方应用授权",
                })}
              </Checkbox>
            </Space>
          ) : null}

          {step === 1 ? (
            <Spin spinning={checking}>
              <Space direction="vertical" size={14} style={{ width: "100%" }}>
                {checkError ? (
                  <Alert type="error" showIcon message={checkError} />
                ) : null}

                {checkResult ? (
                  <>
                    <div
                      style={{
                        border: "1px solid #f0f0f0",
                        borderRadius: 10,
                        padding: 14,
                      }}
                    >
                      <Space align="start">
                        {checkResult.owned_organizations.length === 0 ? (
                          <CheckCircleFilled
                            style={{ color: "#52c41a", fontSize: 18, marginTop: 2 }}
                          />
                        ) : (
                          <CloseCircleFilled
                            style={{ color: "#ff4d4f", fontSize: 18, marginTop: 2 }}
                          />
                        )}
                        <div style={{ flex: 1 }}>
                          <Typography.Text strong>
                            {t("privacy.deleteWizardOwnedOrgsTitle", {
                              defaultValue: "拥有的组织检测",
                            })}
                          </Typography.Text>
                          <Typography.Paragraph
                            type={
                              checkResult.owned_organizations.length === 0
                                ? "secondary"
                                : "danger"
                            }
                            style={{ margin: "4px 0 0", fontSize: 13 }}
                          >
                            {checkResult.owned_organizations.length === 0
                              ? t("privacy.deleteWizardOwnedOrgsPass", {
                                  defaultValue: "您当前未拥有任何组织，检测通过。",
                                })
                              : t("privacy.deleteWizardOwnedOrgsBlock", {
                                  defaultValue:
                                    "您仍是以下 {{count}} 个组织的所有者，请先前往对应组织设置注销组织后再继续：",
                                  count: checkResult.owned_organizations.length,
                                })}
                          </Typography.Paragraph>
                        </div>
                      </Space>
                      {checkResult.owned_organizations.length > 0 ? (
                        <List
                          size="small"
                          style={{ marginTop: 10 }}
                          dataSource={checkResult.owned_organizations}
                          renderItem={(item) => (
                            <List.Item
                              actions={[
                                <Button
                                  key="goto"
                                  size="small"
                                  type="link"
                                  danger
                                  onClick={() => void handleGoDeleteOrg(item.org_id)}
                                >
                                  {t("privacy.deleteWizardGoDeleteOrg", {
                                    defaultValue: "前往注销组织",
                                  })}
                                </Button>,
                              ]}
                            >
                              <Space>
                                <ApartmentOutlined />
                                <Typography.Text strong>{item.name}</Typography.Text>
                                <Tag>@{item.slug}</Tag>
                              </Space>
                            </List.Item>
                          )}
                        />
                      ) : null}
                    </div>

                    <div
                      style={{
                        border: "1px solid #f0f0f0",
                        borderRadius: 10,
                        padding: 14,
                      }}
                    >
                      <Space align="start">
                        {checkResult.joined_organizations.length === 0 ? (
                          <CheckCircleFilled
                            style={{ color: "#52c41a", fontSize: 18, marginTop: 2 }}
                          />
                        ) : (
                          <CloseCircleFilled
                            style={{ color: "#ff4d4f", fontSize: 18, marginTop: 2 }}
                          />
                        )}
                        <div style={{ flex: 1 }}>
                          <Typography.Text strong>
                            {t("privacy.deleteWizardJoinedOrgsTitle", {
                              defaultValue: "加入的组织检测",
                            })}
                          </Typography.Text>
                          <Typography.Paragraph
                            type={
                              checkResult.joined_organizations.length === 0
                                ? "secondary"
                                : "danger"
                            }
                            style={{ margin: "4px 0 0", fontSize: 13 }}
                          >
                            {checkResult.joined_organizations.length === 0
                              ? t("privacy.deleteWizardJoinedOrgsPass", {
                                  defaultValue: "您当前未加入其他组织，检测通过。",
                                })
                              : t("privacy.deleteWizardJoinedOrgsBlock", {
                                  defaultValue:
                                    "您仍加入了以下 {{count}} 个组织，请先退出全部组织后再继续：",
                                  count: checkResult.joined_organizations.length,
                                })}
                          </Typography.Paragraph>
                        </div>
                      </Space>
                      {checkResult.joined_organizations.length > 0 ? (
                        <List
                          size="small"
                          style={{ marginTop: 10 }}
                          dataSource={checkResult.joined_organizations}
                          renderItem={(item) => (
                            <List.Item
                              actions={[
                                <Popconfirm
                                  key="leave"
                                  title={t("orgSection.leaveConfirmTitle", {
                                    defaultValue: "确认退出该组织？",
                                  })}
                                  okText={t("orgSection.leaveConfirmOk", {
                                    defaultValue: "确认退出",
                                  })}
                                  cancelText={t("common.cancel")}
                                  okButtonProps={{
                                    danger: true,
                                    loading: leavingOrgId === item.org_id,
                                  }}
                                  onConfirm={() => void handleLeaveOrg(item.org_id)}
                                >
                                  <Button
                                    size="small"
                                    type="link"
                                    danger
                                    icon={<LogoutOutlined />}
                                    loading={leavingOrgId === item.org_id}
                                  >
                                    {t("orgSection.leaveAction", {
                                      defaultValue: "退出组织",
                                    })}
                                  </Button>
                                </Popconfirm>,
                              ]}
                            >
                              <Space>
                                <ApartmentOutlined />
                                <Typography.Text strong>{item.name}</Typography.Text>
                                <Tag>@{item.slug}</Tag>
                              </Space>
                            </List.Item>
                          )}
                        />
                      ) : null}
                    </div>

                    <div
                      style={{
                        border: "1px solid #f0f0f0",
                        borderRadius: 10,
                        padding: 14,
                      }}
                    >
                      <Space align="start">
                        <InfoCircleFilled
                          style={{ color: "#1677ff", fontSize: 18, marginTop: 2 }}
                        />
                        <div style={{ flex: 1 }}>
                          <Typography.Text strong>
                            {t("privacy.deleteWizardAppsTitle", {
                              defaultValue: "第三方应用授权清理",
                            })}
                          </Typography.Text>
                          <Typography.Paragraph
                            type="secondary"
                            style={{ margin: "4px 0 0", fontSize: 13 }}
                          >
                            {checkResult.authorized_app_count > 0
                              ? t("privacy.deleteWizardAppsWillRevoke", {
                                  defaultValue:
                                    "检测到 {{count}} 个已授权第三方应用，注销账号时将自动解绑并删除全部关联授权与令牌数据。",
                                  count: checkResult.authorized_app_count,
                                })
                              : t("privacy.deleteWizardAppsNone", {
                                  defaultValue: "当前无已授权第三方应用。",
                                })}
                          </Typography.Paragraph>
                        </div>
                      </Space>
                    </div>
                  </>
                ) : null}
              </Space>
            </Spin>
          ) : null}

          {step === 2 ? (
            <div>
              <Typography.Paragraph type="secondary">
                {checkResult?.require_phone_code && userPhone
                  ? t("privacy.passwordVerifyDesc")
                  : t("privacy.passwordVerifyEmailOnlyDesc", {
                      defaultValue:
                        "请输入当前登录密码，并完成邮箱验证码校验以确认注销账号。",
                    })}
              </Typography.Paragraph>
              <Form
                form={deleteAccountForm}
                layout="vertical"
                onFinish={(values) => {
                  onDeleteAccount(values);
                }}
              >
                <Form.Item
                  name="current_password"
                  label={t("security.currentPassword")}
                  rules={[
                    {
                      required: true,
                      message: t("security.currentPasswordPlaceholder"),
                    },
                  ]}
                >
                  <Input.Password
                    autoComplete="current-password"
                    placeholder={t("security.currentPasswordPlaceholder")}
                  />
                </Form.Item>
                <Form.Item label={t("privacy.emailVerifyCode")} required>
                  <Space.Compact style={{ width: "100%" }}>
                    <Form.Item
                      noStyle
                      name="email_code"
                      rules={[
                        {
                          required: true,
                          message: t("privacy.emailVerifyCodePlaceholder"),
                        },
                      ]}
                    >
                      <Input
                        placeholder={t("privacy.emailVerifyCodePlaceholder")}
                      />
                    </Form.Item>
                    <Button
                      onClick={onSendDeleteEmailCode}
                      loading={sendingDeleteEmailCode}
                      disabled={deleteEmailRemainingSeconds > 0 || deletingAccount}
                    >
                      {deleteEmailRemainingSeconds > 0
                        ? `${deleteEmailRemainingSeconds}s`
                        : t("privacy.sendDeleteEmailCode")}
                    </Button>
                  </Space.Compact>
                </Form.Item>
                {checkResult?.require_phone_code && userPhone ? (
                  <Form.Item label={t("privacy.phoneVerifyCode")} required>
                    <Space.Compact style={{ width: "100%" }}>
                      <Form.Item
                        noStyle
                        name="phone_code"
                        rules={[
                          {
                            required: true,
                            message: t("privacy.phoneVerifyCodePlaceholder"),
                          },
                        ]}
                      >
                        <Input
                          placeholder={t("privacy.phoneVerifyCodePlaceholder")}
                        />
                      </Form.Item>
                      <Button
                        onClick={onSendDeletePhoneCode}
                        loading={sendingDeletePhoneCode}
                        disabled={
                          deletePhoneRemainingSeconds > 0 || deletingAccount
                        }
                      >
                        {deletePhoneRemainingSeconds > 0
                          ? `${deletePhoneRemainingSeconds}s`
                          : t("privacy.sendDeletePhoneCode")}
                      </Button>
                    </Space.Compact>
                  </Form.Item>
                ) : null}
              </Form>
            </div>
          ) : null}
        </Space>
      </Modal>
    </>
  );
}
