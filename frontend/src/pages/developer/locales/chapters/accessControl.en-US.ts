export const accessControlEn = {
  priorityHeading: "Five-Layer Access Evaluation Priority",
  priorityIntro:
    "Every `/oauth2/authorize` request, `/oauth2/token` refresh request, and gateway verification evaluates user access in a strict top-down five-layer order. Once a higher-priority layer denies access, lower-priority allow rules cannot override it.",
  priorityColOrder: "Priority",
  priorityColLayer: "Rule Layer",
  priorityColConsole: "Console Entry",
  priorityColBehavior: "Evaluation Logic & Deny Behavior",
  priorityRow1Order: "Layer 1 (Highest)",
  priorityRow1Layer: "Managed Account Constraints",
  priorityRow1Console: "`Members & Invitations` / `Organization Settings`",
  priorityRow1Behavior:
    "Organization-managed accounts are strictly bound to their owning organization's lifecycle and login policies: unverified managed accounts (`!email_verified`) are restricted to apps belonging to their `HomeOrgID` (plus the first-party portal), and managed accounts cannot use standard password, email-OTP, or SMS-OTP login (they must sign in via `/login?tab=org`, `/login?tab=org_email`, Passkey, or org magic link). If the org is disabled or the account is restricted, authorization and refresh fail (`access_denied` / `401`).",
  priorityRow2Order: "Layer 2",
  priorityRow2Layer: "Org Status & Security Policy",
  priorityRow2Console: "`Organization Settings` / `Members & Invitations`",
  priorityRow2Behavior:
    "Checks org active status, active org membership, `restrict_app_login_to_org` (requires active org membership AND `session.ActiveOrgID == orgID` on `/oauth2/authorize`), and `require_mfa` (checks `UserHasMFAOrPasskey`, plus MFA/Passkey ACR on authorize and refresh). Violations trigger step-up re-authentication or return `access_denied` / `401`.",
  priorityRow3Order: "Layer 3",
  priorityRow3Layer: "Single-User App ACL (`Deny` > `Allow`)",
  priorityRow3Console: "`Applications` → Target App → User Access Control",
  priorityRow3Behavior:
    "`AppUserACL` supports an optional future `expires_at` timestamp. Explicit `Deny` overrides all lower layers (and cannot be set on an Organization Owner). Explicit `Allow` short-circuits BOTH Layer 4 (Legacy App Ban) AND Layer 5 (`access_scope`), while still remaining subject to Layers 1–2.",
  priorityRow4Order: "Layer 4",
  priorityRow4Layer: "Legacy App Ban Records",
  priorityRow4Console: "Platform legacy ban records",
  priorityRow4Behavior:
    "Historical per-app ban records immediately block authorization and Refresh Token rotation (`access_denied` / token invalid) unless short-circuited by a Layer 3 explicit `Allow` ACL.",
  priorityRow5Order: "Layer 5 (Baseline)",
  priorityRow5Layer: "App Access Scope (`access_scope`) & Custom Groups",
  priorityRow5Console: "`Applications` / `Custom Groups`",
  priorityRow5Behavior:
    "Evaluates `all_users` (all platform users), `org_members` (active members of the owning org), or `restricted_groups` (members in bound `Custom Groups`; note that `restricted_groups` with 0 bound groups denies everyone). Users outside the scope are denied.",
  priorityCalloutTitle: "Override Precedence Summary",
  priorityCalloutDesc:
    "Single-user `Deny` beats `Allow` and all group memberships (and cannot be set on an Org Owner). Single-user `Allow` short-circuits BOTH Layer 4 Legacy App Ban and Layer 5 `access_scope` / `restricted_groups`, but can never bypass Layer 1 managed account rules or Layer 2 organization status and MFA policies.",

  policiesHeading: "How Organization Login Policies Apply Across Chains",
  policiesIntro:
    "Security rules configured under `Organization Settings` take effect differently across login/authorization, Refresh Token rotation, and gateway verification. Review the matrix below when designing session TTLs and re-authentication flows.",
  policiesColItem: "Organization Policy",
  policiesColAuthorize: "Login & Authorize (`/oauth2/authorize`)",
  policiesColRefresh: "Refresh Token (`/oauth2/token`)",
  policiesColGateway: "Gateway Verify & Introspect (`Gateway Policies`)",
  policiesRowMfaItem: "Require MFA (`require_mfa`)",
  policiesRowMfaAuthorize:
    "Checks `UserHasMFAOrPasskey` and requires a strong MFA/Passkey ACR on the session. Prompts for MFA step-up interactively, or returns `access_denied` when `prompt=none`.",
  policiesRowMfaRefresh:
    "Strictly enforced: revokes and rejects the Refresh Token immediately if `UserHasMFAOrPasskey` is false or the original token ACR is not MFA/Passkey. Enabling `require_mfa` in console also immediately revokes existing org Refresh Tokens.",
  policiesRowMfaGateway:
    "Strictly enforced: Gateway Verify rejects active org members lacking MFA/Passkey (`!UserHasMFAOrPasskey`) with `401`, in addition to checking token status, `access_version`, and explicit gateway policy `acr` / claim rules.",
  policiesRowMethodsItem: "Allowed Login Methods (4 Org Flags)",
  policiesRowMethodsAuthorize:
    "Controls the 4 actual org login flags: `password`, `magic_link`, `passkey`, and `qr_login` (note: email/SMS OTP is NOT an org login policy flag). Enforced in real time during org login and interactive `/oauth2/authorize`.",
  policiesRowMethodsRefresh:
    "Strictly enforced: revokes and rejects the Refresh Token when `tokenOrgID != \"\"` and the original authentication ACR corresponds to a disallowed login method.",
  policiesRowMethodsGateway:
    "Validates token state, active org/member status, and `access_version`; does not re-evaluate login method flags on already-issued Access Tokens.",
  policiesRowIpItem: "IP Allowlist (IPv4/IPv6 CIDR)",
  policiesRowIpAuthorize:
    "Supports IPv4 and IPv6 CIDR ranges; Org Owner and Platform Admins are exempt. Strictly enforced on login and interactive `/oauth2/authorize`; `prompt=none` silent authorize does NOT re-check the IP allowlist.",
  policiesRowIpRefresh:
    "Existing refresh flows enforce active org/member status and `access_version`; trigger forced sign-out if immediate eviction of pre-existing sessions is required.",
  policiesRowIpGateway:
    "Does NOT re-check org IP allowlists (validates active org/member status and `access_version` only); apply reverse proxy or edge firewall rules if network-level blocking is needed at the gateway.",
  policiesRowTimeItem: "Login Time Window",
  policiesRowTimeAuthorize:
    "Configured via inclusive `HH:MM` start/end (supports overnight windows such as `22:00`–`06:00`), ISO weekdays `1–7` (default `1–5`), and IANA timezone (default `Asia/Shanghai`). Org Owner and Platform Admins are exempt. Enforced on login and interactive `/oauth2/authorize`; `prompt=none` silent authorize does NOT re-check.",
  policiesRowTimeRefresh:
    "New time windows apply to subsequent logins and interactive authorizations; active refresh flows remain governed by org/member status and `access_version`.",
  policiesRowTimeGateway:
    "Does NOT re-check org login time windows (validates token state, org/member active status, and `access_version` only).",
  policiesRowManagedItem: "Managed Accounts",
  policiesRowManagedAuthorize:
    "Must sign in via org login (`/login?tab=org` or `/login?tab=org_email`), Passkey, or org magic link (standard password/email-OTP/SMS-OTP blocked); unverified accounts (`!email_verified`) are limited to `HomeOrgID` apps and the first-party portal.",
  policiesRowManagedRefresh:
    "Refresh Tokens are immediately rejected if the owning org is disabled or the managed account is suspended.",
  policiesRowManagedGateway:
    "Introspection and gateway verification immediately fail (`401` / `active: false`) if the owning org or member is disabled.",
  policiesRowRestrictItem: "Restrict App Login to Org Members (`restrict_app_login_to_org`)",
  policiesRowRestrictAuthorize:
    "Requires active membership in the owning organization AND `session.ActiveOrgID == orgID` on `/oauth2/authorize`; otherwise returns `access_denied`.",
  policiesRowRestrictRefresh:
    "Enabling this flag immediately revokes existing org Refresh Tokens; refresh also fails immediately once a member is removed or disabled.",
  policiesRowRestrictGateway:
    "Gateway and introspection immediately block requests once membership becomes inactive or `access_version` increments.",
  policiesNoteTitle: "Enforcement Timing & Session Tightening Advice",
  policiesNoteDesc:
    "Enabling `require_mfa` or `restrict_app_login_to_org` immediately revokes existing org Refresh Tokens, and tightening allowed login methods rejects non-compliant org Refresh Tokens on next refresh. Because IP allowlist and time-window edits do not auto-evict existing browser sessions, pair them with short Access Token TTLs (15 min) and forced sign-out when immediate eviction is required.",

  lifecycleHeading: "App Review, Sensitive Revocation, Delegation & Audit Boundaries",
  lifecycleIntro:
    "Organization apps managed under `Applications` follow a review lifecycle. Only apps in the `approved` state can perform OIDC authorization, token exchange, secret rotation, and M2M token issuance.",
  lifecycleColStatus: "Review Status",
  lifecycleColMeaning: "Meaning",
  lifecycleColEffect: "Impact on Authorization & Tokens",
  lifecycleColAction: "Recommended Action",
  lifecycleRowPendingStatus: "pending_review",
  lifecycleRowPendingMeaning: "Pending review (newly created or reverted after a sensitive edit)",
  lifecycleRowPendingEffect:
    "Authorization and token endpoints reject requests (`400 application not approved` on `authorization_code`/`refresh_token`; `401 invalid client credentials` on `client_credentials`/`revoke`/`introspect`). If reverted from `approved`, existing tokens are revoked.",
  lifecycleRowPendingAction: "Wait for platform administrator approval before resuming traffic.",
  lifecycleRowApprovedStatus: "approved",
  lifecycleRowApprovedMeaning: "Approved and active",
  lifecycleRowApprovedEffect: "Full OIDC login, token refresh, secret rotation, M2M, and gateway verification enabled.",
  lifecycleRowApprovedAction: "Normal production operation; evaluate token impact before editing sensitive fields, tightening scope, or rotating secrets.",
  lifecycleRowRejectedStatus: "rejected",
  lifecycleRowRejectedMeaning: "Review rejected",
  lifecycleRowRejectedEffect: "Authorization and token issuance are blocked.",
  lifecycleRowRejectedAction: "Check the rejection reason in `Applications`, fix settings, and resubmit.",
  lifecycleRowDisabledStatus: "disabled",
  lifecycleRowDisabledMeaning: "Disabled",
  lifecycleRowDisabledEffect: "Blocks all authorization, refresh, and token verification for this app.",
  lifecycleRowDisabledAction: "Re-enable once security checks pass, or decommission client integrations.",
  lifecycleWarningTitle:
    "Critical Warning: Sensitive Edits on Approved Apps Revert Status & Revoke All Tokens",
  lifecycleWarningDesc:
    "Modifying any sensitive configuration on an `approved` organization app automatically reverts status to `pending_review`, increments `AccessEpoch`, and revokes all existing Refresh & Access tokens: (1) `redirect_uris` or `post_logout_redirect_uris` (compared order-sensitively—even reordering existing URIs triggers `pending_review` and revocation!); (2) `frontchannel_logout_uri`; (3) enabling `allow_get_session_logout` (`false -> true` only; disabling `true -> false` does NOT trigger re-review or revocation); (4) `scopes`, `grant_types`, `allowed_audiences`; (5) relaxing `access_scope` (e.g., `restricted_groups` to `org_members` or `all_users`).",
  lifecycleNonRevertSubHeading: "Non-Reverting Operations That Still Impact Active Tokens",
  lifecycleNonRevertBullets: [
    "Tightening `access_scope` or modifying bound `access-groups`: Does NOT revert status to `pending_review`, but STILL bumps `AccessEpoch` and revokes all existing Refresh & Access tokens for the app.",
    "Rotating Client Secret (`sec_<32hex>`): Requires `approved` status; bumps `AccessEpoch` (immediately invalidating active M2M and user Access Tokens on introspection/gateway) WITHOUT resetting review status and WITHOUT revoking Refresh Tokens. Coordinate secret rollout across backend instances.",
    "Metadata-only edits (app name, icon, description) or disabling `allow_get_session_logout` (`true -> false`): Neither reverts review status nor revokes tokens.",
  ],
  lifecycleDelegateSubHeading: "Delegated App / Group Admin Boundaries (`read` / `manage`)",
  lifecycleDelegateBullets: [
    "Read delegate (`read`): View-only access to delegated app/group configuration and app-scoped operation logs.",
    "Manage delegate (`manage`): Can edit delegated app settings, rotate `client_secret`, manage custom groups, single-user ACLs, and App RBAC, and view app-scoped access logs—cannot create or delete apps, manage delegate assignments, or manage `Gateway Policies` / `API Resources`.",
  ],
  lifecycleAuditTitle: "Audit Log Visibility Boundary (Org Logs vs. Platform Logs vs. Gateway Verify)",
  lifecycleAuditDesc:
    "Organization `Audit & Access Logs` (`org_access_logs`) record organization management operations only (app CRUD, ACL edits, App RBAC changes, gateway policy CRUD, member/group/org settings). Runtime OIDC `authorize`, `token`, and `refresh` events are recorded in Platform Audit Logs (Platform Admin only). Gateway Verify requests (`/api/gateway/verify` and `/api/orgs/{orgId}/gateway/verify`) do not write audit logs—rely on reverse proxy access logs and HTTP status codes for runtime observability.",

  spaCorsHeading: "CORS Restrictions, SPA Architecture (BFF) & Account Center",
  spaSubHeading: "CORS Policy & Pure Frontend SPA Architecture",
  spaParagraphs: [
    "MySSO does not enable cross-origin CORS on `/oauth2/token` for arbitrary third-party frontend origins, and confidential clients must never expose `client_secret` in browser bundles or mobile app binaries.",
  ],
  spaBullets: [
    "Single-page apps (React, Vue, Angular) and mobile WebViews MUST route OAuth callbacks, code exchange, and Refresh Token rotation through a dedicated BFF (Backend-for-Frontend) server.",
    "Maintain browser-to-BFF sessions with `HttpOnly`, `Secure`, and properly scoped `SameSite` cookies instead of storing raw Access Tokens or Refresh Tokens in `localStorage` or `sessionStorage`.",
    "For browser logout, navigate to your BFF logout endpoint, which clears the BFF cookie and issues a 302 redirect to `GET /oauth2/logout` with an unexpired `id_token_hint` (or `client_id` if expired).",
  ],
  consentSubHeading: "User Account Center Visibility & Consent Revocation",
  consentParagraphs: [
    "End users can inspect their authorized applications in MySSO Account Center and revoke consent for any application at any time. Your application should treat consent revocation as a normal runtime event:",
  ],
  consentBullets: [
    "Existing grants invalidated: Revoking consent invalidates active authorization grants and forces fresh authentication.",
    "Re-consent required on next sign-in: The next `/oauth2/authorize` visit prompts the user for consent again (or returns `consent_required` when `prompt=none` is passed).",
    "Logout fallback impact: Once consent is revoked, `GET /oauth2/logout` without `id_token_hint` no longer qualifies for silent logout and redirects to the logout confirmation page.",
  ],
};
