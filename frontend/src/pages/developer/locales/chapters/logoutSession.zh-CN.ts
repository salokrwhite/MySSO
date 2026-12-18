export const logoutSessionZh = {
  modelHeading: "退出入口选型：/oauth2/logout 与 /api/auth/logout",
  modelIntro:
    "MySSO 提供两类退出端点，分别面向「浏览器单点登出（OIDC End Session）」与「同站前端 AJAX 注销」。业务应用应根据是否需要清除其他已登录应用的会话以及是否需要浏览器重定向，选择正确的退出入口。",
  modelColEndpoint: "端点与方法",
  modelColMode: "调用方式与鉴权",
  modelColScope: "销毁范围与副作用",
  modelColScenario: "适用场景",
  modelRowOidcEndpoint: "GET / POST /oauth2/logout",
  modelRowOidcMode:
    "浏览器整页跳转（第三方站点必须使用 `GET`；`POST` 仅限同源页面提交），依赖当前浏览器 `mysso_session` Cookie 与可选的 `id_token_hint` / `client_id`。",
  modelRowOidcScope:
    "销毁当前 MySSO 浏览器会话、仅吊销第一方门户与发起退出的 `client_id` 对应的 Refresh Token（保留其他第三方应用的离线 Refresh Token），向同一会话下所有已授权且配置了 `frontchannel_logout_uri` 的应用并发触发隐藏 `iframe` 退出通知，并在完成后重定向至 `post_logout_redirect_uri`。",
  modelRowOidcScenario:
    "所有接入 MySSO 的第三方业务应用、组织工作台应用的标准单点退出（Single Logout）。",
  modelRowApiEndpoint: "POST /api/auth/logout",
  modelRowApiMode:
    "同站前端 `fetch` / XHR 请求（携带 `mysso_session` Cookie），返回 JSON 响应。",
  modelRowApiScope:
    "仅销毁当前 MySSO 浏览器会话；不渲染 Front-Channel Logout `iframe`，也不执行 `post_logout_redirect_uri` 跳转。",
  modelRowApiScenario:
    "仅适用于 MySSO 同站前端内部注销，不建议第三方业务应用作为单点退出入口。",
  modelSameOriginTitle: "第三方应用禁止跨站 POST /oauth2/logout",
  modelSameOriginDesc:
    "`POST /oauth2/logout` 强制执行严格同源校验（`Origin` 或 `Referer` 必须与 MySSO 的 `FrontendBase` 或 `PublicBase` 同源）。第三方应用跨站发起 `POST /oauth2/logout` 将直接收到 `403 Forbidden`，请一律通过浏览器重定向调用 `GET /oauth2/logout`。",

  matrixHeading: "/oauth2/logout 参数与免确认判定矩阵",
  matrixIntro:
    "为了防止恶意站点通过图片标签或隐藏跳转强迫用户退出（Logout CSRF），`GET /oauth2/logout` 在销毁会话前会校验 `id_token_hint` 或来源/授权条件；满足条件时直接完成退出，否则跳转至退出确认页（`{FrontendBase}/logout-complete?confirm_tx=...`）由用户主动确认。",
  matrixParamsSubHeading: "查询 / 表单参数说明",
  matrixParamColName: "参数名",
  matrixParamColRequired: "是否必填",
  matrixParamColDesc: "说明与约束",
  matrixParamRequiredNo: "可选（未过期时推荐）",
  matrixParamRequiredOptional: "可选",
  matrixParamIdTokenDesc:
    "登录或最近一次刷新颁发的 `id_token`。服务端校验 RS256 签名且严格校验 `exp`（默认 15 分钟有效期）。若传入已过期的 `id_token`，端点将直接返回 `400 {\"error\": \"invalid id_token_hint\"}`，不会降级至退出确认页！若同时传入 `client_id`，必须与令牌中的客户端标识一致，否则返回 `400`。",
  matrixParamClientIdDesc:
    "发起退出应用的 `Client ID`。当 `id_token` 已过期或未持久化时，可省略 `id_token_hint` 并仅传 `client_id`，使 MySSO 识别目标应用并安全回落到 `allow_get_session_logout` 免确认判定或退出确认页。若携带 `post_logout_redirect_uri` 但 `id_token_hint` 与 `client_id` 均未提供，接口返回 `400`；两者同时提供但归属不一致时同样返回 `400`。",
  matrixParamRedirectDesc:
    "退出完成后的浏览器回跳地址。精确匹配该应用已登记的 `post_logout_redirect_uris`；若该列表为空，则回退按 `redirect_uris` 校验。未传该参数但已识别目标应用时，默认跳转至第一个已登记的 `post_logout_redirect_uri`。",
  matrixParamStateDesc:
    "应用自定义防重放或上下文透传字符串，MySSO 在重定向回 `post_logout_redirect_uri` 时原样附带该参数。",

  matrixRulesSubHeading: "GET /oauth2/logout 判定矩阵",
  matrixColCase: "请求条件组合",
  matrixColResult: "执行结果",
  matrixColReason: "安全原因与实际行为说明",
  matrixRow1Case:
    "携带有效且未过期的 `id_token_hint`（RS256 验签通过、`exp` 未过期、若传 `client_id` 则匹配，且 `sub` 与当前浏览器会话用户一致）",
  matrixRow1Result: "直接登出（免确认）",
  matrixRow1Reason:
    "已通过签名令牌确认发起方与当前登录用户的绑定关系，直接销毁会话、触发 Front-Channel 通知并回跳 `post_logout_redirect_uri`。",
  matrixRow2Case:
    "携带 `id_token_hint`，但已过期（超过默认 15 分钟 `exp`）、签名无效、格式错误，或与传入的 `client_id` 冲突",
  matrixRow2Result: "返回 `400` 错误（不降级确认页）",
  matrixRow2Reason:
    "直接返回 `400 {\"error\": \"invalid id_token_hint\"}`，不会回落至退出确认页。超过 15 分钟未刷新的会话请勿携带过期 `id_token_hint`。",
  matrixRow3Case:
    "携带有效且未过期的 `id_token_hint`，但令牌 `sub` 与当前浏览器会话用户不匹配",
  matrixRow3Result: "静默跳过销毁并正常回跳",
  matrixRow3Reason:
    "不会返回 `400`，也不会跳转退出确认页；服务端保留当前浏览器用户的 `mysso_session` 不受影响，并按 `post_logout_redirect_uri`（附带 `state`）完成回跳，防止跨用户强制登出。",
  matrixRow4Case:
    "未携带 `id_token_hint`，当前存在有效浏览器会话，且同时满足：应用已开启 `allow_get_session_logout = true`、浏览器 `Referer` 源匹配应用已登记 URI 源、当前用户对该应用存在未撤销的有效授权（Consent）、且命中的应用唯一",
  matrixRow4Result: "直接登出（免确认）",
  matrixRow4Reason:
    "在未携带 `id_token_hint`（如省略过期令牌改传 `client_id` 或老旧应用）时提供的受控免确认兜底路径；要求来源、授权关系与应用归属均无歧义。",
  matrixRow5Case:
    "未携带 `id_token_hint`，当前存在有效浏览器会话，但上述免确认条件任一项不满足（如 `allow_get_session_logout = false`、缺失或不匹配的 `Referer`、Consent 已撤销、或多应用共享同一 Origin）",
  matrixRow5Result: "跳转退出确认页",
  matrixRow5Reason:
    "重定向至 `{FrontendBase}/logout-complete?confirm_tx=...`（`confirm_tx` 一次性有效，TTL 2 分钟），等待用户在 MySSO 页面显式点击确认后再执行登出。",
  matrixRow6Case:
    "`GET /oauth2/logout` 既未携带 `id_token_hint`，也没有有效的 `mysso_session` 浏览器会话 Cookie",
  matrixRow6Result: "返回 `405 Method Not Allowed`",
  matrixRow6Reason:
    "服务端无法基于会话或有效令牌执行无状态 `GET` 登出，直接返回 `405`。",

  matrixCodeTitle: "构造 GET /oauth2/logout 退出跳转地址（两种推荐方式）",
  matrixTipTitle: "重要提醒：处理 id_token_hint 15 分钟有效期，避免退出报 400",
  matrixTipDesc:
    "`/oauth2/logout` 会严格校验 `id_token_hint` 的 `exp`（默认 15 分钟），过期后将直接返回 `400 {\"error\": \"invalid id_token_hint\"}` 而非进入确认页。业务服务端应采取以下两种策略之一：（1）每次使用 Refresh Token 刷新时同步覆盖保存最新签发的 15 分钟 `id_token`，并在未过期时携带 `id_token_hint`；（2）若无法保证 `id_token` 仍在有效期内，直接省略 `id_token_hint` 并改传 `client_id`，以便平滑回落到 `allow_get_session_logout` 或退出确认页。",

  frontchannelHeading: "Front-Channel Logout 机制、桥接时序与接收端规范",
  frontchannelIntro:
    "在多应用单点登录体系中，仅跳转 `post_logout_redirect_uri` 只能通知发起退出的单个应用。MySSO 通过 OIDC Front-Channel Logout 机制，在前端桥接页（`{FrontendBase}/logout-complete?logout_tx=...`）中为同一浏览器会话下所有已授权应用加载隐藏 `iframe`，通知各应用同步清理各自的本地会话 Cookie。",
  frontchannelCompareBullets: [
    "`post_logout_redirect_uri`：单点退出全部完成后，浏览器顶层窗口最终跳转到的落地页（通常为发起退出的应用首页或登录页）。",
    "`frontchannel_logout_uri`：退出过程中由 MySSO 前端桥接页在隐藏 `iframe` 中并发加载的后台清理端点，用于让每个已登录应用销毁自身本地 Session。",
    "桥接事务与等待时序：确认页事务 `confirm_tx` 有效期为 2 分钟（一次性消费），退出桥接事务 `logout_tx` 有效期为 60 秒（一次性消费）。桥接页按无序映射并发渲染隐藏 `iframe`（均附带 `referrerPolicy=\"no-referrer\"`），并采用固定 `1200ms` 倒计时后跳转至 `post_logout_redirect_uri`。",
    "同源登记约束：在 `应用接入` 中配置 `frontchannel_logout_uri` 时，其 Origin（`scheme + host + port`）必须与该应用已登记的至少一个 `redirect_uri` 或 `post_logout_redirect_uri` 保持一致。",
    "通知请求格式：MySSO 向接收端发起 `GET <frontchannel_logout_uri>?iss=<Issuer>&client_id=<ClientID>`。注意 Discovery 元数据中 `frontchannel_logout_session_supported` 为 `false`，因此不会附带 `sid` 参数。",
  ],
  frontchannelChecklistSubHeading: "接收端实现必检项",
  frontchannelChecklist: [
    "参数校验：核对查询参数 `iss` 等于预期 MySSO Issuer，且 `client_id` 等于当前应用的 `Client ID`，防止误触发或非法调用。",
    "允许被 MySSO 前端域嵌入 `iframe`：严禁返回 `X-Frame-Options: DENY` 或 `SAMEORIGIN`；必须返回 `Content-Security-Policy: frame-ancestors 'self' <MySSO 前端 Origin>`。若 MySSO 前后端域名分离，此处必须填写渲染 `/logout-complete` 页面的前端 Origin（`FrontendBase`），而非后端 API Origin。",
    "跨站 Cookie 传递策略：隐藏 `iframe` 加载于 MySSO 前端域名之下，属于跨站上下文。若接收端依赖 Cookie 定位本地会话，相关 Cookie 必须设置 `SameSite=None; Secure`；若受限于浏览器第三方 Cookie 拦截策略，请结合短有效期 Access Token（15 分钟）+ Refresh Token 轮换或网关 ForwardAuth 兜底。",
    "轻量幂等且 1 秒内响应：由于桥接页仅等待固定 `1200ms` 便会执行顶层跳转，接收端不得在退出端点中执行耗时数据库或远程 RPC 操作；请快速清理本地会话并立即返回 `200 OK` 及 `Cache-Control: no-store`。",
  ],
  frontchannelCodeTitle: "Front-Channel Logout 通知请求与标准响应头示例",

  invalidationHeading: "服务端会话属性、销毁范围与强制下线机制",
  invalidationIntro:
    "MySSO 浏览器 SSO 会话通过 `mysso_session` Cookie 维持（`HttpOnly`、`SameSite=Lax`、HTTPS 下自动 `Secure`，为浏览器会话级 Cookie；服务端数据库会话默认有效期 24 小时，可在平台设置中配置 1–720 小时，并支持可选空闲超时与最大并发会话数限制）。不同退出与风控操作对会话和令牌的影响范围各不相同：",
  invalidationColTrigger: "触发场景",
  invalidationColActions: "服务端销毁与版本递增行为",
  invalidationColImpact: "对业务应用的影响",
  invalidationRow1Trigger: "用户主动单点退出（`/oauth2/logout`）",
  invalidationRow1Actions:
    "删除当前 MySSO 浏览器会话；仅吊销第一方门户与发起退出的 `client_id` 对应的 Refresh Token（保留其他第三方应用的离线 Refresh Token）；并发触发 Front-Channel Logout 通知。",
  invalidationRow1Impact:
    "浏览器无法静默续登；第一方门户及发起退出应用的 Refresh Token 无法续期；其他第三方应用的浏览器本地会话由 Front-Channel 清理，但其离线后台 Refresh Token 保持有效直至单独撤销或全局强制下线。",
  invalidationRow2Trigger: "单应用封禁 / 拒绝 ACL / 撤销 Consent",
  invalidationRow2Actions:
    "递增用户在该应用维度的 `access_version`；吊销该用户在此应用下的全部 Refresh Token。",
  invalidationRow2Impact:
    "该应用的 Refresh Token 立即失效；经由网关 ForwardAuth 或 `/api/gateway/introspect` 实时校验的 Access Token 立即返回失效（`active: false` / `401`）。",
  invalidationRow3Trigger: "管理员全局强制下线 / 禁用账号 / 重置凭证",
  invalidationRow3Actions:
    "删除用户全部 SSO 浏览器会话；吊销用户在全平台所有应用下的全部 Refresh Token；递增用户全局 `auth_version`。",
  invalidationRow3Impact:
    "全平台所有应用（含其他第三方离线刷新任务）均无法续期，已签发的 Access Token 在自省与网关校验中立刻失效，强制用户重新认证。",
  invalidationAdviceTitle: "为何必须采用「短 Access Token + 轮换刷新」或网关实时校验",
  invalidationAdviceDesc:
    "本地自建的长有效期 Session Cookie 无法自动感知 MySSO 侧的 `auth_version` / `access_version` 变更。推荐业务应用遵循默认 15 分钟 `access_token` 有效期并配合 Refresh Token 轮换，或在入口接入 MySSO 网关 ForwardAuth / `POST /api/gateway/introspect`，确保管理员强制下线与单应用封禁能够秒级生效。",
};
