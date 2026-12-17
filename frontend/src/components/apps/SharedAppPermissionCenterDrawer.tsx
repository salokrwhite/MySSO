import { Drawer, Grid, Tabs, Typography, message } from "antd";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../api/client";
import { AppPermissionPreviewTab } from "./permission-center/AppPermissionPreviewTab";
import { AppResourcesTab } from "./permission-center/AppResourcesTab";
import { AppRoleBindingsTab } from "./permission-center/AppRoleBindingsTab";
import { AppRolesTab } from "./permission-center/AppRolesTab";
import type { AppResourceNode, AppRoleItem } from "./permission-center/types";

type SharedAppPermissionCenterDrawerProps = {
  open: boolean;
  appName: string;
  apiBase: string;
  orgId?: string;
  canWrite: boolean;
  onClose: () => void;
};

export function SharedAppPermissionCenterDrawer({
  open,
  appName,
  apiBase,
  orgId,
  canWrite,
  onClose,
}: SharedAppPermissionCenterDrawerProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();

  const [activeTab, setActiveTab] = useState("resources");
  const [resourceTree, setResourceTree] = useState<AppResourceNode[]>([]);
  const [roles, setRoles] = useState<AppRoleItem[]>([]);
  const [rolesLoading, setRolesLoading] = useState(false);
  const [appliedSessionKey, setAppliedSessionKey] = useState("");
  const rolesReqSeqRef = useRef(0);

  const sessionKey = open && apiBase ? apiBase : "";
  if (sessionKey !== appliedSessionKey) {
    setAppliedSessionKey(sessionKey);
    setActiveTab("resources");
    setResourceTree([]);
    setRoles([]);
    setRolesLoading(false);
  }

  const handleResourcesChange = useCallback(
    (_items: unknown, nextTree: AppResourceNode[]) => {
      setResourceTree(nextTree);
    },
    [],
  );

  const reloadRoles = useCallback(
    async (showErrorToast = false) => {
      if (!open || !apiBase) {
        return;
      }
      const seq = ++rolesReqSeqRef.current;
      setRolesLoading(true);
      try {
        const resRoles = await api<{ items: AppRoleItem[] }>(
          `${apiBase}/roles`,
        );
        if (seq !== rolesReqSeqRef.current) return;
        setRoles(resRoles.items || []);
      } catch (err) {
        if (seq !== rolesReqSeqRef.current) return;
        setRoles([]);
        if (showErrorToast) {
          messageApi.error(
            err instanceof Error ? err.message : t("common.loadingFailed"),
          );
        }
      } finally {
        if (seq === rolesReqSeqRef.current) {
          setRolesLoading(false);
        }
      }
    },
    [apiBase, messageApi, open, t],
  );

  useEffect(() => {
    if (!open || !apiBase) {
      rolesReqSeqRef.current += 1;
      return;
    }
    void reloadRoles(false);
  }, [apiBase, open, reloadRoles]);

  return (
    <Drawer
      open={open}
      title={
        <div>
          <Typography.Text strong>
            {t("appPermCenter.drawerTitle")}
          </Typography.Text>
          {appName ? (
            <Typography.Text type="secondary" style={{ marginLeft: 8 }}>
              {appName}
            </Typography.Text>
          ) : null}
        </div>
      }
      width={isMobile ? "100%" : 900}
      styles={{
        wrapper: { maxWidth: "100vw" },
        body: { padding: isMobile ? 14 : 20 },
      }}
      destroyOnHidden
      onClose={onClose}
    >
      {contextHolder}
      {open && apiBase ? (
        <Tabs
          key={apiBase}
          activeKey={activeTab}
          onChange={setActiveTab}
          items={[
            {
              key: "resources",
              label: t("appPermCenter.tabResources"),
              children: (
                <AppResourcesTab
                  apiBase={apiBase}
                  canWrite={canWrite}
                  onResourcesChange={handleResourcesChange}
                />
              ),
            },
            {
              key: "roles",
              label: t("appPermCenter.tabRoles"),
              children: (
                <AppRolesTab
                  apiBase={apiBase}
                  canWrite={canWrite}
                  resourceTree={resourceTree}
                  roles={roles}
                  rolesLoading={rolesLoading}
                  onReloadRoles={() => reloadRoles(true)}
                />
              ),
            },
            {
              key: "bindings",
              label: t("appPermCenter.tabBindings"),
              children: (
                <AppRoleBindingsTab
                  apiBase={apiBase}
                  orgId={orgId}
                  canWrite={canWrite}
                  roles={roles}
                  rolesLoading={rolesLoading}
                />
              ),
            },
            {
              key: "preview",
              label: t("appPermCenter.tabPreview"),
              children: <AppPermissionPreviewTab apiBase={apiBase} />,
            },
          ]}
        />
      ) : null}
    </Drawer>
  );
}
