import type { ReactNode } from "react";

export interface HelpDocSection {
  id: string;
  heading: string;
  hideHeading?: boolean;
  content: ReactNode;
  markdown: string;
}

export interface HelpDocItem {
  id: string;
  title: string;
  sections: HelpDocSection[];
}

export type HelpDocsLang = "zh-CN" | "zh-TW" | "en";

export function resolveHelpDocsLang(language: string): HelpDocsLang {
  const normalized = (language || "").trim().toLowerCase();
  if (normalized === "zh-tw" || normalized === "zh-hk" || normalized === "zh-mo") {
    return "zh-TW";
  }
  if (normalized.startsWith("zh")) {
    return "zh-CN";
  }
  return "en";
}
