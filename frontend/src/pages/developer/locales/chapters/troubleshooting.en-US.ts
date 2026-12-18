export const troubleshootingEn = {
  rateLimitsHeading: "Endpoint Rate Limits & Backoff Guidelines",
  rateLimitsIntro:
    "To protect authentication availability and prevent secret brute-force attacks, MySSO enforces tiered rate limits backed by `runtimekv` (in-memory by default; distributed automatically when Redis is enabled). Standard limits return HTTP `429 Too Many Requests`, whereas confidential client secret failure lockouts return HTTP `401`.",
  rateColEndpoint: "Endpoint / Rule",
  rateColDimension: "Limit Dimension",
  rateColLimit: "Default Threshold",
  rateColBehavior: "Exceeded Behavior",
  rateRow1Endpoint: "POST /oauth2/token",
  rateRow1Dimension: "Per IP; per `(IP + client_id)` (for registered clients)",
  rateRow1Limit: "`120 req/min` per IP; `60 req/min` per `(IP + client_id)`",
  rateRow1Behavior: "HTTP `429` with `Retry-After` header (seconds)",
  rateRow2Endpoint: "POST /oauth2/revoke",
  rateRow2Dimension: "Per IP",
  rateRow2Limit: "`120 req/min`",
  rateRow2Behavior: "HTTP `429`",
  rateRow3Endpoint: "POST /api/gateway/introspect",
  rateRow3Dimension: "Per IP",
  rateRow3Limit: "`240 req/min`",
  rateRow3Behavior: "HTTP `429`",
  rateRow4Endpoint: "GET /api/app/permissions",
  rateRow4Dimension: "Per IP",
  rateRow4Limit: "`120 req/min`",
  rateRow4Behavior: "HTTP `429` with `Retry-After` header AND JSON `retry_after_seconds`",
  rateRow5Endpoint: "GET /api/app/users/{userId}/permissions",
  rateRow5Dimension: "Per IP",
  rateRow5Limit: "`240 req/min`",
  rateRow5Behavior: "HTTP `429` with `Retry-After` header AND JSON `retry_after_seconds`",
  rateRow6Endpoint: "Gateway Verify invalid `X-Gateway-Secret`",
  rateRow6Dimension: "Per `(org + IP)`",
  rateRow6Limit: "`20 bad attempts/min`",
  rateRow6Behavior: "HTTP `429`",
  rateRow7Endpoint: "Gateway Secret rotation",
  rateRow7Dimension: "Per `(org, actor)`",
  rateRow7Limit: "`10 req / 10 min`",
  rateRow7Behavior: "HTTP `429`",
  rateRow8Endpoint:
    "Confidential client secret failure lockout (`client_credentials`, `/oauth2/revoke`, `/api/gateway/introspect`, `/api/app/users/{userId}/permissions`)",
  rateRow8Dimension: "Per `(IP + client_id)` / `client_id` / `IP` (does NOT apply to `authorization_code` or `refresh_token`)",
  rateRow8Limit:
    "Within `15 min`: `8` failures per `(IP + client_id)`, `16` per `client_id`, `40` per `IP`",
  rateRow8Behavior: "Temporary lockout returning HTTP `401` (`{\"error\": \"invalid client credentials\"}`), NOT `429`",
  rateTipTitle: "Backoff & Local Caching Best Practices",
  rateTipDesc:
    "Always honor `Retry-After` (plus JSON `retry_after_seconds` on `/api/app/*`) with jittered backoff when handling `429`. If `client_credentials` or introspection persistently returns `401 invalid client credentials`, check whether the 15-minute secret lockout was triggered. Cache M2M Access Tokens locally until near `expires_in` and cache JWKS keys—never call `/oauth2/token` or `/.well-known/jwks.json` per user request.",

  formatsHeading: "Error Response Formats: Redirect vs. JSON",
  formatsIntro:
    "MySSO delivers errors differently for silent browser authorization versus back-channel API requests. Handle both formats cleanly in your callback handler and server HTTP client:",
  formatsBullets: [
    "`GET /oauth2/authorize` redirect errors (`prompt=none` only): Redirecting to `redirect_uri?error=...&error_description=...&state=...` occurs ONLY when `prompt=none` is requested and both `client_id` and `redirect_uri` are valid. Interactive authorization errors (as well as invalid/unregistered `client_id` or `redirect_uri` requests) are displayed directly on `{FrontendBase}/authorize` without redirecting.",
    "Back-channel JSON errors (uniform across `/oauth2/*` and `/api/*`): Always return a single-field `{\"error\": \"...\"}` object (NO `error_description` field) alongside standard HTTP status codes (`400`, `401`, `403`, `404`, `405`, `429`, `503`); `/api/app/*` `429` responses also include `retry_after_seconds`.",
  ],
  formatsRedirectCodeTitle: "1. prompt=none Silent Authorization Redirect Error Example",
  formatsJsonCodeTitle: "2. Uniform /oauth2/* & /api/* JSON Error Examples (error field only)",

  codesHeading: "Common Error Codes & Troubleshooting Guide",
  codesIntro:
    "The matrix below covers the 16 most common real backend errors and HTTP status codes across OIDC login, token rotation, M2M OpenAPI, Single Logout, Gateway ForwardAuth, and App Permission Center endpoints.",
  codesColCode: "Real Error / Status",
  codesColDelivery: "Delivery",
  codesColCause: "Root Cause",
  codesColFix: "Resolution",
  codesDelivery401Basic: "JSON (`401` + `WWW-Authenticate: Basic`)",
  codesDelivery400: "JSON (`400`)",
  codesDelivery400OrPromptNone: "JSON (`400`) / `prompt=none` Redirect",
  codesDeliveryPromptNoneOr400: "`prompt=none` Redirect / JSON (`400`)",
  codesDeliveryPromptNone: "`prompt=none` Redirect",
  codesDeliveryLogout: "JSON (`400`) / HTTP `403` / `405`",
  codesDeliveryGateway: "HTTP `503` / `401` / `400` / `403` / `404`",
  codesDelivery401Or404: "HTTP `401` / `404`",
  codesDelivery403Or401: "HTTP `403` / `401`",
  codesDelivery429: "HTTP `429`",
  codesDelivery503: "JSON (`503`)",

  codesRow1Cause:
    "On `client_credentials`, `/oauth2/revoke`, `/api/gateway/introspect`, or `/api/app/users/{userId}/permissions`: wrong `client_secret`, 15-minute failure lockout (8/16/40), or unapproved/disabled app.",
  codesRow1Fix:
    "Verify app status is `approved`; ensure all backend instances use the latest rotated `client_secret` and stop stale instances from triggering the 15-minute `401` lockout.",
  codesRow2Cause:
    "On `authorization_code` or `refresh_token`: target app status is not `approved` (`pending_review`, `disabled`, or `rejected`).",
  codesRow2Fix:
    "Check the app's status and rejection reason in `Applications`; if reverted after a sensitive edit, wait for platform admin re-approval.",
  codesRow3Cause:
    "Invalid, expired (>5 min), or reused authorization code, `redirect_uri` mismatch, or PKCE `code_verifier` mismatch.",
  codesRow3Fix:
    "Exchange each auth code only once with an exact-matching `redirect_uri` and pass the exact session-bound PKCE `code_verifier`.",
  codesRow4Cause:
    "Replayed rotated Refresh Token (`refresh token reuse detected`, triggering full revocation), revoked by policy/ACL/`AccessEpoch` change, or naturally expired.",
  codesRow4Fix:
    "Serialize/single-flight concurrent refreshes per user and atomically persist the new Refresh Token; prompt re-login once revoked or expired.",
  codesRow5Cause:
    "Requested scope is not enabled on the app, or outside `app.scopes ∩ apiResource.scopes` for an M2M request.",
  codesRow5Fix:
    "Verify intersecting scopes in `Applications` and the target API Resource, and request only the required least-privilege scopes.",
  codesRow6Cause:
    "Requested `grant_type` (`authorization_code`, `refresh_token`, or `client_credentials`) is not enabled on the app (returns `400` only, NOT `403`).",
  codesRow6Fix:
    "Enable the required `grant_type` in `Applications` → target app settings (note: editing `grant_types` on an approved app triggers re-review and token revocation).",
  codesRow7Cause:
    "M2M `audience` is not listed in the app's `allowed_audiences`, or the target API Resource is disabled.",
  codesRow7Fix:
    "Verify the API Resource is enabled and add its identifier to `allowed_audiences` in `Applications`.",
  codesRow8Cause:
    "Org disabled, member inactive, org `require_mfa` unmet, single-user `Deny` ACL or legacy ban, or user outside `access_scope` / `Custom Groups`.",
  codesRow8Fix:
    "Inspect the 5-layer evaluation chain across `Organization Settings`, `Members & Invitations`, `Applications` (User Access Control & `access_scope`), and `Custom Groups`. Note: runtime OIDC deny events are recorded in Platform Audit Logs (Platform Admin only), not Org `Audit & Access Logs`.",
  codesRow9Cause:
    "Silent `prompt=none` check failed due to no active session, `max_age` exceeded (`login_required`), or missing consent (`consent_required`). MySSO never returns `interaction_required`.",
  codesRow9Fix:
    "Handle as an expected silent-check outcome by initiating a standard interactive authorization redirect without `prompt=none`.",
  codesRow10Cause:
    "`acr_values_not_satisfied`, missing `openid`, malformed `max_age`, invalid `prompt` combination, or unregistered `redirect_uri` (unregistered `redirect_uri` shows an error on `{FrontendBase}/authorize` rather than redirecting).",
  codesRow10Fix:
    "Validate authorize query parameters and confirm `redirect_uri` exact-matches a registered entry in `Applications` (including scheme, port, and trailing slash).",
  codesRow11Cause:
    "On `/oauth2/logout`: `400 invalid id_token_hint` when `id_token_hint` is expired (>15m), invalid, or mismatches `client_id` (or `post_logout_redirect_uri` sent without either); `403` on cross-site `POST /oauth2/logout`; `405` on `GET /oauth2/logout` without a valid session cookie or `id_token_hint`.",
  codesRow11Fix:
    "Third-party apps must use `GET /oauth2/logout`; refresh `id_token` alongside token rotation or omit expired `id_token_hint` and pass `client_id`; skip calling `/oauth2/logout` when already unauthenticated.",
  codesRow12Cause:
    "Gateway Verify errors: `503` unconfigured `X-Gateway-Secret`; `401` wrong secret, invalid/revoked token, or org `require_mfa` unmet; `400` missing `X-Original-URI`/`X-Forwarded-Uri`; `403` `default_deny`, missing `required_app_permissions`/claims/scopes, or `malformed request path`; `404` `organization not found or disabled`.",
  codesRow12Fix:
    "Check `X-Gateway-Secret`, `proxy_mode`, route prefixes, and permission/claim rules in `Gateway Policies`; confirm the org is active and proxy forwards normalized URIs; inspect reverse proxy logs for status codes (Gateway Verify does not write audit logs).",
  codesRow13Cause:
    "`/oauth2/userinfo` returns `401` with an M2M token (`client_credentials`) or invalid user token, and `404` for non-`GET` HTTP methods.",
  codesRow13Fix:
    "`/oauth2/userinfo` requires a user Access Token and `GET` method only; do not call UserInfo with M2M tokens.",
  codesRow14Cause:
    "Calling user-context `GET /api/app/permissions` with an M2M token returns `403` for platform M2M tokens and `401` for org M2M tokens targeting an org API resource.",
  codesRow14Fix:
    "For M2M server-side permission lookups, call `GET /api/app/users/{userId}/permissions` instead.",
  codesRow15Cause:
    "Endpoint rate limit exceeded on `/oauth2/token`, `/api/app/*`, Gateway Verify invalid secret, or Gateway Secret rotation (note: `client_secret` failure lockout returns `401`, not `429`).",
  codesRow15Fix:
    "Respect `Retry-After` (and `retry_after_seconds` on `/api/app/*`) with jittered backoff; verify M2M tokens and JWKS keys are cached locally.",
  codesRow16Cause: "The target MySSO backend instance has not completed initial installation.",
  codesRow16Fix: "Verify the target MySSO origin or ask your operations team to complete the installation wizard.",

  checklistHeading: "Pre-Launch End-to-End Checklist",
  checklistIntro:
    "Verify all 10 production readiness items below before switching live traffic to prevent callback mismatches, logout 400 errors, concurrent refresh revocations, M2M failures, or unexpected review reversions.",
  checklistColCategory: "Area",
  checklistColItem: "Check Item",
  checklistColCriteria: "Production Acceptance Criteria",
  checklistRow1Cat: "Callback & Logout URIs",
  checklistRow1Item: "HTTPS Exact Registration & Order Stability",
  checklistRow1Criteria:
    "Production HTTPS exact `redirect_uri`, `post_logout_redirect_uri`, and `frontchannel_logout_uri` are registered in `Applications`, `localhost`/staging URLs are removed, and URI array ordering is kept stable on approved apps (reordering triggers re-review and revocation).",
  checklistRow2Cat: "CSRF & PKCE",
  checklistRow2Item: "`state`, `nonce` & PKCE `S256`",
  checklistRow2Criteria:
    "Fresh random `state`, `nonce`, and PKCE `S256` values are generated per login request and strictly verified against session state on callback.",
  checklistRow3Cat: "JWKS & Key Rotation",
  checklistRow3Item: "Dynamic JWKS Verification",
  checklistRow3Criteria:
    "`id_token` RS256 signature, `iss`, `aud`, `exp`, and `nonce` are verified via JWKS with automatic `kid` refresh (ready for zero-downtime key rotation via `OIDC_ADDITIONAL_VERIFY_KEY_IDS`).",
  checklistRow4Cat: "User Primary Key",
  checklistRow4Item: "Key Accounts by `sub`",
  checklistRow4Criteria:
    "Local user records are keyed by immutable `sub` rather than mutable `email` or `name` fields.",
  checklistRow5Cat: "Secret Security & M2M",
  checklistRow5Item: "KMS Hosting, Rotation & Explicit `scope`",
  checklistRow5Criteria:
    "`client_secret` is stored exclusively in a backend secret manager / KMS and secret rotation has been rehearsed (noting it invalidates active Access Tokens); M2M `client_credentials` calls request least-privilege scopes and cache tokens locally.",
  checklistRow6Cat: "Refresh Concurrency",
  checklistRow6Item: "Safe Atomic Refresh Rotation",
  checklistRow6Criteria:
    "Rotated `refresh_token` values (and refreshed `id_token` values) are persisted atomically, and concurrent refreshes per user are locked/single-flighted to prevent false reuse revocation.",
  checklistRow7Cat: "Single Logout",
  checklistRow7Item: "15m `id_token_hint` Handling & Front-Channel",
  checklistRow7Criteria:
    "Logout handles the 15-minute `id_token_hint` TTL safely (pass the latest unexpired `id_token`, or omit `id_token_hint` and pass `client_id` to avoid `400 invalid id_token_hint`); Front-Channel receiver allows MySSO Frontend Origin in `CSP frame-ancestors` (no `X-Frame-Options` conflict) and responds within 1s.",
  checklistRow8Cat: "Gateway ForwardAuth",
  checklistRow8Item: "Proxy Mode, `email_verified` & Truncation Fallback",
  checklistRow8Criteria:
    "`proxy_mode` matches Nginx vs. Traefik/Caddy, `X-Gateway-Secret` is secured, gateway claim rules for email-trusted routes require `email_verified=true`, and `X-MySSO-App-Permissions-Truncated` fallback lookup is implemented.",
  checklistRow9Cat: "Error Branches",
  checklistRow9Item: "Access Control & Revocation Paths",
  checklistRow9Criteria:
    "`access_denied`, `login_required`, `401` token revocation re-login, and `429` `Retry-After` handling are tested; HTTP clients parse single-field `{\"error\": \"...\"}` JSON cleanly without blank screens or redirect loops.",
  checklistRow10Cat: "Review Governance",
  checklistRow10Item: "Approved Status & Change Control",
  checklistRow10Criteria:
    "App status is `approved`, and the team knows sensitive edits (including reordering `redirect_uris`/`post_logout_redirect_uris` or enabling `allow_get_session_logout`) revert to `pending_review` and revoke tokens, while tightening `access_scope`/editing groups also revokes tokens—schedule edits in maintenance windows.",
  checklistTipTitle: "Canary Rollout & Observability Boundaries",
  checklistTipDesc:
    "During staging sign-off and production canary rollout, monitor the right log channel for each layer: Organization `Audit & Access Logs` for org management changes, Platform Audit Logs (with Platform Admin support) for runtime OIDC authorize/token/refresh events, and reverse proxy / service access logs for Gateway Verify and API `401`/`403`/`429` spikes before ramping to 100% traffic.",
};
