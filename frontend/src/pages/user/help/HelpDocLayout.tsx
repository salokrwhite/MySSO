import React from "react";
import { Breadcrumb, Button, Drawer, Dropdown, Menu, Space, Tooltip, Typography } from "antd";
import type { MenuProps } from "antd";
import {
  ArrowLeftOutlined,
  CopyOutlined,
  DownOutlined,
  LeftOutlined,
  MenuOutlined,
  RightOutlined,
} from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import {
  applyDocHighlight,
  clearDocHighlight,
} from "../../../components/docs/docHighlight";
import { HelpDocSearch } from "./HelpDocSearch";
import type { HelpDocItem } from "./types";

const { Title } = Typography;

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
  groupLabel: string | null;
  chromeLabels: {
    prevDoc: string;
    nextDoc: string;
    collapseSidebar: string;
    expandSidebar: string;
    directory: string;
  };
  isMobile: boolean;
  footerSlot?: React.ReactNode;
  onSelectDoc: (id: string) => void;
  onBackToAccount: () => void;
  onCopyMarkdown: () => void;
}

export function HelpDocLayout({
  docs,
  doc,
  menuItems,
  activeDocId,
  groupLabel,
  chromeLabels,
  isMobile,
  footerSlot,
  onSelectDoc,
  onBackToAccount,
  onCopyMarkdown,
}: HelpDocLayoutProps) {
  const { t } = useTranslation();
  const rootRef = React.useRef<HTMLDivElement>(null);
  const centerRef = React.useRef<HTMLDivElement>(null);
  const [boxHeight, setBoxHeight] = React.useState<number | undefined>(undefined);
  const [siderCollapsed, setSiderCollapsed] = React.useState(false);
  const [mobileDrawerOpen, setMobileDrawerOpen] = React.useState(false);
  const [activeSectionId, setActiveSectionId] = React.useState<string>(
    () => doc.sections[0]?.id ?? "",
  );
  const pendingSectionRef = React.useRef<string | null>(null);
  const pendingKeywordRef = React.useRef<string>("");
  const programmaticScrollUntilRef = React.useRef<number>(0);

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

  // Desktop: lock viewport scroll so left tree, center article, and right TOC scroll independently (Aliyun Docs style).
  React.useLayoutEffect(() => {
    const html = document.documentElement;
    const body = document.body;
    const prevHtml = html.style.overflow;
    const prevBody = body.style.overflow;

    if (!isMobile) {
      window.scrollTo(0, 0);
      html.style.overflow = "hidden";
      body.style.overflow = "hidden";
    }

    const update = () => {
      const top = rootRef.current?.getBoundingClientRect().top ?? 0;
      setBoxHeight(Math.max(360, window.innerHeight - top));
    };
    update();

    window.addEventListener("resize", update);
    return () => {
      window.removeEventListener("resize", update);
      html.style.overflow = prevHtml;
      body.style.overflow = prevBody;
    };
  }, [isMobile]);

  // Right-side TOC ScrollSpy
  React.useEffect(() => {
    setActiveSectionId(doc.sections[0]?.id ?? "");
    if (isMobile) {
      return undefined;
    }
    const root = centerRef.current;
    if (!root || typeof IntersectionObserver === "undefined") {
      return undefined;
    }
    const sectionIds = doc.sections.map((s) => s.id);
    const updateActiveSection = () => {
      if (Date.now() < programmaticScrollUntilRef.current) {
        return;
      }
      const atBottom =
        root.scrollTop + root.clientHeight >= root.scrollHeight - 4;
      if (atBottom) {
        setActiveSectionId(sectionIds[sectionIds.length - 1] ?? "");
        return;
      }
      const rootTop = root.getBoundingClientRect().top;
      const readingLine = rootTop + 40;
      let next = sectionIds[0] ?? "";
      for (const id of sectionIds) {
        const element = document.getElementById(`doc-section-${id}`);
        if (!element) {
          continue;
        }
        if (element.getBoundingClientRect().top <= readingLine) {
          next = id;
        } else {
          break;
        }
      }
      setActiveSectionId(next);
    };

    const observer = new IntersectionObserver(() => updateActiveSection(), {
      root,
      rootMargin: "0px 0px -65% 0px",
      threshold: [0, 0.1, 0.25, 0.5, 1],
    });

    sectionIds.forEach((id) => {
      const element = document.getElementById(`doc-section-${id}`);
      if (element) {
        observer.observe(element);
      }
    });

    const handleScroll = () => updateActiveSection();
    root.addEventListener("scroll", handleScroll, { passive: true });
    updateActiveSection();

    return () => {
      root.removeEventListener("scroll", handleScroll);
      observer.disconnect();
    };
  }, [doc.sections, isMobile]);

  // Jump & highlight on search result or reset scroll on doc switch
  React.useEffect(() => {
    const pendingSection = pendingSectionRef.current;
    const pendingKeyword = pendingKeywordRef.current;
    pendingSectionRef.current = null;
    pendingKeywordRef.current = "";
    if (pendingSection) {
      applyDocHighlight(pendingKeyword);
      programmaticScrollUntilRef.current = Date.now() + 500;
      setActiveSectionId(pendingSection);
      const raf = window.requestAnimationFrame(() => {
        document
          .getElementById(`doc-section-${pendingSection}`)
          ?.scrollIntoView({ behavior: "smooth", block: "start" });
      });
      return () => window.cancelAnimationFrame(raf);
    }
    clearDocHighlight();
    setActiveSectionId(doc.sections[0]?.id ?? "");
    centerRef.current?.scrollTo({ top: 0, behavior: "auto" });
    window.scrollTo({ top: 0, behavior: "auto" });
  }, [activeDocId, doc.sections]);

  React.useEffect(() => () => clearDocHighlight(), []);

  const scrollToSection = (sectionId: string) => {
    programmaticScrollUntilRef.current = Date.now() + 500;
    setActiveSectionId(sectionId);
    document
      .getElementById(`doc-section-${sectionId}`)
      ?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  const handleSearchJump = (
    targetDocId: string,
    sectionId: string,
    keyword: string,
  ) => {
    setMobileDrawerOpen(false);
    if (targetDocId === activeDocId) {
      applyDocHighlight(keyword);
      scrollToSection(sectionId);
    } else {
      pendingSectionRef.current = sectionId;
      pendingKeywordRef.current = keyword;
      onSelectDoc(targetDocId);
    }
  };

  const handleMenuClick: MenuProps["onClick"] = ({ key }) => {
    const k = String(key);
    if (docs.some((item) => item.id === k)) {
      setMobileDrawerOpen(false);
      onSelectDoc(k);
    }
  };

  const currentDocIndex = docs.findIndex((item) => item.id === activeDocId);
  const prevDoc = currentDocIndex > 0 ? docs[currentDocIndex - 1] : null;
  const nextDoc =
    currentDocIndex >= 0 && currentDocIndex < docs.length - 1
      ? docs[currentDocIndex + 1]
      : null;

  const breadcrumbItems = [
    {
      title: (
        <a
          href="#help-root"
          onClick={(e) => {
            e.preventDefault();
            onSelectDoc(docs[0].id);
          }}
        >
          {t("help.title")}
        </a>
      ),
    },
    ...(groupLabel ? [{ title: groupLabel }] : []),
    { title: doc.title },
  ];

  const siderTree = (
    <div className="aliyun-docs-sider-inner">
      <div className="aliyun-docs-sider-header">
        <span className="aliyun-docs-sider-title">{t("help.title")}</span>
        <Button
          type="link"
          size="small"
          icon={<ArrowLeftOutlined />}
          onClick={() => {
            setMobileDrawerOpen(false);
            onBackToAccount();
          }}
          className="aliyun-docs-back-link"
        >
          {t("help.docsBackToAccount")}
        </Button>
      </div>
      <div className="aliyun-docs-sider-search">
        <HelpDocSearch
          docs={docs}
          onJump={handleSearchJump}
          style={{ width: "100%" }}
        />
      </div>
      <div className="aliyun-docs-sider-tree">
        <Menu
          className="aliyun-docs-menu docs-nav-wrap"
          mode="inline"
          selectedKeys={[activeDocId]}
          openKeys={openKeys}
          onOpenChange={(keys) => setOpenKeys(keys.map(String))}
          items={menuItems}
          onClick={handleMenuClick}
        />
      </div>
    </div>
  );

  const articleBody = (
    <>
      <div className="aliyun-docs-article-header">
        <Title level={1} className="aliyun-docs-h1">
          {doc.title}
        </Title>
      </div>
      <div className="aliyun-docs-sections">
        {doc.sections.map((s) => (
          <section
            key={s.id}
            id={`doc-section-${s.id}`}
            className="aliyun-docs-section"
          >
            {!s.hideHeading ? (
              <Title level={2} className="aliyun-docs-h2">
                {s.heading}
              </Title>
            ) : null}
            <div className="aliyun-docs-section-body">{s.content}</div>
          </section>
        ))}
      </div>
      {prevDoc || nextDoc ? (
        <nav className="aliyun-docs-pager" aria-label="Document navigation">
          {prevDoc ? (
            <button
              type="button"
              className="aliyun-docs-pager-card aliyun-docs-pager-card--prev"
              onClick={() => onSelectDoc(prevDoc.id)}
            >
              <span className="aliyun-docs-pager-meta">
                <LeftOutlined /> {chromeLabels.prevDoc}
              </span>
              <span className="aliyun-docs-pager-title">{prevDoc.title}</span>
            </button>
          ) : (
            <div />
          )}
          {nextDoc ? (
            <button
              type="button"
              className="aliyun-docs-pager-card aliyun-docs-pager-card--next"
              onClick={() => onSelectDoc(nextDoc.id)}
            >
              <span className="aliyun-docs-pager-meta">
                {chromeLabels.nextDoc} <RightOutlined />
              </span>
              <span className="aliyun-docs-pager-title">{nextDoc.title}</span>
            </button>
          ) : (
            <div />
          )}
        </nav>
      ) : null}
      {footerSlot}
    </>
  );

  if (isMobile) {
    return (
      <div className="aliyun-docs-mobile">
        <div className="aliyun-docs-mobile-bar">
          <Button
            type="text"
            icon={<MenuOutlined />}
            onClick={() => setMobileDrawerOpen(true)}
          >
            {chromeLabels.directory}
          </Button>
          <Space size={6}>
            <Dropdown
              trigger={["click"]}
              menu={{
                items: doc.sections.map((s) => ({
                  key: s.id,
                  label: s.heading,
                })),
                onClick: ({ key }) => scrollToSection(String(key)),
              }}
            >
              <Button size="small">
                {t("help.docsOnThisPage")} <DownOutlined />
              </Button>
            </Dropdown>
            <Button
              size="small"
              icon={<CopyOutlined />}
              onClick={onCopyMarkdown}
            />
          </Space>
        </div>
        <div className="aliyun-docs-mobile-body">
          <div className="aliyun-docs-breadcrumb-row">
            <Breadcrumb items={breadcrumbItems} />
          </div>
          {articleBody}
        </div>
        <Drawer
          title={null}
          closable={false}
          placement="left"
          open={mobileDrawerOpen}
          onClose={() => setMobileDrawerOpen(false)}
          width={296}
          styles={{ body: { padding: 0 } }}
        >
          {siderTree}
        </Drawer>
      </div>
    );
  }

  return (
    <div
      ref={rootRef}
      className="aliyun-docs-shell"
      style={{
        height: boxHeight ? `${boxHeight}px` : "calc(100vh - 86px)",
      }}
    >
      <aside
        className={`aliyun-docs-sider${siderCollapsed ? " aliyun-docs-sider--collapsed" : ""}`}
      >
        {!siderCollapsed ? siderTree : null}
        <Tooltip
          placement="right"
          title={
            siderCollapsed
              ? chromeLabels.expandSidebar
              : chromeLabels.collapseSidebar
          }
        >
          <button
            type="button"
            className="aliyun-docs-sider-toggle"
            aria-label={
              siderCollapsed
                ? chromeLabels.expandSidebar
                : chromeLabels.collapseSidebar
            }
            onClick={() => setSiderCollapsed((v) => !v)}
          >
            {siderCollapsed ? <RightOutlined /> : <LeftOutlined />}
          </button>
        </Tooltip>
      </aside>

      <main ref={centerRef} className="aliyun-docs-main">
        <div className="aliyun-docs-main-inner">
          <div className="aliyun-docs-top-toolbar">
            <Breadcrumb items={breadcrumbItems} />
            <Button
              type="text"
              size="small"
              icon={<CopyOutlined />}
              className="aliyun-docs-copy-btn"
              onClick={onCopyMarkdown}
            >
              {t("help.docsCopyMarkdown")}
            </Button>
          </div>
          {articleBody}
        </div>
      </main>

      <aside className="aliyun-docs-toc" aria-label={t("help.docsOnThisPage")}>
        <div className="aliyun-docs-toc-title">{t("help.docsOnThisPage")}</div>
        <div className="aliyun-docs-toc-list">
          {doc.sections.map((s) => {
            const active = activeSectionId === s.id;
            return (
              <button
                key={s.id}
                type="button"
                className={`aliyun-docs-toc-item${active ? " aliyun-docs-toc-item--active" : ""}`}
                onClick={() => scrollToSection(s.id)}
              >
                {s.heading}
              </button>
            );
          })}
        </div>
      </aside>
    </div>
  );
}
