const countryCodes = [
  "AE",
  "AF",
  "AL",
  "DZ",
  "AW",
  "AZ",
  "AR",
  "AM",
  "AS",
  "AD",
  "AO",
  "AI",
  "AG",
  "AU",
  "AT",
  "AQ",
  "BS",
  "BH",
  "BD",
  "BB",
  "BY",
  "BE",
  "BZ",
  "BJ",
  "BM",
  "BT",
  "BO",
  "BA",
  "BW",
  "BV",
  "BR",
  "IO",
  "BN",
  "BG",
  "BF",
  "BI",
  "KH",
  "CM",
  "CA",
  "CV",
  "KY",
  "CF",
  "TD",
  "CL",
  "CX",
  "CC",
  "CO",
  "KM",
  "CG",
  "CD",
  "CK",
  "CR",
  "HR",
  "CU",
  "CY",
  "CZ",
  "DK",
  "DJ",
  "DM",
  "DO",
  "EC",
  "EG",
  "SV",
  "GQ",
  "ER",
  "EE",
  "ET",
  "FO",
  "FJ",
  "FI",
  "FR",
  "GF",
  "PF",
  "TF",
  "GA",
  "GM",
  "GE",
  "DE",
  "GH",
  "GI",
  "GR",
  "GL",
  "GD",
  "GP",
  "GU",
  "GT",
  "GG",
  "GN",
  "GW",
  "GY",
  "HT",
  "HM",
  "VA",
  "HN",
  "HU",
  "IS",
  "IN",
  "ID",
  "IR",
  "IQ",
  "IE",
  "IM",
  "IL",
  "IT",
  "JM",
  "JP",
  "JE",
  "JO",
  "KZ",
  "KE",
  "KI",
  "KP",
  "KR",
  "KW",
  "KG",
  "LA",
  "LV",
  "LB",
  "LS",
  "LR",
  "LY",
  "LI",
  "LT",
  "LU",
  "MK",
  "MG",
  "MW",
  "MY",
  "MV",
  "ML",
  "MT",
  "MH",
  "MQ",
  "MR",
  "MU",
  "YT",
  "MX",
  "FM",
  "MD",
  "MC",
  "MN",
  "ME",
  "MS",
  "MA",
  "MZ",
  "MM",
  "NA",
  "NR",
  "NP",
  "NL",
  "AN",
  "NC",
  "NZ",
  "NI",
  "NE",
  "NG",
  "NU",
  "NF",
  "MP",
  "NO",
  "OM",
  "PK",
  "PW",
  "PS",
  "PA",
  "PG",
  "PY",
  "PE",
  "PH",
  "PN",
  "PL",
  "PT",
  "PR",
  "QA",
  "RE",
  "RO",
  "RU",
  "RW",
  "SH",
  "KN",
  "LC",
  "PM",
  "VC",
  "WS",
  "SM",
  "ST",
  "SA",
  "SN",
  "RS",
  "SC",
  "SL",
  "SG",
  "SK",
  "SI",
  "SB",
  "SO",
  "ZA",
  "GS",
  "SS",
  "ES",
  "LK",
  "SD",
  "SR",
  "SJ",
  "SZ",
  "SE",
  "CH",
  "SY",
  "TJ",
  "TZ",
  "TH",
  "TL",
  "TG",
  "TK",
  "TO",
  "TT",
  "TN",
  "TR",
  "TM",
  "TC",
  "TV",
  "US",
  "UM",
  "VI",
  "UG",
  "UA",
  "UY",
  "UZ",
  "GB",
  "VU",
  "VE",
  "VN",
  "VG",
  "WF",
  "EH",
  "YE",
  "ZM",
  "ZW",
  "CN",
  "MO",
  "TW",
  "HK",
] as const;

export const ALL_COUNTRY_CODES: readonly string[] = countryCodes;

const validCountryCodeSet = new Set<string>(countryCodes);

type CountryOption = {
  label: string;
  value: string;
};

const zhHansCountryLabelOverrides: Record<string, string> = {
  AN: "荷属安的列斯",
  EH: "西撒哈拉",
  UM: "美国本土外小岛屿",
};

const displayNamesCache = new Map<string, Intl.DisplayNames | null>();

function resolveCountryLocale(locale?: string) {
  const raw = String(locale || "").trim().replace(/_/g, "-");
  if (!raw) {
    return "en-US";
  }
  const lower = raw.toLowerCase();
  if (lower === "zh" || lower === "zh-cn" || lower === "zh-sg" || lower === "zh-hans") {
    return "zh-Hans";
  }
  if (lower === "zh-tw" || lower === "zh-hk" || lower === "zh-mo" || lower === "zh-hant") {
    return "zh-Hant";
  }
  return raw;
}

function getRegionDisplayNames(locale: string): Intl.DisplayNames | null {
  if (displayNamesCache.has(locale)) {
    return displayNamesCache.get(locale) ?? null;
  }
  try {
    const instance = new Intl.DisplayNames([locale], { type: "region" });
    displayNamesCache.set(locale, instance);
    return instance;
  } catch {
    displayNamesCache.set(locale, null);
    return null;
  }
}

function buildCountryLabel(locale: string, code: string) {
  const displayNames = getRegionDisplayNames(locale);
  if (displayNames) {
    try {
      const label = displayNames.of(code) || code;
      if (label !== code) {
        return label;
      }
    } catch {
      // Fall back to explicit overrides below.
    }
  }

  if (locale === "zh-Hans") {
    return zhHansCountryLabelOverrides[code] || code;
  }

  return code;
}

export function normalizeAllowedCountryCodes(codes?: readonly string[] | null): string[] {
  if (!codes || codes.length === 0) {
    return [...ALL_COUNTRY_CODES];
  }
  const seen = new Set<string>();
  const result: string[] = [];
  for (const item of codes) {
    const code = String(item || "").trim().toUpperCase();
    if (!code || !validCountryCodeSet.has(code) || seen.has(code)) {
      continue;
    }
    seen.add(code);
    result.push(code);
  }
  return result.length > 0 ? result : [...ALL_COUNTRY_CODES];
}

export function getCountries(locale?: string, allowedCodes?: readonly string[] | null): CountryOption[] {
  const countryLocale = resolveCountryLocale(locale);
  const targetCodes =
    allowedCodes && allowedCodes.length > 0
      ? normalizeAllowedCountryCodes(allowedCodes)
      : countryCodes;
  return targetCodes.map((code) => ({
    label: buildCountryLabel(countryLocale, code),
    value: code,
  }));
}

export function getAllowedCountries(
  locale?: string,
  allowedCodes?: readonly string[] | null,
  ensureCodes?: readonly string[] | null,
): CountryOption[] {
  const baseCodes = normalizeAllowedCountryCodes(allowedCodes);
  if (ensureCodes && ensureCodes.length > 0) {
    const seen = new Set(baseCodes);
    for (const item of ensureCodes) {
      const code = String(item || "").trim().toUpperCase();
      if (code && !seen.has(code)) {
        seen.add(code);
        baseCodes.push(code);
      }
    }
  }
  const countryLocale = resolveCountryLocale(locale);
  return baseCodes.map((code) => ({
    label: buildCountryLabel(countryLocale, code),
    value: code,
  }));
}

export function getCountryLabel(code?: string | null, locale?: string): string {
  const normalizedCode = String(code || "").trim().toUpperCase();
  if (!normalizedCode) {
    return "";
  }
  return buildCountryLabel(resolveCountryLocale(locale), normalizedCode);
}

export const countries = getCountries("zh-CN");
