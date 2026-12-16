import { DownloadOutlined, FileOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Descriptions,
  Drawer,
  Empty,
  Form,
  Grid,
  Input,
  List,
  Modal,
  Popconfirm,
  Segmented,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api, apiBlob } from "../../../../api/client";
import { useAdminI18n } from "../../i18n";
import type { OrgCreationApplication } from "../../../../identitySession";
import { formatOrgApiError } from "../../../../utils/orgErrorMessage";

export type AdminOrgCreationApplicationItem = {
  user_id: string;
  email: string;
  display_name: string;
  can_create_org: boolean;
  application: OrgCreationApplication;
};

type OrgCreationApplicationsTabProps = {
  onPendingCountChange?: (count: number) => void;
};

export function OrgCreationApplicationsTab({
  onPendingCountChange,
}: OrgCreationApplicationsTabProps) {
  const { t } = useTranslation();
  const { t: adminT } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<AdminOrgCreationApplicationItem[]>([]);
  const [statusFilter, setStatusFilter] = useState<string>("all");
  const [loading, setLoading] = useState(false);
  const [detailItem, setDetailItem] =
    useState<AdminOrgCreationApplicationItem | null>(null);
  const [rejectTarget, setRejectTarget] =
    useState<AdminOrgCreationApplicationItem | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [downloadingId, setDownloadingId] = useState<string | null>(null);
  const [rejectForm] = Form.useForm<{ comment: string }>();

  async function handleDownloadAttachment(id: string, fallbackName: string) {
    setDownloadingId(id);
    try {
      const { blob, contentDisposition } = await apiBlob(
        `/org-creation-applications/attachments/${encodeURIComponent(id)}?name=${encodeURIComponent(fallbackName)}`,
        { timeout_ms: 30000 },
      );
      const match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
      const fileName = match
        ? decodeURIComponent(match[1])
        : fallbackName || "attachment";
      const objectUrl = window.URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = objectUrl;
      anchor.download = fileName;
      document.body.appendChild(anchor);
      anchor.click();
      anchor.remove();
      window.URL.revokeObjectURL(objectUrl);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setDownloadingId(null);
    }
  }

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api<{ items: AdminOrgCreationApplicationItem[] }>(
        `/admin/org-creation-applications?status=${encodeURIComponent(statusFilter)}`,
      );
      const list = res.items || [];
      setItems(list);
      if (statusFilter === "all" || statusFilter === "pending") {
        const pendingCount = list.filter(
          (i) => i.application?.status === "pending",
        ).length;
        onPendingCountChange?.(pendingCount);
      }
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, onPendingCountChange, statusFilter, t]);

  useEffect(() => {
    void load();
  }, [load]);

  function entityTypeLabel(type?: string) {
    switch (type) {
      case "studio":
        return t("orgApplication.entityStudio");
      case "community":
        return t("orgApplication.entityCommunity");
      case "individual":
        return t("orgApplication.entityIndividual");
      default:
        return t("orgApplication.entityCompany");
    }
  }

  function statusTag(status?: string) {
    if (status === "approved") {
      return <Tag color="green">{t("orgApplication.statusApproved")}</Tag>;
    }
    if (status === "rejected") {
      return <Tag color="red">{t("orgApplication.statusRejected")}</Tag>;
    }
    return <Tag color="orange">{t("orgApplication.statusPending")}</Tag>;
  }

  async function handleApprove(item: AdminOrgCreationApplicationItem) {
    setSubmitting(true);
    try {
      await api(`/admin/org-creation-applications/${item.user_id}/review`, {
        method: "POST",
        body: JSON.stringify({ decision: "approve", comment: "" }),
      });
      messageApi.success(t("orgApplication.approveSuccess"));
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(item: AdminOrgCreationApplicationItem) {
    setSubmitting(true);
    try {
      await api(`/admin/org-creation-applications/${item.user_id}`, {
        method: "DELETE",
      });
      messageApi.success(t("orgApplication.deleteSuccess"));
      if (detailItem?.user_id === item.user_id) {
        setDetailItem(null);
      }
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleReject(values: { comment: string }) {
    if (!rejectTarget) return;
    setSubmitting(true);
    try {
      await api(
        `/admin/org-creation-applications/${rejectTarget.user_id}/review`,
        {
          method: "POST",
          body: JSON.stringify({
            decision: "reject",
            comment: values.comment.trim(),
          }),
        },
      );
      messageApi.success(t("orgApplication.rejectSuccess"));
      setRejectTarget(null);
      rejectForm.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <>
      {contextHolder}
      <div
        style={{
          display: "flex",
          flexDirection: isMobile ? "column" : "row",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          gap: 10,
          flexWrap: "wrap",
          marginBottom: 16,
        }}
      >
        <div style={{ overflowX: "auto", maxWidth: "100%" }}>
          <Segmented
            block={isMobile}
            value={statusFilter}
            onChange={(val) => setStatusFilter(String(val))}
            options={[
              { label: t("orgApplication.statusAll"), value: "all" },
              { label: t("orgApplication.statusPending"), value: "pending" },
              { label: t("orgApplication.statusApproved"), value: "approved" },
              { label: t("orgApplication.statusRejected"), value: "rejected" },
            ]}
          />
        </div>
        <div style={{ display: "flex", justifyContent: isMobile ? "flex-end" : "flex-start" }}>
          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void load()}
          >
            {adminT("admin.refresh")}
          </Button>
        </div>
      </div>

      {isMobile ? (
        <List
          loading={loading}
          dataSource={items}
          locale={{ emptyText: <Empty /> }}
          pagination={{ pageSize: 20, simple: true }}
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
                <Space direction="vertical" size={8} style={{ width: "100%" }}>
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
                        {r.application?.org_name || "-"}
                      </Typography.Text>
                      <div>
                        <Tag style={{ marginTop: 4, marginInlineEnd: 0 }}>
                          {entityTypeLabel(r.application?.entity_type)}
                        </Tag>
                      </div>
                    </div>
                    {statusTag(r.application?.status)}
                  </div>
                  <div style={{ fontSize: 13 }}>
                    <Typography.Text type="secondary">
                      {t("orgApplication.applicantCol")}:{" "}
                    </Typography.Text>
                    <Typography.Text>
                      {r.display_name ? `${r.display_name} (${r.email})` : r.email}
                    </Typography.Text>
                  </div>
                  <div style={{ fontSize: 13 }}>
                    <Typography.Text type="secondary">
                      {t("orgApplication.contactCol")}:{" "}
                    </Typography.Text>
                    <Typography.Text>
                      {r.application?.contact_name || "-"} · {r.application?.contact_info || "-"}
                    </Typography.Text>
                  </div>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {r.application?.submitted_at
                      ? new Date(r.application.submitted_at).toLocaleString()
                      : "-"}
                  </Typography.Text>
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "flex-end",
                      gap: 8,
                      flexWrap: "wrap",
                      paddingTop: 6,
                      borderTop: "1px solid rgba(18, 38, 58, 0.06)",
                    }}
                  >
                    <Button size="small" onClick={() => setDetailItem(r)}>
                      {t("orgApplication.viewDetail")}
                    </Button>
                    {r.application?.status === "pending" ? (
                      <>
                        <Popconfirm
                          title={t("orgApplication.approveConfirm")}
                          onConfirm={() => void handleApprove(r)}
                        >
                          <Button size="small" type="primary" loading={submitting}>
                            {t("orgApplication.approveBtn")}
                          </Button>
                        </Popconfirm>
                        <Button
                          size="small"
                          danger
                          onClick={() => {
                            setRejectTarget(r);
                            rejectForm.resetFields();
                          }}
                        >
                          {t("orgApplication.rejectBtn")}
                        </Button>
                      </>
                    ) : null}
                    <Popconfirm
                      title={t("orgApplication.deleteConfirm")}
                      onConfirm={() => void handleDelete(r)}
                    >
                      <Button size="small" danger loading={submitting}>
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
          rowKey="user_id"
          loading={loading}
          dataSource={items}
          scroll={{ x: 960 }}
          pagination={{ pageSize: 20 }}
          columns={[
            {
              title: t("orgApplication.applicantCol"),
              width: 210,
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
              title: t("orgApplication.orgInfoCol"),
              width: 200,
              render: (_, r) => (
                <div>
                  <Typography.Text strong>
                    {r.application?.org_name || "-"}
                  </Typography.Text>
                  <div>
                    <Tag style={{ marginTop: 4 }}>
                      {entityTypeLabel(r.application?.entity_type)}
                    </Tag>
                  </div>
                </div>
              ),
            },
            {
              title: t("orgApplication.contactCol"),
              width: 180,
              render: (_, r) => (
                <div>
                  <div>{r.application?.contact_name || "-"}</div>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {r.application?.contact_info || "-"}
                  </Typography.Text>
                </div>
              ),
            },
            {
              title: t("orgApplication.statusCol"),
              width: 110,
              render: (_, r) => statusTag(r.application?.status),
            },
            {
              title: t("orgApplication.submittedAtCol"),
              width: 170,
              render: (_, r) =>
                r.application?.submitted_at
                  ? new Date(r.application.submitted_at).toLocaleString()
                  : "-",
            },
            {
              title: t("orgWorkspace.actionsColumn"),
              fixed: "right",
              width: 320,
              render: (_, r) => (
                <Space size={8}>
                  <Button onClick={() => setDetailItem(r)}>
                    {t("orgApplication.viewDetail")}
                  </Button>
                  {r.application?.status === "pending" ? (
                    <>
                      <Popconfirm
                        title={t("orgApplication.approveConfirm")}
                        onConfirm={() => void handleApprove(r)}
                      >
                        <Button type="primary" loading={submitting}>
                          {t("orgApplication.approveBtn")}
                        </Button>
                      </Popconfirm>
                      <Button
                        danger
                        onClick={() => {
                          setRejectTarget(r);
                          rejectForm.resetFields();
                        }}
                      >
                        {t("orgApplication.rejectBtn")}
                      </Button>
                    </>
                  ) : null}
                  <Popconfirm
                    title={t("orgApplication.deleteConfirm")}
                    onConfirm={() => void handleDelete(r)}
                  >
                    <Button danger loading={submitting}>
                      {t("orgWorkspace.delete")}
                    </Button>
                  </Popconfirm>
                </Space>
              ),
            },
          ]}
        />
      )}

      <Drawer
        open={Boolean(detailItem)}
        title={t("orgApplication.detailDrawerTitle")}
        placement="right"
        width={isMobile ? "100%" : 540}
        onClose={() => setDetailItem(null)}
      >
        {detailItem ? (
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label={t("orgApplication.applicantCol")}>
              {detailItem.display_name
                ? `${detailItem.display_name} (${detailItem.email})`
                : detailItem.email}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.orgName")}>
              {detailItem.application.org_name}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.entityType")}>
              {entityTypeLabel(detailItem.application.entity_type)}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.contactName")}>
              {detailItem.application.contact_name}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.contactInfo")}>
              {detailItem.application.contact_info}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.purpose")}>
              <div style={{ whiteSpace: "pre-wrap" }}>
                {detailItem.application.purpose}
              </div>
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.materialNote")}>
              <div style={{ whiteSpace: "pre-wrap" }}>
                {detailItem.application.material_note || "-"}
              </div>
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.attachmentsLabel")}>
              {(detailItem.application.attachments || []).length > 0 ? (
                <Space direction="vertical" size={8} style={{ width: "100%" }}>
                  {(detailItem.application.attachments || []).map((att) => (
                    <div
                      key={att.id}
                      style={{
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "space-between",
                        flexWrap: "wrap",
                        gap: 8,
                      }}
                    >
                      <Space size={6} style={{ minWidth: 0 }}>
                        <FileOutlined />
                        <Typography.Text ellipsis style={{ maxWidth: isMobile ? 180 : 260 }}>
                          {att.name}
                        </Typography.Text>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {(att.size / 1024).toFixed(1)} KB
                        </Typography.Text>
                      </Space>
                      <Button
                        size="small"
                        icon={<DownloadOutlined />}
                        loading={downloadingId === att.id}
                        onClick={() =>
                          void handleDownloadAttachment(att.id, att.name)
                        }
                      >
                        {t("orgApplication.downloadAttachment")}
                      </Button>
                    </div>
                  ))}
                </Space>
              ) : (
                <Typography.Text type="secondary">
                  {t("orgApplication.noAttachments")}
                </Typography.Text>
              )}
            </Descriptions.Item>
            <Descriptions.Item label={t("orgApplication.statusCol")}>
              {statusTag(detailItem.application.status)}
            </Descriptions.Item>
            {detailItem.application.review_comment ? (
              <Descriptions.Item label={t("orgApplication.rejectReasonLabel")}>
                {detailItem.application.review_comment}
              </Descriptions.Item>
            ) : null}
          </Descriptions>
        ) : null}
      </Drawer>

      <Modal
        open={Boolean(rejectTarget)}
        title={t("orgApplication.rejectModalTitle")}
        width={isMobile ? "calc(100vw - 24px)" : 480}
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => setRejectTarget(null)}
        onOk={() => rejectForm.submit()}
      >
        <Form
          form={rejectForm}
          layout="vertical"
          onFinish={(v) => void handleReject(v)}
        >
          <Form.Item
            name="comment"
            label={t("orgApplication.rejectReasonLabel")}
            rules={[{ required: true }]}
          >
            <Input.TextArea
              rows={3}
              placeholder={t("orgApplication.rejectReasonPlaceholder")}
            />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
