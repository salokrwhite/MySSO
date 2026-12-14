import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getRubyExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `require "uri"

params = URI.encode_www_form(
  client_id: "your-client-id",
  redirect_uri: "https://client.example.com/callback",
  response_type: "code",
  scope: "openid profile email",
  state: "your-random-state",
  nonce: "your-random-nonce",
  code_challenge: "your-code-challenge",
  code_challenge_method: "S256"
)

puts "${issuer}/oauth2/authorize?#{params}"`;
  const callbackErrorCode = `require "rack/utils"

def handle_callback(query_string)
  params = Rack::Utils.parse_query(query_string)
  if params["error"] && !params["error"].empty?
    error = params["error"]
    description = params["error_description"].to_s
    state = params["state"].to_s

    warn "oidc callback rejected: error=#{error} description=#{description} state=#{state}"
    raise "current account cannot complete authorization"
  end

  params["code"]
end`;
  const tokenCode = `require "faraday"
require "json"

def exchange_code(code, code_verifier)
  response = Faraday.post("${issuer}/oauth2/token") do |req|
    req.headers["Content-Type"] = "application/x-www-form-urlencoded"
    req.body = URI.encode_www_form(
      grant_type: "authorization_code",
      client_id: "your-client-id",
      client_secret: "your-client-secret",
      code: code,
      redirect_uri: "https://client.example.com/callback",
      code_verifier: code_verifier
    )
  end

  raise "token exchange failed: #{response.status}" unless response.success?
  JSON.parse(response.body)
end`;
  const verifyIdTokenCode = `require "jwt"
require "json"
require "net/http"

def verify_id_token(id_token, expected_nonce)
  jwks = JSON.parse(Net::HTTP.get(URI("${issuer}/.well-known/jwks.json")), symbolize_names: true)
  payload, = JWT.decode(
    id_token,
    nil,
    true,
    algorithms: ["RS256"],
    iss: "${issuer}",
    verify_iss: true,
    aud: "your-client-id",
    verify_aud: true,
    jwks: jwks
  )

  raise "invalid issuer" unless payload["iss"] == "${issuer}"
  raise "invalid audience" unless payload["aud"] == "your-client-id"
  raise "nonce mismatch" unless payload["nonce"] == expected_nonce

  payload["sub"]
end`;
  const userInfoCode = `require "faraday"
require "json"

def fetch_userinfo(access_token)
  response = Faraday.get("${issuer}/oauth2/userinfo") do |req|
    req.headers["Authorization"] = "Bearer #{access_token}"
  end

  raise "userinfo failed: #{response.status}" unless response.success?
  JSON.parse(response.body)
end`;
  const refreshCode = `require "faraday"
require "json"

def refresh_token(refresh_token)
  response = Faraday.post("${issuer}/oauth2/token") do |req|
    req.headers["Content-Type"] = "application/x-www-form-urlencoded"
    req.body = URI.encode_www_form(
      grant_type: "refresh_token",
      client_id: "your-client-id",
      client_secret: "your-client-secret",
      refresh_token: refresh_token
    )
  end

  raise "refresh failed: #{response.status}" unless response.success?
  JSON.parse(response.body)
end`;
  const introspectCode = `require "faraday"
require "json"
require "base64"

def introspect_token(access_token)
  basic = Base64.strict_encode64("your-client-id:your-client-secret")
  response = Faraday.post("${issuer}/oauth2/introspect") do |req|
    req.headers["Authorization"] = "Basic #{basic}"
    req.headers["Content-Type"] = "application/x-www-form-urlencoded"
    req.body = URI.encode_www_form(token: access_token)
  end

  raise "introspection failed: #{response.status}" unless response.success?
  JSON.parse(response.body)
end`;
  const revokeCode = `require "faraday"
require "base64"

def revoke_token(token)
  basic = Base64.strict_encode64("your-client-id:your-client-secret")
  response = Faraday.post("${issuer}/oauth2/revoke") do |req|
    req.headers["Authorization"] = "Basic #{basic}"
    req.headers["Content-Type"] = "application/x-www-form-urlencoded"
    req.body = URI.encode_www_form(token: token)
  end

  raise "revoke failed: #{response.status}" unless response.success?
end`;
  const logoutCode = `require "uri"

logout_url = "${issuer}/oauth2/logout?" + URI.encode_www_form(
  id_token_hint: id_token,
  post_logout_redirect_uri: "https://client.example.com/logout/callback"
)`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) => t(`docsExamples.notes.${item}`));

  return {
    title: t("docsExamples.pages.ruby.title"),
    description: t("docsExamples.pages.ruby.desc"),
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
    language: "ruby",
  };
}

export function DeveloperDocsExamplesRuby() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getRubyExampleProps(t)} />;
}

