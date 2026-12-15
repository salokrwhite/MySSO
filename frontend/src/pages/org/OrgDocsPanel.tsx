import { Grid, Spin, message } from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../../api/client";
import { useDeveloperTranslation } from "../developer/i18n";
import type { ScopeDefinition } from "../developer/types";
import { helpDocToMarkdown } from "../user/help/docToMarkdown";
import { OrgDocLayout } from "./docs/OrgDocLayout";
import { buildOrgExampleDocs, loadOrgExampleDocById } from "./docs/exampleDocs";
import { buildOrgManualDocs } from "./docs/manualDocs";
import type { HelpDocItem } from "../user/help/types";

type OrgDocsPanelProps = {
  orgId: string;
  docPath: string;
};

function normalizeDocId(docPath: string): string {
  const normalized = docPath.replace(/^\/+|\/+$/g, "").toLowerCase();
  if (!normalized || normalized === "manual") {
    return "quickstart";
  }
  return normalized;
}

export function OrgDocsPanel({ orgId, docPath }: OrgDocsPanelProps) {
  const { t, ready } = useDeveloperTranslation();
  const navigate = useNavigate();
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.lg;
  const [messageApi, contextHolder] = message.useMessage();
  const [scopes, setScopes] = useState<ScopeDefinition[]>([]);
  const [loadedExampleDocs, setLoadedExampleDocs] = useState<Record<string, HelpDocItem>>({});
  const currentDocId = normalizeDocId(docPath);

  useEffect(() => {
    if (!ready || !currentDocId.startsWith("examples/")) {
      return;
    }
    let active = true;
    void loadOrgExampleDocById(currentDocId, t).then((doc) => {
      if (active && doc) {
        setLoadedExampleDocs((prev) => ({ ...prev, [doc.id]: doc }));
      }
    });
    return () => {
      active = false;
    };
  }, [currentDocId, ready, t]);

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

  const handleSelectDoc = useCallback(
    (id: string) => {
      navigate(`/org/${orgId}/docs/${id}`);
    },
    [navigate, orgId],
  );

  const docs = useMemo(() => {
    if (!ready) {
      return [];
    }
    return [
      ...buildOrgManualDocs(scopes, t),
      ...buildOrgExampleDocs(t, handleSelectDoc, loadedExampleDocs),
    ];
  }, [handleSelectDoc, loadedExampleDocs, ready, scopes, t]);

  if (!ready || docs.length === 0) {
    return (
      <div style={{ textAlign: "center", padding: 64 }}>
        <Spin />
      </div>
    );
  }

  const activeDocId = normalizeDocId(docPath);
  const currentDoc = docs.find((d) => d.id === activeDocId) ?? docs[0];

  async function handleCopyMarkdown() {
    try {
      await navigator.clipboard.writeText(helpDocToMarkdown(currentDoc));
      messageApi.success(t("docsManual.copyMarkdownSuccess"));
    } catch {
      messageApi.error(t("docsManual.copyMarkdownFailed"));
    }
  }

  return (
    <>
      {contextHolder}
      <OrgDocLayout
        docs={docs}
        doc={currentDoc}
        activeDocId={currentDoc.id}
        isMobile={isMobile}
        onSelectDoc={handleSelectDoc}
        onCopyMarkdown={() => void handleCopyMarkdown()}
      />
    </>
  );
}
