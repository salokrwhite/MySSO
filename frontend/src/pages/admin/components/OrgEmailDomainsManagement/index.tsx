import {
  EditOutlined,
  MailOutlined,
  ReloadOutlined,
  SearchOutlined,
  SettingOutlined,
} from "@ant-design/icons";
import {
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
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../../../api/client";
import { formatOrgApiError } from "../../../../utils/orgErrorMessage";
import { useAdminI18n } from "../../i18n";

type AdminDomainRecord = {
  domain: string;
  status: "pending" | "verified";
};

type AdminOrgEmailDomainItem = {
  org_id: string;
  org_name: string;
  org_slug: string;
  org_status: string;
  allowed_email_domains: string[];
  domain_records?: AdminDomainRecord[];
  restrict_email_domain_platform_register: boolean;
  updated_at: string;
};

type ListResponse = {
  items: AdminOrgEmailDomainItem[];
  total: number;
  blocked_domains: string[];
};

export function OrgEmailDomainsManagement() {
  const { t: adminT } = useAdminI18n();
  const { t } = useTranslation();
  const navigate = useNavigate();
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.md;
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<AdminOrgEmailDomainItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(15);
  const [loading, setLoading] = useState(false);
  const [keywordInput, setKeywordInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [onlyBound, setOnlyBound] = useState(false);
  const [editingOrg, setEditingOrg] = useState<AdminOrgEmailDomainItem | null>(
    null,
  );
  const [saving, setSaving] = useState(false);
  const [unbindingKey, setUnbindingKey] = useState<string | null>(null);
  const [form] = Form.useForm<{
    allowed_email_domains: string[];
    restrict_email_domain_platform_register: boolean;
  }>();

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setPage(1);
      setKeyword(keywordInput);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [keywordInput]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const qs = new URLSearchParams({
        page: String(page),
        page_size: String(pageSize),
      });
      if (keyword.trim()) qs.set("keyword", keyword.trim());
      if (onlyBound) qs.set("only_bound", "true");
      const res = await api<ListResponse>(
        `/admin/org-email-domains?${qs.toString()}`,
      );
      setItems(res.items || []);
      setTotal(typeof res.total === "number" ? res.total : (res.items || []).length);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, adminT("admin.orgEmailDomainsLoadFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [adminT, keyword, messageApi, onlyBound, page, pageSize, t]);

  useEffect(() => {
    void load();
  }, [load]);

  function openEdit(record: AdminOrgEmailDomainItem) {
    setEditingOrg(record);
    form.setFieldsValue({
      allowed_email_domains: record.allowed_email_domains || [],
      restrict_email_domain_platform_register:
        record.restrict_email_domain_platform_register,
    });
  }

  async function handleSave(values: {
    allowed_email_domains?: string[];
    restrict_email_domain_platform_register?: boolean;
  }) {
    if (!editingOrg) return;
    setSaving(true);
    try {
      const cleaned = (values.allowed_email_domains || [])
        .map((d) => String(d).trim().toLowerCase().replace(/^@+/, ""))
        .filter(Boolean);
      await api(
        `/admin/org-email-domains/${encodeURIComponent(editingOrg.org_id)}`,
        {
          method: "PUT",
          body: JSON.stringify({
            allowed_email_domains: cleaned,
            restrict_email_domain_platform_register:
              cleaned.length > 0 &&
              Boolean(values.restrict_email_domain_platform_register),
          }),
        },
      );
      messageApi.success(adminT("admin.orgEmailDomainsSaveSuccess"));
      setEditingOrg(null);
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, adminT("admin.orgEmailDomainsSaveFailed")),
      );
    } finally {
      setSaving(false);
    }
  }

  async function handleUnbind(orgId: string, domainName: string) {
    const key = `${orgId}:${domainName}`;
    setUnbindingKey(key);
    try {
      await api(
        `/admin/org-email-domains/${encodeURIComponent(orgId)}/domains/${encodeURIComponent(domainName)}`,
        { method: "DELETE" },
      );
      messageApi.success(adminT("admin.orgEmailDomainUnbindSuccess"));
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, adminT("admin.orgEmailDomainUnbindFailed")),
      );
    } finally {
      setUnbindingKey(null);
    }
  }

  function renderDomainTags(record: AdminOrgEmailDomainItem) {
    const domainRecords: AdminDomainRecord[] =
      record.domain_records && record.domain_records.length > 0
        ? record.domain_records
        : (record.allowed_email_domains || []).map((d) => ({
            domain: d,
            status: "verified" as const,
          }));
    if (domainRecords.length === 0) {
      return (
        <Typography.Text type="secondary">
          {adminT("admin.orgEmailDomainsNone")}
        </Typography.Text>
      );
    }
    return (
      <Space size={[6, 6]} wrap>
        {domainRecords.map((item) => {
          const domainName = item.domain;
          const isPending = item.status === "pending";
          const key = `${record.org_id}:${domainName}`;
          return (
            <Popconfirm
              key={domainName}
              title={adminT("admin.orgEmailDomainUnbindConfirm")}
              okText={adminT("admin.orgEmailDomainUnbindAction")}
              cancelText={t("common.cancel")}
              okButtonProps={{
                danger: true,
                loading: unbindingKey === key,
              }}
              onConfirm={() => void handleUnbind(record.org_id, domainName)}
            >
              <Tag
                color={isPending ? "gold" : "blue"}
                icon={<MailOutlined />}
                style={{ cursor: "pointer", marginInlineEnd: 0 }}
              >
                {domainName}
                {isPending
                  ? ` (${adminT("admin.orgEmailDomainPendingTag")})`
                  : ""}{" "}
                ×
              </Tag>
            </Popconfirm>
          );
        })}
      </Space>
    );
  }

  function renderRestrictTag(record: AdminOrgEmailDomainItem) {
    if (record.allowed_email_domains.length === 0) {
      return <Typography.Text type="secondary">-</Typography.Text>;
    }
    return record.restrict_email_domain_platform_register ? (
      <Tag color="orange">{adminT("admin.orgEmailDomainsRestricted")}</Tag>
    ) : (
      <Tag>{adminT("admin.orgEmailDomainsUnrestricted")}</Tag>
    );
  }

  const columns: ColumnsType<AdminOrgEmailDomainItem> = [
    {
      title: adminT("admin.orgEmailDomainsColOrg"),
      key: "org",
      width: 240,
      render: (_, record) => (
        <Space direction="vertical" size={2}>
          <Space size={6} wrap>
            <Typography.Text strong>{record.org_name}</Typography.Text>
            <Tag color={record.org_status === "active" ? "green" : "default"}>
              {record.org_status === "active"
                ? adminT("admin.active")
                : adminT("admin.disabled")}
            </Tag>
          </Space>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            @{record.org_slug}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: adminT("admin.orgEmailDomainsColDomains"),
      dataIndex: "allowed_email_domains",
      key: "domains",
      render: (_, record) => renderDomainTags(record),
    },
    {
      title: adminT("admin.orgEmailDomainsColRestrict"),
      dataIndex: "restrict_email_domain_platform_register",
      key: "restrict",
      width: 170,
      render: (_, record) => renderRestrictTag(record),
    },
    {
      title: adminT("admin.actions"),
      key: "actions",
      width: 120,
      fixed: isMobile ? undefined : ("right" as const),
      render: (_, record) => (
        <Button
          size="small"
          icon={<EditOutlined />}
          onClick={() => openEdit(record)}
        >
          {adminT("admin.orgEmailDomainsEditAction")}
        </Button>
      ),
    },
  ];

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
          flexDirection: isMobile ? "column" : "row",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          gap: 12,
          marginBottom: 16,
          flexWrap: "wrap",
        }}
      >
        <Typography.Title level={5} style={{ margin: 0 }}>
          {adminT("admin.orgEmailDomains")}
        </Typography.Title>
        <div
          style={{
            display: "flex",
            flexDirection: isMobile ? "column" : "row",
            alignItems: isMobile ? "stretch" : "center",
            gap: 10,
            flexWrap: "wrap",
          }}
        >
          <Input
            allowClear
            prefix={<SearchOutlined style={{ color: "#999" }} />}
            placeholder={adminT("admin.orgEmailDomainsSearchPlaceholder")}
            value={keywordInput}
            onChange={(e) => setKeywordInput(e.target.value)}
            onPressEnter={() => {
              setPage(1);
              setKeyword(keywordInput);
            }}
            style={{ width: isMobile ? "100%" : 240 }}
          />
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: isMobile ? "space-between" : "flex-start",
              gap: 10,
              flexWrap: "wrap",
            }}
          >
            <Space size={6}>
              <Switch
                size="small"
                checked={onlyBound}
                onChange={(checked) => {
                  setPage(1);
                  setOnlyBound(checked);
                }}
              />
              <Typography.Text type="secondary" style={{ fontSize: 13 }}>
                {adminT("admin.orgEmailDomainsOnlyBound")}
              </Typography.Text>
            </Space>
            <Space size={8} wrap>
              <Button
                icon={<SettingOutlined />}
                onClick={() => navigate("/admin/settings?tab=session")}
              >
                {adminT("admin.orgEmailDomainsBlacklistShortcut")}
              </Button>
              <Button
                icon={<ReloadOutlined />}
                loading={loading}
                onClick={() => void load()}
              >
                {adminT("admin.refresh")}
              </Button>
            </Space>
          </div>
        </div>
      </div>

      {isMobile ? (
        <List
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            simple: true,
            onChange: (nextPage, nextSize) => {
              if (nextSize && nextSize !== pageSize) {
                setPage(1);
                setPageSize(nextSize);
              } else {
                setPage(nextPage);
              }
            },
          }}
          renderItem={(record) => (
            <Card
              key={record.org_id}
              size="small"
              style={{ marginBottom: 12, borderRadius: 12 }}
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
                    <Space size={6} wrap>
                      <Typography.Text strong>{record.org_name}</Typography.Text>
                      <Tag
                        color={record.org_status === "active" ? "green" : "default"}
                        style={{ marginInlineEnd: 0 }}
                      >
                        {record.org_status === "active"
                          ? adminT("admin.active")
                          : adminT("admin.disabled")}
                      </Tag>
                    </Space>
                    <Typography.Text
                      type="secondary"
                      style={{ fontSize: 12, display: "block" }}
                    >
                      @{record.org_slug}
                    </Typography.Text>
                  </div>
                  <Button
                    size="small"
                    icon={<EditOutlined />}
                    onClick={() => openEdit(record)}
                  >
                    {adminT("admin.orgEmailDomainsEditAction")}
                  </Button>
                </div>

                <div>
                  <Typography.Text
                    type="secondary"
                    style={{ fontSize: 12, display: "block", marginBottom: 6 }}
                  >
                    {adminT("admin.orgEmailDomainsColDomains")}
                  </Typography.Text>
                  {renderDomainTags(record)}
                </div>

                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    paddingTop: 8,
                    borderTop: "1px solid #f0f0f0",
                  }}
                >
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {adminT("admin.orgEmailDomainsColRestrict")}
                  </Typography.Text>
                  {renderRestrictTag(record)}
                </div>
              </Space>
            </Card>
          )}
        />
      ) : (
        <Table
          rowKey="org_id"
          loading={loading}
          columns={columns}
          dataSource={items}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            pageSizeOptions: ["15", "30", "50", "100"],
            onChange: (nextPage, nextSize) => {
              if (nextSize && nextSize !== pageSize) {
                setPage(1);
                setPageSize(nextSize);
              } else {
                setPage(nextPage);
              }
            },
          }}
          scroll={{ x: 760 }}
        />
      )}

      <Modal
        open={Boolean(editingOrg)}
        width={isMobile ? "calc(100vw - 24px)" : 520}
        title={
          editingOrg
            ? `${adminT("admin.orgEmailDomainsEditTitle")} - ${editingOrg.org_name}`
            : adminT("admin.orgEmailDomainsEditTitle")
        }
        confirmLoading={saving}
        onCancel={() => setEditingOrg(null)}
        onOk={() => form.submit()}
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => void handleSave(values)}
        >
          <Form.Item
            name="allowed_email_domains"
            label={adminT("admin.orgEmailDomainsColDomains")}
            extra={adminT("admin.orgEmailDomainsEditHint")}
          >
            <Select
              mode="tags"
              open={false}
              tokenSeparators={[",", " ", ";"]}
              placeholder={adminT("admin.orgEmailDomainsInputPlaceholder")}
            />
          </Form.Item>
          <Form.Item
            noStyle
            shouldUpdate={(prev, cur) =>
              prev.allowed_email_domains !== cur.allowed_email_domains
            }
          >
            {({ getFieldValue }) => {
              const domains: string[] =
                getFieldValue("allowed_email_domains") || [];
              return (
                <Form.Item
                  name="restrict_email_domain_platform_register"
                  label={adminT("admin.orgEmailDomainsColRestrict")}
                  valuePropName="checked"
                >
                  <Switch disabled={domains.length === 0} />
                </Form.Item>
              );
            }}
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
