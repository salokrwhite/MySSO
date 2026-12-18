import { accessControlEn } from "./chapters/accessControl.en-US";
import { appPermissionsEn } from "./chapters/appPermissions.en-US";
import { authTokensEn } from "./chapters/authTokens.en-US";
import { gatewayAuthEn } from "./chapters/gatewayAuth.en-US";
import { logoutSessionEn } from "./chapters/logoutSession.en-US";
import { m2mOpenapiEn } from "./chapters/m2mOpenapi.en-US";
import { quickstartEn } from "./chapters/quickstart.en-US";
import { scopesClaimsEn } from "./chapters/scopesClaims.en-US";
import { troubleshootingEn } from "./chapters/troubleshooting.en-US";

const enUS = {
  menu: {
    backToWorkspace: "Back to Workspace",
    integration: "Integration Docs",
    docsManual: "Developer Manual",
    docsGroupBasics: "Getting Started & Auth",
    docsGroupServices: "Services & Gateway",
    docsGroupSecurity: "Sessions, Policies & Ops",
    docsQuickstart: "Quick Start",
    docsAuthTokens: "Authorization & Tokens",
    docsM2MOpenAPI: "OpenAPI & M2M",
    docsScopesClaims: "Scopes & Claims",
    docsGatewayAuth: "Gateway Auth (ForwardAuth)",
    docsAppPermissions: "App Permission Center",
    docsLogoutSession: "Logout & Sessions",
    docsAccessControl: "Access Control & Org Policies",
    docsTroubleshooting: "Errors, Rate Limits & Checklist",
    docsExamples: "Language Examples",
    docsExamplesOverview: "Examples Overview",
  },
  pageMeta: {
    docsExamples: {
      title: "Language Examples",
    },
  },
  common: {
    copy: "Copy",
    codeCopied: "Code copied",
    copyFailed: "Copy failed. Please copy the text manually.",
    confirm: "Confirm",
  },
  console: {
    secretNotice:
      "Save the new Client Secret now. It will not be shown in plain text again after closing this dialog.",
    secretSaveTitle: "Save Client Secret",
    newClientSecret: "New Client Secret",
    clientIdLabel: "Client ID",
    downloadSecretCsv: "Download CSV",
    copyClientSecret: "Copy Client Secret",
    secretAcknowledged: "I have saved the Client Secret",
    secretFooterHint:
      "After closing this dialog, the system will not display this plain-text secret again.",
  },
  docsManual: {
    copyMarkdownSuccess: "Developer manual Markdown copied",
    copyMarkdownFailed: "Failed to copy developer manual Markdown",
    scopeDefinitions: {
      openid: {
        displayName: "Basic Sign-In",
        description:
          "Authenticate the user, establish an OIDC sign-in session, and issue an `id_token`.",
      },
      profile: {
        displayName: "Public Profile",
        description:
          "Allow reading display name, gender, avatar URL, and locale preference (`name`, `gender`, `picture`, `locale`) via `/oauth2/userinfo` and `id_token`.",
      },
      email: {
        displayName: "Email Address",
        description:
          "Allow reading the account email address and verification status (`email`, `email_verified`).",
      },
      phone: {
        displayName: "Phone Number",
        description: "Allow reading the bound phone number (`phone`).",
      },
      country: {
        displayName: "Country / Region",
        description: "Allow reading the user's country or region code (`country`).",
      },
      role: {
        displayName: "Platform Role",
        description:
          "Allow reading the current platform role identifier (`role`, e.g., `user`, `admin`; `developer` is a legacy compatibility role).",
      },
      "gateway.read": {
        displayName: "Protected Gateway Resource Read",
        description:
          "Allow accessing built-in gateway or API endpoints guarded by `gateway.read` (such as `/api/gateway/protected`).",
      },
      org: {
        displayName: "Organization Basic Info",
        description:
          "Within an organization context, allow reading the current organization ID, slug, name, and department ID list (`org_id`, `org_slug`, `org_name`, `org_departments`).",
      },
      groups: {
        displayName: "Organization Groups",
        description:
          "Within an organization context, allow reading the user's custom organization group names (`org_groups`).",
      },
      roles: {
        displayName: "Organization RBAC Roles",
        description:
          "Within an organization context, allow reading the user's assigned organization RBAC role codes (`org_roles`).",
      },
    },
    quickstart: quickstartEn,
    authTokens: authTokensEn,
    m2m: m2mOpenapiEn,
    scopesClaims: scopesClaimsEn,
    gateway: gatewayAuthEn,
    appPermissions: appPermissionsEn,
    logout: logoutSessionEn,
    accessControl: accessControlEn,
    troubleshooting: troubleshootingEn,
  },
  docsExamples: {
    navTitle: "Language Examples Overview",
    navDesc:
      "Server-side integration examples are available in Go, C#, PHP, Java, Node.js, Python, Ruby, and Rust. Each example covers PKCE S256 authorization URL generation, state CSRF verification, callback error handling, token exchange, JWKS ID Token verification, UserInfo lookup, refresh token rotation, OpenAPI M2M (client_credentials), App Permission Center queries, token introspection, revocation, and browser single logout.",
    navHint:
      "Select a language from the left sidebar, copy the code into your backend service, and replace `client_id`, `client_secret`, `redirect_uri`, and `audience` to start testing.",
    authorizeTitle: "1. Generate PKCE (S256) & Build Authorization URL",
    callbackErrorTitle: "2. Verify state & Handle Callback Errors",
    tokenTitle: "3. Exchange Authorization Code for Tokens",
    verifyIdTokenTitle: "4. Verify ID Token with JWKS",
    userinfoTitle: "5. Fetch UserInfo Profile",
    refreshTitle: "6. Rotate Tokens with Refresh Token",
    m2mTitle: "7. Request OpenAPI / M2M Token (client_credentials)",
    appPermissionsTitle: "8. Query App Permission Center",
    introspectTitle: "9. Introspect Real-Time Token Status",
    revokeTitle: "10. Revoke Token",
    logoutTitle: "11. Build Browser Single Logout URL",
    notesTitle: "Security & Launch Notes",
    notes: {
      backendOnly:
        "1. Keep `client_secret`, code exchange, refresh token rotation, M2M token requests, and `id_token` verification strictly on your backend (or BFF). Never embed secrets in browser code.",
      verifyIdToken:
        "2. Validate the `id_token` RS256 signature via Discovery/JWKS along with `iss`, `aud`, `exp`, and `nonce`, and confirm callback `state` matches the session value before creating a local session.",
      useSub:
        "3. Use `sub` as the stable unique user key in your application. Use `email` for display or secondary lookup, and never use `name` as a unique identifier.",
      handleAccessDenied:
        "4. Handle `access_denied`, `login_required`, `consent_required`, and `invalid_request` callback errors (returned under `prompt=none` silent authorization) as first-class outcomes—they may indicate unmet org MFA policy, audience restrictions, an app-level ban, or `acr_values_not_satisfied`.",
      planForRevocation:
        "5. `access_token` expires in 15 minutes (`expires_in: 900`) by default, and `refresh_token` uses single-use atomic rotation (replaying a rotated token revokes all refresh tokens for the user+client). Handle `401` re-authentication cleanly when group membership, app ACLs, or sessions change.",
    },
    pages: {
      go: {
        title: "Go Integration Example",
        desc: "Server-side Go reference for OIDC login, PKCE, M2M tokens, and App Permission Center queries.",
      },
      csharp: {
        title: "C# Integration Example",
        desc: "ASP.NET Core / .NET backend reference for OIDC callbacks, JWT validation, M2M, and permission queries.",
      },
      php: {
        title: "PHP Integration Example",
        desc: "PHP cURL backend reference for OIDC token exchange, JWKS verification, M2M, and permission queries.",
      },
      java: {
        title: "Java Integration Example",
        desc: "Spring Boot / Servlet backend reference using java.net.http and Nimbus JOSE+JWT.",
      },
      nodejs: {
        title: "Node.js Integration Example",
        desc: "Express, NestJS, or native Node.js 18+ backend integration reference.",
      },
      python: {
        title: "Python Integration Example",
        desc: "Flask, Django, or FastAPI backend integration reference.",
      },
      ruby: {
        title: "Ruby Integration Example",
        desc: "Rails, Sinatra, or Rack backend integration reference.",
      },
      rust: {
        title: "Rust Integration Example",
        desc: "Async Rust (Axum / Actix Web) backend integration reference.",
      },
    },
  },
};

export default enUS;
