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

export function buildM2MOpenapiDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints } = ctx;
  const k = (path: string) => t(`docsManual.m2m.${path}`);

  const overviewParagraphs = [
    k("overview.paragraphs.0"),
    k("overview.paragraphs.1"),
  ];

  const conceptColumns: SimpleTableColumn[] = [
    { key: "concept", title: k("overview.conceptCols.concept"), width: 220 },
    { key: "desc", title: k("overview.conceptCols.desc") },
  ];

  const conceptRows: Array<Record<string, string>> = [
    {
      concept: k("overview.concepts.apiResource.name"),
      desc: k("overview.concepts.apiResource.desc"),
    },
    {
      concept: k("overview.concepts.clientApp.name"),
      desc: k("overview.concepts.clientApp.desc"),
    },
    {
      concept: k("overview.concepts.m2mToken.name"),
      desc: k("overview.concepts.m2mToken.desc"),
    },
  ];

  const setupSteps = [
    k("setup.steps.0"),
    k("setup.steps.1"),
    k("setup.steps.2"),
  ];

  const ruleColumns: SimpleTableColumn[] = [
    { key: "dimension", title: k("rules.cols.dimension"), width: 190 },
    { key: "rule", title: k("rules.cols.rule") },
    { key: "error", title: k("rules.cols.error"), width: 260, code: true },
  ];

  const ruleRows: Array<Record<string, string>> = [
    {
      dimension: k("rules.rows.grantType.dimension"),
      rule: k("rules.rows.grantType.rule"),
      error: k("rules.rows.grantType.error"),
    },
    {
      dimension: k("rules.rows.audience.dimension"),
      rule: k("rules.rows.audience.rule"),
      error: k("rules.rows.audience.error"),
    },
    {
      dimension: k("rules.rows.scope.dimension"),
      rule: k("rules.rows.scope.rule"),
      error: k("rules.rows.scope.error"),
    },
    {
      dimension: k("rules.rows.clientStatus.dimension"),
      rule: k("rules.rows.clientStatus.rule"),
      error: k("rules.rows.clientStatus.error"),
    },
  ];

  const reqColumns: SimpleTableColumn[] = [
    { key: "param", title: k("requestResponse.reqCols.param"), width: 185, code: true },
    { key: "required", title: k("requestResponse.reqCols.required"), width: 110 },
    { key: "desc", title: k("requestResponse.reqCols.desc") },
  ];

  const reqRows: Array<Record<string, string>> = [
    {
      param: "grant_type",
      required: k("requestResponse.req.yes"),
      desc: k("requestResponse.reqParams.grantType"),
    },
    {
      param: "audience",
      required: k("requestResponse.req.recommended"),
      desc: k("requestResponse.reqParams.audience"),
    },
    {
      param: "scope",
      required: k("requestResponse.req.recommended"),
      desc: k("requestResponse.reqParams.scope"),
    },
    {
      param: "Authorization / client_*",
      required: k("requestResponse.req.yes"),
      desc: k("requestResponse.reqParams.clientAuth"),
    },
  ];

  const m2mCurl = [
    `curl -X POST "${endpoints.tokenURL}" \\`,
    '  -u "app_orders_sync:YOUR_CLIENT_SECRET" \\',
    '  -H "Content-Type: application/x-www-form-urlencoded" \\',
    '  --data-urlencode "grant_type=client_credentials" \\',
    '  --data-urlencode "audience=https://api.example.com/orders" \\',
    '  --data-urlencode "scope=orders:read orders:write"',
  ].join("\n");

  const m2mTokenResponse = JSON.stringify(
    {
      access_token: "eyJhbGciOiJSUzI1NiIsImtpZCI6ImtleS0xIiwidHlwIjoiSldUIn0...",
      token_type: "Bearer",
      expires_in: 900,
      scope: "orders:read orders:write",
      audience: "https://api.example.com/orders",
    },
    null,
    2,
  );

  const m2mJwtPayload = JSON.stringify(
    {
      iss: endpoints.issuer,
      sub: "client:app_orders_sync",
      aud: "https://api.example.com/orders",
      azp: "app_orders_sync",
      client_id: "app_orders_sync",
      token_use: "client_credentials",
      gty: "client_credentials",
      scope: "orders:read orders:write",
      app_epoch: 3,
      org_id: "org_01J...",
      iat: 1735689600,
      exp: 1735690500,
    },
    null,
    2,
  );

  const claimColumns: SimpleTableColumn[] = [
    { key: "claim", title: k("requestResponse.claimCols.claim"), width: 165, code: true },
    { key: "type", title: k("requestResponse.claimCols.type"), width: 100, code: true },
    { key: "desc", title: k("requestResponse.claimCols.desc") },
  ];

  const claimRows: Array<Record<string, string>> = [
    { claim: "iss", type: "string", desc: k("requestResponse.claims.iss") },
    { claim: "sub", type: "string", desc: k("requestResponse.claims.sub") },
    { claim: "aud", type: "string", desc: k("requestResponse.claims.aud") },
    { claim: "azp / client_id", type: "string", desc: k("requestResponse.claims.azpClientId") },
    { claim: "token_use", type: "string", desc: k("requestResponse.claims.tokenUse") },
    { claim: "gty", type: "string", desc: k("requestResponse.claims.gty") },
    { claim: "scope", type: "string", desc: k("requestResponse.claims.scope") },
    { claim: "app_epoch", type: "integer", desc: k("requestResponse.claims.appEpoch") },
    { claim: "org_id", type: "string", desc: k("requestResponse.claims.orgId") },
    { claim: "iat / exp", type: "integer", desc: k("requestResponse.claims.iatExp") },
  ];

  const localBullets = [
    k("resourceVerification.localBullets.0"),
    k("resourceVerification.localBullets.1"),
    k("resourceVerification.localBullets.2"),
    k("resourceVerification.localBullets.3"),
    k("resourceVerification.localBullets.4"),
  ];

  const revokeBullets = [
    k("resourceVerification.revokeBullets.0"),
    k("resourceVerification.revokeBullets.1"),
    k("resourceVerification.revokeBullets.2"),
  ];

  return {
    id: "m2m-openapi",
    title: t("menu.docsM2MOpenAPI"),
    sections: [
      {
        id: "overview",
        heading: k("overview.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={overviewParagraphs} />
            <DocTable columns={conceptColumns} rows={conceptRows} />
            <DocCallout
              type="info"
              title={k("overview.pureM2MTitle")}
              description={k("overview.pureM2MDesc")}
            />
          </Space>
        ),
        markdown: [
          ...overviewParagraphs,
          mdTable(conceptColumns, conceptRows),
          mdCallout(k("overview.pureM2MTitle"), k("overview.pureM2MDesc")),
        ].join("\n\n"),
      },
      {
        id: "setup",
        heading: k("setup.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("setup.intro")]} />
            <DocSteps items={setupSteps} />
            <DocCallout
              type="info"
              title={k("setup.constraintsTitle")}
              description={k("setup.constraintsDesc")}
            />
          </Space>
        ),
        markdown: [
          k("setup.intro"),
          mdOrderedList(setupSteps),
          mdCallout(k("setup.constraintsTitle"), k("setup.constraintsDesc")),
        ].join("\n\n"),
      },
      {
        id: "scope-audience-rules",
        heading: k("rules.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("rules.intro")]} />
            <DocTable columns={ruleColumns} rows={ruleRows} />
            <DocCallout
              type="info"
              title={k("rules.tipTitle")}
              description={k("rules.tipDesc")}
            />
          </Space>
        ),
        markdown: [
          k("rules.intro"),
          mdTable(ruleColumns, ruleRows),
          mdCallout(k("rules.tipTitle"), k("rules.tipDesc")),
        ].join("\n\n"),
      },
      {
        id: "request-response",
        heading: k("requestResponse.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("requestResponse.intro")]} />
            <DocTable columns={reqColumns} rows={reqRows} />
            <DocCode
              title={k("requestResponse.curlTitle")}
              language="bash"
              code={m2mCurl}
            />
            <DocCode
              title={k("requestResponse.respTitle")}
              language="json"
              code={m2mTokenResponse}
            />
            <DocParagraphs items={[k("requestResponse.respNote")]} />
            <DocSubHeading>{k("requestResponse.jwtSubHeading")}</DocSubHeading>
            <DocCode
              title={k("requestResponse.jwtTitle")}
              language="json"
              code={m2mJwtPayload}
            />
            <DocTable columns={claimColumns} rows={claimRows} />
          </Space>
        ),
        markdown: [
          k("requestResponse.intro"),
          mdTable(reqColumns, reqRows),
          mdCode("bash", m2mCurl),
          mdCode("json", m2mTokenResponse),
          k("requestResponse.respNote"),
          `### ${k("requestResponse.jwtSubHeading")}`,
          mdCode("json", m2mJwtPayload),
          mdTable(claimColumns, claimRows),
        ].join("\n\n"),
      },
      {
        id: "resource-verification",
        heading: k("resourceVerification.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("resourceVerification.localSubHeading")}</DocSubHeading>
            <DocBullets items={localBullets} />
            <DocSubHeading>{k("resourceVerification.revokeSubHeading")}</DocSubHeading>
            <DocBullets items={revokeBullets} />
            <DocCallout
              type="warning"
              title={k("resourceVerification.warningTitle")}
              description={k("resourceVerification.warningDesc")}
            />
          </Space>
        ),
        markdown: [
          `### ${k("resourceVerification.localSubHeading")}`,
          mdList(localBullets),
          `### ${k("resourceVerification.revokeSubHeading")}`,
          mdList(revokeBullets),
          mdCallout(
            k("resourceVerification.warningTitle"),
            k("resourceVerification.warningDesc"),
          ),
        ].join("\n\n"),
      },
    ],
  };
}
