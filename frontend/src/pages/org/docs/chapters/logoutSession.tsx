import { Space } from "antd";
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

export function buildLogoutSessionDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints } = ctx;

  const modelCols: SimpleTableColumn[] = [
    {
      key: "endpoint",
      title: t("docsManual.logout.modelColEndpoint"),
      width: 210,
      code: true,
    },
    {
      key: "mode",
      title: t("docsManual.logout.modelColMode"),
      width: 240,
    },
    {
      key: "scope",
      title: t("docsManual.logout.modelColScope"),
      width: 290,
    },
    {
      key: "scenario",
      title: t("docsManual.logout.modelColScenario"),
      width: 210,
    },
  ];
  const modelRows = [
    {
      endpoint: t("docsManual.logout.modelRowOidcEndpoint"),
      mode: t("docsManual.logout.modelRowOidcMode"),
      scope: t("docsManual.logout.modelRowOidcScope"),
      scenario: t("docsManual.logout.modelRowOidcScenario"),
    },
    {
      endpoint: t("docsManual.logout.modelRowApiEndpoint"),
      mode: t("docsManual.logout.modelRowApiMode"),
      scope: t("docsManual.logout.modelRowApiScope"),
      scenario: t("docsManual.logout.modelRowApiScenario"),
    },
  ];

  const paramCols: SimpleTableColumn[] = [
    {
      key: "name",
      title: t("docsManual.logout.matrixParamColName"),
      width: 210,
      code: true,
    },
    {
      key: "required",
      title: t("docsManual.logout.matrixParamColRequired"),
      width: 170,
    },
    {
      key: "desc",
      title: t("docsManual.logout.matrixParamColDesc"),
    },
  ];
  const paramRows = [
    {
      name: "id_token_hint",
      required: t("docsManual.logout.matrixParamRequiredNo"),
      desc: t("docsManual.logout.matrixParamIdTokenDesc"),
    },
    {
      name: "client_id",
      required: t("docsManual.logout.matrixParamRequiredOptional"),
      desc: t("docsManual.logout.matrixParamClientIdDesc"),
    },
    {
      name: "post_logout_redirect_uri",
      required: t("docsManual.logout.matrixParamRequiredOptional"),
      desc: t("docsManual.logout.matrixParamRedirectDesc"),
    },
    {
      name: "state",
      required: t("docsManual.logout.matrixParamRequiredOptional"),
      desc: t("docsManual.logout.matrixParamStateDesc"),
    },
  ];

  const matrixCols: SimpleTableColumn[] = [
    {
      key: "condition",
      title: t("docsManual.logout.matrixColCase"),
      width: 340,
    },
    {
      key: "result",
      title: t("docsManual.logout.matrixColResult"),
      width: 200,
    },
    {
      key: "reason",
      title: t("docsManual.logout.matrixColReason"),
    },
  ];
  const matrixRows = [
    {
      condition: t("docsManual.logout.matrixRow1Case"),
      result: t("docsManual.logout.matrixRow1Result"),
      reason: t("docsManual.logout.matrixRow1Reason"),
    },
    {
      condition: t("docsManual.logout.matrixRow2Case"),
      result: t("docsManual.logout.matrixRow2Result"),
      reason: t("docsManual.logout.matrixRow2Reason"),
    },
    {
      condition: t("docsManual.logout.matrixRow3Case"),
      result: t("docsManual.logout.matrixRow3Result"),
      reason: t("docsManual.logout.matrixRow3Reason"),
    },
    {
      condition: t("docsManual.logout.matrixRow4Case"),
      result: t("docsManual.logout.matrixRow4Result"),
      reason: t("docsManual.logout.matrixRow4Reason"),
    },
    {
      condition: t("docsManual.logout.matrixRow5Case"),
      result: t("docsManual.logout.matrixRow5Result"),
      reason: t("docsManual.logout.matrixRow5Reason"),
    },
    {
      condition: t("docsManual.logout.matrixRow6Case"),
      result: t("docsManual.logout.matrixRow6Result"),
      reason: t("docsManual.logout.matrixRow6Reason"),
    },
  ];

  const logoutUrlSnippet = `# Option A: Fresh unexpired id_token (exp within 15m TTL)
${endpoints.browserLogoutURL}?id_token_hint=<FRESH_ID_TOKEN>\\
  &post_logout_redirect_uri=https%3A%2F%2Fapp.example.com%2Flogged-out\\
  &state=logout_state_123456

# Option B: Omit expired id_token_hint and pass client_id (avoids 400 invalid id_token_hint)
${endpoints.browserLogoutURL}?client_id=<CLIENT_ID>\\
  &post_logout_redirect_uri=https%3A%2F%2Fapp.example.com%2Flogged-out\\
  &state=logout_state_123456`;

  const frontchannelCompareItems = t(
    "docsManual.logout.frontchannelCompareBullets",
    { returnObjects: true },
  ) as string[];
  const frontchannelChecklistItems = t(
    "docsManual.logout.frontchannelChecklist",
    { returnObjects: true },
  ) as string[];

  const frontchannelSnippet = `# 1. Request sent by MySSO inside a hidden iframe (referrerPolicy="no-referrer")
GET https://app.example.com/oidc/frontchannel-logout?iss=${encodeURIComponent(endpoints.issuer)}&client_id=<CLIENT_ID> HTTP/1.1
Host: app.example.com
Cookie: app_session=<SESSION_ID>

# 2. Required response headers from your application
# NOTE: frame-ancestors MUST allow MySSO's Frontend Origin (FrontendBase where
# /logout-complete renders), NOT the backend API origin if they are separate!
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Cache-Control: no-store
Content-Security-Policy: frame-ancestors 'self' https://sso-frontend.example.com
Set-Cookie: app_session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=None`;

  const invalidationCols: SimpleTableColumn[] = [
    {
      key: "trigger",
      title: t("docsManual.logout.invalidationColTrigger"),
      width: 240,
    },
    {
      key: "actions",
      title: t("docsManual.logout.invalidationColActions"),
      width: 310,
    },
    {
      key: "impact",
      title: t("docsManual.logout.invalidationColImpact"),
    },
  ];
  const invalidationRows = [
    {
      trigger: t("docsManual.logout.invalidationRow1Trigger"),
      actions: t("docsManual.logout.invalidationRow1Actions"),
      impact: t("docsManual.logout.invalidationRow1Impact"),
    },
    {
      trigger: t("docsManual.logout.invalidationRow2Trigger"),
      actions: t("docsManual.logout.invalidationRow2Actions"),
      impact: t("docsManual.logout.invalidationRow2Impact"),
    },
    {
      trigger: t("docsManual.logout.invalidationRow3Trigger"),
      actions: t("docsManual.logout.invalidationRow3Actions"),
      impact: t("docsManual.logout.invalidationRow3Impact"),
    },
  ];

  return {
    id: "logout-session",
    title: t("menu.docsLogoutSession"),
    sections: [
      {
        id: "model",
        heading: t("docsManual.logout.modelHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[t("docsManual.logout.modelIntro")]} />
            <DocTable columns={modelCols} rows={modelRows} />
            <DocCallout
              type="warning"
              title={t("docsManual.logout.modelSameOriginTitle")}
              description={t("docsManual.logout.modelSameOriginDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.logout.modelIntro"),
          "",
          mdTable(modelCols, modelRows),
          "",
          mdCallout(
            t("docsManual.logout.modelSameOriginTitle"),
            t("docsManual.logout.modelSameOriginDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "get-logout-matrix",
        heading: t("docsManual.logout.matrixHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[t("docsManual.logout.matrixIntro")]} />
            <DocSubHeading>
              {t("docsManual.logout.matrixParamsSubHeading")}
            </DocSubHeading>
            <DocTable columns={paramCols} rows={paramRows} />
            <DocSubHeading>
              {t("docsManual.logout.matrixRulesSubHeading")}
            </DocSubHeading>
            <DocTable columns={matrixCols} rows={matrixRows} />
            <DocCode
              title={t("docsManual.logout.matrixCodeTitle")}
              language="text"
              code={logoutUrlSnippet}
            />
            <DocCallout
              type="warning"
              title={t("docsManual.logout.matrixTipTitle")}
              description={t("docsManual.logout.matrixTipDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.logout.matrixIntro"),
          "",
          `### ${t("docsManual.logout.matrixParamsSubHeading")}`,
          "",
          mdTable(paramCols, paramRows),
          "",
          `### ${t("docsManual.logout.matrixRulesSubHeading")}`,
          "",
          mdTable(matrixCols, matrixRows),
          "",
          mdCode("text", logoutUrlSnippet),
          "",
          mdCallout(
            t("docsManual.logout.matrixTipTitle"),
            t("docsManual.logout.matrixTipDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "frontchannel-logout",
        heading: t("docsManual.logout.frontchannelHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[t("docsManual.logout.frontchannelIntro")]} />
            <DocBullets items={frontchannelCompareItems} />
            <DocSubHeading>
              {t("docsManual.logout.frontchannelChecklistSubHeading")}
            </DocSubHeading>
            <DocBullets items={frontchannelChecklistItems} />
            <DocCode
              title={t("docsManual.logout.frontchannelCodeTitle")}
              language="http"
              code={frontchannelSnippet}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.logout.frontchannelIntro"),
          "",
          mdList(frontchannelCompareItems),
          "",
          `### ${t("docsManual.logout.frontchannelChecklistSubHeading")}`,
          "",
          mdList(frontchannelChecklistItems),
          "",
          mdCode("http", frontchannelSnippet),
        ].join("\n"),
      },
      {
        id: "session-invalidation",
        heading: t("docsManual.logout.invalidationHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[t("docsManual.logout.invalidationIntro")]} />
            <DocTable columns={invalidationCols} rows={invalidationRows} />
            <DocCallout
              type="info"
              title={t("docsManual.logout.invalidationAdviceTitle")}
              description={t("docsManual.logout.invalidationAdviceDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.logout.invalidationIntro"),
          "",
          mdTable(invalidationCols, invalidationRows),
          "",
          mdCallout(
            t("docsManual.logout.invalidationAdviceTitle"),
            t("docsManual.logout.invalidationAdviceDesc"),
          ),
        ].join("\n"),
      },
    ],
  };
}
