export const gatewayAuthEn = {
  overview: {
    heading: "Architecture & Platform vs. Organization Endpoints",
    p1: "ForwardAuth offloads JWT signature and expiration checks, real-time revocation validation (`ver` / `app_ver` against `auth_version`, `access_version`, and `app_epoch`), route policy authorization, and App Permission Center enforcement to MySSO at the reverse proxy layer.",
    p2: "Once verified, MySSO returns trusted `X-MySSO-*` identity and authorization headers to the proxy, which forwards them to upstream services. Business backends no longer need to embed OIDC verification logic or manage JWKS caches—simply restrict direct network access and trust the proxy-injected headers.",
    colLevel: "Verification Level",
    colEndpoint: "Verify Endpoint",
    colScope: "Policy Scope & Role Header Output",
    rowPlatformLevel: "Platform-level",
    rowPlatformDesc:
      "Evaluates platform-level gateway policies and outputs the user's platform role via `X-MySSO-Role` (e.g., `user`, `admin`).",
    rowOrgLevel: "Organization-level (Recommended)",
    rowOrgDesc:
      "Evaluates organization-scoped policies under `Gateway Policies`, validates organization membership and context, and outputs `X-MySSO-Platform-Role` together with `X-MySSO-Org-Roles`.",
    secretWarningTitle: "X-Gateway-Secret Fail-Closed Security",
    secretWarningDesc:
      "Generate and rotate your shared gateway secret (`gws_<base64url>`) under `Gateway Policies` -> `Gateway Policies & Security`. Verification is strictly fail-closed: if no secret is configured, verify returns `503 Service Unavailable`; if `X-Gateway-Secret` is missing or invalid, verify returns `401 Unauthorized` and enforces rate limiting at 20 failed attempts per minute per organization + IP (`429 Too Many Requests`).",
  },
  proxyMode: {
    heading: "proxy_mode & Incoming Proxy Headers",
    p1: "Different reverse proxies forward the original URI and HTTP method in different headers. Set `proxy_mode` under `Gateway Policies` -> `Gateway Policies & Security` to match your proxy.",
    colMode: "proxy_mode Value",
    colUriHeader: "Original URI Header (Required)",
    colMethodHeader: "Original Method Header (Optional)",
    colProxies: "Compatible Proxies",
    rowNginxMode: "nginx (default)",
    rowNginxUri: "`X-Original-URI` (returns `400` if missing)",
    rowNginxMethod: "`X-Original-Method` (defaults to current subrequest method)",
    rowNginxProxies: "Nginx `auth_request`, OpenResty, APISIX, Apache httpd (`mod_lua`)",
    rowTraefikMode: "traefik_caddy",
    rowTraefikUri: "`X-Forwarded-Uri` (returns `400` if missing)",
    rowTraefikMethod: "`X-Forwarded-Method` (defaults to current subrequest method)",
    rowTraefikProxies: "Traefik `ForwardAuth`, Caddy `forward_auth`, Envoy",
    headersTitle: "Verify Subrequest Headers",
    colHeader: "Header",
    colRequired: "Requirement",
    colDesc: "Purpose & Validation Behavior",
    requiredYes: "Required",
    requiredByMode: "Required per mode",
    requiredOptional: "Optional",
    hSecretDesc:
      "Shared secret (`gws_<base64url>`) authenticating the reverse proxy so external callers cannot probe the verify endpoint directly.",
    hAuthDesc:
      "Client `Bearer <access_token>` header; accepts both User Access Tokens and M2M `client_credentials` tokens.",
    hUriDesc:
      "Original client request URI (e.g., `/api/orders/export?page=1`). MySSO strips the query string and matches policies solely against the path; missing header returns `400 Bad Request`.",
    hMethodDesc:
      "Original client HTTP method (e.g., `GET`, `POST`, `PUT`, `DELETE`). Defaults to the HTTP method of the verify subrequest when omitted.",
    hostInfoTitle: "X-Forwarded-Host Is Not Used for Route Matching",
    hostInfoDesc:
      "MySSO does not read `X-Forwarded-Host`. Policy matching operates strictly on the normalized request path (with query string stripped) and HTTP method. If one proxy serves multiple hostnames, isolate policies using distinct organization verify URLs or path prefixes.",
  },
  configs: {
    heading: "Reverse Proxy Configuration Examples",
    p1: "All examples below target the organization-level verify endpoint. Replace `{orgId}` with your organization ID and `gws_replace_with_your_secret` with the secret generated in `Gateway Policies` -> `Gateway Policies & Security`.",
    nginxTitle: "Nginx (auth_request)",
    nginxNote:
      "Uses default `proxy_mode = nginx`. Always set `proxy_pass_request_body off` and `Content-Length \"\"`, and use `auth_request_set` to forward all `X-MySSO-*` headers to your upstream service.",
    nginxCodeTitle: "nginx.conf (auth_request)",
    traefikTitle: "Traefik (ForwardAuth Middleware YAML)",
    traefikNote:
      "Set `proxy_mode = traefik_caddy` in `Gateway Policies` -> `Gateway Policies & Security` first. Always set `trustForwardHeader: false` and never include `X-Gateway-Secret` in `authRequestHeaders` (so client-supplied `X-Gateway-Secret` headers are never trusted); inject the secret via a preceding `headers` middleware (`customRequestHeaders`) chained before `forwardAuth`.",
    traefikCodeTitle: "dynamic-mysso-auth.yaml",
    caddyTitle: "Caddy (forward_auth Caddyfile)",
    caddyNote:
      "Set `proxy_mode = traefik_caddy` first. Caddy automatically sends `X-Forwarded-Uri` and `X-Forwarded-Method`; add `header_up X-Gateway-Secret` and declare `copy_headers`.",
    caddyCodeTitle: "Caddyfile",
    apacheTitle: "Apache httpd (mod_lua + mod_proxy)",
    apacheNote:
      "Uses default `proxy_mode = nginx` (forwarding `X-Original-Method` and `X-Original-URI`). Requires `mod_proxy`, `mod_proxy_http`, `mod_headers`, and `mod_lua` (`luasec` for HTTPS or `luasocket` for HTTP). Always strip client-supplied `X-MySSO-*` headers with `RequestHeader unset` before running the Lua access checker.",
    apacheCodeTitle: "httpd-vhost.conf + /etc/apache2/mysso_auth.lua",
  },
  matching: {
    heading: "Route Matching Priority & 5-Step AND Evaluation",
    priorityTitle: "Route Path Matching Priority",
    p1: "When multiple policies exist in an organization, MySSO ranks candidates by match category and specificity score to pick a single winning rule:",
    colPriority: "Priority",
    colMatchType: "Match Type",
    colPattern: "Pattern Example",
    colScore: "Scoring Formula",
    colExplain: "Behavior",
    pHigh: "1 (Highest)",
    pMid: "2",
    pLow: "3",
    typeExact: "Exact path match",
    typePrefix: "Prefix wildcard (`/*`)",
    typeSegment: "Segment wildcard (`*`)",
    explainExact: "Matches the normalized path identically (case-insensitive); longer exact paths score higher.",
    explainPrefix:
      "Prefix match ending with `/*` (case-insensitive): `/api/orders/*` also matches `/api/orders` itself (without a trailing slash), and `/*` matches all paths; longer, more specific prefixes win.",
    explainSegment: "Matches single path segments with `*` (case-insensitive); more literal segments and longer patterns score higher.",
    tieBreakerBullets: {
      b1: "HTTP method tie-breaker: when two policies have the same path score, an exact HTTP method (e.g., `POST`) takes precedence over `ANY`.",
      b2: "No policy matched (`default_deny`): governed by `default_deny` in `Gateway Policies` -> `Gateway Policies & Security`. Default `default_deny = true` denies unmatched routes with `403 Forbidden`; `false` allows the request after basic JWT and revocation checks pass.",
      b3: "Malicious raw path protection (runs before `default_deny`): any raw path containing `\\x00`, `\\`, `;`, `%2f`, `%5c`, `%00`, `%2e`, `%3b`, invalid percent-encoding, or double-encoding is rejected immediately with `403 Forbidden` (`\"malformed request path\"`) before policy matching or `default_deny`.",
    },
    evalTitle: "5-Step AND Policy Evaluation Order",
    evalIntro:
      "Once a policy matches, all five checks run sequentially with logical AND; failing any step immediately returns `403 Forbidden`:",
    evalSteps: {
      s1: "`allowed_token_types`: verifies the token type is permitted (`any`, `user`, or `client_credentials`).",
      s2: "`required_audience`: exact match against the JWT `aud` claim (managed under `Gateway Policies` -> `API Resources (OpenAPI / M2M)`).",
      s3: "`scopes`: case-insensitive check requiring the token's granted scopes to include all scopes listed in the policy.",
      s4: "`claims`: case-sensitive check supporting only `key=value` (exact scalar or array-element membership match, e.g., `email_verified=true`, `org_roles=org_admin`, `org_groups=ops`, `app_roles=editor`) or `key` (non-empty existence check); regex, wildcards, negation, and nested dot paths are not supported.",
      s5: "`required_app_permissions`: performs a case-sensitive check against the user's real-time effective permissions in the App Permission Center.",
    },
    claimPitfallTitle: "Security Warning: Always Write email_verified=true for Boolean Claims",
    claimPitfallDesc:
      "An existence-only rule such as `email_verified` passes even when the token contains `email_verified: false` (because any non-nil boolean satisfies existence checks). Always write `email_verified=true` (`key=value`) for boolean claims. Also note case sensitivity: `scopes` are case-insensitive, while both `claims` and `required_app_permissions` are strictly case-sensitive.",
    isolationTitle: "Live-Injected Claims & Org / Platform Isolation",
    isolationBullets: {
      b1: "Live vs. token-bound claims: Organization verify refreshes `org_roles` live and resolves `app_roles` / `app_permissions` live for user tokens. In contrast, `org_groups` is NOT refreshed live and comes directly from the token's `groups` scope claims.",
      b2: "Organization verify isolation: `/api/orgs/{orgId}/gateway/verify` requires `app.OrgID == targetOrgID`; user tokens issued to platform-level apps are rejected with `403 Forbidden`.",
      b3: "Platform verify M2M isolation: `/api/gateway/verify` rejects M2M tokens issued to organization apps unless they target a platform-scoped API resource (`org_id == \"\"`).",
    },
  },
  response: {
    heading: "Response Headers, Truncation Fallback & Status Codes",
    headersTitle: "All 13 X-MySSO-* Response Headers",
    p1: "When verification succeeds with `200 OK`, MySSO injects the following headers based on the verify endpoint level (Platform vs. Organization) and token claims:",
    colHeader: "Response Header",
    colAvailability: "Endpoint Scope",
    colExample: "Example Value",
    colDescription: "Description",
    availBoth: "Platform & Org",
    availPlatform: "Platform only",
    availOrg: "Org only",
    headers: {
      userId: "Authenticated user's immutable `sub` UUID; for M2M (`client_credentials`) tokens, this header is `\"client:<client_id>\"` (not empty).",
      email: "User email address from the token claims.",
      role: "User's platform role (`user` / `admin`) returned by the Platform verify endpoint.",
      platformRole: "User's platform role returned by the Organization verify endpoint (replaces `X-MySSO-Role`).",
      orgRoles: "Comma-separated organization RBAC role codes returned by the Organization verify endpoint.",
      orgId: "Organization ID associated with the verified context or token.",
      clientId: "Calling application's `client_id` (from token `azp`).",
      scopes: "Space-delimited scopes granted on the token.",
      policyId: "Matched gateway policy ID (empty when passed via `default_deny = false`).",
      tokenUse: "Token type indicator: `user` or `client_credentials`.",
      appRoles: "Comma-separated App Permission Center role codes for the user in the calling app.",
      appPermissions: "Comma-separated effective permission codes for the user in the calling app.",
      appPermsTruncated:
        "Set to `true` whenever `X-MySSO-App-Roles` or `X-MySSO-App-Permissions` exceeds 2048 bytes and is omitted.",
    },
    spoofingTitle: "Header Spoofing Protection (Explicit Clearing of All 13 Headers)",
    spoofingDesc:
      "Before populating non-empty values on a `200 OK` response, MySSO explicitly sets all 13 `X-MySSO-*` response headers to empty string `\"\"`. This guarantees ForwardAuth proxies (Nginx, Traefik, Caddy) always overwrite any forged `X-MySSO-*` headers sent by untrusted clients.",
    truncationTitle: "2048-Byte Header Truncation Protection & Fallback",
    truncationDesc:
      "To prevent Nginx or proxy header buffer overflows (`502 Bad Gateway`), whenever `X-MySSO-App-Roles` or `X-MySSO-App-Permissions` exceeds `2048` bytes, MySSO omits the oversized header and sets `X-MySSO-App-Permissions-Truncated: true`. Upstream services must detect this flag and fall back to calling `GET /api/app/users/{userId}/permissions` (or `GET /api/app/permissions`) for the complete permission list.",
    jsonBodyTitle: "Verify JSON Response Bodies (200 OK & 403 Forbidden)",
    jsonBodyNote:
      "In addition to returning `X-MySSO-*` response headers, both `/api/gateway/verify` and `/api/orgs/{orgId}/gateway/verify` emit structured JSON payloads for diagnostics and audit logging (Organization verify includes `org_roles` in the `200 OK` body).",
    json200Title: "HTTP 200 OK JSON Body (Organization Verify)",
    json403Title: "HTTP 403 Forbidden JSON Body",
    statusTitle: "HTTP Status Codes & Recommended Gateway Actions",
    colStatus: "HTTP Status",
    colMeaning: "Meaning",
    colHandling: "Cause & Recommended Gateway Handling",
    status: {
      s200Meaning: "Allowed",
      s200Handling: "Token is valid and policy passed; copy `X-MySSO-*` headers and forward the request upstream.",
      s400Meaning: "Missing proxy URI header",
      s400Handling:
        "Required URI header for the configured `proxy_mode` (`X-Original-URI` or `X-Forwarded-Uri`) is missing; fix the proxy config.",
      s401Meaning: "Unauthenticated / invalid secret",
      s401Handling:
        "Missing or invalid `X-Gateway-Secret`, missing `Bearer` token, invalid JWT signature, or expired/revoked token; reject and prompt re-authentication.",
      s403Meaning: "Policy denied or malformed path",
      s403Handling:
        "Malformed raw path (`\"malformed request path\"`), token app does not belong to target org, unmatched route under `default_deny = true`, failed any of the 5 AND checks, or missing `required_app_permissions`; return `403` to the client.",
      s404Meaning: "Organization not found or disabled",
      s404Handling:
        "Organization verify only: the `{orgId}` in the verify URL does not exist or is disabled; verify the configured org ID and status.",
      s429Meaning: "Secret rate limit exceeded",
      s429Handling:
        "More than 20 invalid `X-Gateway-Secret` attempts/min for the org + IP; alert ops and verify proxy secret rotation.",
      s503Meaning: "Gateway secret unconfigured",
      s503Handling:
        "`X-Gateway-Secret` is not configured in `Gateway Policies` -> `Gateway Policies & Security` (fail-closed); initialize the secret before routing traffic.",
    },
  },
  operations: {
    heading: "Caching, Secret Rotation & Debugging Tools",
    cacheRotationTitle: "Cache TTLs & Gateway Secret Rotation",
    cacheRotationBullets: {
      b1: "In-memory cache TTLs: gateway policy and config cache TTL is `30s`; token auth snapshot cache TTL is `10s`. Updates to policies or config trigger immediate invalidation.",
      b2: "Manual secrets and rotation API: manually supplied `X-Gateway-Secret` values require at least `16` characters. Calling `POST /api/orgs/{orgId}/gateway-config/rotate-secret` (or `POST /api/admin/gateway-config/rotate-secret` for platform) generates a `gws_<43-char base64url>` secret.",
      b3: "Immediate invalidation and rate limit: secret rotation takes effect immediately with no grace period (the previous secret immediately fails with `401`), so coordinate proxy rollouts carefully. Rotation is rate-limited to `10 req / 10 min` per `(org, actor)`.",
    },
    toolingTitle: "Policy Simulator (Dry-Run) & Built-in Test Endpoint",
    toolingIntro:
      "Before rolling out new route rules, call `POST /api/orgs/{orgId}/gateway-policies/simulate` (or open the Policy Simulator in the console) with `{method, path, scopes, claims}` to dry-run evaluation without issuing a live JWT.",
    simulateCodeTitle: "POST /api/orgs/{orgId}/gateway-policies/simulate Example",
    protectedCalloutTitle: "Built-in Connectivity Test Endpoint: GET /api/gateway/protected",
    protectedCalloutDesc:
      "MySSO ships with a built-in `GET /api/gateway/protected` test endpoint requiring the `gateway.read` scope so you can quickly verify proxy ForwardAuth wiring, token validation, and `X-MySSO-*` header forwarding end to end.",
  },
};
