import { useEffect, useState } from "react";
import {
  IDENTITY_CONTEXT_UPDATED_EVENT,
  fetchAndSyncIdentityContext,
  readIdentityContext,
  type StoredIdentityContext,
} from "../identitySession";

export function useIdentityContextState(options?: {
  autoFetch?: boolean;
  refreshKey?: string;
}) {
  const autoFetch = options?.autoFetch !== false;
  const refreshKey = options?.refreshKey ?? "";
  const [identityCtx, setIdentityCtx] = useState<StoredIdentityContext | null>(
    () => readIdentityContext(),
  );

  useEffect(() => {
    let active = true;
    setIdentityCtx(readIdentityContext());

    if (autoFetch) {
      void fetchAndSyncIdentityContext()
        .then((next) => {
          if (active) {
            setIdentityCtx(next);
          }
        })
        .catch(() => undefined);
    }

    const handleUpdated = () => {
      if (active) {
        setIdentityCtx(readIdentityContext());
      }
    };

    window.addEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, handleUpdated);
    return () => {
      active = false;
      window.removeEventListener(IDENTITY_CONTEXT_UPDATED_EVENT, handleUpdated);
    };
  }, [autoFetch, refreshKey]);

  return [identityCtx, setIdentityCtx] as const;
}
