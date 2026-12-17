const PUBLIC_OR_CHALLENGE_EXACT_ROUTES = new Set<string>([
  "/",
  "/install",
  "/login",
  "/login/magic",
  "/login/change-password",
  "/login-mfa",
  "/login-step-up",
  "/login-deletion-confirm",
  "/forced-mfa-enrollment",
  "/phone-binding-required",
  "/register",
  "/forgot-password",
  "/authorize",
  "/callback",
  "/logout-complete",
  "/logout/confirm",
  "/logout/complete",
  "/account-session-conflict",
]);

const PUBLIC_OR_CHALLENGE_ROUTE_PREFIXES = [
  "/install/",
  "/legal/",
  "/login/",
  "/logout/",
];

const BROWSER_INITIAL_LOCALE_AUTH_ROUTES = new Set<string>([
  "/",
  "/login",
  "/login/magic",
  "/login/change-password",
  "/login-mfa",
  "/login-step-up",
  "/login-deletion-confirm",
  "/forced-mfa-enrollment",
  "/phone-binding-required",
  "/register",
  "/forgot-password",
  "/authorize",
  "/logout-complete",
  "/account-session-conflict",
]);

const AUTH_REDIRECT_LOOP_ROUTES = new Set<string>([
  "/login",
  "/login/magic",
  "/login/change-password",
  "/login-mfa",
  "/login-step-up",
  "/login-deletion-confirm",
  "/forced-mfa-enrollment",
  "/phone-binding-required",
  "/register",
  "/forgot-password",
  "/authorize",
  "/callback",
  "/logout-complete",
  "/logout/confirm",
  "/logout/complete",
  "/account-session-conflict",
]);

const CHALLENGE_AUTH_EXACT_ROUTES = new Set<string>([
  "/login/change-password",
  "/login-mfa",
  "/login-step-up",
  "/login-deletion-confirm",
  "/forced-mfa-enrollment",
  "/phone-binding-required",
]);

function normalizePathname(pathname: string): string {
  const trimmed = (pathname || "/").trim();
  if (!trimmed || trimmed === "/") {
    return "/";
  }
  return trimmed.replace(/\/+$/, "") || "/";
}

export function isChallengeAuthPath(pathname: string): boolean {
  return CHALLENGE_AUTH_EXACT_ROUTES.has(normalizePathname(pathname));
}

export function isPublicOrChallengeAuthPath(pathname: string): boolean {
  const normalized = normalizePathname(pathname);
  if (normalized === "/legal" || PUBLIC_OR_CHALLENGE_EXACT_ROUTES.has(normalized)) {
    return true;
  }
  return PUBLIC_OR_CHALLENGE_ROUTE_PREFIXES.some((prefix) =>
    normalized.startsWith(prefix),
  );
}

export function isBrowserLocaleInitialAuthRoute(pathname: string): boolean {
  return BROWSER_INITIAL_LOCALE_AUTH_ROUTES.has(normalizePathname(pathname));
}

export function isAuthRedirectLoopPath(pathname: string): boolean {
  return AUTH_REDIRECT_LOOP_ROUTES.has(normalizePathname(pathname));
}
