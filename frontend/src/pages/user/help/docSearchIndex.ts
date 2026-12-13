import type { HelpDocItem } from "./types";
import { sectionToMarkdown } from "./docToMarkdown";

export type HelpSegmentKind = "paragraph" | "listItem" | "tableRow" | "codeBlock" | "section";

export interface HelpDocSearchHit {
  key: string;
  docId: string;
  docTitle: string;
  sectionId: string;
  heading: string;
  segmentKind: HelpSegmentKind;
  snippet: string;
}

interface HelpDocSearchEntry {
  key: string;
  docId: string;
  docTitle: string;
  docOrder: number;
  sectionId: string;
  sectionOrder: number;
  heading: string;
  segmentOrder: number;
  segmentKind: HelpSegmentKind;
  text: string;
  segmentSearchText: string;
  searchText: string;
}

interface ScoredHit {
  entry: HelpDocSearchEntry;
  score: number;
  firstIndex: number;
  firstTerm: string;
}

const MARKDOWN_NOISE_RE = /[`>#|*_~[\](){}]/g;
const SPACE_RE = /\s+/g;
const MAX_SNIPPET_PREFIX = 28;
const MAX_SNIPPET_SUFFIX = 72;

interface SearchSegment {
  kind: HelpSegmentKind;
  text: string;
}

function cleanSearchText(value: string): string {
  return value.replace(MARKDOWN_NOISE_RE, " ").replace(SPACE_RE, " ").trim();
}

function normalize(value: string): string {
  return cleanSearchText(value).toLowerCase();
}

function splitTerms(keyword: string): string[] {
  const normalized = normalize(keyword);
  if (!normalized) return [];
  return Array.from(new Set(normalized.split(" ").filter(Boolean)));
}

function makeSnippet(text: string, idx: number, len: number): string {
  const source = cleanSearchText(text);
  const start = Math.max(0, idx - MAX_SNIPPET_PREFIX);
  const end = Math.min(source.length, idx + len + MAX_SNIPPET_SUFFIX);
  let snippet = source.slice(start, end).trim();
  if (start > 0) snippet = `…${snippet}`;
  if (end < source.length) snippet = `${snippet}…`;
  return snippet;
}

function isTableSeparator(line: string): boolean {
  return /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/.test(line);
}

function tableCells(line: string): string[] {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => cleanSearchText(cell.replace(/\\\|/g, "|")))
    .filter(Boolean);
}

function pushParagraph(segments: SearchSegment[], lines: string[]) {
  const text = cleanSearchText(lines.join(" "));
  if (text) {
    segments.push({ kind: "paragraph", text });
  }
}

function shouldMergeParagraph(prev: SearchSegment, next: SearchSegment): boolean {
  if (prev.kind !== "paragraph" || next.kind !== "paragraph") return false;
  if (prev.text.length < 48 || next.text.length < 48) return true;
  return /[：:；;,，、]$/.test(prev.text);
}

function coalesceParagraphs(segments: SearchSegment[]): SearchSegment[] {
  const merged: SearchSegment[] = [];
  for (const segment of segments) {
    const prev = merged[merged.length - 1];
    if (prev && shouldMergeParagraph(prev, segment)) {
      prev.text = cleanSearchText(`${prev.text} ${segment.text}`);
    } else {
      merged.push({ ...segment });
    }
  }
  return merged;
}

function markdownToSearchSegments(markdown: string): SearchSegment[] {
  const segments: SearchSegment[] = [];
  const lines = markdown.split(/\r?\n/);
  let paragraph: string[] = [];
  let inCode = false;
  let codeLines: string[] = [];

  const flushParagraph = () => {
    pushParagraph(segments, paragraph);
    paragraph = [];
  };

  for (let i = 0; i < lines.length; i += 1) {
    const rawLine = lines[i];
    const line = rawLine.trim();

    if (line.startsWith("```")) {
      if (inCode) {
        const text = cleanSearchText(codeLines.join("\n"));
        if (text) segments.push({ kind: "codeBlock", text });
        codeLines = [];
        inCode = false;
      } else {
        flushParagraph();
        inCode = true;
      }
      continue;
    }

    if (inCode) {
      codeLines.push(rawLine);
      continue;
    }

    if (!line) {
      flushParagraph();
      continue;
    }

    if (line.includes("|") && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      flushParagraph();
      const headers = tableCells(line);
      i += 1;
      for (i += 1; i < lines.length; i += 1) {
        const rowLine = lines[i].trim();
        if (!rowLine || !rowLine.includes("|")) {
          i -= 1;
          break;
        }
        const cells = tableCells(rowLine);
        if (!cells.length) continue;
        const rowText = cells
          .map((cell, index) => (headers[index] ? `${headers[index]} ${cell}` : cell))
          .join(" ");
        segments.push({ kind: "tableRow", text: cleanSearchText(rowText) });
      }
      continue;
    }

    const listMatch = line.match(/^([-*+]|\d+\.)\s+(.+)$/);
    if (listMatch) {
      flushParagraph();
      segments.push({ kind: "listItem", text: cleanSearchText(listMatch[2]) });
      continue;
    }

    paragraph.push(line);
  }

  if (inCode) {
    const text = cleanSearchText(codeLines.join("\n"));
    if (text) segments.push({ kind: "codeBlock", text });
  }
  flushParagraph();

  const mergedSegments = coalesceParagraphs(segments);
  return mergedSegments.length
    ? mergedSegments
    : [{ kind: "section", text: cleanSearchText(markdown) }];
}

function createSearchIndex(docs: HelpDocItem[]): HelpDocSearchEntry[] {
  return docs.flatMap((doc, docOrder) =>
    doc.sections.flatMap((section, sectionOrder) => {
      const sectionText = sectionToMarkdown(section);
      const segments = markdownToSearchSegments(sectionText);
      return segments.map((segment, segmentOrder) => {
        const text = cleanSearchText(segment.text);
        const segmentSearchText = normalize(text);
        const searchText = normalize(`${doc.title}\n${section.heading}\n${text}`);
        return {
          key: `${doc.id}::${section.id}::${segmentOrder}`,
          docId: doc.id,
          docTitle: doc.title,
          docOrder,
          sectionId: section.id,
          sectionOrder,
          heading: section.heading,
          segmentOrder,
          segmentKind: segment.kind,
          text,
          segmentSearchText,
          searchText,
        };
      });
    }),
  );
}

const DOC_SEARCH_INDEX_CACHE = new WeakMap<HelpDocItem[], HelpDocSearchEntry[]>();

function getSearchIndex(docs: HelpDocItem[]): HelpDocSearchEntry[] {
  const cached = DOC_SEARCH_INDEX_CACHE.get(docs);
  if (cached) return cached;
  const index = createSearchIndex(docs);
  DOC_SEARCH_INDEX_CACHE.set(docs, index);
  return index;
}

function scoreEntry(
  entry: HelpDocSearchEntry,
  terms: string[],
  rawKeyword: string,
): ScoredHit | null {
  const heading = normalize(entry.heading);
  const docTitle = normalize(entry.docTitle);
  const searchText = entry.searchText;
  const raw = normalize(rawKeyword);
  let firstIndex = Number.POSITIVE_INFINITY;
  let firstTerm = terms[0] ?? raw;
  let score = 0;

  for (const term of terms) {
    const idx = searchText.indexOf(term);
    if (idx < 0) return null;
    const segmentIdx = entry.segmentSearchText.indexOf(term);
    const displayIdx = segmentIdx >= 0 ? segmentIdx : idx;
    if (displayIdx < firstIndex) {
      firstIndex = displayIdx;
      firstTerm = term;
    }
    if (heading === term) score += 900;
    else if (heading.includes(term)) score += 600;
    else if (docTitle.includes(term)) score += 300;
    else score += Math.max(80, 220 - Math.min(idx, 140));
  }

  if (raw && searchText.includes(raw)) score += 160;

  return { entry, score, firstIndex, firstTerm };
}

export function searchHelpDocs(
  keyword: string,
  docs: HelpDocItem[],
  limit = 0,
): HelpDocSearchHit[] {
  const terms = splitTerms(keyword);
  if (!terms.length) return [];

  return getSearchIndex(docs)
    .map((entry) => scoreEntry(entry, terms, keyword))
    .filter((hit): hit is ScoredHit => hit !== null)
    .sort((a, b) => {
      if (b.score !== a.score) return b.score - a.score;
      if (a.firstIndex !== b.firstIndex) return a.firstIndex - b.firstIndex;
      if (a.entry.docOrder !== b.entry.docOrder) return a.entry.docOrder - b.entry.docOrder;
      if (a.entry.sectionOrder !== b.entry.sectionOrder) {
        return a.entry.sectionOrder - b.entry.sectionOrder;
      }
      return a.entry.segmentOrder - b.entry.segmentOrder;
    })
    .slice(0, limit > 0 ? limit : undefined)
    .map(({ entry, firstIndex, firstTerm }) => ({
      key: entry.key,
      docId: entry.docId,
      docTitle: entry.docTitle,
      sectionId: entry.sectionId,
      heading: entry.heading,
      segmentKind: entry.segmentKind,
      snippet: makeSnippet(entry.text, firstIndex, firstTerm.length),
    }));
}
