import { Alert, Descriptions, Space, Table, Typography } from "antd";
import type { TFunction } from "i18next";
import { getPreferredBackendOrigin } from "../../../api/client";
import { CodePanel } from "../../developer/components/common/CodePanel";
import {
  getAvailableScopes,
  getScopeDisplayMeta,
} from "../../developer/components/DocsManual/manualMarkdown";
import type { ScopeDefinition } from "../../../types/rbac";
import type { HelpDocItem } from "../../user/help/types";

export type OrgManualScopeItem = ScopeDefinition & {
  enabled: boolean;
  developer_selectable: boolean;
};

function renderParagraphs(items: string[]) {
  return (
    <Space direction="vertical" size={10} style={{ width: "100%" }}>
      {items.map((item) => (
        <Typography.Paragraph key={item} style={{ marginBottom: 0 }}>
          {item}
        </Typography.Paragraph>
      ))}
    </Space>
  );
}

function mdCode(lang: string, code: string) {
  return `\`\`\`${lang}\n${code.trim()}\n\`\`\``;
}

function mdList(items: string[]) {
  return items.map((item) => `- ${item}`).join("\n");
}

function mdKVTable(headers: [string, string], rows: Array<[string, string]>) {
  return [
    `| ${headers[0]} | ${headers[1]} |`,
    `| --- | --- |`,
    ...rows.map(([k, v]) => `| ${k} | ${v.replace(/\|/g, "\\|")} |`),
  ].join("\n");
}

function mdTable(headers: string[], rows: string[][]) {
  return [
    `| ${headers.join(" | ")} |`,
    `| ${headers.map(() => "---").join(" | ")} |`,
    ...rows.map(
      (row) => `| ${row.map((cell) => cell.replace(/\|/g, "\\|")).join(" | ")} |`,
    ),
  ].join("\n");
}

export function buildOrgManualDocs(
  scopes: OrgManualScopeItem[],
  t: TFunction,
): HelpDocItem[] {
  const availableScopes = getAvailableScopes(scopes);
  const supportedScopeKeys = availableScopes
    .filter((item) => item.enabled !== false)
    .map((item) => item.key)
    .join(" ");

  const issuer = getPreferredBackendOrigin();
  const discoveryURL = `${issuer}/.well-known/openid-configuration`;
  const jwksURL = `${issuer}/.well-known/jwks.json`;
  const tokenURL = `${issuer}/oauth2/token`;
  const userInfoURL = `${issuer}/oauth2/userinfo`;
  const browserLogoutURL = `${issuer}/oauth2/logout`;
  const apiLogoutURL = `${issuer}/api/auth/logout`;
  const authorizeURL = `${issuer}/oauth2/authorize`;
  const introspectionURL = `${issuer}/api/gateway/introspect`;
  const revocationURL = `${issuer}/oauth2/revoke`;
  const platformGatewayVerifyURL = `${issuer}/api/gateway/verify`;
  const orgGatewayVerifyURL = `${issuer}/api/orgs/{orgId}/gateway/verify`;
  const appPermissionsURL = `${issuer}/api/app/permissions`;
  const appM2MPermissionsURL = `${issuer}/api/app/users/{userId}/permissions`;

  const appPermissionsResponseExample = `{
  "app_id": "app_01J...",
  "client_id": "your-client-id",
  "user_id": "usr_01J...",
  "roles": [
    { "id": "arole_01J...", "code": "order_manager", "name": "Order Manager" }
  ],
  "permissions": ["order:menu", "order:list", "order:approve"],
  "resource_tree": [
    {
      "id": "ares_01J...",
      "code": "order:menu",
      "name": "Orders",
      "type": "menu",
      "path": "/orders",
      "sort_order": 1,
      "enabled": true,
      "children": [
        {
          "id": "ares_01K...",
          "code": "order:approve",
          "name": "Approve Order",
          "type": "button",
          "sort_order": 1,
          "enabled": true
        }
      ]
    }
  ]
}`;

  const authorizeExample = `${authorizeURL}?client_id=your-client-id&redirect_uri=${encodeURIComponent(
    "https://client.example.com/callback",
  )}&response_type=code&scope=${encodeURIComponent(
    "openid email profile",
  )}&state=your-random-state&nonce=your-random-nonce&code_challenge=your-code-challenge&code_challenge_method=S256`;

  const tokenExample = `POST ${tokenURL}
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&
client_id=your-client-id&
client_secret=your-client-secret&
code=authorization-code-from-callback&
redirect_uri=${encodeURIComponent("https://client.example.com/callback")}&
code_verifier=your-code-verifier`;

  const tokenBasicExample = `POST ${tokenURL}
Authorization: Basic base64(client_id:client_secret)
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&
code=authorization-code-from-callback&
redirect_uri=${encodeURIComponent("https://client.example.com/callback")}&
code_verifier=your-code-verifier`;

  const tokenResponseExample = `{
  "token_type": "Bearer",
  "expires_in": 3600,
  "access_token": "access-token",
  "id_token": "id-token",
  "refresh_token": "refresh-token",
  "scope": "openid email profile"
}`;

  const refreshExample = `POST ${tokenURL}
Content-Type: application/x-www-form-urlencoded

grant_type=refresh_token&
client_id=your-client-id&
client_secret=your-client-secret&
refresh_token=refresh-token-from-previous-response`;

  const clientCredentialsExample = `POST ${tokenURL}
Content-Type: application/x-www-form-urlencoded

grant_type=client_credentials&
client_id=your-client-id&
client_secret=your-client-secret&
audience=https://api.example.com/orders&
scope=gateway.read`;

  const userInfoExample = `GET ${userInfoURL}
Authorization: Bearer access-token

{
  "sub": "user-unique-id",
  "email": "user@example.com",
  "email_verified": true,
  "name": "Display Name",
  "gender": "male",
  "picture": "${issuer}/uploads/avatars/avatar.webp",
  "locale": "zh-CN"
}`;

  const tokenCurlExample = `curl -X POST "${tokenURL}" \\
  -H "Content-Type: application/x-www-form-urlencoded" \\
  -d "grant_type=authorization_code" \\
  -d "client_id=your-client-id" \\
  -d "client_secret=your-client-secret" \\
  -d "code=authorization-code-from-callback" \\
  -d "redirect_uri=https%3A%2F%2Fclient.example.com%2Fcallback" \\
  -d "code_verifier=your-code-verifier"`;

  const refreshCurlExample = `curl -X POST "${tokenURL}" \\
  -H "Content-Type: application/x-www-form-urlencoded" \\
  -d "grant_type=refresh_token" \\
  -d "client_id=your-client-id" \\
  -d "client_secret=your-client-secret" \\
  -d "refresh_token=refresh-token-from-previous-response"`;

  const clientCredentialsCurlExample = `curl -X POST "${tokenURL}" \\
  -H "Content-Type: application/x-www-form-urlencoded" \\
  -d "grant_type=client_credentials" \\
  -d "client_id=your-client-id" \\
  -d "client_secret=your-client-secret" \\
  -d "audience=https://api.example.com/orders" \\
  -d "scope=gateway.read"`;

  const userInfoCurlExample = `curl -X GET "${userInfoURL}" \\
  -H "Authorization: Bearer access-token"`;

  const introspectionCurlExample = `curl -X POST "${introspectionURL}" \\
  -u "your-client-id:your-client-secret" \\
  -H "Content-Type: application/x-www-form-urlencoded" \\
  -d "token=access-token"`;

  const revocationCurlExample = `curl -X POST "${revocationURL}" \\
  -u "your-client-id:your-client-secret" \\
  -H "Content-Type: application/x-www-form-urlencoded" \\
  -d "token=refresh-token"`;

  const logoutExample = `GET ${browserLogoutURL}?id_token_hint=id-token&post_logout_redirect_uri=${encodeURIComponent(
    "https://client.example.com/logout/callback",
  )}`;

  const gatewayVerifyCurlExample = `curl -X GET "${orgGatewayVerifyURL}" \\
  -H "X-Gateway-Secret: your-gateway-secret" \\
  -H "Authorization: Bearer access-token" \\
  -H "X-Original-URI: /api/v1/orders" \\
  -H "X-Original-Method: GET"`;

  const accessDeniedCallbackExample = `GET https://client.example.com/callback?error=access_denied&error_description=${encodeURIComponent(
    "current account cannot access this app",
  )}&state=your-random-state`;

  const shortestSteps = (["1", "2", "3", "4", "5", "6", "7", "8"] as const).map(
    (step) => t(`docsManual.steps.${step}`),
  );
  const redirectRules = (["1", "2", "3"] as const).map((item) =>
    t(`docsManual.redirectRules.items.${item}`),
  );
  const thirdPartyTemplates = (
    ["openlist", "grafana", "authentik"] as const
  ).map((item) => ({
    title: t(`docsManual.thirdPartyTemplates.items.${item}.title`),
    body: t(`docsManual.thirdPartyTemplates.items.${item}.body`),
  }));
  const refreshTokenNotes = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.refreshToken.notes.${item}`),
  );
  const clientCredentialsNotes = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.clientCredentials.notes.${item}`),
  );
  const idTokenChecklist = (["1", "2", "3", "4", "5", "6"] as const).map(
    (item) => t(`docsManual.idTokenChecklist.items.${item}`),
  );
  const claimUsageGuidance = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.claimUsage.items.${item}`),
  );
  const mappingGuidance = (["1", "2", "3"] as const).map((item) =>
    t(`docsManual.mapping.items.${item}`),
  );
  const accessControlBasics = (["1", "2", "3", "4", "5", "6", "7"] as const).map(
    (item) => t(`docsManual.accessControl.items.${item}`),
  );
  const accessRestrictionBehavior = (["1", "2", "3", "4", "5"] as const).map(
    (item) => t(`docsManual.accessRestrictions.items.${item}`),
  );
  const denialHandling = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.denialHandling.items.${item}`),
  );
  const tokenInvalidation = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.tokenInvalidation.items.${item}`),
  );
  const accessDeniedCallbackNotes = (["1", "2", "3"] as const).map((item) =>
    t(`docsManual.accessDeniedCallback.items.${item}`),
  );
  const accessBoundaryNotes = (["1", "2", "3"] as const).map((item) =>
    t(`docsManual.accessBoundary.items.${item}`),
  );
  const resourceServerNotes = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.resourceServer.items.${item}`),
  );
  const troubleshootingNotes = (["1", "2", "3", "4"] as const).map((item) =>
    t(`docsManual.troubleshooting.items.${item}`),
  );
  const launchChecklist = (["1", "2", "3", "4", "5", "6"] as const).map(
    (item) => t(`docsManual.launchChecklist.items.${item}`),
  );

  const orgContextNotes = (["1", "2", "3"] as const).map((item) =>
    t(`docsManual.orgContext.items.${item}`),
  );
  const userInfoClaims = [
    {
      key: "sub",
      source: t("docsManual.claimSources.always"),
      description: t("docsManual.claimDescriptions.sub"),
      notes: t("docsManual.claimNotes.sub"),
    },
    {
      key: "name",
      source: "profile",
      description: t("docsManual.claimDescriptions.name"),
      notes: t("docsManual.claimNotes.name"),
    },
    {
      key: "gender",
      source: "profile",
      description: t("docsManual.claimDescriptions.gender"),
      notes: t("docsManual.claimNotes.gender"),
    },
    {
      key: "picture",
      source: "profile",
      description: t("docsManual.claimDescriptions.picture"),
      notes: t("docsManual.claimNotes.picture"),
    },
    {
      key: "locale",
      source: "profile",
      description: t("docsManual.claimDescriptions.locale"),
      notes: t("docsManual.claimNotes.locale"),
    },
    {
      key: "email",
      source: "email",
      description: t("docsManual.claimDescriptions.email"),
      notes: t("docsManual.claimNotes.email"),
    },
    {
      key: "email_verified",
      source: "email",
      description: t("docsManual.claimDescriptions.emailVerified"),
      notes: t("docsManual.claimNotes.emailVerified"),
    },
    {
      key: "phone",
      source: "phone",
      description: t("docsManual.claimDescriptions.phone"),
      notes: t("docsManual.claimNotes.phone"),
    },
    {
      key: "country",
      source: "country",
      description: t("docsManual.claimDescriptions.country"),
      notes: t("docsManual.claimNotes.country"),
    },
    {
      key: "role",
      source: "role",
      description: t("docsManual.claimDescriptions.role"),
      notes: t("docsManual.claimNotes.role"),
    },
    {
      key: "org_id",
      source: "org / groups / roles",
      description: t("docsManual.claimDescriptions.orgId"),
      notes: t("docsManual.claimNotes.orgId"),
    },
    {
      key: "org_slug",
      source: "org",
      description: t("docsManual.claimDescriptions.orgSlug"),
      notes: t("docsManual.claimNotes.orgSlug"),
    },
    {
      key: "org_name",
      source: "org",
      description: t("docsManual.claimDescriptions.orgName"),
      notes: t("docsManual.claimNotes.orgName"),
    },
    {
      key: "org_departments",
      source: "org",
      description: t("docsManual.claimDescriptions.orgDepartments"),
      notes: t("docsManual.claimNotes.orgDepartments"),
    },
    {
      key: "org_groups",
      source: "groups",
      description: t("docsManual.claimDescriptions.orgGroups"),
      notes: t("docsManual.claimNotes.orgGroups"),
    },
    {
      key: "org_roles",
      source: "roles",
      description: t("docsManual.claimDescriptions.orgRoles"),
      notes: t("docsManual.claimNotes.orgRoles"),
    },
  ];

  const gatewayRequestHeaders = [
    {
      header: "X-Gateway-Secret",
      scope: t("docsManual.gatewayAuth.requestHeaders.secret"),
    },
    {
      header: "Authorization",
      scope: t("docsManual.gatewayAuth.requestHeaders.auth"),
    },
    {
      header: "X-Original-URI / X-Original-Method",
      scope: t("docsManual.gatewayAuth.requestHeaders.originalUri"),
    },
    {
      header: "X-Forwarded-Uri / X-Forwarded-Method",
      scope: t("docsManual.gatewayAuth.requestHeaders.forwardedUri"),
    },
  ];

  const gatewayResponseHeaders = [
    {
      header: "X-MySSO-User-Id",
      scope: t("docsManual.gatewayAuth.responseHeaders.userId"),
    },
    {
      header: "X-MySSO-Email",
      scope: t("docsManual.gatewayAuth.responseHeaders.email"),
    },
    {
      header: "X-MySSO-Role",
      scope: t("docsManual.gatewayAuth.responseHeaders.role"),
    },
    {
      header: "X-MySSO-Platform-Role",
      scope: t("docsManual.gatewayAuth.responseHeaders.platformRole"),
    },
    {
      header: "X-MySSO-Org-Roles",
      scope: t("docsManual.gatewayAuth.responseHeaders.orgRoles"),
    },
    {
      header: "X-MySSO-Org-Id",
      scope: t("docsManual.gatewayAuth.responseHeaders.orgId"),
    },
    {
      header: "X-MySSO-Client-Id",
      scope: t("docsManual.gatewayAuth.responseHeaders.clientId"),
    },
    {
      header: "X-MySSO-Scopes",
      scope: t("docsManual.gatewayAuth.responseHeaders.scopes"),
    },
    {
      header: "X-MySSO-Policy-Id",
      scope: t("docsManual.gatewayAuth.responseHeaders.policyId"),
    },
    {
      header: "X-MySSO-Token-Use",
      scope: t("docsManual.gatewayAuth.responseHeaders.tokenUse"),
    },
    {
      header: "X-MySSO-App-Roles",
      scope: t("docsManual.gatewayAuth.responseHeaders.appRoles"),
    },
    {
      header: "X-MySSO-App-Permissions",
      scope: t("docsManual.gatewayAuth.responseHeaders.appPermissions"),
    },
    {
      header: "X-MySSO-App-Permissions-Truncated",
      scope: t("docsManual.gatewayAuth.responseHeaders.appPermissionsTruncated"),
    },
  ];

  const idTokenClaims = [
    {
      key: "sub",
      source: t("docsManual.claimSources.always"),
      description: t("docsManual.claimDescriptions.idTokenSub"),
      notes: t("docsManual.claimNotes.idTokenSub"),
    },
    {
      key: "nonce",
      source: t("docsManual.claimSources.always"),
      description: t("docsManual.claimDescriptions.nonce"),
      notes: t("docsManual.claimNotes.nonce"),
    },
    {
      key: "auth_time",
      source: t("docsManual.claimSources.always"),
      description: t("docsManual.claimDescriptions.authTime"),
      notes: t("docsManual.claimNotes.authTime"),
    },
    {
      key: "acr",
      source: t("docsManual.claimSources.always"),
      description: t("docsManual.claimDescriptions.acr"),
      notes: t("docsManual.claimNotes.acr"),
    },
    ...userInfoClaims.slice(1),
  ];

  const commonErrors = (
    [
      "1",
      "2",
      "3",
      "4",
      "5",
      "6",
      "7",
      "8",
      "9",
      "10",
      "10a",
      "10b",
      "11",
      "12",
      "13",
      "14",
      "15",
    ] as const
  ).map((item) => ({
    code: t(`docsManual.errors.items.${item}.code`),
    reason: t(`docsManual.errors.items.${item}.reason`),
    action: t(`docsManual.errors.items.${item}.action`),
  }));

  const endpointRows: Array<[string, string]> = [
    ["Issuer", issuer],
    ["Discovery", discoveryURL],
    ["JWKS", jwksURL],
    ["Authorize", authorizeURL],
    ["Token", tokenURL],
    ["UserInfo", userInfoURL],
    ["Introspection", introspectionURL],
    ["Revocation", revocationURL],
    [t("docsManual.browserLogoutEndpoint"), browserLogoutURL],
    [t("docsManual.apiLogoutEndpoint"), apiLogoutURL],
    [t("docsManual.platformGatewayVerifyEndpoint"), platformGatewayVerifyURL],
    [t("docsManual.orgGatewayVerifyEndpoint"), orgGatewayVerifyURL],
    [t("docsManual.appPermissionsEndpoint"), appPermissionsURL],
    [t("docsManual.appM2MPermissionsEndpoint"), appM2MPermissionsURL],
  ];

  const discoveryRows: Array<[string, string]> = [
    ["authorization_endpoint", authorizeURL],
    ["token_endpoint", tokenURL],
    ["userinfo_endpoint", userInfoURL],
    ["revocation_endpoint", revocationURL],
    ["end_session_endpoint", browserLogoutURL],
    ["jwks_uri", jwksURL],
    ["scopes_supported", supportedScopeKeys],
    [
      "claims_supported",
      "sub iss aud exp iat auth_time nonce acr name gender picture locale email email_verified phone country role",
    ],
    ["response_types_supported", "code"],
    ["grant_types_supported", "authorization_code refresh_token client_credentials"],
    ["subject_types_supported", "public"],
    [
      "token_endpoint_auth_methods_supported",
      "client_secret_basic client_secret_post",
    ],
    ["id_token_signing_alg_values_supported", "RS256"],
    ["code_challenge_methods_supported", "S256"],
    ["frontchannel_logout_supported", "true"],
    ["frontchannel_logout_session_supported", "false"],
  ];

  const claimColumns = [
    {
      title: t("docsManual.claimColumns.claim"),
      dataIndex: "key",
      width: 140,
      render: (value: string) => (
        <Typography.Text code>{value}</Typography.Text>
      ),
    },
    {
      title: t("docsManual.claimColumns.scopeRequirement"),
      dataIndex: "source",
      width: 180,
    },
    {
      title: t("docsManual.claimColumns.description"),
      dataIndex: "description",
    },
    {
      title: t("docsManual.claimColumns.notes"),
      dataIndex: "notes",
    },
  ];

  return [
    {
      id: "quickstart",
      title: t("menu.docsQuickstart"),
      sections: [
        {
          id: "overview",
          heading: t("docsManual.overview"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.overviewDesc")}
              </Typography.Paragraph>
              <div className="developer-docs-scroll">
                <Descriptions
                  column={1}
                  bordered
                  size="small"
                  className="developer-docs-descriptions"
                >
                  {endpointRows.map(([label, val]) => (
                    <Descriptions.Item key={label} label={label}>
                      {val}
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </div>
              <Alert
                type="warning"
                showIcon
                title={t("docsManual.logoutAlertTitle")}
                description={t("docsManual.logoutAlertDesc")}
              />
            </Space>
          ),
          markdown: [
            t("docsManual.overviewDesc"),
            mdKVTable(["Endpoint", "URL"], endpointRows),
            `> **${t("docsManual.logoutAlertTitle")}**: ${t("docsManual.logoutAlertDesc")}`,
          ].join("\n\n"),
        },
        {
          id: "shortest-steps",
          heading: t("docsManual.shortestSteps"),
          content: renderParagraphs(shortestSteps),
          markdown: mdList(shortestSteps),
        },
        {
          id: "discovery",
          heading: t("docsManual.discovery.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.discovery.desc")}
              </Typography.Paragraph>
              <div className="developer-docs-scroll">
                <Descriptions
                  column={1}
                  bordered
                  size="small"
                  className="developer-docs-descriptions"
                >
                  {discoveryRows.map(([label, val]) => (
                    <Descriptions.Item key={label} label={label}>
                      {val}
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </div>
            </Space>
          ),
          markdown: [
            t("docsManual.discovery.desc"),
            mdKVTable(["Field", "Value"], discoveryRows),
          ].join("\n\n"),
        },
        {
          id: "redirect-rules",
          heading: t("docsManual.redirectRules.title"),
          content: renderParagraphs(redirectRules),
          markdown: mdList(redirectRules),
        },
        {
          id: "third-party-templates",
          heading: t("docsManual.thirdPartyTemplates.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.thirdPartyTemplates.desc")}
              </Typography.Paragraph>
              <div className="developer-docs-scroll">
                <Descriptions
                  column={1}
                  bordered
                  size="small"
                  className="developer-docs-descriptions"
                >
                  {thirdPartyTemplates.map((item) => (
                    <Descriptions.Item key={item.title} label={item.title}>
                      {item.body}
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </div>
            </Space>
          ),
          markdown: [
            t("docsManual.thirdPartyTemplates.desc"),
            mdKVTable(
              ["Application", "Configuration"],
              thirdPartyTemplates.map((item) => [item.title, item.body]),
            ),
          ].join("\n\n"),
        },
      ],
    },
    {
      id: "auth-tokens",
      title: t("menu.docsAuthTokens"),
      sections: [
        {
          id: "auth-request",
          heading: t("docsManual.authRequestExample"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.authRequestDesc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={authorizeExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.authRequestDesc"),
            mdCode("http", authorizeExample),
          ].join("\n\n"),
        },
        {
          id: "token-exchange",
          heading: t("docsManual.tokenExchange"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.tokenExchangeDesc")}
              </Typography.Paragraph>
              <Alert
                type="info"
                showIcon
                title={t("docsManual.clientAuth.title")}
                description={t("docsManual.clientAuth.desc")}
              />
              <CodePanel language="http" code={tokenExample} />
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.tokenBasicDesc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={tokenBasicExample} />
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.tokenResponseDesc")}
              </Typography.Paragraph>
              <CodePanel language="json" code={tokenResponseExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.tokenExchangeDesc"),
            `> **${t("docsManual.clientAuth.title")}**: ${t("docsManual.clientAuth.desc")}`,
            mdCode("http", tokenExample),
            t("docsManual.tokenBasicDesc"),
            mdCode("http", tokenBasicExample),
            t("docsManual.tokenResponseDesc"),
            mdCode("json", tokenResponseExample),
          ].join("\n\n"),
        },
        {
          id: "refresh-token",
          heading: t("docsManual.refreshToken.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.refreshToken.desc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={refreshExample} />
              {renderParagraphs(refreshTokenNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.refreshToken.desc"),
            mdCode("http", refreshExample),
            mdList(refreshTokenNotes),
          ].join("\n\n"),
        },
        {
          id: "client-credentials",
          heading: t("docsManual.clientCredentials.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.clientCredentials.desc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={clientCredentialsExample} />
              {renderParagraphs(clientCredentialsNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.clientCredentials.desc"),
            mdCode("http", clientCredentialsExample),
            mdList(clientCredentialsNotes),
          ].join("\n\n"),
        },
        {
          id: "userinfo",
          heading: t("docsManual.userinfoExampleTitle"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.userinfoExampleDesc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={userInfoExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.userinfoExampleDesc"),
            mdCode("http", userInfoExample),
          ].join("\n\n"),
        },
        {
          id: "curl-examples",
          heading: t("docsManual.curlExamples.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.curlExamples.desc")}
              </Typography.Paragraph>
              <Typography.Text strong>
                {t("docsManual.curlExamples.token")}
              </Typography.Text>
              <CodePanel language="bash" code={tokenCurlExample} />
              <Typography.Text strong>
                {t("docsManual.curlExamples.refresh")}
              </Typography.Text>
              <CodePanel language="bash" code={refreshCurlExample} />
              <Typography.Text strong>
                {t("docsManual.curlExamples.clientCredentials")}
              </Typography.Text>
              <CodePanel language="bash" code={clientCredentialsCurlExample} />
              <Typography.Text strong>
                {t("docsManual.curlExamples.userinfo")}
              </Typography.Text>
              <CodePanel language="bash" code={userInfoCurlExample} />
              <Typography.Text strong>
                {t("docsManual.curlExamples.introspection")}
              </Typography.Text>
              <CodePanel language="bash" code={introspectionCurlExample} />
              <Typography.Text strong>
                {t("docsManual.curlExamples.revocation")}
              </Typography.Text>
              <CodePanel language="bash" code={revocationCurlExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.curlExamples.desc"),
            `### ${t("docsManual.curlExamples.token")}\n\n${mdCode("bash", tokenCurlExample)}`,
            `### ${t("docsManual.curlExamples.refresh")}\n\n${mdCode("bash", refreshCurlExample)}`,
            `### ${t("docsManual.curlExamples.clientCredentials")}\n\n${mdCode("bash", clientCredentialsCurlExample)}`,
            `### ${t("docsManual.curlExamples.userinfo")}\n\n${mdCode("bash", userInfoCurlExample)}`,
            `### ${t("docsManual.curlExamples.introspection")}\n\n${mdCode("bash", introspectionCurlExample)}`,
            `### ${t("docsManual.curlExamples.revocation")}\n\n${mdCode("bash", revocationCurlExample)}`,
          ].join("\n\n"),
        },
        {
          id: "id-token-checklist",
          heading: t("docsManual.idTokenChecklist.title"),
          content: renderParagraphs(idTokenChecklist),
          markdown: mdList(idTokenChecklist),
        },
      ],
    },
    {
      id: "scopes-claims",
      title: t("menu.docsScopesClaims"),
      sections: [
        {
          id: "scope-mechanism",
          heading: t("docsManual.scopeMechanism"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Alert type="info" showIcon title={t("docsManual.scopeAlert")} />
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.scopeDesc")}
              </Typography.Paragraph>
              <Table
                rowKey="key"
                pagination={false}
                scroll={{ x: 760 }}
                columns={[
                  {
                    title: t("docsManual.scopeColumns.scope"),
                    dataIndex: "key",
                    width: 180,
                    render: (value: string) => (
                      <Typography.Text code>{value}</Typography.Text>
                    ),
                  },
                  {
                    title: t("docsManual.scopeColumns.displayName"),
                    dataIndex: "display_name",
                    width: 180,
                    render: (_value: string, record: ScopeDefinition) =>
                      getScopeDisplayMeta(record, t).displayName,
                  },
                  {
                    title: t("docsManual.scopeColumns.description"),
                    dataIndex: "description",
                    render: (_value: string, record: ScopeDefinition) =>
                      getScopeDisplayMeta(record, t).description,
                  },
                ]}
                dataSource={availableScopes}
              />
            </Space>
          ),
          markdown: [
            `> ${t("docsManual.scopeAlert")}`,
            t("docsManual.scopeDesc"),
            mdTable(
              [
                t("docsManual.scopeColumns.scope"),
                t("docsManual.scopeColumns.displayName"),
                t("docsManual.scopeColumns.description"),
              ],
              availableScopes.map((item) => {
                const meta = getScopeDisplayMeta(item, t);
                return [`\`${item.key}\``, meta.displayName, meta.description];
              }),
            ),
          ].join("\n\n"),
        },
        {
          id: "org-context",
          heading: t("docsManual.orgContext.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.orgContext.desc")}
              </Typography.Paragraph>
              {renderParagraphs(orgContextNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.orgContext.desc"),
            mdList(orgContextNotes),
          ].join("\n\n"),
        },
        {
          id: "claim-contract",
          heading: t("docsManual.claimContract"),
          content: (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Alert
                type="warning"
                showIcon
                title={t("docsManual.claimAlertTitle")}
                description={t("docsManual.claimAlertDesc")}
              />
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.userinfoClaimsDesc")}
              </Typography.Paragraph>
              <Table
                rowKey="key"
                pagination={false}
                scroll={{ x: 960 }}
                columns={claimColumns}
                dataSource={userInfoClaims}
              />
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.idTokenClaimsDesc")}
              </Typography.Paragraph>
              <Table
                rowKey="key"
                pagination={false}
                scroll={{ x: 960 }}
                columns={claimColumns}
                dataSource={idTokenClaims}
              />
            </Space>
          ),
          markdown: [
            `> **${t("docsManual.claimAlertTitle")}**: ${t("docsManual.claimAlertDesc")}`,
            t("docsManual.userinfoClaimsDesc"),
            mdTable(
              [
                t("docsManual.claimColumns.claim"),
                t("docsManual.claimColumns.scopeRequirement"),
                t("docsManual.claimColumns.description"),
                t("docsManual.claimColumns.notes"),
              ],
              userInfoClaims.map((c) => [
                `\`${c.key}\``,
                c.source,
                c.description,
                c.notes,
              ]),
            ),
            t("docsManual.idTokenClaimsDesc"),
            mdTable(
              [
                t("docsManual.claimColumns.claim"),
                t("docsManual.claimColumns.scopeRequirement"),
                t("docsManual.claimColumns.description"),
                t("docsManual.claimColumns.notes"),
              ],
              idTokenClaims.map((c) => [
                `\`${c.key}\``,
                c.source,
                c.description,
                c.notes,
              ]),
            ),
          ].join("\n\n"),
        },
        {
          id: "claim-usage",
          heading: t("docsManual.claimUsage.title"),
          content: renderParagraphs(claimUsageGuidance),
          markdown: mdList(claimUsageGuidance),
        },
        {
          id: "mapping",
          heading: t("docsManual.mapping.title"),
          content: renderParagraphs(mappingGuidance),
          markdown: mdList(mappingGuidance),
        },
        {
          id: "account-binding",
          heading: t("docsManual.accountBinding.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accountBinding.desc")}
              </Typography.Paragraph>
              <Table
                pagination={false}
                scroll={{ x: 900 }}
                columns={[
                  {
                    title: t("docsManual.accountBinding.columns.field"),
                    dataIndex: "field",
                    width: 180,
                    render: (value: string) => (
                      <Typography.Text code>{value}</Typography.Text>
                    ),
                  },
                  {
                    title: t(
                      "docsManual.accountBinding.columns.recommendation",
                    ),
                    dataIndex: "recommendation",
                    width: 200,
                  },
                  {
                    title: t("docsManual.accountBinding.columns.reason"),
                    dataIndex: "reason",
                  },
                ]}
                dataSource={(["sub", "email", "name", "phone"] as const).map(
                  (item) => ({
                    key: item,
                    field: t(`docsManual.accountBinding.rows.${item}.field`),
                    recommendation: t(
                      `docsManual.accountBinding.rows.${item}.recommendation`,
                    ),
                    reason: t(`docsManual.accountBinding.rows.${item}.reason`),
                  }),
                )}
              />
            </Space>
          ),
          markdown: [
            t("docsManual.accountBinding.desc"),
            mdTable(
              [
                t("docsManual.accountBinding.columns.field"),
                t("docsManual.accountBinding.columns.recommendation"),
                t("docsManual.accountBinding.columns.reason"),
              ],
              (["sub", "email", "name", "phone"] as const).map((item) => [
                `\`${t(`docsManual.accountBinding.rows.${item}.field`)}\``,
                t(`docsManual.accountBinding.rows.${item}.recommendation`),
                t(`docsManual.accountBinding.rows.${item}.reason`),
              ]),
            ),
          ].join("\n\n"),
        },
      ],
    },
    {
      id: "logout-session",
      title: t("menu.docsLogoutSession"),
      sections: [
        {
          id: "logout-model",
          heading: t("docsManual.logoutModel"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.logoutDesc")}
              </Typography.Paragraph>
              <Descriptions column={1} bordered size="small">
                <Descriptions.Item label={t("docsManual.browserLogoutTitle")}>
                  {t("docsManual.browserLogoutDesc")}
                </Descriptions.Item>
                <Descriptions.Item label={t("docsManual.apiLogoutTitle")}>
                  {t("docsManual.apiLogoutDesc")}
                </Descriptions.Item>
                <Descriptions.Item label={t("docsManual.logoutRedirectDiffTitle")}>
                  {t("docsManual.logoutRedirectDiffDesc")}
                </Descriptions.Item>
              </Descriptions>
            </Space>
          ),
          markdown: [
            t("docsManual.logoutDesc"),
            mdKVTable(
              ["Mode", "Description"],
              [
                [
                  t("docsManual.browserLogoutTitle"),
                  t("docsManual.browserLogoutDesc"),
                ],
                [t("docsManual.apiLogoutTitle"), t("docsManual.apiLogoutDesc")],
                [
                  t("docsManual.logoutRedirectDiffTitle"),
                  t("docsManual.logoutRedirectDiffDesc"),
                ],
              ],
            ),
          ].join("\n\n"),
        },
        {
          id: "logout-example",
          heading: t("docsManual.logoutExample.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.logoutExample.desc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={logoutExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.logoutExample.desc"),
            mdCode("http", logoutExample),
          ].join("\n\n"),
        },
        {
          id: "token-invalidation",
          heading: t("docsManual.tokenInvalidation.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.tokenInvalidation.desc")}
              </Typography.Paragraph>
              {renderParagraphs(tokenInvalidation)}
            </Space>
          ),
          markdown: [
            t("docsManual.tokenInvalidation.desc"),
            mdList(tokenInvalidation),
          ].join("\n\n"),
        },
      ],
    },
    {
      id: "access-control",
      title: t("menu.docsAccessControl"),
      sections: [
        {
          id: "access-control-basics",
          heading: t("docsManual.accessControl.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accessControl.desc")}
              </Typography.Paragraph>
              {renderParagraphs(accessControlBasics)}
            </Space>
          ),
          markdown: [
            t("docsManual.accessControl.desc"),
            mdList(accessControlBasics),
          ].join("\n\n"),
        },
        {
          id: "access-restrictions",
          heading: t("docsManual.accessRestrictions.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accessRestrictions.desc")}
              </Typography.Paragraph>
              {renderParagraphs(accessRestrictionBehavior)}
            </Space>
          ),
          markdown: [
            t("docsManual.accessRestrictions.desc"),
            mdList(accessRestrictionBehavior),
          ].join("\n\n"),
        },
        {
          id: "access-behavior",
          heading: t("docsManual.accessBehavior.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accessBehavior.desc")}
              </Typography.Paragraph>
              <Table
                pagination={false}
                scroll={{ x: 900 }}
                columns={[
                  {
                    title: t("docsManual.accessBehavior.columns.scenario"),
                    dataIndex: "scenario",
                    width: 280,
                  },
                  {
                    title: t("docsManual.accessBehavior.columns.behavior"),
                    dataIndex: "behavior",
                  },
                ]}
                dataSource={(["1", "2", "3", "4"] as const).map((item) => ({
                  key: item,
                  scenario: t(
                    `docsManual.accessBehavior.rows.${item}.scenario`,
                  ),
                  behavior: t(
                    `docsManual.accessBehavior.rows.${item}.behavior`,
                  ),
                }))}
              />
            </Space>
          ),
          markdown: [
            t("docsManual.accessBehavior.desc"),
            mdTable(
              [
                t("docsManual.accessBehavior.columns.scenario"),
                t("docsManual.accessBehavior.columns.behavior"),
              ],
              (["1", "2", "3", "4"] as const).map((item) => [
                t(`docsManual.accessBehavior.rows.${item}.scenario`),
                t(`docsManual.accessBehavior.rows.${item}.behavior`),
              ]),
            ),
          ].join("\n\n"),
        },
        {
          id: "denial-handling",
          heading: t("docsManual.denialHandling.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.denialHandling.desc")}
              </Typography.Paragraph>
              {renderParagraphs(denialHandling)}
            </Space>
          ),
          markdown: [
            t("docsManual.denialHandling.desc"),
            mdList(denialHandling),
          ].join("\n\n"),
        },
        {
          id: "access-denied-callback",
          heading: t("docsManual.accessDeniedCallback.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accessDeniedCallback.desc")}
              </Typography.Paragraph>
              <CodePanel language="http" code={accessDeniedCallbackExample} />
              {renderParagraphs(accessDeniedCallbackNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.accessDeniedCallback.desc"),
            mdCode("http", accessDeniedCallbackExample),
            mdList(accessDeniedCallbackNotes),
          ].join("\n\n"),
        },
        {
          id: "access-boundary",
          heading: t("docsManual.accessBoundary.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accessBoundary.desc")}
              </Typography.Paragraph>
              {renderParagraphs(accessBoundaryNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.accessBoundary.desc"),
            mdList(accessBoundaryNotes),
          ].join("\n\n"),
        },
        {
          id: "resource-server",
          heading: t("docsManual.resourceServer.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.resourceServer.desc")}
              </Typography.Paragraph>
              {renderParagraphs(resourceServerNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.resourceServer.desc"),
            mdList(resourceServerNotes),
          ].join("\n\n"),
        },
        {
          id: "gateway-auth",
          heading: t("docsManual.gatewayAuth.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.gatewayAuth.desc")}
              </Typography.Paragraph>
              <Alert
                type="info"
                showIcon
                title={t("docsManual.gatewayAuth.endpointsTitle")}
                description={t("docsManual.gatewayAuth.endpointsDesc")}
              />
              <Typography.Text strong>
                {t("docsManual.gatewayAuth.requestHeadersTitle")}
              </Typography.Text>
              <Table
                rowKey="header"
                pagination={false}
                scroll={{ x: 760 }}
                columns={[
                  {
                    title: t("docsManual.gatewayAuth.columns.header"),
                    dataIndex: "header",
                    width: 260,
                    render: (value: string) => (
                      <Typography.Text code>{value}</Typography.Text>
                    ),
                  },
                  {
                    title: t("docsManual.gatewayAuth.columns.scope"),
                    dataIndex: "scope",
                  },
                ]}
                dataSource={gatewayRequestHeaders}
              />
              <Typography.Text strong>
                {t("docsManual.gatewayAuth.responseHeadersTitle")}
              </Typography.Text>
              <Table
                rowKey="header"
                pagination={false}
                scroll={{ x: 760 }}
                columns={[
                  {
                    title: t("docsManual.gatewayAuth.columns.header"),
                    dataIndex: "header",
                    width: 260,
                    render: (value: string) => (
                      <Typography.Text code>{value}</Typography.Text>
                    ),
                  },
                  {
                    title: t("docsManual.gatewayAuth.columns.scope"),
                    dataIndex: "scope",
                  },
                ]}
                dataSource={gatewayResponseHeaders}
              />
              <Typography.Text strong>
                {t("docsManual.gatewayAuth.curlTitle")}
              </Typography.Text>
              <CodePanel language="bash" code={gatewayVerifyCurlExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.gatewayAuth.desc"),
            `> **${t("docsManual.gatewayAuth.endpointsTitle")}**: ${t("docsManual.gatewayAuth.endpointsDesc")}`,
            `### ${t("docsManual.gatewayAuth.requestHeadersTitle")}\n\n${mdTable(
              [
                t("docsManual.gatewayAuth.columns.header"),
                t("docsManual.gatewayAuth.columns.scope"),
              ],
              gatewayRequestHeaders.map((item) => [`\`${item.header}\``, item.scope]),
            )}`,
            `### ${t("docsManual.gatewayAuth.responseHeadersTitle")}\n\n${mdTable(
              [
                t("docsManual.gatewayAuth.columns.header"),
                t("docsManual.gatewayAuth.columns.scope"),
              ],
              gatewayResponseHeaders.map((item) => [`\`${item.header}\``, item.scope]),
            )}`,
            `### ${t("docsManual.gatewayAuth.curlTitle")}\n\n${mdCode("bash", gatewayVerifyCurlExample)}`,
          ].join("\n\n"),
        },
        {
          id: "app-permissions",
          heading: t("docsManual.appPermissions.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.appPermissions.desc")}
              </Typography.Paragraph>
              <Typography.Text strong>
                {t("docsManual.appPermissions.userApiTitle")}
              </Typography.Text>
              <CodePanel
                language="bash"
                code={`curl -H "Authorization: Bearer <USER_ACCESS_TOKEN>" \\\n  ${issuer}/api/app/permissions`}
              />
              <Typography.Text strong>
                {t("docsManual.appPermissions.m2mApiTitle")}
              </Typography.Text>
              <CodePanel
                language="bash"
                code={`curl -u "<CLIENT_ID>:<CLIENT_SECRET>" \\\n  ${issuer}/api/app/users/<USER_ID>/permissions`}
              />
              <Typography.Text strong>
                {t("docsManual.appPermissions.responseTitle")}
              </Typography.Text>
              <CodePanel language="json" code={appPermissionsResponseExample} />
            </Space>
          ),
          markdown: [
            t("docsManual.appPermissions.desc"),
            `### ${t("docsManual.appPermissions.userApiTitle")}\n\n${mdCode("bash", `curl -H "Authorization: Bearer <USER_ACCESS_TOKEN>" \\\n  ${issuer}/api/app/permissions`)}`,
            `### ${t("docsManual.appPermissions.m2mApiTitle")}\n\n${mdCode("bash", `curl -u "<CLIENT_ID>:<CLIENT_SECRET>" \\\n  ${issuer}/api/app/users/<USER_ID>/permissions`)}`,
            `### ${t("docsManual.appPermissions.responseTitle")}\n\n${mdCode("json", appPermissionsResponseExample)}`,
          ].join("\n\n"),
        },
        {
          id: "account-center-status",
          heading: t("docsManual.accountCenterStatus.title"),
          content: (
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.accountCenterStatus.desc")}
              </Typography.Paragraph>
              <Table
                pagination={false}
                scroll={{ x: 760 }}
                columns={[
                  {
                    title: t("docsManual.accountCenterStatus.columns.status"),
                    dataIndex: "status",
                    width: 180,
                  },
                  {
                    title: t("docsManual.accountCenterStatus.columns.meaning"),
                    dataIndex: "meaning",
                  },
                ]}
                dataSource={(["normal", "restricted", "banned"] as const).map(
                  (item) => ({
                    key: item,
                    status: t(
                      `docsManual.accountCenterStatus.rows.${item}.status`,
                    ),
                    meaning: t(
                      `docsManual.accountCenterStatus.rows.${item}.meaning`,
                    ),
                  }),
                )}
              />
            </Space>
          ),
          markdown: [
            t("docsManual.accountCenterStatus.desc"),
            mdTable(
              [
                t("docsManual.accountCenterStatus.columns.status"),
                t("docsManual.accountCenterStatus.columns.meaning"),
              ],
              (["normal", "restricted", "banned"] as const).map((item) => [
                t(`docsManual.accountCenterStatus.rows.${item}.status`),
                t(`docsManual.accountCenterStatus.rows.${item}.meaning`),
              ]),
            ),
          ].join("\n\n"),
        },
      ],
    },
    {
      id: "troubleshooting",
      title: t("menu.docsTroubleshooting"),
      sections: [
        {
          id: "troubleshooting-guide",
          heading: t("docsManual.troubleshooting.title"),
          content: (
            <Space direction="vertical" size={10} style={{ width: "100%" }}>
              <Typography.Paragraph style={{ marginBottom: 0 }}>
                {t("docsManual.troubleshooting.desc")}
              </Typography.Paragraph>
              {renderParagraphs(troubleshootingNotes)}
            </Space>
          ),
          markdown: [
            t("docsManual.troubleshooting.desc"),
            mdList(troubleshootingNotes),
          ].join("\n\n"),
        },
        {
          id: "common-errors",
          heading: t("docsManual.errors.title"),
          content: (
            <Table
              rowKey="code"
              pagination={false}
              scroll={{ x: 960 }}
              columns={[
                {
                  title: t("docsManual.errors.columns.code"),
                  dataIndex: "code",
                  width: 220,
                },
                {
                  title: t("docsManual.errors.columns.reason"),
                  dataIndex: "reason",
                },
                {
                  title: t("docsManual.errors.columns.action"),
                  dataIndex: "action",
                },
              ]}
              dataSource={commonErrors}
            />
          ),
          markdown: mdTable(
            [
              t("docsManual.errors.columns.code"),
              t("docsManual.errors.columns.reason"),
              t("docsManual.errors.columns.action"),
            ],
            commonErrors.map((err) => [err.code, err.reason, err.action]),
          ),
        },
        {
          id: "launch-checklist",
          heading: t("docsManual.launchChecklist.title"),
          content: renderParagraphs(launchChecklist),
          markdown: mdList(launchChecklist),
        },
      ],
    },
  ];
}
