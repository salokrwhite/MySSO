import {
  Button,
  Card,
  Col,
  DatePicker,
  Form,
  Input,
  Popconfirm,
  Radio,
  Row,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import type { Dayjs } from "dayjs";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";

export type AppUserACLItem = {
  app_id: string;
  user_id: string;
  user_email?: string;
  user_display_name?: string;
  effect: "allow" | "deny";
  reason?: string;
  expires_at?: string;
  updated_by?: string;
  updated_at?: string;
};

type AppUserACLTabProps = {
  endpointBase: string;
  open: boolean;
  canWrite?: boolean;
};

export function AppUserACLTab({
  endpointBase,
  open,
  canWrite = true,
}: AppUserACLTabProps) {
  const { i18n } = useTranslation();
  const isZh = (i18n.language || "").toLowerCase().startsWith("zh");
  const [form] = Form.useForm<{
    identifier: string;
    effect: "allow" | "deny";
    reason?: string;
    expires_at?: Dayjs;
  }>();
  const [items, setItems] = useState<AppUserACLItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    if (!endpointBase) return;
    setLoading(true);
    try {
      const res = await api<{ items?: AppUserACLItem[] }>(endpointBase);
      setItems(res.items || []);
    } catch (err) {
      message.error(err instanceof Error ? err.message : isZh ? "加载失败" : "Load failed");
    } finally {
      setLoading(false);
    }
  }, [endpointBase, isZh]);

  useEffect(() => {
    if (open && endpointBase) {
      void load();
    }
  }, [open, endpointBase, load]);

  async function handleSubmit() {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      await api(endpointBase, {
        method: "PUT",
        body: JSON.stringify({
          identifier: values.identifier.trim(),
          effect: values.effect,
          reason: (values.reason || "").trim(),
          expires_at: values.expires_at ? values.expires_at.toISOString() : "",
        }),
      });
      message.success(isZh ? "已保存用户访问规则" : "User ACL saved");
      form.resetFields();
      form.setFieldsValue({ effect: "deny" });
      await load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : isZh ? "保存失败" : "Save failed");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(userId: string) {
    try {
      await api(`${endpointBase}/${encodeURIComponent(userId)}`, {
        method: "DELETE",
      });
      message.success(isZh ? "已移除规则" : "Rule removed");
      await load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : isZh ? "移除失败" : "Remove failed");
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Typography.Text type="secondary">
        {isZh
          ? "优先级：组织策略底线 > 用户拒绝 (Deny) > 用户允许 (Allow) > 应用范围与用户组。变更后立即使该用户在此应用的既有令牌失效。"
          : "Priority: Org baseline > User Deny > User Allow > App scope & groups. Changes immediately invalidate existing tokens for this user on this app."}
      </Typography.Text>

      {canWrite ? (
        <Card size="small" style={{ background: "#fafafa", borderRadius: 10 }}>
          <Form
            form={form}
            layout="vertical"
            initialValues={{ effect: "deny" }}
            onFinish={() => void handleSubmit()}
          >
            <Row gutter={[12, 8]}>
              <Col xs={24} sm={13}>
                <Form.Item
                  name="identifier"
                  label={isZh ? "目标用户（邮箱或用户 ID）" : "Target User (Email or ID)"}
                  rules={[{ required: true, message: isZh ? "请输入用户邮箱或 ID" : "Enter email or user ID" }]}
                  style={{ marginBottom: 8 }}
                >
                  <Input placeholder={isZh ? "user@example.com 或 usr_..." : "user@example.com or usr_..."} />
                </Form.Item>
              </Col>
              <Col xs={24} sm={11}>
                <Form.Item
                  name="effect"
                  label={isZh ? "策略动作" : "Effect"}
                  rules={[{ required: true }]}
                  style={{ marginBottom: 8 }}
                >
                  <Radio.Group optionType="button" buttonStyle="solid" style={{ width: "100%", display: "flex" }}>
                    <Radio.Button value="allow" style={{ flex: 1, textAlign: "center" }}>
                      {isZh ? "允许 (Allow)" : "Allow"}
                    </Radio.Button>
                    <Radio.Button value="deny" style={{ flex: 1, textAlign: "center" }}>
                      {isZh ? "拒绝/封禁 (Deny)" : "Deny"}
                    </Radio.Button>
                  </Radio.Group>
                </Form.Item>
              </Col>
              <Col xs={24} sm={10}>
                <Form.Item
                  name="reason"
                  label={isZh ? "备注/原因" : "Reason"}
                  style={{ marginBottom: 0 }}
                >
                  <Input placeholder={isZh ? "可选：如临时外包授权 / 违规封禁" : "Optional reason"} maxLength={200} />
                </Form.Item>
              </Col>
              <Col xs={24} sm={9}>
                <Form.Item
                  name="expires_at"
                  label={isZh ? "过期时间（留空则永久）" : "Expires At (optional)"}
                  style={{ marginBottom: 0 }}
                >
                  <DatePicker showTime style={{ width: "100%" }} />
                </Form.Item>
              </Col>
              <Col xs={24} sm={5} style={{ display: "flex", alignItems: "flex-end" }}>
                <Form.Item style={{ marginBottom: 0, width: "100%" }}>
                  <Button type="primary" htmlType="submit" block loading={submitting}>
                    {isZh ? "添加/更新" : "Save Rule"}
                  </Button>
                </Form.Item>
              </Col>
            </Row>
          </Form>
        </Card>
      ) : null}

      <Table<AppUserACLItem>
        rowKey={(row) => `${row.app_id}:${row.user_id}`}
        size="small"
        loading={loading}
        dataSource={items}
        pagination={false}
        scroll={{ x: "max-content" }}
        locale={{ emptyText: isZh ? "暂无用户级访问控制规则" : "No user-level ACL rules" }}
        columns={[
          {
            title: isZh ? "用户" : "User",
            key: "user",
            render: (_, row) => (
              <div>
                <div>{row.user_email || row.user_id}</div>
                {row.user_display_name ? (
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {row.user_display_name}
                  </Typography.Text>
                ) : null}
              </div>
            ),
          },
          {
            title: isZh ? "动作" : "Effect",
            dataIndex: "effect",
            width: 100,
            render: (eff: "allow" | "deny") =>
              eff === "allow" ? (
                <Tag color="green">{isZh ? "允许" : "Allow"}</Tag>
              ) : (
                <Tag color="red">{isZh ? "拒绝" : "Deny"}</Tag>
              ),
          },
          {
            title: isZh ? "原因" : "Reason",
            dataIndex: "reason",
            render: (v?: string) => v || "-",
          },
          {
            title: isZh ? "过期时间" : "Expires At",
            dataIndex: "expires_at",
            width: 165,
            render: (v?: string) =>
              v ? new Date(v).toLocaleString() : isZh ? "永久" : "Never",
          },
          ...(canWrite
            ? [
                {
                  title: isZh ? "操作" : "Action",
                  key: "action",
                  width: 80,
                  render: (_: unknown, row: AppUserACLItem) => (
                    <Popconfirm
                      title={isZh ? "确认移除该用户规则？" : "Remove this rule?"}
                      onConfirm={() => void handleDelete(row.user_id)}
                    >
                      <Button type="link" danger size="small">
                        {isZh ? "移除" : "Remove"}
                      </Button>
                    </Popconfirm>
                  ),
                },
              ]
            : []),
        ]}
      />
    </Space>
  );
}
