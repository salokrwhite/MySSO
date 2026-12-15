import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import i18n, {
  normalizeAccountLocale,
  type AccountLocale,
} from "../../i18n/accountLocale";
import { developerRemoteLocaleMap } from "./developerLocaleRemoteMap.generated";

const NAMESPACE = "developer";
const remoteLocaleEnabled = import.meta.env.VITE_REMOTE_LOCALE === "1";

type DeveloperLocale = "zh-CN" | "en-US";
type DeveloperMessages = {
  menu: {
    integration: string;
    docsManual: string;
    docsQuickstart: string;
    docsAuthTokens: string;
    docsScopesClaims: string;
    docsLogoutSession: string;
    docsAccessControl: string;
    docsTroubleshooting: string;
    docsExamples: string;
  };
  appLayout: {
    role: string;
  };
};

type LocaleModule = {
  default: Record<string, unknown>;
};

const loaded = new Set<string>();
const loading = new Map<string, Promise<void>>();

const localLocaleLoaders: Record<DeveloperLocale, () => Promise<LocaleModule>> = {
  "zh-CN": () => import("./remote-locales/developer-zh-CN"),
  "en-US": () => import("./remote-locales/developer-en-US"),
};

const remoteLocaleLoaders: Record<DeveloperLocale, () => Promise<LocaleModule>> = {
  "zh-CN": async () => {
    const remoteUrl = developerRemoteLocaleMap["zh-CN"];
    if (!remoteUrl) {
      return localLocaleLoaders["zh-CN"]();
    }
    return import(/* @vite-ignore */ remoteUrl) as Promise<LocaleModule>;
  },
  "en-US": async () => {
    const remoteUrl = developerRemoteLocaleMap["en-US"];
    if (!remoteUrl) {
      return localLocaleLoaders["en-US"]();
    }
    return import(/* @vite-ignore */ remoteUrl) as Promise<LocaleModule>;
  },
};

const localeLoaders = remoteLocaleEnabled ? remoteLocaleLoaders : localLocaleLoaders;

const fallbackMessages: Record<DeveloperLocale, DeveloperMessages> = {
  "zh-CN": {
    menu: {
      integration: "对接文档",
      docsManual: "开发手册",
      docsQuickstart: "快速开始与端点",
      docsAuthTokens: "授权与令牌",
      docsScopesClaims: "Scope 与用户信息",
      docsLogoutSession: "单点登出与会话",
      docsAccessControl: "访问控制与权限",
      docsTroubleshooting: "错误码与上线检查",
      docsExamples: "语言示例",
    },
    appLayout: {
      role: "开发者",
    },
  },
  "en-US": {
    menu: {
      integration: "Integration Docs",
      docsManual: "Developer Manual",
      docsQuickstart: "Quick Start & Endpoints",
      docsAuthTokens: "Authorization & Tokens",
      docsScopesClaims: "Scopes & Claims",
      docsLogoutSession: "Logout & Sessions",
      docsAccessControl: "Access Control",
      docsTroubleshooting: "Errors & Checklist",
      docsExamples: "Language Examples",
    },
    appLayout: {
      role: "Developer",
    },
  },
};

function resolveDeveloperLocale(language?: string | null): DeveloperLocale {
  const normalized = normalizeAccountLocale(language);
  if (normalized === "zh-CN" || normalized === "zh-TW") {
    return "zh-CN";
  }
  return "en-US";
}

function addDeveloperResourceBundles(
  locale: DeveloperLocale,
  resource: Record<string, unknown>,
) {
  const localesToRegister: AccountLocale[] =
    locale === "zh-CN" ? ["zh-CN", "zh-TW"] : ["en-US"];

  localesToRegister.forEach((lng) => {
    const key = `${lng}:${NAMESPACE}`;
    if (loaded.has(key)) {
      return;
    }
    i18n.addResourceBundle(lng, NAMESPACE, resource, true, true);
    loaded.add(key);
  });
}

export function isDeveloperTranslationsLoaded(language?: string | null) {
  const locale = resolveDeveloperLocale(language);
  return loaded.has(`${locale}:${NAMESPACE}`);
}

export async function ensureDeveloperTranslationsLoaded(language?: string | null) {
  const locale = resolveDeveloperLocale(language);
  const cacheKey = `${locale}:${NAMESPACE}`;

  if (loaded.has(cacheKey)) {
    return;
  }

  if (loading.has(cacheKey)) {
    await loading.get(cacheKey);
    return;
  }

  const task = localeLoaders[locale]()
    .then((module) => {
      addDeveloperResourceBundles(locale, module.default);
    })
    .finally(() => {
      loading.delete(cacheKey);
    });

  loading.set(cacheKey, task);
  await task;
}

export function getDeveloperFallbackMessages(language?: string | null) {
  return fallbackMessages[resolveDeveloperLocale(language)];
}

export function useDeveloperTranslation() {
  const translation = useTranslation(NAMESPACE);
  const [ready, setReady] = useState(() =>
    isDeveloperTranslationsLoaded(i18n.language),
  );

  useEffect(() => {
    let active = true;
    if (isDeveloperTranslationsLoaded(i18n.language)) {
      setReady(true);
      return;
    }

    setReady(false);
    void ensureDeveloperTranslationsLoaded(i18n.language).then(() => {
      if (!active) {
        return;
      }
      setReady(true);
    });

    return () => {
      active = false;
    };
  }, [i18n.language]);

  return {
    ...translation,
    ready,
  };
}
