import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getPythonExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `import base64
import hashlib
import secrets
from urllib.parse import urlencode

state = secrets.token_urlsafe(32)
nonce = secrets.token_urlsafe(32)
code_verifier = secrets.token_urlsafe(32)
code_challenge = (
    base64.urlsafe_b64encode(hashlib.sha256(code_verifier.encode("ascii")).digest())
    .rstrip(b"=")
    .decode("ascii")
)

# Persist state, nonce, and code_verifier in the server session before redirecting.
params = urlencode({
    "client_id": "your-client-id",
    "redirect_uri": "https://client.example.com/callback",
    "response_type": "code",
    "scope": "openid profile email",
    "state": state,
    "nonce": nonce,
    "code_challenge": code_challenge,
    "code_challenge_method": "S256",
})

print("${issuer}/oauth2/authorize?" + params)`;
  const callbackErrorCode = `import hmac
from urllib.parse import parse_qs, urlparse

def handle_callback(callback_url: str, expected_state: str) -> str:
    params = parse_qs(urlparse(callback_url).query)
    state = params.get("state", [""])[0]
    if not expected_state or not hmac.compare_digest(state, expected_state):
        raise ValueError("state mismatch (possible CSRF)")

    error = params.get("error", [None])[0]
    if error:
        description = params.get("error_description", [""])[0]
        # Common OIDC errors: access_denied, login_required, consent_required, interaction_required
        if error in {"login_required", "consent_required", "interaction_required"}:
            raise RuntimeError(
                f"interactive re-authentication required: error={error} description={description}"
            )
        if error == "access_denied":
            raise PermissionError(f"user or policy denied authorization: {description}")
        raise RuntimeError(
            f"oidc callback rejected: error={error} description={description}"
        )

    code = params.get("code", [None])[0]
    if not code:
        raise ValueError("missing authorization code")
    return code`;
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
    jwk_client = PyJWKClient("${issuer}/.well-known/jwks.json", timeout=10)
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
  const m2mCode = `import requests

# Default expires_in is 900s (15 minutes). Cache the M2M token and refresh ~60s before expiry.
def fetch_m2m_token() -> dict:
    response = requests.post(
        "${issuer}/oauth2/token",
        auth=("your-client-id", "your-client-secret"),
        data={
            "grant_type": "client_credentials",
            "audience": "https://api.example.com/orders",
            "scope": "orders:read",
        },
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const appPermissionsCode = `from urllib.parse import quote
import requests

# 1) User-context query: returns the current user's roles and permissions for this app.
def fetch_current_user_app_permissions(user_access_token: str) -> dict:
    response = requests.get(
        "${issuer}/api/app/permissions",
        headers={"Authorization": f"Bearer {user_access_token}"},
        timeout=10,
    )
    response.raise_for_status()
    return response.json()

# 2) Server-side / M2M query (also use as fallback when Gateway returns X-MySSO-App-Permissions-Truncated: true).
# Note: HTTP Basic (client_id:client_secret) or X-Client-Id + X-Client-Secret headers are also supported.
def fetch_user_app_permissions(user_id: str, m2m_access_token: str) -> dict:
    response = requests.get(
        f"${issuer}/api/app/users/{quote(user_id, safe='')}/permissions",
        headers={"Authorization": f"Bearer {m2m_access_token}"},
        timeout=10,
    )
    response.raise_for_status()
    return response.json()`;
  const introspectCode = `import requests

def introspect_token(access_token: str) -> dict:
    response = requests.post(
        "${issuer}/api/gateway/introspect",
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
    m2mCode,
    appPermissionsCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "python",
  };
}
