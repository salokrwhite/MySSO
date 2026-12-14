import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getCsharpExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `using Microsoft.AspNetCore.WebUtilities;
using System.Collections.Generic;

var query = new Dictionary<string, string?>
{
    ["client_id"] = "your-client-id",
    ["redirect_uri"] = "https://client.example.com/callback",
    ["response_type"] = "code",
    ["scope"] = "openid profile email",
    ["state"] = "your-random-state",
    ["nonce"] = "your-random-nonce",
    ["code_challenge"] = "your-code-challenge",
    ["code_challenge_method"] = "S256",
};

var authorizeUrl = QueryHelpers.AddQueryString("${issuer}/oauth2/authorize", query);
Console.WriteLine(authorizeUrl);`;
  const callbackErrorCode = `app.MapGet("/callback", (HttpRequest request) =>
{
    var error = request.Query["error"].ToString();
    if (!string.IsNullOrWhiteSpace(error))
    {
        var description = request.Query["error_description"].ToString();
        var state = request.Query["state"].ToString();

        Console.WriteLine($"oidc callback rejected: error={error}, description={description}, state={state}");
        return Results.Problem(
            title: "Authorization rejected",
            detail: "The current account cannot complete authorization for this app.",
            statusCode: StatusCodes.Status403Forbidden
        );
    }

    var code = request.Query["code"].ToString();
    return Results.Ok(new { code });
});`;
  const tokenCode = `using System.Net.Http.Headers;

static async Task<string> ExchangeCodeAsync(string code, string codeVerifier)
{
    using var http = new HttpClient();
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
    var configManager = new ConfigurationManager<OpenIdConnectConfiguration>(
        "${issuer}/.well-known/openid-configuration",
        new OpenIdConnectConfigurationRetriever());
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
    using var http = new HttpClient();
    http.DefaultRequestHeaders.Authorization =
        new AuthenticationHeaderValue("Bearer", accessToken);

    using var response = await http.GetAsync("${issuer}/oauth2/userinfo");
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const refreshCode = `static async Task<string> RefreshTokenAsync(string refreshToken)
{
    using var http = new HttpClient();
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
  const introspectCode = `using System.Net.Http.Headers;
using System.Text;

static async Task<string> IntrospectTokenAsync(string accessToken)
{
    using var http = new HttpClient();
    var basic = Convert.ToBase64String(Encoding.UTF8.GetBytes("your-client-id:your-client-secret"));
    http.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Basic", basic);

    using var form = new FormUrlEncodedContent(new Dictionary<string, string>
    {
        ["token"] = accessToken,
    });

    using var response = await http.PostAsync("${issuer}/oauth2/introspect", form);
    response.EnsureSuccessStatusCode();
    return await response.Content.ReadAsStringAsync();
}`;
  const revokeCode = `using System.Net.Http.Headers;
using System.Text;

static async Task RevokeTokenAsync(string token)
{
    using var http = new HttpClient();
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
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "csharp",
  };
}

export function DeveloperDocsExamplesCsharp() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getCsharpExampleProps(t)} />;
}

