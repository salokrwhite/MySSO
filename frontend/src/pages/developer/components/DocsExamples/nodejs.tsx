import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getNodejsExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `import { createHash, randomBytes } from "node:crypto";

const state = randomBytes(32).toString("base64url");
const nonce = randomBytes(32).toString("base64url");
const codeVerifier = randomBytes(32).toString("base64url");
const codeChallenge = createHash("sha256").update(codeVerifier).digest("base64url");

// Persist state, nonce, and codeVerifier in the server session before redirecting.
const params = new URLSearchParams({
  client_id: "your-client-id",
  redirect_uri: "https://client.example.com/callback",
  response_type: "code",
  scope: "openid profile email",
  state,
  nonce,
  code_challenge: codeChallenge,
  code_challenge_method: "S256",
});

console.log("${issuer}/oauth2/authorize?" + params.toString());`;
  const callbackErrorCode = `import { timingSafeEqual } from "node:crypto";

function safeEqual(a, b) {
  const bufA = Buffer.from(a);
  const bufB = Buffer.from(b);
  return bufA.length === bufB.length && timingSafeEqual(bufA, bufB);
}

function handleCallback(requestUrl, expectedState) {
  const url = new URL(requestUrl);
  const state = url.searchParams.get("state") || "";
  if (!expectedState || !safeEqual(state, expectedState)) {
    throw new Error("state mismatch (possible CSRF)");
  }

  const error = url.searchParams.get("error");
  if (error) {
    const description = url.searchParams.get("error_description") || "";
    // Common OIDC errors: access_denied, login_required, consent_required, interaction_required
    console.error("oidc callback rejected", { error, description, state });
    if (
      error === "login_required" ||
      error === "consent_required" ||
      error === "interaction_required"
    ) {
      throw new Error("interactive re-authentication required: " + error);
    }
    throw new Error(
      error === "access_denied"
        ? "user or policy denied authorization"
        : "oidc callback rejected: " + error,
    );
  }

  const code = url.searchParams.get("code");
  if (!code) {
    throw new Error("missing authorization code");
  }

  return code;
}`;
  const tokenCode = `async function exchangeCode(code, verifier) {
  const body = new URLSearchParams({
    grant_type: "authorization_code",
    client_id: "your-client-id",
    client_secret: "your-client-secret",
    code,
    redirect_uri: "https://client.example.com/callback",
    code_verifier: verifier,
  });

  const response = await fetch("${issuer}/oauth2/token", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body,
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("token exchange failed: " + response.status);
  }

  return response.json();
}`;
  const verifyIdTokenCode = `import * as jose from "jose";

async function verifyIdToken(idToken, expectedNonce) {
  const JWKS = jose.createRemoteJWKSet(new URL("${issuer}/.well-known/jwks.json"));
  const { payload } = await jose.jwtVerify(idToken, JWKS, {
    issuer: "${issuer}",
    audience: "your-client-id",
  });

  if (payload.nonce !== expectedNonce) {
    throw new Error("nonce mismatch");
  }

  return payload.sub;
}`;
  const userInfoCode = `async function fetchUserInfo(accessToken) {
  const response = await fetch("${issuer}/oauth2/userinfo", {
    headers: { Authorization: "Bearer " + accessToken },
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("userinfo request failed: " + response.status);
  }

  return response.json();
}`;
  const refreshCode = `async function refreshToken(refreshToken) {
  const body = new URLSearchParams({
    grant_type: "refresh_token",
    client_id: "your-client-id",
    client_secret: "your-client-secret",
    refresh_token: refreshToken,
  });

  const response = await fetch("${issuer}/oauth2/token", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body,
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("refresh failed: " + response.status);
  }

  return response.json();
}`;
  const m2mCode = `// Default expires_in is 900s (15 minutes). Cache the M2M token and refresh ~60s before expiry.
async function fetchM2MToken() {
  const basic = Buffer.from("your-client-id:your-client-secret").toString("base64");
  const body = new URLSearchParams({
    grant_type: "client_credentials",
    audience: "https://api.example.com/orders",
    scope: "orders:read",
  });

  const response = await fetch("${issuer}/oauth2/token", {
    method: "POST",
    headers: {
      Authorization: "Basic " + basic,
      "Content-Type": "application/x-www-form-urlencoded",
    },
    body,
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("m2m token request failed: " + response.status);
  }

  return response.json();
}`;
  const appPermissionsCode = `// 1) User-context query: returns the current user's roles and permissions for this app.
async function fetchCurrentUserAppPermissions(userAccessToken) {
  const response = await fetch("${issuer}/api/app/permissions", {
    headers: { Authorization: "Bearer " + userAccessToken },
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("app permissions request failed: " + response.status);
  }

  return response.json();
}

// 2) Server-side / M2M query (also use as fallback when Gateway returns X-MySSO-App-Permissions-Truncated: true).
// Note: HTTP Basic (client_id:client_secret) or X-Client-Id + X-Client-Secret headers are also supported.
async function fetchUserAppPermissions(userId, m2mAccessToken) {
  const response = await fetch(
    "${issuer}/api/app/users/" + encodeURIComponent(userId) + "/permissions",
    {
      headers: { Authorization: "Bearer " + m2mAccessToken },
      signal: AbortSignal.timeout(10_000),
    },
  );

  if (!response.ok) {
    throw new Error("user app permissions request failed: " + response.status);
  }

  return response.json();
}`;
  const introspectCode = `async function introspectToken(accessToken) {
  const body = new URLSearchParams({ token: accessToken });
  const basic = Buffer.from("your-client-id:your-client-secret").toString("base64");

  const response = await fetch("${issuer}/api/gateway/introspect", {
    method: "POST",
    headers: {
      Authorization: "Basic " + basic,
      "Content-Type": "application/x-www-form-urlencoded",
    },
    body,
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("introspection failed: " + response.status);
  }

  return response.json();
}`;
  const revokeCode = `async function revokeToken(token) {
  const body = new URLSearchParams({ token });
  const basic = Buffer.from("your-client-id:your-client-secret").toString("base64");

  const response = await fetch("${issuer}/oauth2/revoke", {
    method: "POST",
    headers: {
      Authorization: "Basic " + basic,
      "Content-Type": "application/x-www-form-urlencoded",
    },
    body,
    signal: AbortSignal.timeout(10_000),
  });

  if (!response.ok) {
    throw new Error("revoke failed: " + response.status);
  }
}`;
  const logoutCode = `const logoutUrl =
  "${issuer}/oauth2/logout?" +
  new URLSearchParams({
    id_token_hint: idToken,
    post_logout_redirect_uri: "https://client.example.com/logout/callback",
  }).toString();`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) =>
    t(`docsExamples.notes.${item}`),
  );

  return {
    title: t("docsExamples.pages.nodejs.title"),
    description: t("docsExamples.pages.nodejs.desc"),
    authorizeCode,
    callbackErrorCode,
    tokenCode,
    verifyIdTokenCode,
    userInfoCode,
    refreshCode,
    m2mCode,
    appPermissionsCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "javascript",
  };
}
