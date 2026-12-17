export function parseFilenameFromContentDisposition(
  contentDisposition: string | null | undefined,
  fallbackFilename: string,
): string {
  const header = (contentDisposition || "").trim();
  if (!header) {
    return fallbackFilename;
  }

  const utf8Match = header.match(/filename\*\s*=\s*UTF-8''([^;\r\n]+)/i);
  if (utf8Match?.[1]) {
    try {
      const decoded = decodeURIComponent(utf8Match[1].trim().replace(/^["']|["']$/g, ""));
      if (decoded) {
        return decoded;
      }
    } catch {
      // fall through to basic filename=
    }
  }

  const basicMatch = header.match(/filename\s*=\s*"?([^";\r\n]+)"?/i);
  if (basicMatch?.[1]?.trim()) {
    return basicMatch[1].trim();
  }

  return fallbackFilename;
}

export function triggerBlobDownload(blob: Blob, filename: string) {
  if (typeof window === "undefined" || typeof document === "undefined") {
    return;
  }
  const objectUrl = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = objectUrl;
  link.download = filename;
  link.style.display = "none";
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => {
    window.URL.revokeObjectURL(objectUrl);
  }, 1000);
}

export function downloadTextFile(
  content: string,
  filename: string,
  mimeType = "text/plain;charset=utf-8",
) {
  const blob = new Blob([content], { type: mimeType });
  triggerBlobDownload(blob, filename);
}
