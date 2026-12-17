import { Button, Card, Result, Spin, message } from "antd";
import { Suspense, useCallback, useEffect, useRef, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router";
import { useTranslation } from "react-i18next";
import {
  hasOrgPermission,
  readIdentityContext,
  switchActiveIdentity,
} from "../../identitySession";
import { lazyWithRetry } from "../../utils/lazyWithRetry";
import { OrgOverviewPanel } from "./OrgOverviewPanel";
import { orgApi } from "./services/orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import type { OrgOverviewResponse } from "./types";

const OrgAppsPanel = lazyWithRetry(() =>
  import("./OrgAppsPanel").then((m) => ({ default: m.OrgAppsPanel })),
);
const OrgAuditPanel = lazyWithRetry(() =>
  import("./OrgAuditPanel").then((m) => ({ default: m.OrgAuditPanel })),
);
const OrgSessionsPanel = lazyWithRetry(() =>
  import("./OrgSessionsPanel").then((m) => ({ default: m.OrgSessionsPanel })),
);
const OrgDepartmentsPanel = lazyWithRetry(() =>
  import("./OrgDepartmentsPanel").then((m) => ({
    default: m.OrgDepartmentsPanel,
  })),
);
const OrgDocsPanel = lazyWithRetry(() =>
  import("./OrgDocsPanel").then((m) => ({ default: m.OrgDocsPanel })),
);
const OrgGroupsPanel = lazyWithRetry(() =>
  import("./OrgGroupsPanel").then((m) => ({ default: m.OrgGroupsPanel })),
);
const OrgMembersPanel = lazyWithRetry(() =>
  import("./OrgMembersPanel").then((m) => ({ default: m.OrgMembersPanel })),
);
const OrgRolesPanel = lazyWithRetry(() =>
  import("./OrgRolesPanel").then((m) => ({ default: m.OrgRolesPanel })),
);
const OrgSettingsPanel = lazyWithRetry(() =>
  import("./OrgSettingsPanel").then((m) => ({ default: m.OrgSettingsPanel })),
);
const GatewayPoliciesManagement = lazyWithRetry(() =>
  import("../admin/components/GatewayPolicies").then((m) => ({
    default: m.GatewayPoliciesManagement,
  })),
);

const SECTION_READ_PERMISSIONS: Record<string, string> = {
  apps: "org.apps:read",
  "gateway-policies": "org.gateway:read",
  members: "org.members:read",
  sessions: "org.members:read",
  departments: "org.departments:read",
  groups: "org.groups:read",
  roles: "org.roles:read",
  audit: "org.audit:read",
  settings: "org.settings:read",
};

export function OrgWorkspacePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const {
    orgId = "",
    section = "overview",
    "*": docSplat = "",
  } = useParams<{
    orgId?: string;
    section?: string;
    "*": string;
  }>();
  const isDocsRoute = location.pathname.startsWith(`/org/${orgId}/docs`);
  const [messageApi, contextHolder] = message.useMessage();
  const [overview, setOverview] = useState<OrgOverviewResponse | null>(null);
  const [loading, setLoading] = useState(!isDocsRoute);
  const overviewReqSeqRef = useRef(0);
  const loadedOverviewOrgIdRef = useRef<string | null>(null);

  const loadOverview = useCallback(async () => {
    if (!orgId) return;
    const seq = ++overviewReqSeqRef.current;
    loadedOverviewOrgIdRef.current = orgId;
    setLoading(true);
    try {
      const res = await orgApi.getOverview(orgId);
      if (seq !== overviewReqSeqRef.current) return;
      setOverview(res);
    } catch (err) {
      if (seq !== overviewReqSeqRef.current) return;
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      if (seq === overviewReqSeqRef.current) {
        setLoading(false);
      }
    }
  }, [messageApi, orgId, t]);

  const ensureWorkspaceActiveOrgSynced = useCallback(() => {
    if (!orgId) return;
    const currentCtx = readIdentityContext();
    if (
      currentCtx &&
      currentCtx.activeOrgId !== orgId &&
      currentCtx.organizations.some((item) => item.org_id === orgId)
    ) {
      void switchActiveIdentity(orgId).catch(() => undefined);
    }
  }, [orgId]);

  useEffect(() => {
    if (!orgId) return;
    ensureWorkspaceActiveOrgSynced();
    setOverview((prev) => (prev?.organization.id === orgId ? prev : null));
  }, [ensureWorkspaceActiveOrgSynced, orgId]);

  useEffect(() => {
    if (!orgId) return;
    if (isDocsRoute) {
      if (
        overview?.organization.id !== orgId &&
        loadedOverviewOrgIdRef.current === orgId
      ) {
        loadedOverviewOrgIdRef.current = null;
      }
      return;
    }
    if (loadedOverviewOrgIdRef.current === orgId) {
      return;
    }
    void loadOverview();
  }, [isDocsRoute, loadOverview, orgId, overview?.organization.id]);

  useEffect(() => {
    if (!orgId || typeof window === "undefined") return;
    const onRegainFocus = () => {
      if (document.visibilityState === "visible") {
        ensureWorkspaceActiveOrgSynced();
      }
    };
    window.addEventListener("focus", onRegainFocus);
    document.addEventListener("visibilitychange", onRegainFocus);
    return () => {
      window.removeEventListener("focus", onRegainFocus);
      document.removeEventListener("visibilitychange", onRegainFocus);
    };
  }, [ensureWorkspaceActiveOrgSynced, orgId]);

  if (isDocsRoute) {
    return (
      <>
        {contextHolder}
        <Suspense
          fallback={
            <div style={{ textAlign: "center", padding: 64 }}>
              <Spin />
            </div>
          }
        >
          <OrgDocsPanel orgId={orgId} docPath={docSplat || "quickstart"} />
        </Suspense>
      </>
    );
  }

  const currentOverview = overview?.organization.id === orgId ? overview : null;

  if (!currentOverview && (loading || loadedOverviewOrgIdRef.current !== orgId)) {
    return (
      <div style={{ textAlign: "center", padding: 64 }}>
        <Spin />
      </div>
    );
  }

  const perms = currentOverview?.permissions || [];
  const delegatedApps = currentOverview?.delegated_apps || {};
  const delegatedGroups = currentOverview?.delegated_groups || {};
  const hasDelegatedApps = Object.keys(delegatedApps).length > 0;
  const hasDelegatedGroups = Object.keys(delegatedGroups).length > 0;
  const requiredReadPerm = SECTION_READ_PERMISSIONS[section];
  const hasDelegatedSectionAccess =
    (section === "apps" && hasDelegatedApps) ||
    (section === "groups" && hasDelegatedGroups) ||
    (section === "audit" && hasDelegatedApps);
  if (
    currentOverview &&
    requiredReadPerm &&
    !hasOrgPermission(perms, requiredReadPerm) &&
    !hasDelegatedSectionAccess
  ) {
    return (
      <>
        {contextHolder}
        <Card variant="borderless" style={{ borderRadius: 16 }}>
          <Result
            status="403"
            title={t("orgErrors.missingOrgPermission")}
            extra={
              <Button
                type="primary"
                onClick={() => navigate(`/org/${orgId}/overview`)}
              >
                {t("orgWorkspace.overviewMenu")}
              </Button>
            }
          />
        </Card>
      </>
    );
  }

  return (
    <>
      {contextHolder}
      <Suspense
        fallback={
          <div style={{ textAlign: "center", padding: 64 }}>
            <Spin />
          </div>
        }
      >
        {section === "apps" ? (
          <OrgAppsPanel
            orgId={orgId}
            canWrite={hasOrgPermission(perms, "org.apps:write")}
            delegatedApps={delegatedApps}
          />
        ) : section === "gateway-policies" ? (
          <GatewayPoliciesManagement
            scopes={[]}
            apiPrefix={`/orgs/${orgId}`}
            verifyPath={`/api/orgs/${orgId}/gateway/verify`}
            canWrite={hasOrgPermission(perms, "org.gateway:write")}
          />
        ) : section === "members" ? (
          <OrgMembersPanel
            orgId={orgId}
            ownerUserId={currentOverview?.organization.owner_user_id || ""}
            canWrite={hasOrgPermission(perms, "org.members:write")}
          />
        ) : section === "sessions" ? (
          <OrgSessionsPanel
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
            delegatedGroups={delegatedGroups}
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
            organization={currentOverview?.organization || null}
            canWrite={hasOrgPermission(perms, "org.settings:write")}
            onUpdated={loadOverview}
          />
        ) : (
          <OrgOverviewPanel orgId={orgId} overview={currentOverview} />
        )}
      </Suspense>
    </>
  );
}
