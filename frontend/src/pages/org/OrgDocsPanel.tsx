import { Button, Card, Grid, Space, Spin, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { api } from "../../api/client";
import {
  DeveloperDocsExamples,
  DeveloperDocsExamplesCsharp,
  DeveloperDocsExamplesGo,
  DeveloperDocsExamplesJava,
  DeveloperDocsExamplesNodejs,
  DeveloperDocsExamplesPHP,
  DeveloperDocsExamplesPython,
  DeveloperDocsExamplesRuby,
  DeveloperDocsExamplesRust,
} from "../developer/components/DocsExamples";
import {
  buildDeveloperManualMarkdown,
  DeveloperDocsManual,
} from "../developer/components/DocsManual";
import { useDeveloperTranslation } from "../developer/i18n";
import type { ScopeDefinition } from "../developer/types";

type OrgDocsPanelProps = {
  docPath: string;
};

type DocKey =
  | "docsManual"
  | "docsExamples"
  | "docsExamplesGo"
  | "docsExamplesCsharp"
  | "docsExamplesPHP"
  | "docsExamplesJava"
  | "docsExamplesNodejs"
  | "docsExamplesPython"
  | "docsExamplesRuby"
  | "docsExamplesRust";

function resolveDocKey(docPath: string): DocKey {
  const normalized = docPath.replace(/^\/+|\/+$/g, "").toLowerCase();
  switch (normalized) {
    case "examples":
      return "docsExamples";
    case "examples/go":
      return "docsExamplesGo";
    case "examples/csharp":
      return "docsExamplesCsharp";
    case "examples/php":
      return "docsExamplesPHP";
    case "examples/java":
      return "docsExamplesJava";
    case "examples/nodejs":
      return "docsExamplesNodejs";
    case "examples/python":
      return "docsExamplesPython";
    case "examples/ruby":
      return "docsExamplesRuby";
    case "examples/rust":
      return "docsExamplesRust";
    case "manual":
    default:
      return "docsManual";
  }
}

export function OrgDocsPanel({ docPath }: OrgDocsPanelProps) {
  const { t, ready } = useDeveloperTranslation();
  const screens = Grid.useBreakpoint();
  const isCompact = !screens.md;
  const [messageApi, contextHolder] = message.useMessage();
  const [scopes, setScopes] = useState<ScopeDefinition[]>([]);
  const docKey = resolveDocKey(docPath);

  useEffect(() => {
    let active = true;
    void api<{ scopes?: ScopeDefinition[] }>("/public/settings")
      .then((res) => {
        if (active && Array.isArray(res.scopes)) {
          setScopes(res.scopes);
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  if (!ready) {
    return (
      <div style={{ textAlign: "center", padding: 64 }}>
        <Spin />
      </div>
    );
  }

  async function handleCopyMarkdown() {
    try {
      await navigator.clipboard.writeText(
        buildDeveloperManualMarkdown(scopes, t),
      );
      messageApi.success(t("docsManual.copyMarkdownSuccess"));
    } catch {
      messageApi.error(t("docsManual.copyMarkdownFailed"));
    }
  }

  return (
    <Space direction="vertical" size={20} style={{ width: "100%" }}>
      {contextHolder}
      <Card variant="borderless" style={{ borderRadius: 16 }}>
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: isCompact ? "stretch" : "flex-start",
            flexDirection: isCompact ? "column" : "row",
            gap: 16,
          }}
        >
          <Space direction="vertical" size={8} style={{ flex: 1, minWidth: 0 }}>
            <Typography.Title level={4} style={{ margin: 0 }}>
              {t(`pageMeta.${docKey}.title`)}
            </Typography.Title>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t(`pageMeta.${docKey}.description`)}
            </Typography.Paragraph>
          </Space>
          {docKey === "docsManual" ? (
            <Button
              onClick={() => void handleCopyMarkdown()}
              style={isCompact ? { width: "100%" } : undefined}
            >
              {t("docsManual.copyMarkdown")}
            </Button>
          ) : null}
        </div>
      </Card>

      {docKey === "docsManual" ? <DeveloperDocsManual scopes={scopes} /> : null}
      {docKey === "docsExamples" ? <DeveloperDocsExamples /> : null}
      {docKey === "docsExamplesGo" ? <DeveloperDocsExamplesGo /> : null}
      {docKey === "docsExamplesCsharp" ? <DeveloperDocsExamplesCsharp /> : null}
      {docKey === "docsExamplesPHP" ? <DeveloperDocsExamplesPHP /> : null}
      {docKey === "docsExamplesJava" ? <DeveloperDocsExamplesJava /> : null}
      {docKey === "docsExamplesNodejs" ? <DeveloperDocsExamplesNodejs /> : null}
      {docKey === "docsExamplesPython" ? <DeveloperDocsExamplesPython /> : null}
      {docKey === "docsExamplesRuby" ? <DeveloperDocsExamplesRuby /> : null}
      {docKey === "docsExamplesRust" ? <DeveloperDocsExamplesRust /> : null}
    </Space>
  );
}
