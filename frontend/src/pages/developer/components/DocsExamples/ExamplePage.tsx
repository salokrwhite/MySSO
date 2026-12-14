import { Card, Space, Typography } from "antd";
import type { TFunction } from "i18next";
import { useDeveloperTranslation } from "../../i18n";
import { CodePanel } from "../common/CodePanel";
import type { HelpDocItem } from "../../../user/help/types";

export interface ExamplePageProps {
  title: string;
  description: string;
  authorizeCode: string;
  callbackErrorCode: string;
  tokenCode: string;
  verifyIdTokenCode: string;
  userInfoCode: string;
  refreshCode: string;
  introspectCode: string;
  revokeCode: string;
  logoutCode: string;
  notes: string[];
  language: string;
}

function mdFence(language: string, code: string) {
  return `\`\`\`${language}\n${code.trim()}\n\`\`\``;
}

export function buildExampleDocItem(
  id: string,
  props: ExamplePageProps,
  t: TFunction,
): HelpDocItem {
  const {
    title,
    description,
    authorizeCode,
    callbackErrorCode,
    tokenCode,
    verifyIdTokenCode,
    userInfoCode,
    refreshCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language,
  } = props;

  return {
    id,
    title,
    sections: [
      {
        id: "overview",
        heading: title,
        hideHeading: true,
        content: (
          <Typography.Paragraph style={{ marginBottom: 0 }}>
            {description}
          </Typography.Paragraph>
        ),
        markdown: description,
      },
      {
        id: "authorize",
        heading: t("docsExamples.authorizeTitle"),
        content: <CodePanel language={language} code={authorizeCode} />,
        markdown: mdFence(language, authorizeCode),
      },
      {
        id: "callback-error",
        heading: t("docsExamples.callbackErrorTitle"),
        content: <CodePanel language={language} code={callbackErrorCode} />,
        markdown: mdFence(language, callbackErrorCode),
      },
      {
        id: "token",
        heading: t("docsExamples.tokenTitle"),
        content: <CodePanel language={language} code={tokenCode} />,
        markdown: mdFence(language, tokenCode),
      },
      {
        id: "verify-id-token",
        heading: t("docsExamples.verifyIdTokenTitle"),
        content: <CodePanel language={language} code={verifyIdTokenCode} />,
        markdown: mdFence(language, verifyIdTokenCode),
      },
      {
        id: "userinfo",
        heading: t("docsExamples.userinfoTitle"),
        content: <CodePanel language={language} code={userInfoCode} />,
        markdown: mdFence(language, userInfoCode),
      },
      {
        id: "refresh",
        heading: t("docsExamples.refreshTitle"),
        content: <CodePanel language={language} code={refreshCode} />,
        markdown: mdFence(language, refreshCode),
      },
      {
        id: "introspect",
        heading: t("docsExamples.introspectTitle"),
        content: <CodePanel language={language} code={introspectCode} />,
        markdown: mdFence(language, introspectCode),
      },
      {
        id: "revoke",
        heading: t("docsExamples.revokeTitle"),
        content: <CodePanel language={language} code={revokeCode} />,
        markdown: mdFence(language, revokeCode),
      },
      {
        id: "logout",
        heading: t("docsExamples.logoutTitle"),
        content: <CodePanel language={language} code={logoutCode} />,
        markdown: mdFence(language, logoutCode),
      },
      {
        id: "notes",
        heading: t("docsExamples.notesTitle"),
        content: (
          <Space direction="vertical" size={8} style={{ width: "100%" }}>
            {notes.map((item) => (
              <Typography.Paragraph key={item} style={{ marginBottom: 0 }}>
                {item}
              </Typography.Paragraph>
            ))}
          </Space>
        ),
        markdown: notes.map((item) => `- ${item}`).join("\n"),
      },
    ],
  };
}

export function ExamplePage({
  title,
  description,
  authorizeCode,
  callbackErrorCode,
  tokenCode,
  verifyIdTokenCode,
  userInfoCode,
  refreshCode,
  introspectCode,
  revokeCode,
  logoutCode,
  notes,
  language,
}: ExamplePageProps) {
  const { t } = useDeveloperTranslation();

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      <Card title={title}>
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Typography.Paragraph style={{ marginBottom: 0 }}>
            {description}
          </Typography.Paragraph>
          <CodePanel
            title={t("docsExamples.authorizeTitle")}
            language={language}
            code={authorizeCode}
          />
          <CodePanel
            title={t("docsExamples.callbackErrorTitle")}
            language={language}
            code={callbackErrorCode}
          />
          <CodePanel
            title={t("docsExamples.tokenTitle")}
            language={language}
            code={tokenCode}
          />
          <CodePanel
            title={t("docsExamples.verifyIdTokenTitle")}
            language={language}
            code={verifyIdTokenCode}
          />
          <CodePanel
            title={t("docsExamples.userinfoTitle")}
            language={language}
            code={userInfoCode}
          />
          <CodePanel
            title={t("docsExamples.refreshTitle")}
            language={language}
            code={refreshCode}
          />
          <CodePanel
            title={t("docsExamples.introspectTitle")}
            language={language}
            code={introspectCode}
          />
          <CodePanel
            title={t("docsExamples.revokeTitle")}
            language={language}
            code={revokeCode}
          />
          <CodePanel
            title={t("docsExamples.logoutTitle")}
            language={language}
            code={logoutCode}
          />
          <Card size="small" title={t("docsExamples.notesTitle")}>
            <Space direction="vertical" size={8} style={{ width: "100%" }}>
              {notes.map((item) => (
                <Typography.Paragraph key={item} style={{ marginBottom: 0 }}>
                  {item}
                </Typography.Paragraph>
              ))}
            </Space>
          </Card>
        </Space>
      </Card>
    </Space>
  );
}
