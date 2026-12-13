import React from "react";
import type { CSSProperties, ReactNode } from "react";
import { AutoComplete, Input, Typography } from "antd";
import { SearchOutlined } from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import {
  searchHelpDocs,
  type HelpDocSearchHit,
  type HelpSegmentKind,
} from "./docSearchIndex";
import type { HelpDocItem } from "./types";

const { Text } = Typography;

interface HelpDocSearchProps {
  docs: HelpDocItem[];
  onJump: (docId: string, sectionId: string, keyword: string) => void;
  style?: CSSProperties;
}

function highlight(text: string, keyword: string): ReactNode {
  const kw = keyword.trim();
  if (!kw) {
    return text;
  }
  const lower = text.toLowerCase();
  const needle = kw.toLowerCase();
  const parts: ReactNode[] = [];
  let from = 0;
  let n = 0;
  for (;;) {
    const idx = lower.indexOf(needle, from);
    if (idx < 0) {
      parts.push(text.slice(from));
      break;
    }
    if (idx > from) {
      parts.push(text.slice(from, idx));
    }
    parts.push(
      <mark
        key={n++}
        style={{
          background: "#fff566",
          color: "inherit",
          textDecoration: "underline",
          padding: 0,
        }}
      >
        {text.slice(idx, idx + kw.length)}
      </mark>,
    );
    from = idx + kw.length;
  }
  return <>{parts}</>;
}

const SEGMENT_I18N_KEY: Record<HelpSegmentKind, string> = {
  paragraph: "help.docsSegmentParagraph",
  listItem: "help.docsSegmentListItem",
  tableRow: "help.docsSegmentTableRow",
  codeBlock: "help.docsSegmentCodeBlock",
  section: "help.docsSegmentSection",
};

export function HelpDocSearch({ docs, onJump, style }: HelpDocSearchProps) {
  const { t } = useTranslation();
  const [keyword, setKeyword] = React.useState("");
  const selectingRef = React.useRef(false);

  const hits = React.useMemo(() => searchHelpDocs(keyword, docs), [docs, keyword]);

  const options = hits.map((hit) => ({
    value: hit.key,
    hit,
    label: (
      <div style={{ padding: "2px 0" }}>
        <div
          style={{
            fontSize: 13,
            color: "#1f2733",
            whiteSpace: "nowrap",
            overflow: "hidden",
            textOverflow: "ellipsis",
          }}
        >
          <Text type="secondary" style={{ fontSize: 12 }}>
            {hit.docTitle}
          </Text>
          <span style={{ margin: "0 6px", color: "#c2c8d0" }}>›</span>
          {highlight(hit.heading, keyword)}
          <Text type="secondary" style={{ fontSize: 12, marginLeft: 6 }}>
            {t(SEGMENT_I18N_KEY[hit.segmentKind])}
          </Text>
        </div>
        <div
          style={{
            fontSize: 12,
            color: "#8a94a6",
            whiteSpace: "nowrap",
            overflow: "hidden",
            textOverflow: "ellipsis",
          }}
        >
          {highlight(hit.snippet, keyword)}
        </div>
      </div>
    ),
  }));

  return (
    <AutoComplete
      value={keyword}
      options={options}
      filterOption={false}
      style={{ width: 240, ...style }}
      popupMatchSelectWidth={420}
      onChange={(value) => {
        if (selectingRef.current) {
          selectingRef.current = false;
          return;
        }
        setKeyword(value);
      }}
      onSelect={(_value, option) => {
        selectingRef.current = true;
        const hit = (option as unknown as { hit: HelpDocSearchHit }).hit;
        onJump(hit.docId, hit.sectionId, keyword);
        setKeyword("");
      }}
      notFoundContent={
        keyword.trim() ? (
          <Text type="secondary">{t("help.docsNoResults")}</Text>
        ) : null
      }
    >
      <Input
        allowClear
        prefix={<SearchOutlined style={{ color: "#9aa3b2" }} />}
        placeholder={t("help.docsSearchPlaceholder")}
      />
    </AutoComplete>
  );
}
