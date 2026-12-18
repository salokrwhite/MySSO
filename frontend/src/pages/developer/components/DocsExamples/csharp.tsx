import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getCsharpExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `using Microsoft.AspNetCore.WebUtilities;
using System.Collections.Generic;
using System.Security.Cryptography;
using System.Text;

static string RandomBase64Url(int byteLength = 32) =>
    WebEncoders.Base64UrlEncode(RandomNumberGenerator.GetBytes(byteLength));

var codeVerifier = RandomBase64Url(32);
var codeChallenge = WebEncoders.Base64UrlEncode(
    SHA256.HashData(Encoding.ASCII.GetBytes(codeVerifier)));
var state = RandomBase64Url(32);
var nonce = RandomBase64Url(32);

// Persist state, nonce, and codeVerifier in server session (HttpOnly cookie / Redis)
// before redirecting the browser.

var query = new Dictionary<string, string?>
{
    ["client_id"] = "your-client-id",
    ["redirect_uri"] = "https://client.example.com/callback",
    ["response_type"] = "code",
    ["scope"] = "openid profile email",
    ["state"] = state,
    ["nonce"] = nonce,
    ["code_challenge"] = codeChallenge,
    ["code_challenge_method"] = "S256",
};

var authorizeUrl = QueryHelpers.AddQueryString("${issuer}/oauth2/authorize", query);
Console.WriteLine(authorizeUrl);`;
  const callbackErrorCode = `using System.Security.Cryptography;
using System.Text;

app.MapGet("/callback", (HttpRequest request) =>
{
    var state = request.Query["state"].ToString();
    var expectedState = request.HttpContext.Session.GetString("oidc_state") ?? "";

    if (string.IsNullOrEmpty(expectedState) ||
        !CryptographicOperations.FixedTimeEquals(
            Encoding.UTF8.GetBytes(state),
            Encoding.UTF8.GetBytes(expectedState)))
    {
        return Results.BadRequest("Invalid state");
    }

    var error = request.Query["error"].ToString();
    if (!string.IsNullOrWhiteSpace(error))
    {
        var description = request.Query["error_description"].ToString();
        Console.WriteLine($"oidc callback rejected: error={error}, description={description}, state={state}");

        return error switch
        {
            // Returned on silent prompt=none checks; restart interactive login without prompt=none.
            "login_required" or "consent_required" or "interaction_required" =>
                Results.Redirect("/login"),
            // User canceled consent, lost group/app access, or is banned from this app.
            "access_denied" => Results.Problem(
                title: "Authorization rejected",
                detail: "The current account cannot complete authorization for this app.",
                statusCode: StatusCodes.Status403Forbidden
            ),
            _ => Results.BadRequest(new { error, description }),
        };
    }

    var code = request.Query["code"].ToString();
    if (string.IsNullOrWhiteSpace(code))
    {
        return Results.BadRequest("Missing authorization code");
    }

    return Results.Ok(new { code });
});`;
  const tokenCode = `static async Task<string> ExchangeCodeAsync(string code, string codeVerifier)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["grant_type"] = "authorization_code",
        ["client_id"] = "your-client-id",
        ["client_secret"] = "your-client-secret",
        ["code"] = code,
        ["redirect_uri"] = "https://client.example.com/callback",
        ["code_verifier"] = codeVerifier,
    });

    using var response = await http.PostAsync("${issuer}/oauth2/token", form);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const verifyIdTokenCode = `using Microsoft.IdentityModel.Protocols;
using Microsoft.IdentityModel.Protocols.OpenIdConnect;
using Microsoft.IdentityModel.Tokens;
using System.IdentityModel.Tokens.Jwt;

static async Task<string> VerifyIdTokenAsync(string rawIdToken, string expectedNonce)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    var configManager = new ConfigurationManager<OpenIdConnectConfiguration>(
        "${issuer}/.well-known/openid-configuration",
        new OpenIdConnectConfigurationRetriever(),
        new HttpDocumentRetriever(http));
    var config = await configManager.GetConfigurationAsync(CancellationToken.None);

    var handler = new JwtSecurityTokenHandler();
    var validation = new TokenValidationParameters
    {
        ValidIssuer = "${issuer}",
        ValidAudience = "your-client-id",
        IssuerSigningKeys = config.SigningKeys,
        ValidateIssuerSigningKey = true,
        ValidateLifetime = true,
    };

    var principal = handler.ValidateToken(rawIdToken, validation, out _);
    var nonce = principal.FindFirst("nonce")?.Value;
    if (nonce != expectedNonce)
    {
        throw new SecurityTokenValidationException("nonce mismatch");
    }

    return principal.FindFirst("sub")?.Value ?? throw new SecurityTokenValidationException("missing sub");
}`;
  const userInfoCode = `using System.Net.Http.Headers;

static async Task<string> FetchUserInfoAsync(string accessToken)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    http.DefaultRequestHeaders.Authorization =
        new AuthenticationHeaderValue("Bearer", accessToken);

    using var response = await http.GetAsync("${issuer}/oauth2/userinfo");
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const refreshCode = `static async Task<string> RefreshTokenAsync(string refreshToken)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["grant_type"] = "refresh_token",
        ["client_id"] = "your-client-id",
        ["client_secret"] = "your-client-secret",
        ["refresh_token"] = refreshToken,
    });

    using var response = await http.PostAsync("${issuer}/oauth2/token", form);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const m2mCode = `using System.Net.Http.Headers;
using System.Text;

// expires_in is 900 (15 minutes). Cache the M2M access_token in memory/Redis
// and refresh it ~60 seconds before expiry instead of requesting a new token per call.
static async Task<string> FetchM2MTokenAsync()
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    var basic = Convert.ToBase64String(Encoding.UTF8.GetBytes("your-client-id:your-client-secret"));
    http.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Basic", basic);

    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["grant_type"] = "client_credentials",
        ["audience"] = "https://api.example.com/orders",
        ["scope"] = "orders:read",
    });

    using var response = await http.PostAsync("${issuer}/oauth2/token", form);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const appPermissionsCode = `using System.Net.Http.Headers;

// 1. User-context query: inspect the signed-in user's permissions in this app.
static async Task<string> FetchCurrentUserPermissionsAsync(string userAccessToken)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    http.DefaultRequestHeaders.Authorization =
        new AuthenticationHeaderValue("Bearer", userAccessToken);

    using var response = await http.GetAsync("${issuer}/api/app/permissions");
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}

// 2. Server-side / M2M query (also used as fallback when Gateway returns
// X-MySSO-App-Permissions-Truncated: true).
// Basic auth or X-Client-Id + X-Client-Secret headers are also supported.
static async Task<string> FetchUserPermissionsAsAppAsync(string m2mAccessToken, string userId)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    http.DefaultRequestHeaders.Authorization =
        new AuthenticationHeaderValue("Bearer", m2mAccessToken);

    var endpoint = $"${issuer}/api/app/users/{Uri.EscapeDataString(userId)}/permissions";
    using var response = await http.GetAsync(endpoint);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const introspectCode = `using System.Net.Http.Headers;
using System.Text;

static async Task<string> IntrospectTokenAsync(string accessToken)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    var basic = Convert.ToBase64String(Encoding.UTF8.GetBytes("your-client-id:your-client-secret"));
    http.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Basic", basic);

    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["token"] = accessToken,
    });

    using var response = await http.PostAsync("${issuer}/api/gateway/introspect", form);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const revokeCode = `using System.Net.Http.Headers;
using System.Text;

static async Task RevokeTokenAsync(string token)
{
    using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(10) };
    var basic = Convert.ToBase64String(Encoding.UTF8.GetBytes("your-client-id:your-client-secret"));
    http.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Basic", basic);

    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["token"] = token,
    });

    using var response = await http.PostAsync("${issuer}/oauth2/revoke", form);
    response.EnsureSuccessStatusCode();
}`;
  const logoutCode = `using Microsoft.AspNetCore.WebUtilities;
using System.Collections.Generic;

var logoutUrl = QueryHelpers.AddQueryString("${issuer}/oauth2/logout", new Dictionary<string, string?>
{
    ["id_token_hint"] = idToken,
    ["post_logout_redirect_uri"] = "https://client.example.com/logout/callback",
});`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) => t(`docsExamples.notes.${item}`));

  return {
    title: t("docsExamples.pages.csharp.title"),
    description: t("docsExamples.pages.csharp.desc"),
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
    language: "csharp",
  };
}
