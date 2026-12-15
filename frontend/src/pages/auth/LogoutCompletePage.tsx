import { useEffect, useMemo, useRef, useState } from "react";
import { Button, Space, Spin, Typography, message } from "antd";
import { useLocation, useNavigate } from "react-router-dom";
import { api } from "../../api/client";
import { clearAllSessionMeta } from "../../authSession";
import { persistIdentityContext } from "../../identitySession";
import { useTranslation } from "react-i18next";
import {
  ACCOUNT_LOCALE_STORAGE_KEY,
  getBrowserAccountLocale,
} from "../../i18n/accountLocale";
import {
  resolveSafeExternalRedirectURL,
  sanitizeInternalPath,
} from "../../utils/safeRedirect";
import { translateAuthError } from "../../utils/authErrors";

function appendState(target: string, state: string) {
  if (!target || !state) {
    return target;
  }
  try {
    const url = new URL(target);
    url.searchParams.set("state", state);
    return url.toString();
  } catch {
    return target;
  }
}

function appendLocaleForAuthRoute(target: string, locale: string) {
  const fallbackTarget = target || "/login";
  try {
    const url = new URL(fallbackTarget, window.location.origin);
    const isSameOrigin = url.origin === window.location.origin;
    const authRoutes = new Set([
      "/login",
      "/register",
      "/forgot-password",
      "/authorize",
      "/login-mfa",
      "/phone-binding-required",
      "/login-deletion-confirm",
      "/account-session-conflict",
    ]);
    if (
      isSameOrigin &&
      authRoutes.has(url.pathname) &&
      !url.searchParams.get("locale")
    ) {
      url.searchParams.set("locale", locale);
    }
    if (isSameOrigin) {
      return sanitizeInternalPath(
        `${url.pathname}${url.search}${url.hash}`,
        "/login",
      );
    }
    return url.toString();
  } catch {
    return "/login";
  }
}

function isSafeFrontChannelLogoutURL(target: string) {
  try {
    const url = new URL(target);
    if (url.username || url.password || url.hash) {
      return false;
    }
    return url.protocol === "https:" || url.protocol === "http:";
  } catch {
    return false;
  }
}

type LogoutFrontChannelResponse = {
  valid?: boolean;
  uris?: string[];
  post_logout_redirect_uri?: string;
  state?: string;
};

type LogoutConfirmInfoResponse = {
  valid?: boolean;
  app_name?: string;
  return_url?: string;
};

export function LogoutCompletePage() {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const location = useLocation();
  const navigate = useNavigate();
  const search = useMemo(
    () => new URLSearchParams(location.search),
    [location.search],
  );
  const logoutTx = search.get("logout_tx") || "";
  const confirmTx = search.get("confirm_tx") || "";
  const confirmTxRef = useRef(confirmTx);
  if (confirmTx) {
    confirmTxRef.current = confirmTx;
  }
  const [frontChannelLogoutURIs, setFrontChannelLogoutURIs] = useState<
    string[]
  >([]);
  const [confirmState, setConfirmState] = useState<{
    active: boolean;
    submitting: boolean;
    appName: string;
    returnUrl: string;
  }>({
    active: false,
    submitting: false,
    appName: "",
    returnUrl: "",
  });

  const completeLogoutPayload = (res: LogoutFrontChannelResponse) => {
    const browserLocale = getBrowserAccountLocale();
    const fallbackInternalTarget = appendLocaleForAuthRoute(
      "/login",
      browserLocale,
    );
    clearAllSessionMeta();
    persistIdentityContext(null, { broadcast: true });
    localStorage.removeItem(ACCOUNT_LOCALE_STORAGE_KEY);

    const safeURIs = (res.uris || [])
      .map((item) => item.trim())
      .filter((item) => item && isSafeFrontChannelLogoutURL(item));
    setFrontChannelLogoutURIs(safeURIs);

    const verifiedRedirect = (res.post_logout_redirect_uri || "").trim();
    const verifiedState = (res.state || "").trim();
    const redirectTarget = verifiedRedirect
      ? appendLocaleForAuthRoute(
          appendState(verifiedRedirect, verifiedState),
          browserLocale,
        )
      : fallbackInternalTarget;
    const delayMs = safeURIs.length > 0 ? 1200 : 250;
    window.setTimeout(() => {
      if (verifiedRedirect) {
        const safeExternal = resolveSafeExternalRedirectURL(redirectTarget);
        if (safeExternal) {
          window.location.assign(safeExternal);
          return;
        }
      }
      navigate(sanitizeInternalPath(redirectTarget, "/login"), {
        replace: true,
      });
    }, delayMs);
  };

  async function handleConfirmLogout() {
    const tx = confirmTxRef.current.trim();
    if (!tx || confirmState.submitting) {
      return;
    }
    setConfirmState((prev) => ({ ...prev, submitting: true }));
    try {
      const res = await api<LogoutFrontChannelResponse>(
        "/auth/logout-confirm",
        {
          method: "POST",
          body: JSON.stringify({ tx }),
        },
      );
      setConfirmState((prev) => ({
        ...prev,
        active: false,
        submitting: false,
      }));
      completeLogoutPayload(res);
    } catch (err) {
      setConfirmState((prev) => ({ ...prev, submitting: false }));
      void messageApi.error(
        translateAuthError(
          err instanceof Error ? err.message : "",
          t,
          t("auth.logoutConfirmFailed"),
        ),
      );
    }
  }

  function handleCancelLogout() {
    const safeExternal = confirmState.returnUrl
      ? resolveSafeExternalRedirectURL(confirmState.returnUrl)
      : "";
    if (safeExternal) {
      window.location.assign(safeExternal);
      return;
    }
    navigate("/", { replace: true });
  }

  useEffect(() => {
    if (location.search) {
      window.history.replaceState(null, "", location.pathname);
    }

    let cancelled = false;
    let timer: number | undefined;
    const browserLocale = getBrowserAccountLocale();
    const fallbackInternalTarget = appendLocaleForAuthRoute(
      "/login",
      browserLocale,
    );

    const scheduleRedirect = (target: string, allowExternal: boolean, delayMs: number) => {
      timer = window.setTimeout(() => {
        if (cancelled) {
          return;
        }
        if (allowExternal) {
          const safeExternal = resolveSafeExternalRedirectURL(target);
          if (safeExternal) {
            window.location.assign(safeExternal);
            return;
          }
        }
        navigate(sanitizeInternalPath(target, "/login"), { replace: true });
      }, delayMs);
    };

    if (confirmTx) {
      void api<LogoutConfirmInfoResponse>(
        `/auth/logout-confirm?tx=${encodeURIComponent(confirmTx)}`,
      )
        .then((res) => {
          if (cancelled) {
            return;
          }
          if (!res.valid) {
            scheduleRedirect("/", false, 150);
            return;
          }
          setConfirmState({
            active: true,
            submitting: false,
            appName: (res.app_name || "").trim(),
            returnUrl: (res.return_url || "").trim(),
          });
        })
        .catch(() => {
          if (!cancelled) {
            scheduleRedirect("/", false, 150);
          }
        });
      return () => {
        cancelled = true;
        if (timer !== undefined) {
          window.clearTimeout(timer);
        }
      };
    }

    if (!logoutTx) {
      // Bare visits without a server-issued logout_tx must never trust URL redirect/iframe parameters
      // and must not clear active client session metadata.
      scheduleRedirect(fallbackInternalTarget, false, 150);
      return () => {
        cancelled = true;
        if (timer !== undefined) {
          window.clearTimeout(timer);
        }
      };
    }

    void api<LogoutFrontChannelResponse>(
      `/auth/logout-frontchannel?tx=${encodeURIComponent(logoutTx)}`,
    )
      .then((res) => {
        if (cancelled) {
          return;
        }
        if (!res.valid) {
          scheduleRedirect(fallbackInternalTarget, false, 150);
          return;
        }
        clearAllSessionMeta();
        persistIdentityContext(null, { broadcast: true });
        localStorage.removeItem(ACCOUNT_LOCALE_STORAGE_KEY);

        const safeURIs = (res.uris || [])
          .map((item) => item.trim())
          .filter((item) => item && isSafeFrontChannelLogoutURL(item));
        setFrontChannelLogoutURIs(safeURIs);

        const verifiedRedirect = (res.post_logout_redirect_uri || "").trim();
        const verifiedState = (res.state || "").trim();
        const redirectTarget = verifiedRedirect
          ? appendLocaleForAuthRoute(
              appendState(verifiedRedirect, verifiedState),
              browserLocale,
            )
          : fallbackInternalTarget;
        scheduleRedirect(
          redirectTarget,
          Boolean(verifiedRedirect),
          safeURIs.length > 0 ? 1200 : 250,
        );
      })
      .catch(() => {
        if (!cancelled) {
          scheduleRedirect(fallbackInternalTarget, false, 250);
        }
      });

    return () => {
      cancelled = true;
      if (timer !== undefined) {
        window.clearTimeout(timer);
      }
    };
  }, [confirmTx, location.pathname, location.search, logoutTx, navigate]);

  return (
    <div className="center-page">
      {contextHolder}
      <div
        style={{
          width: "min(420px, calc(100vw - 32px))",
          padding: 32,
          borderRadius: 20,
          background: "#fff",
          border: "1px solid rgba(18, 38, 58, 0.08)",
          boxShadow: "0 18px 48px rgba(15, 23, 42, 0.08)",
          textAlign: "center",
        }}
      >
        {confirmState.active ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Typography.Title level={4} style={{ margin: 0 }}>
              {t("auth.logoutConfirmTitle")}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ margin: 0 }}>
              {confirmState.appName
                ? t("auth.logoutConfirmDescWithApp", {
                    appName: confirmState.appName,
                  })
                : t("auth.logoutConfirmDesc")}
            </Typography.Paragraph>
            <Space size={12} style={{ justifyContent: "center", width: "100%", marginTop: 4 }}>
              <Button
                type="primary"
                danger
                size="large"
                loading={confirmState.submitting}
                onClick={() => void handleConfirmLogout()}
              >
                {t("auth.logoutConfirmAction")}
              </Button>
              <Button
                size="large"
                disabled={confirmState.submitting}
                onClick={handleCancelLogout}
              >
                {t("auth.logoutCancelAction")}
              </Button>
            </Space>
          </Space>
        ) : (
          <>
            <Spin />
            <Typography.Title level={4} style={{ marginTop: 18, marginBottom: 8 }}>
              {t("auth.logoutProgressTitle")}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("auth.logoutProgressDesc")}
            </Typography.Paragraph>
          </>
        )}
        {frontChannelLogoutURIs.map((item) => (
          <iframe
            key={item}
            src={item}
            title={item}
            referrerPolicy="no-referrer"
            style={{ display: "none", width: 0, height: 0, border: 0 }}
          />
        ))}
      </div>
    </div>
  );
}
