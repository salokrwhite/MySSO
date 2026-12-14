import { ArrowLeftOutlined } from "@ant-design/icons";
import { Button, Form, Input, Segmented, Space, Typography } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";

export type OrgLoginMode = "slug" | "email_domain";

export type OrgLoginFormValues = {
  mode: OrgLoginMode;
  org_slug?: string;
  email: string;
  password: string;
};

type OrgLoginFormProps = {
  loading: boolean;
  onSubmit: (values: OrgLoginFormValues) => Promise<void>;
  onBack: () => void;
};

export function OrgLoginForm({ loading, onSubmit, onBack }: OrgLoginFormProps) {
  const { t } = useTranslation();
  const [mode, setMode] = useState<OrgLoginMode>("slug");
  const [form] = Form.useForm<OrgLoginFormValues>();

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
          onClick={onBack}
        >
          {t("auth.backToPlatformLogin", { defaultValue: "返回平台登录" })}
        </Button>
      </div>

      <Segmented
        block
        value={mode}
        onChange={(val) => {
          setMode(val as OrgLoginMode);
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

      <Form
        form={form}
        layout="vertical"
        onFinish={(values) =>
          void onSubmit({
            mode,
            org_slug: mode === "slug" ? values.org_slug?.trim() : undefined,
            email: values.email.trim(),
            password: values.password,
          })
        }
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

        <Form.Item
          label={t("auth.password")}
          name="password"
          rules={[{ required: true, message: t("auth.passwordRequired") }]}
        >
          <Input.Password />
        </Form.Item>

        <Button type="primary" htmlType="submit" block loading={loading}>
          {t("auth.orgLoginSubmit", { defaultValue: "登录组织" })}
        </Button>
      </Form>
    </Space>
  );
}
