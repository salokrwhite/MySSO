import { UploadOutlined } from "@ant-design/icons";
import { Avatar, Button, Card, DatePicker, Descriptions, Drawer, Empty, Form, Grid, Input, List, Modal, Select, Space, Spin, Switch, Tag, Timeline, Typography, Upload, message } from "antd";
import type { Dayjs } from "dayjs";
import dayjs from "dayjs";
import { useMemo, useState } from "react";
import type { AppItem, AuditLog, ScopeDefinition } from "../../types";
import { useAdminI18n } from "../../i18n";
import { BatchActions } from "./BatchActions";
import {
  AppTable,
  getAdminAppStatusColor,
  getAdminAppStatusText,
} from "./AppTable";
import { AppAccessControlModal } from "./AppAccessControlModal";
import { SharedAppPermissionCenterDrawer } from "../../../../components/apps/SharedAppPermissionCenterDrawer";
import { SharedAppToolbar } from "../../../../components/apps/SharedAppToolbar";
import { getPreferredBackendOrigin } from "../../../../api/client";
import { formatDateTime } from "../../../../utils/dateTime";
import { convertImageToSquareWebp } from "../../../../utils/imageUpload";
import { resolveSafeImageURL } from "../../../../utils/safeRedirect";
import { formatDetailFieldLabel } from "../../utils/logFormat";
import { deleteAdminAppAuditLogs, uploadAdminAppIcon } from "../../services/adminApi";
import { DeveloperSecretRevealModal } from "../../../developer/components/common/DeveloperSecretRevealModal";

type AppReviewProps = {
  apps: AppItem[];
  appsTotal: number;
  currentPage: number;
  pageSize: number;
  statusFilter: string;
  ownerTypeFilter: string;
  nameKeyword: string;
  scopes: ScopeDefinition[];
  selectedAppIds: string[];
  setSelectedAppIds: (value: string[]) => void;
  deletingApps: boolean;
  refreshing: boolean;
  onPageChange: (page: number, pageSize: number) => void;
  onStatusFilterChange: (value: string) => void;
  onOwnerTypeFilterChange: (value: string) => void;
  onNameKeywordChange: (value: string) => void;
  onLoadHistory: (appID: string) => Promise<AuditLog[]>;
  onCreate: (
    values: {
      name: string;
      icon_url?: string;
      description?: string;
      redirect_uris: string[];
      post_logout_redirect_uris?: string[];
      frontchannel_logout_uri?: string;
      allow_get_session_logout?: boolean;
      scopes: string[];
    }
  ) => void | Promise<void>;
  onReview: (id: string, approved: boolean, comment?: string) => void | Promise<void>;
  onUpdate: (
    id: string,
    values: {
      name: string;
      icon_url?: string;
      description?: string;
      redirect_uris: string[];
      post_logout_redirect_uris?: string[];
      frontchannel_logout_uri?: string;
      allow_get_session_logout?: boolean;
      scopes: string[];
    }
  ) => void | Promise<void>;
  onResetSecret: (id: string) => Promise<AppItem | undefined>;
  onSetDisabled: (id: string, disabled: boolean) => void | Promise<void>;
  onDelete: (id: string) => void | Promise<void>;
  onRefresh: () => void;
  onBatchDelete: () => void;
};

export function AppReview({
  apps,
  appsTotal,
  currentPage,
  pageSize,
  statusFilter,
  ownerTypeFilter,
  nameKeyword,
  scopes,
  selectedAppIds,
  setSelectedAppIds,
  deletingApps,
  refreshing,
  onPageChange,
  onStatusFilterChange,
  onOwnerTypeFilterChange,
  onNameKeywordChange,
  onLoadHistory,
  onCreate,
  onReview,
  onUpdate,
  onResetSecret,
  onSetDisabled,
  onDelete,
  onRefresh,
  onBatchDelete
}: AppReviewProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const [form] = Form.useForm<{ comment: string }>();
  const [editForm] = Form.useForm<{
    name: string;
    icon_url?: string;
    description?: string;
    redirect_uris: string;
    post_logout_redirect_uris: string;
    frontchannel_logout_uri: string;
    allow_get_session_logout: boolean;
    scopes: string[];
  }>();
  const [rejectingAppId, setRejectingAppId] = useState<string>();
  const [creatingApp, setCreatingApp] = useState(false);
  const [detailApp, setDetailApp] = useState<AppItem>();
  const [editingApp, setEditingApp] = useState<AppItem>();
  const [accessControlApp, setAccessControlApp] = useState<AppItem>();
  const [permCenterApp, setPermCenterApp] = useState<AppItem>();
  const [revealedSecret, setRevealedSecret] = useState<{
    title: string;
    clientId: string;
    clientSecret: string;
  }>();
  const [historyApp, setHistoryApp] = useState<AppItem>();
  const [historyLogs, setHistoryLogs] = useState<AuditLog[]>([]);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [deletingHistory, setDeletingHistory] = useState(false);
  const [historyRange, setHistoryRange] = useState<[Dayjs | null, Dayjs | null] | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [uploadingIcon, setUploadingIcon] = useState(false);
  const backendOrigin = getPreferredBackendOrigin();
  const iconValue = Form.useWatch("icon_url", editForm) || "";
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  const allowedHistoryActions = useMemo(
    () =>
      new Set([
        "developer.app.create",
        "developer.app.update",
        "admin.app.create",
        "admin.app.update",
        "admin.app.create_secret",
        "admin.app.reset_secret",
        "admin.app.disable",
        "admin.app.enable",
        "admin.app.approve",
        "admin.app.reject",
        "admin.app.access_control.update",
        "admin.app.resource.upsert",
        "admin.app.resource.delete",
        "admin.app.role.upsert",
        "admin.app.role.resources.update",
        "admin.app.role.delete",
        "admin.app.role_binding.create",
        "admin.app.role_binding.delete",
      ]),
    [],
  );

  function translateDetailValue(value: unknown): unknown {
    if (Array.isArray(value)) {
      return value.map((item) => translateDetailValue(item));
    }
    if (value && typeof value === "object") {
      return Object.fromEntries(
        Object.entries(value as Record<string, unknown>).map(([key, item]) => [
          key,
          translateDetailValue(item),
        ]),
      );
    }
    if (typeof value !== "string") {
      return value;
    }
    switch (value.trim()) {
      case "审核通过":
        return t("admin.approved2");
      case "已通过":
        return t("admin.approved");
      case "已驳回":
        return t("admin.rejected");
      case "待审核":
        return t("admin.pendingReview");
      case "管理员审核通过":
        return t("admin.administratorApprovedApplication");
      case "管理员驳回应用":
        return t("admin.administratorRejectedApplication");
      default:
        return value;
    }
  }

  function formatHistoryFieldLabel(field: string) {
    switch (field) {
      case "name":
        return t("admin.applicationName");
      case "description":
        return t("admin.description");
      case "status":
        return t("admin.status");
      case "comment":
        return t("admin.comment");
      case "scopes":
        return t("log.field.scopes");
      case "redirect_uris":
        return t("admin.redirectUris");
      case "post_logout_redirect_uris":
        return t("admin.postLogoutRedirectUris");
      case "frontchannel_logout_uri":
        return t("admin.frontChannelLogoutUri");
      case "allow_get_session_logout":
        return t("admin.allowGetSessionLogout");
      case "icon_url":
        return t("admin.applicationIcon");
      case "client_id":
        return "Client ID";
      default:
        return formatDetailFieldLabel(field, tDynamic);
    }
  }

  function formatValue(value: unknown, field?: string) {
    if (field === "status" && typeof value === "string" && value.trim()) {
      const rawStatus = String(value);
      return getAdminAppStatusText(rawStatus, t);
    }
    const translatedValue = translateDetailValue(value);
    if (typeof translatedValue === "boolean") {
      return translatedValue ? t("admin.on") : t("admin.off");
    }
    if (Array.isArray(value)) {
      return Array.isArray(translatedValue)
        ? translatedValue.join(", ") || "-"
        : "-";
    }
    if (
      translatedValue === null ||
      translatedValue === undefined ||
      translatedValue === ""
    ) {
      return "-";
    }
    return String(translatedValue);
  }

  function isEmptyDetailValue(value: unknown) {
    if (value === null || value === undefined || value === "") {
      return true;
    }
    if (Array.isArray(value) && value.length === 0) {
      return true;
    }
    return false;
  }

  function renderDetailValue(field: string, value: unknown) {
    if (field === "status" && typeof value === "string" && value.trim()) {
      const rawStatus = String(value);
      return (
        <Tag color={getAdminAppStatusColor(rawStatus)}>
          {getAdminAppStatusText(rawStatus, t)}
        </Tag>
      );
    }
    const translated = translateDetailValue(value);
    if (typeof translated === "boolean") {
      return <Tag color={translated ? "green" : "default"}>{translated ? t("admin.on") : t("admin.off")}</Tag>;
    }
    if (field === "scopes" && Array.isArray(translated)) {
      return (
        <Space wrap size={[4, 4]}>
          {translated.map((scope) => (
            <Tag key={String(scope)}>{String(scope)}</Tag>
          ))}
        </Space>
      );
    }
    if (Array.isArray(translated)) {
      return (
        <Space direction="vertical" size={2}>
          {translated.map((item, idx) => (
            <Typography.Text key={`${field}-${idx}`} style={{ wordBreak: "break-all" }}>
              {String(item)}
            </Typography.Text>
          ))}
        </Space>
      );
    }
    return (
      <Typography.Text style={{ wordBreak: "break-all" }}>
        {String(translated)}
      </Typography.Text>
    );
  }

  function formatAction(action: string) {
    switch (action) {
      case "developer.app.create":
        return t("admin.developerCreatedApplication");
      case "developer.app.update":
        return t("admin.developerUpdatedApplication");
      case "admin.app.update":
        return t("admin.administratorEditedApplication");
      case "admin.app.create":
        return t("admin.adminCreatedApplication");
      case "admin.app.create_secret":
        return t("admin.adminCreatedSecret");
      case "admin.app.reset_secret":
        return t("admin.adminResetSecret");
      case "admin.app.disable":
        return t("admin.adminDisabledApplication");
      case "admin.app.enable":
        return t("admin.adminEnabledApplication");
      case "admin.app.approve":
        return t("admin.administratorApprovedApplication");
      case "admin.app.reject":
        return t("admin.administratorRejectedApplication");
      default:
        return action;
    }
  }

  async function handleRejectSubmit() {
    const values = await form.validateFields();
    if (!rejectingAppId) {
      return;
    }

    setSubmitting(true);
    try {
      await onReview(rejectingAppId, false, values.comment);
      form.resetFields();
      setRejectingAppId(undefined);
    } finally {
      setSubmitting(false);
    }
  }

  async function handleEditSubmit() {
    if ((!editingApp && !creatingApp) || uploadingIcon) {
      return;
    }
    const values = await editForm.validateFields();
    const payload = {
      name: values.name.trim(),
      icon_url: values.icon_url?.trim() || "",
      description: values.description?.trim() || "",
      redirect_uris: values.redirect_uris
        .split("\n")
        .map((item) => item.trim())
        .filter(Boolean),
      post_logout_redirect_uris: values.post_logout_redirect_uris
        .split("\n")
        .map((item) => item.trim())
        .filter(Boolean),
      frontchannel_logout_uri: values.frontchannel_logout_uri?.trim() || "",
      allow_get_session_logout: Boolean(values.allow_get_session_logout),
      scopes: values.scopes || []
    };
    setSubmitting(true);
    try {
      if (creatingApp) {
        await onCreate(payload);
      } else if (editingApp) {
        await onUpdate(editingApp.id, payload);
      }
      editForm.resetFields();
      setEditingApp(undefined);
      setCreatingApp(false);
    } finally {
      setSubmitting(false);
    }
  }

  function openCreateDrawer() {
    editForm.setFieldsValue({
      name: "",
      icon_url: "",
      description: "",
      redirect_uris: "",
      post_logout_redirect_uris: "",
      frontchannel_logout_uri: "",
      allow_get_session_logout: false,
      scopes: ["openid", "profile", "email"].filter((key) => scopes.some((scope) => scope.key === key && scope.enabled))
    });
    setCreatingApp(true);
  }

  async function handleResetSecret(app: AppItem) {
    const actionText = app.has_client_secret ? t("admin.resetSecret") : t("admin.createSecret");
    Modal.confirm({
      title: t("admin.confirm2", { action: actionText }),
      content: t("admin.theNewSecretWillOnly"),
      okText: actionText,
      cancelText: t("admin.cancel"),
      onOk: async () => {
        const result = await onResetSecret(app.id);
        if (!result?.client_secret) {
          message.warning(t("admin.backendDidNotReturnA"));
          return;
        }
        setRevealedSecret({
          title: app.has_client_secret ? t("admin.secretUpdated") : t("admin.secretCreated"),
          clientId: result.client_id,
          clientSecret: result.client_secret,
        });
      },
    });
  }

  async function handleIconUpload(file: File) {
    setUploadingIcon(true);
    try {
      const dataUrl = await convertImageToSquareWebp(file, 64);
      const iconUrl = await uploadAdminAppIcon(dataUrl);
      editForm.setFieldValue("icon_url", iconUrl);
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("admin.failedToUploadApplicationIcon"));
    } finally {
      setUploadingIcon(false);
    }
    return false;
  }

  async function openHistory(app: AppItem) {
    setHistoryApp(app);
    setHistoryLogs([]);
    setLoadingHistory(true);
    try {
      const nextLogs = await onLoadHistory(app.id);
      setHistoryLogs(nextLogs.filter((log) => allowedHistoryActions.has(log.action)));
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("admin.failedToLoadOperationHistory"));
    } finally {
      setLoadingHistory(false);
    }
  }

  async function refreshHistory(app: AppItem) {
    setLoadingHistory(true);
    try {
      const nextLogs = await onLoadHistory(app.id);
      setHistoryLogs(nextLogs.filter((log) => allowedHistoryActions.has(log.action)));
    } finally {
      setLoadingHistory(false);
    }
  }

  async function handleDeleteHistoryRange() {
    if (!historyApp) {
      return;
    }
    if (!historyRange || !historyRange[0] || !historyRange[1]) {
      message.warning(t("admin.pleaseSelectADeletionTime"));
      return;
    }
    setDeletingHistory(true);
    try {
      const result = await deleteAdminAppAuditLogs(historyApp.id, {
        start_at: historyRange[0].startOf("day").toISOString(),
        end_at: historyRange[1].endOf("day").toISOString(),
      });
      message.success(t("admin.deletedOperationLogsWithinThe"));
      if (result.deleted === 0) {
        message.info(t("admin.noMatchingOperationLogs"));
      }
      await refreshHistory(historyApp);
    } catch (err) {
      message.error(err instanceof Error ? err.message : t("admin.failedToDeleteOperationHistory"));
    } finally {
      setDeletingHistory(false);
    }
  }

  function renderUriList(values?: string[]) {
    if (!values || values.length === 0) {
      return "-";
    }
    return (
      <Space direction="vertical" size={4} style={{ width: "100%" }}>
        {values.map((value) => (
          <Typography.Text
            key={value}
            copyable={{ text: value }}
            style={{ wordBreak: "break-all" }}
          >
            {value}
          </Typography.Text>
        ))}
      </Space>
    );
  }

  return (
    <>
      <DeveloperSecretRevealModal
        open={Boolean(revealedSecret)}
        title={revealedSecret?.title || ""}
        clientId={revealedSecret?.clientId || ""}
        clientSecret={revealedSecret?.clientSecret || ""}
        onClose={() => setRevealedSecret(undefined)}
      />

      <Card
        title={t("admin.applicationManagement")}
        styles={{ body: { padding: isMobile ? 16 : 24 } }}
      >
        <SharedAppToolbar
          isMobile={isMobile}
          statusValue={statusFilter}
          onStatusChange={onStatusFilterChange}
          statusOptions={[
            { label: t("admin.allStatuses"), value: "all" },
            { label: t("admin.pendingReview"), value: "pending_review" },
            { label: t("admin.approved"), value: "approved" },
            { label: t("admin.rejected"), value: "rejected" },
            { label: t("admin.disabled5"), value: "disabled" },
          ]}
          categoryValue={ownerTypeFilter}
          onCategoryChange={onOwnerTypeFilterChange}
          categoryOptions={[
            { label: t("admin.appCategoryAll"), value: "all" },
            { label: t("admin.appCategoryOrg"), value: "org" },
            { label: t("admin.appCategoryPersonal"), value: "personal" },
          ]}
          searchValue={nameKeyword}
          onSearchChange={onNameKeywordChange}
          searchPlaceholder={t("admin.searchByApplicationName")}
          extraActions={
            <BatchActions
              selectedCount={selectedAppIds.length}
              loading={deletingApps}
              refreshing={refreshing}
              isMobile={isMobile}
              onCreate={openCreateDrawer}
              onRefresh={onRefresh}
              onDelete={onBatchDelete}
            />
          }
        />
        <AppTable
          apps={apps}
          total={appsTotal}
          currentPage={currentPage}
          pageSize={pageSize}
          selectedAppIds={selectedAppIds}
          setSelectedAppIds={setSelectedAppIds}
          loading={refreshing}
          onPageChange={onPageChange}
          onDetail={(app) => setDetailApp(app)}
          onEdit={(app) => {
            editForm.setFieldsValue({
              name: app.name,
              icon_url: app.icon_url || "",
              description: app.description || "",
              redirect_uris: (app.redirect_uris || []).join("\n"),
              post_logout_redirect_uris: (app.post_logout_redirect_uris || []).join("\n"),
              frontchannel_logout_uri: app.frontchannel_logout_uri || "",
              allow_get_session_logout: Boolean(app.allow_get_session_logout),
              scopes: app.scopes || []
            });
            setEditingApp(app);
          }}
          onAccessControl={(app) => setAccessControlApp(app)}
          onPermissionCenter={(app) => setPermCenterApp(app)}
          onHistory={(app) => void openHistory(app)}
          onResetSecret={(app) => void handleResetSecret(app)}
          onSetDisabled={(app, disabled) => {
            Modal.confirm({
              title: disabled ? t("admin.confirmDisablingThisApplication") : t("admin.confirmEnablingThisApplication"),
              content: disabled
                ? t("admin.onceDisabledThisApplicationCan")
                : t("admin.onceEnabledThisApplicationWill"),
              okText: disabled ? t("admin.confirmDisable") : t("admin.confirmEnable"),
              cancelText: t("admin.cancel"),
              okButtonProps: { danger: disabled },
              onOk: () => onSetDisabled(app.id, disabled),
            });
          }}
          onDelete={(app) => {
            Modal.confirm({
              title: t("admin.deleteThisApplication"),
              content: t("admin.applicationWillBePermanentlyDeleted", {
                name: app.name,
              }),
              okText: t("admin.confirmDelete"),
              cancelText: t("admin.cancel"),
              okButtonProps: { danger: true },
              onOk: () => onDelete(app.id)
            });
          }}
          onReview={(id, approved) => {
            if (approved) {
              void onReview(id, true, t("admin.approved2"));
              return;
            }
            form.setFieldsValue({ comment: "" });
            setRejectingAppId(id);
          }}
        />
      </Card>

      <AppAccessControlModal
        app={accessControlApp}
        onClose={() => setAccessControlApp(undefined)}
        onSaved={onRefresh}
      />

      <SharedAppPermissionCenterDrawer
        open={Boolean(permCenterApp)}
        appName={permCenterApp?.name || ""}
        apiBase={
          permCenterApp
            ? `/admin/apps/${encodeURIComponent(permCenterApp.id)}`
            : ""
        }
        orgId={permCenterApp?.org_id || undefined}
        canWrite
        onClose={() => setPermCenterApp(undefined)}
      />

      <Modal
        title={t("admin.enterRejectionComment")}
        open={Boolean(rejectingAppId)}
        width={isMobile ? "calc(100vw - 24px)" : 520}
        okText={t("admin.confirmRejection")}
        cancelText={t("admin.cancel")}
        okButtonProps={{ danger: true }}
        confirmLoading={submitting}
        onOk={() => void handleRejectSubmit()}
        onCancel={() => {
          if (submitting) {
            return;
          }
          form.resetFields();
          setRejectingAppId(undefined);
        }}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            label={t("admin.rejectionComment")}
            name="comment"
            rules={[{ required: true, whitespace: true, message: t("admin.pleaseEnterARejectionComment") }]}
          >
            <Input.TextArea rows={4} placeholder={t("admin.enterTheRejectionReasonFor")} maxLength={200} showCount />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title={creatingApp ? t("admin.createApplication") : t("admin.editApplication")}
        open={creatingApp || Boolean(editingApp)}
        width={isMobile ? "100vw" : 560}
        placement="right"
        destroyOnHidden
        maskClosable={!submitting}
        onClose={() => {
          if (submitting) {
            return;
          }
          editForm.resetFields();
          setEditingApp(undefined);
          setCreatingApp(false);
        }}
        footer={
          <Space style={{ width: "100%", justifyContent: "flex-end" }}>
            <Button
              disabled={submitting}
              onClick={() => {
                editForm.resetFields();
                setEditingApp(undefined);
                setCreatingApp(false);
              }}
            >
              {t("admin.cancel")}
            </Button>
            <Button
              type="primary"
              loading={submitting}
              disabled={uploadingIcon}
              onClick={() => void handleEditSubmit()}
            >
              {creatingApp ? t("admin.create") : t("admin.save")}
            </Button>
          </Space>
        }
      >
        <Form form={editForm} layout="vertical">
          <Form.Item label={t("admin.applicationName")} name="name" rules={[{ required: true, whitespace: true, message: t("admin.pleaseEnterTheApplicationName") }]}>
            <Input />
          </Form.Item>
          <Form.Item label={t("admin.applicationIcon")} name="icon_url">
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Space size={12} align="center">
              <Avatar
                shape="square"
                size={64}
                src={iconValue ? resolveSafeImageURL(iconValue, backendOrigin) || undefined : undefined}
                style={{
                  borderRadius: 16,
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                  background: "#f8fafc",
                  color: "#94a3b8"
                }}
              >
                {!iconValue ? "ICON" : null}
              </Avatar>
                <Space direction="vertical" size={4}>
                  <Upload
                    accept="image/*"
                    showUploadList={false}
                    beforeUpload={(file) => {
                      void handleIconUpload(file);
                      return false;
                    }}
                  >
                    <Button icon={<UploadOutlined />} loading={uploadingIcon}>
                      {t("admin.uploadIcon")}
                    </Button>
                  </Upload>
                  <Typography.Text type="secondary">
                    {t("admin.theImageWillBeCentered")}
                  </Typography.Text>
                </Space>
              </Space>
              {iconValue ? (
                <Button type="link" style={{ paddingInline: 0 }} onClick={() => editForm.setFieldValue("icon_url", "")}>
                  {t("admin.clearIcon")}
                </Button>
              ) : null}
            </Space>
          </Form.Item>
          <Form.Item label={t("admin.description")} name="description">
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item
            label={t("admin.redirectUrisOnePerLine")}
            name="redirect_uris"
            rules={[{ required: true, whitespace: true, message: t("admin.pleaseProvideAtLeastOne") }]}
          >
            <Input.TextArea rows={4} />
          </Form.Item>
          <Form.Item
            label={t("admin.postLogoutRedirectUrisOne")}
            name="post_logout_redirect_uris"
            extra={t("admin.postLogoutRedirectUrisHint")}
          >
            <Input.TextArea rows={3} placeholder="https://app.example.com/" />
          </Form.Item>
          <Form.Item
            label={t("admin.frontChannelLogoutUri")}
            name="frontchannel_logout_uri"
            extra={t("admin.frontChannelLogoutUriHint")}
          >
            <Input placeholder="https://app.example.com/frontchannel-logout" />
          </Form.Item>
          <Form.Item
            label={t("admin.allowGetSessionLogout")}
            name="allow_get_session_logout"
            valuePropName="checked"
            extra={t("admin.whenEnabledRegisteredAppsMay")}
          >
            <Switch />
          </Form.Item>
          <Form.Item label="Scopes" name="scopes" rules={[{ required: true, type: "array", min: 1, message: t("admin.pleaseSelectAtLeastOne") }]}>
            <Select
              mode="multiple"
              optionFilterProp="label"
              options={scopes.map((scope) => ({
                value: scope.key,
                label: `${scope.display_name} (${scope.key})`,
                disabled: !scope.enabled
              }))}
            />
          </Form.Item>
        </Form>
      </Drawer>

      <Drawer
        title={detailApp ? t("admin.applicationDetails", { name: detailApp.name }) : t("admin.applicationDetails2")}
        open={Boolean(detailApp)}
        width={isMobile ? "100vw" : 640}
        placement="right"
        destroyOnHidden
        onClose={() => setDetailApp(undefined)}
      >
        {detailApp ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label={t("admin.applicationName")}>{detailApp.name}</Descriptions.Item>
              <Descriptions.Item label="Client ID">
                <Typography.Text copyable={{ text: detailApp.client_id }}>
                  {detailApp.client_id}
                </Typography.Text>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.description")}>{detailApp.description || "-"}</Descriptions.Item>
              <Descriptions.Item label={t("admin.currentStatus")}>
                <Tag color={getAdminAppStatusColor(detailApp.status)}>{getAdminAppStatusText(detailApp.status, t)}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.owner")}>
                {detailApp.admin_created ? t("admin.createdByAdmin") : t("admin.submittedByDeveloper")}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.secretStatus")}>
                {detailApp.has_client_secret ? t("admin.created") : t("admin.notCreated")}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.comment")}>{detailApp.review_comment || "-"}</Descriptions.Item>
              <Descriptions.Item label={t("admin.redirectUris")}>
                {renderUriList(detailApp.redirect_uris)}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.postLogoutRedirectUris")}>
                {renderUriList(detailApp.post_logout_redirect_uris)}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.frontChannelLogoutUri")}>
                {detailApp.frontchannel_logout_uri ? (
                  <Typography.Text
                    copyable={{ text: detailApp.frontchannel_logout_uri }}
                    style={{ wordBreak: "break-all" }}
                  >
                    {detailApp.frontchannel_logout_uri}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item label={t("admin.allowGetSessionLogout")}>
                {detailApp.allow_get_session_logout ? t("admin.enabled4") : t("admin.off")}
              </Descriptions.Item>
              <Descriptions.Item label="Scopes">
                {detailApp.scopes && detailApp.scopes.length > 0 ? (
                  <Space wrap>
                    {detailApp.scopes.map((scope) => (
                      <Tag key={scope}>{scope}</Tag>
                    ))}
                  </Space>
                ) : "-"}
              </Descriptions.Item>
            </Descriptions>
          </Space>
        ) : null}
      </Drawer>

      <Drawer
        title={historyApp ? t("admin.operationHistory2", { name: historyApp.name }) : t("admin.operationHistory")}
        open={Boolean(historyApp)}
        width={isMobile ? "100vw" : 760}
        placement="right"
        destroyOnHidden
        onClose={() => {
          setHistoryApp(undefined);
          setHistoryLogs([]);
          setHistoryRange(null);
        }}
      >
        {historyApp ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label={t("admin.applicationName")}>{historyApp.name}</Descriptions.Item>
              <Descriptions.Item label="Client ID">{historyApp.client_id}</Descriptions.Item>
              <Descriptions.Item label={t("admin.currentStatus")}>
                <Tag color={getAdminAppStatusColor(historyApp.status)}>{getAdminAppStatusText(historyApp.status, t)}</Tag>
              </Descriptions.Item>
            </Descriptions>

            <Space wrap style={{ justifyContent: "space-between", width: "100%" }}>
              <Space wrap>
                <DatePicker.RangePicker
                  showTime={false}
                  style={{ width: isMobile ? "100%" : undefined }}
                  value={historyRange}
                  onChange={(value) =>
                    setHistoryRange((value as [Dayjs | null, Dayjs | null]) ?? null)
                  }
                  presets={[
                    {
                      label: t("admin.last7Days"),
                      value: [dayjs().subtract(6, "day"), dayjs()],
                    },
                    {
                      label: t("admin.last30Days"),
                      value: [dayjs().subtract(29, "day"), dayjs()],
                    },
                  ]}
                />
                <Button
                  danger
                  loading={deletingHistory}
                  disabled={!historyRange || !historyRange[0] || !historyRange[1]}
                  onClick={() => {
                    Modal.confirm({
                      title: t("admin.confirmDeletingOperationLogsIn"),
                      content: t("admin.thisActionCannotBeUndone2"),
                      okText: t("admin.confirmDelete"),
                      cancelText: t("admin.cancel"),
                      okButtonProps: { danger: true },
                      onOk: () => handleDeleteHistoryRange(),
                    });
                  }}
                >
                  {t("admin.deleteLogsInRange")}
                </Button>
              </Space>
              <Button loading={loadingHistory} onClick={() => void refreshHistory(historyApp)}>
                {t("admin.refresh")}
              </Button>
            </Space>

            <Spin spinning={loadingHistory}>
              {historyLogs.length > 0 ? (
                <Timeline
                  items={historyLogs.map((log) => {
                const changes = Array.isArray(log.detail?.changes) ? (log.detail?.changes as Array<Record<string, unknown>>) : [];
                const detailEntries = log.detail
                  ? Object.entries(log.detail).filter(([key, val]) => key !== "changes" && !isEmptyDetailValue(val))
                  : [];
                return {
                  children: (
                    <Space direction="vertical" size={8} style={{ width: "100%" }}>
                      <Space size={8} wrap>
                        <Typography.Text strong>{formatAction(log.action)}</Typography.Text>
                        <Typography.Text type="secondary">
                          {formatDateTime(log.created_at, locale)}
                        </Typography.Text>
                      </Space>
                      {changes.length > 0 ? (
                        <List
                          size="small"
                          bordered
                          dataSource={changes}
                          renderItem={(item) => {
                            const fieldName = typeof item.field === "string" ? item.field : "";
                            return (
                              <List.Item>
                                <Space direction="vertical" size={2} style={{ width: "100%" }}>
                                  <Typography.Text strong>{formatHistoryFieldLabel(fieldName)}</Typography.Text>
                                  <Typography.Text type="secondary">{t("admin.before")} {formatValue(item.before, fieldName)}</Typography.Text>
                                  <Typography.Text>{t("admin.after")} {formatValue(item.after, fieldName)}</Typography.Text>
                                </Space>
                              </List.Item>
                            );
                          }}
                        />
                      ) : detailEntries.length > 0 ? (
                        <Descriptions bordered size="small" column={1}>
                          {detailEntries.map(([key, val]) => (
                            <Descriptions.Item key={key} label={formatHistoryFieldLabel(key)}>
                              {renderDetailValue(key, val)}
                            </Descriptions.Item>
                          ))}
                        </Descriptions>
                      ) : (
                        <Typography.Text type="secondary">{t("admin.noAdditionalDetails")}</Typography.Text>
                      )}
                    </Space>
                  )
                };
              })}
                />
              ) : (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t("admin.noOperationHistory")} />
              )}
            </Spin>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}
