import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import { remoteLocaleMap } from "./localeRemoteMap.generated";

type LocaleModule = {
  default: {
    translation: Record<string, unknown>;
  };
};

export const accountLocales = [
  "zh-CN",
  "zh-TW",
  "ja-JP",
  "en-US",
  "ko-KR",
  "de-DE",
  "fr-FR",
  "id-ID",
  "th-TH",
  "es-MX",
  "vi-VN",
  "tr-TR",
  "pt-BR",
  "ar-SA",
  "ru-RU"
] as const;

export type AccountLocale = (typeof accountLocales)[number];

export const ACCOUNT_LOCALE_STORAGE_KEY = "account_locale";

const rtlLocaleSet = new Set<AccountLocale>(["ar-SA"]);

export function isRTLLocale(value?: string | null): boolean {
  const normalized = resolveAccountLocale(value);
  return normalized ? rtlLocaleSet.has(normalized) : false;
}

export function getLocaleDirection(value?: string | null): "rtl" | "ltr" {
  return isRTLLocale(value) ? "rtl" : "ltr";
}

export function applyDocumentLocaleAttributes(locale: AccountLocale) {
  if (typeof document === "undefined") {
    return;
  }
  const direction = getLocaleDirection(locale);
  document.documentElement.lang = locale;
  document.documentElement.dir = direction;
  document.body?.setAttribute("dir", direction);
}

const accountLocaleLabelMap: Record<AccountLocale, string> = {
  "zh-CN": "简体中文",
  "zh-TW": "繁體中文",
  "ja-JP": "日本語",
  "en-US": "English",
  "ko-KR": "한국어",
  "de-DE": "Deutsch",
  "fr-FR": "Français",
  "id-ID": "Bahasa Indonesia",
  "th-TH": "ภาษาไทย",
  "es-MX": "Español (México)",
  "vi-VN": "Tiếng Việt",
  "tr-TR": "Türkçe",
  "pt-BR": "Português (Brasil)",
  "ar-SA": "العربية",
  "ru-RU": "Русский"
};

const englishLocaleLabelOverrides: Partial<Record<AccountLocale, string>> = {
  "ar-SA": "Arabic",
  "de-DE": "German",
  "en-US": "English",
  "es-MX": "Spanish (Mexico)",
  "fr-FR": "French",
  "id-ID": "Indonesian",
  "ja-JP": "Japanese",
  "ko-KR": "Korean",
  "pt-BR": "Portuguese (Brazil)",
  "ru-RU": "Russian",
  "th-TH": "Thai",
  "tr-TR": "Turkish",
  "vi-VN": "Vietnamese",
  "zh-CN": "Chinese (Simplified)",
  "zh-TW": "Chinese (Traditional)"
};

const englishDisplayNames = new Intl.DisplayNames(["en"], { type: "language" });

function getEnglishLocaleLabel(locale: AccountLocale) {
  return englishLocaleLabelOverrides[locale] ?? englishDisplayNames.of(locale) ?? locale;
}

export const accountLocaleMeta: Record<
  AccountLocale,
  {
    label: string;
    englishLabel: string;
  }
> = Object.fromEntries(
  accountLocales.map((locale) => [
    locale,
    {
      label: accountLocaleLabelMap[locale],
      englishLabel: getEnglishLocaleLabel(locale)
    }
  ])
) as Record<AccountLocale, { label: string; englishLabel: string }>;

export const accountLocaleLabel: Record<AccountLocale, string> = Object.fromEntries(
  accountLocales.map((locale) => [locale, accountLocaleMeta[locale].label])
) as Record<AccountLocale, string>;

const fixedFirstRowLocales = accountLocales.slice(0, 5);
const sortedRemainingLocales = [...accountLocales.slice(5)].sort((left, right) =>
  accountLocaleMeta[left].englishLabel.localeCompare(accountLocaleMeta[right].englishLabel, "en", {
    sensitivity: "base"
  })
);

export const accountLocaleOptions = [...fixedFirstRowLocales, ...sortedRemainingLocales].map((locale) => ({
  value: locale,
  label: accountLocaleMeta[locale].label,
  englishLabel: accountLocaleMeta[locale].englishLabel
}));

const localLocaleLoaders: Record<AccountLocale, () => Promise<LocaleModule>> = Object.fromEntries(
  accountLocales.map((locale) => [
    locale,
    () => import(`./locales/${locale}.ts`) as Promise<LocaleModule>
  ])
) as Record<AccountLocale, () => Promise<LocaleModule>>;

const remoteLocaleEnabled = import.meta.env.VITE_REMOTE_LOCALE === "1";

const remoteLocaleLoaders: Record<AccountLocale, () => Promise<LocaleModule>> = Object.fromEntries(
  accountLocales.map((locale) => [
    locale,
    async () => {
      const remoteUrl = remoteLocaleMap[locale];
      if (!remoteUrl) {
        return localLocaleLoaders[locale]();
      }
      return import(/* @vite-ignore */ remoteUrl) as Promise<LocaleModule>;
    }
  ])
) as Record<AccountLocale, () => Promise<LocaleModule>>;

const localeLoaders = remoteLocaleEnabled ? remoteLocaleLoaders : localLocaleLoaders;

const exactLocaleMap: Record<string, AccountLocale> = Object.fromEntries(
  accountLocales.map((locale) => [locale.toLowerCase(), locale])
) as Record<string, AccountLocale>;

const baseLanguageFallbacks: Record<string, AccountLocale> = accountLocales.reduce(
  (result, locale) => {
    const baseLanguage = locale.split("-")[0];
    if (!result[baseLanguage]) {
      result[baseLanguage] = locale;
    }
    return result;
  },
  {
    zh: "zh-CN"
  } as Record<string, AccountLocale>
);

const loadedLocales = new Set<AccountLocale>();

function resolveAccountLocale(value?: string | null): AccountLocale | null {
  if (!value) {
    return null;
  }

  const normalized = value.trim().replace(/_/g, "-").toLowerCase();
  if (!normalized) {
    return null;
  }

  if (exactLocaleMap[normalized]) {
    return exactLocaleMap[normalized];
  }

  if (normalized === "es-419" || normalized.startsWith("es-mx")) {
    return "es-MX";
  }
  if (normalized.startsWith("zh-tw") || normalized.startsWith("zh-hk") || normalized.startsWith("zh-mo") || normalized.startsWith("zh-hant")) {
    return "zh-TW";
  }
  if (normalized.startsWith("zh-cn") || normalized.startsWith("zh-sg") || normalized.startsWith("zh-hans")) {
    return "zh-CN";
  }
  if (normalized.startsWith("pt-")) {
    return "pt-BR";
  }
  if (normalized.startsWith("ar-")) {
    return "ar-SA";
  }

  const baseLanguage = normalized.split("-")[0];
  return baseLanguageFallbacks[baseLanguage] ?? null;
}

export function normalizeAccountLocale(value?: string | null): AccountLocale {
  return resolveAccountLocale(value) ?? "en-US";
}

export function getStoredAccountLocale(): AccountLocale {
  if (typeof window === "undefined") {
    return "en-US";
  }
  return normalizeAccountLocale(window.localStorage.getItem(ACCOUNT_LOCALE_STORAGE_KEY));
}

function detectBrowserAccountLocale(): AccountLocale {
  if (typeof window === "undefined") {
    return "en-US";
  }

  const candidates = [window.navigator.language, ...(window.navigator.languages || [])]
    .map((item) => item?.trim())
    .filter(Boolean) as string[];

  for (const candidate of candidates) {
    const matchedLocale = resolveAccountLocale(candidate);
    if (matchedLocale) {
      return matchedLocale;
    }
  }

  return "en-US";
}

export function getBrowserAccountLocale(): AccountLocale {
  return detectBrowserAccountLocale();
}

function isAuthenticationRoute(pathname: string) {
  return [
    "/",
    "/login",
    "/register",
    "/forgot-password",
    "/authorize",
    "/login-mfa",
    "/phone-binding-required",
    "/login-deletion-confirm",
    "/logout-complete",
    "/account-session-conflict"
  ].includes(pathname);
}

function getRequestedInitialLocale(): AccountLocale {
  if (typeof window === "undefined") {
    return "en-US";
  }

  const search = new URLSearchParams(window.location.search);
  const localeFromQuery = search.get("locale");
  if (localeFromQuery) {
    return normalizeAccountLocale(localeFromQuery);
  }

  if (isAuthenticationRoute(window.location.pathname)) {
    return detectBrowserAccountLocale();
  }

  const storedLocale = window.localStorage.getItem(ACCOUNT_LOCALE_STORAGE_KEY);
  if (storedLocale) {
    return normalizeAccountLocale(storedLocale);
  }

  return detectBrowserAccountLocale();
}

export async function ensureAccountLocaleLoaded(locale: AccountLocale) {
  if (loadedLocales.has(locale)) {
    return;
  }
  const module = await localeLoaders[locale]();
  i18n.addResourceBundle(locale, "translation", module.default.translation, true, true);
  loadedLocales.add(locale);
}

const requestedInitialLocale = getRequestedInitialLocale();
const baseChangeLanguage = i18n.changeLanguage.bind(i18n);

let initializationPromise: Promise<void> | null = null;

async function initializeAccountLocale() {
  await i18n.use(initReactI18next).init({
    resources: {},
    lng: requestedInitialLocale,
    fallbackLng: "en-US",
    interpolation: {
      escapeValue: false
    },
    react: {
      useSuspense: false
    }
  });
  if (requestedInitialLocale !== "en-US") {
    await Promise.all([
      ensureAccountLocaleLoaded("en-US"),
      ensureAccountLocaleLoaded(requestedInitialLocale),
    ]);
  } else {
    await ensureAccountLocaleLoaded("en-US");
  }
  applyDocumentLocaleAttributes(requestedInitialLocale);
  await baseChangeLanguage(requestedInitialLocale);
}

if (!i18n.isInitialized) {
  initializationPromise = initializeAccountLocale();
}

export function waitForAccountLocaleReady() {
  return initializationPromise ?? Promise.resolve();
}

i18n.changeLanguage = ((language?: string, callback?: (error: unknown, t: unknown) => void) => {
  const nextLocale = normalizeAccountLocale(language);
  const run = async () => {
    if (initializationPromise) {
      await initializationPromise;
    }
    await ensureAccountLocaleLoaded(nextLocale);
    applyDocumentLocaleAttributes(nextLocale);
    return baseChangeLanguage(nextLocale, callback);
  };
  return run() as ReturnType<typeof i18n.changeLanguage>;
}) as typeof i18n.changeLanguage;

export default i18n;
