import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getPHPExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `<?php
$params = http_build_query([
    'client_id' => 'your-client-id',
    'redirect_uri' => 'https://client.example.com/callback',
    'response_type' => 'code',
    'scope' => 'openid profile email',
    'state' => 'your-random-state',
    'nonce' => 'your-random-nonce',
    'code_challenge' => 'your-code-challenge',
    'code_challenge_method' => 'S256',
]);

echo '${issuer}/oauth2/authorize?' . $params;`;
  const callbackErrorCode = `<?php
function handleCallback(): void {
    if (isset($_GET['error'])) {
        $error = $_GET['error'];
        $description = $_GET['error_description'] ?? '';
        $state = $_GET['state'] ?? '';

        error_log("oidc callback rejected: {$error} {$description} state={$state}");
        http_response_code(403);
        exit('current account cannot complete authorization');
    }

    $code = $_GET['code'] ?? '';
    // Continue with code exchange...
}`;
  const tokenCode = `<?php
function exchangeCode(string $code, string $codeVerifier): array {
    $postFields = http_build_query([
        'grant_type' => 'authorization_code',
        'client_id' => 'your-client-id',
        'client_secret' => 'your-client-secret',
        'code' => $code,
        'redirect_uri' => 'https://client.example.com/callback',
        'code_verifier' => $codeVerifier,
    ]);

    $response = file_get_contents('${issuer}/oauth2/token', false, stream_context_create([
        'http' => [
            'method' => 'POST',
            'header' => "Content-Type: application/x-www-form-urlencoded\\r\\n",
            'content' => $postFields,
            'ignore_errors' => true,
        ],
    ]));
    $statusLine = $http_response_header[0] ?? '';
    if ($response === false || !str_contains($statusLine, ' 200 ')) {
        throw new RuntimeException('token exchange failed: ' . $statusLine);
    }

    return json_decode($response, true);
}`;
  const verifyIdTokenCode = `<?php
use Firebase\\JWT\\JWK;
use Firebase\\JWT\\JWT;

function verifyIdToken(string $idToken, string $expectedNonce): array {
    $jwks = json_decode(file_get_contents('${issuer}/.well-known/jwks.json'), true, 512, JSON_THROW_ON_ERROR);
    $decoded = (array) JWT::decode($idToken, JWK::parseKeySet($jwks));

    if (($decoded['iss'] ?? '') !== '${issuer}') {
        throw new RuntimeException('invalid issuer');
    }
    if (($decoded['aud'] ?? '') !== 'your-client-id') {
        throw new RuntimeException('invalid audience');
    }
    if (($decoded['nonce'] ?? '') !== $expectedNonce) {
        throw new RuntimeException('invalid nonce');
    }

    return $decoded; // use $decoded['sub'] as the stable local binding key
}`;
  const userInfoCode = `<?php
function fetchUserInfo(string $accessToken): array {
    $response = file_get_contents('${issuer}/oauth2/userinfo', false, stream_context_create([
        'http' => [
            'method' => 'GET',
            'header' => "Authorization: Bearer {$accessToken}\\r\\n",
            'ignore_errors' => true,
        ],
    ]));
    $statusLine = $http_response_header[0] ?? '';
    if ($response === false || !str_contains($statusLine, ' 200 ')) {
        throw new RuntimeException('userinfo request failed: ' . $statusLine);
    }

    return json_decode($response, true);
}`;
  const refreshCode = `<?php
function refreshToken(string $refreshToken): array {
    $postFields = http_build_query([
        'grant_type' => 'refresh_token',
        'client_id' => 'your-client-id',
        'client_secret' => 'your-client-secret',
        'refresh_token' => $refreshToken,
    ]);

    $response = file_get_contents('${issuer}/oauth2/token', false, stream_context_create([
        'http' => [
            'method' => 'POST',
            'header' => "Content-Type: application/x-www-form-urlencoded\\r\\n",
            'content' => $postFields,
            'ignore_errors' => true,
        ],
    ]));
    $statusLine = $http_response_header[0] ?? '';
    if ($response === false || !str_contains($statusLine, ' 200 ')) {
        throw new RuntimeException('refresh failed: ' . $statusLine);
    }

    return json_decode($response, true);
}`;
  const introspectCode = `<?php
function introspectToken(string $accessToken): array {
    $response = file_get_contents('${issuer}/oauth2/introspect', false, stream_context_create([
        'http' => [
            'method' => 'POST',
            'header' =>
                "Authorization: Basic " . base64_encode('your-client-id:your-client-secret') . "\\r\\n" .
                "Content-Type: application/x-www-form-urlencoded\\r\\n",
            'content' => http_build_query(['token' => $accessToken]),
            'ignore_errors' => true,
        ],
    ]));
    $statusLine = $http_response_header[0] ?? '';
    if ($response === false || !str_contains($statusLine, ' 200 ')) {
        throw new RuntimeException('introspection failed: ' . $statusLine);
    }

    return json_decode($response, true);
}`;
  const revokeCode = `<?php
function revokeToken(string $token): void {
    $response = file_get_contents('${issuer}/oauth2/revoke', false, stream_context_create([
        'http' => [
            'method' => 'POST',
            'header' =>
                "Authorization: Basic " . base64_encode('your-client-id:your-client-secret') . "\\r\\n" .
                "Content-Type: application/x-www-form-urlencoded\\r\\n",
            'content' => http_build_query(['token' => $token]),
            'ignore_errors' => true,
        ],
    ]));
    $statusLine = $http_response_header[0] ?? '';
    if ($response === false || !str_contains($statusLine, ' 200 ') && !str_contains($statusLine, ' 204 ')) {
        throw new RuntimeException('revoke failed: ' . $statusLine);
    }
}`;
  const logoutCode = `<?php
$logoutUrl = '${issuer}/oauth2/logout?' . http_build_query([
    'id_token_hint' => $idToken,
    'post_logout_redirect_uri' => 'https://client.example.com/logout/callback',
]);`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) =>
    t(`docsExamples.notes.${item}`),
  );

  return {
    title: t("docsExamples.pages.php.title"),
    description: t("docsExamples.pages.php.desc"),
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
    language: "php",
  };
}

export function DeveloperDocsExamplesPHP() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getPHPExampleProps(t)} />;
}

