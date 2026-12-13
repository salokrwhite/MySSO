import { Card, Col, Row, Statistic } from "antd";
import { useAdminI18n } from "../../i18n";

type StatisticGridProps = {
  userCount: number;
  activeUsers: number;
  pendingApps: number;
  approvedApps: number;
  logCount: number;
  policyCount: number;
};

export function StatisticGrid({
  userCount,
  activeUsers,
  pendingApps,
  approvedApps,
  logCount,
  policyCount
}: StatisticGridProps) {
  const { t } = useAdminI18n();
  return (
    <Row gutter={[16, 16]}>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.totalUsers")} value={userCount} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.activeUsers")} value={activeUsers} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.pendingApps")} value={pendingApps} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.approvedApps")} value={approvedApps} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.auditLogCount")} value={logCount} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card>
          <Statistic title={t("admin.gatewayPolicyCount")} value={policyCount} />
        </Card>
      </Col>
    </Row>
  );
}
