import { Grid, Spin, message } from "antd";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router";
import { api } from "../../api/client";
import { FALLBACK_OIDC_SCOPE_DEFINITIONS } from "../../constants/oidcScopes";
import type { ScopeDefinition } from "../../types/rbac";
import { copyTextToClipboard } from "../../utils/clipboard";
import { useDeveloperTranslation } from "../developer/i18n";
import { helpDocToMarkdown } from "../user/help/docToMarkdown";
import type { HelpDocItem } from "../user/help/types";
import { OrgDocLayout } from "./docs/OrgDocLayout";
import { buildOrgExampleDocs, loadOrgExampleDocById } from "./docs/exampleDocs";
import {
  buildOrgManualDocs,
  type OrgManualScopeItem,
} from "./docs/manualDocs";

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

function normalizeScopeItems(items: ScopeDefinition[]): OrgManualScopeItem[] {
  return items.map((item) => ({
    ...item,
    enabled: item.enabled !== false,
    developer_selectable: item.developer_selectable !== false,
  }));
}

export function OrgDocsPanel({ orgId, docPath }: OrgDocsPanelProps) {
  const { t, ready } = useDeveloperTranslation();
  const navigate = useNavigate();
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.lg;
  const [messageApi, contextHolder] = message.useMessage();
  const [scopes, setScopes] = useState<OrgManualScopeItem[]>([]);
  const [loadedExampleDocs, setLoadedExampleDocs] = useState<
    Record<string, HelpDocItem>
  >({});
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
    void api<{ items?: ScopeDefinition[] }>("/public/scopes")
      .then((res) => {
        if (!active) return;
        const list = Array.isArray(res.items) ? res.items : [];
        if (list.length > 0) {
          setScopes(normalizeScopeItems(list));
        } else {
          setScopes(normalizeScopeItems(FALLBACK_OIDC_SCOPE_DEFINITIONS));
        }
      })
      .catch(() => {
        if (active) {
          setScopes(normalizeScopeItems(FALLBACK_OIDC_SCOPE_DEFINITIONS));
        }
      });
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
    const ok = await copyTextToClipboard(helpDocToMarkdown(currentDoc));
    if (ok) {
      messageApi.success(t("docsManual.copyMarkdownSuccess"));
    } else {
      messageApi.error(t("docsManual.copyMarkdownFailed"));
    }
  }

  const groupLabel = (() => {
    const id = currentDoc.id;
    if (id === "examples" || id.startsWith("examples/")) {
      return t("menu.docsExamples");
    }
    if (id === "quickstart" || id === "auth-tokens" || id === "scopes-claims") {
      return t("menu.docsGroupBasics");
    }
    if (id === "m2m-openapi" || id === "gateway-auth" || id === "app-permissions") {
      return t("menu.docsGroupServices");
    }
    if (id === "logout-session" || id === "access-control" || id === "troubleshooting") {
      return t("menu.docsGroupSecurity");
    }
    return t("menu.docsManual");
  })();

  return (
    <>
      {contextHolder}
      <OrgDocLayout
        docs={docs}
        doc={currentDoc}
        activeDocId={currentDoc.id}
        rootLabel={t("menu.integration")}
        groupLabel={groupLabel}
        isMobile={isMobile}
        onSelectDoc={handleSelectDoc}
        onCopyMarkdown={() => void handleCopyMarkdown()}
      />
    </>
  );
}
