import { BaseDocReaderLayout } from "../../../components/docs/BaseDocReaderLayout";
import type { HelpDocItem } from "../../user/help/types";

interface OrgDocLayoutProps {
  docs: HelpDocItem[];
  doc: HelpDocItem;
  activeDocId: string;
  isMobile: boolean;
  onSelectDoc: (id: string) => void;
  onCopyMarkdown: () => void;
}

export function OrgDocLayout({
  docs,
  doc,
  activeDocId,
  isMobile,
  onSelectDoc,
  onCopyMarkdown,
}: OrgDocLayoutProps) {
  return (
    <BaseDocReaderLayout
      docs={docs}
      doc={doc}
      activeDocId={activeDocId}
      isMobile={isMobile}
      bottomOffset={24}
      fallbackHeight="calc(100vh - 112px)"
      desktopStyle={{
        background: "#ffffff",
        borderRadius: 16,
        padding: "20px 24px",
      }}
      mobileStyle={{
        background: "#ffffff",
        borderRadius: 16,
        padding: "16px 16px 24px",
      }}
      onSelectDoc={onSelectDoc}
      onCopyMarkdown={onCopyMarkdown}
    />
  );
}
