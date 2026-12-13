import { useCallback, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { normalizeAccountLocale } from "../../i18n/accountLocale";
import zhCN from "./locales/zh-CN";
import enUS, { type AdminTranslationKey } from "./locales/en-US";

export type { AdminTranslationKey };

type Vars = Record<string, string | number>;

function resolveAdminLocale(language?: string | null) {
  const normalized = normalizeAccountLocale(language);
  if (normalized === "zh-CN" || normalized === "zh-TW") {
    return "zh-CN" as const;
  }
  return "en-US" as const;
}

function applyVars(template: string, vars?: Vars) {
  if (!vars) {
    return template;
  }
  return template.replace(/\{\{(\w+)\}\}/g, (_, key) => String(vars[key] ?? ""));
}

export function useAdminI18n() {
  const { i18n } = useTranslation();
  const locale = resolveAdminLocale(i18n.language);
  const dict = useMemo<Record<string, string>>(
    () => (locale === "zh-CN" ? zhCN : enUS),
    [locale],
  );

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
