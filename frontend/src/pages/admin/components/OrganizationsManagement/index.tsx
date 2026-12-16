import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Badge,
  Button,
  Card,
  Empty,
  Form,
  Grid,
  Input,
  List,
  Modal,
  Popconfirm,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
  Spin,
} from "antd";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router-dom";
import { api } from "../../../../api/client";
import { useAdminI18n } from "../../i18n";
import {
  formatOrgStatusLabel,
  formatOrgTypeLabel,
} from "../../../../utils/roleDisplay";
import { formatOrgApiError } from "../../../../utils/orgErrorMessage";
import type { OrganizationItem } from "../../../org/types";
import { OrgCreationApplicationsTab } from "./OrgCreationApplicationsTab";

export function OrganizationsManagement() {
  const { t } = useTranslation();
  const { t: adminT } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [searchParams, setSearchParams] = useSearchParams();
  const activeTab =
    searchParams.get("tab") === "applications" ? "applications" : "orgs";
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<OrganizationItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState("");
  const [users, setUsers] = useState<
    Array<{ id: string; email: string; display_name?: string }>
  >([]);
  const [searchingUsers, setSearchingUsers] = useState(false);
  const userSearchTimerRef = useRef<number | null>(null);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [pendingAppCount, setPendingAppCount] = useState(0);
  const [form] = Form.useForm();

  const searchUsers = useCallback((kw: string) => {
    if (userSearchTimerRef.current !== null) {
      window.clearTimeout(userSearchTimerRef.current);
    }
    userSearchTimerRef.current = window.setTimeout(() => {
      setSearchingUsers(true);
      const qs = new URLSearchParams({
        page: "1",
        page_size: "20",
      });
      if (kw.trim()) {
        qs.set("email", kw.trim());
      }
      void api<{
        items: Array<{ id: string; email: string; display_name?: string }>;
      }>(`/admin/users?${qs.toString()}`)
        .then((res) => setUsers(res.items || []))
        .catch(() => setUsers([]))
        .finally(() => setSearchingUsers(false));
    }, 300);
  }, []);

  useEffect(() => {
    if (modalOpen) {
      searchUsers("");
    }
    return () => {
      if (userSearchTimerRef.current !== null) {
        window.clearTimeout(userSearchTimerRef.current);
      }
    };
  }, [modalOpen, searchUsers]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const oRes = await api<{ items: OrganizationItem[]; total: number }>(
        `/admin/organizations?page=${page}&page_size=20&keyword=${encodeURIComponent(keyword)}`,
      );
      setItems(oRes.items || []);
      setTotal(oRes.total || 0);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [keyword, messageApi, page, t]);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleCreate(values: {
    name: string;
    slug?: string;
    description?: string;
    owner_user_id?: string;
  }) {
    setSubmitting(true);
    try {
      await api("/admin/organizations", {
        method: "POST",
        body: JSON.stringify(values),
      });
      messageApi.success(t("orgSection.createSuccess"));
      setModalOpen(false);
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("orgSection.createFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function toggleStatus(org: OrganizationItem) {
    const nextStatus = org.status === "active" ? "disabled" : "active";
    try {
      await api(`/admin/organizations/${org.id}`, {
        method: "PUT",
        body: JSON.stringify({
          name: org.name,
          slug: org.slug,
          description: org.description,
          status: nextStatus,
        }),
      });
      messageApi.success(t("orgWorkspace.saved"));
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    }
  }

  return (
    <Card
      variant="borderless"
      style={{ borderRadius: 16 }}
      styles={{ body: { padding: isMobile ? 16 : 24 } }}
    >
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 12,
          flexWrap: "wrap",
          gap: 12,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("adminNav.organizations")}
        </Typography.Title>
      </div>

      <Tabs
        activeKey={activeTab}
        onChange={(nextKey) => {
          const next = new URLSearchParams(searchParams);
          next.set("tab", nextKey);
          setSearchParams(next, { replace: true });
        }}
        items={[
          {
            key: "orgs",
            label: t("adminNav.organizations"),
            children: (
              <>
                <div
                  style={{
                    display: "flex",
                    flexDirection: isMobile ? "column" : "row",
                    justifyContent: isMobile ? "stretch" : "flex-end",
                    alignItems: isMobile ? "stretch" : "center",
                    gap: 10,
                    marginBottom: 16,
                  }}
                >
                  <Input.Search
                    allowClear
                    style={{ width: isMobile ? "100%" : 220 }}
                    onSearch={(val) => {
                      setPage(1);
                      setKeyword(val);
                    }}
                  />
                  <Space
                    size={8}
                    wrap
                    style={{
                      width: isMobile ? "100%" : undefined,
                      justifyContent: isMobile ? "flex-end" : undefined,
                    }}
                  >
                    <Button
                      icon={<ReloadOutlined />}
                      loading={loading}
                      onClick={() => void load()}
                    >
                      {adminT("admin.refresh")}
                    </Button>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => setModalOpen(true)}
                    >
                      {t("orgSection.createOrg")}
                    </Button>
                  </Space>
                </div>

                {isMobile ? (
                  <List
                    loading={loading}
                    dataSource={items}
                    locale={{ emptyText: <Empty /> }}
                    pagination={{
                      current: page,
                      pageSize: 20,
                      total,
                      simple: true,
                      onChange: setPage,
                    }}
                    renderItem={(r) => (
                      <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
                        <Card
                          size="small"
                          style={{
                            width: "100%",
                            borderRadius: 12,
                            border: "1px solid rgba(18, 38, 58, 0.08)",
                          }}
                        >
                          <Space direction="vertical" size={10} style={{ width: "100%" }}>
                            <div
                              style={{
                                display: "flex",
                                justifyContent: "space-between",
                                alignItems: "flex-start",
                                gap: 8,
                              }}
                            >
                              <div style={{ minWidth: 0 }}>
                                <Typography.Text strong style={{ wordBreak: "break-word" }}>
                                  {r.name}
                                </Typography.Text>
                                <div>
                                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                    @{r.slug}
                                  </Typography.Text>
                                </div>
                              </div>
                              <Tag color={r.status === "active" ? "green" : "red"} style={{ marginInlineEnd: 0 }}>
                                {formatOrgStatusLabel(t, r.status)}
                              </Tag>
                            </div>
                            <Space size={8} wrap>
                              <Tag color={r.org_type === "enterprise" ? "blue" : "default"} style={{ marginInlineEnd: 0 }}>
                                {formatOrgTypeLabel(t, r.org_type)}
                              </Tag>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {new Date(r.created_at).toLocaleString()}
                              </Typography.Text>
                            </Space>
                            <div
                              style={{
                                display: "flex",
                                justifyContent: "flex-end",
                                gap: 8,
                                flexWrap: "wrap",
                                paddingTop: 4,
                                borderTop: "1px solid rgba(18, 38, 58, 0.06)",
                              }}
                            >
                              <Button size="small" onClick={() => void toggleStatus(r)}>
                                {r.status === "active"
                                  ? t("orgWorkspace.disable")
                                  : t("orgWorkspace.enable")}
                              </Button>
                              <Popconfirm
                                title={t("orgWorkspace.deleteOrgConfirm")}
                                onConfirm={() =>
                                  void api(`/admin/organizations/${r.id}`, {
                                    method: "DELETE",
                                  })
                                    .then(() => load())
                                    .catch((err) =>
                                      messageApi.error(
                                        formatOrgApiError(t, err, t("common.loadingFailed")),
                                      ),
                                    )
                                }
                              >
                                <Button size="small" danger>
                                  {t("orgWorkspace.delete")}
                                </Button>
                              </Popconfirm>
                            </div>
                          </Space>
                        </Card>
                      </List.Item>
                    )}
                  />
                ) : (
                  <Table
                    rowKey="id"
                    loading={loading}
                    dataSource={items}
                    scroll={{ x: 820 }}
                    pagination={{
                      current: page,
                      pageSize: 20,
                      total,
                      onChange: setPage,
                    }}
                    columns={[
                      {
                        title: t("orgSection.orgName"),
                        render: (_, r) => (
                          <div>
                            <Typography.Text strong>{r.name}</Typography.Text>
                            <div>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                @{r.slug}
                              </Typography.Text>
                            </div>
                          </div>
                        ),
                      },
                      {
                        title: t("orgWorkspace.orgType"),
                        dataIndex: "org_type",
                        width: 150,
                        render: (v: string) => (
                          <Tag color={v === "enterprise" ? "blue" : "default"}>
                            {formatOrgTypeLabel(t, v)}
                          </Tag>
                        ),
                      },
                      {
                        title: t("orgWorkspace.statusColumn"),
                        dataIndex: "status",
                        width: 110,
                        render: (v: string) => (
                          <Tag color={v === "active" ? "green" : "red"}>
                            {formatOrgStatusLabel(t, v)}
                          </Tag>
                        ),
                      },
                      {
                        title: t("orgWorkspace.timeColumn"),
                        dataIndex: "created_at",
                        width: 180,
                        render: (v: string) => new Date(v).toLocaleString(),
                      },
                      {
                        title: t("orgWorkspace.actionsColumn"),
                        fixed: "right",
                        width: 220,
                        render: (_, r) => (
                          <Space size={8}>
                            <Button onClick={() => void toggleStatus(r)}>
                              {r.status === "active"
                                ? t("orgWorkspace.disable")
                                : t("orgWorkspace.enable")}
                            </Button>
                            <Popconfirm
                              title={t("orgWorkspace.deleteOrgConfirm")}
                              onConfirm={() =>
                                void api(`/admin/organizations/${r.id}`, {
                                  method: "DELETE",
                                })
                                  .then(() => load())
                                  .catch((err) =>
                                    messageApi.error(
                                      formatOrgApiError(t, err, t("common.loadingFailed")),
                                    ),
                                  )
                              }
                            >
                              <Button danger>{t("orgWorkspace.delete")}</Button>
                            </Popconfirm>
                          </Space>
                        ),
                      },
                    ]}
                  />
                )}
              </>
            ),
          },
          {
            key: "applications",
            label: (
              <Space size={6}>
                <span>{t("orgApplication.adminTabTitle")}</span>
                {pendingAppCount > 0 ? <Badge count={pendingAppCount} /> : null}
              </Space>
            ),
            children: (
              <OrgCreationApplicationsTab
                onPendingCountChange={setPendingAppCount}
              />
            ),
          },
        ]}
      />

      <Modal
        open={modalOpen}
        title={t("orgSection.createOrg")}
        width={isMobile ? "calc(100vw - 24px)" : 520}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => setModalOpen(false)}
        onOk={() => form.submit()}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(v) => void handleCreate(v)}
        >
          <Form.Item
            name="name"
            label={t("orgSection.orgName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="slug" label={t("orgSection.orgSlug")}>
            <Input />
          </Form.Item>
          <Form.Item name="owner_user_id" label={t("orgWorkspace.ownerUser")}>
            <Select
              allowClear
              showSearch
              filterOption={false}
              onSearch={searchUsers}
              notFoundContent={searchingUsers ? <Spin size="small" /> : null}
              options={users.map((u) => ({
                value: u.id,
                label: u.display_name ? `${u.display_name} (${u.email})` : u.email,
              }))}
            />
          </Form.Item>
          <Form.Item name="description" label={t("orgSection.orgDescription")}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
