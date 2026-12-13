import { Card, Space, Typography } from "antd";
import { useDeveloperTranslation } from "../../i18n";

export function DeveloperDocsExamples() {
  const { t } = useDeveloperTranslation();

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      <Card title={t("docsExamples.navTitle")}>
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Typography.Paragraph style={{ marginBottom: 0 }}>
            {t("docsExamples.navDesc")}
          </Typography.Paragraph>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {t("docsExamples.navHint")}
          </Typography.Paragraph>
        </Space>
      </Card>
    </Space>
  );
}


export { DeveloperDocsExamplesGo } from "./go";
export { DeveloperDocsExamplesCsharp } from "./csharp";
export { DeveloperDocsExamplesPHP } from "./php";
export { DeveloperDocsExamplesJava } from "./java";
export { DeveloperDocsExamplesNodejs } from "./nodejs";
export { DeveloperDocsExamplesPython } from "./python";
export { DeveloperDocsExamplesRuby } from "./ruby";
export { DeveloperDocsExamplesRust } from "./rust";
