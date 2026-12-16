import { GlobalOutlined, SwapOutlined, UserOutlined } from "@ant-design/icons";
import { Alert, Avatar, Button, Card, Checkbox, Select, Space, Tag, Typography, message } from "antd";
import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useLocation, useNavigate } from "react-router-dom";
import { ApiError, api, getPreferredBackendOrigin } from "../../api/client";
import {
  IDENTITY_CONTEXT_UPDATED_EVENT,
  fetchAndSyncIdentityContext,
  readIdentityContext,
} from "../../identitySession";
import { resolveSafeExternalRedirectURL } from "../../utils/safeRedirect";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import { AuthPageFooter } from "../../components/AuthPageFooter";
import { DefaultSiteLogoIcon } from "../../components/DefaultSiteLogoIcon";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale
} from "../../i18n/accountLocale";
import { withUpdatedSearch } from "../../utils/urlState";
import { lazyWithRetry } from "../../utils/lazyWithRetry";
import { clearAuthorizationSession, getAuthorizationSession } from "./oidc";

const LazyLoginPage = lazyWithRetry(() =>
  import("./LoginPage").then((m) => ({ default: m.LoginPage })),
);
import { clearBrowserSessionMeta, readFirstPartySessionContext, readSessionToken, readUserRole } from "../../authSession";
import { getRoleHomePath } from "../../roleRouting";
import { getStoredSiteName, persistSiteBranding, resolveSiteNameForLocale } from "../../siteBranding";

import {
  buildPromptValueForReauth,
  buildSilentAuthorizationPrompt,
  getFallbackAppDisplayName,
  getFaviconURL,
  getRequestedPermissions,
  getUserInitial,
  resolveAssetURL,
  translateAuthorizeError,
  type CurrentUser,
  type CurrentUserResponse,
  type PublicApp,
  type PublicSettings,
} from "./authorizeHelpers";

export function AuthorizePage() {
  const { t, i18n } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const backendOrigin = getPreferredBackendOrigin();
  const [messageApi, contextHolder] = message.useMessage();
  const setError = useCallback(
    (rawMessage: string) => {
      const trimmed = rawMessage.trim();
      if (!trimmed) {
        return;
      }
      void messageApi.error({
        key: "authorize-error",
        content: translateAuthorizeError(trimmed, t),
        duration: 4,
      });
    },
    [messageApi, t],
  );
  const [authorizing, setAuthorizing] = useState(false);
  const [checkingPageState, setCheckingPageState] = useState(true);
  const [showConsent, setShowConsent] = useState(false);
  const [consentAccepted, setConsentAccepted] = useState(false);
  const [showAccountPicker, setShowAccountPicker] = useState(false);
  const [siteName, setSiteName] = useState(getStoredSiteName(i18n.language));
  const [siteLogoDataUrl, setSiteLogoDataUrl] = useState(localStorage.getItem("site_logo_data_url") || "");
  const [siteFooterText, setSiteFooterText] = useState(localStorage.getItem("site_footer_text") || "");
  const [appName, setAppName] = useState("");
  const [appIconUrl, setAppIconUrl] = useState("");
  const [appOrgLocked, setAppOrgLocked] = useState(true);
  const [thirdPartyIconFailed, setThirdPartyIconFailed] = useState(false);
  const [currentUser, setCurrentUser] = useState<CurrentUser | null>(null);
  const [accountType, setAccountType] = useState<"personal" | "managed">("personal");
  const [availableOrgs, setAvailableOrgs] = useState<
    Array<{ org_id: string; name: string; org_status?: string; member_status?: string }>
  >([]);
  const [switchingIdentity, setSwitchingIdentity] = useState(false);
  const [expectedActiveOrgId, setExpectedActiveOrgId] = useState<string>(
    () => readIdentityContext()?.activeOrgId || "",
  );
  const [activeOrgDisplayName, setActiveOrgDisplayName] = useState("");
  const [contextChangedNotice, setContextChangedNotice] = useState(false);
  const [autoApproveEnabled, setAutoApproveEnabled] = useState(false);
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const interactiveGateVisibleRef = useRef(false);
  interactiveGateVisibleRef.current = showConsent || showAccountPicker;

  const search = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const params = useMemo(
    () => ({
      client_id: search.get("client_id") || "",
      redirect_uri: search.get("redirect_uri") || "",
      response_type: search.get("response_type") || "code",
      scope: search.get("scope") || "openid",
      state: search.get("state") || "",
      nonce: search.get("nonce") || "",
      code_challenge: search.get("code_challenge") || "",
      code_challenge_method: search.get("code_challenge_method") || "",
      prompt: search.get("prompt") || "",
      max_age: search.get("max_age") || "",
      acr_values: search.get("acr_values") || ""
    }),
    [search]
  );
  const hasRequiredParams = Boolean(params.client_id && params.redirect_uri);
  const currentRole = readUserRole();
  const usesAuthorizationFlowSession = search.get("auth_flow") === "authorization";
  const authorizationSession = usesAuthorizationFlowSession ? getAuthorizationSession() : null;
  const hasSession = Boolean(authorizationSession) || Boolean(readSessionToken());
  const promptValues = useMemo(() => new Set(params.prompt.split(/\s+/).filter(Boolean)), [params.prompt]);
  const promptLoginSatisfied = search.get("prompt_login_satisfied") === "1";
  const appDisplayName = useMemo(
    () => appName || getFallbackAppDisplayName(params.client_id, params.redirect_uri),
    [appName, params.client_id, params.redirect_uri]
  );
  const siteLogoUrl = useMemo(
    () => resolveAssetURL(siteLogoDataUrl, backendOrigin),
    [backendOrigin, siteLogoDataUrl]
  );
  const uploadedAppIconUrl = useMemo(
    () => resolveAssetURL(appIconUrl, backendOrigin),
    [appIconUrl, backendOrigin]
  );
  const thirdPartyIconUrl = useMemo(() => getFaviconURL(params.redirect_uri), [params.redirect_uri]);
  const requestedPermissions = useMemo(() => getRequestedPermissions(params.scope, t), [params.scope, t]);
  const requestsOrgContextScope = useMemo(() => {
    const scopeTokens = params.scope.split(/\s+/).filter(Boolean);
    return scopeTokens.some((s) => s === "org" || s === "roles" || s === "groups");
  }, [params.scope]);
  const identityOptions = useMemo(() => {
    const options: Array<{ value: string; label: string }> = [];
    if (accountType !== "managed") {
      options.push({ value: "", label: t("auth.authorize.personalIdentity") });
    }
    for (const org of availableOrgs) {
      if (org.org_status === "disabled" || org.member_status === "suspended") {
        continue;
      }
      options.push({ value: org.org_id, label: org.name });
    }
    return options;
  }, [accountType, availableOrgs, t]);
  const showIdentitySwitcher =
    !appOrgLocked &&
    requestsOrgContextScope &&
    identityOptions.length >= 2 &&
    (showAccountPicker || showConsent);
  const accountLocale = normalizeAccountLocale(i18n.language);

  useEffect(() => {
    const syncActiveOrgFromContext = () => {
      const ctx = readIdentityContext();
      if (!ctx) {
        return;
      }
      const nextOrgId = (ctx.activeOrgId || "").trim();
      setExpectedActiveOrgId((prev) => {
        if (prev !== nextOrgId && interactiveGateVisibleRef.current) {
          setConsentAccepted(false);
          setContextChangedNotice(true);
        }
        return nextOrgId;
      });
      const matched = (ctx.organizations || []).find(
        (o) => o.org_id === nextOrgId,
      );
      setActiveOrgDisplayName(matched?.name?.trim() || "");
    };
    window.addEventListener(
      IDENTITY_CONTEXT_UPDATED_EVENT,
      syncActiveOrgFromContext,
    );
    return () => {
      window.removeEventListener(
        IDENTITY_CONTEXT_UPDATED_EVENT,
        syncActiveOrgFromContext,
      );
    };
  }, []);

  useEffect(() => {
    setSiteName(getStoredSiteName(i18n.language));
  }, [i18n.language]);

  useEffect(() => {
    if (showConsent) {
      setConsentAccepted(false);
    }
  }, [showConsent, params.client_id, params.redirect_uri, params.scope, expectedActiveOrgId]);

  function clearLocalSession() {
    clearBrowserSessionMeta();
  }

  function getRoleHome() {
    return getRoleHomePath(currentRole);
  }

  function getReauthSearch() {
    return withUpdatedSearch(location.search, {
      prompt: buildPromptValueForReauth(params.prompt),
      prompt_login_satisfied: null,
      auth_flow: "authorization",
      tab: "password"
    });
  }

  function navigateToLoginForNewAccount() {
    clearAuthorizationSession();
    navigate(
      {
        pathname: "/login",
        search: getReauthSearch()
      },
      { replace: true }
    );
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

  useEffect(() => {
    if (!params.client_id) {
      setAppName("");
      setAppIconUrl("");
      setAppOrgLocked(true);
      return;
    }
    let active = true;
    const fallbackName = getFallbackAppDisplayName(params.client_id, params.redirect_uri);
    setAppName(fallbackName);
    setAppOrgLocked(true);
    void api<PublicApp>(`/public/apps/${encodeURIComponent(params.client_id)}`)
      .then((result) => {
        if (!active) {
          return;
        }
        setAppName(result.data?.name?.trim() || fallbackName);
        setAppIconUrl(result.data?.icon_url?.trim() || "");
        setAppOrgLocked(Boolean(result.data?.org_locked));
      })
      .catch(() => {
        if (!active) {
          return;
        }
        setAppName(fallbackName);
        setAppIconUrl("");
        setAppOrgLocked(true);
      });
    return () => {
      active = false;
    };
  }, [params.client_id, params.redirect_uri]);

  useEffect(() => {
    setThirdPartyIconFailed(false);
  }, [thirdPartyIconUrl]);

  useEffect(() => {
    if (hasSession) {
      if (promptValues.has("login") && !promptLoginSatisfied) {
        navigateToLoginForNewAccount();
        return;
      }
      if (!hasRequiredParams) {
        navigate(getRoleHome(), { replace: true });
      }
      return;
    }

    if (hasRequiredParams) {
      if (promptValues.has("none")) {
        setError("login_required");
        return;
      }
      setError("");
      return;
    }

    setError("");
    navigate(getRoleHome(), { replace: true });
  }, [currentRole, hasRequiredParams, navigate, promptLoginSatisfied, promptValues, hasSession]);

  useEffect(() => {
    let active = true;

    if (!hasSession || !hasRequiredParams) {
      setCheckingPageState(false);
      setShowConsent(false);
      setShowAccountPicker(false);
      return () => {
        active = false;
      };
    }

    setCheckingPageState(true);
    setShowConsent(false);
    setShowAccountPicker(false);
    setError("");

    if (promptValues.has("none")) {
      Promise.all([
        api<PublicSettings>("/public/settings"),
        api<PublicApp>(
          `/public/apps/${encodeURIComponent(params.client_id)}?redirect_uri=${encodeURIComponent(params.redirect_uri)}`,
        ).catch(() => null),
        fetchAndSyncIdentityContext({ force: true }),
      ])
        .then(([settings, publicApp, syncedCtx]) => {
          if (!active) {
            return;
          }
          persistSiteBranding(settings.data);
          setSiteName(resolveSiteNameForLocale(i18n.language, settings.data?.site_name, settings.data?.site_name_en));
          setSiteLogoDataUrl(settings.data?.site_logo_data_url?.trim() || "");
          setSiteFooterText(settings.data?.site_footer_text || "");
          const actOrgId = (syncedCtx.activeOrgId || "").trim();
          setExpectedActiveOrgId(actOrgId);
          const matchedOrg = (syncedCtx.organizations || []).find(
            (o) => o.org_id === actOrgId,
          );
          setActiveOrgDisplayName(matchedOrg?.name?.trim() || "");
          const canAutoApprove = publicApp?.data?.auto_approve === true;
          setAutoApproveEnabled(canAutoApprove);
          if (!canAutoApprove) {
            setError("consent_required");
            setCheckingPageState(false);
            return;
          }
          void authorize(actOrgId);
        })
        .catch((err) => {
          if (!active) {
            return;
          }
          const isUnauthorized =
            err instanceof ApiError && err.status === 401;
          setError(
            isUnauthorized
              ? "login_required"
              : err instanceof Error
                ? err.message
                : "failed to load authorization settings",
          );
          setCheckingPageState(false);
        });

      return () => {
        active = false;
      };
    }

    Promise.all([
      api<PublicSettings>("/public/settings"),
      api<PublicApp>(
        `/public/apps/${encodeURIComponent(params.client_id)}?redirect_uri=${encodeURIComponent(params.redirect_uri)}`,
      ).catch(() => null),
      api<CurrentUserResponse>("/me"),
      fetchAndSyncIdentityContext({ force: true }).catch(() => null),
    ])
      .then(([settings, publicApp, me]) => {
        if (!active) {
          return;
        }
        persistSiteBranding(settings.data);
        setSiteName(resolveSiteNameForLocale(i18n.language, settings.data?.site_name, settings.data?.site_name_en));
        setSiteLogoDataUrl(settings.data?.site_logo_data_url?.trim() || "");
        setSiteFooterText(settings.data?.site_footer_text || "");
        const user = me.user;
        setCurrentUser({
          id: user?.id?.trim() || "",
          email: user?.email?.trim() || "",
          phone: user?.phone?.trim() || "",
          displayName: user?.display_name?.trim() || "",
          role: user?.role?.trim() || "",
          avatarURL: user?.avatar_url?.trim() || ""
        });
        setAccountType(user?.account_type === "managed" ? "managed" : "personal");
        setAvailableOrgs(me.organizations || []);
        const actOrgId = (me.active_org_id || "").trim();
        setExpectedActiveOrgId(actOrgId);
        setContextChangedNotice(false);
        const matchedOrg = (me.organizations || []).find(
          (o) => o.org_id === actOrgId,
        );
        setActiveOrgDisplayName(matchedOrg?.name?.trim() || "");
        const forceConsent = promptValues.has("consent");
        const canAutoApprove = publicApp?.data?.auto_approve === true && !forceConsent;
        setAutoApproveEnabled(canAutoApprove);
        if (canAutoApprove) {
          void authorize(actOrgId);
          return;
        }
        const hasFirstPartySessionContext = Boolean(readFirstPartySessionContext());
        const shouldShowAccountPicker = hasFirstPartySessionContext && !promptLoginSatisfied;
        if (shouldShowAccountPicker) {
          setShowConsent(false);
          setShowAccountPicker(true);
          setCheckingPageState(false);
          return;
        }
        if (forceConsent) {
          setShowConsent(true);
          setShowAccountPicker(false);
          setCheckingPageState(false);
          return;
        }
        void trySilentAuthorize(actOrgId);
      })
      .catch((err) => {
        if (!active) {
          return;
        }
        const isUnauthorized =
          err instanceof Error &&
          "status" in err &&
          typeof (err as { status?: unknown }).status === "number" &&
          (err as { status: number }).status === 401;
        if (isUnauthorized) {
          clearLocalSession();
          navigateToLoginForNewAccount();
          return;
        }
        setError(err instanceof Error ? err.message : "failed to load authorization settings");
        setShowConsent(true);
        setCheckingPageState(false);
      });

    return () => {
      active = false;
    };
  }, [
    hasRequiredParams,
    navigate,
    params.client_id,
    params.prompt,
    params.redirect_uri,
    promptLoginSatisfied,
    promptValues,
    hasSession,
    i18n.language
  ]);

  async function handleSwitchAuthorizationIdentity(nextOrgId: string) {
    if (switchingIdentity || nextOrgId === expectedActiveOrgId) {
      return;
    }
    setSwitchingIdentity(true);
    setError("");
    try {
      await api("/me/switch-identity", {
        method: "POST",
        body: JSON.stringify(
          nextOrgId
            ? { target_type: "org", org_id: nextOrgId }
            : { target_type: "personal" },
        ),
      });
      const synced = await fetchAndSyncIdentityContext({ force: true });
      const resolvedOrgId = (synced.activeOrgId || "").trim();
      setExpectedActiveOrgId(resolvedOrgId);
      const matchedOrg = (synced.organizations || []).find(
        (o) => o.org_id === resolvedOrgId,
      );
      setActiveOrgDisplayName(matchedOrg?.name?.trim() || "");
      setContextChangedNotice(false);
      if (showConsent) {
        setConsentAccepted(false);
      }
    } catch (err) {
      setError(
        err instanceof Error && err.message
          ? err.message
          : t("auth.authorize.identitySwitchFailed"),
      );
    } finally {
      setSwitchingIdentity(false);
    }
  }

  async function authorize(activeOrgOverride?: string) {
    await authorizeWithPrompt(params.prompt, true, activeOrgOverride);
  }

  async function requestAuthorization(
    prompt: string,
    consentAccepted = false,
    activeOrgSnapshot = expectedActiveOrgId,
  ) {
    const result = await api<{ redirect_url?: string }>(
      "/auth/authorize",
      {
        method: "POST",
        body: JSON.stringify({
          client_id: params.client_id,
          redirect_uri: params.redirect_uri,
          response_type: params.response_type,
          scope: params.scope,
          state: params.state,
          nonce: params.nonce,
          code_challenge: params.code_challenge,
          code_challenge_method: params.code_challenge_method,
          prompt,
          max_age: params.max_age,
          acr_values: params.acr_values,
          consent_accepted: consentAccepted,
          expected_active_org_id: activeOrgSnapshot,
        })
      }
    );
    const safeRedirectURL = resolveSafeExternalRedirectURL(result.redirect_url);
    if (!safeRedirectURL) {
      throw new Error("authorize failed");
    }
    return safeRedirectURL;
  }

  async function handleIdentityContextConflict(err: unknown): Promise<boolean> {
    if (
      !(err instanceof ApiError) ||
      (err.status !== 409 && err.payload?.code !== "identity_context_changed")
    ) {
      return false;
    }
    try {
      const latestCtx = await fetchAndSyncIdentityContext({ force: true });
      const nextOrgId = (latestCtx.activeOrgId || "").trim();
      setExpectedActiveOrgId(nextOrgId);
      setContextChangedNotice(true);
      const matched = (latestCtx.organizations || []).find(
        (o) => o.org_id === nextOrgId,
      );
      setActiveOrgDisplayName(matched?.name?.trim() || "");
    } catch {
      // ignore background refresh error
    }
    setConsentAccepted(false);
    setShowAccountPicker(false);
    setShowConsent(true);
    setError(err.message);
    return true;
  }

  async function authorizeWithPrompt(
    prompt: string,
    consentAccepted = false,
    activeOrgOverride?: string,
  ) {
    if (!hasSession) {
      return;
    }
    setCheckingPageState(false);
    setAuthorizing(true);
    setError("");
    setContextChangedNotice(false);
    try {
      const redirectURL = await requestAuthorization(
        prompt,
        consentAccepted,
        activeOrgOverride !== undefined ? activeOrgOverride : expectedActiveOrgId,
      );
      clearAuthorizationSession();
      window.location.assign(redirectURL);
    } catch (err) {
      if (await handleIdentityContextConflict(err)) {
        return;
      }
      const message = err instanceof Error ? err.message : "authorize failed";
      if (message === "login_required" && !promptValues.has("none")) {
        navigateToLoginForNewAccount();
        return;
      }
      if (message.includes("session")) {
        clearAuthorizationSession();
        clearLocalSession();
        navigate(`/authorize${location.search}`, { replace: true });
        return;
      }
      setShowConsent(true);
      setError(message);
    } finally {
      setAuthorizing(false);
    }
  }

  async function trySilentAuthorize(activeOrgOverride?: string) {
    if (!hasSession) {
      return;
    }
    setAuthorizing(true);
    setError("");
    try {
      const redirectURL = await requestAuthorization(
        buildSilentAuthorizationPrompt(),
        false,
        activeOrgOverride !== undefined ? activeOrgOverride : expectedActiveOrgId,
      );
      clearAuthorizationSession();
      window.location.assign(redirectURL);
      return;
    } catch (err) {
      if (await handleIdentityContextConflict(err)) {
        setCheckingPageState(false);
        return;
      }
      const message = err instanceof Error ? err.message : "authorize failed";
      if (message === "login_required") {
        navigateToLoginForNewAccount();
        return;
      }
      if (message.includes("session")) {
        clearAuthorizationSession();
        clearLocalSession();
        navigate(`/authorize${location.search}`, { replace: true });
        return;
      }
      setShowConsent(true);
      setShowAccountPicker(false);
      setError(message === "consent_required" ? "" : message);
      setCheckingPageState(false);
    } finally {
      setAuthorizing(false);
    }
  }

  if (!hasSession && !promptValues.has("none")) {
    return (
      <Suspense fallback={null}>
        <LazyLoginPage />
      </Suspense>
    );
  }

  if (checkingPageState) {
    return null;
  }

  const currentUserAvatarURL = currentUser?.avatarURL ? resolveAssetURL(currentUser.avatarURL, backendOrigin) : "";

  return (
    <div className="center-page auth-entry-page--glass">
      {contextHolder}
      <div className="auth-entry-page__backdrop" aria-hidden="true" />
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card auth-card--glass auth-authorize-card" styles={{ body: { padding: 32 } }}>
        <Space direction="vertical" size={20} style={{ width: "100%" }}>
          <div style={{ textAlign: "center" }}>
            <Space direction="vertical" size={8} style={{ width: "100%" }}>
              <div
                className="auth-authorize-card__icon-row"
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  gap: 18,
                  margin: "0 auto"
                }}
              >
                <div
                  style={{
                    width: 64,
                    height: 64,
                    borderRadius: 18,
                    display: "grid",
                    placeItems: "center",
                    background: "transparent",
                    border: "none",
                    color: "#12263a",
                    overflow: "hidden"
                  }}
                >
                  {siteLogoUrl ? (
                    <img
                      src={siteLogoUrl}
                      alt={siteName}
                      style={{ width: "100%", height: "100%", objectFit: "cover" }}
                    />
                  ) : (
                    <DefaultSiteLogoIcon style={{ width: "86%", height: "86%" }} />
                  )}
                </div>
                <SwapOutlined style={{ fontSize: 30, color: "rgba(18, 38, 58, 0.42)" }} />
                <div
                  style={{
                    width: 64,
                    height: 64,
                    borderRadius: 18,
                    display: "grid",
                    placeItems: "center",
                    background: "transparent",
                    border: "none",
                    color: "#12263a",
                    overflow: "hidden"
                  }}
                >
                  {uploadedAppIconUrl ? (
                    <img
                      src={uploadedAppIconUrl}
                      alt={appDisplayName}
                      style={{ width: "100%", height: "100%", objectFit: "cover" }}
                    />
                  ) : thirdPartyIconUrl && !thirdPartyIconFailed ? (
                    <img
                      src={thirdPartyIconUrl}
                      alt={appDisplayName}
                      style={{ width: 38, height: 38, objectFit: "contain" }}
                      onError={() => {
                        setThirdPartyIconFailed(true);
                      }}
                    />
                  ) : (
                    <GlobalOutlined style={{ fontSize: 28, color: "rgba(18, 38, 58, 0.6)" }} />
                  )}
                </div>
              </div>
              <Typography.Title level={3} className="auth-authorize-card__title" style={{ margin: 0 }}>
                {showAccountPicker
                  ? t("auth.authorize.chooseAccountTitle", { siteName, appName: appDisplayName })
                  : t("auth.authorize.title", { siteName, appName: appDisplayName })}
              </Typography.Title>
              <Typography.Paragraph type="secondary" className="auth-authorize-card__desc" style={{ margin: 0 }}>
                {showAccountPicker
                  ? t("auth.authorize.chooseAccountDesc")
                  : t("auth.authorize.desc")}
              </Typography.Paragraph>
              {showIdentitySwitcher ? (
                <div
                  style={{
                    marginTop: 8,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    gap: 8,
                    flexWrap: "wrap",
                  }}
                >
                  <Typography.Text type="secondary" style={{ fontSize: 13 }}>
                    {t("auth.authorize.identitySelectorLabel")}:
                  </Typography.Text>
                  <Select
                    size="middle"
                    value={expectedActiveOrgId}
                    loading={switchingIdentity}
                    disabled={switchingIdentity || authorizing}
                    style={{ minWidth: 180, textAlign: "left" }}
                    options={identityOptions}
                    onChange={(value) => {
                      void handleSwitchAuthorizationIdentity(value);
                    }}
                  />
                </div>
              ) : activeOrgDisplayName ? (
                <div>
                  <Tag color="geekblue" style={{ marginTop: 4 }}>
                    {t("auth.authorize.activeOrgContext", {
                      orgName: activeOrgDisplayName,
                    })}
                  </Tag>
                </div>
              ) : null}
            </Space>
          </div>

          {contextChangedNotice ? (
            <Alert
              type="warning"
              showIcon
              message={t("auth.authorize.identityContextChangedNotice")}
            />
          ) : null}

          {showAccountPicker ? (
            <div
              style={{
                borderRadius: 18,
                padding: 20,
                background: "linear-gradient(180deg, rgba(248,250,252,0.96), rgba(255,255,255,0.98))",
                border: "1px solid rgba(18, 38, 58, 0.08)"
              }}
            >
              <Space direction="vertical" size={16} style={{ width: "100%" }}>
                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: 16,
                    padding: 16,
                    background: "#fff",
                    borderRadius: 16,
                    border: "1px solid rgba(18, 38, 58, 0.08)"
                  }}
                >
                  <Avatar
                    size={56}
                    src={currentUserAvatarURL || undefined}
                    icon={!currentUserAvatarURL ? <UserOutlined /> : undefined}
                    style={!currentUserAvatarURL ? { backgroundColor: "#1677ff" } : undefined}
                  >
                    {getUserInitial(currentUser || undefined)}
                  </Avatar>
                  <Space direction="vertical" size={2} style={{ flex: 1 }}>
                    <Typography.Text strong style={{ fontSize: 16 }}>
                      {currentUser?.displayName || currentUser?.email || t("auth.authorize.currentAccountFallback")}
                    </Typography.Text>
                    <Typography.Text type="secondary">{currentUser?.email || currentUser?.phone || "-"}</Typography.Text>
                  </Space>
                </div>

                <div
                  style={{
                    display: "grid",
                    gap: 12
                  }}
                >
                  <Button
                    type="primary"
                    size="large"
                    disabled={switchingIdentity}
                    loading={authorizing}
                    onClick={() => {
                    setShowAccountPicker(false);
                    if (autoApproveEnabled) {
                      void authorize();
                      return;
                    }
                    setShowConsent(true);
                    setError("");
                  }}>
                    {t("auth.authorize.useCurrentAccount")}
                  </Button>
                  <Button size="large" onClick={navigateToLoginForNewAccount}>
                    {t("auth.authorize.useAnotherAccount")}
                  </Button>
                </div>
              </Space>
            </div>
          ) : null}

          {showConsent ? (
            <>
              <div
                style={{
                  borderRadius: 18,
                  padding: 18,
                  background: "linear-gradient(180deg, rgba(248,250,252,0.96), rgba(255,255,255,0.96))",
                  border: "1px solid rgba(18, 38, 58, 0.08)"
                }}
              >
                <Space direction="vertical" size={14} style={{ width: "100%" }}>
                  <div style={{ display: "flex", justifyContent: "space-between", gap: 12, flexWrap: "wrap" }}>
                    <Typography.Text strong>{t("auth.authorize.permissionTitle")}</Typography.Text>
                    <Tag color="blue">{t("auth.authorize.permissionCount", { count: requestedPermissions.length })}</Tag>
                  </div>
                  {requestedPermissions.map((item) => (
                    <div
                      key={item.key}
                      style={{
                        padding: "14px 16px",
                        borderRadius: 14,
                        background: "#fff",
                        border: "1px solid rgba(18, 38, 58, 0.06)"
                      }}
                    >
                      <Space direction="vertical" size={4} style={{ width: "100%" }}>
                        <Typography.Text strong>{item.title}</Typography.Text>
                        <Typography.Text type="secondary">{item.description}</Typography.Text>
                      </Space>
                    </div>
                  ))}
                </Space>
              </div>

              <Checkbox
                checked={consentAccepted}
                onChange={(event) => setConsentAccepted(event.target.checked)}
              >
                {t("auth.authorize.agreement")}
              </Checkbox>

              <div className="auth-authorize-card__actions-wrap" style={{ display: "flex", justifyContent: "center" }}>
                <Space className="auth-authorize-card__actions">
                  <Button
                    className="auth-authorize-card__action-button"
                    type="primary"
                    size="large"
                    onClick={() => void authorize()}
                    loading={authorizing}
                    disabled={!hasRequiredParams || !consentAccepted || switchingIdentity}
                  >
                    {t("auth.authorize.confirm")}
                  </Button>
                  <Button
                    className="auth-authorize-card__action-button"
                    size="large"
                    onClick={() => {
                      clearAuthorizationSession();
                      navigate(
                        {
                          pathname: "/login",
                          search: withUpdatedSearch(location.search, {
                            prompt_login_satisfied: null,
                            auth_flow: null,
                            tab: "password"
                          })
                        },
                        { replace: true }
                      );
                    }}
                  >
                    {t("auth.authorize.cancel")}
                  </Button>
                </Space>
              </div>
            </>
          ) : null}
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
