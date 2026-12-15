import { ArrowLeftOutlined } from "@ant-design/icons";
import { Button, Form, Input, Radio, Segmented, Space, Typography } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  MagicLinkWaitingPanel,
  type MagicLinkPendingSession,
} from "./MagicLinkWaitingPanel";

export type OrgLoginMode = "slug" | "email_domain";
export type OrgAuthMethod = "password" | "magic";

export type OrgLoginFormValues = {
  mode: OrgLoginMode;
  org_slug?: string;
  email: string;
  password: string;
};

export type OrgMagicLinkFormValues = {
  mode: OrgLoginMode;
  org_slug?: string;
  email: string;
};

type OrgLoginFormProps = {
  mode: OrgLoginMode;
  onModeChange: (mode: OrgLoginMode) => void;
  loading: boolean;
  magicLinkEnabled?: boolean;
  magicSending?: boolean;
  magicRemainingSeconds?: number;
  magicPendingSession?: MagicLinkPendingSession | null;
  magicTTLMinutes?: number;
  onSubmit: (values: OrgLoginFormValues) => Promise<void>;
  onSendMagicLink?: (values: OrgMagicLinkFormValues) => Promise<void>;
  onResetMagicLink?: () => void;
  onBack: () => void;
};

export function OrgLoginForm({
  mode,
  onModeChange,
  loading,
  magicLinkEnabled = false,
  magicSending = false,
  magicRemainingSeconds = 0,
  magicPendingSession = null,
  magicTTLMinutes = 10,
  onSubmit,
  onSendMagicLink,
  onResetMagicLink,
  onBack,
}: OrgLoginFormProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<OrgLoginFormValues>();
  const [authMethod, setAuthMethod] = useState<OrgAuthMethod>("password");
  const activeAuthMethod: OrgAuthMethod =
    magicLinkEnabled && authMethod === "magic" ? "magic" : "password";

  const showWaitingPanel =
    activeAuthMethod === "magic" && Boolean(magicPendingSession);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 8,
        }}
      >
        <Typography.Text strong style={{ fontSize: 15 }}>
          {t("auth.orgLoginTitle", { defaultValue: "组织登录" })}
        </Typography.Text>
        <Button
          type="link"
          size="small"
          icon={<ArrowLeftOutlined />}
          style={{ paddingInline: 0 }}
          onClick={() => {
            onResetMagicLink?.();
            onBack();
          }}
        >
          {t("auth.backToPlatformLogin", { defaultValue: "返回平台登录" })}
        </Button>
      </div>

      <Segmented
        block
        value={mode}
        onChange={(val) => {
          onResetMagicLink?.();
          onModeChange(val as OrgLoginMode);
        }}
        options={[
          {
            value: "slug",
            label: t("auth.orgLoginBySlug", { defaultValue: "组织代码登录" }),
          },
          {
            value: "email_domain",
            label: t("auth.orgLoginByEmail", { defaultValue: "企业邮箱登录" }),
          },
        ]}
      />

      {magicLinkEnabled && onSendMagicLink ? (
        <Radio.Group
          optionType="button"
          buttonStyle="solid"
          size="small"
          value={activeAuthMethod}
          onChange={(e) => {
            onResetMagicLink?.();
            setAuthMethod(e.target.value as OrgAuthMethod);
          }}
          style={{ display: "flex", width: "100%" }}
        >
          <Radio.Button value="password" style={{ flex: 1, textAlign: "center" }}>
            {t("auth.passwordLogin")}
          </Radio.Button>
          <Radio.Button value="magic" style={{ flex: 1, textAlign: "center" }}>
            {t("auth.magicLinkLogin", { defaultValue: "魔法链接" })}
          </Radio.Button>
        </Radio.Group>
      ) : null}

      {showWaitingPanel && magicPendingSession ? (
        <MagicLinkWaitingPanel
          session={magicPendingSession}
          ttlMinutes={magicTTLMinutes}
          sending={magicSending}
          remainingSeconds={magicRemainingSeconds}
          onResend={() => {
            if (!onSendMagicLink) {
              return;
            }
            void onSendMagicLink({
              mode: magicPendingSession.orgMode || mode,
              org_slug: magicPendingSession.orgSlug,
              email: magicPendingSession.email,
            });
          }}
          onReset={() => onResetMagicLink?.()}
        />
      ) : (
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => {
            if (activeAuthMethod === "magic" && onSendMagicLink) {
              void onSendMagicLink({
                mode,
                org_slug: mode === "slug" ? values.org_slug?.trim() : undefined,
                email: values.email.trim(),
              });
              return;
            }
            void onSubmit({
              mode,
              org_slug: mode === "slug" ? values.org_slug?.trim() : undefined,
              email: values.email.trim(),
              password: values.password,
            });
          }}
        >
          {mode === "slug" ? (
            <Form.Item
              label={t("auth.orgSlugLabel", { defaultValue: "组织代码（Slug）" })}
              name="org_slug"
              rules={[
                {
                  required: true,
                  message: t("auth.orgSlugRequired", {
                    defaultValue: "请输入组织代码",
                  }),
                },
              ]}
            >
              <Input
                placeholder={t("auth.orgSlugPlaceholder", {
                  defaultValue: "例如 acme-corp",
                })}
              />
            </Form.Item>
          ) : null}

          <Form.Item
            label={
              mode === "email_domain"
                ? t("auth.enterpriseEmail", { defaultValue: "企业邮箱" })
                : t("auth.email")
            }
            name="email"
            rules={[{ required: true, message: t("auth.emailRequired") }]}
          >
            <Input
              placeholder={
                mode === "email_domain"
                  ? t("auth.enterpriseEmailPlaceholder", {
                      defaultValue: "name@company.com",
                    })
                  : undefined
              }
            />
          </Form.Item>

          {activeAuthMethod === "password" ? (
            <>
              <Form.Item
                label={t("auth.password")}
                name="password"
                rules={[{ required: true, message: t("auth.passwordRequired") }]}
              >
                <Input.Password />
              </Form.Item>

              <Button type="primary" htmlType="submit" block loading={loading}>
                {t("auth.login")}
              </Button>
            </>
          ) : (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Text type="secondary">
                {t("auth.magicLinkLoginHint", {
                  defaultValue:
                    "无需输入密码。系统将向您的邮箱发送登录确认链接，您可在任意设备邮箱中点击批准，当前页面将自动完成登录。",
                })}
              </Typography.Text>
              <Button
                type="primary"
                htmlType="submit"
                block
                loading={magicSending}
                disabled={magicRemainingSeconds > 0}
              >
                {magicRemainingSeconds > 0
                  ? `${t("auth.sendMagicLink", { defaultValue: "发送登录确认链接" })} (${magicRemainingSeconds}s)`
                  : t("auth.sendMagicLink", { defaultValue: "发送登录确认链接" })}
              </Button>
            </Space>
          )}
        </Form>
      )}
    </Space>
  );
}
