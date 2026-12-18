import { Space } from "antd";
import { getScopeDisplayMeta } from "../../../developer/components/DocsManual/manualMarkdown";
import type { HelpDocItem } from "../../../user/help/types";
import {
  DocBullets,
  DocCallout,
  DocCode,
  DocParagraphs,
  DocSubHeading,
  DocTable,
  mdCallout,
  mdCode,
  mdList,
  mdTable,
  type ManualContext,
  type SimpleTableColumn,
} from "./shared";

export function buildScopesClaimsDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints, availableScopes } = ctx;
  const k = (path: string) => t(`docsManual.scopesClaims.${path}`);

  // Section 1: Scope authorization mechanism & dynamic scope list
  const scopeColumns: SimpleTableColumn[] = [
    { key: "scope", title: k("mechanism.colScope"), width: 160, code: true },
    { key: "displayName", title: k("mechanism.colDisplayName"), width: 180 },
    { key: "description", title: k("mechanism.colDescription") },
  ];
  const scopeRows = availableScopes.map((item) => {
    const meta = getScopeDisplayMeta(item, t);
    return {
      scope: item.key,
      displayName: meta.displayName,
      description: meta.description,
    };
  });

  // Section 2: Organization context & org_* claims
  const orgColumns: SimpleTableColumn[] = [
    { key: "scope", title: k("orgContext.colScope"), width: 120, code: true },
    { key: "claims", title: k("orgContext.colClaims"), width: 260, code: true },
    { key: "type", title: k("orgContext.colType"), width: 140, code: true },
    { key: "source", title: k("orgContext.colSource") },
  ];
  const orgRows = [
    {
      scope: "org",
      claims: "org_id, org_slug, org_name, org_departments",
      type: "string / string[]",
      source: k("orgContext.rowOrgDesc"),
    },
    {
      scope: "groups",
      claims: "org_groups",
      type: "string[]",
      source: k("orgContext.rowGroupsDesc"),
    },
    {
      scope: "roles",
      claims: "org_roles",
      type: "string[]",
      source: k("orgContext.rowRolesDesc"),
    },
  ];

  // Section 3: ID Token / Access Token / UserInfo claim contract
  const yes = k("contract.yes");
  const no = k("contract.no");
  const conditional = k("contract.conditional");

  const contractColumns: SimpleTableColumn[] = [
    { key: "claim", title: k("contract.colClaim"), width: 210, code: true },
    { key: "scope", title: k("contract.colScope"), width: 100, code: true },
    { key: "type", title: k("contract.colType"), width: 120, code: true },
    { key: "idToken", title: k("contract.colIdToken"), width: 115 },
    { key: "accessToken", title: k("contract.colAccessToken"), width: 145 },
    { key: "userInfo", title: k("contract.colUserInfo"), width: 125 },
    { key: "notes", title: k("contract.colNotes") },
  ];

  const contractRows = [
    {
      claim: "iss",
      scope: "openid",
      type: "string",
      idToken: yes,
      accessToken: yes,
      userInfo: no,
      notes: k("contract.rows.iss"),
    },
    {
      claim: "sub",
      scope: "openid",
      type: "string",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.sub"),
    },
    {
      claim: "aud",
      scope: "openid",
      type: "string",
      idToken: "`client_id`",
      accessToken: "`mysso-resource`",
      userInfo: no,
      notes: k("contract.rows.aud"),
    },
    {
      claim: "azp",
      scope: "openid",
      type: "string",
      idToken: no,
      accessToken: "`client_id`",
      userInfo: no,
      notes: k("contract.rows.azp"),
    },
    {
      claim: "exp, iat",
      scope: "openid",
      type: "number",
      idToken: yes,
      accessToken: yes,
      userInfo: no,
      notes: k("contract.rows.expIat"),
    },
    {
      claim: "auth_time",
      scope: "openid",
      type: "number",
      idToken: yes,
      accessToken: no,
      userInfo: no,
      notes: k("contract.rows.authTime"),
    },
    {
      claim: "acr",
      scope: "openid",
      type: "string",
      idToken: yes,
      accessToken: no,
      userInfo: no,
      notes: k("contract.rows.acr"),
    },
    {
      claim: "nonce",
      scope: "openid",
      type: "string",
      idToken: conditional,
      accessToken: no,
      userInfo: no,
      notes: k("contract.rows.nonce"),
    },
    {
      claim: "scope",
      scope: "-",
      type: "string",
      idToken: no,
      accessToken: yes,
      userInfo: no,
      notes: k("contract.rows.scope"),
    },
    {
      claim: "ver",
      scope: "-",
      type: "number",
      idToken: no,
      accessToken: yes,
      userInfo: no,
      notes: k("contract.rows.ver"),
    },
    {
      claim: "app_ver",
      scope: "-",
      type: "number",
      idToken: no,
      accessToken: yes,
      userInfo: no,
      notes: k("contract.rows.appVer"),
    },
    {
      claim: "name, gender, picture, locale",
      scope: "profile",
      type: "string",
      idToken: yes,
      accessToken: no,
      userInfo: yes,
      notes: k("contract.rows.profile"),
    },
    {
      claim: "email, email_verified",
      scope: "email",
      type: "string / boolean",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.email"),
    },
    {
      claim: "phone",
      scope: "phone",
      type: "string",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.phone"),
    },
    {
      claim: "country",
      scope: "country",
      type: "string",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.country"),
    },
    {
      claim: "role",
      scope: "role",
      type: "string",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.role"),
    },
    {
      claim: "org_id, org_slug, org_name, org_departments",
      scope: "org",
      type: "string / string[]",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.org"),
    },
    {
      claim: "org_groups",
      scope: "groups",
      type: "string[]",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.orgGroups"),
    },
    {
      claim: "org_roles",
      scope: "roles",
      type: "string[]",
      idToken: yes,
      accessToken: yes,
      userInfo: yes,
      notes: k("contract.rows.orgRoles"),
    },
  ];

  const userInfoJson = JSON.stringify(
    {
      sub: "u_0195c8a2-7b4d-7f10-8a11-4f8e9d2a1b3c",
      name: "Alice Chen",
      gender: "female",
      picture: `${endpoints.issuer}/uploads/avatars/alice.png`,
      locale: "zh-CN",
      email: "alice@example.com",
      email_verified: true,
      phone: "+8613800138000",
      country: "CN",
      role: "user",
      org_id: "org_0195c8a2-1111-7000-8000-000000000001",
      org_slug: "acme-corp",
      org_name: "Acme Corp",
      org_departments: ["dept_eng_01", "dept_platform_02"],
      org_groups: ["engineering", "ops"],
      org_roles: ["org_admin", "app_manager"],
    },
    null,
    2,
  );

  const nuanceBullets = [
    k("contract.nuancesBullets.b1"),
    k("contract.nuancesBullets.b2"),
    k("contract.nuancesBullets.b3"),
  ];

  // Section 4: App permissions boundary & primary key binding
  const bindingBullets = [
    k("boundary.bindingBullets.b1"),
    k("boundary.bindingBullets.b2"),
    k("boundary.bindingBullets.b3"),
  ];

  return {
    id: "scopes-claims",
    title: t("menu.docsScopesClaims"),
    sections: [
      {
        id: "scope-mechanism",
        heading: k("mechanism.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("mechanism.p1"), k("mechanism.p2")]} />
            <DocSubHeading>{k("mechanism.tableTitle")}</DocSubHeading>
            <DocTable columns={scopeColumns} rows={scopeRows} />
          </Space>
        ),
        markdown: [
          k("mechanism.p1"),
          k("mechanism.p2"),
          `### ${k("mechanism.tableTitle")}`,
          mdTable(scopeColumns, scopeRows),
        ].join("\n\n"),
      },
      {
        id: "org-context",
        heading: k("orgContext.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("orgContext.p1")]} />
            <DocTable columns={orgColumns} rows={orgRows} />
            <DocCallout
              type="info"
              title={k("orgContext.calloutTitle")}
              description={k("orgContext.calloutDesc")}
            />
          </Space>
        ),
        markdown: [
          k("orgContext.p1"),
          mdTable(orgColumns, orgRows),
          mdCallout(k("orgContext.calloutTitle"), k("orgContext.calloutDesc")),
        ].join("\n\n"),
      },
      {
        id: "claim-contract",
        heading: k("contract.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("contract.p1")]} />
            <DocTable columns={contractColumns} rows={contractRows} />
            <DocCallout
              type="warning"
              title={k("contract.profileWarningTitle")}
              description={k("contract.profileWarningDesc")}
            />
            <DocSubHeading>{k("contract.nuancesTitle")}</DocSubHeading>
            <DocBullets items={nuanceBullets} />
            <DocSubHeading>{k("contract.userInfoExampleTitle")}</DocSubHeading>
            <DocCode
              title={`GET ${endpoints.userInfoURL}`}
              language="json"
              code={userInfoJson}
            />
          </Space>
        ),
        markdown: [
          k("contract.p1"),
          mdTable(contractColumns, contractRows),
          mdCallout(
            k("contract.profileWarningTitle"),
            k("contract.profileWarningDesc"),
          ),
          `### ${k("contract.nuancesTitle")}`,
          mdList(nuanceBullets),
          `### ${k("contract.userInfoExampleTitle")}`,
          `\`GET ${endpoints.userInfoURL}\``,
          mdCode("json", userInfoJson),
        ].join("\n\n"),
      },
      {
        id: "app-permissions-boundary",
        heading: k("boundary.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("boundary.p1"), k("boundary.p2")]} />
            <DocSubHeading>{k("boundary.bindingTitle")}</DocSubHeading>
            <DocBullets items={bindingBullets} />
          </Space>
        ),
        markdown: [
          k("boundary.p1"),
          k("boundary.p2"),
          `### ${k("boundary.bindingTitle")}`,
          mdList(bindingBullets),
        ].join("\n\n"),
      },
    ],
  };
}
