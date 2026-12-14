import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getPythonExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `from urllib.parse import urlencode

params = urlencode({
    "client_id": "your-client-id",
    "redirect_uri": "https://client.example.com/callback",
    "response_type": "code",
    "scope": "openid profile email",
    "state": "your-random-state",
    "nonce": "your-random-nonce",
    "code_challenge": "your-code-challenge",
    "code_challenge_method": "S256",
})

print("${issuer}/oauth2/authorize?" + params)`;
  const callbackErrorCode = `from urllib.parse import urlparse, parse_qs

def handle_callback(callback_url: str) -> str | None:
    params = parse_qs(urlparse(callback_url).query)
    error = params.get("error", [None])[0]
    if error:
        description = params.get("error_description", [""])[0]
        state = params.get("state", [""])[0]
        raise RuntimeError(
            f"oidc callback rejected: error={error} description={description} state={state}"
        )

    return params.get("code", [None])[0]`;
  const tokenCode = `import requests

def exchange_code(code: str, code_verifier: str) -> dict:
    response = requests.post(
        "${issuer}/oauth2/token",
        data={
            "grant_type": "authorization_code",
            "client_id": "your-client-id",
            "client_secret": "your-client-secret",
            "code": code,
            "redirect_uri": "https://client.example.com/callback",
            "code_verifier": code_verifier,
        },
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const verifyIdTokenCode = `import jwt
from jwt import PyJWKClient

def verify_id_token(id_token: str, expected_nonce: str) -> str:
    jwk_client = PyJWKClient("${issuer}/.well-known/jwks.json")
    signing_key = jwk_client.get_signing_key_from_jwt(id_token)
    claims = jwt.decode(
        id_token,
        signing_key.key,
        algorithms=["RS256"],
        audience="your-client-id",
        issuer="${issuer}",
    )
    if claims.get("nonce") != expected_nonce:
        raise ValueError("nonce mismatch")
    return claims["sub"]`;
  const userInfoCode = `import requests

def fetch_userinfo(access_token: str) -> dict:
    response = requests.get(
        "${issuer}/oauth2/userinfo",
        headers={"Authorization": f"Bearer {access_token}"},
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const refreshCode = `import requests

def refresh_token(refresh_token: str) -> dict:
    response = requests.post(
        "${issuer}/oauth2/token",
        data={
            "grant_type": "refresh_token",
            "client_id": "your-client-id",
            "client_secret": "your-client-secret",
            "refresh_token": refresh_token,
        },
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const introspectCode = `import requests

def introspect_token(access_token: str) -> dict:
    response = requests.post(
        "${issuer}/oauth2/introspect",
        auth=("your-client-id", "your-client-secret"),
        data={"token": access_token},
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const revokeCode = `import requests

def revoke_token(token: str) -> None:
    response = requests.post(
        "${issuer}/oauth2/revoke",
        auth=("your-client-id", "your-client-secret"),
        data={"token": token},
        timeout=10,
    )
    response.raise_for_status()`;
  const logoutCode = `from urllib.parse import urlencode

logout_url = "${issuer}/oauth2/logout?" + urlencode({
    "id_token_hint": id_token,
    "post_logout_redirect_uri": "https://client.example.com/logout/callback",
})`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) =>
    t(`docsExamples.notes.${item}`),
  );

  return {
    title: t("docsExamples.pages.python.title"),
    description: t("docsExamples.pages.python.desc"),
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
    language: "python",
  };
}

export function DeveloperDocsExamplesPython() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getPythonExampleProps(t)} />;
}

