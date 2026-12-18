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

export function buildAuthTokensDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints } = ctx;
  const k = (path: string) => t(`docsManual.authTokens.${path}`);

  const authParamColumns: SimpleTableColumn[] = [
    { key: "param", title: k("authorize.paramCols.param"), width: 190, code: true },
    { key: "required", title: k("authorize.paramCols.required"), width: 100 },
    { key: "type", title: k("authorize.paramCols.type"), width: 95, code: true },
    { key: "desc", title: k("authorize.paramCols.desc") },
  ];

  const authParamRows: Array<Record<string, string>> = [
    { param: "client_id", required: k("authorize.req.yes"), type: "string", desc: k("authorize.params.clientId") },
    { param: "redirect_uri", required: k("authorize.req.yes"), type: "string", desc: k("authorize.params.redirectUri") },
    { param: "response_type", required: k("authorize.req.yes"), type: "string", desc: k("authorize.params.responseType") },
    { param: "scope", required: k("authorize.req.no"), type: "string", desc: k("authorize.params.scope") },
    { param: "state", required: k("authorize.req.recommended"), type: "string", desc: k("authorize.params.state") },
    { param: "nonce", required: k("authorize.req.recommended"), type: "string", desc: k("authorize.params.nonce") },
    { param: "code_challenge", required: k("authorize.req.recommended"), type: "string", desc: k("authorize.params.codeChallenge") },
    { param: "code_challenge_method", required: k("authorize.req.recommended"), type: "string", desc: k("authorize.params.codeChallengeMethod") },
    { param: "prompt", required: k("authorize.req.no"), type: "string", desc: k("authorize.params.prompt") },
    { param: "max_age", required: k("authorize.req.no"), type: "integer", desc: k("authorize.params.maxAge") },
    { param: "acr_values", required: k("authorize.req.no"), type: "string", desc: k("authorize.params.acrValues") },
  ];

  const pkceRules = [
    k("authorize.pkceRules.0"),
    k("authorize.pkceRules.1"),
    k("authorize.pkceRules.2"),
    k("authorize.pkceRules.3"),
  ];

  const consentRules = [
    k("authorize.consentRules.0"),
    k("authorize.consentRules.1"),
  ];

  const acrColumns: SimpleTableColumn[] = [
    { key: "acr", title: k("authorize.acrCols.acr"), width: 260, code: true },
    { key: "category", title: k("authorize.acrCols.category"), width: 240 },
    { key: "desc", title: k("authorize.acrCols.desc") },
  ];

  const acrRows: Array<Record<string, string>> = [
    { acr: "urn:mysso:acr:password", category: k("authorize.acrCategory.single"), desc: k("authorize.acrRows.password") },
    { acr: "urn:mysso:acr:email-otp", category: k("authorize.acrCategory.single"), desc: k("authorize.acrRows.emailOtp") },
    { acr: "urn:mysso:acr:sms-otp", category: k("authorize.acrCategory.single"), desc: k("authorize.acrRows.smsOtp") },
    { acr: "urn:mysso:acr:qr-login", category: k("authorize.acrCategory.single"), desc: k("authorize.acrRows.qrLogin") },
    { acr: "urn:mysso:acr:magic-link", category: k("authorize.acrCategory.single"), desc: k("authorize.acrRows.magicLink") },
    { acr: "urn:mysso:acr:passkey", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.passkey") },
    { acr: "urn:mysso:acr:password+mfa", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.passwordMfa") },
    { acr: "urn:mysso:acr:email-otp+mfa", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.emailOtpMfa") },
    { acr: "urn:mysso:acr:sms-otp+mfa", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.smsOtpMfa") },
    { acr: "urn:mysso:acr:qr-login+mfa", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.qrLoginMfa") },
    { acr: "urn:mysso:acr:magic-link+mfa", category: k("authorize.acrCategory.mfa"), desc: k("authorize.acrRows.magicLinkMfa") },
  ];

  const authorizeUrlExample = [
    `${endpoints.authorizeURL}?`,
    "  client_id=app_demo_web",
    "  &redirect_uri=https%3A%2F%2Fapp.example.com%2Fauth%2Fcallback",
    "  &response_type=code",
    "  &scope=openid%20profile%20email",
    "  &state=8b1d5f4a9c2e41a7",
    "  &nonce=f3a90c7d12e84b61",
    "  &code_challenge=E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
    "  &code_challenge_method=S256",
  ].join("\n");

  const tokenReqColumns: SimpleTableColumn[] = [
    { key: "param", title: k("tokenExchange.reqCols.param"), width: 165, code: true },
    { key: "required", title: k("tokenExchange.reqCols.required"), width: 110 },
    { key: "desc", title: k("tokenExchange.reqCols.desc") },
  ];

  const tokenReqRows: Array<Record<string, string>> = [
    { param: "grant_type", required: k("authorize.req.yes"), desc: k("tokenExchange.reqParams.grantType") },
    { param: "code", required: k("authorize.req.yes"), desc: k("tokenExchange.reqParams.code") },
    { param: "redirect_uri", required: k("authorize.req.yes"), desc: k("tokenExchange.reqParams.redirectUri") },
    { param: "code_verifier", required: k("authorize.req.conditional"), desc: k("tokenExchange.reqParams.codeVerifier") },
    { param: "client_id", required: k("authorize.req.conditional"), desc: k("tokenExchange.reqParams.clientId") },
    { param: "client_secret", required: k("authorize.req.conditional"), desc: k("tokenExchange.reqParams.clientSecret") },
  ];

  const tokenRespColumns: SimpleTableColumn[] = [
    { key: "field", title: k("tokenExchange.respCols.field"), width: 150, code: true },
    { key: "type", title: k("tokenExchange.respCols.type"), width: 200 },
    { key: "ttl", title: k("tokenExchange.respCols.ttl"), width: 150 },
    { key: "desc", title: k("tokenExchange.respCols.desc") },
  ];

  const tokenRespRows: Array<Record<string, string>> = [
    { field: "access_token", type: k("tokenExchange.respRows.accessToken.type"), ttl: k("tokenExchange.respRows.accessToken.ttl"), desc: k("tokenExchange.respRows.accessToken.desc") },
    { field: "token_type", type: k("tokenExchange.respRows.tokenType.type"), ttl: k("tokenExchange.respRows.tokenType.ttl"), desc: k("tokenExchange.respRows.tokenType.desc") },
    { field: "expires_in", type: k("tokenExchange.respRows.expiresIn.type"), ttl: k("tokenExchange.respRows.expiresIn.ttl"), desc: k("tokenExchange.respRows.expiresIn.desc") },
    { field: "id_token", type: k("tokenExchange.respRows.idToken.type"), ttl: k("tokenExchange.respRows.idToken.ttl"), desc: k("tokenExchange.respRows.idToken.desc") },
    { field: "refresh_token", type: k("tokenExchange.respRows.refreshToken.type"), ttl: k("tokenExchange.respRows.refreshToken.ttl"), desc: k("tokenExchange.respRows.refreshToken.desc") },
    { field: "scope", type: k("tokenExchange.respRows.scope.type"), ttl: k("tokenExchange.respRows.scope.ttl"), desc: k("tokenExchange.respRows.scope.desc") },
  ];

  const tokenExchangeCurl = [
    `curl -X POST "${endpoints.tokenURL}" \\`,
    '  -u "app_demo_web:YOUR_CLIENT_SECRET" \\',
    '  -H "Content-Type: application/x-www-form-urlencoded" \\',
    '  --data-urlencode "grant_type=authorization_code" \\',
    '  --data-urlencode "code=AUTH_CODE_FROM_CALLBACK" \\',
    '  --data-urlencode "redirect_uri=https://app.example.com/auth/callback" \\',
    '  --data-urlencode "code_verifier=dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"',
  ].join("\n");

  const tokenExchangeResponse = JSON.stringify(
    {
      access_token: "eyJhbGciOiJSUzI1NiIsImtpZCI6ImtleS0xIiwidHlwIjoiSldUIn0...",
      token_type: "Bearer",
      expires_in: 900,
      id_token: "eyJhbGciOiJSUzI1NiIsImtpZCI6ImtleS0xIiwidHlwIjoiSldUIn0...",
      refresh_token: "rt_9f8e7d6c5b4a3210fedcba9876543210",
      scope: "openid profile email",
    },
    null,
    2,
  );

  const idTokenChecklist = [
    k("idTokenVerification.checklist.0"),
    k("idTokenVerification.checklist.1"),
    k("idTokenVerification.checklist.2"),
    k("idTokenVerification.checklist.3"),
    k("idTokenVerification.checklist.4"),
    k("idTokenVerification.checklist.5"),
    k("idTokenVerification.checklist.6"),
  ];

  const idTokenClaimsNotes = [
    k("idTokenVerification.claimsNotes.0"),
    k("idTokenVerification.claimsNotes.1"),
  ];

  const refreshReqColumns: SimpleTableColumn[] = [
    { key: "param", title: k("refreshRotation.reqCols.param"), width: 165, code: true },
    { key: "required", title: k("refreshRotation.reqCols.required"), width: 100 },
    { key: "desc", title: k("refreshRotation.reqCols.desc") },
  ];

  const refreshReqRows: Array<Record<string, string>> = [
    { param: "grant_type", required: k("authorize.req.yes"), desc: k("refreshRotation.reqParams.grantType") },
    { param: "refresh_token", required: k("authorize.req.yes"), desc: k("refreshRotation.reqParams.refreshToken") },
    { param: "Authorization / client_*", required: k("authorize.req.yes"), desc: k("refreshRotation.reqParams.clientAuth") },
  ];

  const refreshRules = [
    k("refreshRotation.rules.0"),
    k("refreshRotation.rules.1"),
    k("refreshRotation.rules.2"),
    k("refreshRotation.rules.3"),
    k("refreshRotation.rules.4"),
  ];

  const refreshCurl = [
    `curl -X POST "${endpoints.tokenURL}" \\`,
    '  -u "app_demo_web:YOUR_CLIENT_SECRET" \\',
    '  -H "Content-Type: application/x-www-form-urlencoded" \\',
    '  --data-urlencode "grant_type=refresh_token" \\',
    '  --data-urlencode "refresh_token=rt_9f8e7d6c5b4a3210fedcba9876543210"',
  ].join("\n");

  const introspectCurl = [
    `curl -X POST "${endpoints.introspectionURL}" \\`,
    '  -u "app_demo_web:YOUR_CLIENT_SECRET" \\',
    '  -H "Content-Type: application/x-www-form-urlencoded" \\',
    '  --data-urlencode "token=eyJhbGciOiJSUzI1NiIsImtpZCI6ImtleS0xIiwidHlwIjoiSldUIn0..."',
  ].join("\n");

  const introspectResp = JSON.stringify(
    {
      active: true,
      token_type: "Bearer",
      client_id: "app_demo_web",
      iss: endpoints.issuer,
      sub: "u_10042",
      scope: "openid profile email",
      exp: 1735690500,
      iat: 1735689600,
      aud: "mysso-resource",
    },
    null,
    2,
  );

  const introspectFieldColumns: SimpleTableColumn[] = [
    { key: "field", title: k("introspectRevoke.introspectFieldCols.field"), width: 150, code: true },
    { key: "type", title: k("introspectRevoke.introspectFieldCols.type"), width: 100, code: true },
    { key: "desc", title: k("introspectRevoke.introspectFieldCols.desc") },
  ];

  const introspectFieldRows: Array<Record<string, string>> = [
    { field: "active", type: "boolean", desc: k("introspectRevoke.introspectFields.active") },
    { field: "token_type", type: "string", desc: k("introspectRevoke.introspectFields.tokenType") },
    { field: "client_id", type: "string", desc: k("introspectRevoke.introspectFields.clientId") },
    { field: "iss", type: "string", desc: k("introspectRevoke.introspectFields.iss") },
    { field: "sub", type: "string", desc: k("introspectRevoke.introspectFields.sub") },
    { field: "scope", type: "string", desc: k("introspectRevoke.introspectFields.scope") },
    { field: "exp", type: "integer", desc: k("introspectRevoke.introspectFields.exp") },
    { field: "iat", type: "integer", desc: k("introspectRevoke.introspectFields.iat") },
    { field: "aud", type: "string", desc: k("introspectRevoke.introspectFields.aud") },
    { field: "token_use", type: "string", desc: k("introspectRevoke.introspectFields.tokenUse") },
  ];

  const revokeCurl = [
    `curl -X POST "${endpoints.revocationURL}" \\`,
    '  -u "app_demo_web:YOUR_CLIENT_SECRET" \\',
    '  -H "Content-Type: application/x-www-form-urlencoded" \\',
    '  --data-urlencode "token=rt_9f8e7d6c5b4a3210fedcba9876543210"',
  ].join("\n");

  const tokenExchangeParagraphs = [
    k("tokenExchange.paragraphs.0"),
    k("tokenExchange.paragraphs.1"),
  ];
  const introspectParagraphs = [
    k("introspectRevoke.introspectParagraphs.0"),
    k("introspectRevoke.introspectParagraphs.1"),
  ];
  const revokeParagraphs = [
    k("introspectRevoke.revokeParagraphs.0"),
    k("introspectRevoke.revokeParagraphs.1"),
  ];

  return {
    id: "auth-tokens",
    title: t("menu.docsAuthTokens"),
    sections: [
      {
        id: "authorize",
        heading: k("authorize.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("authorize.intro")]} />
            <DocTable columns={authParamColumns} rows={authParamRows} />
            <DocCallout
              type="info"
              title={k("authorize.orgRoutingTitle")}
              description={k("authorize.orgRoutingDesc")}
            />
            <DocSubHeading>{k("authorize.pkceSubHeading")}</DocSubHeading>
            <DocBullets items={pkceRules} />
            <DocSubHeading>{k("authorize.consentSubHeading")}</DocSubHeading>
            <DocBullets items={consentRules} />
            <DocSubHeading>{k("authorize.acrSubHeading")}</DocSubHeading>
            <DocParagraphs items={[k("authorize.acrIntro")]} />
            <DocTable columns={acrColumns} rows={acrRows} />
            <DocCode
              title={k("authorize.exampleTitle")}
              language="http"
              code={authorizeUrlExample}
            />
          </Space>
        ),
        markdown: [
          k("authorize.intro"),
          mdTable(authParamColumns, authParamRows),
          mdCallout(k("authorize.orgRoutingTitle"), k("authorize.orgRoutingDesc")),
          `### ${k("authorize.pkceSubHeading")}`,
          mdList(pkceRules),
          `### ${k("authorize.consentSubHeading")}`,
          mdList(consentRules),
          `### ${k("authorize.acrSubHeading")}`,
          k("authorize.acrIntro"),
          mdTable(acrColumns, acrRows),
          mdCode("http", authorizeUrlExample),
        ].join("\n\n"),
      },
      {
        id: "token-exchange",
        heading: k("tokenExchange.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={tokenExchangeParagraphs} />
            <DocTable columns={tokenReqColumns} rows={tokenReqRows} />
            <DocSubHeading>{k("tokenExchange.respSubHeading")}</DocSubHeading>
            <DocTable columns={tokenRespColumns} rows={tokenRespRows} />
            <DocCode
              title={k("tokenExchange.curlTitle")}
              language="bash"
              code={tokenExchangeCurl}
            />
            <DocCode
              title={k("tokenExchange.responseTitle")}
              language="json"
              code={tokenExchangeResponse}
            />
          </Space>
        ),
        markdown: [
          ...tokenExchangeParagraphs,
          mdTable(tokenReqColumns, tokenReqRows),
          `### ${k("tokenExchange.respSubHeading")}`,
          mdTable(tokenRespColumns, tokenRespRows),
          mdCode("bash", tokenExchangeCurl),
          mdCode("json", tokenExchangeResponse),
        ].join("\n\n"),
      },
      {
        id: "id-token-verification",
        heading: k("idTokenVerification.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("idTokenVerification.intro")]} />
            <DocBullets items={idTokenChecklist} />
            <DocSubHeading>{k("idTokenVerification.claimsNoteSubHeading")}</DocSubHeading>
            <DocBullets items={idTokenClaimsNotes} />
            <DocCallout
              type="warning"
              title={k("idTokenVerification.warningTitle")}
              description={k("idTokenVerification.warningDesc")}
            />
          </Space>
        ),
        markdown: [
          k("idTokenVerification.intro"),
          mdList(idTokenChecklist),
          `### ${k("idTokenVerification.claimsNoteSubHeading")}`,
          mdList(idTokenClaimsNotes),
          mdCallout(
            k("idTokenVerification.warningTitle"),
            k("idTokenVerification.warningDesc"),
          ),
        ].join("\n\n"),
      },
      {
        id: "refresh-rotation",
        heading: k("refreshRotation.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("refreshRotation.intro")]} />
            <DocTable columns={refreshReqColumns} rows={refreshReqRows} />
            <DocSubHeading>{k("refreshRotation.rulesSubHeading")}</DocSubHeading>
            <DocBullets items={refreshRules} />
            <DocCode
              title={k("refreshRotation.curlTitle")}
              language="bash"
              code={refreshCurl}
            />
          </Space>
        ),
        markdown: [
          k("refreshRotation.intro"),
          mdTable(refreshReqColumns, refreshReqRows),
          `### ${k("refreshRotation.rulesSubHeading")}`,
          mdList(refreshRules),
          mdCode("bash", refreshCurl),
        ].join("\n\n"),
      },
      {
        id: "introspect-revoke",
        heading: k("introspectRevoke.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>{k("introspectRevoke.introspectSubHeading")}</DocSubHeading>
            <DocParagraphs items={introspectParagraphs} />
            <DocCallout
              type="warning"
              title={k("introspectRevoke.introspectWarningTitle")}
              description={k("introspectRevoke.introspectWarningDesc")}
            />
            <DocCode
              title={k("introspectRevoke.introspectCurlTitle")}
              language="bash"
              code={introspectCurl}
            />
            <DocCode
              title={k("introspectRevoke.introspectRespTitle")}
              language="json"
              code={introspectResp}
            />
            <DocTable columns={introspectFieldColumns} rows={introspectFieldRows} />
            <DocSubHeading>{k("introspectRevoke.revokeSubHeading")}</DocSubHeading>
            <DocParagraphs items={revokeParagraphs} />
            <DocCode
              title={k("introspectRevoke.revokeCurlTitle")}
              language="bash"
              code={revokeCurl}
            />
          </Space>
        ),
        markdown: [
          `### ${k("introspectRevoke.introspectSubHeading")}`,
          ...introspectParagraphs,
          mdCallout(
            k("introspectRevoke.introspectWarningTitle"),
            k("introspectRevoke.introspectWarningDesc"),
          ),
          mdCode("bash", introspectCurl),
          mdCode("json", introspectResp),
          mdTable(introspectFieldColumns, introspectFieldRows),
          `### ${k("introspectRevoke.revokeSubHeading")}`,
          ...revokeParagraphs,
          mdCode("bash", revokeCurl),
        ].join("\n\n"),
      },
    ],
  };
}
