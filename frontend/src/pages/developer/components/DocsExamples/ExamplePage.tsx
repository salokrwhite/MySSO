import { Card, Space, Typography } from "antd";
import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import { CodePanel } from "../common/CodePanel";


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
}: {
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
}) {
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

