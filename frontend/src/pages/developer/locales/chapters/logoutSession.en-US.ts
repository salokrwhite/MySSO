export const logoutSessionEn = {
  modelHeading: "Choosing a Logout Endpoint: /oauth2/logout vs /api/auth/logout",
  modelIntro:
    "MySSO exposes two logout endpoints for different scenarios: OIDC browser Single Logout and same-site AJAX sign-out. Choose the endpoint based on whether downstream applications must be notified and whether a browser redirect is expected.",
  modelColEndpoint: "Endpoint & Method",
  modelColMode: "Invocation & Authentication",
  modelColScope: "Invalidation Scope & Side Effects",
  modelColScenario: "Recommended Use Case",
  modelRowOidcEndpoint: "GET / POST /oauth2/logout",
  modelRowOidcMode:
    "Top-level browser navigation (third-party apps MUST use `GET`; `POST` is restricted to same-origin pages), using the browser `mysso_session` cookie and optional `id_token_hint` / `client_id`.",
  modelRowOidcScope:
    "Terminates the active MySSO browser session, revokes Refresh Tokens ONLY for the first-party portal and the initiating `client_id` (preserving offline Refresh Tokens of other third-party apps), loads hidden Front-Channel Logout `iframe` URLs for authorized clients, and redirects to `post_logout_redirect_uri`.",
  modelRowOidcScenario:
    "Standard Single Logout (SLO) for all third-party applications and organization workspace apps.",
  modelRowApiEndpoint: "POST /api/auth/logout",
  modelRowApiMode:
    "Same-site AJAX / `fetch` request carrying the `mysso_session` cookie, returning a JSON response.",
  modelRowApiScope:
    "Invalidates the MySSO browser session only. Does NOT trigger Front-Channel Logout `iframe` notifications and does NOT redirect.",
  modelRowApiScenario:
    "Internal MySSO first-party UI logout only; do not use for third-party application Single Logout.",
  modelSameOriginTitle: "Cross-Site POST /oauth2/logout Is Blocked",
  modelSameOriginDesc:
    "`POST /oauth2/logout` enforces strict same-origin validation (`Origin` or `Referer` must match MySSO `FrontendBase` or `PublicBase`). Cross-site POST requests from third-party apps receive `403 Forbidden`. Third-party sites MUST initiate logout via browser redirect to `GET /oauth2/logout`.",

  matrixHeading: "/oauth2/logout Parameters & Silent-Logout Decision Matrix",
  matrixIntro:
    "To prevent Logout CSRF attacks (where an untrusted site forces a user offline via an image tag or hidden navigation), `GET /oauth2/logout` verifies either `id_token_hint` or origin/consent criteria before terminating the session. If checks pass, logout proceeds immediately; otherwise MySSO redirects to the confirmation page (`{FrontendBase}/logout-complete?confirm_tx=...`).",
  matrixParamsSubHeading: "Query / Form Parameters",
  matrixParamColName: "Parameter",
  matrixParamColRequired: "Required",
  matrixParamColDesc: "Description & Constraints",
  matrixParamRequiredNo: "Optional (Recommended if Unexpired)",
  matrixParamRequiredOptional: "Optional",
  matrixParamIdTokenDesc:
    "An `id_token` issued during sign-in or the latest token refresh. MySSO verifies its RS256 signature AND strictly validates `exp` (default 15-minute TTL). Passing an expired `id_token` fails immediately with `400 {\"error\": \"invalid id_token_hint\"}` (it does NOT fall back to the confirmation page!). If `client_id` is also sent, it must match the token's client or `/oauth2/logout` returns `400`.",
  matrixParamClientIdDesc:
    "The initiating application's `Client ID`. When the `id_token` is expired or not retained, omit `id_token_hint` and pass `client_id` so MySSO resolves the app and cleanly falls back to `allow_get_session_logout` or the confirmation page. Sending `post_logout_redirect_uri` without either `id_token_hint` or `client_id` returns `400`; sending both when they disagree also returns `400`.",
  matrixParamRedirectDesc:
    "Final browser destination after logout completes. Must exact-match a registered `post_logout_redirect_uri`; if `post_logout_redirect_uris` is empty on the app, MySSO validates against `redirect_uris`. When omitted and the app is resolved, defaults to the first registered `post_logout_redirect_uri`.",
  matrixParamStateDesc:
    "Opaque client-defined value echoed back verbatim when redirecting to `post_logout_redirect_uri`.",

  matrixRulesSubHeading: "GET /oauth2/logout Decision Matrix",
  matrixColCase: "Request Condition",
  matrixColResult: "Outcome",
  matrixColReason: "Security Rationale & Exact Behavior",
  matrixRow1Case:
    "Valid, unexpired `id_token_hint` provided (valid RS256 signature, within 15m `exp`, matches `client_id` if sent, AND `sub` matches the current browser session user)",
  matrixRow1Result: "Direct Logout (No Confirmation)",
  matrixRow1Reason:
    "Cryptographically proves the logout was initiated by an authorized client for the active user; terminates session, fires Front-Channel iframes, and redirects to `post_logout_redirect_uri`.",
  matrixRow2Case:
    "`id_token_hint` provided, but expired (>15m `exp`), invalid signature, malformed, or conflicts with `client_id`",
  matrixRow2Result: "HTTP `400` Error (No Confirmation Fallback)",
  matrixRow2Reason:
    "Returns `400 {\"error\": \"invalid id_token_hint\"}` directly without redirecting to the confirmation page. Never send an expired `id_token_hint`.",
  matrixRow3Case:
    "Valid, unexpired `id_token_hint`, but `sub` does NOT match the current browser session user",
  matrixRow3Result: "Silently Skip Invalidation & Redirect",
  matrixRow3Reason:
    "Does NOT return `400` and does NOT show the confirmation page; keeps the active browser user's `mysso_session` intact while still redirecting to `post_logout_redirect_uri` (with `state` if given) to block cross-user Logout CSRF.",
  matrixRow4Case:
    "No `id_token_hint`, valid browser session cookie, AND app has `allow_get_session_logout = true`, AND browser `Referer` origin matches a registered URI origin of the app, AND user has an active (non-revoked) Consent for that app, AND client match is unique",
  matrixRow4Result: "Direct Logout (No Confirmation)",
  matrixRow4Reason:
    "Controlled fallback when `id_token_hint` is omitted (e.g., passing `client_id` after token expiry or legacy apps), requiring unambiguous origin, app ownership, and active consent.",
  matrixRow5Case:
    "No `id_token_hint`, valid browser session cookie, AND any condition above is unmet (e.g., `allow_get_session_logout = false`, missing/mismatched `Referer`, revoked consent, or multiple clients sharing the same origin)",
  matrixRow5Result: "Redirect to Confirmation Page",
  matrixRow5Reason:
    "Redirects to `{FrontendBase}/logout-complete?confirm_tx=...` (`confirm_tx` TTL 2 minutes, one-time use) so the user explicitly confirms logout on MySSO.",
  matrixRow6Case:
    "`GET /oauth2/logout` with NO `id_token_hint` AND NO valid `mysso_session` browser cookie",
  matrixRow6Result: "HTTP `405 Method Not Allowed`",
  matrixRow6Reason:
    "Without either a valid session cookie or an `id_token_hint`, MySSO rejects stateless `GET` logout with `405`.",

  matrixCodeTitle: "Constructing GET /oauth2/logout URLs (Two Recommended Patterns)",
  matrixTipTitle: "Important: Handle the 15-Minute id_token_hint TTL to Avoid 400 Errors",
  matrixTipDesc:
    "`/oauth2/logout` strictly validates `id_token_hint` expiration (`exp`, default 15 minutes) and returns `400 {\"error\": \"invalid id_token_hint\"}` on expired tokens instead of falling back to the confirmation page. Use one of two strategies: (1) persist the fresh 15-minute `id_token` returned on every Refresh Token rotation and pass `id_token_hint` only while unexpired; or (2) omit `id_token_hint` and pass `client_id` so MySSO cleanly falls back to `allow_get_session_logout` or the confirmation page.",

  frontchannelHeading: "Front-Channel Logout Bridge Timing & Receiver Requirements",
  frontchannelIntro:
    "Redirecting to `post_logout_redirect_uri` only reaches the single application that initiated logout. MySSO uses OIDC Front-Channel Logout on its frontend bridge page (`{FrontendBase}/logout-complete?logout_tx=...`) to load hidden `iframe` endpoints for all authorized apps within the user's browser session so every app clears its local session cookie.",
  frontchannelCompareBullets: [
    "`post_logout_redirect_uri`: The final top-level browser landing page visited after MySSO completes Single Logout (typically your app's home or sign-in page).",
    "`frontchannel_logout_uri`: A hidden `iframe` endpoint loaded concurrently by MySSO's frontend bridge page during logout so each signed-in application clears its own local session.",
    "Bridge transactions & wait timer: Confirmation transaction `confirm_tx` has a 2-minute TTL (one-time use); logout bridge transaction `logout_tx` has a 60-second TTL (one-time use). Hidden iframes load concurrently in unordered map order with `referrerPolicy=\"no-referrer\"`, and the page waits on a fixed `1200ms` timer before redirecting the top-level window.",
    "Same-origin registration rule: When configuring `frontchannel_logout_uri` under `Applications`, its origin (`scheme + host + port`) must match at least one registered `redirect_uri` or `post_logout_redirect_uri` of that app.",
    "Notification request format: MySSO loads `GET <frontchannel_logout_uri>?iss=<Issuer>&client_id=<ClientID>` inside the iframe. Note that `frontchannel_logout_session_supported` is `false` in Discovery metadata, so `sid` is not sent.",
  ],
  frontchannelChecklistSubHeading: "Mandatory Receiver Checklist",
  frontchannelChecklist: [
    "Validate query parameters: Verify `iss` equals the expected MySSO Issuer and `client_id` equals your application's `Client ID` before clearing local state.",
    "Allow iframe embedding from MySSO Frontend Origin: Do NOT send `X-Frame-Options: DENY` or `SAMEORIGIN`. Set `Content-Security-Policy: frame-ancestors 'self' <MySSO Frontend Origin>`. If MySSO frontend and backend use separate origins, specify the Frontend Origin (`FrontendBase`) where `/logout-complete` renders—not the backend API origin.",
    "Cross-site cookie settings: Because the iframe renders under MySSO's frontend origin, your local session cookie must include `SameSite=None; Secure` if the receiver relies on cookies inside the iframe. Where browsers block third-party cookies, rely on short Access Token TTL (15 min) + Refresh Token rotation or ForwardAuth.",
    "Lightweight, idempotent & respond within 1s: Because the bridge redirects after a fixed `1200ms` timer, keep the receiver lightweight (avoid slow DB/RPC calls), clear the local session immediately, and return `200 OK` with `Cache-Control: no-store`.",
  ],
  frontchannelCodeTitle: "Front-Channel Logout Request & Recommended Response Headers",

  invalidationHeading: "Server-Side Session Properties, Invalidation Scope & Forced Sign-Out",
  invalidationIntro:
    "The MySSO browser SSO session is maintained by the `mysso_session` cookie (`HttpOnly`, `SameSite=Lax`, auto `Secure` over HTTPS, browser session cookie; database session default TTL is 24h, configurable 1–720h, with optional idle timeout and max concurrent sessions). Different logout and administrative actions invalidate sessions and tokens at different scopes:",
  invalidationColTrigger: "Trigger Event",
  invalidationColActions: "Server-Side Invalidation & Version Increment",
  invalidationColImpact: "Impact on Downstream Applications",
  invalidationRow1Trigger: "User Single Logout (`/oauth2/logout`)",
  invalidationRow1Actions:
    "Deletes the active MySSO browser session; revokes Refresh Tokens ONLY for the first-party portal and the initiating `client_id` (preserving offline Refresh Tokens of other third-party apps); triggers Front-Channel Logout iframes.",
  invalidationRow1Impact:
    "Silent browser re-login is blocked; Refresh Tokens for the portal and initiating client fail immediately; other third-party apps clear browser sessions via Front-Channel while their offline Refresh Tokens remain valid unless revoked separately or via global forced sign-out.",
  invalidationRow2Trigger: "App-Level Ban / Deny ACL / Consent Revocation",
  invalidationRow2Actions:
    "Increments user+app `access_version` and revokes all Refresh Tokens for that user on the target app.",
  invalidationRow2Impact:
    "Refresh attempts fail immediately; Access Tokens validated via ForwardAuth or `/api/gateway/introspect` immediately report inactive (`active: false` / `401`).",
  invalidationRow3Trigger: "Admin Forced Sign-Out / Account Disabled / Credential Reset",
  invalidationRow3Actions:
    "Deletes all SSO browser sessions for the user, revokes all Refresh Tokens across all apps, and increments the user's global `auth_version`.",
  invalidationRow3Impact:
    "Token refresh fails across every application (including background offline refresh jobs); previously issued Access Tokens immediately fail introspection and gateway verification, requiring full re-authentication.",
  invalidationAdviceTitle: "Adopt Short Access Tokens (15 min) + Rotation or Gateway Verification",
  invalidationAdviceDesc:
    "Long-lived local session cookies cannot observe `auth_version` or `access_version` changes on MySSO. Keep Access Tokens at the default 15-minute TTL with Refresh Token rotation—or front services with MySSO ForwardAuth / `POST /api/gateway/introspect`—so forced sign-outs and app bans take effect immediately.",
};
