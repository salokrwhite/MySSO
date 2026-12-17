import React from "react";
import { Button, Drawer, Menu } from "antd";
import type { MenuProps } from "antd";
import { ArrowLeftOutlined, MenuOutlined } from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import { BaseDocReaderLayout } from "../../../components/docs/BaseDocReaderLayout";
import type { HelpDocItem } from "./types";

function findMenuParentKeys(
  items: MenuProps["items"],
  targetKey: string,
  parents: string[] = [],
): string[] | null {
  for (const item of items ?? []) {
    if (!item || !("key" in item)) {
      continue;
    }
    const key = String(item.key);
    if (key === targetKey) {
      return parents;
    }
    const children =
      "children" in item ? (item.children as MenuProps["items"]) : undefined;
    const found = findMenuParentKeys(children, targetKey, [...parents, key]);
    if (found) {
      return found;
    }
  }
  return null;
}

interface HelpDocLayoutProps {
  docs: HelpDocItem[];
  doc: HelpDocItem;
  menuItems: MenuProps["items"];
  activeDocId: string;
  isMobile: boolean;
  bottomOffset?: number;
  onSelectDoc: (id: string) => void;
  onBackToAccount: () => void;
  onCopyMarkdown: () => void;
}

export function HelpDocLayout({
  docs,
  doc,
  menuItems,
  activeDocId,
  isMobile,
  bottomOffset = 76,
  onSelectDoc,
  onBackToAccount,
  onCopyMarkdown,
}: HelpDocLayoutProps) {
  const { t } = useTranslation();
  const [mobileDrawerOpen, setMobileDrawerOpen] = React.useState(false);

  const activeDocParentKeys = React.useMemo(
    () => findMenuParentKeys(menuItems, activeDocId) ?? [],
    [activeDocId, menuItems],
  );
  const [openKeys, setOpenKeys] = React.useState<string[]>(() =>
    activeDocParentKeys.length ? activeDocParentKeys : ["getting-started"],
  );

  React.useEffect(() => {
    setOpenKeys((prev) => Array.from(new Set([...prev, ...activeDocParentKeys])));
  }, [activeDocParentKeys]);

  const handleMenuClick: MenuProps["onClick"] = ({ key }) => {
    const k = String(key);
    if (k === "help-back") {
      setMobileDrawerOpen(false);
      onBackToAccount();
      return;
    }
    if (docs.some((item) => item.id === k)) {
      setMobileDrawerOpen(false);
      onSelectDoc(k);
    }
  };

  const navMenu = (
    <Menu
      className="docs-nav-wrap"
      mode="inline"
      selectedKeys={[activeDocId]}
      openKeys={openKeys}
      onOpenChange={(keys) => setOpenKeys(keys.map(String))}
      items={menuItems}
      onClick={handleMenuClick}
      style={{ borderInlineEnd: "none", background: "transparent" }}
    />
  );

  return (
    <BaseDocReaderLayout
      docs={docs}
      doc={doc}
      activeDocId={activeDocId}
      isMobile={isMobile}
      bottomOffset={bottomOffset}
      fallbackHeight="calc(100vh - 140px)"
      desktopClassName="help-docs-shell"
      mobileClassName="help-docs-shell help-docs-shell--mobile"
      leftSider={
        <aside
          className="help-docs-sider"
          style={{
            width: 240,
            flex: "0 0 240px",
            height: "100%",
            overflowY: "auto",
            overflowX: "hidden",
            borderRight: "1px solid #e6e8eb",
            paddingRight: 12,
          }}
        >
          {navMenu}
        </aside>
      }
      titleLeading={
        isMobile ? (
          <Button
            type="text"
            icon={<MenuOutlined />}
            onClick={() => setMobileDrawerOpen(true)}
          />
        ) : null
      }
      mobileTopSlot={
        <div style={{ marginBottom: 12 }}>
          <Button
            type="text"
            icon={<ArrowLeftOutlined />}
            onClick={onBackToAccount}
            style={{ paddingInline: 4 }}
          >
            {t("help.docsBackToAccount")}
          </Button>
        </div>
      }
      mobileExtraSlot={
        <Drawer
          title={t("help.title")}
          placement="left"
          open={mobileDrawerOpen}
          onClose={() => setMobileDrawerOpen(false)}
          width={280}
          styles={{ body: { padding: "8px 0" } }}
        >
          {navMenu}
        </Drawer>
      }
      onSelectDoc={onSelectDoc}
      onCopyMarkdown={onCopyMarkdown}
    />
  );
}
