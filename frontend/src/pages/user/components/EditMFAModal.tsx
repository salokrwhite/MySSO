import { Button, Form, Input, Modal, Radio, Space, Typography } from "antd";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { TOTPSetupPanel, type TOTPSetupData } from "../../../components/TOTPSetupPanel";

type MFAMethod = "email" | "sms" | "totp";

type MFAFormValues = {
  method?: MFAMethod;
  current_password: string;
  current_mfa_code?: string;
  target_mfa_code?: string;
  totp_setup_token?: string;
};

type EditMFAModalProps = {
  open: boolean;
  saving: boolean;
  hasEmail: boolean;
  hasPhone: boolean;
  totpEnabled?: boolean;
  totpSetup?: TOTPSetupData | null;
  loadingTotpSetup?: boolean;
  currentMethod?: string;
  mode: "enable" | "disable";
  requiresCurrentCode: boolean;
  sendingCurrentCode: boolean;
  currentCodeRemainingSeconds: number;
  sendingTargetCode?: boolean;
  getTargetCodeRemainingSeconds?: (method: "email" | "sms") => number;
  onSave: (values: MFAFormValues) => void;
  onSendCurrentCode: (currentPassword: string) => void;
  onSendTargetCode?: (currentPassword: string, method: "email" | "sms") => void;
  onPrepareTOTPSetup?: (currentPassword: string) => void;
  onCancel: () => void;
};

export function EditMFAModal({
  open,
  saving,
  hasEmail,
  hasPhone,
  totpEnabled = true,
  totpSetup = null,
  loadingTotpSetup = false,
  currentMethod,
  mode,
  requiresCurrentCode,
  sendingCurrentCode,
  currentCodeRemainingSeconds,
  sendingTargetCode = false,
  getTargetCodeRemainingSeconds,
  onSave,
  onSendCurrentCode,
  onSendTargetCode,
  onPrepareTOTPSetup,
  onCancel,
}: EditMFAModalProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<MFAFormValues>();
  const selectedMethod = Form.useWatch("method", form);
  const currentCodeSendable =
    requiresCurrentCode && (currentMethod === "email" || currentMethod === "sms");
  const isTotpSelected = mode === "enable" && selectedMethod === "totp";
  const requiresTargetCode =
    mode === "enable" &&
    Boolean(selectedMethod) &&
    (selectedMethod === "totp" ||
      !requiresCurrentCode ||
      selectedMethod !== currentMethod);
  const targetRemainingSeconds =
    selectedMethod &&
    (selectedMethod === "email" || selectedMethod === "sms") &&
    getTargetCodeRemainingSeconds
      ? getTargetCodeRemainingSeconds(selectedMethod)
      : 0;
  const isSwitchingMethod = mode === "enable" && requiresCurrentCode;
  const modalTitle =
    mode === "disable"
      ? t("security.mfaTitleDisable")
      : isSwitchingMethod
        ? t("security.mfaTitleSwitch")
        : t("security.mfaTitleEnable");
  const modalHint =
    mode === "disable"
      ? t("security.mfaHintDisable")
      : isSwitchingMethod
        ? t("security.mfaHintSwitch")
        : t("security.mfaHintEnable");
  const currentMFAHint =
    currentMethod === "sms"
      ? t("security.currentMfaCodeHintSMS")
      : currentMethod === "email"
        ? t("security.currentMfaCodeHintEmail")
        : currentMethod === "totp"
          ? t("security.currentMfaCodeHintTOTP")
          : t("security.currentMfaCodeHintManual");

  useEffect(() => {
    if (open) {
      const availableMethods: MFAMethod[] = [
        ...(hasEmail ? (["email"] as const) : []),
        ...(hasPhone ? (["sms"] as const) : []),
        ...(totpEnabled ? (["totp"] as const) : []),
      ];
      let defaultMethod: MFAMethod | undefined;
      if (mode === "enable") {
        if (requiresCurrentCode) {
          defaultMethod =
            availableMethods.find((m) => m !== currentMethod) ||
            availableMethods[0];
        } else {
          defaultMethod = availableMethods[0];
        }
      }
      form.setFieldsValue({
        method: defaultMethod,
        current_password: "",
        current_mfa_code: "",
        target_mfa_code: "",
      });
      return;
    }
    form.resetFields();
  }, [currentMethod, form, hasEmail, hasPhone, mode, open, requiresCurrentCode, totpEnabled]);

  function triggerPrepareTOTP() {
    if (!onPrepareTOTPSetup) {
      return;
    }
    void form
      .validateFields(["current_password"])
      .then((values) => {
        onPrepareTOTPSetup(values.current_password);
      })
      .catch(() => undefined);
  }

  return (
    <Modal
      title={modalTitle}
      open={open}
      forceRender
      okText={saving ? t("common.saving") : t("common.save")}
      cancelText={t("common.cancel")}
      confirmLoading={saving}
      okButtonProps={{
        disabled: isTotpSelected && !totpSetup?.setup_token,
      }}
      onOk={() => {
        void form.validateFields().then((values) =>
          onSave({
            ...values,
            ...(isTotpSelected && totpSetup
              ? { totp_setup_token: totpSetup.setup_token }
              : {}),
          }),
        );
      }}
      onCancel={onCancel}
    >
      <Space direction="vertical" size={16} style={{ width: "100%" }}>
        <Typography.Text type="secondary">{modalHint}</Typography.Text>
        <Form form={form} layout="vertical">
          <Form.Item
            name="current_password"
            label={t("security.currentPassword")}
            rules={[
              {
                required: true,
                message: t("security.currentPasswordPlaceholder"),
              },
            ]}
          >
            <Input.Password
              autoComplete="current-password"
              placeholder={t("security.currentPasswordPlaceholder")}
            />
          </Form.Item>

          {requiresCurrentCode ? (
            <Form.Item
              label={t("security.currentMfaCode")}
              extra={currentMFAHint}
              required
            >
              {currentCodeSendable ? (
                <Space.Compact style={{ width: "100%" }}>
                  <Form.Item
                    name="current_mfa_code"
                    noStyle
                    rules={[
                      {
                        required: true,
                        message: t("security.currentMfaCodePlaceholder"),
                      },
                    ]}
                  >
                    <Input
                      autoComplete="one-time-code"
                      placeholder={t("security.currentMfaCodePlaceholder")}
                    />
                  </Form.Item>
                  <Button
                    loading={sendingCurrentCode}
                    disabled={currentCodeRemainingSeconds > 0}
                    onClick={() => {
                      void form
                        .validateFields(["current_password"])
                        .then((values) => {
                          onSendCurrentCode(values.current_password);
                        })
                        .catch(() => undefined);
                    }}
                  >
                    {currentCodeRemainingSeconds > 0
                      ? `${currentCodeRemainingSeconds}s`
                      : t(
                          currentMethod === "sms"
                            ? "auth.sendPhoneOtpCode"
                            : "auth.sendOtpCode",
                        )}
                  </Button>
                </Space.Compact>
              ) : (
                <Form.Item
                  name="current_mfa_code"
                  noStyle
                  rules={[
                    {
                      required: true,
                      message: t("security.currentMfaCodePlaceholder"),
                    },
                  ]}
                >
                  <Input
                    autoComplete="one-time-code"
                    placeholder={
                      currentMethod === "totp"
                        ? t("security.totpCodeOrRecoveryPlaceholder")
                        : t("security.currentMfaCodePlaceholder")
                    }
                  />
                </Form.Item>
              )}
            </Form.Item>
          ) : null}

          {mode === "enable" ? (
            <>
              <Form.Item>
                <div
                  id="edit-mfa-method-label"
                  style={{ marginBottom: 8, lineHeight: 1.5 }}
                >
                  <span style={{ color: "#ff4d4f", marginInlineEnd: 4 }}>*</span>
                  {t("security.mfaMethod")}
                </div>
                <Form.Item name="method" noStyle rules={[{ required: true }]}>
                  <Radio.Group
                    aria-labelledby="edit-mfa-method-label"
                    onChange={() => {
                      form.setFieldValue("target_mfa_code", "");
                    }}
                  >
                    <Space direction="vertical" size={12}>
                      {hasEmail ? (
                        <Radio value="email">{t("security.mfaMethodEmail")}</Radio>
                      ) : null}
                      {hasPhone ? (
                        <Radio value="sms">{t("security.mfaMethodSMS")}</Radio>
                      ) : null}
                      {totpEnabled ? (
                        <Radio value="totp">
                          {t("security.mfaMethodTOTP")}
                        </Radio>
                      ) : null}
                    </Space>
                  </Radio.Group>
                </Form.Item>
              </Form.Item>

              {isTotpSelected ? (
                <Space direction="vertical" size={14} style={{ width: "100%" }}>
                  {!totpSetup && !loadingTotpSetup ? (
                    <Button
                      type="dashed"
                      block
                      onClick={triggerPrepareTOTP}
                    >
                      {t("security.totpGenerateQrButton")}
                    </Button>
                  ) : (
                    <TOTPSetupPanel
                      setup={totpSetup}
                      loading={loadingTotpSetup}
                      onRefresh={triggerPrepareTOTP}
                    />
                  )}
                  {totpSetup ? (
                    <Form.Item
                      name="target_mfa_code"
                      label={t("security.totpCodeLabel")}
                      style={{ marginBottom: 0 }}
                      rules={[
                        {
                          required: true,
                          message: t("security.totpCodePlaceholder"),
                        },
                      ]}
                    >
                      <Input
                        maxLength={6}
                        autoComplete="one-time-code"
                        placeholder={t("security.totpCodePlaceholder")}
                      />
                    </Form.Item>
                  ) : null}
                </Space>
              ) : requiresTargetCode &&
                (selectedMethod === "email" || selectedMethod === "sms") ? (
                <Form.Item
                  label={
                    selectedMethod === "sms"
                      ? t("security.smsCode")
                      : t("security.emailCode")
                  }
                  required
                >
                  <Space.Compact style={{ width: "100%" }}>
                    <Form.Item
                      name="target_mfa_code"
                      noStyle
                      rules={[
                        {
                          required: true,
                          message:
                            selectedMethod === "sms"
                              ? t("security.smsCodePlaceholder")
                              : t("security.emailCodePlaceholder"),
                        },
                      ]}
                    >
                      <Input
                        autoComplete="one-time-code"
                        placeholder={
                          selectedMethod === "sms"
                            ? t("security.smsCodePlaceholder")
                            : t("security.emailCodePlaceholder")
                        }
                      />
                    </Form.Item>
                    <Button
                      loading={sendingTargetCode}
                      disabled={targetRemainingSeconds > 0}
                      onClick={() => {
                        void form
                          .validateFields(["current_password"])
                          .then((values) => {
                            onSendTargetCode?.(
                              values.current_password,
                              selectedMethod,
                            );
                          })
                          .catch(() => undefined);
                      }}
                    >
                      {targetRemainingSeconds > 0
                        ? `${targetRemainingSeconds}s`
                        : t(
                            selectedMethod === "sms"
                              ? "auth.sendPhoneOtpCode"
                              : "auth.sendOtpCode",
                          )}
                    </Button>
                  </Space.Compact>
                </Form.Item>
              ) : null}
            </>
          ) : null}
        </Form>
      </Space>
    </Modal>
  );
}
