import { useEffect, useMemo, useState, type ReactNode } from "react";
import { I18nextProvider, useTranslation } from "react-i18next";
import rootI18n, {
  ensureAccountLocaleLoaded,
  normalizeAccountLocale,
  type AccountLocale,
} from "./accountLocale";

export type TwoLocaleWorkspaceLanguage = "zh-CN" | "en-US";

export function isTwoLocaleWorkspacePath(pathname: string): boolean {
  return (
    pathname === "/admin" ||
    pathname.startsWith("/admin/") ||
    pathname === "/developer" ||
    pathname.startsWith("/developer/")
  );
}

export function resolveTwoLocaleWorkspaceLanguage(
  language?: string | null,
): TwoLocaleWorkspaceLanguage {
  const normalized = normalizeAccountLocale(language);
  if (normalized === "zh-CN" || normalized === "zh-TW") {
    return "zh-CN";
  }
  return "en-US";
}

export function WorkspaceLocaleBoundary({
  enabled,
  children,
}: {
  enabled: boolean;
  children: ReactNode;
}) {
  // Always subscribe directly to rootI18n so root language switches trigger re-evaluation cleanly.
  useTranslation(undefined, { i18n: rootI18n });
  const normalizedAccountLocale: AccountLocale = normalizeAccountLocale(
    rootI18n.language,
  );
  const workspaceLocale = resolveTwoLocaleWorkspaceLanguage(
    normalizedAccountLocale,
  );
  const needsIsolatedClone =
    enabled && normalizedAccountLocale !== workspaceLocale;
  const [loadTick, setLoadTick] = useState(0);
  const hasBundle =
    !needsIsolatedClone ||
    rootI18n.hasResourceBundle(workspaceLocale, "translation");

  useEffect(() => {
    if (!needsIsolatedClone || hasBundle) {
      return;
    }
    let active = true;
    void ensureAccountLocaleLoaded(workspaceLocale).then(() => {
      if (active) {
        setLoadTick((prev) => prev + 1);
      }
    });
    return () => {
      active = false;
    };
  }, [hasBundle, needsIsolatedClone, workspaceLocale]);

  const scopedI18n = useMemo(() => {
    void loadTick;
    if (!needsIsolatedClone || !hasBundle) {
      return null;
    }
    const cloned = rootI18n.cloneInstance({
      lng: workspaceLocale,
      react: {
        ...(rootI18n.options.react || {}),
        bindI18nStore: "added",
      },
    });
    cloned.changeLanguage = rootI18n.changeLanguage.bind(rootI18n);
    return cloned;
  }, [hasBundle, loadTick, needsIsolatedClone, workspaceLocale]);

  return (
    <I18nextProvider i18n={scopedI18n ?? rootI18n}>{children}</I18nextProvider>
  );
}
