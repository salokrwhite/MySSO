import {
  DeleteOutlined,
  FileOutlined,
  UploadOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Typography,
  Upload,
  message,
} from "antd";
import type { FormInstance, UploadProps } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type { OrgCreationAttachment } from "../../../identitySession";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";

const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024;
const MAX_ATTACHMENTS = 3;
const ALLOWED_MIME_TYPES = new Set([
  "application/pdf",
  "image/png",
  "image/jpeg",
  "image/webp",
  "application/zip",
  "application/x-zip-compressed",
  "application/vnd.rar",
  "application/x-rar-compressed",
  "application/x-7z-compressed",
]);
const ALLOWED_EXTENSIONS = new Set([
  ".pdf",
  ".png",
  ".jpg",
  ".jpeg",
  ".webp",
  ".zip",
  ".rar",
  ".7z",
]);

export type OrgCreationApplicationFormValues = {
  org_name: string;
  entity_type: string;
  contact_name: string;
  contact_info: string;
  purpose: string;
  material_note: string;
};

type OrgCreationApplicationPanelProps = {
  open: boolean;
  submitting: boolean;
  form: FormInstance<OrgCreationApplicationFormValues>;
  attachments: OrgCreationAttachment[];
  onAttachmentsChange: (next: OrgCreationAttachment[]) => void;
  onCancel: () => void;
  onSubmit: (values: OrgCreationApplicationFormValues) => void;
};

function formatBytes(size: number) {
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / (1024 * 1024)).toFixed(2)} MB`;
}

function hasAllowedExtension(filename: string) {
  const lower = filename.trim().toLowerCase();
  for (const ext of ALLOWED_EXTENSIONS) {
    if (lower.endsWith(ext)) {
      return true;
    }
  }
  return false;
}

export function OrgCreationApplicationPanel({
  open,
  submitting,
  form,
  attachments,
  onAttachmentsChange,
  onCancel,
  onSubmit,
}: OrgCreationApplicationPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [uploading, setUploading] = useState(false);

  const handleCustomUpload: UploadProps["customRequest"] = async (options) => {
    const file = options.file as File;
    if (attachments.length >= MAX_ATTACHMENTS) {
      messageApi.error(t("orgApplication.attachmentLimitClient"));
      options.onError?.(new Error("limit"));
      return;
    }
    if (file.size > MAX_ATTACHMENT_BYTES) {
      messageApi.error(t("orgApplication.attachmentTooLargeClient"));
      options.onError?.(new Error("too large"));
      return;
    }
    const typeOk =
      (file.type && ALLOWED_MIME_TYPES.has(file.type.toLowerCase())) ||
      hasAllowedExtension(file.name);
    if (!typeOk) {
      messageApi.error(t("orgApplication.attachmentTypeClient"));
      options.onError?.(new Error("unsupported type"));
      return;
    }

    setUploading(true);
    try {
      const formData = new FormData();
      formData.append("file", file);
      const res = await api<{ attachment: OrgCreationAttachment }>(
        "/me/org-creation-application/attachments",
        {
          method: "POST",
          timeout_ms: 30000,
          body: formData,
        },
      );
      if (res.attachment) {
        onAttachmentsChange(
          [...attachments, res.attachment].slice(0, MAX_ATTACHMENTS),
        );
        messageApi.success(t("orgApplication.attachmentUploaded"));
      }
      options.onSuccess?.(res);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("orgApplication.attachmentUploadFailed")),
      );
      options.onError?.(err instanceof Error ? err : new Error("upload failed"));
    } finally {
      setUploading(false);
    }
  };

  return (
    <>
      {contextHolder}
      <Modal
        open={open}
        title={t("orgApplication.modalTitle")}
        width={600}
        destroyOnHidden
        confirmLoading={submitting}
        okText={t("orgApplication.submitBtn")}
        cancelText={t("common.cancel")}
        okButtonProps={{ disabled: uploading }}
        cancelButtonProps={{ disabled: submitting || uploading }}
        onCancel={onCancel}
        onOk={() => form.submit()}
      >
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          message={t("orgApplication.modalHint")}
        />
        <Form
          form={form}
          layout="vertical"
          initialValues={{ entity_type: "company" }}
          onFinish={onSubmit}
        >
          <Form.Item
            name="org_name"
            label={t("orgApplication.orgName")}
            rules={[{ required: true }]}
          >
            <Input placeholder={t("orgApplication.orgNamePlaceholder")} />
          </Form.Item>
          <Form.Item
            name="entity_type"
            label={t("orgApplication.entityType")}
            rules={[{ required: true }]}
          >
            <Select
              options={[
                { value: "company", label: t("orgApplication.entityCompany") },
                { value: "studio", label: t("orgApplication.entityStudio") },
                { value: "community", label: t("orgApplication.entityCommunity") },
                { value: "individual", label: t("orgApplication.entityIndividual") },
              ]}
            />
          </Form.Item>
          <Form.Item
            name="contact_name"
            label={t("orgApplication.contactName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="contact_info"
            label={t("orgApplication.contactInfo")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="purpose"
            label={t("orgApplication.purpose")}
            rules={[{ required: true }]}
          >
            <Input.TextArea
              rows={3}
              placeholder={t("orgApplication.purposePlaceholder")}
            />
          </Form.Item>
          <Form.Item
            name="material_note"
            label={t("orgApplication.materialNote")}
            rules={[{ required: attachments.length === 0 }]}
          >
            <Input.TextArea
              rows={3}
              placeholder={t("orgApplication.materialPlaceholder")}
            />
          </Form.Item>
          <Form.Item
            label={t("orgApplication.attachmentsLabel")}
            extra={t("orgApplication.attachmentsHint")}
          >
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Upload
                showUploadList={false}
                multiple={false}
                accept=".pdf,.png,.jpg,.jpeg,.webp,.zip,.rar,.7z,application/pdf,image/png,image/jpeg,image/webp,application/zip,application/vnd.rar,application/x-7z-compressed"
                disabled={uploading || submitting || attachments.length >= MAX_ATTACHMENTS}
                beforeUpload={(file) => {
                  if (attachments.length >= MAX_ATTACHMENTS) {
                    messageApi.error(t("orgApplication.attachmentLimitClient"));
                    return Upload.LIST_IGNORE;
                  }
                  if (file.size > MAX_ATTACHMENT_BYTES) {
                    messageApi.error(t("orgApplication.attachmentTooLargeClient"));
                    return Upload.LIST_IGNORE;
                  }
                  const typeOk =
                    (file.type && ALLOWED_MIME_TYPES.has(file.type.toLowerCase())) ||
                    hasAllowedExtension(file.name);
                  if (!typeOk) {
                    messageApi.error(t("orgApplication.attachmentTypeClient"));
                    return Upload.LIST_IGNORE;
                  }
                  return true;
                }}
                customRequest={handleCustomUpload}
              >
                <Button
                  icon={<UploadOutlined />}
                  loading={uploading}
                  disabled={submitting || attachments.length >= MAX_ATTACHMENTS}
                >
                  {t("orgApplication.uploadAttachmentBtn")} ({attachments.length}/{MAX_ATTACHMENTS})
                </Button>
              </Upload>

              {attachments.length > 0 ? (
                <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                  {attachments.map((item) => (
                    <div
                      key={item.id}
                      style={{
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "space-between",
                        gap: 12,
                        padding: "8px 12px",
                        borderRadius: 8,
                        border: "1px solid #e5e7eb",
                        background: "#fafafa",
                      }}
                    >
                      <Space size={8} style={{ minWidth: 0 }}>
                        <FileOutlined />
                        <Typography.Text ellipsis style={{ maxWidth: 320 }}>
                          {item.name}
                        </Typography.Text>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {formatBytes(item.size)}
                        </Typography.Text>
                      </Space>
                      <Button
                        type="text"
                        danger
                        size="small"
                        icon={<DeleteOutlined />}
                        disabled={submitting}
                        onClick={() =>
                          onAttachmentsChange(
                            attachments.filter((a) => a.id !== item.id),
                          )
                        }
                      />
                    </div>
                  ))}
                </div>
              ) : null}
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
