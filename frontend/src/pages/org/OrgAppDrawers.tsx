import { UploadOutlined } from "@ant-design/icons";
import {
  Avatar,
  Button,
  Descriptions,
  Drawer,
  Form,
  Grid,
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
import { getPreferredBackendOrigin } from "../../api/client";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import type {
  AppAccessScope,
  AvailableAPIResourceOption,
  OrgAppItem,
  OrgScopeOption,
} from "./types";

export type OrgAppFormValues = {
  name: string;
  icon_url?: string;
  description?: string;
  redirect_uris_text: string;
  post_logout_redirect_uris_text?: string;
  frontchannel_logout_uri?: string;
  allow_get_session_logout?: boolean;
  scopes: string[];
  grant_types?: string[];
  allowed_audiences?: string[];
  access_scope: AppAccessScope;
};

type OrgAppDrawersProps = {
  formOpen: boolean;
  editing: OrgAppItem | null;
  detailApp: OrgAppItem | null;
  form: FormInstance<OrgAppFormValues>;
  scopes: OrgScopeOption[];
  availableResources?: AvailableAPIResourceOption[];
  submitting: boolean;
  uploadingIcon: boolean;
  onCloseForm: () => void;
  onCloseDetail: () => void;
  onSubmit: (values: OrgAppFormValues) => void;
  onUploadIcon: (file: File) => Promise<void>;
  renderStatusTag: (status: string) => React.ReactNode;
};

export function resolveOrgAppIconUrl(iconUrl?: string) {
  if (!iconUrl) return undefined;
  return resolveSafeImageURL(iconUrl, getPreferredBackendOrigin()) || undefined;
}

function renderUriList(uris?: string[]) {
  if (!uris || uris.length === 0) {
    return "-";
  }
  return (
    <Space direction="vertical" size={4}>
      {uris.map((uri) => (
        <Typography.Text
          key={uri}
          code
          copyable={{ text: uri }}
          style={{ wordBreak: "break-all" }}
        >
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
  availableResources = [],
  submitting,
  uploadingIcon,
  onCloseForm,
  onCloseDetail,
  onSubmit,
  onUploadIcon,
  renderStatusTag,
}: OrgAppDrawersProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const iconValue = Form.useWatch("icon_url", form) || "";
  const watchedGrants = Form.useWatch("grant_types", form);
  const supportsAuthCode =
    !watchedGrants ||
    watchedGrants.length === 0 ||
    watchedGrants.includes("authorization_code");
  const supportsM2M = Boolean(watchedGrants?.includes("client_credentials"));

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
            name="grant_types"
            label={t("orgWorkspace.grantTypesLabel")}
            extra={t("orgWorkspace.grantTypesHint")}
          >
            <Select
              mode="multiple"
              options={[
                { value: "authorization_code", label: "authorization_code" },
                { value: "refresh_token", label: "refresh_token" },
                {
                  value: "client_credentials",
                  label: "client_credentials (M2M / OpenAPI)",
                },
              ]}
            />
          </Form.Item>

          {supportsM2M ? (
            <Form.Item
              name="allowed_audiences"
              label={t("orgWorkspace.allowedAudiencesLabel")}
              extra={t("orgWorkspace.allowedAudiencesHint")}
            >
              <Select
                mode="multiple"
                allowClear
                optionFilterProp="label"
                placeholder="https://api.example.com/orders"
                options={availableResources
                  .filter((r) => r.enabled)
                  .map((r) => ({
                    value: r.identifier,
                    label: `${r.name} (${r.identifier})`,
                  }))}
              />
            </Form.Item>
          ) : null}

          <Form.Item
            name="redirect_uris_text"
            label={t("orgWorkspace.redirectUrisLabel")}
            rules={
              supportsAuthCode
                ? [
                    {
                      required: true,
                      whitespace: true,
                      message: t("orgWorkspace.redirectUrisRequired"),
                    },
                  ]
                : []
            }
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
            label={t("orgWorkspace.accessScopeLabel")}
            extra={t("orgWorkspace.accessScopeHint")}
            rules={[{ required: true }]}
          >
            <Select
              options={[
                {
                  value: "org_members",
                  label: t("orgWorkspace.accessScopeOrgMembers"),
                },
                {
                  value: "all_users",
                  label: t("orgWorkspace.accessScopeAllUsers"),
                },
                {
                  value: "restricted_groups",
                  label: t("orgWorkspace.accessScopeRestrictedGroups"),
                },
              ]}
            />
          </Form.Item>

          <Form.Item
            name="scopes"
            label="Scopes"
            rules={
              supportsAuthCode
                ? [
                    {
                      required: true,
                      type: "array",
                      min: 1,
                      message: t("orgWorkspace.scopesRequired"),
                    },
                  ]
                : []
            }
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
            <Descriptions bordered column={1} size="small" layout={isMobile ? "vertical" : "horizontal"}>
              <Descriptions.Item label={t("orgWorkspace.appName")}>
                {detailApp.name}
              </Descriptions.Item>
              <Descriptions.Item label="Client ID">
                <Typography.Text
                  copyable={{ text: detailApp.client_id }}
                  style={{ wordBreak: "break-all" }}
                >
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
                  <Typography.Text
                    code
                    copyable={{ text: detailApp.frontchannel_logout_uri }}
                    style={{ wordBreak: "break-all" }}
                  >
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
              <Descriptions.Item label={t("orgWorkspace.grantTypesLabel")}>
                <Space wrap size={4}>
                  {(detailApp.grant_types && detailApp.grant_types.length > 0
                    ? detailApp.grant_types
                    : ["authorization_code", "refresh_token"]
                  ).map((g) => (
                    <Tag key={g} color={g === "client_credentials" ? "geekblue" : "default"}>
                      {g}
                    </Tag>
                  ))}
                </Space>
              </Descriptions.Item>
              {detailApp.allowed_audiences &&
              detailApp.allowed_audiences.length > 0 ? (
                <Descriptions.Item label={t("orgWorkspace.allowedAudiencesLabel")}>
                  <Space wrap size={4}>
                    {detailApp.allowed_audiences.map((aud) => (
                      <Typography.Text
                        key={aud}
                        code
                        copyable={{ text: aud }}
                        style={{ fontSize: 12, wordBreak: "break-all" }}
                      >
                        {aud}
                      </Typography.Text>
                    ))}
                  </Space>
                </Descriptions.Item>
              ) : null}
            </Descriptions>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}
