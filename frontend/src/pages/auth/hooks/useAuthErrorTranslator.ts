import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import { translateAuthError } from "../../../utils/authErrors";

export function useAuthErrorTranslator() {
  const { t } = useTranslation();
  return useCallback(
    (rawMessage: string, fallback?: string) =>
      translateAuthError(rawMessage, t, fallback ?? rawMessage),
    [t],
  );
}
