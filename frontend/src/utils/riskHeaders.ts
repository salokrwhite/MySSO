const WEB_FINGERPRINT_KEY = "mysso_web_fingerprint";

let cachedBrowserSeed: string | null = null;
let cachedTimeZone: string | null = null;

function stableBrowserSeed() {
  if (typeof window === "undefined") {
    return "server";
  }
  if (cachedBrowserSeed) {
    return cachedBrowserSeed;
  }
  try {
    const stored = window.localStorage.getItem(WEB_FINGERPRINT_KEY);
    if (stored) {
      cachedBrowserSeed = stored;
      return stored;
    }
  } catch {
    // Ignore storage access errors in strict privacy modes or restricted WebViews.
  }
  const seed =
    typeof crypto !== "undefined" && "randomUUID" in crypto
      ? crypto.randomUUID()
      : `${Date.now()}-${Math.random().toString(16).slice(2)}`;
  cachedBrowserSeed = seed;
  try {
    window.localStorage.setItem(WEB_FINGERPRINT_KEY, seed);
  } catch {
    // Fall back to in-memory seed for the current page lifecycle.
  }
  return seed;
}

function getResolvedTimeZone() {
  if (cachedTimeZone !== null) {
    return cachedTimeZone;
  }
  try {
    cachedTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || "";
  } catch {
    cachedTimeZone = "";
  }
  return cachedTimeZone;
}

function hashString(value: string) {
  let hash = 2166136261;
  for (let index = 0; index < value.length; index += 1) {
    hash ^= value.charCodeAt(index);
    hash += (hash << 1) + (hash << 4) + (hash << 7) + (hash << 8) + (hash << 24);
  }
  return (hash >>> 0).toString(16).padStart(8, "0");
}

export function buildRiskHeaders() {
  if (typeof window === "undefined") {
    return {};
  }
  const timeZone = getResolvedTimeZone();
  const signals: string[] = [];
  if (navigator.webdriver) {
    signals.push("debugger_attached");
  }
  if (timeZone === "UTC") {
    signals.push("custom_rom");
  }
  const fingerprintSource = [
    stableBrowserSeed(),
    navigator.userAgent,
    navigator.language,
    screen.width,
    screen.height,
    screen.colorDepth,
    timeZone
  ].join("|");
  return {
    "X-Client-Type": "web",
    "X-Device-Fingerprint": hashString(fingerprintSource),
    "X-Device-Risk-Signals": signals.join(",")
  };
}
