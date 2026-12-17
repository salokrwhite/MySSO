import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useLocation, useNavigate } from "react-router";
import rootI18n, {
  ACCOUNT_LOCALE_STORAGE_KEY,
  normalizeAccountLocale,
  type AccountLocale,
} from "../../../i18n/accountLocale";
import { isTwoLocaleWorkspacePath } from "../../../i18n/workspaceLocale";
import { withUpdatedSearch } from "../../../utils/urlState";

export type UseAccountLocaleControlOptions = {
  buildNextSearch?: (nextLocale: AccountLocale, routerSearch: string) => string;
  persistLocale?: (nextLocale: AccountLocale) => Promise<AccountLocale | void>;
};

export function useAccountLocaleControl(
  options?: UseAccountLocaleControlOptions,
) {
  // Always read and mutate rootI18n so rendering inside WorkspaceLocaleBoundary never shadows the real account locale.
  useTranslation(undefined, { i18n: rootI18n });
  const location = useLocation();
  const navigate = useNavigate();
  const [languageModalOpen, setLanguageModalOpen] = useState(false);
  const accountLocale = normalizeAccountLocale(rootI18n.language);
  const optionsRef = useRef(options);
  optionsRef.current = options;

  useEffect(() => {
    const rawLocale = new URLSearchParams(location.search).get("locale");
    if (!rawLocale) {
      return;
    }
    const normalizedLocale = normalizeAccountLocale(rawLocale);
    if (
      isTwoLocaleWorkspacePath(location.pathname) &&
      normalizedLocale !== "zh-CN" &&
      normalizedLocale !== "en-US"
    ) {
      return;
    }
    localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, normalizedLocale);
    if (normalizedLocale !== accountLocale) {
      void rootI18n.changeLanguage(normalizedLocale);
    }
  }, [accountLocale, location.pathname, location.search]);

  const applyLocale = useCallback(
    async (locale: AccountLocale) => {
      localStorage.setItem(ACCOUNT_LOCALE_STORAGE_KEY, locale);
      if (locale !== normalizeAccountLocale(rootI18n.language)) {
        await rootI18n.changeLanguage(locale);
      }
      const buildNextSearch = optionsRef.current?.buildNextSearch;
      const nextSearch = buildNextSearch
        ? buildNextSearch(locale, location.search)
        : withUpdatedSearch(location.search, { locale });
      navigate(
        {
          pathname: location.pathname,
          search: nextSearch,
        },
        { replace: true },
      );
    },
    [location.pathname, location.search, navigate],
  );

  const updateAccountLocale = useCallback(
    async (nextLocale: AccountLocale) => {
      const previousLocale = accountLocale;
      const persistLocale = optionsRef.current?.persistLocale;
      if (!persistLocale) {
        await applyLocale(nextLocale);
        return;
      }
      try {
        const persisted = await persistLocale(nextLocale);
        await applyLocale(persisted || nextLocale);
      } catch {
        await applyLocale(previousLocale);
      }
    },
    [accountLocale, applyLocale],
  );

  return {
    accountLocale,
    languageModalOpen,
    setLanguageModalOpen,
    updateAccountLocale,
  };
}
