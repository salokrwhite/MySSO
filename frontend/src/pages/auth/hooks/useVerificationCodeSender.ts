import { useCallback } from "react";
import { ApiError } from "../../../api/client";
import {
  isCaptchaCancelledError,
  type CaptchaContext,
  type CaptchaPayload,
} from "../../../utils/captcha";

export type RequestCaptchaFn = (
  context: CaptchaContext,
) => Promise<CaptchaPayload>;

export type VerificationCodeSendSpec<
  TResult extends { cooldown_seconds?: number },
> = {
  captchaContext: CaptchaContext;
  setSending?: (sending: boolean) => void;
  send: (captchaPayload: CaptchaPayload) => Promise<TResult>;
  onCooldown?: (seconds: number, result?: TResult) => void;
  onSuccess?: (result: TResult) => void;
  onError: (error: unknown) => void;
};

function isCaptchaBackendError(error: unknown): boolean {
  if (!(error instanceof Error)) {
    return false;
  }
  const normalized = error.message.trim().toLowerCase();
  return (
    normalized === "captcha request rate limit exceeded" ||
    normalized === "captcha is invalid or expired" ||
    normalized === "captcha challenge is invalid or expired" ||
    normalized === "captcha context is required" ||
    normalized === "captcha is disabled"
  );
}

function extractOtpCooldownSeconds(error: unknown): number {
  if (!(error instanceof ApiError) || isCaptchaBackendError(error)) {
    return 0;
  }
  const retryAfterSeconds = Number(error.payload?.retry_after_seconds || 0);
  if (Number.isFinite(retryAfterSeconds) && retryAfterSeconds > 0) {
    return retryAfterSeconds;
  }
  const cooldownSeconds = Number(error.payload?.cooldown_seconds || 0);
  if (Number.isFinite(cooldownSeconds) && cooldownSeconds > 0) {
    return cooldownSeconds;
  }
  return 0;
}

export async function executeVerificationCodeSend<
  TResult extends { cooldown_seconds?: number },
>(
  requestCaptcha: RequestCaptchaFn,
  spec: VerificationCodeSendSpec<TResult>,
): Promise<void> {
  const { captchaContext, setSending, send, onCooldown, onSuccess, onError } =
    spec;
  setSending?.(true);
  try {
    let captchaPayload: CaptchaPayload;
    try {
      captchaPayload = await requestCaptcha(captchaContext);
    } catch (captchaErr) {
      if (isCaptchaCancelledError(captchaErr)) {
        return;
      }
      // Captcha challenge errors (including captcha challenge 429 rate-limit)
      // must surface an error toast and NEVER start a silent OTP countdown.
      onError(captchaErr);
      return;
    }

    try {
      const result = await send(captchaPayload);
      const cooldownSeconds = Number(result?.cooldown_seconds || 0);
      onCooldown?.(
        Number.isFinite(cooldownSeconds) && cooldownSeconds > 0
          ? cooldownSeconds
          : 0,
        result,
      );
      onSuccess?.(result);
    } catch (sendErr) {
      if (isCaptchaCancelledError(sendErr)) {
        return;
      }
      const retrySeconds = extractOtpCooldownSeconds(sendErr);
      if (retrySeconds > 0) {
        onCooldown?.(retrySeconds);
        return;
      }
      onError(sendErr);
    }
  } finally {
    setSending?.(false);
  }
}

export function useVerificationCodeSender(requestCaptcha: RequestCaptchaFn) {
  return useCallback(
    <TResult extends { cooldown_seconds?: number }>(
      spec: VerificationCodeSendSpec<TResult>,
    ) => executeVerificationCodeSend(requestCaptcha, spec),
    [requestCaptcha],
  );
}
