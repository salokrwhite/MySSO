import { isValidElement } from "react";
import type { ReactNode } from "react";
import type { HelpDocItem, HelpDocSection } from "./types";

function cleanText(value: string): string {
  return value.replace(/\s+/g, " ").trim();
}

function stripMarkdownTable(value: string): string {
  return cleanText(value).replace(/\|/g, "\\|");
}

function nodeToInline(node: ReactNode): string {
  if (node == null || typeof node === "boolean") return "";
  if (typeof node === "string" || typeof node === "number") return cleanText(String(node));
  if (Array.isArray(node)) return cleanText(node.map(nodeToInline).filter(Boolean).join(" "));
  if (!isValidElement(node)) return "";

  const props = node.props as Record<string, unknown>;
  if (typeof props.code === "string") return cleanText(props.code);
  if (props.children !== undefined) return nodeToInline(props.children as ReactNode);

  return Object.entries(props)
    .filter(
      ([key]) =>
        ![
          "style",
          "className",
          "size",
          "type",
          "showIcon",
          "pagination",
          "rowKey",
          "columns",
          "dataSource",
          "direction",
          "align",
          "level",
          "strong",
        ].includes(key),
    )
    .map(([, value]) => {
      if (typeof value === "string" || typeof value === "number") return cleanText(String(value));
      return nodeToInline(value as ReactNode);
    })
    .filter(Boolean)
    .join(" ");
}

function tableToMarkdown(props: Record<string, unknown>): string {
  const columns = Array.isArray(props.columns)
    ? (props.columns as Array<Record<string, unknown>>)
    : [];
  const rows = Array.isArray(props.dataSource)
    ? (props.dataSource as Array<Record<string, unknown>>)
    : [];
  if (!columns.length || !rows.length) return "";

  const headers = columns.map((column) =>
    stripMarkdownTable(
      nodeToInline(column.title as ReactNode) || String(column.dataIndex ?? column.key ?? ""),
    ),
  );
  const keys = columns.map((column) => String(column.dataIndex ?? column.key ?? ""));
  const body = rows.map(
    (row) =>
      `| ${keys
        .map((key) =>
          stripMarkdownTable(
            nodeToInline(row[key] as ReactNode) || cleanText(String(row[key] ?? "")),
          ),
        )
        .join(" | ")} |`,
  );
  return [
    `| ${headers.join(" | ")} |`,
    `| ${headers.map(() => "---").join(" | ")} |`,
    ...body,
  ].join("\n");
}

function alertToMarkdown(props: Record<string, unknown>): string {
  const message = nodeToInline((props.title ?? props.message) as ReactNode);
  const description = nodeToInline(props.description as ReactNode);
  return cleanText([message, description].filter(Boolean).join("："));
}

function propsToMarkdown(props: Record<string, unknown>): string {
  const blocks: string[] = [];
  for (const [key, value] of Object.entries(props)) {
    if (
      [
        "style",
        "className",
        "size",
        "type",
        "showIcon",
        "pagination",
        "rowKey",
        "columns",
        "dataSource",
        "children",
        "direction",
        "align",
        "level",
        "strong",
      ].includes(key)
    ) {
      continue;
    }
    if (key === "q") {
      const text = cleanText(String(value));
      if (text) blocks.push(`**${text}**`);
      continue;
    }
    if (typeof value === "string" || typeof value === "number") {
      const text = cleanText(String(value));
      if (text) blocks.push(text);
      continue;
    }
    const text = reactNodeToMarkdown(value as ReactNode);
    if (text) blocks.push(text);
  }
  return blocks.join("\n\n");
}

function reactNodeToMarkdown(node: ReactNode): string {
  if (node == null || typeof node === "boolean") return "";
  if (typeof node === "string" || typeof node === "number") return cleanText(String(node));
  if (Array.isArray(node)) return node.map(reactNodeToMarkdown).filter(Boolean).join("\n\n");
  if (!isValidElement(node)) return "";

  const type = node.type;
  const tag = typeof type === "string" ? type : "";
  const props = node.props as Record<string, unknown>;

  if (typeof props.markdown === "string") return props.markdown.trim();
  if (Array.isArray(props.columns) && Array.isArray(props.dataSource)) {
    return tableToMarkdown(props);
  }
  if (props.message !== undefined || props.title !== undefined || props.description !== undefined) {
    if (props.type !== undefined || props.showIcon !== undefined) {
      return alertToMarkdown(props);
    }
  }

  if (tag === "ul" || tag === "ol") {
    const children = Array.isArray(props.children) ? props.children : [props.children];
    return children
      .map((child, index) => {
        const text = reactNodeToMarkdown(child as ReactNode);
        if (!text) return "";
        return tag === "ol" ? `${index + 1}. ${text}` : `- ${text}`;
      })
      .filter(Boolean)
      .join("\n");
  }

  if (tag === "li") return nodeToInline(props.children as ReactNode);

  const propBlocks = propsToMarkdown(props);
  const children = props.children as ReactNode;
  const childBlocks =
    props.direction !== undefined ||
    tag === "div" ||
    (tag === "" && Array.isArray(children))
      ? reactNodeToMarkdown(children)
      : nodeToInline(children);
  return [propBlocks, childBlocks].filter(Boolean).join("\n\n");
}

export function sectionToMarkdown(section: HelpDocSection): string {
  return section.markdown.trim() || reactNodeToMarkdown(section.content).trim();
}

function stripDuplicateSectionHeading(markdown: string, heading: string): string {
  const lines = markdown.trim().split(/\r?\n/);
  const firstLine = lines[0]?.trim() ?? "";
  const match = firstLine.match(/^#{1,6}\s+(.+?)\s*#*$/);
  if (!match || cleanText(match[1]) !== cleanText(heading)) {
    return markdown.trim();
  }
  return lines.slice(1).join("\n").trim();
}

export function helpDocToMarkdown(doc: HelpDocItem): string {
  const body = doc.sections
    .map((section) => {
      const markdown = stripDuplicateSectionHeading(
        sectionToMarkdown(section),
        section.heading,
      );
      return `## ${section.heading}\n\n${markdown}`;
    })
    .join("\n\n");
  return `# ${doc.title}\n\n${body}\n`;
}
