import {
  CopyOutlined,
  DownloadOutlined,
  InboxOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Input,
  Select,
  Space,
  Table,
  Tag,
  TreeSelect,
  Typography,
  Upload,
  message,
} from "antd";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import {
  INVITE_CSV_TEMPLATE_FILENAME,
  INVITE_CSV_TEMPLATE_URL,
  MANAGED_CSV_TEMPLATE_FILENAME,
  MANAGED_CSV_TEMPLATE_URL,
  MAX_CSV_FILE_BYTES,
  parseInviteEmailsCsv,
  parseManagedMembersCsv,
  type ParsedManagedMemberRow,
} from "./groups/csvImport";
import type { DeptTreeSelectNode } from "./groups/deptTreeUtils";
import { orgApi } from "./services/orgApi";

type BatchResult = {
  succeeded: Array<{ email: string; id: string }>;
  failed: Array<{ row?: number; email: string; reason: string }>;
};

function escapeSpreadsheetCell(raw: string): string {
  const cleaned = String(raw || "").replace(/[\r\n]+/g, " ");
  if (/^[=+\-@\t\r]/.test(cleaned)) {
    return `'${cleaned}`;
  }
  return cleaned;
}

type BatchInviteTabProps = {
  orgId: string;
  roleOptions: Array<{ value: string; label: string }>;
  deptTreeData: DeptTreeSelectNode[];
  onCancel: () => void;
  onDone: () => Promise<void>;
};

function countDeptTreeNodes(nodes: DeptTreeSelectNode[]): number {
  let count = 0;
  for (const node of nodes) {
    count += 1;
    if (node.children && node.children.length > 0) {
      count += countDeptTreeNodes(node.children);
    }
  }
  return count;
}

export function BatchInviteTab({
  orgId,
  roleOptions,
  deptTreeData,
  onCancel,
  onDone,
}: BatchInviteTabProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [emailsText, setEmailsText] = useState("");
  const [roleId, setRoleId] = useState<string | undefined>(undefined);
  const [departmentId, setDepartmentId] = useState<string | undefined>(undefined);
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<BatchResult | null>(null);

  const parsedEmails = useMemo(() => {
    const raw = emailsText
      .split(/[\r\n,;\s]+/)
      .map((s) => s.trim().toLowerCase())
      .filter(Boolean);
    return Array.from(new Set(raw));
  }, [emailsText]);

  async function handleCsvUpload(file: File) {
    if (file.size > MAX_CSV_FILE_BYTES) {
      messageApi.warning(t("orgWorkspace.csvFileTooLarge"));
      return false;
    }
    try {
      const text = await file.text();
      const emails = parseInviteEmailsCsv(text);
      if (emails.length === 0) {
        messageApi.warning(t("orgWorkspace.batchInviteCsvEmpty"));
        return false;
      }
      if (emails.length > 500) {
        messageApi.warning(t("orgWorkspace.batchInviteLimitError"));
        return false;
      }
      setEmailsText((prev) => {
        const merged = Array.from(
          new Set([
            ...prev
              .split(/[\r\n,;\s]+/)
              .map((s) => s.trim().toLowerCase())
              .filter(Boolean),
            ...emails,
          ]),
        );
        return merged.join("\n");
      });
      setResult(null);
      messageApi.success(
        t("orgWorkspace.batchInviteCsvLoaded", { count: emails.length }),
      );
    } catch {
      messageApi.error(t("common.loadingFailed"));
    }
    return false;
  }

  async function handleSubmit() {
    if (parsedEmails.length === 0) {
      messageApi.warning(t("orgWorkspace.batchInviteEmptyHint"));
      return;
    }
    if (parsedEmails.length > 500) {
      messageApi.warning(t("orgWorkspace.batchInviteLimitError"));
      return;
    }
    setSubmitting(true);
    try {
      const res = await orgApi.batchInviteMembers(orgId, {
        emails: parsedEmails,
        role_id: roleId,
        department_id: departmentId,
      });
      setResult(res);
      if (res.succeeded.length > 0) {
        await onDone();
      }
      if (res.failed.length === 0) {
        messageApi.success(
          t("orgWorkspace.batchInviteAllSuccess", {
            count: res.succeeded.length,
          }),
        );
        setEmailsText("");
      } else {
        messageApi.warning(
          t("orgWorkspace.batchInvitePartialResult", {
            succeeded: res.succeeded.length,
            failed: res.failed.length,
          }),
        );
      }
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Space direction="vertical" size={12} style={{ width: "100%" }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: 8,
          flexWrap: "wrap",
        }}
      >
        <Typography.Text type="secondary">
          {t("orgWorkspace.batchInviteDesc")}
        </Typography.Text>
        <Space wrap>
          <Button
            size="small"
            icon={<DownloadOutlined />}
            href={INVITE_CSV_TEMPLATE_URL}
            download={INVITE_CSV_TEMPLATE_FILENAME}
          >
            {t("orgWorkspace.groupCsvDownloadTemplate")}
          </Button>
          <Upload
            accept=".csv,text/csv"
            maxCount={1}
            showUploadList={false}
            beforeUpload={(file) => handleCsvUpload(file)}
          >
            <Button size="small" icon={<InboxOutlined />}>
              {t("orgWorkspace.batchInviteUploadCsv")}
            </Button>
          </Upload>
        </Space>
      </div>

      <Input.TextArea
        rows={5}
        value={emailsText}
        onChange={(e) => {
          setEmailsText(e.target.value);
          setResult(null);
        }}
        placeholder={t("orgWorkspace.batchInvitePlaceholder")}
      />

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
          gap: 12,
        }}
      >
        <div>
          <Typography.Text style={{ display: "block", marginBottom: 4 }}>
            {t("orgWorkspace.rolesColumn")}
          </Typography.Text>
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            style={{ width: "100%" }}
            value={roleId}
            onChange={setRoleId}
            options={roleOptions}
          />
        </div>
        <div>
          <Typography.Text style={{ display: "block", marginBottom: 4 }}>
            {t("orgWorkspace.departmentsColumn")}
          </Typography.Text>
          <TreeSelect
            allowClear
            showSearch
            treeNodeFilterProp="title"
            treeDefaultExpandAll={countDeptTreeNodes(deptTreeData) <= 50}
            style={{ width: "100%" }}
            value={departmentId}
            onChange={setDepartmentId}
            treeData={deptTreeData}
          />
        </div>
      </div>

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: 12,
        }}
      >
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
          {t("orgWorkspace.batchInviteParsedCount", {
            count: parsedEmails.length,
          })}
        </Typography.Text>
        <Space>
          <Button disabled={submitting} onClick={onCancel}>
            {t("common.cancel")}
          </Button>
          <Button
            type="primary"
            loading={submitting}
            disabled={parsedEmails.length === 0}
            onClick={() => void handleSubmit()}
          >
            {t("orgWorkspace.batchInviteSubmitBtn", {
              count: parsedEmails.length,
            })}
          </Button>
        </Space>
      </div>

      {result ? (
        <Space direction="vertical" size={8} style={{ width: "100%" }}>
          <Alert
            type={result.failed.length === 0 ? "success" : "warning"}
            showIcon
            title={t("orgWorkspace.batchInvitePartialResult", {
              succeeded: result.succeeded.length,
              failed: result.failed.length,
            })}
            action={
              result.failed.length > 0 ? (
                <Button
                  size="small"
                  icon={<CopyOutlined />}
                    onClick={() => {
                      void navigator.clipboard.writeText(
                        result.failed
                          .map((f) => escapeSpreadsheetCell(f.email))
                          .join("\n"),
                      );
                      messageApi.success(t("orgWorkspace.copied"));
                    }}
                >
                  {t("orgWorkspace.batchCopyFailedEmails")}
                </Button>
              ) : null
            }
          />
          {result.failed.length > 0 ? (
            <Table
              size="small"
              rowKey={(r) => `${r.email}-${r.row}`}
              pagination={false}
              scroll={{ y: 180 }}
              dataSource={result.failed}
              columns={[
                { title: t("profile.email"), dataIndex: "email", width: 220 },
                {
                  title: t("orgWorkspace.batchFailureReason"),
                  dataIndex: "reason",
                  render: (reason: string) =>
                    formatOrgApiError(t, new Error(reason), reason),
                },
              ]}
            />
          ) : null}
        </Space>
      ) : null}
    </Space>
  );
}

type BatchManagedImportTabProps = {
  orgId: string;
  roleOptions: Array<{ value: string; label: string }>;
  deptTreeData: DeptTreeSelectNode[];
  onDone: () => Promise<void>;
};

export function BatchManagedImportTab({
  orgId,
  roleOptions,
  deptTreeData,
  onDone,
}: BatchManagedImportTabProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [fileName, setFileName] = useState("");
  const [rows, setRows] = useState<ParsedManagedMemberRow[]>([]);
  const [defaultRoleId, setDefaultRoleId] = useState<string | undefined>(
    undefined,
  );
  const [defaultDeptIds, setDefaultDeptIds] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<BatchResult | null>(null);

  const validRows = useMemo(() => rows.filter((r) => !r.error), [rows]);
  const invalidRows = useMemo(() => rows.filter((r) => Boolean(r.error)), [rows]);

  function formatRowError(code?: string): string {
    switch (code) {
      case "invalid_email":
        return t("orgWorkspace.batchManagedErrEmail");
      case "duplicate_email":
        return t("orgWorkspace.batchManagedErrDuplicate");
      case "missing_name":
        return t("orgWorkspace.batchManagedErrName");
      case "password_too_short":
        return t("orgWorkspace.batchManagedErrPassword");
      default:
        return code || "";
    }
  }

  async function handleCsvUpload(file: File) {
    if (file.size > MAX_CSV_FILE_BYTES) {
      messageApi.warning(t("orgWorkspace.csvFileTooLarge"));
      return false;
    }
    try {
      const text = await file.text();
      const parsed = parseManagedMembersCsv(text);
      if (parsed.length === 0) {
        messageApi.warning(t("orgWorkspace.batchManagedCsvEmpty"));
        return false;
      }
      if (parsed.length > 200) {
        messageApi.warning(t("orgWorkspace.batchManagedLimitError"));
        return false;
      }
      setFileName(file.name);
      setRows(parsed);
      setResult(null);
    } catch {
      messageApi.error(t("common.loadingFailed"));
    }
    return false;
  }

  async function handleSubmit() {
    if (validRows.length === 0) return;
    setSubmitting(true);
    try {
      const res = await orgApi.batchCreateManagedMembers(orgId, {
        items: validRows.map((r) => ({
          email: r.email,
          display_name: r.display_name,
          password: r.password,
          employee_no: r.employee_no,
          title: r.title,
        })),
        default_role_id: defaultRoleId,
        default_department_ids: defaultDeptIds,
      });
      setResult(res);
      if (res.succeeded.length > 0) {
        await onDone();
      }
      // Scrub plaintext initial passwords from client state immediately after submission.
      if (res.failed.length === 0) {
        setRows([]);
        messageApi.success(
          t("orgWorkspace.batchManagedAllSuccess", {
            count: res.succeeded.length,
          }),
        );
      } else {
        const failedSet = new Set(res.failed.map((f) => f.email.toLowerCase()));
        setRows((prev) =>
          prev
            .filter((r) => failedSet.has(r.email.toLowerCase()))
            .map((r) => ({ ...r, password: "" })),
        );
        messageApi.warning(
          t("orgWorkspace.batchManagedPartialResult", {
            succeeded: res.succeeded.length,
            failed: res.failed.length,
          }),
        );
      }
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Space direction="vertical" size={14} style={{ width: "100%" }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: 12,
          flexWrap: "wrap",
        }}
      >
        <Typography.Text type="secondary">
          {t("orgWorkspace.batchManagedDesc")}
        </Typography.Text>
        <Button
          icon={<DownloadOutlined />}
          href={MANAGED_CSV_TEMPLATE_URL}
          download={MANAGED_CSV_TEMPLATE_FILENAME}
        >
          {t("orgWorkspace.groupCsvDownloadTemplate")}
        </Button>
      </div>

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
          gap: 12,
        }}
      >
        <div>
          <Typography.Text style={{ display: "block", marginBottom: 4 }}>
            {t("orgWorkspace.batchDefaultRole")}
          </Typography.Text>
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            style={{ width: "100%" }}
            value={defaultRoleId}
            onChange={setDefaultRoleId}
            options={roleOptions}
          />
        </div>
        <div>
          <Typography.Text style={{ display: "block", marginBottom: 4 }}>
            {t("orgWorkspace.batchDefaultDepartments")}
          </Typography.Text>
          <TreeSelect
            multiple
            allowClear
            showSearch
            treeNodeFilterProp="title"
            treeDefaultExpandAll={countDeptTreeNodes(deptTreeData) <= 50}
            style={{ width: "100%" }}
            value={defaultDeptIds}
            onChange={setDefaultDeptIds}
            treeData={deptTreeData}
          />
        </div>
      </div>

      <Upload.Dragger
        accept=".csv,text/csv"
        maxCount={1}
        showUploadList={false}
        disabled={submitting}
        beforeUpload={(file) => handleCsvUpload(file)}
      >
        <p className="ant-upload-drag-icon">
          <InboxOutlined />
        </p>
        <p className="ant-upload-text">
          {t("orgWorkspace.groupCsvUploadTitle")}
        </p>
        <p className="ant-upload-hint">
          {t("orgWorkspace.batchManagedUploadHint")}
        </p>
      </Upload.Dragger>

      {rows.length > 0 ? (
        <Space direction="vertical" size={10} style={{ width: "100%" }}>
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              flexWrap: "wrap",
              gap: 8,
            }}
          >
            <Space wrap>
              <Tag color="blue">{fileName}</Tag>
              <Typography.Text type="secondary">
                {t("orgWorkspace.batchManagedPreviewSummary", {
                  valid: validRows.length,
                  invalid: invalidRows.length,
                })}
              </Typography.Text>
            </Space>
            <Button
              type="primary"
              loading={submitting}
              disabled={validRows.length === 0}
              onClick={() => void handleSubmit()}
            >
              {t("orgWorkspace.batchManagedSubmitBtn", {
                count: validRows.length,
              })}
            </Button>
          </div>

          <Table<ParsedManagedMemberRow>
            size="small"
            rowKey="rowNumber"
            pagination={{ pageSize: 5, size: "small" }}
            scroll={{ x: "max-content" }}
            dataSource={rows}
            columns={[
              { title: "#", dataIndex: "rowNumber", width: 50 },
              { title: t("profile.email"), dataIndex: "email", width: 180 },
              { title: t("profile.nickname"), dataIndex: "display_name", width: 110 },
              { title: t("orgWorkspace.employeeNo"), dataIndex: "employee_no", width: 100 },
              { title: t("orgWorkspace.jobTitle"), dataIndex: "title", width: 110 },
              {
                title: t("orgWorkspace.statusColumn"),
                width: 150,
                render: (_, r) =>
                  r.error ? (
                    <Tag color="error">{formatRowError(r.error)}</Tag>
                  ) : (
                    <Tag color="success">{t("orgWorkspace.batchRowValid")}</Tag>
                  ),
              },
            ]}
          />
        </Space>
      ) : null}

      {result ? (
        <Space direction="vertical" size={8} style={{ width: "100%" }}>
          <Alert
            type={result.failed.length === 0 ? "success" : "warning"}
            showIcon
            title={t("orgWorkspace.batchManagedPartialResult", {
              succeeded: result.succeeded.length,
              failed: result.failed.length,
            })}
            action={
              result.failed.length > 0 ? (
                <Button
                  size="small"
                  icon={<CopyOutlined />}
                  onClick={() => {
                    void navigator.clipboard.writeText(
                      result.failed
                        .map(
                          (f) =>
                            `${escapeSpreadsheetCell(f.email)}\t${escapeSpreadsheetCell(f.reason)}`,
                        )
                        .join("\n"),
                    );
                    messageApi.success(t("orgWorkspace.copied"));
                  }}
                >
                  {t("orgWorkspace.batchCopyFailedEmails")}
                </Button>
              ) : null
            }
          />
          {result.failed.length > 0 ? (
            <Table
              size="small"
              rowKey={(r) => `${r.email}-${r.row}`}
              pagination={false}
              scroll={{ y: 180 }}
              dataSource={result.failed}
              columns={[
                { title: t("profile.email"), dataIndex: "email", width: 200 },
                {
                  title: t("orgWorkspace.batchFailureReason"),
                  dataIndex: "reason",
                  render: (reason: string) =>
                    formatOrgApiError(t, new Error(reason), reason),
                },
              ]}
            />
          ) : null}
        </Space>
      ) : null}
    </Space>
  );
}
