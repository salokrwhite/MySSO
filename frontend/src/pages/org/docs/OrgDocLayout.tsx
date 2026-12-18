import React from "react";
import { Breadcrumb, Button, Dropdown, Select, Space, Typography } from "antd";
import {
  CopyOutlined,
  DownOutlined,
  LeftOutlined,
  RightOutlined,
} from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import {
  applyDocHighlight,
  clearDocHighlight,
} from "../../../components/docs/docHighlight";
import { HelpDocSearch } from "../../user/help/HelpDocSearch";
import { getHelpLayoutChromeLabels } from "../../user/help/menu";
import { resolveHelpDocsLang, type HelpDocItem } from "../../user/help/types";

const { Title } = Typography;

interface OrgDocLayoutProps {
  docs: HelpDocItem[];
  doc: HelpDocItem;
  activeDocId: string;
  rootLabel: string;
  groupLabel: string;
  isMobile: boolean;
  onSelectDoc: (id: string) => void;
  onCopyMarkdown: () => void;
}

export function OrgDocLayout({
  docs,
  doc,
  activeDocId,
  rootLabel,
  groupLabel,
  isMobile,
  onSelectDoc,
  onCopyMarkdown,
}: OrgDocLayoutProps) {
  const { t, i18n } = useTranslation();
  const rootRef = React.useRef<HTMLDivElement>(null);
  const centerRef = React.useRef<HTMLDivElement>(null);
  const [boxHeight, setBoxHeight] = React.useState<number | undefined>(
    undefined,
  );
  const [activeSectionId, setActiveSectionId] = React.useState<string>(
    () => doc.sections[0]?.id ?? "",
  );
  const pendingSectionRef = React.useRef<string | null>(null);
  const pendingKeywordRef = React.useRef<string>("");
  const programmaticScrollUntilRef = React.useRef<number>(0);

  const chromeLabels = React.useMemo(
    () => getHelpLayoutChromeLabels(resolveHelpDocsLang(i18n.language)),
    [i18n.language],
  );

  React.useLayoutEffect(() => {
    if (isMobile) {
      return undefined;
    }
    const update = () => {
      const top = rootRef.current?.getBoundingClientRect().top ?? 0;
      setBoxHeight(Math.max(360, window.innerHeight - top));
    };
    update();
    window.addEventListener("resize", update);
    return () => {
      window.removeEventListener("resize", update);
    };
  }, [isMobile]);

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
    if (targetDocId === activeDocId) {
      applyDocHighlight(keyword);
      scrollToSection(sectionId);
    } else {
      pendingSectionRef.current = sectionId;
      pendingKeywordRef.current = keyword;
      onSelectDoc(targetDocId);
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
          href="#org-docs-root"
          onClick={(e) => {
            e.preventDefault();
            onSelectDoc(docs[0].id);
          }}
        >
          {rootLabel}
        </a>
      ),
    },
    ...(groupLabel ? [{ title: groupLabel }] : []),
    { title: doc.title },
  ];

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
    </>
  );

  if (isMobile) {
    return (
      <div className="aliyun-docs-mobile">
        <div className="aliyun-docs-mobile-bar">
          <Select
            size="small"
            value={activeDocId}
            onChange={onSelectDoc}
            options={docs.map((item) => ({
              value: item.id,
              label: item.title,
            }))}
            style={{ flex: 1, minWidth: 0 }}
          />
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
          <div style={{ marginBottom: 12 }}>
            <HelpDocSearch
              docs={docs}
              onJump={handleSearchJump}
              style={{ width: "100%" }}
            />
          </div>
          <div className="aliyun-docs-breadcrumb-row">
            <Breadcrumb items={breadcrumbItems} />
          </div>
          {articleBody}
        </div>
      </div>
    );
  }

  return (
    <div
      ref={rootRef}
      className="aliyun-docs-shell"
      style={{
        height: boxHeight ? `${boxHeight}px` : "calc(100vh - 64px)",
      }}
    >
      <main ref={centerRef} className="aliyun-docs-main">
        <div className="aliyun-docs-main-inner">
          <div className="aliyun-docs-top-toolbar">
            <Breadcrumb items={breadcrumbItems} />
            <Space size={8} wrap>
              <HelpDocSearch
                docs={docs}
                onJump={handleSearchJump}
                style={{ width: 220 }}
              />
              <Button
                type="text"
                size="small"
                icon={<CopyOutlined />}
                className="aliyun-docs-copy-btn"
                onClick={onCopyMarkdown}
              >
                {t("help.docsCopyMarkdown")}
              </Button>
            </Space>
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
