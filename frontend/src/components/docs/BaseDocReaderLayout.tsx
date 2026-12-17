import React from "react";
import type { CSSProperties, ReactNode } from "react";
import { Button, Dropdown, Select, Space, Typography } from "antd";
import { CopyOutlined, DownOutlined } from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import { HelpDocSearch } from "../../pages/user/help/HelpDocSearch";
import type { HelpDocItem } from "../../pages/user/help/types";
import { applyDocHighlight, clearDocHighlight } from "./docHighlight";

const { Title } = Typography;

export interface BaseDocReaderLayoutProps {
  docs: HelpDocItem[];
  doc: HelpDocItem;
  activeDocId: string;
  isMobile: boolean;
  bottomOffset?: number;
  fallbackHeight?: string;
  desktopClassName?: string;
  desktopStyle?: CSSProperties;
  mobileClassName?: string;
  mobileStyle?: CSSProperties;
  leftSider?: ReactNode;
  titleLeading?: ReactNode;
  mobileTopSlot?: ReactNode;
  mobileExtraSlot?: ReactNode;
  onSelectDoc: (id: string) => void;
  onCopyMarkdown: () => void;
}

export function BaseDocReaderLayout({
  docs,
  doc,
  activeDocId,
  isMobile,
  bottomOffset = 24,
  fallbackHeight = "calc(100vh - 112px)",
  desktopClassName,
  desktopStyle,
  mobileClassName,
  mobileStyle,
  leftSider,
  titleLeading,
  mobileTopSlot,
  mobileExtraSlot,
  onSelectDoc,
  onCopyMarkdown,
}: BaseDocReaderLayoutProps) {
  const { t } = useTranslation();
  const centerRef = React.useRef<HTMLDivElement>(null);
  const rootRef = React.useRef<HTMLDivElement>(null);
  const [boxHeight, setBoxHeight] = React.useState<number | undefined>(
    undefined,
  );
  const [activeSectionId, setActiveSectionId] = React.useState<string>(
    () => doc.sections[0]?.id ?? "",
  );
  const pendingSectionRef = React.useRef<string | null>(null);
  const pendingKeywordRef = React.useRef<string>("");
  const programmaticScrollUntilRef = React.useRef<number>(0);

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
      setBoxHeight(Math.max(360, window.innerHeight - top - bottomOffset));
    };
    update();

    window.addEventListener("resize", update);
    return () => {
      window.removeEventListener("resize", update);
      html.style.overflow = prevHtml;
      body.style.overflow = prevBody;
    };
  }, [bottomOffset, isMobile]);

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
        root.scrollTop + root.clientHeight >= root.scrollHeight - 2;
      if (atBottom) {
        setActiveSectionId(sectionIds[sectionIds.length - 1] ?? "");
        return;
      }
      const rootTop = root.getBoundingClientRect().top;
      const readingLine = rootTop + 24;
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
    centerRef.current?.scrollTo({ top: 0, behavior: "smooth" });
    window.scrollTo({ top: 0, behavior: "smooth" });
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
    docId: string,
    sectionId: string,
    keyword: string,
  ) => {
    if (docId === activeDocId) {
      applyDocHighlight(keyword);
      scrollToSection(sectionId);
    } else {
      pendingSectionRef.current = sectionId;
      pendingKeywordRef.current = keyword;
      onSelectDoc(docId);
    }
  };

  const rightToc = (
    <div
      style={{
        width: 200,
        flex: "0 0 200px",
        height: "100%",
        overflowY: "auto",
      }}
    >
      <div
        style={{
          fontSize: 13,
          color: "#1f2733",
          fontWeight: 600,
          padding: "0 8px 10px",
        }}
      >
        {t("help.docsOnThisPage")}
      </div>
      <Space orientation="vertical" size={6} style={{ width: "100%" }}>
        {doc.sections.map((s) => {
          const active = activeSectionId === s.id;
          return (
            <div
              key={s.id}
              onClick={() => scrollToSection(s.id)}
              style={{
                cursor: "pointer",
                padding: "2px 8px",
                fontSize: 13,
                color: active ? "#1677ff" : "#5b6577",
                borderLeft: `2px solid ${active ? "#1677ff" : "#e6e8eb"}`,
                lineHeight: 1.6,
                fontWeight: active ? 500 : 400,
                transition: "color .16s ease, border-color .16s ease",
              }}
              onMouseEnter={(e) => {
                (e.currentTarget as HTMLElement).style.color = "#1677ff";
              }}
              onMouseLeave={(e) => {
                (e.currentTarget as HTMLElement).style.color = active
                  ? "#1677ff"
                  : "#5b6577";
              }}
            >
              {s.heading}
            </div>
          );
        })}
      </Space>
    </div>
  );

  const topBar = (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 12,
        paddingBottom: 12,
        marginBottom: 16,
        borderBottom: "1px solid #e6e8eb",
        flexWrap: "wrap",
      }}
    >
      {titleLeading ? (
        <Space size={8} align="center">
          {titleLeading}
          <Title level={3} style={{ margin: 0 }}>
            {doc.title}
          </Title>
        </Space>
      ) : (
        <Title level={3} style={{ margin: 0 }}>
          {doc.title}
        </Title>
      )}
      <Space wrap>
        <HelpDocSearch docs={docs} onJump={handleSearchJump} />
        <Button icon={<CopyOutlined />} onClick={() => void onCopyMarkdown()}>
          {t("help.docsCopyMarkdown")}
        </Button>
      </Space>
    </div>
  );

  const sectionsContent = (
    <Space orientation="vertical" size={28} style={{ width: "100%" }}>
      {doc.sections.map((s) => (
        <section
          key={s.id}
          id={`doc-section-${s.id}`}
          style={{ scrollMarginTop: 64 }}
        >
          {!s.hideHeading ? (
            <Title level={4} style={{ marginTop: 0, marginBottom: 12 }}>
              {s.heading}
            </Title>
          ) : null}
          {s.content}
        </section>
      ))}
    </Space>
  );

  if (isMobile) {
    return (
      <div className={mobileClassName} style={mobileStyle}>
        {mobileTopSlot}
        {topBar}
        <div
          style={{
            position: "sticky",
            top: 0,
            zIndex: 10,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 8,
            padding: "8px 0",
            marginBottom: 16,
            background: "#ffffff",
            borderBottom: "1px solid #e6e8eb",
          }}
        >
          <Select
            value={activeDocId}
            onChange={onSelectDoc}
            options={docs.map((item) => ({
              value: item.id,
              label: item.title,
            }))}
            style={{ flex: 1, minWidth: 0 }}
          />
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
            <Button>
              {t("help.docsOnThisPage")} <DownOutlined />
            </Button>
          </Dropdown>
        </div>
        {sectionsContent}
        {mobileExtraSlot}
      </div>
    );
  }

  return (
    <div
      ref={rootRef}
      className={desktopClassName}
      style={{
        display: "flex",
        gap: 24,
        alignItems: "flex-start",
        height: boxHeight ? `${boxHeight}px` : fallbackHeight,
        overflow: "hidden",
        ...desktopStyle,
      }}
    >
      {leftSider}
      <div
        style={{
          flex: 1,
          minWidth: 0,
          height: "100%",
          display: "flex",
          flexDirection: "column",
        }}
      >
        {topBar}
        <div
          ref={centerRef}
          style={{
            flex: 1,
            minWidth: 0,
            minHeight: 0,
            overflowY: "auto",
            overflowX: "hidden",
            paddingRight: 8,
            paddingBottom: 24,
          }}
        >
          {sectionsContent}
        </div>
      </div>
      {rightToc}
    </div>
  );
}
