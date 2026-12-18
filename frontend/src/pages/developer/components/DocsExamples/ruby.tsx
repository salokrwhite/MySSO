import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getRubyExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `require "base64"
require "digest"
require "securerandom"
require "uri"

state = SecureRandom.urlsafe_base64(32)
nonce = SecureRandom.urlsafe_base64(32)
code_verifier = SecureRandom.urlsafe_base64(32)
code_challenge = Base64.urlsafe_encode64(Digest::SHA256.digest(code_verifier), padding: false)

# Persist state, nonce, and code_verifier in the server session before redirecting.
params = URI.encode_www_form(
  client_id: "your-client-id",
  redirect_uri: "https://client.example.com/callback",
  response_type: "code",
  scope: "openid profile email",
  state: state,
  nonce: nonce,
  code_challenge: code_challenge,
  code_challenge_method: "S256"
)

puts "${issuer}/oauth2/authorize?#{params}"`;
  const callbackErrorCode = `require "openssl"
require "rack/utils"

def secure_compare(a, b)
  return false if a.nil? || b.nil? || a.bytesize != b.bytesize

  OpenSSL.fixed_length_secure_compare(a, b)
end

def handle_callback(query_string, expected_state)
  params = Rack::Utils.parse_query(query_string)
  state = params["state"].to_s
  raise "state mismatch (possible CSRF)" if expected_state.to_s.empty? || !secure_compare(state, expected_state)

  error = params["error"]
  if error && !error.empty?
    description = params["error_description"].to_s
    # Common OIDC errors: access_denied, login_required, consent_required, interaction_required
    warn "oidc callback rejected: error=#{error} description=#{description} state=#{state}"
    case error
    when "login_required", "consent_required", "interaction_required"
      raise "interactive re-authentication required: #{error}"
    when "access_denied"
      raise "user or policy denied authorization"
    else
      raise "oidc callback rejected: #{error}"
    end
  end

  code = params["code"]
  raise "missing authorization code" if code.nil? || code.empty?

  code
end`;
  const tokenCode = `require "json"
require "net/http"
require "uri"

def exchange_code(code, code_verifier)
  uri = URI("${issuer}/oauth2/token")
  req = Net::HTTP::Post.new(uri)
  req.set_form_data(
    "grant_type" => "authorization_code",
    "client_id" => "your-client-id",
    "client_secret" => "your-client-secret",
    "code" => code,
    "redirect_uri" => "https://client.example.com/callback",
    "code_verifier" => code_verifier
  )

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "token exchange failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end`;
  const verifyIdTokenCode = `require "json"
require "jwt"
require "net/http"
require "uri"

def verify_id_token(id_token, expected_nonce)
  uri = URI("${issuer}/.well-known/jwks.json")
  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(Net::HTTP::Get.new(uri))
  raise "jwks fetch failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  jwks = JSON.parse(res.body, symbolize_names: true)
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

  raise "nonce mismatch" unless payload["nonce"] == expected_nonce

  payload["sub"]
end`;
  const userInfoCode = `require "json"
require "net/http"
require "uri"

def fetch_userinfo(access_token)
  uri = URI("${issuer}/oauth2/userinfo")
  req = Net::HTTP::Get.new(uri)
  req["Authorization"] = "Bearer #{access_token}"

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "userinfo failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end`;
  const refreshCode = `require "json"
require "net/http"
require "uri"

def refresh_token(refresh_token)
  uri = URI("${issuer}/oauth2/token")
  req = Net::HTTP::Post.new(uri)
  req.set_form_data(
    "grant_type" => "refresh_token",
    "client_id" => "your-client-id",
    "client_secret" => "your-client-secret",
    "refresh_token" => refresh_token
  )

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "refresh failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end`;
  const m2mCode = `require "json"
require "net/http"
require "uri"

# Default expires_in is 900s (15 minutes). Cache the M2M token and refresh ~60s before expiry.
def fetch_m2m_token
  uri = URI("${issuer}/oauth2/token")
  req = Net::HTTP::Post.new(uri)
  req.basic_auth("your-client-id", "your-client-secret")
  req.set_form_data(
    "grant_type" => "client_credentials",
    "audience" => "https://api.example.com/orders",
    "scope" => "orders:read"
  )

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "m2m token request failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end`;
  const appPermissionsCode = `require "json"
require "net/http"
require "uri"

def http_get_json(url, bearer_token)
  uri = URI(url)
  req = Net::HTTP::Get.new(uri)
  req["Authorization"] = "Bearer #{bearer_token}"

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "request failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end

# 1) User-context query: returns the current user's roles and permissions for this app.
def fetch_current_user_app_permissions(user_access_token)
  http_get_json("${issuer}/api/app/permissions", user_access_token)
end

# 2) Server-side / M2M query (also use as fallback when Gateway returns X-MySSO-App-Permissions-Truncated: true).
# Note: HTTP Basic (client_id:client_secret) or X-Client-Id + X-Client-Secret headers are also supported.
def fetch_user_app_permissions(user_id, m2m_access_token)
  encoded_id = URI.encode_www_form_component(user_id)
  http_get_json("${issuer}/api/app/users/#{encoded_id}/permissions", m2m_access_token)
end`;
  const introspectCode = `require "json"
require "net/http"
require "uri"

def introspect_token(access_token)
  uri = URI("${issuer}/api/gateway/introspect")
  req = Net::HTTP::Post.new(uri)
  req.basic_auth("your-client-id", "your-client-secret")
  req.set_form_data("token" => access_token)

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "introspection failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)

  JSON.parse(res.body)
end`;
  const revokeCode = `require "net/http"
require "uri"

def revoke_token(token)
  uri = URI("${issuer}/oauth2/revoke")
  req = Net::HTTP::Post.new(uri)
  req.basic_auth("your-client-id", "your-client-secret")
  req.set_form_data("token" => token)

  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = uri.scheme == "https"
  http.open_timeout = 5
  http.read_timeout = 10

  res = http.request(req)
  raise "revoke failed: #{res.code}" unless res.is_a?(Net::HTTPSuccess)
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
    m2mCode,
    appPermissionsCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "ruby",
  };
}
