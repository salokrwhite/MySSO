import { DesktopOutlined, KeyOutlined, LaptopOutlined, LockOutlined, MailOutlined, MobileOutlined, SafetyCertificateOutlined } from "@ant-design/icons";
import { Button, Space, Switch, Typography } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { CurrentUser, PasskeyItem } from "../types";
import { formatDateTime } from "../../../utils/dateTime";
import { ActiveSessionsModal } from "./ActiveSessionsModal";

type SecuritySectionProps = {
  user?: CurrentUser;
  phoneVerificationEnabled: boolean;
  totpMFAEnabled?: boolean;
  onEditPhone: () => void;
  onEditEmail: () => void;
  onEditPassword: () => void;
  onToggleMFA: (checked: boolean) => void;
  onChangeMFAMethod?: () => void;
  onRegenerateRecoveryCodes?: () => void;
  mfaUpdating: boolean;
  passkeys: PasskeyItem[];
  passkeySupported: boolean;
  passkeyLoginEnabled: boolean;
  onAddPasskey: () => void;
  onDeletePasskey: (id: string) => void;
};

export function SecuritySection({
  user,
  phoneVerificationEnabled,
  totpMFAEnabled = true,
  onEditPhone,
  onEditEmail,
  onEditPassword,
  onToggleMFA,
  onChangeMFAMethod,
  onRegenerateRecoveryCodes,
  mfaUpdating,
  passkeys,
  passkeySupported,
  passkeyLoginEnabled,
  onAddPasskey,
  onDeletePasskey
}: SecuritySectionProps) {
  const { t } = useTranslation();
  const [sessionsModalOpen, setSessionsModalOpen] = useState(false);
  const showPhoneLoginMethod = phoneVerificationEnabled && (user?.country || "").trim().toUpperCase() === "CN";
  const hasEmail = Boolean(user?.email);
  const hasPhone = phoneVerificationEnabled && Boolean(user?.phone);
  const canConfigureMFA = hasEmail || hasPhone || totpMFAEnabled || Boolean(user?.mfa_enabled);
  const effectiveMFAMethod =
    user?.mfa_method === "sms" && !phoneVerificationEnabled
      ? "email"
      : user?.mfa_method;
  const mfaMethodLabel =
    effectiveMFAMethod === "sms"
      ? t("security.mfaMethodSMS")
      : effectiveMFAMethod === "email"
        ? t("security.mfaMethodEmail")
        : effectiveMFAMethod === "totp"
          ? t("security.mfaMethodTOTP")
          : t("common.unsetShort");

  return (
    <div className="account-panel">
      <div className="account-section">
        <Typography.Title level={3}>{t("security.loginMethods")}</Typography.Title>
        <div className="account-row-list">
          {showPhoneLoginMethod ? (
            <div className="account-info-row">
              <div className="account-info-main">
                <span className="account-info-icon icon-blue">
                  <MobileOutlined />
                </span>
                <div>
                  <Typography.Text strong>{t("security.phone")}</Typography.Text>
                  <Typography.Paragraph type="secondary">{t("security.phoneDesc")}</Typography.Paragraph>
                </div>
              </div>
              <Space size={12} wrap>
                <Typography.Text>{user?.phone || t("common.unsetShort")}</Typography.Text>
                <Button type="link" onClick={onEditPhone}>
                  {user?.phone ? t("common.edit") : t("security.bindPhone")}
                </Button>
              </Space>
            </div>
          ) : null}
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-blue">
                <MailOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.safeEmail")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.safeEmailDesc")}</Typography.Paragraph>
              </div>
            </div>
            <Space size={12} wrap>
              <Typography.Text>{user?.email || "-"}</Typography.Text>
              <Button type="link" onClick={onEditEmail}>
                {t("common.edit")}
              </Button>
            </Space>
          </div>
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-orange">
                <LockOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.changePassword")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.changePasswordDesc")}</Typography.Paragraph>
              </div>
            </div>
            <Button type="link" onClick={onEditPassword}>
              {t("common.edit")}
            </Button>
          </div>
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-green">
                <SafetyCertificateOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.mfa")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.mfaDesc")}</Typography.Paragraph>
                {Boolean(user?.mfa_enabled) ? (
                  <Space size={8} wrap>
                    <Typography.Text type="secondary">{mfaMethodLabel}</Typography.Text>
                    {user?.mfa_method === "totp" ? (
                      <Typography.Text type="secondary">
                        ·{" "}
                        {t("security.recoveryCodesRemaining", {
                          count: user?.mfa_recovery_codes_remaining ?? 0,
                        })}
                      </Typography.Text>
                    ) : null}
                  </Space>
                ) : null}
              </div>
            </div>
            <Space size={8} wrap>
              {Boolean(user?.mfa_enabled) && user?.mfa_method === "totp" && onRegenerateRecoveryCodes ? (
                <Button type="link" size="small" onClick={onRegenerateRecoveryCodes}>
                  {t("security.regenerateRecoveryCodes")}
                </Button>
              ) : null}
              {Boolean(user?.mfa_enabled) && onChangeMFAMethod ? (
                <Button type="link" size="small" onClick={onChangeMFAMethod}>
                  {t("security.changeMfaMethod")}
                </Button>
              ) : null}
              <Switch checked={Boolean(user?.mfa_enabled)} loading={mfaUpdating} disabled={!canConfigureMFA} onChange={onToggleMFA} />
            </Space>
          </div>
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-blue">
                <KeyOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.passkeys")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.passkeysDesc")}</Typography.Paragraph>
                <Typography.Text type="secondary">
                  {!passkeyLoginEnabled
                    ? t("security.passkeyUnavailable")
                    : passkeys.length > 0
                      ? `${passkeys.length}`
                      : t("security.passkeyEmpty")}
                </Typography.Text>
              </div>
            </div>
            {passkeyLoginEnabled ? (
              <Button type="link" disabled={!passkeySupported} onClick={onAddPasskey}>
                {t("security.addPasskey")}
              </Button>
            ) : null}
          </div>
          {passkeyLoginEnabled
            ? passkeys.map((passkey) => (
                <div className="account-info-row" key={passkey.id}>
                  <div className="account-info-main">
                    <span className="account-info-icon icon-green">
                      <KeyOutlined />
                    </span>
                    <div>
                      <Typography.Text strong>{passkey.name}</Typography.Text>
                      <Typography.Paragraph type="secondary">
                        {t("security.passkeyCreatedAt")}: {formatDateTime(passkey.created_at)}
                      </Typography.Paragraph>
                      <Typography.Text type="secondary">
                        {t("security.passkeyLastUsed")}: {passkey.last_used_at ? formatDateTime(passkey.last_used_at) : t("common.noRecord")}
                      </Typography.Text>
                      <Typography.Text type="secondary">
                        {t("security.passkeyLastUsedIP")}: {passkey.last_used_ip || t("common.noRecord")}
                      </Typography.Text>
                    </div>
                  </div>
                  <Button danger type="link" onClick={() => onDeletePasskey(passkey.id)}>
                    {t("security.deletePasskey")}
                  </Button>
                </div>
              ))
            : null}
        </div>
      </div>

      <div className="account-section">
        <Typography.Title level={3}>{t("security.accountSecurity")}</Typography.Title>
        <div className="account-row-list">
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-warm">
                <DesktopOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.recentLogin")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.recentLoginDesc")}</Typography.Paragraph>
              </div>
            </div>
            <div className="account-info-side">
              <Typography.Text>{user?.last_login_at ? formatDateTime(user.last_login_at) : t("common.noRecord")}</Typography.Text>
              <Typography.Text type="secondary">{user?.last_device_ip || ""}</Typography.Text>
            </div>
          </div>
          <div className="account-info-row">
            <div className="account-info-main">
              <span className="account-info-icon icon-blue">
                <LaptopOutlined />
              </span>
              <div>
                <Typography.Text strong>{t("security.activeSessionsTitle")}</Typography.Text>
                <Typography.Paragraph type="secondary">{t("security.activeSessionsDesc")}</Typography.Paragraph>
              </div>
            </div>
            <div className="account-info-side">
              <Button type="link" onClick={() => setSessionsModalOpen(true)}>
                {t("security.manageSessionsBtn")}
              </Button>
            </div>
          </div>
        </div>
      </div>
      <ActiveSessionsModal
        open={sessionsModalOpen}
        onClose={() => setSessionsModalOpen(false)}
      />
    </div>
  );
}
