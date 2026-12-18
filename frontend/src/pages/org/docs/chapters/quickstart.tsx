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

export function buildQuickstartDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints, supportedScopeKeys } = ctx;
  const k = (path: string) => t(`docsManual.quickstart.${path}`);

  const overviewParagraphs = [
    k("overview.paragraphs.0"),
    k("overview.paragraphs.1"),
  ];

  const modeColumns: SimpleTableColumn[] = [
    { key: "mode", title: k("overview.modeCols.mode"), width: 170 },
    { key: "protocol", title: k("overview.modeCols.protocol"), width: 220 },
    { key: "scenario", title: k("overview.modeCols.scenario") },
    { key: "chapter", title: k("overview.modeCols.chapter"), width: 190 },
  ];

  const modeRows: Array<Record<string, string>> = [
    {
      mode: k("overview.modes.webBff.mode"),
      protocol: k("overview.modes.webBff.protocol"),
      scenario: k("overview.modes.webBff.scenario"),
      chapter: k("overview.modes.webBff.chapter"),
    },
    {
      mode: k("overview.modes.m2m.mode"),
      protocol: k("overview.modes.m2m.protocol"),
      scenario: k("overview.modes.m2m.scenario"),
      chapter: k("overview.modes.m2m.chapter"),
    },
    {
      mode: k("overview.modes.gateway.mode"),
      protocol: k("overview.modes.gateway.protocol"),
      scenario: k("overview.modes.gateway.scenario"),
      chapter: k("overview.modes.gateway.chapter"),
    },
    {
      mode: k("overview.modes.appPermissions.mode"),
      protocol: k("overview.modes.appPermissions.protocol"),
      scenario: k("overview.modes.appPermissions.scenario"),
      chapter: k("overview.modes.appPermissions.chapter"),
    },
  ];

  const prereqItems = [
    k("prerequisites.prereqItems.0"),
    k("prerequisites.prereqItems.1"),
    k("prerequisites.prereqItems.2"),
  ];

  const quickstartSteps = [
    k("prerequisites.steps.0"),
    k("prerequisites.steps.1"),
    k("prerequisites.steps.2"),
    k("prerequisites.steps.3"),
    k("prerequisites.steps.4"),
    k("prerequisites.steps.5"),
    k("prerequisites.steps.6"),
  ];

  const secretRulesItems = [
    k("prerequisites.secretRulesItems.0"),
    k("prerequisites.secretRulesItems.1"),
    k("prerequisites.secretRulesItems.2"),
  ];

  const orgLoginItems = [
    k("prerequisites.orgLoginItems.0"),
    k("prerequisites.orgLoginItems.1"),
    k("prerequisites.orgLoginItems.2"),
  ];

  const endpointColumns: SimpleTableColumn[] = [
    { key: "name", title: k("endpoints.tableCols.name"), width: 170 },
    { key: "method", title: k("endpoints.tableCols.method"), width: 105, code: true },
    { key: "url", title: k("endpoints.tableCols.url"), width: 320, code: true },
    { key: "usage", title: k("endpoints.tableCols.usage") },
  ];

  const endpointRows: Array<Record<string, string>> = [
    { name: k("endpoints.rows.issuer.name"), method: "-", url: endpoints.issuer, usage: k("endpoints.rows.issuer.usage") },
    { name: k("endpoints.rows.discovery.name"), method: "GET", url: endpoints.discoveryURL, usage: k("endpoints.rows.discovery.usage") },
    { name: k("endpoints.rows.jwks.name"), method: "GET", url: endpoints.jwksURL, usage: k("endpoints.rows.jwks.usage") },
    { name: k("endpoints.rows.authorize.name"), method: "GET", url: endpoints.authorizeURL, usage: k("endpoints.rows.authorize.usage") },
    { name: k("endpoints.rows.token.name"), method: "POST", url: endpoints.tokenURL, usage: k("endpoints.rows.token.usage") },
    { name: k("endpoints.rows.userInfo.name"), method: "GET", url: endpoints.userInfoURL, usage: k("endpoints.rows.userInfo.usage") },
    { name: k("endpoints.rows.revoke.name"), method: "POST", url: endpoints.revocationURL, usage: k("endpoints.rows.revoke.usage") },
    { name: k("endpoints.rows.browserLogout.name"), method: "GET / POST", url: endpoints.browserLogoutURL, usage: k("endpoints.rows.browserLogout.usage") },
    { name: k("endpoints.rows.apiLogout.name"), method: "POST", url: endpoints.apiLogoutURL, usage: k("endpoints.rows.apiLogout.usage") },
    { name: k("endpoints.rows.introspect.name"), method: "POST", url: endpoints.introspectionURL, usage: k("endpoints.rows.introspect.usage") },
    { name: k("endpoints.rows.platformGatewayVerify.name"), method: "GET / POST", url: endpoints.platformGatewayVerifyURL, usage: k("endpoints.rows.platformGatewayVerify.usage") },
    { name: k("endpoints.rows.platformGatewayProtected.name"), method: "GET", url: `${endpoints.issuer}/api/gateway/protected`, usage: k("endpoints.rows.platformGatewayProtected.usage") },
    { name: k("endpoints.rows.orgGatewayVerify.name"), method: "GET / POST", url: endpoints.orgGatewayVerifyURL, usage: k("endpoints.rows.orgGatewayVerify.usage") },
    { name: k("endpoints.rows.orgGatewaySimulate.name"), method: "POST", url: `${endpoints.issuer}/api/orgs/{orgId}/gateway-policies/simulate`, usage: k("endpoints.rows.orgGatewaySimulate.usage") },
    { name: k("endpoints.rows.publicScopes.name"), method: "GET", url: `${endpoints.issuer}/api/public/scopes`, usage: k("endpoints.rows.publicScopes.usage") },
    { name: k("endpoints.rows.appPermissions.name"), method: "GET", url: endpoints.appPermissionsURL, usage: k("endpoints.rows.appPermissions.usage") },
    { name: k("endpoints.rows.appM2MPermissions.name"), method: "GET", url: endpoints.appM2MPermissionsURL, usage: k("endpoints.rows.appM2MPermissions.usage") },
  ];

  const supportedScopesArray = supportedScopeKeys
    .split(/\s+/)
    .map((item) => item.trim())
    .filter(Boolean);

  const discoveryJson = JSON.stringify(
    {
      issuer: endpoints.issuer,
      authorization_endpoint: endpoints.authorizeURL,
      token_endpoint: endpoints.tokenURL,
      userinfo_endpoint: endpoints.userInfoURL,
      jwks_uri: endpoints.jwksURL,
      revocation_endpoint: endpoints.revocationURL,
      end_session_endpoint: endpoints.browserLogoutURL,
      response_types_supported: ["code"],
      subject_types_supported: ["public"],
      id_token_signing_alg_values_supported: ["RS256"],
      grant_types_supported: [
        "authorization_code",
        "refresh_token",
        "client_credentials",
      ],
      code_challenge_methods_supported: ["S256"],
      token_endpoint_auth_methods_supported: [
        "client_secret_basic",
        "client_secret_post",
      ],
      frontchannel_logout_supported: true,
      frontchannel_logout_session_supported: false,
      scopes_supported: supportedScopesArray,
      claims_supported: [
        "sub",
        "iss",
        "aud",
        "exp",
        "iat",
        "nonce",
        "auth_time",
        "acr",
        "name",
        "email",
        "email_verified",
        "phone",
        "country",
        "gender",
        "picture",
        "locale",
        "role",
      ],
    },
    null,
    2,
  );

  const redirectRulesList = [
    k("redirectRules.rules.0"),
    k("redirectRules.rules.1"),
    k("redirectRules.rules.2"),
    k("redirectRules.rules.3"),
  ];

  const templateColumns: SimpleTableColumn[] = [
    { key: "system", title: k("redirectRules.templateCols.system"), width: 170 },
    { key: "endpoints", title: k("redirectRules.templateCols.endpoints"), width: 240 },
    { key: "scopes", title: k("redirectRules.templateCols.scopes"), width: 165, code: true },
    { key: "userKey", title: k("redirectRules.templateCols.userKey"), width: 100, code: true },
    { key: "authMethod", title: k("redirectRules.templateCols.authMethod"), width: 185, code: true },
    { key: "notes", title: k("redirectRules.templateCols.notes") },
  ];

  const templateRows: Array<Record<string, string>> = [
    {
      system: k("redirectRules.templates.gitlab.system"),
      endpoints: k("redirectRules.templates.gitlab.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic",
      notes: k("redirectRules.templates.gitlab.notes"),
    },
    {
      system: k("redirectRules.templates.gitea.system"),
      endpoints: k("redirectRules.templates.gitea.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic",
      notes: k("redirectRules.templates.gitea.notes"),
    },
    {
      system: k("redirectRules.templates.grafana.system"),
      endpoints: k("redirectRules.templates.grafana.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic",
      notes: k("redirectRules.templates.grafana.notes"),
    },
    {
      system: k("redirectRules.templates.wordpress.system"),
      endpoints: k("redirectRules.templates.wordpress.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic / post",
      notes: k("redirectRules.templates.wordpress.notes"),
    },
    {
      system: k("redirectRules.templates.discuz.system"),
      endpoints: k("redirectRules.templates.discuz.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_post",
      notes: k("redirectRules.templates.discuz.notes"),
    },
    {
      system: k("redirectRules.templates.discourse.system"),
      endpoints: k("redirectRules.templates.discourse.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic",
      notes: k("redirectRules.templates.discourse.notes"),
    },
    {
      system: k("redirectRules.templates.nextcloud.system"),
      endpoints: k("redirectRules.templates.nextcloud.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic",
      notes: k("redirectRules.templates.nextcloud.notes"),
    },
    {
      system: k("redirectRules.templates.outline.system"),
      endpoints: k("redirectRules.templates.outline.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_post",
      notes: k("redirectRules.templates.outline.notes"),
    },
    {
      system: k("redirectRules.templates.generic.system"),
      endpoints: k("redirectRules.templates.generic.endpoints"),
      scopes: "openid profile email",
      userKey: "sub",
      authMethod: "client_secret_basic / post",
      notes: k("redirectRules.templates.generic.notes"),
    },
  ];

  return {
    id: "quickstart",
    title: t("menu.docsQuickstart"),
    sections: [
      {
        id: "overview",
        heading: k("overview.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={overviewParagraphs} />
            <DocTable columns={modeColumns} rows={modeRows} />
            <DocCallout
              type="warning"
              title={k("overview.spaWarningTitle")}
              description={k("overview.spaWarningDesc")}
            />
          </Space>
        ),
        markdown: [
          ...overviewParagraphs,
          mdTable(modeColumns, modeRows),
          mdCallout(k("overview.spaWarningTitle"), k("overview.spaWarningDesc")),
        ].join("\n\n"),
      },
      {
        id: "prerequisites",
        heading: k("prerequisites.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("prerequisites.prereqSubHeading")}</DocSubHeading>
            <DocBullets items={prereqItems} />
            <DocSubHeading>{k("prerequisites.stepsSubHeading")}</DocSubHeading>
            <DocSteps items={quickstartSteps} />
            <DocSubHeading>{k("prerequisites.secretRulesSubHeading")}</DocSubHeading>
            <DocBullets items={secretRulesItems} />
            <DocSubHeading>{k("prerequisites.orgLoginSubHeading")}</DocSubHeading>
            <DocBullets items={orgLoginItems} />
          </Space>
        ),
        markdown: [
          `### ${k("prerequisites.prereqSubHeading")}`,
          mdList(prereqItems),
          `### ${k("prerequisites.stepsSubHeading")}`,
          mdOrderedList(quickstartSteps),
          `### ${k("prerequisites.secretRulesSubHeading")}`,
          mdList(secretRulesItems),
          `### ${k("prerequisites.orgLoginSubHeading")}`,
          mdList(orgLoginItems),
        ].join("\n\n"),
      },
      {
        id: "endpoints",
        heading: k("endpoints.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("endpoints.intro")]} />
            <DocTable columns={endpointColumns} rows={endpointRows} />
            <DocSubHeading>{k("endpoints.discoverySubHeading")}</DocSubHeading>
            <DocParagraphs items={[k("endpoints.discoveryDesc")]} />
            <DocCode
              title={k("endpoints.discoveryCodeTitle")}
              language="json"
              code={discoveryJson}
            />
            <DocCallout
              type="info"
              title={k("endpoints.discoveryInfoTitle")}
              description={k("endpoints.discoveryInfoDesc")}
            />
          </Space>
        ),
        markdown: [
          k("endpoints.intro"),
          mdTable(endpointColumns, endpointRows),
          `### ${k("endpoints.discoverySubHeading")}`,
          k("endpoints.discoveryDesc"),
          mdCode("json", discoveryJson),
          mdCallout(k("endpoints.discoveryInfoTitle"), k("endpoints.discoveryInfoDesc")),
        ].join("\n\n"),
      },
      {
        id: "redirect-rules",
        heading: k("redirectRules.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("redirectRules.rulesSubHeading")}</DocSubHeading>
            <DocParagraphs items={[k("redirectRules.rulesIntro")]} />
            <DocBullets items={redirectRulesList} />
            <DocSubHeading>{k("redirectRules.templatesSubHeading")}</DocSubHeading>
            <DocParagraphs items={[k("redirectRules.templatesIntro")]} />
            <DocTable columns={templateColumns} rows={templateRows} />
            <DocCallout
              type="warning"
              title={k("redirectRules.subWarningTitle")}
              description={k("redirectRules.subWarningDesc")}
            />
          </Space>
        ),
        markdown: [
          `### ${k("redirectRules.rulesSubHeading")}`,
          k("redirectRules.rulesIntro"),
          mdList(redirectRulesList),
          `### ${k("redirectRules.templatesSubHeading")}`,
          k("redirectRules.templatesIntro"),
          mdTable(templateColumns, templateRows),
          mdCallout(k("redirectRules.subWarningTitle"), k("redirectRules.subWarningDesc")),
        ].join("\n\n"),
      },
    ],
  };
}
