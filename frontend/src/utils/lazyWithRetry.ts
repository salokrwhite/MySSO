import { lazy, type ComponentType } from "react";

const CHUNK_RELOAD_STORAGE_KEY = "mysso:chunk-reload-ts";
const CHUNK_RELOAD_COOLDOWN_MS = 15_000;

export function isChunkLoadError(err: unknown): boolean {
  const msg =
    err instanceof Error
      ? err.message
      : typeof err === "string"
        ? err
        : "";
  const lower = msg.toLowerCase();
  return (
    lower.includes("failed to fetch dynamically imported module") ||
    lower.includes("importing a module script failed") ||
    lower.includes("error loading dynamically imported module") ||
    lower.includes("loading chunk") ||
    lower.includes("chunkloaderror")
  );
}

export function triggerChunkReloadOnce(): boolean {
  if (typeof window === "undefined") {
    return false;
  }
  try {
    const raw = window.sessionStorage.getItem(CHUNK_RELOAD_STORAGE_KEY);
    const lastTs = raw ? Number(raw) : 0;
    const now = Date.now();
    if (Number.isFinite(lastTs) && now - lastTs < CHUNK_RELOAD_COOLDOWN_MS) {
      return false;
    }
    window.sessionStorage.setItem(CHUNK_RELOAD_STORAGE_KEY, String(now));
  } catch {
    // ignore storage access errors
  }
  window.location.reload();
  return true;
}

export function installVitePreloadErrorHandler() {
  if (typeof window === "undefined") {
    return;
  }
  window.addEventListener("vite:preloadError", (event) => {
    event.preventDefault();
    triggerChunkReloadOnce();
  });
}

export function lazyWithRetry<T extends ComponentType<any>>(
  importer: () => Promise<{ default: T }>,
) {
  return lazy(async () => {
    try {
      return await importer();
    } catch (err) {
      if (isChunkLoadError(err) && triggerChunkReloadOnce()) {
        return new Promise<{ default: T }>(() => {
          // Keep Suspense fallback visible while page reloads into the fresh bundle.
        });
      }
      throw err;
    }
  });
}
