import { UploadOutlined } from "@ant-design/icons";
import {
  Avatar,
  Button,
  Descriptions,
  Drawer,
  Form,
  Input,
  Select,
  Space,
  Switch,
  Tag,
  Typography,
  Upload,
} from "antd";
import type { FormInstance } from "antd";
import { useTranslation } from "react-i18next";
import { API_BASE } from "../../api/client";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import type { AppAccessScope, OrgAppItem, OrgScopeOption } from "./orgApi";

export type OrgAppFormValues = {
  name: string;
  icon_url?: string;
  description?: string;
  redirect_uris_text: string;
  post_logout_redirect_uris_text?: string;
  frontchannel_logout_uri?: string;
  allow_get_session_logout?: boolean;
  scopes: string[];
  access_scope: AppAccessScope;
};

type OrgAppDrawersProps = {
  formOpen: boolean;
  editing: OrgAppItem | null;
  detailApp: OrgAppItem | null;
  form: FormInstance<OrgAppFormValues>;
  scopes: OrgScopeOption[];
  submitting: boolean;
  uploadingIcon: boolean;
  onCloseForm: () => void;
  onCloseDetail: () => void;
  onSubmit: (values: OrgAppFormValues) => void;
  onUploadIcon: (file: File) => Promise<void>;
  renderStatusTag: (status: string) => React.ReactNode;
};

const backendOrigin = API_BASE.replace(/\/api$/, "");

export function resolveOrgAppIconUrl(iconUrl?: string) {
  if (!iconUrl) return undefined;
  return resolveSafeImageURL(iconUrl, backendOrigin) || undefined;
}

function renderUriList(uris?: string[]) {
  if (!uris || uris.length === 0) {
    return "-";
  }
  return (
    <Space direction="vertical" size={4}>
      {uris.map((uri) => (
        <Typography.Text key={uri} code style={{ wordBreak: "break-all" }}>
          {uri}
        </Typography.Text>
      ))}
    </Space>
  );
}

export function OrgAppDrawers({
  formOpen,
  editing,
  detailApp,
  form,
  scopes,
  submitting,
  uploadingIcon,
  onCloseForm,
  onCloseDetail,
  onSubmit,
  onUploadIcon,
  renderStatusTag,
}: OrgAppDrawersProps) {
  const { t } = useTranslation();
  const iconValue = Form.useWatch("icon_url", form) || "";

  return (
    <>
      <Drawer
        open={formOpen}
        title={
          editing ? t("orgWorkspace.editApp") : t("orgWorkspace.createApp")
        }
        placement="right"
        width={560}
        styles={{ wrapper: { maxWidth: "100vw" } }}
        destroyOnHidden
        onClose={onCloseForm}
        footer={
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button disabled={submitting} onClick={onCloseForm}>
                {t("common.cancel")}
              </Button>
              <Button
                type="primary"
                loading={submitting}
                disabled={uploadingIcon}
                onClick={() => form.submit()}
              >
                {editing ? t("common.save") : t("orgWorkspace.createApp")}
              </Button>
            </Space>
          </div>
        }
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(v) => onSubmit(v)}
        >
          <Form.Item
            name="name"
            label={t("orgWorkspace.appName")}
            rules={[{ required: true, whitespace: true }]}
          >
            <Input />
          </Form.Item>

          <Form.Item name="icon_url" label={t("orgWorkspace.appIcon")}>
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Space size={12} align="center" wrap>
                <Avatar
                  shape="square"
                  size={64}
                  src={resolveOrgAppIconUrl(iconValue)}
                  style={{
                    borderRadius: 16,
                    border: "1px solid rgba(18, 38, 58, 0.08)",
                    background: "#f8fafc",
                    color: "#94a3b8",
                  }}
                >
                  {!iconValue ? "ICON" : null}
                </Avatar>
                <Space direction="vertical" size={4}>
                  <Upload
                    showUploadList={false}
                    accept="image/*"
                    beforeUpload={(file) => {
                      void onUploadIcon(file);
                      return false;
                    }}
                  >
                    <Button icon={<UploadOutlined />} loading={uploadingIcon}>
                      {t("orgWorkspace.uploadIcon")}
                    </Button>
                  </Upload>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {t("orgWorkspace.iconHint")}
                  </Typography.Text>
                </Space>
              </Space>
              {iconValue ? (
                <Button
                  type="link"
                  style={{ paddingInline: 0 }}
                  onClick={() => form.setFieldValue("icon_url", "")}
                >
                  {t("orgWorkspace.clearIcon")}
                </Button>
              ) : null}
            </Space>
          </Form.Item>

          <Form.Item
            name="description"
            label={t("orgWorkspace.description")}
          >
            <Input.TextArea rows={3} />
          </Form.Item>

          <Form.Item
            name="redirect_uris_text"
            label={t("orgWorkspace.redirectUrisLabel")}
            rules={[
              {
                required: true,
                whitespace: true,
                message: t("orgWorkspace.redirectUrisRequired"),
              },
            ]}
          >
            <Input.TextArea
              rows={4}
              placeholder="https://app.example.com/callback"
            />
          </Form.Item>

          <Form.Item
            name="post_logout_redirect_uris_text"
            label={t("orgWorkspace.postLogoutRedirectUrisLabel")}
            extra={t("orgWorkspace.postLogoutRedirectUrisHint")}
          >
            <Input.TextArea
              rows={3}
              placeholder="https://app.example.com/logout-complete"
            />
          </Form.Item>

          <Form.Item
            name="frontchannel_logout_uri"
            label={t("orgWorkspace.frontChannelLogoutUri")}
            extra={t("orgWorkspace.frontChannelLogoutUriHint")}
          >
            <Input placeholder="https://app.example.com/frontchannel-logout" />
          </Form.Item>

          <Form.Item
            name="allow_get_session_logout"
            label={t("orgWorkspace.allowGetSessionLogout")}
            valuePropName="checked"
            extra={t("orgWorkspace.allowGetSessionLogoutHint")}
          >
            <Switch />
          </Form.Item>

          <Form.Item
            name="access_scope"
            label={t("orgWorkspace.accessScopeLabel", { defaultValue: "访问范围" })}
            extra={t("orgWorkspace.accessScopeHint", {
              defaultValue: "对外开放应用选「全平台公开」；企业内部应用选「仅本组织成员」或「仅指定用户组」。",
            })}
            rules={[{ required: true }]}
          >
            <Select
              options={[
                {
                  value: "org_members",
                  label: t("orgWorkspace.accessScopeOrgMembers", {
                    defaultValue: "仅本组织成员可登录（企业内部应用）",
                  }),
                },
                {
                  value: "all_users",
                  label: t("orgWorkspace.accessScopeAllUsers", {
                    defaultValue: "全平台用户可登录（对外开放应用）",
                  }),
                },
                {
                  value: "restricted_groups",
                  label: t("orgWorkspace.accessScopeRestrictedGroups", {
                    defaultValue: "仅指定访问控制组成员可登录",
                  }),
                },
              ]}
            />
          </Form.Item>

          <Form.Item
            name="scopes"
            label="Scopes"
            rules={[
              {
                required: true,
                type: "array",
                min: 1,
                message: t("orgWorkspace.scopesRequired"),
              },
            ]}
          >
            <Select
              mode="multiple"
              optionFilterProp="label"
              options={scopes.map((scope) => ({
                value: scope.key,
                label: scope.display_name
                  ? `${scope.display_name} (${scope.key})`
                  : scope.key,
                disabled: scope.enabled === false,
              }))}
            />
          </Form.Item>
        </Form>
      </Drawer>

      <Drawer
        open={Boolean(detailApp)}
        title={
          detailApp
            ? t("orgWorkspace.appDetailsTitle", { name: detailApp.name })
            : t("orgWorkspace.appDetails")
        }
        placement="right"
        width={600}
        styles={{ wrapper: { maxWidth: "100vw" } }}
        destroyOnHidden
        onClose={onCloseDetail}
      >
        {detailApp ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Space size={12} align="center">
              <Avatar
                shape="square"
                size={48}
                src={resolveOrgAppIconUrl(detailApp.icon_url)}
                style={{
                  borderRadius: 12,
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                  background: "#f8fafc",
                  color: "#94a3b8",
                }}
              >
                {!detailApp.icon_url ? "ICON" : null}
              </Avatar>
              <div>
                <Typography.Title level={5} style={{ margin: 0 }}>
                  {detailApp.name}
                </Typography.Title>
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  {detailApp.client_id}
                </Typography.Text>
              </div>
            </Space>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label={t("orgWorkspace.appName")}>
                {detailApp.name}
              </Descriptions.Item>
              <Descriptions.Item label="Client ID">
                <Typography.Text copyable={{ text: detailApp.client_id }}>
                  {detailApp.client_id}
                </Typography.Text>
              </Descriptions.Item>
              <Descriptions.Item label={t("orgWorkspace.description")}>
                {detailApp.description || "-"}
              </Descriptions.Item>
              <Descriptions.Item label={t("orgWorkspace.statusColumn")}>
                {renderStatusTag(detailApp.status)}
              </Descriptions.Item>
              <Descriptions.Item label={t("orgWorkspace.secretStatus")}>
                {detailApp.has_client_secret !== false
                  ? t("orgWorkspace.secretCreated")
                  : t("orgWorkspace.secretNotCreated")}
              </Descriptions.Item>
              <Descriptions.Item label={t("orgWorkspace.reviewComment")}>
                {detailApp.review_comment || "-"}
              </Descriptions.Item>
              <Descriptions.Item label={t("orgWorkspace.redirectUrisShort")}>
                {renderUriList(detailApp.redirect_uris)}
              </Descriptions.Item>
              <Descriptions.Item
                label={t("orgWorkspace.postLogoutRedirectUrisShort")}
              >
                {renderUriList(detailApp.post_logout_redirect_uris)}
              </Descriptions.Item>
              <Descriptions.Item
                label={t("orgWorkspace.frontChannelLogoutUri")}
              >
                {detailApp.frontchannel_logout_uri ? (
                  <Typography.Text code style={{ wordBreak: "break-all" }}>
                    {detailApp.frontchannel_logout_uri}
                  </Typography.Text>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
              <Descriptions.Item
                label={t("orgWorkspace.allowGetSessionLogout")}
              >
                {detailApp.allow_get_session_logout
                  ? t("orgWorkspace.statusEnabled")
                  : t("orgWorkspace.statusOff")}
              </Descriptions.Item>
              <Descriptions.Item label="Scopes">
                {detailApp.scopes && detailApp.scopes.length > 0 ? (
                  <Space wrap size={4}>
                    {detailApp.scopes.map((scope) => (
                      <Tag key={scope}>{scope}</Tag>
                    ))}
                  </Space>
                ) : (
                  "-"
                )}
              </Descriptions.Item>
            </Descriptions>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}
