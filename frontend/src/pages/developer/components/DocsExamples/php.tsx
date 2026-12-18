import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getPHPExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `<?php
function base64UrlEncode(string $data): string {
    return rtrim(strtr(base64_encode($data), '+/', '-_'), '=');
}

$codeVerifier = base64UrlEncode(random_bytes(32));
$codeChallenge = base64UrlEncode(hash('sha256', $codeVerifier, true));
$state = base64UrlEncode(random_bytes(32));
$nonce = base64UrlEncode(random_bytes(32));

// Persist $state, $nonce, and $codeVerifier in server session (HttpOnly cookie / Redis)
// before redirecting the browser.

$params = http_build_query([
    'client_id' => 'your-client-id',
    'redirect_uri' => 'https://client.example.com/callback',
    'response_type' => 'code',
    'scope' => 'openid profile email',
    'state' => $state,
    'nonce' => $nonce,
    'code_challenge' => $codeChallenge,
    'code_challenge_method' => 'S256',
]);

echo '${issuer}/oauth2/authorize?' . $params;`;
  const callbackErrorCode = `<?php
function handleCallback(string $expectedState): void {
    $state = (string) ($_GET['state'] ?? '');
    if ($expectedState === '' || !hash_equals($expectedState, $state)) {
        http_response_code(400);
        exit('invalid state');
    }

    if (isset($_GET['error'])) {
        $error = (string) $_GET['error'];
        $description = (string) ($_GET['error_description'] ?? '');
        error_log("oidc callback rejected: {$error} {$description} state={$state}");

        if (in_array($error, ['login_required', 'consent_required', 'interaction_required'], true)) {
            // Returned on silent prompt=none checks; restart interactive login without prompt=none.
            header('Location: /login', true, 302);
            exit;
        }
        if ($error === 'access_denied') {
            // User canceled consent, lost group/app access, or is banned from the current app.
            http_response_code(403);
            exit('current account cannot complete authorization');
        }

        http_response_code(400);
        exit('authorization failed');
    }

    $code = (string) ($_GET['code'] ?? '');
    if ($code === '') {
        http_response_code(400);
        exit('missing authorization code');
    }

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

    $ch = curl_init('${issuer}/oauth2/token');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => $postFields,
        CURLOPT_HTTPHEADER => ['Content-Type: application/x-www-form-urlencoded'],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("token exchange failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const verifyIdTokenCode = `<?php
use Firebase\\JWT\\JWK;
use Firebase\\JWT\\JWT;

function verifyIdToken(string $idToken, string $expectedNonce): array {
    $ch = curl_init('${issuer}/.well-known/jwks.json');
    curl_setopt_array($ch, [
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $rawJwks = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);

    if ($rawJwks === false || $status !== 200) {
        throw new RuntimeException('failed to fetch JWKS: status=' . $status);
    }

    $jwks = json_decode($rawJwks, true, 512, JSON_THROW_ON_ERROR);
    $decoded = (array) JWT::decode($idToken, JWK::parseKeySet($jwks));

    if (($decoded['iss'] ?? '') !== '${issuer}') {
        throw new RuntimeException('invalid issuer');
    }
    $aud = $decoded['aud'] ?? '';
    $audValid = is_array($aud) ? in_array('your-client-id', $aud, true) : $aud === 'your-client-id';
    if (!$audValid) {
        throw new RuntimeException('invalid audience');
    }
    if ($expectedNonce === '' || !hash_equals($expectedNonce, (string) ($decoded['nonce'] ?? ''))) {
        throw new RuntimeException('invalid nonce');
    }

    return $decoded; // use $decoded['sub'] as the stable local binding key
}`;
  const userInfoCode = `<?php
function fetchUserInfo(string $accessToken): array {
    $ch = curl_init('${issuer}/oauth2/userinfo');
    curl_setopt_array($ch, [
        CURLOPT_HTTPHEADER => ["Authorization: Bearer {$accessToken}"],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("userinfo request failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const refreshCode = `<?php
function refreshToken(string $refreshToken): array {
    $postFields = http_build_query([
        'grant_type' => 'refresh_token',
        'client_id' => 'your-client-id',
        'client_secret' => 'your-client-secret',
        'refresh_token' => $refreshToken,
    ]);

    $ch = curl_init('${issuer}/oauth2/token');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => $postFields,
        CURLOPT_HTTPHEADER => ['Content-Type: application/x-www-form-urlencoded'],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("refresh failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const m2mCode = `<?php
// expires_in is 900 (15 minutes). Cache the M2M access_token in APCu/Redis
// and refresh it ~60 seconds before expiry instead of requesting a new token per call.
function fetchM2MToken(): array {
    $basic = base64_encode('your-client-id:your-client-secret');
    $postFields = http_build_query([
        'grant_type' => 'client_credentials',
        'audience' => 'https://api.example.com/orders',
        'scope' => 'orders:read',
    ]);

    $ch = curl_init('${issuer}/oauth2/token');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => $postFields,
        CURLOPT_HTTPHEADER => [
            "Authorization: Basic {$basic}",
            'Content-Type: application/x-www-form-urlencoded',
        ],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("m2m token request failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const appPermissionsCode = `<?php
// 1. User-context query: inspect the signed-in user's permissions in this app.
function fetchCurrentUserPermissions(string $userAccessToken): array {
    $ch = curl_init('${issuer}/api/app/permissions');
    curl_setopt_array($ch, [
        CURLOPT_HTTPHEADER => ["Authorization: Bearer {$userAccessToken}"],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("app permissions query failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}

// 2. Server-side / M2M query (also used as fallback when Gateway returns
// X-MySSO-App-Permissions-Truncated: true).
// Basic auth or X-Client-Id + X-Client-Secret headers are also supported.
function fetchUserPermissionsAsApp(string $m2mAccessToken, string $userId): array {
    $endpoint = '${issuer}/api/app/users/' . rawurlencode($userId) . '/permissions';
    $ch = curl_init($endpoint);
    curl_setopt_array($ch, [
        CURLOPT_HTTPHEADER => ["Authorization: Bearer {$m2mAccessToken}"],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("app user permissions query failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const introspectCode = `<?php
function introspectToken(string $accessToken): array {
    $basic = base64_encode('your-client-id:your-client-secret');
    $ch = curl_init('${issuer}/api/gateway/introspect');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => http_build_query(['token' => $accessToken]),
        CURLOPT_HTTPHEADER => [
            "Authorization: Basic {$basic}",
            'Content-Type: application/x-www-form-urlencoded',
        ],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || $status !== 200) {
        throw new RuntimeException("introspection failed: status={$status} {$error}");
    }

    return json_decode($response, true, 512, JSON_THROW_ON_ERROR);
}`;
  const revokeCode = `<?php
function revokeToken(string $token): void {
    $basic = base64_encode('your-client-id:your-client-secret');
    $ch = curl_init('${issuer}/oauth2/revoke');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => http_build_query(['token' => $token]),
        CURLOPT_HTTPHEADER => [
            "Authorization: Basic {$basic}",
            'Content-Type: application/x-www-form-urlencoded',
        ],
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 10,
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    if ($response === false || ($status !== 200 && $status !== 204)) {
        throw new RuntimeException("revoke failed: status={$status} {$error}");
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
    m2mCode,
    appPermissionsCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "php",
  };
}
