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
          {t("auth.orgLoginTitle")}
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
          {t("auth.backToPlatformLogin")}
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
            label: t("auth.orgLoginBySlug"),
          },
          {
            value: "email_domain",
            label: t("auth.orgLoginByEmail"),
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
            {t("auth.magicLinkLogin")}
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
              label={t("auth.orgSlugLabel")}
              name="org_slug"
              rules={[
                {
                  required: true,
                  message: t("auth.orgSlugRequired"),
                },
              ]}
            >
              <Input
                autoComplete="organization"
                placeholder={t("auth.orgSlugPlaceholder")}
              />
            </Form.Item>
          ) : null}

          <Form.Item
            label={
              mode === "email_domain"
                ? t("auth.enterpriseEmail")
                : t("auth.email")
            }
            name="email"
            rules={[{ required: true, message: t("auth.emailRequired") }]}
          >
            <Input
              autoComplete="username"
              placeholder={
                mode === "email_domain"
                  ? t("auth.enterpriseEmailPlaceholder")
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
                <Input.Password autoComplete="current-password" />
              </Form.Item>

              <Button type="primary" htmlType="submit" block loading={loading}>
                {t("auth.login")}
              </Button>
            </>
          ) : (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Text type="secondary">
                {t("auth.magicLinkLoginHint")}
              </Typography.Text>
              <Button
                type="primary"
                htmlType="submit"
                block
                loading={magicSending}
                disabled={magicRemainingSeconds > 0}
              >
                {magicRemainingSeconds > 0
                  ? `${t("auth.sendMagicLink")} (${magicRemainingSeconds}s)`
                  : t("auth.sendMagicLink")}
              </Button>
            </Space>
          )}
        </Form>
      )}
    </Space>
  );
}
