export const quickstartEn = {
  overview: {
    heading: "Capabilities & Integration Modes",
    paragraphs: [
      "MySSO is a unified identity and access management platform built around standard OIDC / OAuth 2.0 sign-in, OpenAPI M2M service authorization, reverse-proxy `ForwardAuth` gateway verification, and the fine-grained App Permission Center (App RBAC).",
      "Before integrating, choose the integration mode that matches your application architecture and traffic flow:",
    ],
    modeCols: {
      mode: "Integration Mode",
      protocol: "Protocol / Mechanism",
      scenario: "Typical Use Cases",
      chapter: "Recommended Chapter",
    },
    modes: {
      webBff: {
        mode: "Web / BFF User Sign-In",
        protocol: "`Authorization Code + PKCE (S256)`",
        scenario: "Server-rendered web applications and decoupled SPAs (using a BFF backend to hold `client_secret` and sessions)",
        chapter: "Authorization & Tokens / Language Examples",
      },
      m2m: {
        mode: "Service-to-Service / OpenAPI",
        protocol: "`Client Credentials` (M2M)",
        scenario: "Background jobs, microservice-to-microservice calls, and OpenAPI consumers without an end-user context",
        chapter: "OpenAPI & M2M",
      },
      gateway: {
        mode: "Reverse-Proxy Unified Auth",
        protocol: "`ForwardAuth` Gateway Auth",
        scenario: "Nginx / Traefik / Caddy verifying tokens at the edge and injecting `X-MySSO-*` identity and permission headers",
        chapter: "Gateway Auth (ForwardAuth)",
      },
      appPermissions: {
        mode: "Fine-Grained App Permissions",
        protocol: "App Permission Center",
        scenario: "Hosting menu, button, and API permission trees in MySSO and querying effective user permissions in real time",
        chapter: "App Permission Center",
      },
    },
    spaWarningTitle: "Pure browser SPAs cannot call `/oauth2/token` directly",
    spaWarningDesc:
      "All third-party applications in MySSO are confidential clients that require `client_secret` during token exchange and refresh, and `/oauth2/token` does not allow CORS from third-party browser origins. Decoupled SPAs must use a BFF backend to store `client_secret` and perform token exchange while the browser maintains a session only with the BFF.",
  },
  prerequisites: {
    heading: "Prerequisites & Quickstart Steps",
    prereqSubHeading: "Prerequisites",
    prereqItems: [
      "You have organization administrator or application creation permissions to manage apps in the `应用接入` (App Integration) console.",
      "Your backend has a registered callback URI ready: production requires `https://`, while local development allows `http://localhost` or `http://127.0.0.1`.",
      "Your backend can securely store `client_secret` and bind temporary sign-in state (`state`, `nonce`, `code_verifier`) to server-side sessions.",
    ],
    stepsSubHeading: "7-Step OIDC Sign-In Integration",
    steps: [
      "Open `应用接入` in the Organization Workspace, create an application, and enable `authorization_code` (also enable `refresh_token` if you need silent session renewal).",
      "Immediately copy and store `client_id` and `client_secret` (the plain-text `client_secret` is shown only once at creation or reset).",
      "Register exact `redirect_uri` values and select required `scope` items (must include `openid` for OIDC sign-in). If organization app approval is enabled, wait for approval.",
      "When a user initiates sign-in, generate high-entropy `state`, `nonce`, and PKCE `code_verifier` (43–128 chars), derive the `S256` `code_challenge`, store them in the server session, and redirect the browser to `/oauth2/authorize`.",
      "On the callback endpoint, verify that `state` strictly matches the session value, then call `POST /oauth2/token` from your backend with `code`, `redirect_uri`, `code_verifier`, and client credentials.",
      "Fetch RS256 public keys from `/.well-known/jwks.json`, verify the `id_token` signature and `iss`, `aud`, `exp`, and `nonce` claims, and establish your local session keyed by `sub`.",
      "Optionally call `GET /oauth2/userinfo` with the `access_token` for profile claims, and wire up `GET / POST /oauth2/logout` (browser single logout) and `POST /oauth2/revoke` (server-side `refresh_token` revocation).",
    ],
    secretRulesSubHeading: "Client Secret Creation & Rotation Rules",
    secretRulesItems: [
      "The initial plain-text secret (`sec_<32hex>`) is shown only once at creation (and upon rotation); store it securely in server-side secret storage immediately.",
      "Rotating `client_secret` requires the application status to be `approved`.",
      "Rotation immediately invalidates the previous secret and increments `AccessEpoch` (`app_epoch`), evicting active M2M and user Access Tokens during gateway verification and introspection without revoking existing Refresh Tokens.",
    ],
    orgLoginSubHeading: "Organization Login Entrypoints",
    orgLoginItems: [
      "`/login?tab=org`: Organization slug sign-in supporting password or email magic link.",
      "`/login?tab=org_email`: Verified enterprise email domain sign-in that resolves the organization automatically.",
      "`/login?org=<org_id_or_slug>`: Automatically switches the active organization context after sign-in completes.",
    ],
  },
  endpoints: {
    heading: "Core Endpoints & Discovery",
    intro:
      "The URLs below are generated from the active MySSO backend origin. Clients that support OIDC Discovery can initialize directly from the Discovery URL.",
    tableCols: {
      name: "Endpoint",
      method: "Method",
      url: "Full URL",
      usage: "Purpose",
    },
    rows: {
      issuer: {
        name: "Issuer",
        usage: "OIDC issuer identifier; must exactly match the `iss` claim in `id_token` and `access_token`.",
      },
      discovery: {
        name: "OIDC Discovery",
        usage: "Returns standard OIDC metadata including endpoints, supported algorithms, grant types, and enabled scopes.",
      },
      jwks: {
        name: "JWKS Public Keys",
        usage: "Provides RS256 public keys for JWT signature verification, matched by JWT header `kid`.",
      },
      authorize: {
        name: "Authorization Endpoint",
        usage: "Browser endpoint for OIDC authorization code sign-in, silent checks (`prompt=none`), and user consent.",
      },
      token: {
        name: "Token Endpoint",
        usage: "Server-side endpoint for `authorization_code` exchange, `refresh_token` rotation, and M2M `client_credentials` issuance.",
      },
      userInfo: {
        name: "UserInfo Endpoint",
        usage: "Returns real-time user profile and organization claims using an end-user `access_token`.",
      },
      revoke: {
        name: "Revocation Endpoint",
        usage: "Revokes `refresh_token` values per RFC 7009 (applies to Refresh Tokens only; does not revoke stateless Access Tokens).",
      },
      browserLogout: {
        name: "Browser Single Logout",
        usage: "Clears the MySSO browser session and optionally redirects to a registered `post_logout_redirect_uri` (supports GET and POST).",
      },
      apiLogout: {
        name: "Session Logout API",
        usage: "MySSO first-party session logout endpoint (requires same-origin session cookie).",
      },
      introspect: {
        name: "Gateway Introspection",
        usage: "Confidential client endpoint that verifies platform-scoped `access_token` status, versions (`ver`/`app_ver`/`app_epoch`), and bans for its own client.",
      },
      platformGatewayVerify: {
        name: "Platform Gateway Verify",
        usage: "Platform-level `ForwardAuth` verification endpoint for Nginx / Traefik / Caddy (supports GET and POST).",
      },
      platformGatewayProtected: {
        name: "Gateway Protected Test",
        usage: "Built-in `gateway.read` scope verification test endpoint returning `200 {\"message\": \"protected resource granted\", \"claims\": ...}`.",
      },
      orgGatewayVerify: {
        name: "Org Gateway Verify",
        usage: "Organization-scoped `ForwardAuth` endpoint bound to `{orgId}` and its `网关策略` policies (supports GET and POST).",
      },
      orgGatewaySimulate: {
        name: "Org Gateway Policy Simulator",
        usage: "Dry-run simulator for evaluating organization gateway policy matching and allow/deny outcomes for `{orgId}`.",
      },
      publicScopes: {
        name: "Public OIDC Scopes",
        usage: "Queries the list of currently enabled public OIDC scope definitions.",
      },
      appPermissions: {
        name: "App Permissions (User)",
        usage: "Queries the current user's effective permission codes for the app using an end-user `access_token`.",
      },
      appM2MPermissions: {
        name: "App Permissions (M2M)",
        usage: "Queries a target `{userId}`'s effective app permissions from a backend service using an M2M token.",
      },
    },
    discoverySubHeading: "Discovery Metadata Example (`GET /.well-known/openid-configuration`)",
    discoveryDesc:
      "The example below reflects the actual capabilities advertised by MySSO. `scopes_supported` is dynamically populated from currently enabled scopes:",
    discoveryCodeTitle: "GET /.well-known/openid-configuration Response Example",
    discoveryInfoTitle: "Two notes on Discovery metadata",
    discoveryInfoDesc:
      "`/.well-known/openid-configuration` does not advertise `introspection_endpoint`; configure `/api/gateway/introspect` directly when calling token introspection. In addition, `claims_supported` lists 17 static base claims, whereas `org_*` claims are issued dynamically when `org`, `groups`, or `roles` scopes are granted in an organization context.",
  },
  redirectRules: {
    heading: "Redirect URI Rules & Third-Party Templates",
    rulesSubHeading: "Backend `redirect_uri` Validation Rules",
    rulesIntro:
      "To prevent open redirects and authorization code interception, MySSO strictly enforces these rules on every registered and requested `redirect_uri`:",
    rules: [
      "Exact string match: the `redirect_uri` sent in authorization and token requests must match a registered URI character-for-character across scheme, host, port, path, and query string. Wildcards are not supported.",
      "Only `http://` and `https://` schemes are allowed: custom URL schemes (such as `myapp://callback`), `javascript:`, and `data:` are rejected.",
      "No userinfo segment: URLs containing `user:pass@` are rejected.",
      "No fragment component: URLs containing `#...` anchors are rejected.",
    ],
    templatesSubHeading: "Common Third-Party OIDC Templates",
    templatesIntro:
      "Use the reference table below when connecting popular open-source tools or SaaS platforms to MySSO (prefix relative paths with your Issuer URL above):",
    templateCols: {
      system: "Target System",
      endpoints: "Endpoint Configuration",
      scopes: "Recommended Scopes",
      userKey: "Unique User Key",
      authMethod: "Client Auth Method",
      notes: "Configuration Tips",
    },
    templates: {
      gitlab: {
        system: "GitLab",
        endpoints: "Discovery: `/.well-known/openid-configuration`",
        notes: "Enable `discovery: true` and `pkce: true` in `omniauth_providers`, and set `uid_field` to `sub`.",
      },
      gitea: {
        system: "Gitea / Forgejo",
        endpoints: "Discovery: `/.well-known/openid-configuration`",
        notes: "Add an `OAuth2` → `OpenID Connect` authentication source and supply the Auto Discovery URL.",
      },
      grafana: {
        system: "Grafana",
        endpoints: "Authorize `/oauth2/authorize`, Token `/oauth2/token`, UserInfo `/oauth2/userinfo`",
        notes: "Enable `use_pkce = true` in `auth.generic_oauth`; add `roles` scope to map Grafana roles from `org_roles`.",
      },
      wordpress: {
        system: "WordPress (OIDC Client Plugin)",
        endpoints: "Configure Authorize, Token, and UserInfo URLs individually",
        notes: "Set `Identity Key` to `sub` and avoid auto-linking local accounts solely by display name.",
      },
      discuz: {
        system: "Discuz! / PHP Forum Plugins",
        endpoints: "Configure Authorize, Token, and UserInfo URLs individually",
        notes: "Ensure the plugin callback URL (including query parameters) matches the registered `redirect_uri` verbatim.",
      },
      discourse: {
        system: "Discourse (`discourse-openid-connect`)",
        endpoints: "Discovery: `/.well-known/openid-configuration`",
        notes: "Set `openid_connect_discovery_document` and configure `openid_connect_authorize_scope` as needed.",
      },
      nextcloud: {
        system: "Nextcloud (`user_oidc`)",
        endpoints: "Discovery: `/.well-known/openid-configuration`",
        notes: "Use `sub` as the unique user identifier; optionally add `groups` scope to map `org_groups`.",
      },
      outline: {
        system: "Outline",
        endpoints: "Authorize `/oauth2/authorize`, Token `/oauth2/token`, UserInfo `/oauth2/userinfo`",
        notes: "Set `OIDC_SCOPES=\"openid profile email\"` and register `/auth/oidc.callback` as `redirect_uri`.",
      },
      generic: {
        system: "Generic OIDC Client / Custom Backend",
        endpoints: "Prefer Issuer or Discovery URL",
        notes: "Always enable PKCE `S256`, `state`, and `nonce`; prefer `client_secret_basic`.",
      },
    },
    subWarningTitle: "Never use `name` as the unique user key",
    subWarningDesc:
      "Display names (`name`) and email addresses (`email`) can change over time. Every third-party integration and custom application must key user records on the immutable `sub` claim.",
  },
};
