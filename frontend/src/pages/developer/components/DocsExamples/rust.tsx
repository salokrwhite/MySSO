import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getRustExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `use url::Url;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut url = Url::parse("${issuer}/oauth2/authorize")?;
    url.query_pairs_mut()
        .append_pair("client_id", "your-client-id")
        .append_pair("redirect_uri", "https://client.example.com/callback")
        .append_pair("response_type", "code")
        .append_pair("scope", "openid profile email")
        .append_pair("state", "your-random-state")
        .append_pair("nonce", "your-random-nonce")
        .append_pair("code_challenge", "your-code-challenge")
        .append_pair("code_challenge_method", "S256");

    println!("{}", url);
    Ok(())
}`;
  const callbackErrorCode = `use url::Url;

fn handle_callback(callback_url: &str) -> Result<String, String> {
    let url = Url::parse(callback_url).map_err(|err| err.to_string())?;
    let params: std::collections::HashMap<_, _> = url.query_pairs().into_owned().collect();

    if let Some(error) = params.get("error") {
        let description = params.get("error_description").cloned().unwrap_or_default();
        let state = params.get("state").cloned().unwrap_or_default();
        return Err(format!(
            "oidc callback rejected: error={}, description={}, state={}",
            error, description, state
        ));
    }

    params
        .get("code")
        .cloned()
        .ok_or_else(|| "missing code".to_string())
}`;
  const tokenCode = `use reqwest::Client;
use serde_json::Value;

async fn exchange_code(code: &str, code_verifier: &str) -> Result<Value, reqwest::Error> {
    let client = Client::new();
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
    let jwks: JwkSetResponse = Client::new()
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

async fn fetch_userinfo(access_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::new();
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

async fn refresh_token(refresh_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::new();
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
  const introspectCode = `use reqwest::Client;
use serde_json::Value;

async fn introspect_token(access_token: &str) -> Result<Value, reqwest::Error> {
    let client = Client::new();
    let response = client
        .post("${issuer}/oauth2/introspect")
        .basic_auth("your-client-id", Some("your-client-secret"))
        .form(&[("token", access_token)])
        .send()
        .await?
        .error_for_status()?;

    response.json().await
}`;
  const revokeCode = `use reqwest::Client;

async fn revoke_token(token: &str) -> Result<(), reqwest::Error> {
    let client = Client::new();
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
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "rust",
  };
}

export function DeveloperDocsExamplesRust() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getRustExampleProps(t)} />;
}
