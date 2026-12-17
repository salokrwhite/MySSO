import { useMemo } from "react";
import { Grid, message } from "antd";
import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import { copyTextToClipboard } from "../../../utils/clipboard";
import { getHelpDocs } from "../help/content";
import { helpDocToMarkdown } from "../help/docToMarkdown";
import { HelpDocLayout } from "../help/HelpDocLayout";
import { buildHelpDocsMenuItems } from "../help/menu";
import { resolveHelpDocsLang } from "../help/types";

type HelpSectionProps = {
  siteName?: string;
  sharedSearch?: string;
  bottomOffset?: number;
  onBackToAccount?: () => void;
};

export function HelpSection({
  siteName = "",
  sharedSearch = "",
  bottomOffset = 76,
  onBackToAccount,
}: HelpSectionProps) {
  const { t, i18n } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const navigate = useNavigate();
  const { docId } = useParams<{ docId?: string }>();
  const screens = Grid.useBreakpoint();
  const isMobile = !screens.lg;

  const docsLang = resolveHelpDocsLang(i18n.language);
  const docs = useMemo(
    () => getHelpDocs(docsLang, siteName, t),
    [docsLang, siteName, t],
  );
  const menuItems = useMemo(
    () => buildHelpDocsMenuItems(docsLang),
    [docsLang],
  );

  const activeDocId = useMemo(() => {
    const id = (docId || "").trim();
    return docs.some((item) => item.id === id) ? id : docs[0].id;
  }, [docId, docs]);

  const activeDoc = useMemo(
    () => docs.find((item) => item.id === activeDocId) ?? docs[0],
    [activeDocId, docs],
  );

  const handleSelectDoc = (id: string) => {
    if (docs.some((item) => item.id === id)) {
      navigate(`/me/help/${id}${sharedSearch}`);
    }
  };

  const handleBackToAccount = () => {
    if (onBackToAccount) {
      onBackToAccount();
      return;
    }
    navigate(`/me/security${sharedSearch}`);
  };

  const handleCopyMarkdown = async () => {
    const ok = await copyTextToClipboard(helpDocToMarkdown(activeDoc));
    if (ok) {
      messageApi.success(t("help.docsCopySuccess"));
    } else {
      messageApi.error(t("help.docsCopyFailed"));
    }
  };

  return (
    <>
      {contextHolder}
      <HelpDocLayout
        docs={docs}
        doc={activeDoc}
        menuItems={menuItems}
        activeDocId={activeDocId}
        isMobile={isMobile}
        bottomOffset={bottomOffset}
        onSelectDoc={handleSelectDoc}
        onBackToAccount={handleBackToAccount}
        onCopyMarkdown={() => void handleCopyMarkdown()}
      />
    </>
  );
}
