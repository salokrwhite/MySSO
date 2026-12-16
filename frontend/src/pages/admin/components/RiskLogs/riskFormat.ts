import type { RiskAccountSummary, RiskEvent } from "../../types";

export const levelColors: Record<string, string> = {
  critical: "red",
  high: "volcano",
  medium: "gold",
  low: "green",
  none: "default",
};

export const actionColors: Record<string, string> = {
  block: "red",
  step_up: "orange",
  captcha: "gold",
  allow: "green",
  logged: "blue",
};

export const eventColors: Record<string, string> = {
  login: "green",
  login_success: "green",
  login_allowed: "green",
  login_failed: "orange",
  login_blocked: "red",
  security_operation: "purple",
  refresh_token_reuse: "magenta",
};

export function locationText(record: Partial<RiskAccountSummary & RiskEvent>) {
  const country = record.last_ip_country || record.ip_country;
  const region = record.last_ip_region || record.ip_region;
  const city = record.last_ip_city || record.ip_city;
  return [country, region, city].filter(Boolean).join(" / ") || "-";
}

export function scoreStatus(score: number) {
  if (score >= 80) {
    return "exception" as const;
  }
  if (score >= 60) {
    return "active" as const;
  }
  return "normal" as const;
}

function lookupDynamic(tDynamic: (key: string) => string, prefix: string, value?: string) {
  const trimmed = (value || "").trim();
  if (!trimmed) {
    return "-";
  }
  const key = `${prefix}.${trimmed}`;
  const translated = tDynamic(key);
  return translated === key ? trimmed : translated;
}

export function eventText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "risk.event", value);
}

export function actionText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "risk.action", value);
}

export function signalText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "risk.signal", value);
}

export function failureReasonText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "risk.failure", value);
}

export function clientTypeText(tDynamic: (key: string) => string, value?: string) {
  const normalized = (value || "").trim().toLowerCase();
  if (!normalized) {
    return "-";
  }
  return lookupDynamic(tDynamic, "risk.client", normalized);
}

export function statusText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "account.status", value);
}

export function roleText(tDynamic: (key: string) => string, value?: string) {
  return lookupDynamic(tDynamic, "account.role", value);
}

export function formatSignalLabel(tDynamic: (key: string) => string, name: string, weight: number) {
  const label = signalText(tDynamic, name);
  if (weight > 0) {
    return `${label} +${weight}`;
  }
  if (weight < 0) {
    return `${label} ${weight}`;
  }
  return label;
}

export function signalTagColor(weight: number) {
  if (weight >= 20) {
    return "volcano";
  }
  if (weight > 0) {
    return "gold";
  }
  if (weight < 0) {
    return "green";
  }
  return "default";
}
