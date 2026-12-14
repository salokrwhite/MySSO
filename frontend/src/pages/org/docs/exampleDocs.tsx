import { Card, Col, Row, Space, Typography } from "antd";
import type { TFunction } from "i18next";
import { buildExampleDocItem } from "../../developer/components/DocsExamples/ExamplePage";
import { getCsharpExampleProps } from "../../developer/components/DocsExamples/csharp";
import { getGoExampleProps } from "../../developer/components/DocsExamples/go";
import { getJavaExampleProps } from "../../developer/components/DocsExamples/java";
import { getNodejsExampleProps } from "../../developer/components/DocsExamples/nodejs";
import { getPHPExampleProps } from "../../developer/components/DocsExamples/php";
import { getPythonExampleProps } from "../../developer/components/DocsExamples/python";
import { getRubyExampleProps } from "../../developer/components/DocsExamples/ruby";
import { getRustExampleProps } from "../../developer/components/DocsExamples/rust";
import type { HelpDocItem } from "../../user/help/types";

export function buildOrgExampleDocs(
  t: TFunction,
  onSelectDoc: (id: string) => void,
): HelpDocItem[] {
  const languageEntries = [
    { id: "examples/go", label: "Go", props: getGoExampleProps(t) },
    { id: "examples/csharp", label: "C#", props: getCsharpExampleProps(t) },
    { id: "examples/php", label: "PHP", props: getPHPExampleProps(t) },
    { id: "examples/java", label: "Java", props: getJavaExampleProps(t) },
    { id: "examples/nodejs", label: "Node.js", props: getNodejsExampleProps(t) },
    { id: "examples/python", label: "Python", props: getPythonExampleProps(t) },
    { id: "examples/ruby", label: "Ruby", props: getRubyExampleProps(t) },
    { id: "examples/rust", label: "Rust", props: getRustExampleProps(t) },
  ];

  const overviewDoc: HelpDocItem = {
    id: "examples",
    title: t("pageMeta.docsExamples.title"),
    sections: [
      {
        id: "overview",
        heading: t("docsExamples.navTitle"),
        content: (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Typography.Paragraph style={{ marginBottom: 0 }}>
              {t("docsExamples.navDesc")}
            </Typography.Paragraph>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("docsExamples.navHint")}
            </Typography.Paragraph>
            <Row gutter={[16, 16]}>
              {languageEntries.map((item) => (
                <Col xs={24} sm={12} md={8} lg={6} key={item.id}>
                  <Card
                    hoverable
                    size="small"
                    style={{ height: "100%", borderRadius: 12 }}
                    onClick={() => onSelectDoc(item.id)}
                  >
                    <Typography.Title level={5} style={{ marginTop: 0, marginBottom: 6 }}>
                      {item.label}
                    </Typography.Title>
                    <Typography.Paragraph
                      type="secondary"
                      ellipsis={{ rows: 2 }}
                      style={{ marginBottom: 0, fontSize: 13 }}
                    >
                      {item.props.description}
                    </Typography.Paragraph>
                  </Card>
                </Col>
              ))}
            </Row>
          </Space>
        ),
        markdown: [
          t("docsExamples.navDesc"),
          t("docsExamples.navHint"),
          languageEntries.map((item) => `- **${item.label}**: ${item.props.description}`).join("\n"),
        ].join("\n\n"),
      },
    ],
  };

  return [
    overviewDoc,
    ...languageEntries.map((item) =>
      buildExampleDocItem(item.id, item.props, t),
    ),
  ];
}
