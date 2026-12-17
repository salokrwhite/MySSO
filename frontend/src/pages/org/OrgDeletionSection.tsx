import {
  CheckCircleFilled,
  CloseCircleFilled,
  DeleteOutlined,
  ExclamationCircleOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import {
  Alert,
  Button,
  Checkbox,
  Divider,
  Grid,
  Input,
  Modal,
  Space,
  Spin,
  Steps,
  Typography,
  message,
} from "antd";
import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { orgApi } from "./services/orgApi";
import { formatDateTime } from "../../utils/dateTime";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import type { OrganizationItem, OrgDeletionCheck } from "./types";

type OrgDeletionSectionProps = {
  orgId: string;
  organization: OrganizationItem | null;
  onUpdated: () => Promise<void>;
  hideDivider?: boolean;
};

export function OrgDeletionSection({
  orgId,
  organization,
  onUpdated,
  hideDivider = false,
}: OrgDeletionSectionProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const navigate = useNavigate();
  const [messageApi, contextHolder] = message.useMessage();
  const [check, setCheck] = useState<OrgDeletionCheck | null>(null);
  const [checking, setChecking] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [wizardOpen, setWizardOpen] = useState(false);
  const [step, setStep] = useState(0);
  const [acknowledged, setAcknowledged] = useState(false);
  const [confirmInput, setConfirmInput] = useState("");

  const runSystemCheck = useCallback(async () => {
    setChecking(true);
    try {
      const res = await orgApi.getDeletionCheck(orgId);
      setCheck(res);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setChecking(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void orgApi
      .getDeletionCheck(orgId)
      .then(setCheck)
      .catch(() => undefined);
  }, [orgId]);

  const scheduledAt =
    check?.deletion_scheduled_at || organization?.deletion_scheduled_at || "";
  const formattedScheduledTime = scheduledAt
    ? formatDateTime(scheduledAt)
    : "";

  const confirmMatches =
    Boolean(organization) &&
    (confirmInput.trim().toLowerCase() ===
      (organization?.name || "").trim().toLowerCase() ||
      confirmInput.trim().toLowerCase() ===
        (organization?.slug || "").trim().toLowerCase());

  const allChecksPassed = Boolean(
    check &&
      check.is_owner &&
      check.app_count === 0 &&
      check.other_member_count === 0 &&
      !check.deletion_scheduled_at,
  );

  function openWizard() {
    setStep(0);
    setAcknowledged(false);
    setConfirmInput("");
    setWizardOpen(true);
  }

  function closeWizard() {
    if (submitting) return;
    setWizardOpen(false);
    setStep(0);
    setAcknowledged(false);
    setConfirmInput("");
  }

  async function handleRequestDeletion() {
    setSubmitting(true);
    try {
      await orgApi.requestDeletion(orgId, confirmInput.trim());
      messageApi.success(t("orgWorkspace.deleteOrgRequestSuccess"));
      setWizardOpen(false);
      setStep(0);
      setAcknowledged(false);
      setConfirmInput("");
      await Promise.all([runSystemCheck(), onUpdated()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmitting(false);
    }
  }

  async function handleCancelDeletion() {
    setSubmitting(true);
    try {
      await orgApi.cancelDeletion(orgId);
      messageApi.success(t("orgWorkspace.deleteOrgCancelSuccess"));
      await Promise.all([runSystemCheck(), onUpdated()]);
    } catch (err) {
      messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
    } finally {
      setSubmitting(false);
    }
  }

  function renderWizardFooter() {
    if (step === 0) {
      return (
        <Space>
          <Button onClick={closeWizard}>{t("common.cancel")}</Button>
          <Button
            type="primary"
            disabled={!acknowledged}
            onClick={() => {
              setStep(1);
              void runSystemCheck();
            }}
          >
            {t("orgWorkspace.deleteOrgNextStep")}
          </Button>
        </Space>
      );
    }
    if (step === 1) {
      return (
        <Space wrap>
          <Button onClick={() => setStep(0)}>
            {t("orgWorkspace.deleteOrgPrevStep")}
          </Button>
          <Button
            icon={<ReloadOutlined />}
            loading={checking}
            onClick={() => void runSystemCheck()}
          >
            {t("orgWorkspace.deleteOrgRecheckBtn")}
          </Button>
          <Button
            type="primary"
            disabled={checking || !allChecksPassed}
            onClick={() => setStep(2)}
          >
            {t("orgWorkspace.deleteOrgNextStep")}
          </Button>
        </Space>
      );
    }
    return (
      <Space wrap>
        <Button disabled={submitting} onClick={() => setStep(1)}>
          {t("orgWorkspace.deleteOrgPrevStep")}
        </Button>
        <Button
          danger
          type="primary"
          disabled={!confirmMatches}
          loading={submitting}
          onClick={() => void handleRequestDeletion()}
        >
          {t("orgWorkspace.deleteOrgConfirmBtn")}
        </Button>
      </Space>
    );
  }

  return (
    <div>
      {contextHolder}
      {!hideDivider ? <Divider style={{ margin: "24px 0 20px" }} /> : null}
      <Typography.Title level={5} type="danger" style={{ marginTop: 0, marginBottom: 8 }}>
        {t("orgWorkspace.dangerZoneTitle")}
      </Typography.Title>
      <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
        {t("orgWorkspace.deleteOrgDesc")}
      </Typography.Paragraph>

      {scheduledAt ? (
        <Alert
          type="error"
          showIcon
          icon={<ExclamationCircleOutlined />}
          title={t("orgWorkspace.deleteOrgScheduledTitle")}
          description={
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Text>
                {t("orgWorkspace.deleteOrgScheduledDesc", {
                  time: formattedScheduledTime,
                })}
              </Typography.Text>
              {check?.is_owner ? (
                <div>
                  <Button
                    type="primary"
                    loading={submitting}
                    onClick={() => void handleCancelDeletion()}
                  >
                    {t("orgWorkspace.deleteOrgCancelBtn")}
                  </Button>
                </div>
              ) : (
                <Typography.Text type="secondary">
                  {t("orgWorkspace.deleteOrgOwnerOnlyHint")}
                </Typography.Text>
              )}
            </Space>
          }
        />
      ) : (
        <Button
          danger
          type="primary"
          icon={<DeleteOutlined />}
          onClick={openWizard}
        >
          {t("orgWorkspace.deleteOrgRequestBtn")}
        </Button>
      )}

      <Modal
        open={wizardOpen}
        title={t("orgWorkspace.deleteOrgModalTitle")}
        width={isMobile ? "calc(100vw - 32px)" : 600}
        destroyOnHidden
        maskClosable={!submitting}
        onCancel={closeWizard}
        footer={renderWizardFooter()}
      >
        <Steps
          current={step}
          size="small"
          direction={isMobile ? "vertical" : "horizontal"}
          style={{ marginBottom: 24, marginTop: 8 }}
          items={[
            { title: t("orgWorkspace.deleteOrgStep1Title") },
            { title: t("orgWorkspace.deleteOrgStep2Title") },
            { title: t("orgWorkspace.deleteOrgStep3Title") },
          ]}
        />

        {step === 0 ? (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <Alert
              type="warning"
              showIcon
              title={t("orgWorkspace.deleteOrgModalWarning")}
            />
            <ul
              style={{
                margin: 0,
                paddingInlineStart: 20,
                display: "flex",
                flexDirection: "column",
                gap: 8,
                color: "rgba(0, 0, 0, 0.75)",
              }}
            >
              <li>{t("orgWorkspace.deleteOrgNotice1")}</li>
              <li>{t("orgWorkspace.deleteOrgNotice2")}</li>
              <li>{t("orgWorkspace.deleteOrgNotice3")}</li>
            </ul>
            <Checkbox
              checked={acknowledged}
              onChange={(e) => setAcknowledged(e.target.checked)}
            >
              {t("orgWorkspace.deleteOrgAckCheckbox")}
            </Checkbox>
          </Space>
        ) : step === 1 ? (
          checking ? (
            <div style={{ textAlign: "center", padding: "36px 0" }}>
              <Spin />
              <div style={{ marginTop: 12 }}>
                <Typography.Text type="secondary">
                  {t("orgWorkspace.deleteOrgChecking")}
                </Typography.Text>
              </div>
            </div>
          ) : check ? (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <div
                style={{
                  borderRadius: 12,
                  padding: "14px 16px",
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                  background: "#fafafa",
                  display: "flex",
                  flexDirection: "column",
                  gap: 12,
                }}
              >
                <Space size={8}>
                  {check.is_owner ? (
                    <CheckCircleFilled style={{ color: "#52c41a" }} />
                  ) : (
                    <CloseCircleFilled style={{ color: "#ff4d4f" }} />
                  )}
                  <Typography.Text>
                    {check.is_owner
                      ? t("orgWorkspace.deleteOrgCheckOwnerPass")
                      : t("orgWorkspace.deleteOrgCheckOwnerFail")}
                  </Typography.Text>
                </Space>

                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 12,
                    flexWrap: "wrap",
                  }}
                >
                  <Space size={8}>
                    {check.app_count === 0 ? (
                      <CheckCircleFilled style={{ color: "#52c41a" }} />
                    ) : (
                      <CloseCircleFilled style={{ color: "#ff4d4f" }} />
                    )}
                    <Typography.Text>
                      {check.app_count === 0
                        ? t("orgWorkspace.deleteOrgCheckAppsPass")
                        : t("orgWorkspace.deleteOrgCheckAppsFail", {
                            count: check.app_count,
                          })}
                    </Typography.Text>
                  </Space>
                  {check.app_count > 0 ? (
                    <Button
                      type="link"
                      size="small"
                      style={{ paddingInline: 0 }}
                      onClick={() => {
                        setWizardOpen(false);
                        navigate(`/org/${orgId}/apps`);
                      }}
                    >
                      {t("orgWorkspace.deleteOrgGoApps")}
                    </Button>
                  ) : null}
                </div>

                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 12,
                    flexWrap: "wrap",
                  }}
                >
                  <Space size={8}>
                    {check.other_member_count === 0 ? (
                      <CheckCircleFilled style={{ color: "#52c41a" }} />
                    ) : (
                      <CloseCircleFilled style={{ color: "#ff4d4f" }} />
                    )}
                    <Typography.Text>
                      {check.other_member_count === 0
                        ? t("orgWorkspace.deleteOrgCheckMembersPass")
                        : t("orgWorkspace.deleteOrgCheckMembersFail", {
                            count: check.other_member_count,
                          })}
                    </Typography.Text>
                  </Space>
                  {check.other_member_count > 0 ? (
                    <Button
                      type="link"
                      size="small"
                      style={{ paddingInline: 0 }}
                      onClick={() => {
                        setWizardOpen(false);
                        navigate(`/org/${orgId}/members`);
                      }}
                    >
                      {t("orgWorkspace.deleteOrgGoMembers")}
                    </Button>
                  ) : null}
                </div>
              </div>

              <Alert
                type={allChecksPassed ? "success" : "error"}
                showIcon
                title={
                  allChecksPassed
                    ? t("orgWorkspace.deleteOrgCheckAllPass")
                    : t("orgWorkspace.deleteOrgCheckFailedHint")
                }
              />
            </Space>
          ) : null
        ) : (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <Alert
              type="error"
              showIcon
              title={t("orgWorkspace.deleteOrgModalWarning")}
            />
            <div>
              <Typography.Paragraph style={{ marginBottom: 8 }}>
                {t("orgWorkspace.deleteOrgConfirmInputLabel", {
                  name: organization?.name || "",
                  slug: organization?.slug || "",
                })}
              </Typography.Paragraph>
              <Input
                value={confirmInput}
                onChange={(e) => setConfirmInput(e.target.value)}
                placeholder={t("orgWorkspace.deleteOrgConfirmPlaceholder")}
              />
            </div>
          </Space>
        )}
      </Modal>
    </div>
  );
}
