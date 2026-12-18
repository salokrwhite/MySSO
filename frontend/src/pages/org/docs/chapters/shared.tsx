import { Alert, Space, Table, Typography } from "antd";
import type { TFunction } from "i18next";
import { getPreferredBackendOrigin } from "../../../../api/client";
import type { ScopeDefinition } from "../../../../types/rbac";
import { CodePanel } from "../../../developer/components/common/CodePanel";
import { getAvailableScopes } from "../../../developer/components/DocsManual/manualMarkdown";

export type OrgManualScopeItem = ScopeDefinition & {
  enabled: boolean;
  developer_selectable: boolean;
};

export interface ManualEndpoints {
  issuer: string;
  discoveryURL: string;
  jwksURL: string;
  authorizeURL: string;
  tokenURL: string;
  userInfoURL: string;
  revocationURL: string;
  browserLogoutURL: string;
  apiLogoutURL: string;
  introspectionURL: string;
  platformGatewayVerifyURL: string;
  orgGatewayVerifyURL: string;
  appPermissionsURL: string;
  appM2MPermissionsURL: string;
}

export interface ManualContext {
  t: TFunction;
  endpoints: ManualEndpoints;
  availableScopes: ScopeDefinition[];
  supportedScopeKeys: string;
}

export function buildManualContext(
  scopes: OrgManualScopeItem[],
  t: TFunction,
): ManualContext {
  const availableScopes = getAvailableScopes(scopes);
  const supportedScopeKeys = availableScopes
    .filter((item) => item.enabled !== false)
    .map((item) => item.key)
    .join(" ");

  const issuer = getPreferredBackendOrigin();
  return {
    t,
    availableScopes,
    supportedScopeKeys,
    endpoints: {
      issuer,
      discoveryURL: `${issuer}/.well-known/openid-configuration`,
      jwksURL: `${issuer}/.well-known/jwks.json`,
      authorizeURL: `${issuer}/oauth2/authorize`,
      tokenURL: `${issuer}/oauth2/token`,
      userInfoURL: `${issuer}/oauth2/userinfo`,
      revocationURL: `${issuer}/oauth2/revoke`,
      browserLogoutURL: `${issuer}/oauth2/logout`,
      apiLogoutURL: `${issuer}/api/auth/logout`,
      introspectionURL: `${issuer}/api/gateway/introspect`,
      platformGatewayVerifyURL: `${issuer}/api/gateway/verify`,
      orgGatewayVerifyURL: `${issuer}/api/orgs/{orgId}/gateway/verify`,
      appPermissionsURL: `${issuer}/api/app/permissions`,
      appM2MPermissionsURL: `${issuer}/api/app/users/{userId}/permissions`,
    },
  };
}

export function renderInlineCodeText(text: string) {
  const parts = text.split(/(`[^`]+`)/g);
  if (parts.length === 1) {
    return text;
  }
  return parts.map((part, idx) => {
    if (part.startsWith("`") && part.endsWith("`") && part.length > 2) {
      return (
        <span
          key={idx}
          style={{
            fontFamily: "Consolas, Menlo, Monaco, monospace",
            background: "#f3f4f6",
            padding: "1px 5px",
            borderRadius: 4,
            fontSize: "0.9em",
            color: "#111827",
          }}
        >
          {part.slice(1, -1)}
        </span>
      );
    }
    return <span key={idx}>{part}</span>;
  });
}

export function DocParagraphs({ items }: { items: string[] }) {
  return (
    <Space direction="vertical" size={10} style={{ width: "100%" }}>
      {items.map((item, idx) => (
        <Typography.Paragraph
          key={idx}
          style={{ marginBottom: 0, color: "#374151", lineHeight: 1.8 }}
        >
          {renderInlineCodeText(item)}
        </Typography.Paragraph>
      ))}
    </Space>
  );
}

export function DocBullets({ items }: { items: string[] }) {
  return (
    <ul
      style={{
        margin: 0,
        paddingLeft: 20,
        color: "#374151",
        lineHeight: 1.85,
      }}
    >
      {items.map((item, idx) => (
        <li key={idx} style={{ marginBottom: 4 }}>
          {renderInlineCodeText(item)}
        </li>
      ))}
    </ul>
  );
}

export function DocSteps({ items }: { items: string[] }) {
  return (
    <ol
      style={{
        margin: 0,
        paddingLeft: 22,
        color: "#374151",
        lineHeight: 1.85,
      }}
    >
      {items.map((item, idx) => (
        <li key={idx} style={{ marginBottom: 6 }}>
          {renderInlineCodeText(item)}
        </li>
      ))}
    </ol>
  );
}

export function DocCallout({
  type = "info",
  title,
  description,
}: {
  type?: "info" | "warning" | "success" | "error";
  title: string;
  description?: string;
}) {
  return (
    <Alert
      type={type}
      showIcon
      message={renderInlineCodeText(title)}
      description={description ? renderInlineCodeText(description) : undefined}
    />
  );
}

export function DocSubHeading({ children }: { children: string }) {
  return (
    <Typography.Title
      level={5}
      style={{ marginTop: 8, marginBottom: 0, color: "#111827" }}
    >
      {children}
    </Typography.Title>
  );
}

export interface SimpleTableColumn {
  key: string;
  title: string;
  width?: number | string;
  code?: boolean;
}

export function DocTable({
  columns,
  rows,
}: {
  columns: SimpleTableColumn[];
  rows: Array<Record<string, string>>;
}) {
  return (
    <div style={{ width: "100%", overflowX: "auto", overflowY: "hidden" }}>
      <Table
        size="small"
        bordered
        pagination={false}
        rowKey={(_, idx) => String(idx ?? 0)}
        dataSource={rows}
        columns={columns.map((col) => ({
          title: col.title,
          dataIndex: col.key,
          key: col.key,
          width: col.width,
          render: (value: string) =>
            col.code ? (
              <span
                style={{
                  fontFamily: "Consolas, Menlo, Monaco, monospace",
                  fontSize: 12.5,
                  color: "#0f172a",
                  wordBreak: "break-word",
                }}
              >
                {value}
              </span>
            ) : (
              renderInlineCodeText(value ?? "")
            ),
        }))}
      />
    </div>
  );
}

export function DocCode({
  title,
  language,
  code,
}: {
  title?: string;
  language?: string;
  code: string;
}) {
  return <CodePanel title={title} language={language} code={code} />;
}

export function mdCode(lang: string, code: string): string {
  return `\`\`\`${lang}\n${code.trim()}\n\`\`\``;
}

export function mdList(items: string[]): string {
  return items.map((item) => `- ${item}`).join("\n");
}

export function mdOrderedList(items: string[]): string {
  return items.map((item, idx) => `${idx + 1}. ${item}`).join("\n");
}

export function mdCallout(title: string, description?: string): string {
  if (!description) {
    return `> **${title}**`;
  }
  return `> **${title}**：${description}`;
}

export function mdTable(
  columns: SimpleTableColumn[],
  rows: Array<Record<string, string>>,
): string {
  const header = `| ${columns.map((c) => c.title.replace(/\|/g, "\\|")).join(" | ")} |`;
  const sep = `| ${columns.map(() => "---").join(" | ")} |`;
  const body = rows.map(
    (row) =>
      `| ${columns
        .map((c) => {
          const val = (row[c.key] ?? "").replace(/\|/g, "\\|");
          return c.code && val && !val.startsWith("`") ? `\`${val}\`` : val;
        })
        .join(" | ")} |`,
  );
  return [header, sep, ...body].join("\n");
}
