import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { normalizeAccountLocale } from "../../i18n/accountLocale";
import type { AdminTranslationKey } from "./locales/en-US";

export type { AdminTranslationKey };

type Vars = Record<string, string | number>;
type AdminLocale = "zh-CN" | "en-US";

const adminDictCache: Partial<Record<AdminLocale, Record<string, string>>> = {};
const adminDictPromises: Partial<Record<AdminLocale, Promise<Record<string, string>>>> = {};

function resolveAdminLocale(language?: string | null): AdminLocale {
  const normalized = normalizeAccountLocale(language);
  if (normalized === "zh-CN" || normalized === "zh-TW") {
    return "zh-CN";
  }
  return "en-US";
}

function loadAdminLocaleDict(locale: AdminLocale): Promise<Record<string, string>> {
  const cached = adminDictCache[locale];
  if (cached) {
    return Promise.resolve(cached);
  }
  const pending = adminDictPromises[locale];
  if (pending) {
    return pending;
  }
  const loader =
    locale === "zh-CN"
      ? import("./locales/zh-CN").then((m) => m.default as Record<string, string>)
      : import("./locales/en-US").then((m) => m.default as Record<string, string>);
  const wrapped = loader.then((dict) => {
    adminDictCache[locale] = dict;
    delete adminDictPromises[locale];
    return dict;
  });
  adminDictPromises[locale] = wrapped;
  return wrapped;
}

function applyVars(template: string, vars?: Vars) {
  if (!vars) {
    return template;
  }
  return template.replace(/\{\{(\w+)\}\}/g, (_, key) => String(vars[key] ?? ""));
}

export function useAdminI18n(enabled = true) {
  const { i18n } = useTranslation();
  const locale = resolveAdminLocale(i18n.language);
  const [dict, setDict] = useState<Record<string, string>>(
    () => adminDictCache[locale] ?? {},
  );

  useEffect(() => {
    if (!enabled) {
      return;
    }
    const cached = adminDictCache[locale];
    if (cached) {
      setDict(cached);
      return;
    }
    let active = true;
    void loadAdminLocaleDict(locale).then((loaded) => {
      if (active) {
        setDict(loaded);
      }
    });
    return () => {
      active = false;
    };
  }, [enabled, locale]);

  const t = useCallback(
    (key: AdminTranslationKey, vars?: Vars) => applyVars(dict[key] ?? key, vars),
    [dict],
  );

  const tDynamic = useCallback(
    (key: string, vars?: Vars) => applyVars(dict[key] ?? key, vars),
    [dict],
  );

  return { t, tDynamic, locale };
}
