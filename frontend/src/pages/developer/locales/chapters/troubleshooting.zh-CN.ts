export const troubleshootingZh = {
  rateLimitsHeading: "全量接口限流阈值与退避建议",
  rateLimitsIntro:
    "为保障认证与鉴权链路的稳定性并防止密钥暴力破解，MySSO 基于 `runtimekv`（默认进程内存，启用 Redis 后自动切换为分布式共享计数）对高频协议接口与认证失败行为执行分级限流。常规超限返回 HTTP `429 Too Many Requests`，但机密客户端密钥失败锁定返回 HTTP `401`。",
  rateColEndpoint: "接口或风控规则",
  rateColDimension: "限流维度",
  rateColLimit: "默认阈值",
  rateColBehavior: "超限行为",
  rateRow1Endpoint: "POST /oauth2/token",
  rateRow1Dimension: "按来源 IP；按 `(IP + client_id)`（针对已注册客户端）",
  rateRow1Limit: "单 IP `120 req/min`；单 `(IP + client_id)` `60 req/min`",
  rateRow1Behavior: "返回 HTTP `429` 并附带 `Retry-After`（秒）",
  rateRow2Endpoint: "POST /oauth2/revoke",
  rateRow2Dimension: "按来源 IP",
  rateRow2Limit: "`120 req/min`",
  rateRow2Behavior: "返回 HTTP `429`",
  rateRow3Endpoint: "POST /api/gateway/introspect",
  rateRow3Dimension: "按来源 IP",
  rateRow3Limit: "`240 req/min`",
  rateRow3Behavior: "返回 HTTP `429`",
  rateRow4Endpoint: "GET /api/app/permissions",
  rateRow4Dimension: "按来源 IP",
  rateRow4Limit: "`120 req/min`",
  rateRow4Behavior: "返回 HTTP `429`，同时附带 `Retry-After` 响应头与 JSON 字段 `retry_after_seconds`",
  rateRow5Endpoint: "GET /api/app/users/{userId}/permissions",
  rateRow5Dimension: "按来源 IP",
  rateRow5Limit: "`240 req/min`",
  rateRow5Behavior: "返回 HTTP `429`，同时附带 `Retry-After` 响应头与 JSON 字段 `retry_after_seconds`",
  rateRow6Endpoint: "网关校验非法 `X-Gateway-Secret`",
  rateRow6Dimension: "按 `(org + IP)`",
  rateRow6Limit: "`20 次错误/分钟`",
  rateRow6Behavior: "返回 HTTP `429`",
  rateRow7Endpoint: "网关密钥轮换（Gateway Secret Rotation）",
  rateRow7Dimension: "按 `(org, actor)`",
  rateRow7Limit: "`10 req / 10 min`",
  rateRow7Behavior: "返回 HTTP `429`",
  rateRow8Endpoint:
    "机密客户端认证失败锁定（`client_credentials`、`/oauth2/revoke`、`/api/gateway/introspect`、`/api/app/users/{userId}/permissions`）",
  rateRow8Dimension: "按 `(IP + client_id)` / `client_id` / `IP`（不作用于 `authorization_code` / `refresh_token`）",
  rateRow8Limit:
    "`15 分钟` 窗口内：单 `(IP + client_id)` 失败 `8` 次、单 `client_id` 失败 `16` 次、单 `IP` 失败 `40` 次",
  rateRow8Behavior: "临时锁定并返回 HTTP `401`（`{\"error\": \"invalid client credentials\"}`），而非 `429`",
  rateTipTitle: "退避与本地缓存最佳实践",
  rateTipDesc:
    "收到 `429` 时请严格遵循响应头 `Retry-After`（`/api/app/*` 同时返回 JSON 字段 `retry_after_seconds`）等待后重试，并叠加随机抖动避免惊群。若在 `client_credentials` / 自省接口持续收到 `401 invalid client credentials`，请先排查是否触发了 15 分钟密钥失败锁定。请在业务服务端本地缓存 M2M Access Token（按 `expires_in` 提前续期）与 JWKS 公钥集，切勿为每个用户请求重复调用 `/oauth2/token` 或 `/.well-known/jwks.json`。",

  formatsHeading: "错误响应格式差异：重定向与 JSON",
  formatsIntro:
    "MySSO 在浏览器授权端点与服务端 API 端点采用清晰的错误交付机制，业务服务端应分别在回调路由与 HTTP 客户端拦截器中统一处理：",
  formatsBullets: [
    "`GET /oauth2/authorize` 回调重定向错误（仅限 `prompt=none`）：仅当携带 `prompt=none` 且 `client_id` 与 `redirect_uri` 合法时，MySSO 会 302 跳转至 `redirect_uri?error=...&error_description=...&state=...`。常规交互式授权流程遇到错误（以及 `client_id` / `redirect_uri` 未登记的非法请求）时，会直接在 `{FrontendBase}/authorize` 页面展示错误，不执行开放重定向。",
    "所有后端接口 JSON 错误（`/oauth2/*` 与 `/api/*` 统一格式）：均只返回 `{\"error\": \"...\"}` 单字段结构（不返回 `error_description` 字段）并配合标准 HTTP 状态码（`400` / `401` / `403` / `404` / `405` / `429` / `503`）；其中 `/api/app/*` 触发 `429` 时会额外附带 `retry_after_seconds`。",
  ],
  formatsRedirectCodeTitle: "1. prompt=none 静默授权回调重定向错误示例",
  formatsJsonCodeTitle: "2. /oauth2/* 与 /api/* 统一 JSON 错误响应示例（仅含 error 字段）",

  codesHeading: "常见错误码与排查指南",
  codesIntro:
    "下表汇总了 OIDC 授权登录、令牌换取与轮换、M2M OpenAPI、单点退出、网关 ForwardAuth 以及权限中心接口中最常见的 16 类真实后端错误与状态码。",
  codesColCode: "真实错误文案 / 状态码",
  codesColDelivery: "响应方式",
  codesColCause: "常见根因",
  codesColFix: "排查与修复方案",
  codesDelivery401Basic: "JSON (`401` + `WWW-Authenticate: Basic`)",
  codesDelivery400: "JSON (`400`)",
  codesDelivery400OrPromptNone: "JSON (`400`) / `prompt=none` 重定向",
  codesDeliveryPromptNoneOr400: "`prompt=none` 重定向 / JSON (`400`)",
  codesDeliveryPromptNone: "`prompt=none` 重定向",
  codesDeliveryLogout: "JSON (`400`) / HTTP `403` / `405`",
  codesDeliveryGateway: "HTTP `503` / `401` / `400` / `403` / `404`",
  codesDelivery401Or404: "HTTP `401` / `404`",
  codesDelivery403Or401: "HTTP `403` / `401`",
  codesDelivery429: "HTTP `429`",
  codesDelivery503: "JSON (`503`)",

  codesRow1Cause:
    "在 `client_credentials`、`/oauth2/revoke`、`/api/gateway/introspect` 或 `/api/app/users/{userId}/permissions` 调用时，`client_secret` 错误、触发 15 分钟失败锁定（8/16/40 次），或应用未过审/已禁用。",
  codesRow1Fix:
    "核对应用状态为 `approved`；确认后端同步了轮换后的最新 `client_secret`，并排查是否有配置了旧密钥的异常实例反复重试触发 15 分钟 `401` 锁定。",
  codesRow2Cause:
    "在 `authorization_code` 或 `refresh_token` 链路中，目标应用状态非 `approved`（处于 `pending_review`、`disabled` 或 `rejected`）。",
  codesRow2Fix:
    "前往 `应用接入` 查看应用当前审核状态与驳回原因；若因修改敏感配置回退审核，请等待平台管理员重新审批通过。",
  codesRow3Cause:
    "授权码非法、已过期（默认 5 分钟）、被重复消费、`redirect_uri` 与授权阶段不一致，或 PKCE `code_verifier` 校验失败。",
  codesRow3Fix:
    "确保每个授权码仅换取一次、与授权阶段 `redirect_uri` 逐字符一致，并在服务端正确保存和回传对应的 `code_verifier`。",
  codesRow4Cause:
    "已轮换过的旧 Refresh Token 被重放（`refresh token reuse detected`，触发全量吊销），或因组织策略/ACL/`AccessEpoch` 变更被吊销，或已自然过期。",
  codesRow4Fix:
    "客户端对同一用户的刷新请求加分布式锁/单飞（single-flight）并原子落盘新 Refresh Token；触发吊销或过期后引导用户重新登录。",
  codesRow5Cause:
    "请求的 Scope 未在应用配置中启用，或 M2M 请求的 Scope 超出 `app.scopes ∩ apiResource.scopes` 交集。",
  codesRow5Fix:
    "在 `应用接入` 与目标 API Resource 核对交集 Scope，并按最小权限传入所需 `scope` 参数。",
  codesRow6Cause:
    "请求的 `grant_type`（`authorization_code`、`refresh_token` 或 `client_credentials`）未在应用的 `grant_types` 中启用（仅返回 `400`，不返回 `403`）。",
  codesRow6Fix:
    "前往 `应用接入` → 目标应用编辑页开启对应 `grant_type`（注意：已通过应用修改 `grant_types` 会触发重新审核并吊销旧令牌）。",
  codesRow7Cause:
    "M2M 请求携带的 `audience` 不在应用的 `allowed_audiences` 列表中，或目标 API Resource 已被禁用。",
  codesRow7Fix:
    "确认目标 API Resource 处于启用状态，并在 `应用接入` 中将其唯一标识加入该应用的 `allowed_audiences`。",
  codesRow8Cause:
    "所属组织停用、成员非活跃、未满足组织 `require_mfa` 策略、命中单用户 `Deny` ACL 或历史封禁，或不在应用 `access_scope` / `自定义用户组` 范围内。",
  codesRow8Fix:
    "按五层访问裁决顺序依次核查 `组织设置`、`成员与邀请`、`应用接入`（`用户访问控制` 与 `access_scope`）及 `自定义用户组`。注意：OIDC 运行时拒绝事件记录在「平台审计日志」（仅平台管理员可见），组织 `操作与访问日志` 仅记录管理操作。",
  codesRow9Cause:
    "静默探测携带 `prompt=none` 时，当前浏览器无有效会话、超过 `max_age` 限制（`login_required`）或尚未完成用户授权同意（`consent_required`）。MySSO 不会返回 `interaction_required`。",
  codesRow9Fix:
    "此为正常静默探测结果，前端捕获后去掉 `prompt=none` 引导用户执行常规交互式授权登录或授权同意。",
  codesRow10Cause:
    "未满足 `acr_values`（`acr_values_not_satisfied`）、授权码登录缺失 `openid`、`max_age` 非法、`prompt` 组合非法，或 `redirect_uri` 未在应用登记（未登记时直接在 `{FrontendBase}/authorize` 报错，不重定向）。",
  codesRow10Fix:
    "核对授权请求参数构造逻辑，并确认 `redirect_uri` 与 `应用接入` 中的登记值逐字符一致（含协议、端口与末尾斜杠）。",
  codesRow11Cause:
    "`/oauth2/logout` 报 `400 invalid id_token_hint`（传入超过 15 分钟过期的 `id_token_hint`、签名无效、`client_id` 冲突，或携带 `post_logout_redirect_uri` 但两者皆缺）；跨站 `POST /oauth2/logout` 报 `403`；无有效会话 Cookie 且无 `id_token_hint` 的 `GET /oauth2/logout` 报 `405`。",
  codesRow11Fix:
    "第三方应用一律使用 `GET /oauth2/logout`；刷新令牌时同步更新 `id_token`，或省略过期 `id_token_hint` 改传 `client_id`；未登录状态下无需再发起退出跳转。",
  codesRow12Cause:
    "网关校验错误：`503` 未配置 `X-Gateway-Secret`；`401` 密钥错误、令牌无效/吊销或组织 `require_mfa` 未满足；`400` 缺失 `X-Original-URI`/`X-Forwarded-Uri`；`403` 命中 `default_deny`、缺失 `required_app_permissions`/Claims/Scope 或 `malformed request path`；`404` `organization not found or disabled`。",
  codesRow12Fix:
    "在 `网关策略` 核对 `X-Gateway-Secret`、`proxy_mode`、路径前缀与权限/Claims 规则，确认组织启用且反代转发规范化 URI；结合反向代理访问日志定位状态码（网关校验不写入审计日志）。",
  codesRow13Cause:
    "`/oauth2/userinfo` 使用 M2M 令牌或无效用户令牌调用返回 `401`；使用非 `GET` HTTP 方法调用返回 `404`。",
  codesRow13Fix:
    "`/oauth2/userinfo` 仅支持用户级 Access Token 且仅接受 `GET` 请求；M2M 场景请勿调用 UserInfo。",
  codesRow14Cause:
    "使用 M2M 令牌调用用户视角接口 `GET /api/app/permissions`：平台级 M2M 令牌返回 `403`，面向组织 API Resource 的组织 M2M 令牌返回 `401`。",
  codesRow14Fix:
    "M2M 服务端查询指定用户权限时，请改用 `GET /api/app/users/{userId}/permissions`。",
  codesRow15Cause:
    "触发 `/oauth2/token`、`/api/app/*`、网关非法密钥或网关密钥轮换等频率限制（注意：机密客户端 `client_secret` 失败锁定返回 `401` 而非 `429`）。",
  codesRow15Fix:
    "严格遵循 `Retry-After`（以及 `/api/app/*` 的 `retry_after_seconds`）退避重试，检查是否已本地缓存 M2M 令牌与 JWKS 公钥集。",
  codesRow16Cause: "目标 MySSO 后端实例尚未完成首次安装向导初始化。",
  codesRow16Fix: "确认请求指向正确的 MySSO 环境域名，或联系运维完成安装初始化。",

  checklistHeading: "上线前全链路检查清单",
  checklistIntro:
    "在将业务应用切换至生产流量前，请逐项核对以下 10 项关键验收标准，避免上线后出现回调失败、退出 400、并发刷新互踢、M2M 报错或审核回退导致的业务中断。",
  checklistColCategory: "检查领域",
  checklistColItem: "检查项",
  checklistColCriteria: "生产验收标准",
  checklistRow1Cat: "回调与退出地址",
  checklistRow1Item: "HTTPS 精确登记与顺序稳定",
  checklistRow1Criteria:
    "已在 `应用接入` 登记生产 HTTPS 精确 `redirect_uri`、`post_logout_redirect_uri` 与 `frontchannel_logout_uri`，清理 `localhost`/测试地址，并保持已过审应用的 URI 数组顺序稳定（重排顺序也会触发重新审核与吊销）。",
  checklistRow2Cat: "防重放与防劫持",
  checklistRow2Item: "`state`、`nonce` 与 PKCE `S256`",
  checklistRow2Criteria:
    "每次登录请求独立随机生成 `state`、`nonce` 与 PKCE `code_verifier`/`code_challenge`（`S256`），回调时严格比对并与当前会话绑定。",
  checklistRow3Cat: "令牌验签与轮换",
  checklistRow3Item: "JWKS 动态验签与平滑切钥",
  checklistRow3Criteria:
    "通过 Discovery/JWKS 校验 `id_token` 的 RS256 签名、`iss`、`aud`、`exp`、`nonce`，且支持按 `kid` 自动拉取刷新 JWKS（兼容 `OIDC_ADDITIONAL_VERIFY_KEY_IDS` 无停机轮换）。",
  checklistRow4Cat: "用户主键设计",
  checklistRow4Item: "使用 `sub` 作为唯一标识",
  checklistRow4Criteria:
    "本地账号表以 `sub` 作为跨系统稳定主键；不以可变更的 `email` 或 `name` 作为唯一键。",
  checklistRow5Cat: "密钥托管与 M2M",
  checklistRow5Item: "`client_secret` 托管、轮换与显式 `scope`",
  checklistRow5Criteria:
    "`client_secret` 仅存放于后端 KMS / 密钥管理服务，已完成轮换发布演练（注意轮换会使在线 Access Token 失效）；M2M `client_credentials` 请求按最小权限显式指定所需 `scope` 并缓存令牌。",
  checklistRow6Cat: "刷新并发控制",
  checklistRow6Item: "Refresh Token 原子轮换防并发重放",
  checklistRow6Criteria:
    "已安全持久化每次轮换返回的新 `refresh_token`（并同步更新最新 `id_token`），并在业务端对同一用户的并发刷新加锁（single-flight），避免误触发重放全量吊销。",
  checklistRow7Cat: "单点登出验证",
  checklistRow7Item: "15m `id_token_hint` 处理与 Front-Channel",
  checklistRow7Criteria:
    "已妥善处理 `id_token_hint` 15 分钟有效期（仅在未过期时传入最新 `id_token`，否则省略并改传 `client_id` 避免报 `400 invalid id_token_hint`）；Front-Channel 接收端正确返回指向 MySSO 前端 Origin 的 `CSP frame-ancestors`、无 `X-Frame-Options` 冲突，并在 1 秒内轻量响应。",
  checklistRow8Cat: "网关鉴权联调",
  checklistRow8Item: "ForwardAuth、`email_verified` 与截断回查",
  checklistRow8Criteria:
    "`proxy_mode` 与 Nginx / Traefik / Caddy 匹配，`X-Gateway-Secret` 已安全托管，涉及邮箱信任或受控路由的网关 Claims 策略已校验 `email_verified=true`，并实现 `X-MySSO-App-Permissions-Truncated` 截断回查逻辑。",
  checklistRow9Cat: "异常分支覆盖",
  checklistRow9Item: "全量错误与吊销场景回归",
  checklistRow9Criteria:
    "已实测 `access_denied`、`login_required`、`401` 令牌吊销重登以及 `429` `Retry-After` 退避处理，客户端按单字段 `{\"error\": \"...\"}` 解析且无白屏或死循环跳转。",
  checklistRow10Cat: "审核与变更规范",
  checklistRow10Item: "应用过审与敏感/URI 顺序变更管控",
  checklistRow10Criteria:
    "目标应用状态为 `approved`，团队全员已知晓修改敏感配置（含重排 `redirect_uris`/`post_logout_redirect_uris` 顺序或开启 `allow_get_session_logout`）会回退 `pending_review` 并全量吊销令牌，收紧 `access_scope`/修改分组也会吊销令牌，变更均纳入维护窗口审批。",
  checklistTipTitle: "灰度发布与日志观测边界",
  checklistTipDesc:
    "预发验收与生产灰度期间，请分渠道观测：组织 `操作与访问日志` 核对管理配置变更，平台审计日志（需平台管理员协作）核对 OIDC 授权/换票/刷新记录，反向代理与业务服务访问日志监控网关校验及 API 的 `401`/`403`/`429` 状态码尖峰，确认稳定后再全量切流。",
};
