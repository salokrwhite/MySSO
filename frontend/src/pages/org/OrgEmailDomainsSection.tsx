import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  DeleteOutlined,
  PlusOutlined,
  SafetyCertificateOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Col,
  Empty,
  Input,
  Popconfirm,
  Row,
  Space,
  Spin,
  Switch,
  Tag,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { orgApi } from "./services/orgApi";
import type { OrgEmailDomainRecord, OrganizationItem } from "./types";

type OrgEmailDomainsSectionProps = {
  orgId: string;
  organization: OrganizationItem;
  canWrite: boolean;
  onUpdated: () => Promise<void>;
};

export function OrgEmailDomainsSection({
  orgId,
  organization,
  canWrite,
  onUpdated,
}: OrgEmailDomainsSectionProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [loading, setLoading] = useState(true);
  const [records, setRecords] = useState<OrgEmailDomainRecord[]>([]);
  const [newDomain, setNewDomain] = useState("");
  const [adding, setAdding] = useState(false);
  const [verifyingDomain, setVerifyingDomain] = useState("");
  const [deletingDomain, setDeletingDomain] = useState("");
  const [savingRestrict, setSavingRestrict] = useState(false);
  const [restrictRegister, setRestrictRegister] = useState(
    Boolean(organization.settings?.restrict_email_domain_platform_register),
  );

  const loadDomains = useCallback(async () => {
    setLoading(true);
    try {
      const res = await orgApi.listEmailDomains(orgId);
      setRecords(res.items || []);
      setRestrictRegister(
        Boolean(res.restrict_email_domain_platform_register),
      );
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void loadDomains();
  }, [loadDomains]);

  useEffect(() => {
    setRestrictRegister(
      Boolean(organization.settings?.restrict_email_domain_platform_register),
    );
  }, [organization.settings?.restrict_email_domain_platform_register]);

  const verifiedDomains = useMemo(
    () =>
      records
        .filter((item) => item.status === "verified")
        .map((item) => item.domain),
    [records],
  );

  async function handleAddDomain() {
    const cleaned = newDomain.trim().toLowerCase().replace(/^@+/, "");
    if (!cleaned) return;
    setAdding(true);
    try {
      await orgApi.addEmailDomain(orgId, cleaned);
      setNewDomain("");
      messageApi.success(t("orgWorkspace.emailDomainAddedPending"));
      await loadDomains();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setAdding(false);
    }
  }

  async function handleVerifyDomain(domainName: string) {
    setVerifyingDomain(domainName);
    try {
      await orgApi.verifyEmailDomain(orgId, domainName);
      messageApi.success(
        t("orgWorkspace.emailDomainVerifySuccess", { domain: domainName }),
      );
      await Promise.all([loadDomains(), onUpdated()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setVerifyingDomain("");
    }
  }

  async function handleDeleteDomain(domainName: string) {
    setDeletingDomain(domainName);
    try {
      await orgApi.deleteEmailDomain(orgId, domainName);
      messageApi.success(
        t("orgWorkspace.emailDomainRemoved", { domain: domainName }),
      );
      await Promise.all([loadDomains(), onUpdated()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setDeletingDomain("");
    }
  }

  async function handleToggleRestrict(checked: boolean) {
    setSavingRestrict(true);
    try {
      await orgApi.updateSettings(orgId, {
        name: organization.name,
        slug: organization.slug,
        description: organization.description || "",
        settings: {
          require_mfa: organization.settings?.require_mfa ?? false,
          enable_password_login:
            organization.settings?.enable_password_login ?? true,
          enable_email_otp_login:
            organization.settings?.enable_email_otp_login ?? true,
          enable_magic_link_login:
            organization.settings?.enable_magic_link_login ?? true,
          enable_passkey_login:
            organization.settings?.enable_passkey_login ?? true,
          restrict_app_login_to_org:
            organization.settings?.restrict_app_login_to_org ?? false,
          allowed_email_domains: verifiedDomains,
          restrict_email_domain_platform_register:
            verifiedDomains.length > 0 && checked,
        },
      });
      setRestrictRegister(verifiedDomains.length > 0 && checked);
      messageApi.success(t("orgWorkspace.saved"));
      await onUpdated();
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSavingRestrict(false);
    }
  }

  return (
    <>
      {contextHolder}
      <Row gutter={[20, 20]} align="top">
        <Col xs={24} lg={12}>
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Alert
              type="info"
              showIcon
              message={t("orgWorkspace.dnsVerificationBannerTitle")}
              description={t("orgWorkspace.dnsVerificationBannerDesc")}
            />

            {canWrite ? (
              <Space.Compact style={{ width: "100%" }}>
                <Input
                  placeholder={t("orgWorkspace.enterpriseEmailDomainsPlaceholder")}
                  value={newDomain}
                  disabled={adding}
                  onChange={(e) => setNewDomain(e.target.value)}
                  onPressEnter={() => void handleAddDomain()}
                />
                <Button
                  type="primary"
                  icon={<PlusOutlined />}
                  loading={adding}
                  disabled={!newDomain.trim()}
                  onClick={() => void handleAddDomain()}
                >
                  {t("orgWorkspace.addEmailDomainBtn")}
                </Button>
              </Space.Compact>
            ) : null}

            {loading ? (
              <div style={{ padding: 32, textAlign: "center" }}>
                <Spin />
              </div>
            ) : records.length === 0 ? (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={t("orgWorkspace.emailDomainsEmpty")}
              />
            ) : (
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                {records.map((rec) => {
                  const isVerified = rec.status === "verified";
                  return (
                    <Card
                      key={rec.domain}
                      size="small"
                      style={{
                        borderRadius: 12,
                        borderColor: isVerified ? "#b7eb8f" : "#ffe58f",
                      }}
                    >
                      <Space direction="vertical" size={10} style={{ width: "100%" }}>
                        <div
                          style={{
                            display: "flex",
                            justifyContent: "space-between",
                            alignItems: "center",
                            gap: 12,
                            flexWrap: "wrap",
                          }}
                        >
                          <Space size={8} wrap>
                            <Typography.Text strong style={{ fontSize: 15 }}>
                              {rec.domain}
                            </Typography.Text>
                            {isVerified ? (
                              <Tag color="success" icon={<CheckCircleOutlined />}>
                                {t("orgWorkspace.emailDomainStatusVerified")}
                              </Tag>
                            ) : (
                              <Tag color="warning" icon={<ClockCircleOutlined />}>
                                {t("orgWorkspace.emailDomainStatusPending")}
                              </Tag>
                            )}
                          </Space>
                          {canWrite ? (
                            <Space size={8} wrap>
                              {!isVerified ? (
                                <Button
                                  type="primary"
                                  size="small"
                                  icon={<SafetyCertificateOutlined />}
                                  loading={verifyingDomain === rec.domain}
                                  onClick={() => void handleVerifyDomain(rec.domain)}
                                >
                                  {t("orgWorkspace.verifyDnsTxtBtn")}
                                </Button>
                              ) : null}
                              <Popconfirm
                                title={t("orgWorkspace.removeEmailDomainConfirm", {
                                  domain: rec.domain,
                                })}
                                okText={t("common.confirm")}
                                cancelText={t("common.cancel")}
                                okButtonProps={{
                                  danger: true,
                                  loading: deletingDomain === rec.domain,
                                }}
                                onConfirm={() => void handleDeleteDomain(rec.domain)}
                              >
                                <Button
                                  size="small"
                                  danger
                                  icon={<DeleteOutlined />}
                                  loading={deletingDomain === rec.domain}
                                >
                                  {t("orgWorkspace.removeEmailDomainBtn")}
                                </Button>
                              </Popconfirm>
                            </Space>
                          ) : null}
                        </div>

                        {!isVerified && rec.dns_txt_value ? (
                          <div
                            style={{
                              background: "#fafafa",
                              border: "1px solid #f0f0f0",
                              borderRadius: 8,
                              padding: 12,
                            }}
                          >
                            <Typography.Text
                              type="secondary"
                              style={{ display: "block", marginBottom: 8, fontSize: 12 }}
                            >
                              {t("orgWorkspace.dnsTxtInstruction")}
                            </Typography.Text>
                            <Space direction="vertical" size={6} style={{ width: "100%" }}>
                              <div
                                style={{
                                  display: "flex",
                                  justifyContent: "space-between",
                                  alignItems: "center",
                                  gap: 12,
                                }}
                              >
                                <div style={{ minWidth: 0, flex: 1, wordBreak: "break-all" }}>
                                  <Typography.Text
                                    type="secondary"
                                    style={{ fontSize: 12, marginRight: 8 }}
                                  >
                                    {t("orgWorkspace.dnsTxtHostLabel")}:
                                  </Typography.Text>
                                  <Typography.Text code>{rec.dns_txt_host}</Typography.Text>
                                </div>
                                <Typography.Text
                                  copyable={{ text: rec.dns_txt_host }}
                                  style={{ flexShrink: 0 }}
                                />
                              </div>
                              <div
                                style={{
                                  display: "flex",
                                  justifyContent: "space-between",
                                  alignItems: "center",
                                  gap: 12,
                                }}
                              >
                                <div style={{ minWidth: 0, flex: 1, wordBreak: "break-all" }}>
                                  <Typography.Text
                                    type="secondary"
                                    style={{ fontSize: 12, marginRight: 8 }}
                                  >
                                    {t("orgWorkspace.dnsTxtValueLabel")}:
                                  </Typography.Text>
                                  <Typography.Text code>{rec.dns_txt_value}</Typography.Text>
                                </div>
                                <Typography.Text
                                  copyable={{ text: rec.dns_txt_value || "" }}
                                  style={{ flexShrink: 0 }}
                                />
                              </div>
                            </Space>
                          </div>
                        ) : null}
                      </Space>
                    </Card>
                  );
                })}
              </Space>
            )}
          </Space>
        </Col>

        <Col xs={24} lg={12}>
          <Card
            size="small"
            style={{
              borderRadius: 12,
              background: "#fafafa",
              borderColor: "#f0f0f0",
            }}
            styles={{ body: { padding: 16 } }}
          >
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "flex-start",
                gap: 16,
              }}
            >
              <div>
                <Typography.Text strong style={{ display: "block", marginBottom: 6 }}>
                  {t("orgWorkspace.restrictEmailDomainPlatformRegisterLabel")}
                </Typography.Text>
                <Typography.Text type="secondary" style={{ fontSize: 13 }}>
                  {t("orgWorkspace.restrictEmailDomainPlatformRegisterTooltip")}
                </Typography.Text>
              </div>
              <Switch
                checked={verifiedDomains.length > 0 && restrictRegister}
                loading={savingRestrict}
                disabled={!canWrite || verifiedDomains.length === 0}
                onChange={(checked) => void handleToggleRestrict(checked)}
              />
            </div>
          </Card>
        </Col>
      </Row>
    </>
  );
}
