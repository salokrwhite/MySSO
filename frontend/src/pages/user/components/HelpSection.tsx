import { type ReactNode, useMemo } from "react";
import { Grid, message } from "antd";
import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import { copyTextToClipboard } from "../../../utils/clipboard";
import { getHelpDocs } from "../help/content";
import { helpDocToMarkdown } from "../help/docToMarkdown";
import { HelpDocLayout } from "../help/HelpDocLayout";
import {
  buildHelpDocsMenuItems,
  getHelpDocGroupLabel,
  getHelpLayoutChromeLabels,
} from "../help/menu";
import { resolveHelpDocsLang } from "../help/types";

type HelpSectionProps = {
  siteName?: string;
  sharedSearch?: string;
  footerSlot?: ReactNode;
  onBackToAccount?: () => void;
};

export function HelpSection({
  siteName = "",
  sharedSearch = "",
  footerSlot,
  onBackToAccount,
}: HelpSectionProps) {
  const { t, i18n } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const navigate = useNavigate();
  const { docId } = useParams<{ docId?: string }>();
  const screens = Grid.useBreakpoint();
  const isMobile =
    Object.keys(screens).length > 0
      ? !screens.lg
      : typeof window !== "undefined" && window.innerWidth < 992;

  const docsLang = resolveHelpDocsLang(i18n.language);
  const docs = useMemo(
    () => getHelpDocs(docsLang, siteName, t),
    [docsLang, siteName, t],
  );
  const menuItems = useMemo(
    () => buildHelpDocsMenuItems(docsLang),
    [docsLang],
  );
  const chromeLabels = useMemo(
    () => getHelpLayoutChromeLabels(docsLang),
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

  const groupLabel = useMemo(
    () => getHelpDocGroupLabel(docsLang, activeDocId),
    [activeDocId, docsLang],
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
        groupLabel={groupLabel}
        chromeLabels={chromeLabels}
        isMobile={isMobile}
        footerSlot={footerSlot}
        onSelectDoc={handleSelectDoc}
        onBackToAccount={handleBackToAccount}
        onCopyMarkdown={() => void handleCopyMarkdown()}
      />
    </>
  );
}
