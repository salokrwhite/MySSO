const DOC_HIGHLIGHT_NAME = "doc-search-hit";
const MAX_DOC_HIGHLIGHT_RANGES = 500;

export function clearDocHighlight() {
  if (typeof CSS !== "undefined" && "highlights" in CSS && CSS.highlights) {
    CSS.highlights.delete(DOC_HIGHLIGHT_NAME);
  }
}

export function applyDocHighlight(keyword: string) {
  if (
    typeof CSS === "undefined" ||
    !("highlights" in CSS) ||
    !CSS.highlights ||
    typeof Highlight === "undefined"
  ) {
    return;
  }
  CSS.highlights.delete(DOC_HIGHLIGHT_NAME);
  const kw = keyword.trim().toLowerCase();
  if (!kw) {
    return;
  }
  const highlight = new Highlight();
  let count = 0;
  const sections = document.querySelectorAll('[id^="doc-section-"]');
  for (let s = 0; s < sections.length && count < MAX_DOC_HIGHLIGHT_RANGES; s += 1) {
    const walker = document.createTreeWalker(sections[s], NodeFilter.SHOW_TEXT);
    let node = walker.nextNode();
    while (node && count < MAX_DOC_HIGHLIGHT_RANGES) {
      const text = node.nodeValue ?? "";
      const lower = text.toLowerCase();
      let from = 0;
      while (count < MAX_DOC_HIGHLIGHT_RANGES) {
        const idx = lower.indexOf(kw, from);
        if (idx < 0) {
          break;
        }
        const range = document.createRange();
        range.setStart(node, idx);
        range.setEnd(node, idx + kw.length);
        highlight.add(range);
        count += 1;
        from = idx + kw.length;
      }
      node = walker.nextNode();
    }
  }
  if (count > 0) {
    CSS.highlights.set(DOC_HIGHLIGHT_NAME, highlight);
  }
}
