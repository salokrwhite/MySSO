export const quickstartZh = {
  overview: {
    heading: "产品能力与接入模式",
    paragraphs: [
      "MySSO 是面向组织与企业应用构建的统一身份认证与访问控制平台，原生支持标准 OIDC / OAuth 2.0 登录、OpenAPI M2M 服务间授权、反向代理 `ForwardAuth` 网关鉴权以及细粒度应用权限中心（App RBAC）。",
      "在开始接入前，请根据业务系统的部署形态与调用链路选择对应的集成模式：",
    ],
    modeCols: {
      mode: "接入模式",
      protocol: "核心协议 / 机制",
      scenario: "典型适用场景",
      chapter: "推荐阅读章节",
    },
    modes: {
      webBff: {
        mode: "Web / BFF 用户登录",
        protocol: "`Authorization Code + PKCE (S256)`",
        scenario: "传统服务端渲染 Web 应用，以及前后端分离 SPA（通过自有 BFF 后端托管 `client_secret` 与会话）",
        chapter: "授权与令牌 / 语言示例",
      },
      m2m: {
        mode: "服务间调用 / OpenAPI",
        protocol: "`Client Credentials`（M2M）",
        scenario: "无终端用户上下文的后台定时任务、微服务间 API 调用、第三方 OpenAPI 客户端",
        chapter: "OpenAPI 与 M2M",
      },
      gateway: {
        mode: "反向代理统一鉴权",
        protocol: "`ForwardAuth` 网关鉴权",
        scenario: "Nginx / Traefik / Caddy 在流量入口统一验签、校验策略并注入 `X-MySSO-*` 身份与权限头",
        chapter: "网关鉴权（ForwardAuth）",
      },
      appPermissions: {
        mode: "细粒度应用权限",
        protocol: "App Permission Center",
        scenario: "业务系统将菜单、按钮、API 权限树托管到 MySSO，在运行时实时查询用户生效权限",
        chapter: "应用权限中心",
      },
    },
    spaWarningTitle: "纯浏览器端 SPA 不能直接调用 `/oauth2/token`",
    spaWarningDesc:
      "MySSO 中所有第三方应用均为机密客户端（Confidential Client），换取与刷新令牌均要求校验 `client_secret`，且后端未对第三方浏览器源开放 `/oauth2/token` 的跨域（CORS）访问。前后端分离 SPA 必须通过自有 BFF 后端保管密钥并完成令牌交换，浏览器仅与 BFF 维护应用会话。",
  },
  prerequisites: {
    heading: "前置准备与最短接入步骤",
    prereqSubHeading: "前置条件",
    prereqItems: [
      "已获得所属组织管理员或应用创建权限，可进入组织工作台的 `应用接入` 模块创建与配置应用。",
      "业务服务端已准备好精确的回调地址：生产环境必须使用 `https://`，本地开发调试可使用 `http://localhost` 或 `http://127.0.0.1`。",
      "业务服务端具备安全配置存储与会话存储能力，用于持久化保管 `client_secret` 以及登录态临时参数（`state`、`nonce`、`code_verifier`）。",
    ],
    stepsSubHeading: "7 步完成 OIDC 登录接入",
    steps: [
      "在组织工作台进入 `应用接入`，新建应用并启用 `authorization_code` 授权类型（需要长会话静默续期时同步启用 `refresh_token`）。",
      "创建完成后立即记录 `client_id` 与 `client_secret`（明文 `client_secret` 仅在创建或重置时展示一次，请妥善存入服务端密钥管理）。",
      "配置精确匹配的 `redirect_uri` 并勾选业务所需的 `scope`（OIDC 登录必含 `openid`）；若组织开启了应用审核，需等待管理员审批通过。",
      "发起登录时，业务服务端生成高熵随机 `state`、`nonce` 与 PKCE `code_verifier`（43–128 字符），计算 `S256` 模式的 `code_challenge`，将三者绑定至服务端会话后把浏览器重定向至 `/oauth2/authorize`。",
      "回调地址收到 `code` 与 `state` 后，先校验 `state` 与会话值完全一致，再由服务端携带 `code`、`redirect_uri`、`code_verifier` 及客户端凭据调用 `POST /oauth2/token` 换取令牌。",
      "从 `/.well-known/jwks.json` 获取 RS256 公钥校验 `id_token` 签名及 `iss`、`aud`、`exp`、`nonce` 声明，并以 `sub` 作为业务系统唯一用户标识建立本地会话。",
      "按需使用 `access_token` 调用 `GET /oauth2/userinfo` 获取扩展资料，并在登出时联动 `GET / POST /oauth2/logout`（浏览器单点退出）与 `POST /oauth2/revoke`（后端撤销 `refresh_token`）。",
    ],
    secretRulesSubHeading: "Client Secret 创建与轮换规则",
    secretRulesItems: [
      "首次创建应用时生成的明文密钥（格式 `sec_<32hex>`）仅展示一次，后端以哈希持久化存储，请立即写入服务端安全配置。",
      "轮换（重置）`client_secret` 仅在应用审核状态为 `approved` 时允许执行。",
      "轮换后旧密钥立即失效，同时后端递增应用的 `AccessEpoch`（`app_epoch`），使已签发的 M2M 令牌与用户 `access_token` 在网关鉴权与自省校验中立即失效；既有 `refresh_token` 不会被同步撤销。",
    ],
    orgLoginSubHeading: "组织专属登录入口",
    orgLoginItems: [
      "`/login?tab=org`：组织标识（slug）登录入口，支持密码或邮箱魔法链接登录。",
      "`/login?tab=org_email`：已验证企业邮箱域名登录入口，按邮箱域名自动识别所属组织。",
      "`/login?org=<org_id_or_slug>`：登录完成后自动将活动上下文切换至指定组织。",
    ],
  },
  endpoints: {
    heading: "核心端点与 Discovery 能力",
    intro:
      "以下端点基于当前 MySSO 后端服务地址自动生成。支持 OIDC 自动发现的客户端可直接配置 Discovery 地址完成初始化。",
    tableCols: {
      name: "端点名称",
      method: "方法",
      url: "完整地址",
      usage: "用途说明",
    },
    rows: {
      issuer: {
        name: "Issuer",
        usage: "OIDC 签发者标识，必须与 `id_token` 及 `access_token` 中的 `iss` 声明精确一致。",
      },
      discovery: {
        name: "OIDC Discovery",
        usage: "返回标准 OIDC 发现文档，包含端点地址、支持算法、授权类型与当前启用的 Scope。",
      },
      jwks: {
        name: "JWKS 公钥集",
        usage: "提供用于 RS256 令牌验签的 JWK 公钥列表，支持按 `kid` 匹配轮换密钥。",
      },
      authorize: {
        name: "授权端点",
        usage: "浏览器发起 OIDC 授权码登录、静默检查（`prompt=none`）与授权同意流程。",
      },
      token: {
        name: "令牌端点",
        usage: "服务端换取 `authorization_code`、轮换 `refresh_token` 或签发 M2M `client_credentials` 令牌。",
      },
      userInfo: {
        name: "用户信息端点",
        usage: "携带终端用户 `access_token` 实时查询用户基础资料与组织声明。",
      },
      revoke: {
        name: "令牌撤销端点",
        usage: "遵循 RFC 7009 主动撤销 `refresh_token`（仅作用于 Refresh Token，不撤销无状态 `access_token`）。",
      },
      browserLogout: {
        name: "浏览器单点登出",
        usage: "清理 MySSO 浏览器会话并按需重定向回已登记的 `post_logout_redirect_uri`（支持 GET 与 POST）。",
      },
      apiLogout: {
        name: "会话登出 API",
        usage: "MySSO 前端会话态主动登出接口（依赖同源会话 Cookie）。",
      },
      introspect: {
        name: "令牌状态自省",
        usage: "机密客户端实时校验本客户端签发的平台级 `access_token` 有效性、版本号（`ver`/`app_ver`/`app_epoch`）与封禁状态。",
      },
      platformGatewayVerify: {
        name: "平台级网关鉴权",
        usage: "供 Nginx / Traefik / Caddy `ForwardAuth` 调用的平台级统一鉴权入口（支持 GET 与 POST）。",
      },
      platformGatewayProtected: {
        name: "网关保护测试端点",
        usage: "内置 `gateway.read` Scope 鉴权测试端点，校验通过返回 `200 {\"message\": \"protected resource granted\", \"claims\": ...}`。",
      },
      orgGatewayVerify: {
        name: "组织级网关鉴权",
        usage: "绑定指定 `{orgId}` 组织上下文与 `网关策略` 规则的 `ForwardAuth` 鉴权入口（支持 GET 与 POST）。",
      },
      orgGatewaySimulate: {
        name: "组织网关策略模拟",
        usage: "对指定 `{orgId}` 的组织网关策略执行 Dry-Run 匹配与放行/拒绝模拟调试。",
      },
      publicScopes: {
        name: "公开 Scope 清单",
        usage: "查询当前系统已启用的公开 OIDC Scope 定义列表。",
      },
      appPermissions: {
        name: "用户应用权限查询",
        usage: "携带终端用户 `access_token` 获取当前用户在所属应用下生效的权限编码集合。",
      },
      appM2MPermissions: {
        name: "M2M 用户权限查询",
        usage: "携带 M2M `client_credentials` 令牌按 `{userId}` 服务端代查指定用户的应用生效权限。",
      },
    },
    discoverySubHeading: "Discovery 元数据示例（`GET /.well-known/openid-configuration`）",
    discoveryDesc:
      "以下示例展示当前环境返回的真实能力声明，其中 `scopes_supported` 会根据系统当前启用的 Scope 配置动态生成：",
    discoveryCodeTitle: "GET /.well-known/openid-configuration 响应示例",
    discoveryInfoTitle: "关于 Discovery 字段的两点说明",
    discoveryInfoDesc:
      "`/.well-known/openid-configuration` 当前不广播 `introspection_endpoint`，调用令牌自省请直接配置 `/api/gateway/introspect`。此外，`claims_supported` 列出的是 17 个静态基础声明；当应用获授 `org`、`groups` 或 `roles` Scope 且用户处于组织上下文时，MySSO 会动态补充 `org_*` 组织声明。",
  },
  redirectRules: {
    heading: "回调地址校验与第三方系统模板",
    rulesSubHeading: "`redirect_uri` 后端校验规则",
    rulesIntro:
      "为防止开放重定向与授权码劫持，MySSO 对应用配置及每次授权/换票请求中的 `redirect_uri` 执行以下强制校验：",
    rules: [
      "精确字符串匹配：请求中的 `redirect_uri` 必须与 `应用接入` 中登记的地址逐字符完全一致，包括协议（scheme）、主机（host）、端口（port）、路径（path）和查询参数（query），不支持任何通配符。",
      "仅允许 `http://` 与 `https://` 协议：后端拒绝自定义协议（如 `myapp://callback`）以及 `javascript:`、`data:` 等非 HTTP(S) Scheme。",
      "禁止包含用户信息（userinfo）：不允许在 URL 中携带 `user:pass@` 凭据段。",
      "禁止包含片段标识符（fragment）：回调地址中不允许包含 `#` 锚点部分。",
    ],
    templatesSubHeading: "常见第三方系统 OIDC 接入模板",
    templatesIntro:
      "若需将开源系统或商用 SaaS 接入 MySSO，可参照下表快速填写关键参数（端点前缀请使用上方本环境的 Issuer 地址）：",
    templateCols: {
      system: "目标系统",
      endpoints: "端点配置方式",
      scopes: "推荐 Scope",
      userKey: "唯一用户字段",
      authMethod: "客户端认证方式",
      notes: "关键配置提示",
    },
    templates: {
      gitlab: {
        system: "GitLab",
        endpoints: "Discovery：`/.well-known/openid-configuration`",
        notes: "在 `omniauth_providers` 中开启 `discovery: true` 与 `pkce: true`，将 `uid_field` 设为 `sub`。",
      },
      gitea: {
        system: "Gitea / Forgejo",
        endpoints: "Discovery：`/.well-known/openid-configuration`",
        notes: "在认证源选择 `OAuth2` → `OpenID Connect`，直接填写 Auto Discovery URL。",
      },
      grafana: {
        system: "Grafana",
        endpoints: "Authorize `/oauth2/authorize`、Token `/oauth2/token`、UserInfo `/oauth2/userinfo`",
        notes: "在 `auth.generic_oauth` 中启用 `use_pkce = true`，如需映射角色可额外申请 `roles` 并读取 `org_roles`。",
      },
      wordpress: {
        system: "WordPress（OIDC Client 插件）",
        endpoints: "手动填写 Authorize、Token、UserInfo 三个端点",
        notes: "将插件的 `Identity Key` 固定为 `sub`，关闭仅按昵称或邮箱自动合并本地账号的高危选项。",
      },
      discuz: {
        system: "Discuz! / 通用 PHP 论坛插件",
        endpoints: "手动填写 Authorize、Token、UserInfo 三个端点",
        notes: "确保插件生成的回调地址（含 query 参数）与 `应用接入` 登记值完全一致。",
      },
      discourse: {
        system: "Discourse（`discourse-openid-connect`）",
        endpoints: "Discovery：`/.well-known/openid-configuration`",
        notes: "配置 `openid_connect_discovery_document`，并按需启用 `openid_connect_authorize_scope`。",
      },
      nextcloud: {
        system: "Nextcloud（`user_oidc`）",
        endpoints: "Discovery：`/.well-known/openid-configuration`",
        notes: "将 `Unique user identifier` 设为 `sub`；如需按组授权可增加 `groups` Scope 并映射 `org_groups`。",
      },
      outline: {
        system: "Outline",
        endpoints: "Authorize `/oauth2/authorize`、Token `/oauth2/token`、UserInfo `/oauth2/userinfo`",
        notes: "设置 `OIDC_SCOPES=\"openid profile email\"` 与 `OIDC_DISPLAY_NAME=MySSO`，回调地址登记为 `/auth/oidc.callback`。",
      },
      generic: {
        system: "通用 OIDC 客户端 / 自研后端",
        endpoints: "优先配置 Issuer 或 Discovery URL",
        notes: "推荐始终开启 PKCE `S256`、`state` 与 `nonce` 校验，优先使用 `client_secret_basic`。",
      },
    },
    subWarningTitle: "切勿使用 `name` 作为唯一用户主键",
    subWarningDesc:
      "用户的显示名称（`name`）与邮箱（`email`）均可能变更，不能作为跨系统唯一关联键。第三方模板与自研系统均必须以不可变的 `sub` 作为用户主键。",
  },
};
