import { useEffect, useMemo, useState } from "react";
import { Spin, Typography } from "antd";
import { useLocation, useNavigate } from "react-router-dom";
import { api } from "../../api/client";
import { clearAllSessionMeta } from "../../authSession";
import { useTranslation } from "react-i18next";
import { ACCOUNT_LOCALE_STORAGE_KEY, getBrowserAccountLocale } from "../../i18n/accountLocale";

function clearBrowserSession() {
  clearAllSessionMeta();
}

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
      "/account-session-conflict"
    ]);
    if (isSameOrigin && authRoutes.has(url.pathname) && !url.searchParams.get("locale")) {
      url.searchParams.set("locale", locale);
    }
    if (isSameOrigin) {
      return `${url.pathname}${url.search}${url.hash}`;
    }
    return url.toString();
  } catch {
    return fallbackTarget;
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

export function LogoutCompletePage() {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const search = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const postLogoutRedirectURI = search.get("post_logout_redirect_uri") || "";
  const state = search.get("state") || "";
  const logoutTx = search.get("logout_tx") || "";
  const initialQueryFrontChannelURIs = useMemo(
    () =>
      search
        .getAll("frontchannel_logout_uri")
        .map((item) => item.trim())
        .filter((item) => item && isSafeFrontChannelLogoutURL(item)),
    [search]
  );
  const [frontChannelLogoutURIs, setFrontChannelLogoutURIs] = useState<string[]>(
    initialQueryFrontChannelURIs
  );

  useEffect(() => {
    clearBrowserSession();
    localStorage.removeItem(ACCOUNT_LOCALE_STORAGE_KEY);

    if (logoutTx || initialQueryFrontChannelURIs.length > 0) {
      const cleanParams = new URLSearchParams(location.search);
      cleanParams.delete("logout_tx");
      cleanParams.delete("frontchannel_logout_uri");
      const cleanSearch = cleanParams.toString();
      window.history.replaceState(
        null,
        "",
        `${location.pathname}${cleanSearch ? `?${cleanSearch}` : ""}`
      );
    }

    let cancelled = false;
    let timer: number | undefined;
    const browserLocale = getBrowserAccountLocale();
    const redirectTarget = appendLocaleForAuthRoute(
      appendState(postLogoutRedirectURI, state) || "/login",
      browserLocale
    );

    const scheduleRedirect = (delayMs: number) => {
      timer = window.setTimeout(() => {
        if (cancelled) {
          return;
        }
        if (redirectTarget.startsWith("http://") || redirectTarget.startsWith("https://")) {
          window.location.assign(redirectTarget);
          return;
        }
        navigate(redirectTarget, { replace: true });
      }, delayMs);
    };

    if (logoutTx) {
      void api<{ uris?: string[] }>(`/auth/logout-frontchannel?tx=${encodeURIComponent(logoutTx)}`)
        .then((res) => {
          if (cancelled) {
            return;
          }
          const safeURIs = (res.uris || [])
            .map((item) => item.trim())
            .filter((item) => item && isSafeFrontChannelLogoutURL(item));
          setFrontChannelLogoutURIs(safeURIs);
          scheduleRedirect(safeURIs.length > 0 ? 1200 : 250);
        })
        .catch(() => {
          if (!cancelled) {
            scheduleRedirect(250);
          }
        });
    } else {
      scheduleRedirect(initialQueryFrontChannelURIs.length > 0 ? 1200 : 250);
    }

    return () => {
      cancelled = true;
      if (timer !== undefined) {
        window.clearTimeout(timer);
      }
    };
  }, [initialQueryFrontChannelURIs.length, location.pathname, location.search, logoutTx, navigate, postLogoutRedirectURI, state]);

  return (
    <div className="center-page">
      <div
        style={{
          width: "min(420px, calc(100vw - 32px))",
          padding: 32,
          borderRadius: 20,
          background: "#fff",
          border: "1px solid rgba(18, 38, 58, 0.08)",
          boxShadow: "0 18px 48px rgba(15, 23, 42, 0.08)",
          textAlign: "center"
        }}
      >
        <Spin />
        <Typography.Title level={4} style={{ marginTop: 18, marginBottom: 8 }}>
          {t("auth.logoutProgressTitle")}
        </Typography.Title>
        <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
          {t("auth.logoutProgressDesc")}
        </Typography.Paragraph>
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
