import { Alert, Button, Card, Space, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { api } from "../../api/client";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  accountLocaleLabel,
  normalizeAccountLocale,
  type AccountLocale
} from "../../i18n/accountLocale";
import { applyPreferredLocaleFromSession } from "../../i18n/accountLocalePreference";
import { useTranslation } from "react-i18next";
import type { TranslateFn } from "../../utils/authErrors";
import {
  buildFirstPartyLoginPath,
  clearPendingAuthorization,
  getPendingAuthorization,
  validateIDToken
} from "./oidc";
import { AccountLanguageModal } from "../../components/AccountLanguageModal";
import {
  buildStoredSessionMeta,
  persistBrowserAndTabSessionMeta,
  readUserRole,
} from "../../authSession";
import {
  type MeIdentityResponse,
  fetchAndSyncIdentityContext,
  resolvePostLoginDestination,
  resolvePostLoginPath,
} from "../../identitySession";
import { sanitizeInternalPath } from "../../utils/safeRedirect";
import { translateAuthError } from "../../utils/authErrors";
import { translateAuthorizeError } from "./authorizeHelpers";

const OIDC_EXCHANGE_LOCK_PREFIX = "oidc_exchange_lock_";
const OIDC_CALLBACK_TIMEOUT_MS = 15000;

type CallbackErrorState =
  | {
      kind: "authorize";
      authorizeError: string;
      authorizeErrorDescription: string;
    }
  | { kind: "missing_params" }
  | { kind: "context_expired" }
  | { kind: "exchange_failed"; rawMessage?: string };

function resolveCallbackErrorDisplay(
  state: CallbackErrorState,
  t: TranslateFn,
): { title: string; description: string } {
  switch (state.kind) {
    case "missing_params":
      return {
        title: t("auth.callbackMissingParams"),
        description: t("auth.callbackActionHint"),
      };
    case "context_expired":
      return {
        title: t("auth.callbackContextExpiredTitle"),
        description: t("auth.callbackContextExpiredDesc"),
      };
    case "authorize": {
      const description = state.authorizeErrorDescription.trim();
      const code = state.authorizeError.trim();
      let title = "";
      if (description) {
        const authorizeTranslated = translateAuthorizeError(description, t);
        title =
          authorizeTranslated !== description
            ? authorizeTranslated
            : translateAuthError(description, t, description);
      } else if (code === "access_denied") {
        title = t("auth.accessDenied");
      } else if (code) {
        const authorizeTranslated = translateAuthorizeError(code, t);
        title =
          authorizeTranslated !== code
            ? authorizeTranslated
            : translateAuthError(code, t, code);
      } else {
        title = t("auth.tokenExchangeFailed");
      }
      return {
        title,
        description: t("auth.callbackActionHint"),
      };
    }
    case "exchange_failed": {
      const raw = (state.rawMessage || "").trim();
      return {
        title: raw
          ? translateAuthError(raw, t, t("auth.tokenExchangeFailed"))
          : t("auth.tokenExchangeFailed"),
        description: t("auth.callbackActionHint"),
      };
    }
  }
}

function getRoleHomePathByRole(role?: string) {
  if (role === "admin") {
    return "/admin";
  }
  return "/me";
}

export function CallbackPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const { t, i18n } = useTranslation();
  const search = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const [errorState, setErrorState] = useState<CallbackErrorState | null>(null);
  const [retrying, setRetrying] = useState(false);
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const accountLocale = normalizeAccountLocale(i18n.language);

  function updateAccountLocale(nextLocale: AccountLocale) {
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, nextLocale);
    void i18n.changeLanguage(nextLocale);
    const nextSearch = new URLSearchParams(location.search);
    nextSearch.set("locale", nextLocale);
    navigate(
      {
        pathname: location.pathname,
        search: `?${nextSearch.toString()}`
      },
      { replace: true }
    );
  }

  async function handleRetryLogin() {
    setRetrying(true);
    try {
      const path = await buildFirstPartyLoginPath();
      navigate(path, { replace: true });
    } catch {
      navigate("/login", { replace: true });
    } finally {
      setRetrying(false);
    }
  }

  async function syncBrowserSessionMetaFromServer() {
    const me = await api<MeIdentityResponse>("/me");
    if (me.user?.id) {
      persistBrowserAndTabSessionMeta(
        buildStoredSessionMeta(
          me.user.role || "user",
          new Date().toISOString(),
          {
            id: me.user.id,
            email: me.user.email,
            display_name: me.user.display_name,
          },
        ),
      );
    }
  }

  async function tryRecoverActiveSession() {
    try {
      await syncBrowserSessionMetaFromServer();
      const [ctx] = await Promise.all([
        fetchAndSyncIdentityContext(),
        applyPreferredLocaleFromSession().catch(() => undefined),
      ]);
      if (ctx?.userId) {
        navigate(resolvePostLoginPath(ctx, search.get("org") || ""), { replace: true });
        return true;
      }
    } catch {
      // No active session
    }
    return false;
  }

  useEffect(() => {
    let cancelled = false;

    async function exchangeCode() {
      setErrorState(null);
      const params = new URLSearchParams(location.search);
      const code = params.get("code") || "";
      const state = params.get("state") || "";
      const authorizeError = params.get("error") || "";
      const authorizeErrorDescription = params.get("error_description") || "";

      // Strip sensitive OAuth code/state parameters from the address bar immediately.
      if (code || state) {
        try {
          const cleanUrl = new URL(window.location.href);
          cleanUrl.searchParams.delete("code");
          cleanUrl.searchParams.delete("state");
          window.history.replaceState(null, "", cleanUrl.pathname + cleanUrl.search + cleanUrl.hash);
        } catch {
          // ignore history API failures
        }
      }
      const completedStateKey = state ? `${OIDC_EXCHANGE_LOCK_PREFIX}done:${state}` : "";

      try {
        if (authorizeError || authorizeErrorDescription) {
          if (!cancelled) {
            setErrorState({
              kind: "authorize",
              authorizeError,
              authorizeErrorDescription,
            });
          }
          return;
        }

        if (!code || !state) {
          if (!cancelled) {
            setErrorState({ kind: "missing_params" });
          }
          return;
        }

        const pending = getPendingAuthorization(state);
        if (!pending) {
          // Only allow idempotent recovery if this exact state was already exchanged in this tab.
          if (completedStateKey && sessionStorage.getItem(completedStateKey) === "1") {
            if (await tryRecoverActiveSession()) {
              return;
            }
          }
          if (!cancelled) {
            setErrorState({ kind: "context_expired" });
          }
          return;
        }

        const exchangeLockKey = `${OIDC_EXCHANGE_LOCK_PREFIX}${state}:${code}`;
        if (sessionStorage.getItem(exchangeLockKey) === "1") {
          return;
        }
        sessionStorage.setItem(exchangeLockKey, "1");
        const payload = await api<{
          id_token?: string;
        }>("/auth/oidc-exchange", {
          method: "POST",
          timeout_ms: OIDC_CALLBACK_TIMEOUT_MS,
          body: JSON.stringify({
            code,
            redirect_uri: pending.redirectUri,
            code_verifier: pending.codeVerifier
          })
        });
        await validateIDToken(String(payload.id_token || ""), pending);
        const postLoginRedirect = pending.postLoginRedirect?.trim() || "";
        clearPendingAuthorization(state);
        sessionStorage.removeItem(exchangeLockKey);
        if (completedStateKey) {
          sessionStorage.setItem(completedStateKey, "1");
        }
        if (!cancelled) {
          await syncBrowserSessionMetaFromServer().catch(() => undefined);
          const [ctx] = await Promise.all([
            fetchAndSyncIdentityContext().catch(() => null),
            applyPreferredLocaleFromSession().catch(() => undefined),
          ]);
          const requestedOrg = search.get("org") || "";
          if (ctx) {
            navigate(
              resolvePostLoginDestination(ctx, {
                redirect: postLoginRedirect,
                requestedOrg,
              }),
              { replace: true }
            );
          } else {
            navigate(
              sanitizeInternalPath(
                postLoginRedirect,
                getRoleHomePathByRole(readUserRole()),
              ),
              { replace: true },
            );
          }
        }
      } catch (err) {
        if (code && state) {
          sessionStorage.removeItem(`${OIDC_EXCHANGE_LOCK_PREFIX}${state}:${code}`);
        }
        const rawMessage = err instanceof Error ? err.message : "";
        if (
          rawMessage.includes("authorization code expired") ||
          rawMessage.includes("invalid code") ||
          rawMessage.includes("pkce")
        ) {
          if (completedStateKey && sessionStorage.getItem(completedStateKey) === "1") {
            if (await tryRecoverActiveSession()) {
              return;
            }
          }
          if (!cancelled) {
            setErrorState({ kind: "context_expired" });
          }
          return;
        }
        const nextRawError =
          err instanceof Error && err.name === "AbortError" ? "" : rawMessage;
        if (!cancelled) {
          setErrorState({
            kind: "exchange_failed",
            rawMessage: nextRawError,
          });
        }
      }
    }

    void exchangeCode();
    return () => {
      cancelled = true;
    };
  }, [location.search]);

  useEffect(() => {
    const locale = search.get("locale");
    if (!locale) {
      return;
    }
    const normalizedLocale = normalizeAccountLocale(locale);
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, normalizedLocale);
    void i18n.changeLanguage(normalizedLocale);
  }, [i18n, search]);

  if (!errorState) {
    return null;
  }

  const resolvedError = resolveCallbackErrorDisplay(errorState, t);

  return (
    <div className="center-page">
      <div className="auth-page-toolbar">
        <Button type="link" className="auth-language-button" onClick={() => setLanguageModalOpen(true)}>
          {accountLocaleLabel[accountLocale]}
        </Button>
      </div>
      <Card className="auth-card">
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Typography.Title level={3} style={{ marginBottom: 0 }}>
            {t("auth.oidcCallbackFailed")}
          </Typography.Title>
          <Alert
            type="warning"
            showIcon
            message={resolvedError.title}
            description={resolvedError.description}
          />
          <Space wrap style={{ width: "100%", justifyContent: "center" }}>
            <Button type="primary" loading={retrying} onClick={() => void handleRetryLogin()}>
              {t("auth.retryLogin")}
            </Button>
            <Button onClick={() => navigate("/", { replace: true })}>
              {t("auth.backToHome")}
            </Button>
          </Space>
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
    </div>
  );
}
