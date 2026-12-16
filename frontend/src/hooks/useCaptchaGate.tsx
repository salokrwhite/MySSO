import { ReloadOutlined, SafetyCertificateOutlined } from "@ant-design/icons";
import { Button, Form, Input, Modal, Space, message } from "antd";
import { useCallback, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { translateCommonBackendError } from "../utils/authErrors";
import { fetchCaptchaChallenge, isCaptchaEnabled, translateCaptchaError, type CaptchaChallenge, type CaptchaContext, type CaptchaPayload } from "../utils/captcha";

type PendingRequest = {
  resolve: (payload: CaptchaPayload) => void;
  reject: (error: Error) => void;
};

export function useCaptchaGate() {
  const { t } = useTranslation();
  const [form] = Form.useForm<{ captcha: string }>();
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [challenge, setChallenge] = useState<CaptchaChallenge | null>(null);
  const pendingRef = useRef<PendingRequest | null>(null);
  const contextRef = useRef<CaptchaContext | null>(null);

  const loadChallenge = useCallback(async (context?: CaptchaContext) => {
    const nextContext = context || contextRef.current;
    if (!nextContext) {
      throw new Error("captcha context is required");
    }
    contextRef.current = nextContext;
    setLoading(true);
    try {
      const nextChallenge = await fetchCaptchaChallenge(nextContext);
      if (!nextChallenge) {
        return null;
      }
      setChallenge(nextChallenge);
      form.setFieldValue("captcha", "");
      return nextChallenge;
    } finally {
      setLoading(false);
    }
  }, [form]);

  const requestCaptcha = useCallback(async (context: CaptchaContext): Promise<CaptchaPayload> => {
    if (!(await isCaptchaEnabled())) {
      return {};
    }
    const nextChallenge = await loadChallenge(context);
    if (!nextChallenge) {
      return {};
    }
    setOpen(true);
    return new Promise<CaptchaPayload>((resolve, reject) => {
      pendingRef.current = { resolve, reject };
    });
  }, [loadChallenge]);

  const handleCancel = useCallback(() => {
    pendingRef.current?.reject(new Error("captcha cancelled"));
    pendingRef.current = null;
    setOpen(false);
  }, []);

  const handleOk = useCallback(async () => {
    const values = await form.validateFields();
    if (!challenge?.ticket) {
      await loadChallenge();
      return;
    }
    pendingRef.current?.resolve({
      captcha: values.captcha,
      captcha_ticket: challenge.ticket,
      captcha_challenge: challenge.challenge,
      captcha_sign: challenge.sign,
    });
    pendingRef.current = null;
    setOpen(false);
  }, [challenge?.ticket, form, loadChallenge]);

  const handleRefresh = useCallback(() => {
    void loadChallenge().catch((err: unknown) => {
      const rawMessage = err instanceof Error ? err.message : "";
      const translated = rawMessage
        ? translateCaptchaError(rawMessage, t) ||
          translateCommonBackendError(rawMessage, t)
        : null;
      void message.error(translated || rawMessage || t("captcha.challengeInvalidOrExpired"));
    });
  }, [loadChallenge, t]);

  const modal = useMemo(
    () => (
      <Modal
        className="captcha-modal"
        classNames={{ container: "auth-card--glass" }}
        mask={{ blur: false }}
        styles={{
          mask: {
            backgroundColor: "rgba(230, 239, 251, 0.42)",
          },
        }}
        centered
        width={400}
        title={
          <span className="captcha-modal__title">
            <SafetyCertificateOutlined className="captcha-modal__title-icon" />
            <span>{t("captcha.securityVerification")}</span>
          </span>
        }
        open={open}
        onOk={() => void handleOk()}
        onCancel={handleCancel}
        okText={t("common.confirm")}
        cancelText={t("common.cancel")}
        okButtonProps={{ size: "large" }}
        cancelButtonProps={{ size: "large" }}
        confirmLoading={loading}
        destroyOnClose
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <div className="captcha-modal__preview-row">
            <div className="captcha-modal__image-box">
              {challenge?.image ? (
                <img
                  src={challenge.image}
                  alt={t("captcha.imageCaptcha")}
                  className="captcha-modal__image"
                />
              ) : null}
            </div>
            <Button
              size="large"
              icon={<ReloadOutlined />}
              className="captcha-modal__refresh-btn"
              onClick={handleRefresh}
              loading={loading}
            >
              {t("captcha.refresh")}
            </Button>
          </div>
          <Form form={form} layout="vertical">
            <Form.Item
              name="captcha"
              label={t("captcha.imageCaptcha")}
              style={{ marginBottom: 4 }}
              rules={[{ required: true, message: t("captcha.imageCaptchaRequired") }]}
            >
              <Input
                size="large"
                autoComplete="off"
                autoFocus
                placeholder={t("captcha.imageCaptchaRequired")}
                onPressEnter={() => void handleOk()}
              />
            </Form.Item>
          </Form>
        </Space>
      </Modal>
    ),
    [challenge?.image, form, handleCancel, handleOk, handleRefresh, loading, open, t]
  );

  return { requestCaptcha, captchaModal: modal };
}
