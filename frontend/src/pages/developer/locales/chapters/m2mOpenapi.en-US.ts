export const m2mOpenapiEn = {
  overview: {
    heading: "Use Cases & Core Concepts",
    paragraphs: [
      "OAuth 2.0 Client Credentials (`grant_type=client_credentials`, also known as Machine-to-Machine / M2M) authenticates backend services, scheduled jobs, and OpenAPI consumers directly without an end-user session.",
      "In MySSO, M2M authorization combines two primary entities:",
    ],
    conceptCols: {
      concept: "Core Concept",
      desc: "Responsibility & Model",
    },
    concepts: {
      apiResource: {
        name: "API Resource",
        desc: "Represents a protected backend service, defining a globally unique `identifier` (used as token `aud`), a display name, and the list of scopes declared by that resource.",
      },
      clientApp: {
        name: "Client Application",
        desc: "Represents the calling service or OpenAPI client. It must enable `client_credentials` in `grant_types`, bind target API resources in `allowed_audiences`, and select permitted scopes.",
      },
      m2mToken: {
        name: "M2M Access Token",
        desc: "An RS256 JWT issued by `POST /oauth2/token` containing `sub: \"client:<client_id>\"`, `token_use: \"client_credentials\"`, `aud`, `scope`, and `app_epoch`.",
      },
    },
    pureM2MTitle: "Pure M2M apps do not need `redirect_uris` or `openid`",
    pureM2MDesc:
      "When an application only enables `client_credentials` (no interactive browser login), you do not need to register `redirect_uris` or enable the `openid` scope.",
  },
  setup: {
    heading: "Console Setup Steps",
    intro: "Complete the following 3 steps in the Organization Workspace to configure an API Resource and authorize a calling application:",
    steps: [
      "Open `网关策略` in the Organization Workspace, switch to the `API 资源 (OpenAPI / M2M)` tab, and create an API Resource with a unique `identifier` (for example `https://api.example.com/orders`), display name, and allowed scopes (for example `orders:read`, `orders:write`). Ensure the resource status is enabled.",
      "Open `应用接入` and create or edit the calling application: enable `client_credentials` under `grant_types`, bind the target API Resource in `allowed_audiences`, and select the scopes this client is permitted to request.",
      "If organization app approval is required, wait for administrator approval, then save `client_id` and `client_secret` (shown only once in plain text) into your backend secret store.",
    ],
    constraintsTitle: "API Resource `identifier` Validation Constraints",
    constraintsDesc:
      "`identifier` has a maximum length of 255 characters, must not contain whitespace, and must be globally unique. If `identifier` contains `://`, it must be a valid `http` or `https` URL with a non-empty host.",
  },
  rules: {
    heading: "Audience & Scope Intersection Rules",
    intro:
      "Every `client_credentials` request is evaluated strictly on the server against both the calling application and the target API Resource. M2M validation errors return HTTP `400` with `{\"error\": \"<code>: <detail>\"}` (no `error_description` field); invalid credentials or unapproved apps return HTTP `401 {\"error\": \"invalid client credentials\"}`:",
    cols: {
      dimension: "Validation Rule",
      rule: "Backend Evaluation Logic",
      error: "Error Response Format",
    },
    rows: {
      grantType: {
        dimension: "Grant Type (`grant_types`)",
        rule: "`client_credentials` must be enabled in `app.grant_types`; otherwise token issuance is rejected.",
        error: "400 {\"error\": \"unauthorized_client: ...\"}",
      },
      audience: {
        dimension: "Target Audience (`audience`)",
        rule: "If explicitly specified, `audience` must match an enabled API Resource listed in `app.allowed_audiences`. When omitted, MySSO falls back to `mysso-resource` only if the default audience is permitted for the app.",
        error: "400 {\"error\": \"invalid_target: ...\"}",
      },
      scope: {
        dimension: "Scope Intersection (`scope`)",
        rule: "When `scope` (space-separated) is supplied, it must satisfy `requested ⊆ (app.scopes ∩ apiResource.scopes)`. If omitted, MySSO automatically grants the full intersection (explicitly passing least-privilege scopes is still recommended in production).",
        error: "400 {\"error\": \"invalid_scope: ...\"}",
      },
      clientStatus: {
        dimension: "Credentials & Status",
        rule: "Invalid credentials or unapproved apps return `401`; disabled/banned apps or organizations, or denied access rules, return `400 access_denied`.",
        error: "401 {\"error\": \"invalid client credentials\"} / 400 {\"error\": \"access_denied: ...\"}",
      },
    },
    tipTitle: "Principle of Least Privilege",
    tipDesc:
      "Split distinct backend services into separate API Resources with granular read/write scopes (such as `orders:read` and `orders:write`), and grant each client only the minimal subset required.",
  },
  requestResponse: {
    heading: "Request, Response & JWT Payload",
    intro:
      "Send a `Content-Type: application/x-www-form-urlencoded` request to `POST /oauth2/token` authenticated with HTTP Basic (`client_secret_basic`) or form credentials (`client_secret_post`).",
    reqCols: {
      param: "Form Parameter",
      required: "Required",
      desc: "Description",
    },
    req: {
      yes: "Yes",
      recommended: "Recommended",
    },
    reqParams: {
      grantType: "Fixed value `client_credentials`.",
      audience:
        "Target API Resource `identifier` (for example `https://api.example.com/orders`). Defaults to `mysso-resource` when omitted and permitted.",
      scope:
        "Recommended to pass explicitly for least privilege: space-separated subset of `app.scopes ∩ apiResource.scopes`. If omitted, MySSO grants the full intersection.",
      clientAuth:
        "Confidential client auth via `Authorization: Basic base64(client_id:client_secret)` (recommended) or form fields `client_id` + `client_secret`.",
    },
    curlTitle: "cURL M2M Token Request Example",
    respTitle: "M2M Token Response Example (HTTP 200)",
    respNote:
      "Note: M2M responses return `access_token`, `token_type` (`Bearer`), `expires_in` (`900`), `scope`, and `audience` only — **no `refresh_token` and no `id_token`** are issued. Request a new token directly before expiration.",
    jwtSubHeading: "Decoded M2M Access Token Payload & Claims",
    jwtTitle: "M2M JWT Payload Example",
    claimCols: {
      claim: "Claim",
      type: "Type",
      desc: "Meaning & Verification Guidance",
    },
    claims: {
      iss: "MySSO Issuer URL; must match exactly on the resource server.",
      sub: "Fixed format `\"client:<client_id>\"`, strictly isolated from end-user `sub` identifiers.",
      aud: "Target API Resource `identifier` (or `mysso-resource` when defaulted).",
      azpClientId: "Calling application `client_id`.",
      tokenUse: "Fixed value `\"client_credentials\"` to distinguish M2M tokens from user tokens.",
      gty: "Grant type marker, fixed value `\"client_credentials\"`.",
      scope: "Space-separated list of granted scopes.",
      appEpoch:
        "Integer application access epoch; incremented whenever secret, `allowed_audiences`, scopes, or app status change.",
      orgId: "Owning organization string UUID (e.g. `\"org_01J...\"`; included for organization-owned applications).",
      iatExp: "Issued-at and expiration timestamps in Unix seconds; default lifetime is **15 minutes (`900s`)**.",
    },
  },
  resourceVerification: {
    heading: "Resource Verification & Immediate Revocation",
    localSubHeading: "Option 1: Local JWKS RS256 Verification (Low Latency)",
    localBullets: [
      "Fetch and cache RS256 public keys from `/.well-known/jwks.json` and verify the JWT signature using header `kid`.",
      "Strictly verify `iss` equals your MySSO Issuer, `aud` equals your API Resource `identifier`, and `exp` has not passed.",
      "Assert `token_use === \"client_credentials\"` (and optionally `gty === \"client_credentials\"`) so user tokens are never accepted on M2M-only endpoints.",
      "Parse `scope` and verify the caller holds the required permission for the operation (for example `orders:write`).",
      "Caller caching guidance: cache M2M tokens in memory keyed by `(audience, scope)` and refresh them **60 seconds** before `exp` to avoid hitting `/oauth2/token` rate limits.",
    ],
    revokeSubHeading: "Option 2: Gateway ForwardAuth Verification (Immediate Revocation)",
    revokeBullets: [
      "Offline JWT verification cannot observe revocations during the 15-minute TTL. For sensitive APIs requiring immediate revocation, place requests behind Organization or Platform Gateway `ForwardAuth` (`/api/orgs/{orgId}/gateway/verify` or `/api/gateway/verify`).",
      "Do NOT call `POST /api/gateway/introspect` from a resource server to validate another client's M2M token: introspection enforces `azp == caller client_id` (self-client only). Use Gateway `ForwardAuth` for cross-client real-time revocation checks.",
      "Whenever an administrator disables an app, modifies `allowed_audiences` / scopes, or rotates `client_secret`, MySSO increments `app_epoch` immediately. Gateway `ForwardAuth` validates `app_epoch` live and rejects old M2M tokens within seconds.",
    ],
    warningTitle: "M2M tokens cannot call end-user endpoints",
    warningDesc:
      "M2M tokens carry no end-user identity: calling `/oauth2/userinfo` returns `401`, and calling `/api/app/permissions` returns `403` for platform M2M tokens or `401` for organization M2M tokens targeting org API resources. To query a specific user's effective app permissions from a backend service, call `GET /api/app/users/{userId}/permissions` instead (self-app M2M tokens require no specific `scope` or `audience`).",
  },
};
