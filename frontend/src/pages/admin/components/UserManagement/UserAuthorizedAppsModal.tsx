import { Drawer, List, Space, Tag, Typography } from "antd";
import { formatDateTime } from "../../../../utils/dateTime";
import { useAdminI18n } from "../../i18n";
import type { User } from "../../types";

type UserAuthorizedAppsModalProps = {
  open: boolean;
  user?: User;
  isMobile?: boolean;
  onCancel: () => void;
};

export function UserAuthorizedAppsModal({
  open,
  user,
  isMobile,
  onCancel,
}: UserAuthorizedAppsModalProps) {
  const { t, locale } = useAdminI18n();
  return (
    <Drawer
      title={t("admin.authorizedApplications")}
      open={open}
      placement="right"
      width={isMobile ? "100vw" : 560}
      destroyOnHidden
      onClose={onCancel}
    >
      {user ? (
        <>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
            {t("admin.viewApplicationsAndScopesCurrently")}
          </Typography.Paragraph>
          {user.authorized_apps && user.authorized_apps.length > 0 ? (
            <List
              size="small"
              bordered
              dataSource={user.authorized_apps}
              renderItem={(app) => (
                <List.Item>
                  <div style={{ width: "100%" }}>
                    <Space size={8} wrap style={{ marginBottom: 8 }}>
                      <Typography.Text strong>
                        {app.app_name || app.client_id}
                      </Typography.Text>
                      <Tag color="blue">{app.client_id}</Tag>
                      <Typography.Text type="secondary">
                        {t("admin.authorizedAt", {
                          time: formatDateTime(app.created_at, locale),
                        })}
                      </Typography.Text>
                    </Space>
                    <div>
                      {(app.scopes || []).length > 0 ? (
                        <Space size={[8, 8]} wrap>
                          {(app.scopes || []).map((scope) => (
                            <Tag key={scope}>{scope}</Tag>
                          ))}
                        </Space>
                      ) : (
                        <Typography.Text type="secondary">
                          {t("admin.noScopesRecorded")}
                        </Typography.Text>
                      )}
                    </div>
                  </div>
                </List.Item>
              )}
            />
          ) : (
            <Typography.Text type="secondary">
              {t("admin.noAuthorizedApplications")}
            </Typography.Text>
          )}
        </>
      ) : null}
    </Drawer>
  );
}
