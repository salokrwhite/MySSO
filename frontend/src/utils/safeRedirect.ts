const CONTROL_CHAR_RE = /[\u0000-\u001F\u007F]/;
const SAFE_RASTER_DATA_IMAGE_RE =
  /^data:image\/(png|jpeg|jpg|webp|gif);base64,[A-Za-z0-9+/=]+$/i;

export function sanitizeInternalPath(
  raw: string | null | undefined,
  fallback = "/me",
): string {
  const trimmed = (raw || "").trim();
  if (
    !trimmed ||
    !trimmed.startsWith("/") ||
    trimmed.startsWith("//") ||
    trimmed.includes("\\") ||
    CONTROL_CHAR_RE.test(trimmed)
  ) {
    return fallback;
  }
  try {
    const parsed = new URL(trimmed, "http://localhost");
    if (
      parsed.origin !== "http://localhost" ||
      !parsed.pathname.startsWith("/") ||
      parsed.pathname.startsWith("//")
    ) {
      return fallback;
    }
    return `${parsed.pathname}${parsed.search}${parsed.hash}`;
  } catch {
    return fallback;
  }
}

export function resolveSafeImageURL(
  raw: string | null | undefined,
  backendOrigin: string,
): string {
  const value = (raw || "").trim();
  if (!value || CONTROL_CHAR_RE.test(value)) {
    return "";
  }
  if (SAFE_RASTER_DATA_IMAGE_RE.test(value)) {
    return value;
  }
  if (
    value.startsWith("/uploads/") &&
    !value.startsWith("//") &&
    !value.includes("\\")
  ) {
    return `${backendOrigin.replace(/\/+$/, "")}${value}`;
  }
  try {
    const parsed = new URL(value);
    if (
      (parsed.protocol !== "https:" && parsed.protocol !== "http:") ||
      Boolean(parsed.username) ||
      Boolean(parsed.password)
    ) {
      return "";
    }
    return parsed.toString();
  } catch {
    return "";
  }
}

export function resolveSafeExternalRedirectURL(
  raw: string | null | undefined,
): string {
  const value = (raw || "").trim();
  if (!value || CONTROL_CHAR_RE.test(value)) {
    return "";
  }
  try {
    const parsed = new URL(value);
    if (
      (parsed.protocol !== "https:" && parsed.protocol !== "http:") ||
      Boolean(parsed.username) ||
      Boolean(parsed.password)
    ) {
      return "";
    }
    return parsed.toString();
  } catch {
    return "";
  }
}
