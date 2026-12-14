import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getNodejsExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `const params = new URLSearchParams({
  client_id: "your-client-id",
  redirect_uri: "https://client.example.com/callback",
  response_type: "code",
  scope: "openid profile email",
  state: "your-random-state",
  nonce: "your-random-nonce",
  code_challenge: "your-code-challenge",
  code_challenge_method: "S256",
});

console.log("${issuer}/oauth2/authorize?" + params.toString());`;
  const callbackErrorCode = `function handleCallback(requestUrl) {
  const url = new URL(requestUrl);
  const error = url.searchParams.get("error");
  if (error) {
    const description = url.searchParams.get("error_description") || "";
    const state = url.searchParams.get("state") || "";

    console.error("oidc callback rejected", { error, description, state });
    throw new Error("current account cannot complete authorization");
  }

  return url.searchParams.get("code");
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
  });

  if (!response.ok) {
    throw new Error("refresh failed: " + response.status);
  }

  return response.json();
}`;
  const introspectCode = `async function introspectToken(accessToken) {
  const body = new URLSearchParams({ token: accessToken });
  const basic = Buffer.from("your-client-id:your-client-secret").toString("base64");

  const response = await fetch("${issuer}/oauth2/introspect", {
    method: "POST",
    headers: {
      Authorization: "Basic " + basic,
      "Content-Type": "application/x-www-form-urlencoded",
    },
    body,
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
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "javascript",
  };
}

export function DeveloperDocsExamplesNodejs() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getNodejsExampleProps(t)} />;
}

