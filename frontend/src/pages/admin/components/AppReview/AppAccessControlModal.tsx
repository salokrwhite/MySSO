import { message } from "antd";
import { useCallback, useEffect, useState } from "react";
import type { AdminAppAccessControlGroup, AppItem } from "../../types";
import {
  fetchAdminAppAccessControl,
  updateAdminAppAccessControl,
} from "../../services/adminApi";
import { useAdminI18n } from "../../i18n";
import { SharedAppAccessControlModal } from "../../../../components/apps/SharedAppAccessControlModal";
import type { SharedAppAccessScope } from "../../../../components/apps/types";

type AppAccessControlModalProps = {
  sessionToken: string;
  app?: AppItem;
  onClose: () => void;
  onSaved: () => void | Promise<void>;
};

export function AppAccessControlModal({
  sessionToken,
  app,
  onClose,
  onSaved,
}: AppAccessControlModalProps) {
  const { t } = useAdminI18n();
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [accessScope, setAccessScope] = useState<SharedAppAccessScope>("all_users");
  const [selectedGroupIds, setSelectedGroupIds] = useState<string[]>([]);
  const [availableGroups, setAvailableGroups] = useState<AdminAppAccessControlGroup[]>([]);

  const loadAccessControl = useCallback(
    async (targetApp: AppItem) => {
      setLoading(true);
      setLoadError(null);
      try {
        const res = await fetchAdminAppAccessControl(sessionToken, targetApp.id);
        setAccessScope(res.access_scope || "all_users");
        setSelectedGroupIds(res.bound_group_ids || []);
        setAvailableGroups(res.available_groups || []);
      } catch (err) {
        setSelectedGroupIds([]);
        setAvailableGroups([]);
        setLoadError(
          err instanceof Error ? err.message : t("admin.accessGroupsLoadFailed"),
        );
      } finally {
        setLoading(false);
      }
    },
    [sessionToken, t],
  );

  useEffect(() => {
    if (!app) {
      return;
    }
    setAccessScope(app.access_scope || (app.org_id ? "org_members" : "all_users"));
    setSelectedGroupIds([]);
    setAvailableGroups([]);
    void loadAccessControl(app);
  }, [app, loadAccessControl]);

  async function handleSave() {
    if (!app || loading || loadError) {
      return;
    }
    setSaving(true);
    try {
      await updateAdminAppAccessControl(sessionToken, app.id, {
        access_scope: accessScope,
        group_ids: accessScope === "restricted_groups" ? selectedGroupIds : [],
      });
      message.success(t("admin.accessGroupsSaved"));
      onClose();
      await onSaved();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : t("admin.accessGroupsSaveFailed"),
      );
    } finally {
      setSaving(false);
    }
  }

  return (
    <SharedAppAccessControlModal
      open={Boolean(app)}
      title={
        app
          ? `${t("admin.accessGroupsModalTitle")} - ${app.name}`
          : t("admin.accessGroupsModalTitle")
      }
      allowOrgMembers={Boolean(app?.org_id)}
      loading={loading}
      saving={saving}
      loadError={loadError}
      accessScope={accessScope}
      onAccessScopeChange={setAccessScope}
      selectedGroupIds={selectedGroupIds}
      onSelectedGroupIdsChange={setSelectedGroupIds}
      availableGroups={availableGroups}
      onRetry={app ? () => void loadAccessControl(app) : undefined}
      onCancel={onClose}
      onOk={() => void handleSave()}
      aclEndpointBase={app ? `/admin/apps/${encodeURIComponent(app.id)}/user-acls` : undefined}
      labels={{
        accessScopeLabel: t("admin.accessScope"),
        accessScopeOrgMembers: t("admin.accessScopeOrgMembers"),
        accessScopeAllUsers: t("admin.accessScopeAllUsers"),
        accessScopeRestrictedGroups: t("admin.accessScopeRestrictedGroups"),
        accessGroupsLabel: t("admin.accessGroups"),
        emptyGroupsWarning: t("admin.restrictedGroupsEmptyWarning"),
        noAvailableGroupsHint: t("admin.noAvailableGroupsHint"),
        retryLabel: t("admin.refresh"),
      }}
    />
  );
}
