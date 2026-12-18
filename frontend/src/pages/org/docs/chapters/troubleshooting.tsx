import { Space } from "antd";
import type { HelpDocItem } from "../../../user/help/types";
import {
  DocBullets,
  DocCallout,
  DocCode,
  DocParagraphs,
  DocTable,
  mdCallout,
  mdCode,
  mdList,
  mdTable,
  type ManualContext,
  type SimpleTableColumn,
} from "./shared";

export function buildTroubleshootingDoc(ctx: ManualContext): HelpDocItem {
  const { t } = ctx;

  const rateCols: SimpleTableColumn[] = [
    {
      key: "endpoint",
      title: t("docsManual.troubleshooting.rateColEndpoint"),
      width: 240,
      code: true,
    },
    {
      key: "dimension",
      title: t("docsManual.troubleshooting.rateColDimension"),
      width: 210,
    },
    {
      key: "limit",
      title: t("docsManual.troubleshooting.rateColLimit"),
      width: 260,
    },
    {
      key: "behavior",
      title: t("docsManual.troubleshooting.rateColBehavior"),
    },
  ];
  const rateRows = [
    {
      endpoint: t("docsManual.troubleshooting.rateRow1Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow1Dimension"),
      limit: t("docsManual.troubleshooting.rateRow1Limit"),
      behavior: t("docsManual.troubleshooting.rateRow1Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow2Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow2Dimension"),
      limit: t("docsManual.troubleshooting.rateRow2Limit"),
      behavior: t("docsManual.troubleshooting.rateRow2Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow3Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow3Dimension"),
      limit: t("docsManual.troubleshooting.rateRow3Limit"),
      behavior: t("docsManual.troubleshooting.rateRow3Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow4Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow4Dimension"),
      limit: t("docsManual.troubleshooting.rateRow4Limit"),
      behavior: t("docsManual.troubleshooting.rateRow4Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow5Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow5Dimension"),
      limit: t("docsManual.troubleshooting.rateRow5Limit"),
      behavior: t("docsManual.troubleshooting.rateRow5Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow6Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow6Dimension"),
      limit: t("docsManual.troubleshooting.rateRow6Limit"),
      behavior: t("docsManual.troubleshooting.rateRow6Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow7Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow7Dimension"),
      limit: t("docsManual.troubleshooting.rateRow7Limit"),
      behavior: t("docsManual.troubleshooting.rateRow7Behavior"),
    },
    {
      endpoint: t("docsManual.troubleshooting.rateRow8Endpoint"),
      dimension: t("docsManual.troubleshooting.rateRow8Dimension"),
      limit: t("docsManual.troubleshooting.rateRow8Limit"),
      behavior: t("docsManual.troubleshooting.rateRow8Behavior"),
    },
  ];

  const formatsBullets = t("docsManual.troubleshooting.formatsBullets", {
    returnObjects: true,
  }) as string[];

  const redirectErrorSnippet = `# Only returned on GET /oauth2/authorize when prompt=none is set
HTTP/1.1 302 Found
Location: https://app.example.com/oidc/callback?error=access_denied&error_description=organization+requires+mfa&state=req_state_8f3a`;

  const jsonErrorSnippet = `# /oauth2/token — Refresh token replay
HTTP/1.1 400 Bad Request
Content-Type: application/json

{
  "error": "refresh token reuse detected"
}

# /oauth2/token — Disallowed M2M audience
HTTP/1.1 400 Bad Request
Content-Type: application/json

{
  "error": "invalid_target: audience is not allowed for this client"
}

# /api/* — Gateway / App RBAC denial
HTTP/1.1 403 Forbidden
Content-Type: application/json

{
  "error": "missing required app permission"
}`;

  const errorCols: SimpleTableColumn[] = [
    {
      key: "code",
      title: t("docsManual.troubleshooting.codesColCode"),
      width: 240,
      code: true,
    },
    {
      key: "delivery",
      title: t("docsManual.troubleshooting.codesColDelivery"),
      width: 170,
    },
    {
      key: "cause",
      title: t("docsManual.troubleshooting.codesColCause"),
      width: 270,
    },
    {
      key: "fix",
      title: t("docsManual.troubleshooting.codesColFix"),
    },
  ];
  const errorRows = [
    {
      code: "invalid client credentials",
      delivery: t("docsManual.troubleshooting.codesDelivery401Basic"),
      cause: t("docsManual.troubleshooting.codesRow1Cause"),
      fix: t("docsManual.troubleshooting.codesRow1Fix"),
    },
    {
      code: "application not approved / disabled / rejected",
      delivery: t("docsManual.troubleshooting.codesDelivery400"),
      cause: t("docsManual.troubleshooting.codesRow2Cause"),
      fix: t("docsManual.troubleshooting.codesRow2Fix"),
    },
    {
      code: "invalid code / authorization code expired or used / pkce verification failed",
      delivery: t("docsManual.troubleshooting.codesDelivery400"),
      cause: t("docsManual.troubleshooting.codesRow3Cause"),
      fix: t("docsManual.troubleshooting.codesRow3Fix"),
    },
    {
      code: "refresh token reuse detected / revoked / expired",
      delivery: t("docsManual.troubleshooting.codesDelivery400"),
      cause: t("docsManual.troubleshooting.codesRow4Cause"),
      fix: t("docsManual.troubleshooting.codesRow4Fix"),
    },
    {
      code: "invalid_scope: ...",
      delivery: t("docsManual.troubleshooting.codesDelivery400OrPromptNone"),
      cause: t("docsManual.troubleshooting.codesRow5Cause"),
      fix: t("docsManual.troubleshooting.codesRow5Fix"),
    },
    {
      code: "unauthorized_client: ...",
      delivery: t("docsManual.troubleshooting.codesDelivery400"),
      cause: t("docsManual.troubleshooting.codesRow6Cause"),
      fix: t("docsManual.troubleshooting.codesRow6Fix"),
    },
    {
      code: "invalid_target: ...",
      delivery: t("docsManual.troubleshooting.codesDelivery400"),
      cause: t("docsManual.troubleshooting.codesRow7Cause"),
      fix: t("docsManual.troubleshooting.codesRow7Fix"),
    },
    {
      code: "access_denied",
      delivery: t("docsManual.troubleshooting.codesDeliveryPromptNoneOr400"),
      cause: t("docsManual.troubleshooting.codesRow8Cause"),
      fix: t("docsManual.troubleshooting.codesRow8Fix"),
    },
    {
      code: "login_required / consent_required",
      delivery: t("docsManual.troubleshooting.codesDeliveryPromptNone"),
      cause: t("docsManual.troubleshooting.codesRow9Cause"),
      fix: t("docsManual.troubleshooting.codesRow9Fix"),
    },
    {
      code: "invalid_request",
      delivery: t("docsManual.troubleshooting.codesDeliveryPromptNoneOr400"),
      cause: t("docsManual.troubleshooting.codesRow10Cause"),
      fix: t("docsManual.troubleshooting.codesRow10Fix"),
    },
    {
      code: "invalid id_token_hint / 403 / 405 (/oauth2/logout)",
      delivery: t("docsManual.troubleshooting.codesDeliveryLogout"),
      cause: t("docsManual.troubleshooting.codesRow11Cause"),
      fix: t("docsManual.troubleshooting.codesRow11Fix"),
    },
    {
      code: "503 / 401 / 400 / 403 / 404 (Gateway Verify)",
      delivery: t("docsManual.troubleshooting.codesDeliveryGateway"),
      cause: t("docsManual.troubleshooting.codesRow12Cause"),
      fix: t("docsManual.troubleshooting.codesRow12Fix"),
    },
    {
      code: "401 / 404 (/oauth2/userinfo)",
      delivery: t("docsManual.troubleshooting.codesDelivery401Or404"),
      cause: t("docsManual.troubleshooting.codesRow13Cause"),
      fix: t("docsManual.troubleshooting.codesRow13Fix"),
    },
    {
      code: "403 / 401 (/api/app/permissions with M2M)",
      delivery: t("docsManual.troubleshooting.codesDelivery403Or401"),
      cause: t("docsManual.troubleshooting.codesRow14Cause"),
      fix: t("docsManual.troubleshooting.codesRow14Fix"),
    },
    {
      code: "429 Too Many Requests",
      delivery: t("docsManual.troubleshooting.codesDelivery429"),
      cause: t("docsManual.troubleshooting.codesRow15Cause"),
      fix: t("docsManual.troubleshooting.codesRow15Fix"),
    },
    {
      code: "503 system_not_installed",
      delivery: t("docsManual.troubleshooting.codesDelivery503"),
      cause: t("docsManual.troubleshooting.codesRow16Cause"),
      fix: t("docsManual.troubleshooting.codesRow16Fix"),
    },
  ];

  const checklistCols: SimpleTableColumn[] = [
    {
      key: "category",
      title: t("docsManual.troubleshooting.checklistColCategory"),
      width: 150,
    },
    {
      key: "item",
      title: t("docsManual.troubleshooting.checklistColItem"),
      width: 210,
    },
    {
      key: "criteria",
      title: t("docsManual.troubleshooting.checklistColCriteria"),
    },
  ];
  const checklistRows = [
    {
      category: t("docsManual.troubleshooting.checklistRow1Cat"),
      item: t("docsManual.troubleshooting.checklistRow1Item"),
      criteria: t("docsManual.troubleshooting.checklistRow1Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow2Cat"),
      item: t("docsManual.troubleshooting.checklistRow2Item"),
      criteria: t("docsManual.troubleshooting.checklistRow2Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow3Cat"),
      item: t("docsManual.troubleshooting.checklistRow3Item"),
      criteria: t("docsManual.troubleshooting.checklistRow3Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow4Cat"),
      item: t("docsManual.troubleshooting.checklistRow4Item"),
      criteria: t("docsManual.troubleshooting.checklistRow4Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow5Cat"),
      item: t("docsManual.troubleshooting.checklistRow5Item"),
      criteria: t("docsManual.troubleshooting.checklistRow5Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow6Cat"),
      item: t("docsManual.troubleshooting.checklistRow6Item"),
      criteria: t("docsManual.troubleshooting.checklistRow6Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow7Cat"),
      item: t("docsManual.troubleshooting.checklistRow7Item"),
      criteria: t("docsManual.troubleshooting.checklistRow7Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow8Cat"),
      item: t("docsManual.troubleshooting.checklistRow8Item"),
      criteria: t("docsManual.troubleshooting.checklistRow8Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow9Cat"),
      item: t("docsManual.troubleshooting.checklistRow9Item"),
      criteria: t("docsManual.troubleshooting.checklistRow9Criteria"),
    },
    {
      category: t("docsManual.troubleshooting.checklistRow10Cat"),
      item: t("docsManual.troubleshooting.checklistRow10Item"),
      criteria: t("docsManual.troubleshooting.checklistRow10Criteria"),
    },
  ];

  return {
    id: "troubleshooting",
    title: t("menu.docsTroubleshooting"),
    sections: [
      {
        id: "rate-limits",
        heading: t("docsManual.troubleshooting.rateLimitsHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.troubleshooting.rateLimitsIntro")]}
            />
            <DocTable columns={rateCols} rows={rateRows} />
            <DocCallout
              type="info"
              title={t("docsManual.troubleshooting.rateTipTitle")}
              description={t("docsManual.troubleshooting.rateTipDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.troubleshooting.rateLimitsIntro"),
          "",
          mdTable(rateCols, rateRows),
          "",
          mdCallout(
            t("docsManual.troubleshooting.rateTipTitle"),
            t("docsManual.troubleshooting.rateTipDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "error-formats",
        heading: t("docsManual.troubleshooting.formatsHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.troubleshooting.formatsIntro")]}
            />
            <DocBullets items={formatsBullets} />
            <DocCode
              title={t("docsManual.troubleshooting.formatsRedirectCodeTitle")}
              language="http"
              code={redirectErrorSnippet}
            />
            <DocCode
              title={t("docsManual.troubleshooting.formatsJsonCodeTitle")}
              language="http"
              code={jsonErrorSnippet}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.troubleshooting.formatsIntro"),
          "",
          mdList(formatsBullets),
          "",
          mdCode("http", redirectErrorSnippet),
          "",
          mdCode("http", jsonErrorSnippet),
        ].join("\n"),
      },
      {
        id: "error-codes",
        heading: t("docsManual.troubleshooting.codesHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.troubleshooting.codesIntro")]}
            />
            <DocTable columns={errorCols} rows={errorRows} />
          </Space>
        ),
        markdown: [
          t("docsManual.troubleshooting.codesIntro"),
          "",
          mdTable(errorCols, errorRows),
        ].join("\n"),
      },
      {
        id: "launch-checklist",
        heading: t("docsManual.troubleshooting.checklistHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.troubleshooting.checklistIntro")]}
            />
            <DocTable columns={checklistCols} rows={checklistRows} />
            <DocCallout
              type="success"
              title={t("docsManual.troubleshooting.checklistTipTitle")}
              description={t("docsManual.troubleshooting.checklistTipDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.troubleshooting.checklistIntro"),
          "",
          mdTable(checklistCols, checklistRows),
          "",
          mdCallout(
            t("docsManual.troubleshooting.checklistTipTitle"),
            t("docsManual.troubleshooting.checklistTipDesc"),
          ),
        ].join("\n"),
      },
    ],
  };
}
