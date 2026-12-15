import { useCallback, useEffect, useState } from "react";
import { ApartmentOutlined } from "@ant-design/icons";
import { Button, Card, Form, Input, Skeleton, Space, Tabs, Typography, message } from "antd";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { API_BASE, ApiError, api } from "../../api/client";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import { fetchPublicSettings } from "../../publicSettings";
import { useEmailCodeCooldown } from "../../utils/emailCodeCooldown";
import { buildSearchString, getSafeRedirect, pickAllowedSearchParams, withUpdatedSearch } from "../../utils/urlState";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale
} from "../../i18n/accountLocale";
import { useTranslation } from "react-i18next";
import { buildFirstPartyLoginPath, needsFirstPartyAuthorizationRefresh } from "./oidc";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { DefaultSiteLogoIcon } from "../../components/DefaultSiteLogoIcon";
import { getStoredSiteName, persistSiteBranding, resolveSiteNameForLocale } from "../../siteBranding";
import { browserSupportsPasskey, getPasskeyAssertion } from "../../utils/webauthn";
import { handleLoginFlowResult, type LoginFlowResponse } from "./authLoginFlow";
import { OrgLoginForm, type OrgLoginFormValues, type OrgLoginMode, type OrgMagicLinkFormValues } from "./OrgLoginForm";
import { MagicLinkWaitingPanel, type MagicLinkPendingSession } from "./MagicLinkWaitingPanel";
import { useCaptchaGate } from "../../hooks/useCaptchaGate";
import { isCaptchaCancelledError, translateCaptchaError } from "../../utils/captcha";

type LoginTabKey = "password" | "otp" | "magic" | "sms" | "passkey" | "qr";

type StoredLoginSwitches = {
  allow_user_registration: boolean;
  enable_password_login: boolean;
  enable_email_otp_login: boolean;
  enable_magic_link_login: boolean;
  enable_passkey_login: boolean;
  enable_phone_verification: boolean;
  enable_qr_login: boolean;
};

const LOGIN_SWITCHES_STORAGE_KEY = "mysso_login_switches";

function readStoredLoginSwitches(): StoredLoginSwitches | null {
  try {
    const raw = window.localStorage.getItem(LOGIN_SWITCHES_STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as Partial<StoredLoginSwitches>;
    if (typeof parsed.enable_password_login !== "boolean") {
      return null;
    }
    return {
      allow_user_registration: parsed.allow_user_registration === true,
      enable_password_login: parsed.enable_password_login === true,
      enable_email_otp_login: parsed.enable_email_otp_login === true,
      enable_magic_link_login: parsed.enable_magic_link_login !== false,
      enable_passkey_login: parsed.enable_passkey_login === true,
      enable_phone_verification: parsed.enable_phone_verification === true,
      enable_qr_login: parsed.enable_qr_login === true,
    };
  } catch {
    return null;
  }
}

function persistLoginSwitches(switches: StoredLoginSwitches) {
  try {
    window.localStorage.setItem(LOGIN_SWITCHES_STORAGE_KEY, JSON.stringify(switches));
  } catch {
    // Ignore storage errors in restricted browser contexts.
  }
}

type QRLoginChallenge = {
  challenge_token: string;
  scan_token: string;
  expires_at: string;
};

type QRLoginStatus = {
  status: "pending" | "scanned" | "confirmed" | "cancelled" | "expired";
  expires_at: string;
} & Partial<LoginFlowResponse>;

export function LoginPage() {
  const backendOrigin = API_BASE.replace(/\/api$/, "");
  const [messageApi, contextHolder] = message.useMessage();
  const [loading, setLoading] = useState(false);
  const [otpSending, setOtpSending] = useState(false);
  const [magicSending, setMagicSending] = useState(false);
  const [magicPendingSession, setMagicPendingSession] = useState<MagicLinkPendingSession | null>(null);
  const [magicTargetEmail, setMagicTargetEmail] = useState("");
  const [smsSending, setSMSSending] = useState(false);
  const [passkeyLoading, setPasskeyLoading] = useState(false);
  const [qrLoading, setQRLoading] = useState(false);
  const [qrChallenge, setQRChallenge] = useState<QRLoginChallenge | null>(null);
  const [qrDataUrl, setQRDataUrl] = useState("");
  const [qrStatus, setQRStatus] = useState<QRLoginStatus["status"]>("pending");
  const navigate = useNavigate();
  const location = useLocation();
  const searchParams = pickAllowedSearchParams(location.search);
  const { t, i18n } = useTranslation();
  const [otpForm] = Form.useForm();
  const [magicForm] = Form.useForm<{ email: string }>();
  const [smsForm] = Form.useForm();
  const otpEmail = Form.useWatch("email", otpForm) || "";
  const magicEmail = Form.useWatch("email", magicForm) || magicTargetEmail;
  const smsPhone = Form.useWatch("phone", smsForm) || "";
  const { remainingSeconds, startCooldown } = useEmailCodeCooldown(otpEmail, "login");
  const { remainingSeconds: magicRemainingSeconds, startCooldown: startMagicCooldown } = useEmailCodeCooldown(magicEmail, "login");
  const { remainingSeconds: smsRemainingSeconds, startCooldown: startSMSCooldown } = useEmailCodeCooldown(smsPhone, "login");
  const authSearch = buildSearchString(location.search);
  const hasAuthorizationContext = Boolean(searchParams.get("client_id"));
  const requestedTab = searchParams.get("tab");
  const orgLoginMode = requestedTab === "org" || requestedTab === "org_email";
  const orgLoginSubMode: OrgLoginMode = requestedTab === "org_email" ? "email_domain" : "slug";
  const loginTab: LoginTabKey =
    requestedTab === "otp" || requestedTab === "magic" || requestedTab === "sms" || requestedTab === "passkey" || requestedTab === "qr" ? requestedTab : "password";
  const initialSwitches = readStoredLoginSwitches();
  const [settingsReady, setSettingsReady] = useState(initialSwitches !== null);
  const [registrationAllowed, setRegistrationAllowed] = useState(initialSwitches?.allow_user_registration ?? false);
  const [passwordLoginEnabled, setPasswordLoginEnabled] = useState(initialSwitches?.enable_password_login ?? false);
  const [emailOTPLoginEnabled, setEmailOTPLoginEnabled] = useState(initialSwitches?.enable_email_otp_login ?? false);
  const [magicLinkLoginEnabled, setMagicLinkLoginEnabled] = useState(initialSwitches?.enable_magic_link_login ?? true);
  const [magicLinkTTLMinutes, setMagicLinkTTLMinutes] = useState(10);
  const [passkeyLoginEnabled, setPasskeyLoginEnabled] = useState(initialSwitches?.enable_passkey_login ?? false);
  const [phoneVerificationEnabled, setPhoneVerificationEnabled] = useState(initialSwitches?.enable_phone_verification ?? false);
  const [qrLoginEnabled, setQRLoginEnabled] = useState(initialSwitches?.enable_qr_login ?? false);
  const [appDownloadUrl, setAppDownloadUrl] = useState("");
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(localStorage.getItem("site_logo_data_url") || "");
  const [siteFooterText, setSiteFooterText] = useState(localStorage.getItem("site_footer_text") || "");
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const accountLocale = normalizeAccountLocale(i18n.language);
  const supportsSMSLogin = accountLocale === "zh-CN" && phoneVerificationEnabled;
  const supportsPasskey = browserSupportsPasskey();
  const enabledLoginTabs: LoginTabKey[] = [
    ...(passwordLoginEnabled ? (["password"] as const) : []),
    ...(emailOTPLoginEnabled ? (["otp"] as const) : []),
    ...(magicLinkLoginEnabled ? (["magic"] as const) : []),
    ...(supportsSMSLogin ? (["sms"] as const) : []),
    ...(passkeyLoginEnabled ? (["passkey"] as const) : []),
    ...(qrLoginEnabled ? (["qr"] as const) : []),
  ];
  const activeLoginTab: LoginTabKey = enabledLoginTabs.includes(loginTab)
    ? loginTab
    : (enabledLoginTabs[0] ?? "password");
  const { requestCaptcha, captchaModal } = useCaptchaGate();

  function normalizeDownloadUrl(value?: string) {
    const nextValue = value?.trim();
    if (!nextValue) {
      return "";
    }
    try {
      const url = new URL(nextValue);
      return url.protocol === "http:" || url.protocol === "https:" ? nextValue : "";
    } catch {
      return "";
    }
  }

  function translateLoginError(rawMessage: string) {
    const normalizedMessage = rawMessage.trim();
    const lowerCasedMessage = normalizedMessage.toLowerCase();
    const frozenReasonPrefix = "该账户已冻结，理由 ";
    const frozenReasonEnglishPrefix = "this account has been frozen. reason:";

    if (normalizedMessage === "该账户已冻结") {
      return t("errors.accountFrozen");
    }

    if (normalizedMessage.startsWith(frozenReasonPrefix)) {
      return t("errors.accountFrozenWithReason", {
        reason: normalizedMessage.slice(frozenReasonPrefix.length).trim(),
      });
    }

    if (lowerCasedMessage === "this account has been frozen") {
      return t("errors.accountFrozen");
    }

    if (lowerCasedMessage.startsWith(frozenReasonEnglishPrefix)) {
      return t("errors.accountFrozenWithReason", {
        reason: normalizedMessage.slice(frozenReasonEnglishPrefix.length).trim(),
      });
    }

    if (
      normalizedMessage.includes("'email' is required") ||
      lowerCasedMessage.includes("\"email\" is required") ||
      lowerCasedMessage.includes("email is required")
    ) {
      return t("errors.emailRequiredByServer");
    }

    if (
      normalizedMessage.includes("'password' is required") ||
      lowerCasedMessage.includes("\"password\" is required") ||
      lowerCasedMessage.includes("password is required")
    ) {
      return t("errors.passwordRequiredByServer");
    }

    const captchaTranslated = translateCaptchaError(normalizedMessage, t);
    if (captchaTranslated) {
      return captchaTranslated;
    }

    switch (lowerCasedMessage) {
      case "'email' is required":
        return t("errors.emailRequiredByServer");
      case "'password' is required":
        return t("errors.passwordRequiredByServer");
      case "invalid credentials":
        return t("errors.invalidCredentials");
      case "invalid otp code":
        return t("errors.invalidOtpCode");
      case "user not found":
        return t("errors.userNotFound");
      case "sms not configured":
        return t("errors.smsNotConfigured");
      case "smtp not configured":
        return t("errors.smtpNotConfigured");
      case "invalid mfa code":
        return t("errors.invalidMfaCode");
      case "cooldown_active":
        return t("errors.cooldownActive");
      case "passkey challenge expired":
        return t("errors.passkeyChallengeExpired");
      case "passkey verification failed":
        return t("errors.passkeyVerificationFailed");
      case "passkey browser unsupported":
        return t("errors.passkeyBrowserUnsupported");
      case "invalid login step-up verification code":
        return t("errors.invalidLoginStepUpVerificationCode");
      case "login step-up challenge expired or invalid":
        return t("errors.loginStepUpChallengeExpiredOrInvalid");
      case "mfa enrollment challenge expired or invalid":
        return t("errors.mfaEnrollmentChallengeExpiredOrInvalid");
      case "no available mfa method for current account":
        return t("errors.noAvailableMfaMethodForCurrentAccount");
      case "no available login verification target for current account":
        return t("errors.noAvailableLoginVerificationTargetForCurrentAccount");
      case "managed account must sign in via organization login":
        return t("errors.managedAccountMustUseOrgLogin", {
          defaultValue: "该账号为企业托管账号，请点击下方「组织登录」进行登录",
        });
      case "organization not found for email domain":
        return t("errors.orgNotFoundForEmailDomain", {
          defaultValue: "未找到与该企业邮箱域名匹配的组织，请改用组织代码登录或联系组织管理员",
        });
      case "organization not found":
        return t("errors.orgNotFound", {
          defaultValue: "组织不存在，请检查组织代码是否正确",
        });
      case "organization is disabled":
        return t("errors.orgDisabled", {
          defaultValue: "该组织已被禁用，请联系管理员",
        });
      case "account is not a member of this organization":
        return t("errors.notOrgMember", {
          defaultValue: "该账号不属于此组织，或成员身份已被移除",
        });
      case "organization membership is suspended":
        return t("errors.orgMembershipSuspended", {
          defaultValue: "您在该组织的成员身份已被禁用，请联系组织管理员",
        });
      case "org_slug is required":
      case "organization slug is required":
        return t("auth.orgSlugRequired", { defaultValue: "请输入组织代码" });
      case "magic link login is disabled":
      case "magic link login is disabled by organization policy":
        return t("auth.magicLinkDisabledError", { defaultValue: "当前魔法链接登录已关闭，请使用其他方式登录" });
      case "password login is disabled by organization policy":
        return t("errors.orgPasswordLoginDisabled", { defaultValue: "该组织已关闭密码登录，请使用其他方式登录" });
      case "valid email is required":
        return t("errors.emailRequiredByServer");
      default:
        if (rawMessage.startsWith("user status is ")) {
          return t("errors.userStatusInvalid");
        }
        return rawMessage;
    }
  }

  function isAccountNotRegisteredError(rawMessage: string) {
    return rawMessage === "user not found";
  }

  useEffect(() => {
    const locale = searchParams.get("locale");
    if (locale) {
      const normalizedLocale = normalizeAccountLocale(locale);
      localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, normalizedLocale);
      if (normalizedLocale !== accountLocale) {
        void i18n.changeLanguage(normalizedLocale);
      }
    }
  }, [accountLocale, i18n, searchParams]);

  useEffect(() => {
    let active = true;
    void api<{ installed: boolean }>("/install/status")
      .then((result) => {
        if (active && !result.installed) {
          navigate("/install", { replace: true });
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [navigate]);

  useEffect(() => {
    setSiteName(getStoredSiteName(i18n.language));
  }, [i18n.language]);

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((data) => {
        if (active) {
          const nextSwitches: StoredLoginSwitches = {
            allow_user_registration: data.allow_user_registration !== false,
            enable_password_login: data.enable_password_login !== false,
            enable_email_otp_login: data.enable_email_otp_login !== false,
            enable_magic_link_login: data.enable_magic_link_login !== false,
            enable_passkey_login: data.enable_passkey_login !== false,
            enable_phone_verification: data.enable_phone_verification !== false,
            enable_qr_login: data.enable_qr_login === true,
          };
          persistLoginSwitches(nextSwitches);
          setRegistrationAllowed(nextSwitches.allow_user_registration);
          setPasswordLoginEnabled(nextSwitches.enable_password_login);
          setEmailOTPLoginEnabled(nextSwitches.enable_email_otp_login);
          setMagicLinkLoginEnabled(nextSwitches.enable_magic_link_login);
          if (typeof data.magic_link_ttl_minutes === "number" && data.magic_link_ttl_minutes > 0) {
            setMagicLinkTTLMinutes(data.magic_link_ttl_minutes);
          }
          setPasskeyLoginEnabled(nextSwitches.enable_passkey_login);
          setPhoneVerificationEnabled(nextSwitches.enable_phone_verification);
          setQRLoginEnabled(nextSwitches.enable_qr_login);
          setSettingsReady(true);
          setAppDownloadUrl(normalizeDownloadUrl(data.app_download_url));
          const nextSiteName = resolveSiteNameForLocale(i18n.language, data.site_name, data.site_name_en);
          const nextSiteLogo = data.site_logo_data_url?.trim() || "";
          const nextSiteFooterText = data.site_footer_text || "";
          persistSiteBranding(data);
          setSiteName(nextSiteName);
          setSiteLogoDataUrl(nextSiteLogo);
          setSiteFooterText(nextSiteFooterText);
          localStorage.setItem("site_logo_data_url", nextSiteLogo);
          localStorage.setItem("site_footer_text", nextSiteFooterText);
        }
      })
      .catch(() => {
        if (active && !settingsReady) {
          setPasswordLoginEnabled(true);
          setEmailOTPLoginEnabled(true);
          setPasskeyLoginEnabled(true);
          setRegistrationAllowed(true);
          setSettingsReady(true);
        }
      });
    return () => {
      active = false;
    };
  }, [i18n.language, settingsReady]);

  useEffect(() => {
    let active = true;
    if (!needsFirstPartyAuthorizationRefresh(location.search)) {
      return () => {
        active = false;
      };
    }

    void buildFirstPartyLoginPath(location.search, getSafeRedirect(location.search))
      .then((path) => {
        if (!active) {
          return;
        }
        const currentPath = `${location.pathname}${location.search}`;
        if (path !== currentPath) {
          navigate(path, { replace: true });
        }
      })
      .catch((err) => {
        if (!active) {
          return;
        }
        messageApi.error(
          translateLoginError(
            err instanceof Error ? err.message : t("auth.loginFailed")
          )
        );
      });

    return () => {
      active = false;
    };
  }, [hasAuthorizationContext, location.pathname, location.search, messageApi, t]);

  const siteLogoUrl = siteLogoDataUrl
    ? resolveSafeImageURL(siteLogoDataUrl, backendOrigin)
    : "";

  const createQRLoginChallenge = useCallback(async () => {
    if (!qrLoginEnabled) {
      return;
    }
    setQRLoading(true);
    try {
      const result = await api<QRLoginChallenge>("/auth/qr-login/challenges", {
        method: "POST",
        body: JSON.stringify({})
      });
      setQRChallenge(result);
      setQRStatus("pending");
      const payload = JSON.stringify({
        type: "mysso_qr_login",
        api_base: API_BASE,
        scan_token: result.scan_token,
        expires_at: result.expires_at
      });
      const { default: QRCode } = await import("qrcode");
      setQRDataUrl(await QRCode.toDataURL(payload, { margin: 1, width: 220, errorCorrectionLevel: "M" }));
    } catch (err) {
      messageApi.error(translateLoginError(err instanceof Error ? err.message : t("auth.loginFailed")));
    } finally {
      setQRLoading(false);
    }
  }, [messageApi, qrLoginEnabled, t]);

  useEffect(() => {
    if (!qrLoginEnabled || activeLoginTab !== "qr" || qrChallenge) {
      return;
    }
    void createQRLoginChallenge();
  }, [activeLoginTab, qrChallenge, qrLoginEnabled]);

  useEffect(() => {
    if (!qrChallenge || activeLoginTab !== "qr") {
      return;
    }
    let active = true;
    const timer = window.setInterval(() => {
      void api<QRLoginStatus>(`/auth/qr-login/challenges/${encodeURIComponent(qrChallenge.challenge_token)}`)
        .then(async (result) => {
          if (!active) {
            return;
          }
          setQRStatus(result.status);
          if (result.status === "confirmed" && result.user) {
            window.clearInterval(timer);
            await handleLoginFlowResult(result as LoginFlowResponse, { locationSearch: location.search, navigate });
          } else if (result.status === "cancelled") {
            window.clearInterval(timer);
            setQRChallenge(null);
            setQRDataUrl("");
            setQRStatus("pending");
            void createQRLoginChallenge();
          }
        })
        .catch((err) => {
          if (!active) {
            return;
          }
          window.clearInterval(timer);
          const message = err instanceof Error ? err.message : "";
          if (message.toLowerCase().includes("qr login challenge expired or invalid")) {
            setQRStatus("expired");
          } else {
            setQRChallenge(null);
            setQRStatus("pending");
            messageApi.error(translateLoginError(message || t("auth.loginFailed")));
          }
          setQRDataUrl("");
        });
    }, 1800);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [activeLoginTab, createQRLoginChallenge, location.search, messageApi, navigate, qrChallenge, t]);

  async function submit(values: Record<string, string>, useOtp = false, captchaPayload: Record<string, unknown> = {}) {
    setLoading(true);
    try {
      const result = await api<LoginFlowResponse>(
        useOtp ? "/auth/login-otp" : "/auth/login",
        {
          method: "POST",
          body: JSON.stringify(
            useOtp
              ? { email: values.email, otp: values.otp }
              : { email: values.email, password: values.password, ...captchaPayload }
          )
        }
      );
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      if (!useOtp && err instanceof ApiError && err.payload.captcha_required) {
        try {
          const nextCaptchaPayload = await requestCaptcha({
            flow: "password_login_risk",
            purpose: "risk_login",
            target: String(values.email || ""),
          });
          await submit(values, useOtp, nextCaptchaPayload);
        } catch (captchaErr) {
          if (captchaErr instanceof Error && captchaErr.message === "captcha cancelled") {
            return;
          }
          messageApi.error(translateLoginError(captchaErr instanceof Error ? captchaErr.message : t("auth.loginFailed")));
        }
        return;
      }
      const nextMessage = err instanceof Error ? err.message : t("auth.loginFailed");
      if (nextMessage.includes("system not installed")) {
        navigate("/install", { replace: true });
        return;
      }
      if (useOtp && isAccountNotRegisteredError(nextMessage)) {
        navigate(`/register${authSearch}`, { replace: true });
        return;
      }
      messageApi.error(translateLoginError(nextMessage));
    } finally {
      setLoading(false);
    }
  }

  async function submitOrgLogin(values: OrgLoginFormValues, captchaPayload: Record<string, unknown> = {}) {
    setLoading(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/org-login", {
        method: "POST",
        body: JSON.stringify({
          mode: values.mode,
          org_slug: values.org_slug,
          email: values.email,
          password: values.password,
          ...captchaPayload,
        }),
      });
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      if (err instanceof ApiError && err.payload.captcha_required) {
        try {
          const nextCaptchaPayload = await requestCaptcha({
            flow: "password_login_risk",
            purpose: "risk_login",
            target: String(values.email || ""),
          });
          await submitOrgLogin(values, nextCaptchaPayload);
        } catch (captchaErr) {
          if (captchaErr instanceof Error && captchaErr.message === "captcha cancelled") {
            return;
          }
          messageApi.error(translateLoginError(captchaErr instanceof Error ? captchaErr.message : t("auth.loginFailed")));
        }
        return;
      }
      const nextMessage = err instanceof Error ? err.message : t("auth.loginFailed");
      if (nextMessage.includes("system not installed")) {
        navigate("/install", { replace: true });
        return;
      }
      messageApi.error(translateLoginError(nextMessage));
    } finally {
      setLoading(false);
    }
  }

  async function submitSMSLogin(values: Record<string, string>) {
    setLoading(true);
    try {
      const result = await api<LoginFlowResponse>("/auth/login-sms", {
        method: "POST",
        body: JSON.stringify({
          phone: values.phone,
          otp: values.otp
        })
      });
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      const nextMessage = err instanceof Error ? err.message : t("auth.loginFailed");
      if (nextMessage.includes("system not installed")) {
        navigate("/install", { replace: true });
        return;
      }
      if (isAccountNotRegisteredError(nextMessage)) {
        navigate(`/register${authSearch}`, { replace: true });
        return;
      }
      messageApi.error(translateLoginError(nextMessage));
    } finally {
      setLoading(false);
    }
  }

  async function sendLoginCode(email?: string) {
    if (!email) {
      messageApi.error(t("auth.sendOtpCodeEmailRequired"));
      return;
    }
    setOtpSending(true);
    try {
      const captchaPayload = await requestCaptcha({
        flow: "email_code",
        purpose: "login",
        target: email,
      });
      const result = await api<{ cooldown_seconds?: number }>("/auth/email-code", {
        method: "POST",
        body: JSON.stringify({
          email,
          purpose: "login",
          ...captchaPayload
        })
      });
      startCooldown(Number(result.cooldown_seconds || 0), email);
      messageApi.success(t("auth.sendOtpCodeSuccess"));
    } catch (err) {
      if (isCaptchaCancelledError(err)) {
        return;
      }
      messageApi.error(translateLoginError(err instanceof Error ? err.message : t("auth.sendOtpCodeFailed")));
    } finally {
      setOtpSending(false);
    }
  }

  useEffect(() => {
    if (!magicPendingSession || magicPendingSession.status !== "pending" || !magicPendingSession.pollToken) {
      return undefined;
    }
    let active = true;
    let inFlight = false;
    const pollToken = magicPendingSession.pollToken;

    async function pollOnce() {
      if (!active || inFlight) {
        return;
      }
      inFlight = true;
      try {
        const res = await api<
          { status?: "pending" | "rejected" | "expired" | "completed" } & Partial<LoginFlowResponse>
        >("/auth/magic-link/poll", {
          method: "POST",
          body: JSON.stringify({ poll_token: pollToken }),
        });
        if (!active) {
          return;
        }
        if (res.status === "completed") {
          setMagicPendingSession(null);
          await handleLoginFlowResult(res as LoginFlowResponse, {
            locationSearch: location.search,
            navigate,
          });
          return;
        }
        if (res.status === "rejected" || res.status === "expired") {
          const nextStatus = res.status;
          setMagicPendingSession((current) =>
            current && current.pollToken === pollToken
              ? { ...current, status: nextStatus }
              : current,
          );
        }
      } catch (err) {
        if (!active) {
          return;
        }
        if (err instanceof ApiError && (err.status === 401 || err.status === 403 || err.status === 400)) {
          setMagicPendingSession((current) =>
            current && current.pollToken === pollToken
              ? { ...current, status: "expired" }
              : current,
          );
          if (err.message) {
            messageApi.error(translateLoginError(err.message));
          }
        }
      } finally {
        inFlight = false;
      }
    }

    const timer = window.setInterval(() => {
      void pollOnce();
    }, 2500);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [location.search, magicPendingSession, messageApi, navigate]);

  async function sendMagicLink(emailRaw?: string, orgOpts?: OrgMagicLinkFormValues) {
    const email = (emailRaw || "").trim().toLowerCase();
    if (!email) {
      messageApi.error(t("auth.sendOtpCodeEmailRequired"));
      return;
    }
    setMagicTargetEmail(email);
    setMagicSending(true);
    try {
      const captchaPayload = await requestCaptcha({
        flow: "magic_link",
        purpose: "magic_link",
        target: email,
      });
      const result = await api<{
        cooldown_seconds?: number;
        poll_token?: string;
        verify_code?: string;
        expires_at?: string;
      }>("/auth/magic-link/send", {
        method: "POST",
        body: JSON.stringify({
          email,
          locale: accountLocale,
          oidc_query: location.search,
          ...(orgOpts
            ? {
                org_mode: orgOpts.mode,
                org_slug: orgOpts.org_slug || "",
              }
            : {}),
          ...captchaPayload,
        }),
      });
      startMagicCooldown(Number(result.cooldown_seconds || 0), email);
      setMagicPendingSession({
        email,
        pollToken: result.poll_token || "",
        verifyCode: result.verify_code || "",
        expiresAt: result.expires_at || "",
        status: "pending",
        orgMode: orgOpts?.mode,
        orgSlug: orgOpts?.org_slug,
      });
      messageApi.success(
        t("auth.magicLinkSentToast", {
          defaultValue: "如该邮箱可用，登录确认链接已发送，请前往邮箱核对确认码并批准登录。",
        }),
      );
    } catch (err) {
      if (err instanceof ApiError) {
        const retryAfterSeconds = Number(err.payload.retry_after_seconds || 0);
        if (retryAfterSeconds > 0) {
          startMagicCooldown(retryAfterSeconds, email);
          return;
        }
      }
      if (isCaptchaCancelledError(err)) {
        return;
      }
      messageApi.error(
        translateLoginError(
          err instanceof Error ? err.message : t("auth.sendOtpCodeFailed"),
        ),
      );
    } finally {
      setMagicSending(false);
    }
  }

  async function sendSMSLoginCode(phone?: string) {
    if (!phone) {
      messageApi.error(t("auth.sendOtpCodePhoneRequired"));
      return;
    }
    setSMSSending(true);
    try {
      const captchaPayload = await requestCaptcha({
        flow: "sms_code",
        purpose: "login",
        target: phone,
      });
      const result = await api<{ cooldown_seconds?: number }>("/auth/sms-code", {
        method: "POST",
        body: JSON.stringify({
          phone,
          purpose: "login",
          ...captchaPayload
        })
      });
      startSMSCooldown(Number(result.cooldown_seconds || 0), phone);
      messageApi.success(t("auth.sendPhoneOtpCodeSuccess"));
    } catch (err) {
      if (isCaptchaCancelledError(err)) {
        return;
      }
      messageApi.error(translateLoginError(err instanceof Error ? err.message : t("auth.sendPhoneOtpCodeFailed")));
    } finally {
      setSMSSending(false);
    }
  }

  async function submitPasskeyLogin() {
    if (!supportsPasskey) {
      messageApi.error(t("errors.passkeyBrowserUnsupported"));
      return;
    }
    setPasskeyLoading(true);
    try {
      const prepare = await api<{ challenge_token: string; options: any }>("/auth/passkey/login/options", {
        method: "POST",
        body: JSON.stringify({})
      });
      const credential = await getPasskeyAssertion(prepare.options);
      const result = await api<LoginFlowResponse>("/auth/passkey/login/verify", {
        method: "POST",
        body: JSON.stringify({
          challenge_token: prepare.challenge_token,
          credential
        })
      });
      await handleLoginFlowResult(result, { locationSearch: location.search, navigate });
    } catch (err) {
      const nextMessage = err instanceof Error ? err.message : t("auth.loginFailed");
      if (nextMessage === "NotAllowedError") {
        messageApi.error(t("auth.passkeyNotAvailable"));
        return;
      }
      messageApi.error(translateLoginError(nextMessage));
    } finally {
      setPasskeyLoading(false);
    }
  }

  function updateAccountLocale(nextLocale: AccountLocale) {
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, nextLocale);
    void i18n.changeLanguage(nextLocale);
    navigate(
      {
        pathname: location.pathname,
        search: withUpdatedSearch(location.search, { locale: nextLocale })
      },
      { replace: true }
    );
  }

  return (
    <div className="center-page login-page login-page--glass">
      {contextHolder}
      {captchaModal}
      <div className="login-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card auth-card--glass">
        <Space direction="vertical" size={8} style={{ width: "100%" }}>
          <div className="login-page__hero">
            <div className="auth-brand">
              {siteLogoUrl ? (
                <img src={siteLogoUrl} alt={siteName} className="auth-brand-logo" />
              ) : (
                <DefaultSiteLogoIcon className="auth-brand-logo auth-brand-logo--default" />
              )}
              <Typography.Title level={2} style={{ margin: 0 }}>
                {siteName}
              </Typography.Title>
            </div>
            <div className="login-page__hero-copy">
              <Space direction="vertical" size={4} style={{ width: "100%" }}>
                <Typography.Text type="secondary">
                  {registrationAllowed ? <>{t("auth.noAccount")} <Link to={`/register${authSearch}`}>{t("auth.registerNow")}</Link></> : t("auth.registrationClosed")}
                </Typography.Text>
                <Typography.Text type="secondary">
                  {t("auth.forgotPasswordPrompt")}{" "}
                  <Link to={`/forgot-password${authSearch}`}>{t("auth.forgotPasswordAction")}</Link>
                </Typography.Text>
              </Space>
            </div>
          </div>
          {!settingsReady ? (
            <Skeleton active paragraph={{ rows: 4 }} />
          ) : orgLoginMode ? (
            <OrgLoginForm
              mode={orgLoginSubMode}
              onModeChange={(nextMode) => {
                navigate(
                  {
                    pathname: location.pathname,
                    search: withUpdatedSearch(location.search, {
                      tab: nextMode === "email_domain" ? "org_email" : "org",
                    }),
                  },
                  { replace: true },
                );
              }}
              loading={loading}
              magicLinkEnabled={magicLinkLoginEnabled}
              magicSending={magicSending}
              magicRemainingSeconds={magicRemainingSeconds}
              magicPendingSession={magicPendingSession?.orgMode ? magicPendingSession : null}
              magicTTLMinutes={magicLinkTTLMinutes}
              onSubmit={(values) => submitOrgLogin(values)}
              onSendMagicLink={(values) => sendMagicLink(values.email, values)}
              onResetMagicLink={() => setMagicPendingSession(null)}
              onBack={() => {
                navigate(
                  {
                    pathname: location.pathname,
                    search: withUpdatedSearch(location.search, {
                      tab: enabledLoginTabs[0] ?? "password",
                    }),
                  },
                  { replace: true },
                );
              }}
            />
          ) : (
            <div>
            <Tabs
              activeKey={activeLoginTab}
              onChange={(key) => {
                setMagicPendingSession(null);
                navigate(
                  {
                    pathname: location.pathname,
                    search: withUpdatedSearch(location.search, { tab: key })
                  },
                  { replace: true }
                );
              }}
              items={[
                ...(passwordLoginEnabled
                  ? [
                      {
                        key: "password",
                        label: t("auth.passwordLogin"),
                        children: (
                          <Form layout="vertical" onFinish={(values) => submit(values, false)}>
                            <Form.Item
                              label={t("auth.email")}
                              name="email"
                              rules={[{ required: true, message: t("auth.emailRequired") }]}
                            >
                              <Input />
                            </Form.Item>
                            <Form.Item
                              label={t("auth.password")}
                              name="password"
                              rules={[{ required: true, message: t("auth.passwordRequired") }]}
                            >
                              <Input.Password />
                            </Form.Item>
                            <Button type="primary" htmlType="submit" block loading={loading}>
                              {t("auth.login")}
                            </Button>
                          </Form>
                        )
                      }
                    ]
                  : []),
                ...(emailOTPLoginEnabled
                  ? [
                      {
                        key: "otp",
                        label: t("auth.otpLogin"),
                        children: (
                          <Form form={otpForm} layout="vertical" onFinish={(values) => submit(values, true)}>
                            <Form.Item
                              label={t("auth.email")}
                              name="email"
                              rules={[{ required: true, message: t("auth.emailRequired") }]}
                            >
                              <Input />
                            </Form.Item>
                            <Form.Item label={t("auth.otpCode")} required>
                              <Space.Compact style={{ width: "100%" }}>
                                <Form.Item
                                  name="otp"
                                  noStyle
                                  rules={[{ required: true, message: t("auth.otpCodeRequired") }]}
                                >
                                  <Input />
                                </Form.Item>
                                <Button
                                  onClick={() => void sendLoginCode(otpForm.getFieldValue("email"))}
                                  loading={otpSending}
                                  disabled={remainingSeconds > 0}
                                >
                                  {remainingSeconds > 0 ? `${remainingSeconds}s` : t("auth.sendOtpCode")}
                                </Button>
                              </Space.Compact>
                            </Form.Item>
                            <Button type="primary" htmlType="submit" block loading={loading}>
                              {t("auth.login")}
                            </Button>
                          </Form>
                        )
                      }
                    ]
                  : []),
                ...(magicLinkLoginEnabled
                  ? [
                      {
                        key: "magic",
                        label: t("auth.magicLinkLogin", { defaultValue: "魔法链接" }),
                        children:
                          magicPendingSession && !magicPendingSession.orgMode ? (
                            <MagicLinkWaitingPanel
                              session={magicPendingSession}
                              ttlMinutes={magicLinkTTLMinutes}
                              sending={magicSending}
                              remainingSeconds={magicRemainingSeconds}
                              onResend={() => void sendMagicLink(magicPendingSession.email)}
                              onReset={() => setMagicPendingSession(null)}
                            />
                          ) : (
                            <Form
                              form={magicForm}
                              layout="vertical"
                              onFinish={(values: { email: string }) => void sendMagicLink(values.email)}
                            >
                              <Form.Item
                                label={t("auth.email")}
                                name="email"
                                rules={[{ required: true, message: t("auth.emailRequired") }]}
                              >
                                <Input />
                              </Form.Item>
                              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                                <Typography.Text type="secondary">
                                  {t("auth.magicLinkLoginHint", {
                                    defaultValue:
                                      "无需输入密码。系统将向您的邮箱发送登录确认链接，您可在任意设备邮箱中点击批准，当前页面将自动完成登录。",
                                  })}
                                </Typography.Text>
                                <Button
                                  type="primary"
                                  htmlType="submit"
                                  block
                                  loading={magicSending}
                                  disabled={magicRemainingSeconds > 0}
                                >
                                  {magicRemainingSeconds > 0
                                    ? `${t("auth.sendMagicLink", { defaultValue: "发送登录确认链接" })} (${magicRemainingSeconds}s)`
                                    : t("auth.sendMagicLink", { defaultValue: "发送登录确认链接" })}
                                </Button>
                              </Space>
                            </Form>
                          ),
                      },
                    ]
                  : []),
              ...(supportsSMSLogin
                ? [
                    {
                      key: "sms",
                      label: t("auth.phoneOtpLogin"),
                      children: (
                        <Form form={smsForm} layout="vertical" onFinish={(values) => void submitSMSLogin(values)}>
                          <Form.Item
                            label={t("auth.phone")}
                            name="phone"
                            rules={[{ required: true, message: t("auth.phoneRequired") }]}
                          >
                            <Input />
                          </Form.Item>
                          <Form.Item label={t("auth.phoneOtpCode")} required>
                            <Space.Compact style={{ width: "100%" }}>
                              <Form.Item
                                name="otp"
                                noStyle
                                rules={[{ required: true, message: t("auth.phoneOtpCodeRequired") }]}
                              >
                                <Input />
                              </Form.Item>
                              <Button
                                onClick={() => void sendSMSLoginCode(smsForm.getFieldValue("phone"))}
                                loading={smsSending}
                                disabled={smsRemainingSeconds > 0}
                              >
                                {smsRemainingSeconds > 0 ? `${smsRemainingSeconds}s` : t("auth.sendPhoneOtpCode")}
                              </Button>
                            </Space.Compact>
                          </Form.Item>
                          <Button type="primary" htmlType="submit" block loading={loading}>
                            {t("auth.login")}
                          </Button>
                        </Form>
                      )
                    }
                  ]
                : []),
              ...(passkeyLoginEnabled
                ? [
                    {
                      key: "passkey",
                      label: t("auth.passkeyLogin"),
                      children: (
                        <Space direction="vertical" size={16} style={{ width: "100%" }}>
                          <Typography.Text type="secondary">{t("auth.passkeyLoginDesc")}</Typography.Text>
                          <Typography.Text type="secondary">{t("auth.passkeyLoginHint")}</Typography.Text>
                          <Button type="primary" block loading={passkeyLoading} disabled={!supportsPasskey} onClick={() => void submitPasskeyLogin()}>
                            {t("auth.passkeyLoginButton")}
                          </Button>
                        </Space>
                      )
                    }
                  ]
                : []),
              ...(qrLoginEnabled
                ? [
                    {
                      key: "qr",
                      label: t("auth.qrLogin"),
                      children: (
                        <Space direction="vertical" size={16} align="center" style={{ width: "100%" }}>
                          {qrDataUrl ? (
                            <div className="qr-login-frame">
                              <img
                                src={qrDataUrl}
                                alt={t("auth.qrLogin")}
                                className={`qr-login-image${qrStatus === "scanned" ? " qr-login-image-scanned" : ""}`}
                              />
                              {qrStatus === "scanned" ? <div className="qr-login-scanned-mask">{t("auth.qrLoginScannedMask")}</div> : null}
                            </div>
                          ) : null}
                          <Typography.Text type="secondary">
                            {qrStatus === "scanned"
                              ? t("auth.qrLoginScanned")
                              : qrStatus === "cancelled"
                                ? t("auth.qrLoginCancelled")
                                : qrStatus === "expired"
                                  ? t("auth.qrLoginExpired")
                                  : t("auth.qrLoginDesc")}
                          </Typography.Text>
                          <Button onClick={() => void createQRLoginChallenge()} loading={qrLoading}>
                            {t("auth.qrLoginRefresh")}
                          </Button>
                          {appDownloadUrl ? (
                            <Button type="link" href={appDownloadUrl} target="_blank" rel="noopener noreferrer">
                              {t("auth.downloadApp")}
                            </Button>
                          ) : null}
                        </Space>
                      )
                    }
                  ]
                : [])
            ]}
          />
          {!(activeLoginTab === "magic" && magicPendingSession && !magicPendingSession.orgMode) ? (
            <Button
              icon={<ApartmentOutlined />}
              block
              style={{ marginTop: 12 }}
              onClick={() => {
                navigate(
                  {
                    pathname: location.pathname,
                    search: withUpdatedSearch(location.search, { tab: "org" }),
                  },
                  { replace: true },
                );
              }}
            >
              {t("auth.orgLoginButton", { defaultValue: "组织登录" })}
            </Button>
          ) : null}
          </div>
          )}
        </Space>
      </Card>
      <AccountLanguageModal
        open={languageModalOpen}
        currentLocale={accountLocale}
        title={t("header.languageModalTitle")}
        description={t("header.languageModalDesc")}
        onClose={() => setLanguageModalOpen(false)}
        onSelect={(locale) => updateAccountLocale(locale)}
      />
      <AuthPageFooter text={siteFooterText} />
    </div>
  );
}
