import {
  ApartmentOutlined,
  ArrowLeftOutlined,
  BookOutlined,
  CustomerServiceOutlined,
  QuestionCircleOutlined,
  SafetyCertificateOutlined,
  SecurityScanOutlined,
} from "@ant-design/icons";
import type { MenuProps } from "antd";
import type { HelpDocsLang } from "./types";

const LABELS: Record<HelpDocsLang, Record<string, string>> = {
  "zh-CN": {
    "help-back": "返回账号中心",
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
    "help-back": "返回帳號中心",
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
    "help-back": "Back to Account Center",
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

export function buildHelpDocsMenuItems(lang: HelpDocsLang): MenuProps["items"] {
  const l = LABELS[lang];
  return [
    { key: "help-back", icon: <ArrowLeftOutlined />, label: l["help-back"] },
    { type: "divider" },
    {
      key: "getting-started",
      icon: <BookOutlined />,
      label: l["getting-started"],
      children: [
        { key: "overview", label: l.overview },
        { key: "login-methods", label: l["login-methods"] },
      ],
    },
    {
      key: "account-security-group",
      icon: <SafetyCertificateOutlined />,
      label: l["account-security-group"],
      children: [
        { key: "login-issues", label: l["login-issues"] },
        { key: "account-protection", label: l["account-protection"] },
        { key: "profile-bindings", label: l["profile-bindings"] },
      ],
    },
    {
      key: "authorization-privacy-group",
      icon: <SecurityScanOutlined />,
      label: l["authorization-privacy-group"],
      children: [
        { key: "app-authorization", label: l["app-authorization"] },
        { key: "privacy-data", label: l["privacy-data"] },
      ],
    },
    {
      key: "organizations-group",
      icon: <ApartmentOutlined />,
      label: l["organizations-group"],
      children: [
        { key: "org-overview", label: l["org-overview"] },
        { key: "org-usage", label: l["org-usage"] },
      ],
    },
    { key: "faq", icon: <QuestionCircleOutlined />, label: l.faq },
    { key: "contact", icon: <CustomerServiceOutlined />, label: l.contact },
  ];
}
