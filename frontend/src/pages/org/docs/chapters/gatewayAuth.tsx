import { Space } from "antd";
import type { HelpDocItem } from "../../../user/help/types";
import {
  DocBullets,
  DocCallout,
  DocCode,
  DocParagraphs,
  DocSteps,
  DocSubHeading,
  DocTable,
  mdCallout,
  mdCode,
  mdList,
  mdOrderedList,
  mdTable,
  type ManualContext,
  type SimpleTableColumn,
} from "./shared";

export function buildGatewayAuthDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints } = ctx;
  const k = (path: string) => t(`docsManual.gateway.${path}`);

  // Section 1: Overview & Platform vs Org verify endpoints
  const endpointColumns: SimpleTableColumn[] = [
    { key: "level", title: k("overview.colLevel"), width: 180 },
    { key: "endpoint", title: k("overview.colEndpoint"), width: 340, code: true },
    { key: "scope", title: k("overview.colScope") },
  ];
  const endpointRows = [
    {
      level: k("overview.rowPlatformLevel"),
      endpoint: `GET / POST ${endpoints.platformGatewayVerifyURL}`,
      scope: k("overview.rowPlatformDesc"),
    },
    {
      level: k("overview.rowOrgLevel"),
      endpoint: `GET / POST ${endpoints.orgGatewayVerifyURL}`,
      scope: k("overview.rowOrgDesc"),
    },
  ];

  // Section 2: proxy_mode & Incoming proxy headers
  const proxyModeColumns: SimpleTableColumn[] = [
    { key: "mode", title: k("proxyMode.colMode"), width: 160, code: true },
    { key: "uriHeader", title: k("proxyMode.colUriHeader"), width: 230 },
    { key: "methodHeader", title: k("proxyMode.colMethodHeader"), width: 260 },
    { key: "proxies", title: k("proxyMode.colProxies") },
  ];
  const proxyModeRows = [
    {
      mode: k("proxyMode.rowNginxMode"),
      uriHeader: k("proxyMode.rowNginxUri"),
      methodHeader: k("proxyMode.rowNginxMethod"),
      proxies: k("proxyMode.rowNginxProxies"),
    },
    {
      mode: k("proxyMode.rowTraefikMode"),
      uriHeader: k("proxyMode.rowTraefikUri"),
      methodHeader: k("proxyMode.rowTraefikMethod"),
      proxies: k("proxyMode.rowTraefikProxies"),
    },
  ];

  const reqHeaderColumns: SimpleTableColumn[] = [
    { key: "header", title: k("proxyMode.colHeader"), width: 250, code: true },
    { key: "required", title: k("proxyMode.colRequired"), width: 130 },
    { key: "desc", title: k("proxyMode.colDesc") },
  ];
  const reqHeaderRows = [
    {
      header: "X-Gateway-Secret",
      required: k("proxyMode.requiredYes"),
      desc: k("proxyMode.hSecretDesc"),
    },
    {
      header: "Authorization",
      required: k("proxyMode.requiredYes"),
      desc: k("proxyMode.hAuthDesc"),
    },
    {
      header: "X-Original-URI / X-Forwarded-Uri",
      required: k("proxyMode.requiredByMode"),
      desc: k("proxyMode.hUriDesc"),
    },
    {
      header: "X-Original-Method / X-Forwarded-Method",
      required: k("proxyMode.requiredOptional"),
      desc: k("proxyMode.hMethodDesc"),
    },
  ];

  // Section 3: Nginx, Traefik, Caddy configs
  const nginxConfig = `location = /_mysso_auth {
    internal;
    proxy_pass ${endpoints.orgGatewayVerifyURL};
    proxy_pass_request_body off;
    proxy_set_header Content-Length "";
    proxy_set_header X-Gateway-Secret "gws_replace_with_your_secret";
    proxy_set_header X-Original-URI $request_uri;
    proxy_set_header X-Original-Method $request_method;
    proxy_set_header Authorization $http_authorization;
}

location /api/ {
    auth_request /_mysso_auth;

    auth_request_set $mysso_user_id $upstream_http_x_mysso_user_id;
    auth_request_set $mysso_email $upstream_http_x_mysso_email;
    auth_request_set $mysso_org_id $upstream_http_x_mysso_org_id;
    auth_request_set $mysso_platform_role $upstream_http_x_mysso_platform_role;
    auth_request_set $mysso_org_roles $upstream_http_x_mysso_org_roles;
    auth_request_set $mysso_app_roles $upstream_http_x_mysso_app_roles;
    auth_request_set $mysso_app_perms $upstream_http_x_mysso_app_permissions;
    auth_request_set $mysso_app_perms_truncated $upstream_http_x_mysso_app_permissions_truncated;

    proxy_set_header X-MySSO-User-Id $mysso_user_id;
    proxy_set_header X-MySSO-Email $mysso_email;
    proxy_set_header X-MySSO-Org-Id $mysso_org_id;
    proxy_set_header X-MySSO-Platform-Role $mysso_platform_role;
    proxy_set_header X-MySSO-Org-Roles $mysso_org_roles;
    proxy_set_header X-MySSO-App-Roles $mysso_app_roles;
    proxy_set_header X-MySSO-App-Permissions $mysso_app_perms;
    proxy_set_header X-MySSO-App-Permissions-Truncated $mysso_app_perms_truncated;

    proxy_pass http://127.0.0.1:9000;
}`;

  const traefikConfig = `http:
  middlewares:
    mysso-gateway-secret:
      headers:
        customRequestHeaders:
          X-Gateway-Secret: "gws_replace_with_your_secret"

    mysso-forward-auth:
      forwardAuth:
        address: "${endpoints.orgGatewayVerifyURL}"
        trustForwardHeader: false
        authRequestHeaders:
          - Authorization
        authResponseHeaders:
          - X-MySSO-User-Id
          - X-MySSO-Email
          - X-MySSO-Platform-Role
          - X-MySSO-Org-Roles
          - X-MySSO-Org-Id
          - X-MySSO-Client-Id
          - X-MySSO-Scopes
          - X-MySSO-Policy-Id
          - X-MySSO-Token-Use
          - X-MySSO-App-Roles
          - X-MySSO-App-Permissions
          - X-MySSO-App-Permissions-Truncated

    mysso-auth-chain:
      chain:
        middlewares:
          - mysso-gateway-secret
          - mysso-forward-auth

  routers:
    protected-api:
      rule: "PathPrefix(\`/api/\`)"
      middlewares:
        - mysso-auth-chain
      service: business-backend`;

  const caddyConfig = `api.example.com {
    handle /api/* {
        forward_auth ${endpoints.issuer} {
            uri /api/orgs/{orgId}/gateway/verify
            header_up X-Gateway-Secret gws_replace_with_your_secret
            copy_headers X-MySSO-User-Id X-MySSO-Email X-MySSO-Platform-Role X-MySSO-Org-Roles X-MySSO-Org-Id X-MySSO-Client-Id X-MySSO-Scopes X-MySSO-Policy-Id X-MySSO-Token-Use X-MySSO-App-Roles X-MySSO-App-Permissions X-MySSO-App-Permissions-Truncated
        }
        reverse_proxy 127.0.0.1:9000
    }
}`;

  const isHttpsVerify = endpoints.orgGatewayVerifyURL.startsWith("https://");
  const apacheConfig = `# Requires proxy_mode = nginx (X-Original-Method / X-Original-URI)
# Modules: mod_proxy, mod_proxy_http, mod_headers, mod_lua (${isHttpsVerify ? "luasec" : "luasocket"})
# 1. Apache VirtualHost config
<Location "/api/">
    # Strip any client-spoofed X-MySSO-* headers first
    RequestHeader unset X-MySSO-User-Id
    RequestHeader unset X-MySSO-Email
    RequestHeader unset X-MySSO-Role
    RequestHeader unset X-MySSO-Platform-Role
    RequestHeader unset X-MySSO-Org-Roles
    RequestHeader unset X-MySSO-Org-Id
    RequestHeader unset X-MySSO-Client-Id
    RequestHeader unset X-MySSO-Scopes
    RequestHeader unset X-MySSO-Policy-Id
    RequestHeader unset X-MySSO-Token-Use
    RequestHeader unset X-MySSO-App-Roles
    RequestHeader unset X-MySSO-App-Permissions
    RequestHeader unset X-MySSO-App-Permissions-Truncated

    LuaHookAccessChecker /etc/apache2/mysso_auth.lua check_mysso_auth
    ProxyPass "http://127.0.0.1:9000/api/"
    ProxyPassReverse "http://127.0.0.1:9000/api/"
</Location>

# 2. /etc/apache2/mysso_auth.lua
local http = require("${isHttpsVerify ? "ssl.https" : "socket.http"}")
local ltn12 = require("ltn12")

function check_mysso_auth(r)
    local auth = r.headers_in["Authorization"] or ""
    if auth == "" then
        return 401
    end
    local _, status, resp_headers = http.request({
        url = "${endpoints.orgGatewayVerifyURL}",
        method = "GET",
        headers = {
            ["Authorization"] = auth,
            ["X-Original-Method"] = r.method,
            ["X-Original-URI"] = r.unparsed_uri,
            ["X-Gateway-Secret"] = "gws_replace_with_your_secret",
        },
        sink = ltn12.sink.null(),
    })
    if status == 200 then
        if resp_headers then
            for _, h in ipairs({
                "x-mysso-user-id", "x-mysso-email", "x-mysso-platform-role",
                "x-mysso-org-roles", "x-mysso-org-id", "x-mysso-client-id",
                "x-mysso-scopes", "x-mysso-policy-id", "x-mysso-token-use",
                "x-mysso-app-roles", "x-mysso-app-permissions",
                "x-mysso-app-permissions-truncated"
            }) do
                if resp_headers[h] then
                    r.headers_in[h] = resp_headers[h]
                end
            end
        end
        return apache2.OK
    end
    return (status == 401 or status == 403 or status == 404) and status or 503
end`;

  // Section 4: Route matching priority & 5-step AND evaluation
  const priorityColumns: SimpleTableColumn[] = [
    { key: "priority", title: k("matching.colPriority"), width: 110 },
    { key: "type", title: k("matching.colMatchType"), width: 180 },
    { key: "pattern", title: k("matching.colPattern"), width: 180, code: true },
    { key: "score", title: k("matching.colScore"), width: 220, code: true },
    { key: "explain", title: k("matching.colExplain") },
  ];
  const priorityRows = [
    {
      priority: k("matching.pHigh"),
      type: k("matching.typeExact"),
      pattern: "/api/orders/export",
      score: "10000 + len",
      explain: k("matching.explainExact"),
    },
    {
      priority: k("matching.pMid"),
      type: k("matching.typePrefix"),
      pattern: "/api/orders/*",
      score: "1000 + len",
      explain: k("matching.explainPrefix"),
    },
    {
      priority: k("matching.pLow"),
      type: k("matching.typeSegment"),
      pattern: "/api/*/export",
      score: "100 + exactSegments*10 + len",
      explain: k("matching.explainSegment"),
    },
  ];

  const tieBreakerBullets = [
    k("matching.tieBreakerBullets.b1"),
    k("matching.tieBreakerBullets.b2"),
    k("matching.tieBreakerBullets.b3"),
  ];

  const evalSteps = [
    k("matching.evalSteps.s1"),
    k("matching.evalSteps.s2"),
    k("matching.evalSteps.s3"),
    k("matching.evalSteps.s4"),
    k("matching.evalSteps.s5"),
  ];

  const isolationBullets = [
    k("matching.isolationBullets.b1"),
    k("matching.isolationBullets.b2"),
    k("matching.isolationBullets.b3"),
  ];

  // Section 5: Response headers, truncation fallback & HTTP status codes
  const availBoth = k("response.availBoth");
  const availPlatform = k("response.availPlatform");
  const availOrg = k("response.availOrg");

  const respHeaderColumns: SimpleTableColumn[] = [
    { key: "header", title: k("response.colHeader"), width: 250, code: true },
    { key: "availability", title: k("response.colAvailability"), width: 140 },
    { key: "example", title: k("response.colExample"), width: 190, code: true },
    { key: "desc", title: k("response.colDescription") },
  ];
  const respHeaderRows = [
    {
      header: "X-MySSO-User-Id",
      availability: availBoth,
      example: "u_0195c8a2-...",
      desc: k("response.headers.userId"),
    },
    {
      header: "X-MySSO-Email",
      availability: availBoth,
      example: "alice@example.com",
      desc: k("response.headers.email"),
    },
    {
      header: "X-MySSO-Role",
      availability: availPlatform,
      example: "admin",
      desc: k("response.headers.role"),
    },
    {
      header: "X-MySSO-Platform-Role",
      availability: availOrg,
      example: "user",
      desc: k("response.headers.platformRole"),
    },
    {
      header: "X-MySSO-Org-Roles",
      availability: availOrg,
      example: "org_admin,app_manager",
      desc: k("response.headers.orgRoles"),
    },
    {
      header: "X-MySSO-Org-Id",
      availability: availBoth,
      example: "org_0195c8a2-...",
      desc: k("response.headers.orgId"),
    },
    {
      header: "X-MySSO-Client-Id",
      availability: availBoth,
      example: "app_crm_web",
      desc: k("response.headers.clientId"),
    },
    {
      header: "X-MySSO-Scopes",
      availability: availBoth,
      example: "openid email org roles",
      desc: k("response.headers.scopes"),
    },
    {
      header: "X-MySSO-Policy-Id",
      availability: availBoth,
      example: "pol_orders_export",
      desc: k("response.headers.policyId"),
    },
    {
      header: "X-MySSO-Token-Use",
      availability: availBoth,
      example: "user",
      desc: k("response.headers.tokenUse"),
    },
    {
      header: "X-MySSO-App-Roles",
      availability: availBoth,
      example: "order_editor,auditor",
      desc: k("response.headers.appRoles"),
    },
    {
      header: "X-MySSO-App-Permissions",
      availability: availBoth,
      example: "order:list,order:export",
      desc: k("response.headers.appPermissions"),
    },
    {
      header: "X-MySSO-App-Permissions-Truncated",
      availability: availBoth,
      example: "true",
      desc: k("response.headers.appPermsTruncated"),
    },
  ];

  const verify200Json = JSON.stringify(
    {
      allowed: true,
      matched: true,
      policy_id: "pol_orders_export",
      policy_name: "Orders Export",
      subject: "u_0195c8a2-7b4d-7f10-8a11-4f8e9d2a1b3c",
      email: "alice@example.com",
      role: "user",
      org_id: "org_0195c8a2-1111-7000-8000-000000000001",
      client_id: "app_crm_web",
      token_use: "user",
      scopes: ["openid", "email", "org", "roles"],
      app_roles: ["order_editor", "auditor"],
      app_permissions: ["order:list", "order:export"],
      org_roles: ["org_admin", "app_manager"],
    },
    null,
    2,
  );

  const verify403Json = JSON.stringify(
    {
      allowed: false,
      matched: true,
      policy_id: "pol_orders_export",
      policy_name: "Orders Export",
      error: "missing required app permission: order:export",
    },
    null,
    2,
  );

  const statusColumns: SimpleTableColumn[] = [
    { key: "code", title: k("response.colStatus"), width: 120, code: true },
    { key: "meaning", title: k("response.colMeaning"), width: 160 },
    { key: "handling", title: k("response.colHandling") },
  ];
  const statusRows = [
    {
      code: "200",
      meaning: k("response.status.s200Meaning"),
      handling: k("response.status.s200Handling"),
    },
    {
      code: "400",
      meaning: k("response.status.s400Meaning"),
      handling: k("response.status.s400Handling"),
    },
    {
      code: "401",
      meaning: k("response.status.s401Meaning"),
      handling: k("response.status.s401Handling"),
    },
    {
      code: "403",
      meaning: k("response.status.s403Meaning"),
      handling: k("response.status.s403Handling"),
    },
    {
      code: "404",
      meaning: k("response.status.s404Meaning"),
      handling: k("response.status.s404Handling"),
    },
    {
      code: "429",
      meaning: k("response.status.s429Meaning"),
      handling: k("response.status.s429Handling"),
    },
    {
      code: "503",
      meaning: k("response.status.s503Meaning"),
      handling: k("response.status.s503Handling"),
    },
  ];

  // Section 6: Caching, secret rotation & debugging tools
  const cacheRotationBullets = [
    k("operations.cacheRotationBullets.b1"),
    k("operations.cacheRotationBullets.b2"),
    k("operations.cacheRotationBullets.b3"),
  ];

  const simulateCurl = `curl -sS -X POST "${endpoints.issuer}/api/orgs/{orgId}/gateway-policies/simulate" \\
  -H "Content-Type: application/json" \\
  --cookie "mysso_session=<org_admin_session>" \\
  -d '{
    "method": "POST",
    "path": "/api/orders/export",
    "scopes": ["openid", "email", "org", "roles"],
    "claims": {
      "sub": "u_sim_01",
      "email_verified": true,
      "org_roles": ["org_admin"],
      "app_permissions": ["order:export"]
    }
  }'`;

  return {
    id: "gateway-auth",
    title: t("menu.docsGatewayAuth"),
    sections: [
      {
        id: "overview",
        heading: k("overview.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("overview.p1"), k("overview.p2")]} />
            <DocTable columns={endpointColumns} rows={endpointRows} />
            <DocCallout
              type="warning"
              title={k("overview.secretWarningTitle")}
              description={k("overview.secretWarningDesc")}
            />
          </Space>
        ),
        markdown: [
          k("overview.p1"),
          k("overview.p2"),
          mdTable(endpointColumns, endpointRows),
          mdCallout(
            k("overview.secretWarningTitle"),
            k("overview.secretWarningDesc"),
          ),
        ].join("\n\n"),
      },
      {
        id: "proxy-mode-headers",
        heading: k("proxyMode.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("proxyMode.p1")]} />
            <DocTable columns={proxyModeColumns} rows={proxyModeRows} />
            <DocSubHeading>{k("proxyMode.headersTitle")}</DocSubHeading>
            <DocTable columns={reqHeaderColumns} rows={reqHeaderRows} />
            <DocCallout
              type="info"
              title={k("proxyMode.hostInfoTitle")}
              description={k("proxyMode.hostInfoDesc")}
            />
          </Space>
        ),
        markdown: [
          k("proxyMode.p1"),
          mdTable(proxyModeColumns, proxyModeRows),
          `### ${k("proxyMode.headersTitle")}`,
          mdTable(reqHeaderColumns, reqHeaderRows),
          mdCallout(k("proxyMode.hostInfoTitle"), k("proxyMode.hostInfoDesc")),
        ].join("\n\n"),
      },
      {
        id: "proxy-configs",
        heading: k("configs.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("configs.p1")]} />
            <DocSubHeading>{k("configs.nginxTitle")}</DocSubHeading>
            <DocParagraphs items={[k("configs.nginxNote")]} />
            <DocCode
              title={k("configs.nginxCodeTitle")}
              language="nginx"
              code={nginxConfig}
            />
            <DocSubHeading>{k("configs.traefikTitle")}</DocSubHeading>
            <DocParagraphs items={[k("configs.traefikNote")]} />
            <DocCode
              title={k("configs.traefikCodeTitle")}
              language="yaml"
              code={traefikConfig}
            />
            <DocSubHeading>{k("configs.caddyTitle")}</DocSubHeading>
            <DocParagraphs items={[k("configs.caddyNote")]} />
            <DocCode
              title={k("configs.caddyCodeTitle")}
              language="caddyfile"
              code={caddyConfig}
            />
            <DocSubHeading>{k("configs.apacheTitle")}</DocSubHeading>
            <DocParagraphs items={[k("configs.apacheNote")]} />
            <DocCode
              title={k("configs.apacheCodeTitle")}
              language="apache"
              code={apacheConfig}
            />
          </Space>
        ),
        markdown: [
          k("configs.p1"),
          `### ${k("configs.nginxTitle")}`,
          k("configs.nginxNote"),
          mdCode("nginx", nginxConfig),
          `### ${k("configs.traefikTitle")}`,
          k("configs.traefikNote"),
          mdCode("yaml", traefikConfig),
          `### ${k("configs.caddyTitle")}`,
          k("configs.caddyNote"),
          mdCode("caddyfile", caddyConfig),
          `### ${k("configs.apacheTitle")}`,
          k("configs.apacheNote"),
          mdCode("apache", apacheConfig),
        ].join("\n\n"),
      },
      {
        id: "matching-evaluation",
        heading: k("matching.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("matching.priorityTitle")}</DocSubHeading>
            <DocParagraphs items={[k("matching.p1")]} />
            <DocTable columns={priorityColumns} rows={priorityRows} />
            <DocBullets items={tieBreakerBullets} />
            <DocSubHeading>{k("matching.evalTitle")}</DocSubHeading>
            <DocParagraphs items={[k("matching.evalIntro")]} />
            <DocSteps items={evalSteps} />
            <DocCallout
              type="warning"
              title={k("matching.claimPitfallTitle")}
              description={k("matching.claimPitfallDesc")}
            />
            <DocSubHeading>{k("matching.isolationTitle")}</DocSubHeading>
            <DocBullets items={isolationBullets} />
          </Space>
        ),
        markdown: [
          `### ${k("matching.priorityTitle")}`,
          k("matching.p1"),
          mdTable(priorityColumns, priorityRows),
          mdList(tieBreakerBullets),
          `### ${k("matching.evalTitle")}`,
          k("matching.evalIntro"),
          mdOrderedList(evalSteps),
          mdCallout(
            k("matching.claimPitfallTitle"),
            k("matching.claimPitfallDesc"),
          ),
          `### ${k("matching.isolationTitle")}`,
          mdList(isolationBullets),
        ].join("\n\n"),
      },
      {
        id: "response-headers-status",
        heading: k("response.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("response.headersTitle")}</DocSubHeading>
            <DocParagraphs items={[k("response.p1")]} />
            <DocTable columns={respHeaderColumns} rows={respHeaderRows} />
            <DocCallout
              type="info"
              title={k("response.spoofingTitle")}
              description={k("response.spoofingDesc")}
            />
            <DocCallout
              type="warning"
              title={k("response.truncationTitle")}
              description={k("response.truncationDesc")}
            />
            <DocSubHeading>{k("response.jsonBodyTitle")}</DocSubHeading>
            <DocParagraphs items={[k("response.jsonBodyNote")]} />
            <DocCode
              title={k("response.json200Title")}
              language="json"
              code={verify200Json}
            />
            <DocCode
              title={k("response.json403Title")}
              language="json"
              code={verify403Json}
            />
            <DocSubHeading>{k("response.statusTitle")}</DocSubHeading>
            <DocTable columns={statusColumns} rows={statusRows} />
          </Space>
        ),
        markdown: [
          `### ${k("response.headersTitle")}`,
          k("response.p1"),
          mdTable(respHeaderColumns, respHeaderRows),
          mdCallout(k("response.spoofingTitle"), k("response.spoofingDesc")),
          mdCallout(
            k("response.truncationTitle"),
            k("response.truncationDesc"),
          ),
          `### ${k("response.jsonBodyTitle")}`,
          k("response.jsonBodyNote"),
          `#### ${k("response.json200Title")}`,
          mdCode("json", verify200Json),
          `#### ${k("response.json403Title")}`,
          mdCode("json", verify403Json),
          `### ${k("response.statusTitle")}`,
          mdTable(statusColumns, statusRows),
        ].join("\n\n"),
      },
      {
        id: "operations-tooling",
        heading: k("operations.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("operations.cacheRotationTitle")}</DocSubHeading>
            <DocBullets items={cacheRotationBullets} />
            <DocSubHeading>{k("operations.toolingTitle")}</DocSubHeading>
            <DocParagraphs items={[k("operations.toolingIntro")]} />
            <DocCode
              title={k("operations.simulateCodeTitle")}
              language="bash"
              code={simulateCurl}
            />
            <DocCallout
              type="info"
              title={k("operations.protectedCalloutTitle")}
              description={k("operations.protectedCalloutDesc")}
            />
          </Space>
        ),
        markdown: [
          `### ${k("operations.cacheRotationTitle")}`,
          mdList(cacheRotationBullets),
          `### ${k("operations.toolingTitle")}`,
          k("operations.toolingIntro"),
          `#### ${k("operations.simulateCodeTitle")}`,
          mdCode("bash", simulateCurl),
          mdCallout(
            k("operations.protectedCalloutTitle"),
            k("operations.protectedCalloutDesc"),
          ),
        ].join("\n\n"),
      },
    ],
  };
}
