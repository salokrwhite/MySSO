import type { MenuProps } from "antd";
import type { HelpDocsLang } from "./types";

const LABELS: Record<HelpDocsLang, Record<string, string>> = {
  "zh-CN": {
    "getting-started": "快速上手",
    overview: "账号中心简介",
    "login-methods": "登录方式说明",
    "account-security-group": "账号与安全",
    "login-issues": "账号无法登录排查",
    "account-protection": "账号安全防护指南",
    "profile-bindings": "个人资料与绑定管理",
    "authorization-privacy-group": "授权与隐私",
    "app-authorization": "第三方应用授权管理",
    "privacy-data": "隐私保护与数据管理",
    "organizations-group": "组织与工作台",
    "org-overview": "组织功能简介与账号归属",
    "org-usage": "申请创建与使用指南",
    faq: "常见问题",
    contact: "联系我们",
  },
  "zh-TW": {
    "getting-started": "快速上手",
    overview: "帳號中心簡介",
    "login-methods": "登入方式說明",
    "account-security-group": "帳號與安全",
    "login-issues": "帳號無法登入排查",
    "account-protection": "帳號安全防護指南",
    "profile-bindings": "個人資料與綁定管理",
    "authorization-privacy-group": "授權與隱私",
    "app-authorization": "第三方應用授權管理",
    "privacy-data": "隱私保護與資料管理",
    "organizations-group": "組織與工作台",
    "org-overview": "組織功能簡介與帳號歸屬",
    "org-usage": "申請建立與使用指南",
    faq: "常見問題",
    contact: "聯絡我們",
  },
  en: {
    "getting-started": "Getting Started",
    overview: "Account Center Overview",
    "login-methods": "Sign-In Methods",
    "account-security-group": "Account & Security",
    "login-issues": "Sign-In Troubleshooting",
    "account-protection": "Account Security Guide",
    "profile-bindings": "Profile & Bindings",
    "authorization-privacy-group": "Authorization & Privacy",
    "app-authorization": "App Authorizations",
    "privacy-data": "Privacy & Data",
    "organizations-group": "Organizations",
    "org-overview": "Organizations & Ownership",
    "org-usage": "Applying & Using Organizations",
    faq: "FAQ",
    contact: "Contact Us",
  },
};

const DOC_GROUP_MAP: Record<string, string> = {
  overview: "getting-started",
  "login-methods": "getting-started",
  "login-issues": "account-security-group",
  "account-protection": "account-security-group",
  "profile-bindings": "account-security-group",
  "app-authorization": "authorization-privacy-group",
  "privacy-data": "authorization-privacy-group",
  "org-overview": "organizations-group",
  "org-usage": "organizations-group",
};

export function getHelpDocGroupLabel(
  lang: HelpDocsLang,
  docId: string,
): string | null {
  const groupKey = DOC_GROUP_MAP[docId];
  if (!groupKey) {
    return null;
  }
  return LABELS[lang][groupKey] ?? null;
}

export function getHelpLayoutChromeLabels(lang: HelpDocsLang) {
  if (lang === "zh-TW") {
    return {
      prevDoc: "上一篇",
      nextDoc: "下一篇",
      collapseSidebar: "收起目錄",
      expandSidebar: "展開目錄",
      directory: "文檔目錄",
    };
  }
  if (lang === "en") {
    return {
      prevDoc: "Previous",
      nextDoc: "Next",
      collapseSidebar: "Collapse sidebar",
      expandSidebar: "Expand sidebar",
      directory: "Contents",
    };
  }
  return {
    prevDoc: "上一篇",
    nextDoc: "下一篇",
    collapseSidebar: "收起目录",
    expandSidebar: "展开目录",
    directory: "文档目录",
  };
}

export function buildHelpDocsMenuItems(lang: HelpDocsLang): MenuProps["items"] {
  const l = LABELS[lang];
  return [
    {
      key: "getting-started",
      label: l["getting-started"],
      children: [
        { key: "overview", label: l.overview },
        { key: "login-methods", label: l["login-methods"] },
      ],
    },
    {
      key: "account-security-group",
      label: l["account-security-group"],
      children: [
        { key: "login-issues", label: l["login-issues"] },
        { key: "account-protection", label: l["account-protection"] },
        { key: "profile-bindings", label: l["profile-bindings"] },
      ],
    },
    {
      key: "authorization-privacy-group",
      label: l["authorization-privacy-group"],
      children: [
        { key: "app-authorization", label: l["app-authorization"] },
        { key: "privacy-data", label: l["privacy-data"] },
      ],
    },
    {
      key: "organizations-group",
      label: l["organizations-group"],
      children: [
        { key: "org-overview", label: l["org-overview"] },
        { key: "org-usage", label: l["org-usage"] },
      ],
    },
    { key: "faq", label: l.faq },
    { key: "contact", label: l.contact },
  ];
}
