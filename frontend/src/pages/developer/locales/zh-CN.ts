import { accessControlZh } from "./chapters/accessControl.zh-CN";
import { appPermissionsZh } from "./chapters/appPermissions.zh-CN";
import { authTokensZh } from "./chapters/authTokens.zh-CN";
import { gatewayAuthZh } from "./chapters/gatewayAuth.zh-CN";
import { logoutSessionZh } from "./chapters/logoutSession.zh-CN";
import { m2mOpenapiZh } from "./chapters/m2mOpenapi.zh-CN";
import { quickstartZh } from "./chapters/quickstart.zh-CN";
import { scopesClaimsZh } from "./chapters/scopesClaims.zh-CN";
import { troubleshootingZh } from "./chapters/troubleshooting.zh-CN";

const zhCN = {
  menu: {
    backToWorkspace: "返回工作台",
    integration: "对接文档",
    docsManual: "开发手册",
    docsGroupBasics: "入门与认证",
    docsGroupServices: "服务端与网关鉴权",
    docsGroupSecurity: "会话、治理与排障",
    docsQuickstart: "快速入门",
    docsAuthTokens: "授权与令牌",
    docsM2MOpenAPI: "OpenAPI 与 M2M",
    docsScopesClaims: "Scope 与 Claims",
    docsGatewayAuth: "网关鉴权（ForwardAuth）",
    docsAppPermissions: "应用权限中心",
    docsLogoutSession: "单点登出与会话",
    docsAccessControl: "访问控制与组织策略",
    docsTroubleshooting: "错误码、限流与上线检查",
    docsExamples: "语言示例",
    docsExamplesOverview: "示例总览",
  },
  pageMeta: {
    docsExamples: {
      title: "语言示例",
    },
  },
  common: {
    copy: "复制",
    codeCopied: "代码已复制",
    copyFailed: "复制失败，请手动选中复制",
    confirm: "确认",
  },
  console: {
    secretNotice:
      "请立即保存新的 Client Secret，关闭弹窗后页面不会再次明文展示。",
    secretSaveTitle: "保存 Client Secret",
    newClientSecret: "新的 Client Secret",
    clientIdLabel: "Client ID",
    downloadSecretCsv: "下载 CSV 文件",
    copyClientSecret: "复制 Client Secret",
    secretAcknowledged: "我已保存好 Client Secret",
    secretFooterHint: "关闭当前窗口后，系统不会再次展示这条明文密钥。",
  },
  docsManual: {
    copyMarkdownSuccess: "开发手册 Markdown 已复制",
    copyMarkdownFailed: "复制开发手册 Markdown 失败",
    scopeDefinitions: {
      openid: {
        displayName: "基础登录",
        description: "确认用户身份并建立 OIDC 登录会话，签发 `id_token`。",
      },
      profile: {
        displayName: "公开资料",
        description:
          "允许通过 `/oauth2/userinfo` 与 `id_token` 读取昵称、性别、头像地址与语言偏好（`name`、`gender`、`picture`、`locale`）。",
      },
      email: {
        displayName: "邮箱资料",
        description: "允许读取账号邮箱地址及验证状态（`email`、`email_verified`）。",
      },
      phone: {
        displayName: "手机号资料",
        description: "允许读取账号绑定手机号（`phone`）。",
      },
      country: {
        displayName: "国家/地区",
        description: "允许读取用户资料中的国家或地区代码（`country`）。",
      },
      role: {
        displayName: "平台角色信息",
        description:
          "允许读取账号当前平台角色标识（`role`，如 `user`、`admin`；`developer` 为历史兼容角色）。",
      },
      "gateway.read": {
        displayName: "网关受保护资源读取",
        description:
          "允许访问系统内置受 `gateway.read` 保护的网关或 API 资源（如 `/api/gateway/protected`）。",
      },
      org: {
        displayName: "组织基础信息",
        description:
          "在组织身份上下文下，允许读取当前组织 ID、Slug、名称与所属部门 ID 列表（`org_id`、`org_slug`、`org_name`、`org_departments`）。",
      },
      groups: {
        displayName: "组织用户组",
        description:
          "在组织身份上下文下，允许读取用户在当前组织中所属的自定义用户组名称列表（`org_groups`）。",
      },
      roles: {
        displayName: "组织 RBAC 角色",
        description:
          "在组织身份上下文下，允许读取用户在当前组织中被分配的 RBAC 角色编码列表（`org_roles`）。",
      },
    },
    quickstart: quickstartZh,
    authTokens: authTokensZh,
    m2m: m2mOpenapiZh,
    scopesClaims: scopesClaimsZh,
    gateway: gatewayAuthZh,
    appPermissions: appPermissionsZh,
    logout: logoutSessionZh,
    accessControl: accessControlZh,
    troubleshooting: troubleshootingZh,
  },
  docsExamples: {
    navTitle: "语言示例总览",
    navDesc:
      "提供 Go、C#、PHP、Java、Node.js、Python、Ruby、Rust 八套服务端接入示例。每套示例均包含 PKCE S256 授权地址构造与 state 防 CSRF 校验、回调错误处理、授权码换取 Token、JWKS 校验 ID Token、读取 UserInfo、Refresh Token 轮换、OpenAPI M2M（client_credentials）令牌获取、应用权限中心查询、Token 状态自省、令牌撤销与浏览器单点退出。",
    navHint:
      "从左侧导航进入目标语言页面，将示例代码复制到业务服务端后替换 `client_id`、`client_secret`、`redirect_uri` 与 `audience` 即可联调。",
    authorizeTitle: "1. 生成 PKCE（S256）与授权跳转地址",
    callbackErrorTitle: "2. 校验 state 并处理回调错误",
    tokenTitle: "3. 使用授权码换取 Token",
    verifyIdTokenTitle: "4. 通过 JWKS 校验 ID Token",
    userinfoTitle: "5. 读取 UserInfo 用户资料",
    refreshTitle: "6. 使用 Refresh Token 轮换续期",
    m2mTitle: "7. OpenAPI / M2M 令牌获取（client_credentials）",
    appPermissionsTitle: "8. 查询应用权限中心",
    introspectTitle: "9. 校验 Token 实时状态（Introspection）",
    revokeTitle: "10. 撤销 Token（Revoke）",
    logoutTitle: "11. 构造浏览器单点退出地址",
    notesTitle: "安全与上线注意事项",
    notes: {
      backendOnly:
        "1. `client_secret`、授权码换取 Token、Refresh Token 轮换、M2M 令牌获取与 `id_token` 验签必须全部在业务服务端（或 BFF）执行，禁止暴露在浏览器前端代码中。",
      verifyIdToken:
        "2. 换取 Token 后，必须通过 Discovery/JWKS 校验 `id_token` 的 RS256 签名、`iss`、`aud`、`exp` 与 `nonce`，并核对回调 `state` 与会话中保存值完全一致，再建立本地登录态。",
      useSub:
        "3. 业务系统应使用 `sub` 作为跨系统稳定用户主键；`email` 适合作为展示或辅助匹配字段，`name` 随时可修改，切勿作为唯一标识。",
      handleAccessDenied:
        "4. 请将 `access_denied`、`login_required`、`consent_required`、`invalid_request` 等回调错误（`prompt=none` 静默授权场景）作为正式业务分支处理，它们可能对应组织 MFA 策略未满足、账号不在访问范围内、单应用封禁或 `acr_values_not_satisfied`。",
      planForRevocation:
        "5. `access_token` 默认有效期 15 分钟（`expires_in: 900`），`refresh_token` 采用一次性原子轮换（重放同一旧令牌会触发全量吊销）。当管理员修改用户组、配置单应用拒绝 ACL 或强制下线会话时，旧令牌可能立即失效，请妥善处理 `401` 重登逻辑。",
    },
    pages: {
      go: {
        title: "Go 接入示例",
        desc: "适用于 Go 后端接入 OIDC 登录、PKCE、M2M 令牌与权限中心查询。",
      },
      csharp: {
        title: "C# 接入示例",
        desc: "适用于 ASP.NET Core / .NET 服务端应用处理 OIDC 回调、验签、M2M 与权限查询。",
      },
      php: {
        title: "PHP 接入示例",
        desc: "适用于 PHP 后端使用 cURL 完成授权码换取、JWKS 验签、M2M 与权限查询。",
      },
      java: {
        title: "Java 接入示例",
        desc: "适用于 Spring Boot / Servlet 后端使用 java.net.http 与 Nimbus JOSE+JWT 接入。",
      },
      nodejs: {
        title: "Node.js 接入示例",
        desc: "适用于 Express、NestJS 或原生 Node.js 18+ 服务端接入。",
      },
      python: {
        title: "Python 接入示例",
        desc: "适用于 Flask、Django、FastAPI 等 Python 服务端接入。",
      },
      ruby: {
        title: "Ruby 接入示例",
        desc: "适用于 Rails、Sinatra 或其他 Rack 服务端应用接入。",
      },
      rust: {
        title: "Rust 接入示例",
        desc: "适用于 Axum、Actix Web 等异步 Rust 服务接入。",
      },
    },
  },
};

export default zhCN;
