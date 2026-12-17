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
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import { formatDateTime } from "../../utils/dateTime";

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
  const { t } = useTranslation();
  const [form] = Form.useForm<{
    identifier: string;
    effect: "allow" | "deny";
    reason?: string;
    expires_at?: Dayjs;
  }>();
  const [items, setItems] = useState<AppUserACLItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [appliedBase, setAppliedBase] = useState(endpointBase);
  const reqSeqRef = useRef(0);

  if (endpointBase !== appliedBase) {
    setAppliedBase(endpointBase);
    setItems([]);
    setLoading(false);
  }

  const load = useCallback(async () => {
    if (!endpointBase) return;
    const seq = ++reqSeqRef.current;
    setLoading(true);
    try {
      const res = await api<{ items?: AppUserACLItem[] }>(endpointBase);
      if (seq !== reqSeqRef.current) return;
      setItems(res.items || []);
    } catch (err) {
      if (seq !== reqSeqRef.current) return;
      message.error(
        err instanceof Error ? err.message : t("appAccessControl.loadFailed"),
      );
    } finally {
      if (seq === reqSeqRef.current) {
        setLoading(false);
      }
    }
  }, [endpointBase, t]);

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
      message.success(t("appAccessControl.ruleSaved"));
      form.resetFields();
      form.setFieldsValue({ effect: "deny" });
      await load();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : t("appAccessControl.saveFailed"),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(userId: string) {
    try {
      await api(`${endpointBase}/${encodeURIComponent(userId)}`, {
        method: "DELETE",
      });
      message.success(t("appAccessControl.ruleRemoved"));
      await load();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : t("appAccessControl.removeFailed"),
      );
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Typography.Text type="secondary">
        {t("appAccessControl.priorityHint")}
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
                  label={t("appAccessControl.targetUserLabel")}
                  rules={[
                    {
                      required: true,
                      message: t("appAccessControl.targetUserRequired"),
                    },
                  ]}
                  style={{ marginBottom: 8 }}
                >
                  <Input
                    placeholder={t("appAccessControl.targetUserPlaceholder")}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} sm={11}>
                <Form.Item
                  name="effect"
                  label={t("appAccessControl.effectLabel")}
                  rules={[{ required: true }]}
                  style={{ marginBottom: 8 }}
                >
                  <Radio.Group
                    optionType="button"
                    buttonStyle="solid"
                    style={{ width: "100%", display: "flex" }}
                  >
                    <Radio.Button
                      value="allow"
                      style={{ flex: 1, textAlign: "center" }}
                    >
                      {t("appAccessControl.effectAllowOption")}
                    </Radio.Button>
                    <Radio.Button
                      value="deny"
                      style={{ flex: 1, textAlign: "center" }}
                    >
                      {t("appAccessControl.effectDenyOption")}
                    </Radio.Button>
                  </Radio.Group>
                </Form.Item>
              </Col>
              <Col xs={24} sm={10}>
                <Form.Item
                  name="reason"
                  label={t("appAccessControl.reasonLabel")}
                  style={{ marginBottom: 0 }}
                >
                  <Input
                    placeholder={t("appAccessControl.reasonPlaceholder")}
                    maxLength={200}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} sm={9}>
                <Form.Item
                  name="expires_at"
                  label={t("appAccessControl.expiresAtOptionalLabel")}
                  style={{ marginBottom: 0 }}
                >
                  <DatePicker showTime style={{ width: "100%" }} />
                </Form.Item>
              </Col>
              <Col
                xs={24}
                sm={5}
                style={{ display: "flex", alignItems: "flex-end" }}
              >
                <Form.Item style={{ marginBottom: 0, width: "100%" }}>
                  <Button
                    type="primary"
                    htmlType="submit"
                    block
                    loading={submitting}
                  >
                    {t("appAccessControl.saveRuleButton")}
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
        locale={{ emptyText: t("appAccessControl.emptyRules") }}
        columns={[
          {
            title: t("appAccessControl.columnUser"),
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
            title: t("appAccessControl.columnEffect"),
            dataIndex: "effect",
            width: 100,
            render: (eff: "allow" | "deny") =>
              eff === "allow" ? (
                <Tag color="green">{t("appAccessControl.tagAllow")}</Tag>
              ) : (
                <Tag color="red">{t("appAccessControl.tagDeny")}</Tag>
              ),
          },
          {
            title: t("appAccessControl.columnReason"),
            dataIndex: "reason",
            render: (v?: string) => v || "-",
          },
          {
            title: t("appAccessControl.columnExpiresAt"),
            dataIndex: "expires_at",
            width: 165,
            render: (v?: string) =>
              v ? formatDateTime(v) : t("appAccessControl.neverExpires"),
          },
          ...(canWrite
            ? [
                {
                  title: t("appAccessControl.columnAction"),
                  key: "action",
                  width: 80,
                  render: (_: unknown, row: AppUserACLItem) => (
                    <Popconfirm
                      title={t("appAccessControl.confirmRemoveRule")}
                      onConfirm={() => void handleDelete(row.user_id)}
                    >
                      <Button type="link" danger size="small">
                        {t("appAccessControl.removeButton")}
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
