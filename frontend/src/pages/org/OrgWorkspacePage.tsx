import { Spin, message } from "antd";
import { useCallback, useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { hasOrgPermission } from "../../identitySession";
import { OrgAppsPanel } from "./OrgAppsPanel";
import { OrgAuditPanel } from "./OrgAuditPanel";
import { OrgDepartmentsPanel } from "./OrgDepartmentsPanel";
import { OrgGroupsPanel } from "./OrgGroupsPanel";
import { OrgMembersPanel } from "./OrgMembersPanel";
import { OrgOverviewPanel } from "./OrgOverviewPanel";
import { OrgRolesPanel } from "./OrgRolesPanel";
import { OrgSettingsPanel } from "./OrgSettingsPanel";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import type { OrgOverviewResponse } from "./types";

export function OrgWorkspacePage() {
  const { t } = useTranslation();
  const { orgId = "", section = "overview" } = useParams<{
    orgId?: string;
    section?: string;
  }>();
  const [messageApi, contextHolder] = message.useMessage();
  const [overview, setOverview] = useState<OrgOverviewResponse | null>(null);
  const [loading, setLoading] = useState(true);

  const loadOverview = useCallback(async () => {
    if (!orgId) return;
    setLoading(true);
    try {
      const res = await orgApi.getOverview(orgId);
      setOverview(res);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void loadOverview();
  }, [loadOverview]);

  if (loading && !overview) {
    return (
      <div style={{ textAlign: "center", padding: 64 }}>
        <Spin />
      </div>
    );
  }

  const perms = overview?.permissions || [];

  return (
    <>
      {contextHolder}
      {section === "apps" ? (
        <OrgAppsPanel
          orgId={orgId}
          canWrite={hasOrgPermission(perms, "org.apps:write")}
        />
      ) : section === "members" ? (
        <OrgMembersPanel
          orgId={orgId}
          canWrite={hasOrgPermission(perms, "org.members:write")}
        />
      ) : section === "departments" ? (
        <OrgDepartmentsPanel
          orgId={orgId}
          canWrite={hasOrgPermission(perms, "org.departments:write")}
        />
      ) : section === "groups" ? (
        <OrgGroupsPanel
          orgId={orgId}
          canWrite={hasOrgPermission(perms, "org.groups:write")}
        />
      ) : section === "roles" ? (
        <OrgRolesPanel
          orgId={orgId}
          canWrite={hasOrgPermission(perms, "org.roles:write")}
        />
      ) : section === "audit" ? (
        <OrgAuditPanel orgId={orgId} />
      ) : section === "settings" ? (
        <OrgSettingsPanel
          orgId={orgId}
          organization={overview?.organization || null}
          canWrite={hasOrgPermission(perms, "org.settings:write")}
          onUpdated={loadOverview}
        />
      ) : (
        <OrgOverviewPanel orgId={orgId} overview={overview} />
      )}
    </>
  );
}
