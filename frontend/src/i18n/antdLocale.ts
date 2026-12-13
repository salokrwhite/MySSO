import type { Locale } from "antd/es/locale";
import enUS from "antd/locale/en_US";
import dayjs from "dayjs";
import { normalizeAccountLocale, type AccountLocale } from "./accountLocale";

const antdLocaleLoaders: Record<AccountLocale, () => Promise<{ default: Locale }>> = {
  "zh-CN": () => import("antd/locale/zh_CN"),
  "zh-TW": () => import("antd/locale/zh_TW"),
  "ja-JP": () => import("antd/locale/ja_JP"),
  "en-US": () => Promise.resolve({ default: enUS }),
  "ko-KR": () => import("antd/locale/ko_KR"),
  "de-DE": () => import("antd/locale/de_DE"),
  "fr-FR": () => import("antd/locale/fr_FR"),
  "id-ID": () => import("antd/locale/id_ID"),
  "th-TH": () => import("antd/locale/th_TH"),
  "es-MX": () => import("antd/locale/es_ES"),
  "vi-VN": () => import("antd/locale/vi_VN"),
  "tr-TR": () => import("antd/locale/tr_TR"),
  "pt-BR": () => import("antd/locale/pt_BR"),
  "ar-SA": () => import("antd/locale/ar_EG"),
  "ru-RU": () => import("antd/locale/ru_RU"),
};

const dayjsLocaleLoaders: Record<AccountLocale, { code: string; load?: () => Promise<unknown> }> = {
  "zh-CN": { code: "zh-cn", load: () => import("dayjs/locale/zh-cn") },
  "zh-TW": { code: "zh-tw", load: () => import("dayjs/locale/zh-tw") },
  "ja-JP": { code: "ja", load: () => import("dayjs/locale/ja") },
  "en-US": { code: "en" },
  "ko-KR": { code: "ko", load: () => import("dayjs/locale/ko") },
  "de-DE": { code: "de", load: () => import("dayjs/locale/de") },
  "fr-FR": { code: "fr", load: () => import("dayjs/locale/fr") },
  "id-ID": { code: "id", load: () => import("dayjs/locale/id") },
  "th-TH": { code: "th", load: () => import("dayjs/locale/th") },
  "es-MX": { code: "es-mx", load: () => import("dayjs/locale/es-mx") },
  "vi-VN": { code: "vi", load: () => import("dayjs/locale/vi") },
  "tr-TR": { code: "tr", load: () => import("dayjs/locale/tr") },
  "pt-BR": { code: "pt-br", load: () => import("dayjs/locale/pt-br") },
  "ar-SA": { code: "ar-sa", load: () => import("dayjs/locale/ar-sa") },
  "ru-RU": { code: "ru", load: () => import("dayjs/locale/ru") },
};

const antdLocaleCache = new Map<AccountLocale, Locale>([["en-US", enUS]]);

export function getInitialAntdLocale(): Locale {
  return enUS;
}

export async function loadAntdAndDayjsLocale(language?: string | null): Promise<Locale> {
  const normalized = normalizeAccountLocale(language);
  const dayjsEntry = dayjsLocaleLoaders[normalized] || dayjsLocaleLoaders["en-US"];
  if (dayjsEntry.load) {
    try {
      await dayjsEntry.load();
    } catch {
      // Fallback to default dayjs locale
    }
  }
  dayjs.locale(dayjsEntry.code);

  const cached = antdLocaleCache.get(normalized);
  if (cached) {
    return cached;
  }
  const loader = antdLocaleLoaders[normalized];
  if (!loader) {
    return enUS;
  }
  try {
    const mod = await loader();
    const resolved = mod.default || enUS;
    antdLocaleCache.set(normalized, resolved);
    return resolved;
  } catch {
    return enUS;
  }
}
