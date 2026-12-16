export type AuthChallengeKind =
  | "mfa"
  | "phone_binding"
  | "step_up"
  | "password_change"
  | "mfa_enrollment"
  | "deletion_confirm";

const STORAGE_PREFIX = "mysso_auth_challenge:";
const ALL_KINDS: AuthChallengeKind[] = [
  "mfa",
  "phone_binding",
  "step_up",
  "password_change",
  "mfa_enrollment",
  "deletion_confirm",
];

export function saveAuthChallenge(
  kind: AuthChallengeKind,
  payload: Record<string, string>,
) {
  try {
    sessionStorage.setItem(`${STORAGE_PREFIX}${kind}`, JSON.stringify(payload));
  } catch {
    // ignore storage quota errors
  }
}

export function clearAuthChallenge(kind?: AuthChallengeKind) {
  try {
    if (kind) {
      sessionStorage.removeItem(`${STORAGE_PREFIX}${kind}`);
      return;
    }
    for (const k of ALL_KINDS) {
      sessionStorage.removeItem(`${STORAGE_PREFIX}${k}`);
    }
  } catch {
    // ignore storage errors
  }
}

export function readAndStripAuthChallenge<
  T extends Record<string, string>,
>(
  kind: AuthChallengeKind,
  pathname: string,
  search: string,
  queryKeys: Record<keyof T, string>,
): T {
  let stored: Record<string, string> = {};
  try {
    const raw = sessionStorage.getItem(`${STORAGE_PREFIX}${kind}`);
    if (raw) {
      stored = JSON.parse(raw) as Record<string, string>;
    }
  } catch {
    stored = {};
  }

  const params = new URLSearchParams(search);
  let foundInQuery = false;
  const merged: Record<string, string> = { ...stored };

  for (const [field, queryKey] of Object.entries(queryKeys)) {
    const val = params.get(queryKey);
    if (val !== null && val !== "") {
      merged[field] = val;
      params.delete(queryKey);
      foundInQuery = true;
    } else if (!(field in merged)) {
      merged[field] = "";
    }
  }

  if (foundInQuery) {
    saveAuthChallenge(kind, merged);
    if (typeof window !== "undefined") {
      const nextQuery = params.toString();
      window.history.replaceState(
        null,
        "",
        `${pathname}${nextQuery ? `?${nextQuery}` : ""}`,
      );
    }
  }

  return merged as T;
}
