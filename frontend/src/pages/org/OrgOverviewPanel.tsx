import {
  ApartmentOutlined,
  AppstoreOutlined,
  SafetyCertificateOutlined,
  TeamOutlined,
  UsergroupAddOutlined,
} from "@ant-design/icons";
import { Alert, Button, Card, Col, Row, Statistic, Typography } from "antd";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { fetchPublicSettings } from "../../publicSettings";
import { formatDateTime } from "../../utils/dateTime";
import type { OrgOverviewResponse } from "./types";

type OrgOverviewPanelProps = {
  orgId: string;
  overview: OrgOverviewResponse | null;
};

export function OrgOverviewPanel({ orgId, overview }: OrgOverviewPanelProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [workspaceAnnouncement, setWorkspaceAnnouncement] = useState("");

  useEffect(() => {
    let active = true;
    fetchPublicSettings()
      .then((settings) => {
        if (!active) return;
        const content = settings.developer_announcement_enabled
          ? (settings.developer_announcement_content || "").trim()
          : "";
        setWorkspaceAnnouncement(content);
      })
      .catch(() => {
        // Ignore announcement fetch failures
      });
    return () => {
      active = false;
    };
  }, []);

  return (
    <div style={{ display: "grid", gap: 20 }}>
      {workspaceAnnouncement ? (
        <Alert
          type="warning"
          showIcon
          title={
            <div style={{ whiteSpace: "pre-wrap" }}>{workspaceAnnouncement}</div>
          }
        />
      ) : null}
      {overview?.organization.deletion_scheduled_at ? (
        <Alert
          type="error"
          showIcon
          title={t("orgWorkspace.deleteOrgScheduledTitle")}
          description={t("orgWorkspace.deleteOrgScheduledDesc", {
            time: formatDateTime(
              overview.organization.deletion_scheduled_at,
            ),
          })}
          action={
            <Button
              size="small"
              danger
              onClick={() => navigate(`/org/${orgId}/settings?tab=danger`)}
            >
              {t("orgWorkspace.deleteOrgOverviewAction")}
            </Button>
          }
        />
      ) : null}
      <Card variant="borderless" style={{ borderRadius: 16 }}>
        <Typography.Title
          level={3}
          style={{ marginTop: 0, marginBottom: 4, overflowWrap: "anywhere" }}
        >
          {overview?.organization.name}
        </Typography.Title>
        <Typography.Text
          type="secondary"
          style={{ display: "block", overflowWrap: "anywhere" }}
        >
          @{overview?.organization.slug}
          {overview?.organization.description
            ? ` · ${overview.organization.description}`
            : ""}
        </Typography.Text>
      </Card>

      <Row gutter={[16, 16]}>
        <Col xs={12} sm={8} lg={4}>
          <Card hoverable onClick={() => navigate(`/org/${orgId}/members`)}>
            <Statistic
              title={t("orgWorkspace.membersTab")}
              value={overview?.stats.member_count ?? 0}
              prefix={<TeamOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card hoverable onClick={() => navigate(`/org/${orgId}/departments`)}>
            <Statistic
              title={t("orgWorkspace.departmentsTitle")}
              value={overview?.stats.department_count ?? 0}
              prefix={<ApartmentOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card hoverable onClick={() => navigate(`/org/${orgId}/groups`)}>
            <Statistic
              title={t("orgWorkspace.groupsTitle")}
              value={overview?.stats.group_count ?? 0}
              prefix={<UsergroupAddOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card hoverable onClick={() => navigate(`/org/${orgId}/apps`)}>
            <Statistic
              title={t("orgWorkspace.appsTitle")}
              value={overview?.stats.app_count ?? 0}
              prefix={<AppstoreOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card hoverable onClick={() => navigate(`/org/${orgId}/roles`)}>
            <Statistic
              title={t("orgWorkspace.rolesTitle")}
              value={overview?.stats.role_count ?? 0}
              prefix={<SafetyCertificateOutlined />}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
