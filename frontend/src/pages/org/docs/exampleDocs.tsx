import { Card, Col, Row, Space, Typography } from "antd";
import type { TFunction } from "i18next";
import { buildExampleDocItem } from "../../developer/components/DocsExamples/ExamplePage";
import type { ExamplePageProps } from "../../developer/components/DocsExamples/ExamplePage";
import type { HelpDocItem } from "../../user/help/types";

type ExampleLanguageSpec = {
  id: string;
  label: string;
  descKey: string;
  loadProps: (t: TFunction) => Promise<ExamplePageProps>;
};

export const ORG_EXAMPLE_LANGUAGES: ExampleLanguageSpec[] = [
  {
    id: "examples/go",
    label: "Go",
    descKey: "docsExamples.pages.go.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/go").then((m) => m.getGoExampleProps(t)),
  },
  {
    id: "examples/csharp",
    label: "C#",
    descKey: "docsExamples.pages.csharp.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/csharp").then((m) => m.getCsharpExampleProps(t)),
  },
  {
    id: "examples/php",
    label: "PHP",
    descKey: "docsExamples.pages.php.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/php").then((m) => m.getPHPExampleProps(t)),
  },
  {
    id: "examples/java",
    label: "Java",
    descKey: "docsExamples.pages.java.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/java").then((m) => m.getJavaExampleProps(t)),
  },
  {
    id: "examples/nodejs",
    label: "Node.js",
    descKey: "docsExamples.pages.nodejs.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/nodejs").then((m) => m.getNodejsExampleProps(t)),
  },
  {
    id: "examples/python",
    label: "Python",
    descKey: "docsExamples.pages.python.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/python").then((m) => m.getPythonExampleProps(t)),
  },
  {
    id: "examples/ruby",
    label: "Ruby",
    descKey: "docsExamples.pages.ruby.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/ruby").then((m) => m.getRubyExampleProps(t)),
  },
  {
    id: "examples/rust",
    label: "Rust",
    descKey: "docsExamples.pages.rust.desc",
    loadProps: (t) => import("../../developer/components/DocsExamples/rust").then((m) => m.getRustExampleProps(t)),
  },
];

export async function loadOrgExampleDocById(
  docId: string,
  t: TFunction,
): Promise<HelpDocItem | null> {
  const spec = ORG_EXAMPLE_LANGUAGES.find((item) => item.id === docId);
  if (!spec) {
    return null;
  }
  const props = await spec.loadProps(t);
  return buildExampleDocItem(spec.id, props, t);
}

export function buildOrgExampleDocs(
  t: TFunction,
  onSelectDoc: (id: string) => void,
  loadedDocs?: Record<string, HelpDocItem>,
): HelpDocItem[] {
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
              {ORG_EXAMPLE_LANGUAGES.map((item) => (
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
                      {t(item.descKey, { defaultValue: item.label })}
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
          ORG_EXAMPLE_LANGUAGES.map((item) => `- **${item.label}**: ${t(item.descKey, { defaultValue: item.label })}`).join("\n"),
        ].join("\n\n"),
      },
    ],
  };

  return [
    overviewDoc,
    ...ORG_EXAMPLE_LANGUAGES.map((item) =>
      loadedDocs?.[item.id] ?? {
        id: item.id,
        title: item.label,
        sections: [],
      },
    ),
  ];
}
