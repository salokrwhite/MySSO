import type { ReactNode } from "react";
import { Button, Form, Input, Space } from "antd";
import type { FormInstance } from "antd/es/form";
import { useTranslation } from "react-i18next";

export type CurrentPasswordMfaFieldsProps = {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  form: FormInstance<any>;
  requiresCurrentCode?: boolean;
  currentMFAMethod?: string;
  sendingCurrentCode?: boolean;
  currentCodeRemainingSeconds?: number;
  onSendCurrentCode?: (currentPassword: string) => void;
  mfaExtra?: ReactNode;
  mfaHtmlFor?: string;
  useTotpRecoveryPlaceholder?: boolean;
};

export function CurrentPasswordMfaFields({
  form,
  requiresCurrentCode = false,
  currentMFAMethod,
  sendingCurrentCode = false,
  currentCodeRemainingSeconds = 0,
  onSendCurrentCode,
  mfaExtra,
  mfaHtmlFor,
  useTotpRecoveryPlaceholder = false,
}: CurrentPasswordMfaFieldsProps) {
  const { t } = useTranslation();
  const currentCodeSendable = Boolean(
    requiresCurrentCode &&
      (currentMFAMethod === "email" || currentMFAMethod === "sms") &&
      onSendCurrentCode,
  );
  const nonSendablePlaceholder =
    useTotpRecoveryPlaceholder && currentMFAMethod === "totp"
      ? t("security.totpCodeOrRecoveryPlaceholder")
      : t("security.currentMfaCodePlaceholder");

  return (
    <>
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
          htmlFor={mfaHtmlFor}
          extra={mfaExtra}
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
                    .then((values: { current_password: string }) => {
                      onSendCurrentCode?.(values.current_password);
                    })
                    .catch(() => undefined);
                }}
              >
                {currentCodeRemainingSeconds > 0
                  ? `${currentCodeRemainingSeconds}s`
                  : t(
                      currentMFAMethod === "sms"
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
                placeholder={nonSendablePlaceholder}
              />
            </Form.Item>
          )}
        </Form.Item>
      ) : null}
    </>
  );
}
