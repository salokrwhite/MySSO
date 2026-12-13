import {
  ApartmentOutlined,
  AppstoreOutlined,
  SafetyCertificateOutlined,
  TeamOutlined,
  UsergroupAddOutlined,
} from "@ant-design/icons";
import { Card, Col, Row, Statistic, Typography } from "antd";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import type { OrgOverviewResponse } from "./types";

type OrgOverviewPanelProps = {
  orgId: string;
  overview: OrgOverviewResponse | null;
};

export function OrgOverviewPanel({ orgId, overview }: OrgOverviewPanelProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();

  return (
    <div style={{ display: "grid", gap: 20 }}>
      <Card variant="borderless" style={{ borderRadius: 16 }}>
        <Typography.Title level={3} style={{ marginTop: 0, marginBottom: 4 }}>
          {overview?.organization.name}
        </Typography.Title>
        <Typography.Text type="secondary">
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
