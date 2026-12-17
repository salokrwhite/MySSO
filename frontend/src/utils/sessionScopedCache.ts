export type SessionScopedCache<T> = {
  value: T | null;
  inflight: Promise<T> | null;
  sessionToken?: string;
  epoch: number;
};

export function createSessionScopedCache<T>(): SessionScopedCache<T> {
  return {
    value: null,
    inflight: null,
    epoch: 0,
  };
}

function normalizeToken(sessionToken?: string): string {
  return (sessionToken || "").trim();
}

function sameSessionToken(cacheSessionToken?: string, sessionToken?: string) {
  const left = normalizeToken(cacheSessionToken);
  const right = normalizeToken(sessionToken);
  return left.length > 0 && left === right;
}

export function resetSessionScopedCache<T>(cache: SessionScopedCache<T>) {
  cache.value = null;
  cache.inflight = null;
  cache.sessionToken = undefined;
  cache.epoch += 1;
}

export function readSessionScopedCache<T>(
  cache: SessionScopedCache<T>,
  sessionToken?: string,
) {
  const normalized = normalizeToken(sessionToken);
  if (!normalized) {
    if (cache.value !== null || cache.inflight !== null || cache.sessionToken) {
      resetSessionScopedCache(cache);
    }
    return cache;
  }
  if (!sameSessionToken(cache.sessionToken, normalized)) {
    resetSessionScopedCache(cache);
    cache.sessionToken = normalized;
  }
  return cache;
}

export async function loadCachedResource<T>(
  cache: SessionScopedCache<T>,
  sessionToken: string,
  loader: () => Promise<T>,
  options?: { force?: boolean },
): Promise<T> {
  const normalized = normalizeToken(sessionToken);
  if (!normalized) {
    return loader();
  }

  const currentCache = readSessionScopedCache(cache, normalized);
  if (options?.force) {
    currentCache.value = null;
    currentCache.inflight = null;
    currentCache.epoch += 1;
  } else {
    if (currentCache.value !== null) {
      return currentCache.value;
    }
    if (currentCache.inflight) {
      return currentCache.inflight;
    }
  }

  const requestEpoch = currentCache.epoch;
  const request = loader()
    .then((result) => {
      if (
        currentCache.epoch === requestEpoch &&
        currentCache.inflight === request &&
        sameSessionToken(currentCache.sessionToken, normalized)
      ) {
        currentCache.value = result;
      }
      return result;
    })
    .finally(() => {
      if (currentCache.inflight === request) {
        currentCache.inflight = null;
      }
    });

  currentCache.inflight = request;
  return request;
}
