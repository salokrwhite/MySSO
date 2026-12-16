const enUS = {
  menu: {
    integration: "Integration Docs",
    docsManual: "Developer Manual",
    docsQuickstart: "Quick Start & Endpoints",
    docsAuthTokens: "Authorization & Tokens",
    docsScopesClaims: "Scopes & Claims",
    docsLogoutSession: "Logout & Sessions",
    docsAccessControl: "Access Control",
    docsTroubleshooting: "Errors & Checklist",
    docsExamples: "Language Examples",
  },
  appLayout: {
    role: "Developer",
    languageModalTitle: "Switch Developer Portal Language",
    languageModalDesc: "Only developer portal languages are shown here.",
    languages: {
      zhCN: "Simplified Chinese",
      enUS: "English",
    },
  },
  pageMeta: {
    docsExamples: {
      title: "Language Examples",
    },
  },
  common: {
    copy: "Copy",
    codeCopied: "Code copied",
    refresh: "Refresh",
    save: "Save",
    cancel: "Cancel",
    confirm: "Confirm",
    edit: "Edit",
    loadingFailed: "Failed to load",
  },
  profile: {
    createdAt: "Created At",
  },
  console: {
    secretNotice:
      "Please save the new Client Secret immediately. It will not be shown again in plain text after this dialog closes.",
    secretSaveTitle: "Save Client Secret",
    newClientSecret: "New Client Secret",
    clientIdLabel: "Client ID",
    downloadSecretCsv: "Download CSV",
    copyClientSecret: "Copy Client Secret",
    secretAcknowledged: "I have saved the Client Secret",
    secretFooterHint:
      "After this window is closed, the system will not show this plain-text secret again.",
  },
  docsManual: {
    overview: "Integration Overview",
    overviewDesc:
      "This documentation is organized for direct integration. Once developers prepare app settings, redirect users for authorization, exchange tokens on the backend, and fetch user info, integration is complete.",
    copyMarkdownSuccess: "Developer manual Markdown copied",
    copyMarkdownFailed: "Failed to copy developer manual Markdown",
    browserLogoutEndpoint: "OIDC Browser Logout",
    apiLogoutEndpoint: "API Session Logout",
    platformGatewayVerifyEndpoint: "Platform Gateway Verify",
    orgGatewayVerifyEndpoint: "Org Gateway Verify",
    appPermissionsEndpoint: "App Permissions (User Token)",
    appM2MPermissionsEndpoint: "App Permissions (Server / M2M)",
    logoutAlertTitle: "Logout Model",
    logoutAlertDesc:
      "Use /oauth2/logout for browser-based single logout. Use /api/auth/logout only when your frontend needs a JSON API to end the current local session. Both invalidate the current session's auth state, but only /oauth2/logout continues with front-channel logout and post-logout redirect handling. Note: POST /oauth2/logout is protected by same-origin checks; cross-site third-party relying parties should use GET /oauth2/logout (preferably with id_token_hint).",
    shortestSteps: "Shortest Integration Path",
    logoutModel: "Logout Model",
    logoutDesc:
      "MySSO uses one shared server-side invalidation flow for logout. The difference between endpoints is only the response shape and whether OIDC browser logout steps continue.",
    browserLogoutTitle: "OIDC Browser Logout",
    browserLogoutDesc:
      "Use this for browser single logout, front-channel logout notifications to connected apps, or post_logout_redirect_uri return flows. Endpoint: /oauth2/logout. POST is restricted to same-origin requests; third-party RPs should use GET with id_token_hint (signature and current browser user match are verified). Without id_token_hint, automatic GET logout only succeeds when the app enables 'Allow GET Session Logout', Referer matches an app URI, and the user still has an active consent; otherwise the user is redirected to an interactive logout confirmation page (including after consent revocation).",
    apiLogoutTitle: "API Session Logout",
    apiLogoutDesc:
      "Use this when your frontend ends the current signed-in session through Ajax or fetch and only needs a JSON result before doing local cleanup. Endpoint: /api/auth/logout. It does not run front-channel logout or browser redirects, and it should be called with a same-site POST request.",
    logoutRedirectDiffTitle: "Post-Logout Redirect URI vs Front-Channel Logout URI",
    logoutRedirectDiffDesc:
      "post_logout_redirect_uri defines where the browser lands after logout completes; frontchannel_logout_uri is loaded inside hidden iframes on MySSO's logout page to notify all consented apps to clear their own local sessions. They serve different purposes and do not replace each other. In addition, when an administrator revokes a user's sessions or applies a Deny App ACL in MySSO, Refresh Tokens are revoked immediately and auth_version / access_version is incremented. Third-party apps are recommended to use short-lived Access Tokens (default 15 minutes) with Refresh Token rotation—or protect APIs behind MySSO ForwardAuth Gateway—so revoked users cannot refresh and are signed out promptly.",
    scopeMechanism: "Scope Mechanism",
    scopeAlert:
      "Developers cannot enter arbitrary scopes. They can only select scopes enabled by admins.",
    scopeDesc:
      "When creating or editing an app, make sure all scopes you plan to request are already selected. If the authorization request contains scopes outside the app configuration, the platform returns invalid_scope or scope not allowed.",
    scopeColumns: {
      scope: "Scope",
      displayName: "Display Name",
      description: "Description",
    },
    scopeDefinitions: {
      openid: {
        displayName: "Base Sign-In",
        description: "Confirms the user's identity and establishes the OIDC login session.",
      },
      profile: {
        displayName: "Public Profile",
        description: "Allows reading public profile fields including display name, gender, avatar URL, and locale (name, gender, picture, locale).",
      },
      email: {
        displayName: "Email",
        description: "Allows reading the account email address and verification status (email, email_verified).",
      },
      phone: {
        displayName: "Phone",
        description: "Allows reading the account's bound phone number (phone).",
      },
      country: {
        displayName: "Country / Region",
        description: "Allows reading the user's country or region field (country).",
      },
      role: {
        displayName: "Platform Role",
        description: "Allows reading the account's platform role such as user, developer, or admin.",
      },
      "gateway.read": {
        displayName: "Protected Gateway Resource Access",
        description: "Allows access to gateway or API resources protected by gateway.read (such as /api/gateway/protected).",
      },
      org: {
        displayName: "Organization Info",
        description: "In an organization identity context, allows reading the active organization ID, slug, name, and departments (org_id, org_slug, org_name, org_departments).",
      },
      groups: {
        displayName: "Organization Groups",
        description: "In an organization identity context, allows reading the user's custom group memberships in the active organization (org_groups).",
      },
      roles: {
        displayName: "Organization RBAC Roles",
        description: "In an organization identity context, allows reading the user's assigned RBAC role codes in the active organization (org_roles).",
      },
    },
    claimContract: "Claims Contract",
    claimAlertTitle: "Read this section before integrating third-party systems",
    claimAlertDesc:
      'Selecting a scope on the app only means "this app may request it". A claim appears in userinfo or id_token only when the authorization request actually includes that scope and the user grants it.',
    userinfoClaimsDesc:
      "userinfo currently returns the following claims. sub is always present and should be treated as the preferred stable binding key.",
    idTokenClaimsDesc:
      "id_token also carries a subset of claims so your backend can validate and map users without always making an extra userinfo call.",
    claimColumns: {
      claim: "Claim",
      scopeRequirement: "Scope Requirement",
      description: "Description",
      notes: "Notes",
    },
    claimSources: {
      always: "Always present",
    },
    claimDescriptions: {
      sub: "The stable and unique user identifier.",
      email: "The user's email address.",
      emailVerified: "Whether the user's email address has been verified (boolean).",
      phone: "The user's bound phone number.",
      country: "The user's country or region profile field.",
      name: "The public display name, currently mapped from display_name.",
      gender: "The user's gender field (omitted when empty).",
      picture: "Full public URL of the user's avatar image (omitted when empty).",
      locale: "The user's preferred locale such as zh-CN or en-US (omitted when empty).",
      role: "The current platform role, such as user, developer, or admin.",
      orgId: "The unique ID of the active organization context.",
      orgSlug: "The unique slug of the active organization.",
      orgName: "The display name of the active organization.",
      orgDepartments: "Array of department IDs the user belongs to in the active organization.",
      orgGroups: "Array of custom group names the user belongs to in the active organization.",
      orgRoles: "Array of RBAC role codes assigned to the user in the active organization.",
      idTokenSub:
        "The id_token subject identifier. It should match the sub in access_token / userinfo.",
      nonce: "The nonce from the authorization request, echoed back in id_token (authorization_code grant only).",
      authTime: "The authentication timestamp for the current sign-in (Unix seconds).",
      acr: "The authentication context class reference, e.g. urn:mysso:acr:password, urn:mysso:acr:password+mfa, urn:mysso:acr:passkey, urn:mysso:acr:magic-link.",
    },
    claimNotes: {
      sub: "Best choice for a stable third-party binding key. Do not replace it with name.",
      email:
        "Returned only when the app allows email and the authorization request actually includes email.",
      emailVerified: "Returned together with email when the email scope is granted.",
      phone: "Returned only when the user has a bound phone number.",
      country: "Returned only when the country scope is granted and the user has set a country/region.",
      name: "Not unique and can be changed by the user. Do not use it as a long-term stable key.",
      gender: "Optional claim under profile scope; omitted when the user has not set it.",
      picture: "Optional claim under profile scope; relative uploaded avatar paths are resolved to full public URLs.",
      locale: "Optional claim under profile scope; omitted when unset.",
      role: "Returned only when the role scope is granted. Distinguish platform role from organization-level org_roles.",
      orgId: "Returned only in an organization identity context (emitted whenever org, groups, or roles scope is granted).",
      orgSlug: "Returned only when the org scope is granted in an organization identity context.",
      orgName: "Returned only when the org scope is granted in an organization identity context.",
      orgDepartments: "Returned as a string array when org scope is granted and the user belongs to departments.",
      orgGroups: "Returned only when the groups scope is granted in an organization identity context.",
      orgRoles: "Returned only when the roles scope is granted in an organization identity context; suitable for fine-grained app authorization.",
      idTokenSub:
        "Your backend should verify sub, iss, aud, exp, nonce, and other required OIDC claims.",
      nonce: "Must be checked by the relying party to mitigate replay attacks.",
      authTime: "Useful when your app needs to know how recently the user authenticated; pairs with max_age.",
      acr: "Can be requested via acr_values in authorize requests, but should not be treated as the only permission signal.",
    },
    orgContext: {
      title: "Organization & Identity Context",
      desc: "MySSO allows users to switch between a personal identity and one or more organization identities. The active identity context during authorization determines whether org / groups / roles claims are issued:",
      items: {
        "1": "1. Organization-owned apps: Authorization automatically locks to the owning organization. The user must be an active member of that organization, and tokens/userinfo carry that organization's org_* claims.",
        "2": "2. Global / platform-wide apps: Authorization inherits the user's selected identity context on the authorize page (personal or a chosen organization). Personal identity logins do not emit org_* claims.",
        "3": "3. To receive org, groups, or roles claims, make sure the scopes are enabled on the app and the user authorizes under an organization identity.",
      },
    },
    authRequestExample: "Authorization Request Example",
    authRequestDesc:
      "The example below shows the recommended authorization URL shape. In production, state, nonce, and PKCE values must be generated per request.",
    discovery: {
      title: "Discovery and Capabilities",
      desc:
        "If your third-party product supports OpenID Discovery, read /.well-known/openid-configuration directly. The key discovery fields below are listed here so you can match them against product settings one by one. scopes_supported follows the scopes currently enabled on the platform.",
    },
    tokenExchange: "Token Exchange",
    tokenExchangeDesc:
      "After your backend receives the code, immediately call /oauth2/token using application/x-www-form-urlencoded. The sample below shows the common authorization_code + client_secret + PKCE flow.",
    tokenBasicDesc:
      "If your OIDC client defaults to client_secret_basic, use the following pattern and place client_id:client_secret in the Authorization header.",
    clientAuth: {
      title: "Client Authentication Method",
      desc:
        "The platform currently supports both client_secret_post and client_secret_basic. The samples use client_secret_post by default, meaning client_id and client_secret are sent in the form body. If your product prefers Basic auth, follow the Discovery metadata and move credentials into the Authorization header. Run this step only on the backend and never expose client_secret to the browser.",
    },
    tokenResponseDesc:
      "The current token response includes the following fields. Use access_token or id_token depending on whether you still need to call userinfo.",
    refreshToken: {
      title: "Refresh Token Example",
      desc:
        "When you need a new access_token, call /oauth2/token again with grant_type=refresh_token. If the third-party product does not support refresh tokens, the authorization code flow alone is still valid.",
      notes: {
        "1": "1. Standard authorization_code exchanges on /oauth2/token always issue a refresh_token by default—no offline_access scope is required.",
        "2": "2. Every refresh atomically rotates and returns a new refresh_token. Replace the previously stored token immediately.",
        "3": "3. Do not reuse a rotated refresh_token; doing so triggers server-side reuse detection and revokes all refresh tokens for that user/client pair.",
        "4": "4. Lifetime, revocation, and rotation of refresh_token are backend security concerns. Do not persist them in unsafe client-side storage.",
      },
    },
    clientCredentials: {
      title: "OpenAPI / M2M (client_credentials) Example",
      desc:
        "For backend jobs, microservices, or server-to-server integrations without an end user, use the OAuth 2.0 client_credentials grant on /oauth2/token to obtain a machine-to-machine (M2M) access token.",
      notes: {
        "1": "1. Prerequisites: register the target API Audience under 'Gateway Policies → API Resources' (e.g. https://api.example.com/orders), then enable client_credentials and bind that Audience in the app settings (pure M2M apps do not require redirect URIs or the openid scope).",
        "2": "2. The response returns only access_token (no id_token or refresh_token). The JWT carries token_use=client_credentials, gty=client_credentials, sub=client:<client_id>, and aud=<audience>.",
        "3": "3. M2M tokens are rejected by /oauth2/userinfo. Gateway policies can enforce allowed_token_types and required_audience, and verified requests receive X-MySSO-Token-Use: client_credentials.",
        "4": "4. Resetting the app's Client Secret, disabling/deleting the API resource, or disabling the app immediately invalidates active M2M tokens at the gateway.",
      },
    },
    userinfoExampleTitle: "UserInfo Example",
    userinfoExampleDesc:
      "When you call /oauth2/userinfo with the access_token, returned claims depend on the scopes that were actually requested and approved.",
    curlExamples: {
      title: "curl Debug Examples",
      desc:
        "These commands are useful during integration testing when you want to verify endpoint behavior quickly. Prefer injecting tokens through backend environment variables or temporary test values instead of committing real secrets into scripts.",
      token: "Exchange Authorization Code",
      refresh: "Refresh Token",
      clientCredentials: "Obtain M2M Access Token (client_credentials)",
      userinfo: "Fetch UserInfo",
      introspection: "Check Access Token State",
      revocation: "Revoke Refresh Token",
    },
    redirectRules: {
      title: "Redirect Matching Rules",
      items: {
        "1": "1. Both redirect_uri and post_logout_redirect_uri must be preconfigured on the app and must match request parameters exactly. Scheme, host, port, path, and trailing slash all matter.",
        "2": "2. Avoid mixing similar production URLs such as /callback and /callback/. They are treated as different addresses.",
        "3": "3. If the third-party product supports multiple callback URLs, register every real callback URL in the app configuration instead of relying on fuzzy matching.",
      },
    },
    logoutExample: {
      title: "Browser Logout Example",
      desc:
        "For third-party browser single logout, redirect the browser to GET /oauth2/logout with id_token_hint and post_logout_redirect_uri. Without id_token_hint, the app must enable 'Allow GET Session Logout' and send a matching Referer, otherwise MySSO shows an interactive confirmation page. For local sign-out only, call your own POST logout handler or same-site POST /api/auth/logout.",
    },
    claimUsage: {
      title: "Guidance for phone / role",
      items: {
        "1": "1. phone is better used as a display or contact attribute, not as a unique binding key, because users may change phone numbers.",
        "2": "2. role is better treated as a session-time display or auxiliary authorization hint. Your real business authorization model should still live in the third-party system.",
        "3": "3. If your backend truly needs role-based decisions, re-evaluate role during login or token validation instead of persisting the first received value forever.",
        "4": "4. Both phone and role are optional claims. They appear only when the matching scope is allowed and actually requested, so absence does not automatically mean an integration failure.",
      },
    },
    idTokenChecklist: {
      title: "id_token Validation Checklist",
      items: {
        "1": "1. Always verify the signature before trusting any claim in id_token. Do not rely on Base64 decoding alone.",
        "2": "2. Verify iss against the platform Issuer so you do not accidentally trust a token minted by another system.",
        "3": "3. Verify aud contains your current client_id so you do not accept a token issued for another client.",
        "4": "4. Validate time-based claims such as exp, iat, and nbf, and account for reasonable server clock skew.",
        "5": "5. If the authorization request included nonce, verify the returned nonce value exactly.",
        "6": "6. If your business logic depends on recent sign-in, also verify auth_time. When using profile, email, or role claims, cross-check them against the granted scopes as well.",
      },
    },
    mapping: {
      title: "Third-Party Mapping Guidance",
      items: {
        "1": "1. Use sub as the primary unique user identifier whenever possible. It is stable and not user-editable.",
        "2": "2. If a third-party system requires a readable username, prefer email over name because it is usually more stable.",
        "3": "3. name maps to display_name and is suitable for display only, not for a durable unique binding key.",
      },
    },
    accessControl: {
      title: "User Groups and App Access Control",
      desc: "The platform lets organizations manage authorized users for their own business scenarios and apply access rules to specific apps without affecting global platform sign-in.",
      items: {
        "1": "1. User groups are reusable at the organization level. One group can be bound to multiple apps, so you do not need to rebuild the same audience per app.",
        "2": "2. App access control and bans are scoped to the current organization's apps and never affect other organizations or platform-wide accounts.",
        "3": "3. Apps are open by default. Once at least one group is bound to an app, that app enters allowlist mode and only users matching any bound group may authorize it.",
        "4": "4. Use the 'User Groups & Access Control' page in the Organization Workspace to manage groups, batch-update memberships, and bind allowed groups to each app.",
        "5": "5. App-level bans are scoped to a single app. They do not prevent the user from signing in to MySSO itself or from using other apps.",
        "6": "6. The account center keeps historical authorization records, but if access becomes restricted or banned, the authorization detail page will display the current status, reason, and expiry time.",
        "7": "7. User-level App ACLs support per-user Allow (exception) and Deny (explicit block) rules with strict precedence: Deny > Allow > App Access Scope / Group rules.",
      },
    },
    accessRestrictions: {
      title: "How Restrictions Take Effect",
      desc: "Treat these rules as part of the OAuth behavior itself, not as one-time UI configuration.",
      items: {
        "1": "1. Access rules affect first-time authorization, repeated authorization, prompt=none silent authorization, and consent-based auto-approval.",
        "2": "2. If a user is later removed from an allowed group or banned from the app, future authorization will be denied even if the user had already approved the app in the past.",
        "3": "3. After a rule change, existing refresh tokens for that app are revoked and prior access tokens also stop working because the per-user per-app access version changes.",
        "4": "4. Your integration must not assume that a previously successful authorization guarantees permanent automatic sign-in. Handle re-authorization, re-login, and withdrawn access explicitly.",
        "5": "5. If your resource server validates JWTs fully offline and never checks current state with the SSO platform, it cannot see the latest app-level bans or group changes. That is an architectural boundary you should plan for separately.",
      },
    },
    denialHandling: {
      title: "How to Handle Authorization Denials",
      desc: "When the authorization endpoint returns access_denied, treat it as an access policy rejection rather than a generic login failure whenever possible.",
      items: {
        "1": "1. If the current account is not in an allowed group, your UI should say something closer to “this account cannot access the app” instead of “login failed”.",
        "2": "2. If the current account is banned from the app, guide the user to contact that app's administrator or your own support flow.",
        "3": "3. In the callback handler, distinguish user-cancelled consent from platform-denied authorization so your logs and alerts stay meaningful.",
        "4": "4. Preserve the original error, error_description, state, and callback timestamp so you can later tell access policy issues from bans or normal OAuth parameter problems.",
      },
    },
    accountBinding: {
      title: "Account Binding Key Guidance",
      desc: "If your system needs a durable binding between MySSO accounts and local accounts, decide the key early and keep it stable.",
      columns: {
        field: "Field",
        recommendation: "Recommendation",
        reason: "Notes",
      },
      rows: {
        sub: {
          field: "sub",
          recommendation: "Strongly recommended",
          reason: "Stable, unique, and not user-editable. This is the best long-term SSO binding key.",
        },
        email: {
          field: "email",
          recommendation: "Readable secondary field",
          reason: "Good for display or fallback matching, but it should not replace sub as the canonical binding key.",
        },
        name: {
          field: "name / display_name",
          recommendation: "Display only",
          reason: "It may change and may not be unique, so it is not suitable as a durable primary key.",
        },
        phone: {
          field: "phone",
          recommendation: "Use carefully",
          reason: "Phone numbers can change and are better treated as contact data than as a long-term account binding key.",
        },
      },
    },
    accessBehavior: {
      title: "Behavior Before and After Access Control",
      desc: "This table gives integrators a quick mental model of how authorization behavior changes once user groups or app bans are enabled.",
      columns: {
        scenario: "Scenario",
        behavior: "Platform Behavior",
      },
      rows: {
        "1": {
          scenario: "The app has no bound user groups",
          behavior: "Any signed-in user who satisfies normal OAuth requirements may authorize the app.",
        },
        "2": {
          scenario: "The app has one or more bound user groups",
          behavior: "Only users belonging to any bound group may authorize the app. Others are denied.",
        },
        "3": {
          scenario: "The user had authorized the app before but was later removed from allowed groups",
          behavior: "Historical consent remains as a record, but it no longer auto-approves access. Future entry is denied.",
        },
        "4": {
          scenario: "The user is banned from the app",
          behavior: "Authorization for the current app is denied immediately, without affecting platform sign-in or other developers' apps.",
        },
      },
    },
    tokenInvalidation: {
      title: "Token Behavior After Access Changes",
      desc: "If your system caches access_token or refresh_token values, you should expect them to stop working immediately after some access control changes.",
      items: {
        "1": "1. When a user is removed from an allowed group or banned from the app, existing refresh tokens for that app stop working immediately.",
        "2": "2. Older access tokens also stop working because the per-user per-app access version changes, so your resource side must handle 401 and re-authorization cleanly.",
        "3": "3. If the user is later unbanned or added back to an allowed group, old tokens are not restored. A fresh authorization flow is required.",
        "4": "4. Do not assume an access token will remain usable until exp if app-level access control is enabled. Access withdrawal may happen earlier than natural expiration.",
      },
    },
    accessDeniedCallback: {
      title: "access_denied Callback Example",
      desc: "When the platform rejects authorization because of app access control, the callback usually carries a standard OAuth error instead of a successful code.",
      items: {
        "1": "1. In your backend callback handler, check for the error parameter first. If it exists, do not continue into the code exchange path.",
        "2": "2. Keep state validation even on failure callbacks so you can still confirm the response belongs to the original login initiation.",
        "3": "3. In user-facing messaging, distinguish user-cancelled authorization from platform-denied authorization so both users and operators can understand the cause quickly.",
      },
    },
    accessBoundary: {
      title: "Token and UserInfo Boundaries on Denial",
      desc: "App access control takes effect during the authorization stage, so denial behavior is different from a successful sign-in flow.",
      items: {
        "1": "1. When the authorization request is denied, the platform normally does not issue a new authorization code, so no new access_token or id_token can be exchanged.",
        "2": "2. Without a new access_token, your integration should not expect a fresh userinfo response either.",
        "3": "3. If you receive access_denied, the correct action is usually to show the user a clear message, log the event, and stop the current login flow instead of retrying token or userinfo endpoints.",
      },
    },
    resourceServer: {
      title: "Resource Server Guidance",
      desc: "If your system has its own resource server or backend APIs, you also need a plan for how those services react after app access control changes.",
      items: {
        "1": "1. For higher-security scenarios, combine backend session checks with Gateway Verify (/api/gateway/verify) or online token introspection (POST /api/gateway/introspect) instead of trusting frontend state alone.",
        "2": "2. POST /api/gateway/introspect requires confidential client authentication (Basic or form/JSON client_id + client_secret), verifies that the token's azp matches the calling client, and performs live user, app-ban, and organization-membership checks.",
        "3": "3. If your resource server validates JWTs fully offline, it cannot immediately learn that a user was removed from an allowed group or banned from the app unless you add online state checks or gateway verification.",
        "4": "4. When the resource side receives 401 or detects token invalidation, redirect users into a fresh authorization flow instead of endlessly retrying old tokens. Final access decisions always belong on the backend or gateway.",
      },
    },
    gatewayAuth: {
      title: "Reverse Proxy & Gateway Policy Verification",
      desc: "MySSO provides standardized external auth endpoints for reverse proxies such as Nginx (auth_request), Traefik (ForwardAuth), Caddy (forward_auth), and Apache to enforce Bearer token validation, scope checks, and claim/role policies at the gateway layer.",
      endpointsTitle: "Verification Endpoints",
      endpointsDesc: "Use GET/POST /api/gateway/verify for platform-level gateways, or GET/POST /api/orgs/{orgId}/gateway/verify for organization-scoped policies (which additionally enforce app ownership, active org membership, and live org_roles injection). Policies support allowed_token_types (any / user / client_credentials), required_audience (API resource identifier), and required_app_permissions (all listed app permission codes must match). Ready-to-copy reverse proxy snippets are available in the 'Gateway Security Config' page.",
      requestHeadersTitle: "Required Request Headers",
      responseHeadersTitle: "Upstream Response Headers on Allow (200 OK)",
      columns: {
        header: "Header",
        scope: "Scope / Description",
      },
      requestHeaders: {
        secret: "Required. Shared secret from 'Gateway Security Config'. Returns 503 if unconfigured or 401 on mismatch.",
        auth: "Required. Format: Bearer <access_token>. Verifies signature, expiry, user status, app bans, and org membership.",
        originalUri: "Required in Nginx mode (default). Original request URI (e.g. /api/v1/orders) for policy matching; X-Original-Method is optional.",
        forwardedUri: "Required in Traefik / Caddy mode. Original request URI, paired with X-Forwarded-Method.",
      },
      responseHeaders: {
        userId: "Authenticated user subject identifier (sub).",
        email: "User email address (present when the token has the email scope).",
        role: "Platform /api/gateway/verify only. User's platform role.",
        platformRole: "Org /api/orgs/{orgId}/gateway/verify only. User's platform role.",
        orgRoles: "Org verify only. Comma-separated live organization RBAC role codes.",
        orgId: "Resolved active organization ID.",
        clientId: "Authorized client ID (azp) that minted the token.",
        scopes: "Space-delimited granted scopes.",
        policyId: "Matched gateway policy ID (empty if unmatched under allow-by-default mode).",
        tokenUse: "Token type: user (end-user token) or client_credentials (M2M token).",
        appRoles: "Comma-separated application role codes granted to the user for this client app (omitted if exceeding 2048 bytes).",
        appPermissions: "Comma-separated application permission codes granted to the user (omitted if exceeding 2048 bytes; call /api/app/permissions for full trees).",
        appPermissionsTruncated: "Set to true when X-MySSO-App-Roles or X-MySSO-App-Permissions exceeded 2048 bytes and was omitted; downstream services should fall back to /api/app/permissions.",
      },
      curlTitle: "Gateway Verify Debug Example",
    },
    appPermissions: {
      title: "Downstream App Permission Center API",
      desc: "After defining Resource Trees (menu/button/API), App Roles, and Role Bindings (user/group/department) in the Organization Workspace or Admin Console, downstream apps can fetch effective permissions via the two APIs below, or enforce required_app_permissions directly in Gateway Policies.",
      userApiTitle: "1. Fetch Current User Permissions (User Bearer Access Token)",
      m2mApiTitle: "2. Server-to-Server Lookup by User ID (M2M client_credentials or Client Secret Basic)",
      responseTitle: "3. Sample JSON Response",
    },
    troubleshooting: {
      title: "Audit and Troubleshooting Guidance",
      desc: "When an integrator reports “the user had authorized before, but now cannot enter”, follow this troubleshooting order.",
      items: {
        "1": "1. Open 'User Groups & Access Control' in the Organization Workspace and confirm whether the app is bound to groups and whether the user still belongs to an allowed group.",
        "2": "2. Check whether the user has an active ban record for that app, including the reason, effective time, and expiry time.",
        "3": "3. To trace who changed groups, app bindings, bans, or gateway policies, review the organization audit logs first and cross-check platform admin logs when needed.",
        "4": "4. For user-side visibility, inspect the account center authorization detail because it directly shows Normal, Restricted, or Banned together with the reason.",
      },
    },
    accountCenterStatus: {
      title: "What Users See in the Account Center",
      desc: "When users open authorization details for an app in their account center, the visible status now reflects app-level access control.",
      columns: {
        status: "Status",
        meaning: "Meaning",
      },
      rows: {
        normal: {
          status: "Normal",
          meaning: "The authorization record is active and the user still satisfies the app's current access rules.",
        },
        restricted: {
          status: "Restricted",
          meaning: "The historical authorization remains visible, but the user no longer satisfies the app's allowed-group rules.",
        },
        banned: {
          status: "Banned",
          meaning: "The developer applied an app-specific ban. The detail page shows the reason, effective time, and expiry time when available.",
        },
      },
    },
    thirdPartyTemplates: {
      title: "Third-Party Integration Templates",
      desc:
        "These are not protocol requirements. They are practical default mappings for common third-party products and can be used as starting templates.",
      items: {
        openlist: {
          title: "OpenList",
          body:
            "Recommended scopes are openid email profile. Prefer sub as the unique identifier. If the product UI only accepts a username field, email is the next-best fallback. Do not use name as the long-term binding key.",
        },
        grafana: {
          title: "Grafana",
          body:
            "Request at least openid email profile and let Grafana map login identity from email or sub. If you sync role, treat it as a login-time mapping hint rather than a replacement for Grafana's own org/team permission model.",
        },
        authentik: {
          title: "Authentik / Generic OIDC Broker",
          body:
            "Read Discovery and JWKS directly and keep the configuration standards-based. sub should remain the primary key, while email, name, phone, and role should be synchronized only as additional profile attributes.",
        },
      },
    },
    errors: {
      title: "Common Errors and Troubleshooting",
      columns: {
        code: "Error / Symptom",
        reason: "Common Cause",
        action: "Recommended Action",
      },
      items: {
        "1": {
          code: "invalid_scope / scope not allowed",
          reason:
            "The authorization request includes scopes that are not selected on the app or not enabled by admins.",
          action:
            "Select the required scopes under 'App Integration' in the Organization Workspace and verify that the authorization request includes them.",
        },
        "2": {
          code: "redirect_uri mismatch",
          reason:
            "The redirect_uri in the authorization request does not exactly match the app allowlist.",
          action:
            "Compare protocol, host, port, path, trailing slash, and case sensitivity character by character.",
        },
        "3": {
          code: "post_logout_redirect_uri mismatch",
          reason:
            "The logout redirect is not in the configured post-logout allowlist.",
          action:
            "Add the exact post-logout redirect URI used by your application to the app configuration.",
        },
        "4": {
          code: "cannot get username from OIDC provider",
          reason:
            "The third-party system expects a claim that is missing from userinfo. Common causes are missing requested scopes or empty source profile fields.",
          action:
            "Check the app scopes, the actual requested scopes, and the final userinfo payload returned by the provider.",
        },
        "5": {
          code: "token expired / invalid token",
          reason:
            "The access token expired, was revoked, or the underlying authentication state is no longer valid.",
          action:
            "Start a new authorization flow or refresh the token before calling protected endpoints again.",
        },
        "6": {
          code: "invalid code / authorization code expired or used",
          reason:
            "The authorization code is invalid, expired, or has already been consumed once.",
          action:
            "Restart the full authorization flow and make sure the code is exchanged only once on the backend.",
        },
        "7": {
          code: "authorization request mismatch / pkce verification failed",
          reason:
            "The redirect_uri, client_id, or code_verifier used during token exchange does not match the original authorization request.",
          action:
            "Compare redirect_uri, client_id, and PKCE values end to end, especially that the original code_verifier is preserved correctly.",
        },
        "8": {
          code: "invalid refresh token / refresh token expired / revoked",
          reason:
            "The refresh token does not exist, has expired, was revoked, or belongs to a different client.",
          action:
            "Stop retrying the old token, ask the user to sign in again if needed, and confirm that your client stores the newest refresh token returned after each refresh.",
        },
        "9": {
          code: "refresh token reuse detected",
          reason:
            "An already rotated refresh token was used again and triggered the server-side replay protection.",
          action:
            "Treat the session as untrusted, clear local tokens, and require the user to complete a fresh sign-in flow.",
        },
        "10": {
          code: "openid scope is required / unsupported code_challenge_method",
          reason:
            "The authorization request omitted openid, or PKCE uses a method not supported by the platform.",
          action:
            "Ensure the requested scopes include openid and keep code_challenge_method fixed to S256.",
        },
        "10a": {
          code: "access_denied / current account cannot access this app",
          reason:
            "The user no longer matches the groups bound to the app, or an administrator removed the user from the allowed audience.",
          action:
            "Review the app bindings in 'User Groups & Access Control' in the Organization Workspace and confirm that the user still belongs to at least one bound group.",
        },
        "10b": {
          code: "access_denied / current account is banned from this app",
          reason:
            "An app administrator applied an app-specific ban to this user. This only affects the current app, not platform sign-in or other apps.",
          action:
            "Check the app's ban records, reason, and expiry time. If allowed by your process, lift the ban and start a fresh authorization flow.",
        },
        "11": {
          code: "consent_required / login_required",
          reason:
            "The request used prompt=none, max_age, or similar parameters, but the current session or consent state does not allow silent authorization.",
          action:
            "Fall back to an interactive sign-in and consent flow so the user can complete the required step explicitly.",
        },
        "12": {
          code: "invalid max_age / acr_values_not_satisfied",
          reason:
            "The max_age parameter is invalid, or the requested authentication context does not match the current session.",
          action:
            "Make sure max_age is a non-negative integer and that requested acr_values align with the platform's actual authentication context.",
        },
        "13": {
          code: "unauthorized_client (client_credentials)",
          reason:
            "The application attempted a client_credentials M2M token request without enabling that grant type.",
          action:
            "Edit the app under 'App Integration' in the Organization Workspace and enable client_credentials in Grant Types.",
        },
        "14": {
          code: "invalid_target (audience)",
          reason:
            "The requested M2M audience is not bound to the app's allowed API resources, or the API resource is disabled.",
          action:
            "Verify the API resource status under 'Gateway Security Config -> API Resources' and bind it in the app settings.",
        },
        "15": {
          code: "missing required app permission (403)",
          reason:
            "The matched gateway policy enforces required_app_permissions, but the user lacks one or more required permission codes in the App Permission Center.",
          action:
            "Inspect the user's effective roles and permissions in 'Permissions -> Effective Preview' and verify role bindings and enabled resource status.",
        },
      },
    },
    launchChecklist: {
      title: "Launch Checklist",
      items: {
        "1": "1. Confirm that production redirect_uri and post_logout_redirect_uri values are fully configured on the app.",
        "2": "2. Confirm that every authorization request carries state, nonce, and PKCE, and that your backend verifies them.",
        "3": "3. Confirm the unique user identifier used by the third-party system before launch to avoid rebinding problems later.",
        "4": "4. Confirm that the app has every scope it will actually request, not just openid.",
        "5": "5. Confirm that local logout and OIDC browser logout are handled separately and that you do not expose plain GET logout links.",
        "6": "6. Confirm that failure handling covers token exchange errors, missing userinfo claims, insufficient scopes, app-level access restrictions, app bans, and callback mismatch scenarios.",
      },
    },
    steps: {
      "1": "1. Create an app under 'App Integration' in the Organization Workspace, save client_id and client_secret, and configure accurate redirect URIs.",
      "2": "2. Select the scopes your app really needs. openid is required at minimum.",
      "3":
        "3. Redirect the browser to the authorization endpoint with state, nonce, and PKCE parameters.",
      "4":
        "4. After the user signs in and approves access, MySSO redirects back to your redirect_uri with a code.",
      "5":
        "5. Your backend receives the code and immediately calls /oauth2/token to exchange it for tokens.",
      "6":
        "6. Verify state, nonce, and the id_token signature and claims on the backend.",
      "7":
        "7. If you need user profile data, call /oauth2/userinfo with the access_token.",
      "8":
        "8. After integration works, wire /oauth2/logout for browser single logout and /api/auth/logout for API session logout; use POST for local sign-out, avoid plain GET logout links, then finish error handling and production domain setup.",
    },
  },
  docsExamples: {
    navTitle: "Language Example Navigation",
    navDesc:
      "Go, C#, PHP, Java, Node.js, Python, Ruby, and Rust backend integration samples are currently provided. Each sample includes authorization URL generation, callback error handling, code exchange, id_token verification, userinfo, refresh token, introspection, revocation, and browser logout examples.",
    navHint:
      "Open the target language page from the left menu, copy the sample into your backend project, and replace client_id, client_secret, and redirect_uri to start testing.",
    authorizeTitle: "Build Authorization URL",
    callbackErrorTitle: "Handle Callback Errors",
    tokenTitle: "Exchange Token",
    verifyIdTokenTitle: "Verify id_token",
    userinfoTitle: "Fetch UserInfo",
    refreshTitle: "Refresh Token",
    introspectTitle: "Introspect Token",
    revokeTitle: "Revoke Token",
    logoutTitle: "Build Browser Logout URL",
    notesTitle: "Integration Notes",
    notes: {
      backendOnly:
        "1. Keep client_secret, code exchange, refresh token handling, and id_token verification on the backend. Do not move them into the browser.",
      verifyIdToken:
        "2. After receiving tokens, validate the id_token signature, iss, aud, exp, and nonce against Discovery/JWKS before creating a local session.",
      useSub:
        "3. If the third-party system needs a stable unique key, prefer sub. email is a better display or compatibility field, and name should not be used as the unique identifier.",
      handleAccessDenied:
        "4. Treat callback errors such as access_denied as first-class outcomes. They may indicate user cancellation, app audience mismatch, or an app-specific ban rather than a generic login failure.",
      planForRevocation:
        "5. Be prepared for app-level access changes. Refresh tokens can be revoked and previously issued access tokens may become unusable after the developer changes groups or bans a user.",
    },
    pages: {
      go: {
        title: "Go Integration Example",
        desc:
          "Suitable for Go backends handling OAuth/OIDC callbacks and exchanging tokens server-side.",
      },
      csharp: {
        title: "C# Integration Example",
        desc:
          "Suitable for ASP.NET Core or other .NET backends handling OAuth/OIDC callbacks and maintaining local sessions server-side.",
      },
      php: {
        title: "PHP Integration Example",
        desc:
          "Suitable for PHP backends receiving authorization callbacks and exchanging codes for tokens.",
      },
      java: {
        title: "Java Integration Example",
        desc:
          "Suitable for Java backends, including Spring Boot and traditional Servlet applications.",
      },
      nodejs: {
        title: "Node.js Integration Example",
        desc:
          "Suitable for Node.js backends handling OAuth callbacks in Express, NestJS, or plain runtimes.",
      },
      python: {
        title: "Python Integration Example",
        desc:
          "Suitable for Python backends such as Flask, Django, or FastAPI.",
      },
      ruby: {
        title: "Ruby Integration Example",
        desc:
          "Suitable for Ruby backends such as Rails, Sinatra, or other Rack-based applications handling OAuth/OIDC callbacks server-side.",
      },
      rust: {
        title: "Rust Integration Example",
        desc:
          "Suitable for Rust backends such as Axum, Actix Web, or other async services handling OAuth/OIDC callbacks and token validation server-side.",
      },
    },
  },
};

export default enUS;
