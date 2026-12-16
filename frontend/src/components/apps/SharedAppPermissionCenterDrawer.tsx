import { Drawer, Grid, Tabs, Typography } from "antd";
import { useCallback, useEffect, useState } from "react";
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

  const [resourceTree, setResourceTree] = useState<AppResourceNode[]>([]);
  const [roles, setRoles] = useState<AppRoleItem[]>([]);

  const handleResourcesChange = useCallback(
    (_items: unknown, nextTree: AppResourceNode[]) => {
      setResourceTree(nextTree);
    },
    [],
  );

  // Preload roles once on open so switching directly to "Role Bindings" has roles ready
  // without duplicating the initial /resources request (loaded by the default active Resources tab).
  useEffect(() => {
    if (!open || !apiBase) {
      return;
    }
    let cancelled = false;
    void api<{ items: AppRoleItem[] }>(`${apiBase}/roles`)
      .then((resRoles) => {
        if (cancelled) return;
        setRoles(resRoles.items || []);
      })
      .catch(() => {
        if (cancelled) return;
        setRoles([]);
      });
    return () => {
      cancelled = true;
    };
  }, [apiBase, open]);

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
      {open && apiBase ? (
        <Tabs
          defaultActiveKey="resources"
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
                  onRolesChange={setRoles}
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
                />
              ),
            },
            {
              key: "preview",
              label: t("appPermCenter.tabPreview"),
              children: (
                <AppPermissionPreviewTab apiBase={apiBase} orgId={orgId} />
              ),
            },
          ]}
        />
      ) : null}
    </Drawer>
  );
}
