import i18n from "i18next";
import { normalizeAccountLocale } from "../i18n/accountLocale";

export function formatDateTime(
  value?: string | number | Date | null,
  explicitLocale?: string,
  emptyFallback = "-",
): string {
  if (value === null || value === undefined || value === "") {
    return emptyFallback;
  }
  const date = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(date.getTime())) {
    return typeof value === "string" ? value : emptyFallback;
  }
  const locale = normalizeAccountLocale(explicitLocale || i18n.language);
  try {
    return new Intl.DateTimeFormat(locale, {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hour12: false,
    }).format(date);
  } catch {
    return date.toLocaleString();
  }
}
