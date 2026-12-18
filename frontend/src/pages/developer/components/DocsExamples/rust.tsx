import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getRustExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `use base64::{engine::general_purpose::URL_SAFE_NO_PAD, Engine};
use rand::RngCore;
use sha2::{Digest, Sha256};
use url::Url;

fn random_base64url() -> String {
    let mut bytes = [0u8; 32];
    rand::thread_rng().fill_bytes(&mut bytes);
    URL_SAFE_NO_PAD.encode(bytes)
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let state = random_base64url();
    let nonce = random_base64url();
    let code_verifier = random_base64url();
    let code_challenge = URL_SAFE_NO_PAD.encode(Sha256::digest(code_verifier.as_bytes()));

    // Persist state, nonce, and code_verifier in the server session before redirecting.
    let mut url = Url::parse("${issuer}/oauth2/authorize")?;
    url.query_pairs_mut()
        .append_pair("client_id", "your-client-id")
        .append_pair("redirect_uri", "https://client.example.com/callback")
        .append_pair("response_type", "code")
        .append_pair("scope", "openid profile email")
        .append_pair("state", &state)
        .append_pair("nonce", &nonce)
        .append_pair("code_challenge", &code_challenge)
        .append_pair("code_challenge_method", "S256");

    println!("{}", url);
    Ok(())
}`;
  const callbackErrorCode = `use std::collections::HashMap;
use url::Url;

fn constant_time_eq(a: &[u8], b: &[u8]) -> bool {
    if a.len() != b.len() {
        return false;
    }
    let mut diff = 0u8;
    for (&x, &y) in a.iter().zip(b.iter()) {
        diff |= x ^ y;
    }
    diff == 0
}

fn handle_callback(callback_url: &str, expected_state: &str) -> Result<String, String> {
    let url = Url::parse(callback_url).map_err(|err| err.to_string())?;
    let params: HashMap<_, _> = url.query_pairs().into_owned().collect();

    let state = params.get("state").map(String::as_str).unwrap_or("");
    if expected_state.is_empty() || !constant_time_eq(state.as_bytes(), expected_state.as_bytes()) {
        return Err("state mismatch (possible CSRF)".to_string());
    }

    if let Some(error) = params.get("error") {
        let description = params.get("error_description").cloned().unwrap_or_default();
        // Common OIDC errors: access_denied, login_required, consent_required, interaction_required
        return match error.as_str() {
            "login_required" | "consent_required" | "interaction_required" => Err(format!(
                "interactive re-authentication required: error={}, description={}",
                error, description
            )),
            "access_denied" => Err(format!("user or policy denied authorization: {}", description)),
            _ => Err(format!(
                "oidc callback rejected: error={}, description={}",
                error, description
            )),
        };
    }

    params
        .get("code")
        .cloned()
        .ok_or_else(|| "missing authorization code".to_string())
}`;
  const tokenCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;

async fn exchange_code(code: &str, code_verifier: &str) -> Result<Value, reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .post("${issuer}/oauth2/token")
        .form(&[
            ("grant_type", "authorization_code"),
            ("client_id", "your-client-id"),
            ("client_secret", "your-client-secret"),
            ("code", code),
            ("redirect_uri", "https://client.example.com/callback"),
            ("code_verifier", code_verifier),
        ])
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const verifyIdTokenCode = `use jsonwebtoken::{decode, decode_header, Algorithm, DecodingKey, Validation};
use reqwest::Client;
use serde::Deserialize;
use std::time::Duration;

#[derive(Debug, Deserialize)]
struct IdTokenClaims {
    iss: String,
    aud: String,
    nonce: String,
    sub: String,
    exp: usize,
}

#[derive(Debug, Deserialize)]
struct JwkSetResponse {
    keys: Vec<JwkKey>,
}

#[derive(Debug, Deserialize)]
struct JwkKey {
    kid: Option<String>,
    n: String,
    e: String,
}

async fn verify_id_token(raw_id_token: &str, expected_nonce: &str) -> Result<String, Box<dyn std::error::Error>> {
    let header = decode_header(raw_id_token)?;
    let kid = header.kid.ok_or("missing kid")?;
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let jwks: JwkSetResponse = client
        .get("${issuer}/.well-known/jwks.json")
        .send()
        .await?
        .error_for_status()?
        .json()
        .await?;

    let key = jwks
        .keys
        .iter()
        .find(|item| item.kid.as_deref() == Some(kid.as_str()))
        .ok_or("missing jwk")?;

    let decoding_key = DecodingKey::from_rsa_components(
        &key.n,
        &key.e,
    )?;

    let mut validation = Validation::new(Algorithm::RS256);
    validation.set_issuer(&["${issuer}"]);
    validation.set_audience(&["your-client-id"]);

    let token = decode::<IdTokenClaims>(raw_id_token, &decoding_key, &validation)?;
    if token.claims.nonce != expected_nonce {
        return Err("nonce mismatch".into());
    }

    Ok(token.claims.sub)
}`;
  const userInfoCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;

async fn fetch_userinfo(access_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .get("${issuer}/oauth2/userinfo")
        .bearer_auth(access_token)
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const refreshCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;

async fn refresh_token(refresh_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .post("${issuer}/oauth2/token")
        .form(&[
            ("grant_type", "refresh_token"),
            ("client_id", "your-client-id"),
            ("client_secret", "your-client-secret"),
            ("refresh_token", refresh_token),
        ])
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const m2mCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;

// Default expires_in is 900s (15 minutes). Cache the M2M token and refresh ~60s before expiry.
async fn fetch_m2m_token() -> Result<Value, reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .post("${issuer}/oauth2/token")
        .basic_auth("your-client-id", Some("your-client-secret"))
        .form(&[
            ("grant_type", "client_credentials"),
            ("audience", "https://api.example.com/orders"),
            ("scope", "orders:read"),
        ])
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const appPermissionsCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;
use url::Url;

// 1) User-context query: returns the current user's roles and permissions for this app.
async fn fetch_current_user_app_permissions(
    user_access_token: &str,
) -> Result<Value, Box<dyn std::error::Error>> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .get("${issuer}/api/app/permissions")
        .bearer_auth(user_access_token)
        .send()
        .await?
        .error_for_status()?;

    Ok(response.json().await?)
}

// 2) Server-side / M2M query (also use as fallback when Gateway returns X-MySSO-App-Permissions-Truncated: true).
// Note: HTTP Basic (client_id:client_secret) or X-Client-Id + X-Client-Secret headers are also supported.
async fn fetch_user_app_permissions(
    user_id: &str,
    m2m_access_token: &str,
) -> Result<Value, Box<dyn std::error::Error>> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let mut url = Url::parse("${issuer}")?;
    url.path_segments_mut()
        .map_err(|_| "invalid issuer url")?
        .extend(["api", "app", "users", user_id, "permissions"]);

    let response = client
        .get(url)
        .bearer_auth(m2m_access_token)
        .send()
        .await?
        .error_for_status()?;

    Ok(response.json().await?)
}`;
  const introspectCode = `use reqwest::Client;
use serde_json::Value;
use std::time::Duration;

async fn introspect_token(access_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    let response = client
        .post("${issuer}/api/gateway/introspect")
        .basic_auth("your-client-id", Some("your-client-secret"))
        .form(&[("token", access_token)])
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const revokeCode = `use reqwest::Client;
use std::time::Duration;

async fn revoke_token(token: &str) -> Result<(), reqwest::Error> {
    let client = Client::builder().timeout(Duration::from_secs(10)).build()?;
    client
        .post("${issuer}/oauth2/revoke")
        .basic_auth("your-client-id", Some("your-client-secret"))
        .form(&[("token", token)])
        .send()
        .await?
        .error_for_status()?;

    Ok(())
}`;
  const logoutCode = `use url::Url;

fn build_logout_url(id_token: &str) -> Result<String, url::ParseError> {
    let mut url = Url::parse("${issuer}/oauth2/logout")?;
    url.query_pairs_mut()
        .append_pair("id_token_hint", id_token)
        .append_pair("post_logout_redirect_uri", "https://client.example.com/logout/callback");
    Ok(url.to_string())
}`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) => t(`docsExamples.notes.${item}`));

  return {
    title: t("docsExamples.pages.rust.title"),
    description: t("docsExamples.pages.rust.desc"),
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
    language: "rust",
  };
}
