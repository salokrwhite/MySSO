import { Alert, Button, Card, Space, Typography } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { api } from "../../api/client";
import { accountLocaleLabel } from "../../i18n/accountLocale";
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
import { resolveRoleAwareRedirect } from "../../roleRouting";
import { translateAuthError } from "../../utils/authErrors";
import { translateAuthorizeError } from "./authorizeHelpers";
import { useAccountLocaleControl } from "./hooks/useAccountLocaleControl";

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

type CallbackExchangeOutcome =
  | { type: "redirect"; target: string }
  | { type: "error"; errorState: CallbackErrorState }
  | { type: "noop" };

const inflightCallbackExchanges = new Map<
  string,
  Promise<CallbackExchangeOutcome>
>();

export function CallbackPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const { t } = useTranslation();
  const search = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const [errorState, setErrorState] = useState<CallbackErrorState | null>(null);
  const [retrying, setRetrying] = useState(false);
  const handledExchangeKeyRef = useRef<string | null>(null);
  const {
    accountLocale,
    languageModalOpen,
    setLanguageModalOpen,
    updateAccountLocale,
  } = useAccountLocaleControl({
    buildNextSearch: (nextLocale, routerSearch) => {
      const liveSearch =
        typeof window !== "undefined" ? window.location.search : routerSearch;
      const nextSearch = new URLSearchParams(liveSearch);
      nextSearch.delete("code");
      nextSearch.delete("state");
      nextSearch.set("locale", nextLocale);
      const query = nextSearch.toString();
      return query ? `?${query}` : "";
    },
  });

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

  async function tryRecoverActiveSession(requestedOrg: string): Promise<string | null> {
    try {
      await syncBrowserSessionMetaFromServer();
      const [ctx] = await Promise.all([
        fetchAndSyncIdentityContext(),
        applyPreferredLocaleFromSession().catch(() => undefined),
      ]);
      if (ctx?.userId) {
        return resolvePostLoginPath(ctx, requestedOrg);
      }
    } catch {
      // No active session
    }
    return null;
  }

  useEffect(() => {
    let cancelled = false;

    async function runExchange(): Promise<CallbackExchangeOutcome> {
      const params = new URLSearchParams(location.search);
      const code = params.get("code") || "";
      const state = params.get("state") || "";
      const requestedOrg = params.get("org") || "";
      const authorizeError = params.get("error") || "";
      const authorizeErrorDescription = params.get("error_description") || "";
      const exchangeKey = `${code}|${state}|${authorizeError}|${authorizeErrorDescription}`;

      if (
        handledExchangeKeyRef.current !== null &&
        !inflightCallbackExchanges.has(exchangeKey) &&
        (handledExchangeKeyRef.current === exchangeKey ||
          (!code && !state && !authorizeError && !authorizeErrorDescription))
      ) {
        return { type: "noop" };
      }
      handledExchangeKeyRef.current = exchangeKey;

      const existingInflight = inflightCallbackExchanges.get(exchangeKey);
      if (existingInflight) {
        return existingInflight;
      }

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

      const task = (async (): Promise<CallbackExchangeOutcome> => {
        try {
          if (authorizeError || authorizeErrorDescription) {
            return {
              type: "error",
              errorState: {
                kind: "authorize",
                authorizeError,
                authorizeErrorDescription,
              },
            };
          }

          if (!code || !state) {
            return {
              type: "error",
              errorState: { kind: "missing_params" },
            };
          }

          const pending = getPendingAuthorization(state);
          if (!pending) {
            if (completedStateKey && sessionStorage.getItem(completedStateKey) === "1") {
              const recoveredPath = await tryRecoverActiveSession(requestedOrg);
              if (recoveredPath) {
                return { type: "redirect", target: recoveredPath };
              }
            }
            return {
              type: "error",
              errorState: { kind: "context_expired" },
            };
          }

          const exchangeLockKey = `${OIDC_EXCHANGE_LOCK_PREFIX}${state}:${code}`;
          if (sessionStorage.getItem(exchangeLockKey) === "1") {
            return { type: "noop" };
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
              code_verifier: pending.codeVerifier,
            }),
          });
          await validateIDToken(String(payload.id_token || ""), pending);
          const postLoginRedirect = pending.postLoginRedirect?.trim() || "";
          clearPendingAuthorization(state);
          sessionStorage.removeItem(exchangeLockKey);
          if (completedStateKey) {
            sessionStorage.setItem(completedStateKey, "1");
          }
          await syncBrowserSessionMetaFromServer().catch(() => undefined);
          const [ctx] = await Promise.all([
            fetchAndSyncIdentityContext().catch(() => null),
            applyPreferredLocaleFromSession().catch(() => undefined),
          ]);
          const destination = ctx
            ? resolvePostLoginDestination(ctx, {
                redirect: postLoginRedirect,
                requestedOrg,
              })
            : resolveRoleAwareRedirect(postLoginRedirect, readUserRole());
          return { type: "redirect", target: destination };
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
              const recoveredPath = await tryRecoverActiveSession(requestedOrg);
              if (recoveredPath) {
                return { type: "redirect", target: recoveredPath };
              }
            }
            return {
              type: "error",
              errorState: { kind: "context_expired" },
            };
          }
          const nextRawError =
            err instanceof Error && err.name === "AbortError" ? "" : rawMessage;
          return {
            type: "error",
            errorState: {
              kind: "exchange_failed",
              rawMessage: nextRawError,
            },
          };
        } finally {
          window.setTimeout(() => {
            if (inflightCallbackExchanges.get(exchangeKey) === task) {
              inflightCallbackExchanges.delete(exchangeKey);
            }
          }, 5000);
        }
      })();

      inflightCallbackExchanges.set(exchangeKey, task);
      return task;
    }

    void runExchange().then((outcome) => {
      if (cancelled) {
        return;
      }
      if (outcome.type === "redirect") {
        navigate(outcome.target, { replace: true });
      } else if (outcome.type === "error") {
        setErrorState(outcome.errorState);
      }
    });
    return () => {
      cancelled = true;
    };
  }, [location.search, navigate]);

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
        onSelect={(locale) => void updateAccountLocale(locale)}
      />
    </div>
  );
}
