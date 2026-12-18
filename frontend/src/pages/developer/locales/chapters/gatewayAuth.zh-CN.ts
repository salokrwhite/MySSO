export const gatewayAuthZh = {
  overview: {
    heading: "架构原理与平台级 / 组织级入口",
    p1: "ForwardAuth（外部鉴权子请求）将 JWT 签名与过期校验、实时会话撤销检查（校验 `ver` / `app_ver` 对应的 `auth_version`、`access_version` 与 `app_epoch`）、路由级访问策略裁决以及应用权限中心校验全部下沉到反向代理层由 MySSO 统一完成。",
    p2: "鉴权通过后，MySSO 通过 `X-MySSO-*` 响应头将可信身份上下文与权限信息回传给网关，网关再透传至上游业务服务。上游服务无需重复集成 OIDC SDK 或维护 JWKS 缓存，只需隔离直连入口并信任网关注入的请求头即可。",
    colLevel: "鉴权级别",
    colEndpoint: "校验端点",
    colScope: "策略范围与角色响应头差异",
    rowPlatformLevel: "平台级校验",
    rowPlatformDesc:
      "匹配平台级网关策略，校验通过后通过 `X-MySSO-Role` 输出用户的平台角色（如 `user`、`admin`）。",
    rowOrgLevel: "组织级校验（推荐）",
    rowOrgDesc:
      "匹配当前组织 `网关策略` 下配置的路由策略，同步校验用户在目标组织中的成员身份与上下文，并通过 `X-MySSO-Platform-Role` 与 `X-MySSO-Org-Roles` 分别输出平台角色与组织 RBAC 角色。",
    secretWarningTitle: "X-Gateway-Secret 故障关闭（Fail-Closed）机制",
    secretWarningDesc:
      "请在 `网关策略` -> `网关策略与安全配置` 中生成并定期轮换网关共享密钥（格式为 `gws_<base64url>`）。校验接口严格遵循故障关闭原则：若尚未配置网关密钥，接口直接返回 `503 Service Unavailable`；若请求缺失或携带错误 `X-Gateway-Secret`，接口返回 `401 Unauthorized`，并触发单组织 + 来源 IP 维度每分钟 20 次失败限流（超出返回 `429 Too Many Requests`）。",
  },
  proxyMode: {
    heading: "proxy_mode 与代理请求头规范",
    p1: "不同反向代理转发原始 URI 与方法时使用的请求头名称不同。请在 `网关策略` -> `网关策略与安全配置` 中将 `proxy_mode` 切换为与当前网关匹配的模式。",
    colMode: "proxy_mode 取值",
    colUriHeader: "原始路径头（必填）",
    colMethodHeader: "原始方法头（可选）",
    colProxies: "适用网关",
    rowNginxMode: "nginx（默认）",
    rowNginxUri: "`X-Original-URI`（缺失返回 `400`）",
    rowNginxMethod: "`X-Original-Method`（省略时回退为当前子请求方法）",
    rowNginxProxies: "Nginx `auth_request`、OpenResty、APISIX、Apache httpd（`mod_lua`）",
    rowTraefikMode: "traefik_caddy",
    rowTraefikUri: "`X-Forwarded-Uri`（缺失返回 `400`）",
    rowTraefikMethod: "`X-Forwarded-Method`（省略时回退为当前子请求方法）",
    rowTraefikProxies: "Traefik `ForwardAuth`、Caddy `forward_auth`、Envoy",
    headersTitle: "校验子请求头规范",
    colHeader: "请求头名称",
    colRequired: "是否必填",
    colDesc: "用途与校验说明",
    requiredYes: "必填",
    requiredByMode: "按模式必填",
    requiredOptional: "可选",
    hSecretDesc:
      "反向代理与 MySSO 之间的共享密钥（`gws_<base64url>`），用于防止公网绕过网关直接探测鉴权接口。",
    hAuthDesc:
      "携带客户端传入的 `Bearer <access_token>`，支持用户态 Access Token 与 M2M `client_credentials` 令牌。",
    hUriDesc:
      "客户端原始请求 URI（例如 `/api/orders/export?page=1`）。MySSO 会自动剥离 Query String，仅使用 Path 部分执行路由匹配；缺失时返回 `400 Bad Request`。",
    hMethodDesc:
      "客户端原始 HTTP 方法（如 `GET`、`POST`、`PUT`、`DELETE`）。若未传入，则默认按当前发往校验接口的 HTTP 方法处理。",
    hostInfoTitle: "路由匹配不读取 X-Forwarded-Host",
    hostInfoDesc:
      "MySSO 校验端点不会读取 `X-Forwarded-Host`，所有策略仅基于剥离查询参数后的请求路径（Path）与 HTTP 方法进行匹配。若同一网关代理多个域名，建议通过不同的组织校验端点或统一路径前缀隔离策略。",
  },
  configs: {
    heading: "主流网关接入配置示例",
    p1: "以下示例均以组织级校验入口为例，部署前请将 `{orgId}` 替换为当前组织 ID，并将 `gws_replace_with_your_secret` 替换为 `网关策略` -> `网关策略与安全配置` 中生成的真实密钥。",
    nginxTitle: "Nginx（auth_request）配置示例",
    nginxNote:
      "使用默认 `proxy_mode = nginx`。务必设置 `proxy_pass_request_body off` 与 `Content-Length \"\"`，并通过 `auth_request_set` 将全部 `X-MySSO-*` 响应头透传给上游服务。",
    nginxCodeTitle: "nginx.conf（auth_request）",
    traefikTitle: "Traefik（ForwardAuth YAML）配置示例",
    traefikNote:
      "使用 Traefik 前请先在 `网关策略` -> `网关策略与安全配置` 中将 `proxy_mode` 切换为 `traefik_caddy`。务必设置 `trustForwardHeader: false` 且不要将 `X-Gateway-Secret` 列入 `authRequestHeaders`（避免信任客户端伪造的 `X-Gateway-Secret`），而是通过前置 `headers` 中间件的 `customRequestHeaders` 注入密钥再链式调用 `forwardAuth`。",
    traefikCodeTitle: "dynamic-mysso-auth.yaml",
    caddyTitle: "Caddy（forward_auth Caddyfile）配置示例",
    caddyNote:
      "使用 Caddy 前请先将 `proxy_mode` 切换为 `traefik_caddy`。Caddy 会自动注入 `X-Forwarded-Uri` 与 `X-Forwarded-Method`，只需补充 `X-Gateway-Secret` 并声明 `copy_headers`。",
    caddyCodeTitle: "Caddyfile",
    apacheTitle: "Apache httpd（mod_lua + mod_proxy）配置示例",
    apacheNote:
      "使用默认 `proxy_mode = nginx`（传递 `X-Original-Method` 与 `X-Original-URI`），需启用 `mod_proxy`、`mod_proxy_http`、`mod_headers` 与 `mod_lua`（HTTPS 场景需安装 `luasec`，HTTP 场景需 `luasocket`）。配置中必须先通过 `RequestHeader unset` 清除客户端可能伪造的 `X-MySSO-*` 请求头。",
    apacheCodeTitle: "httpd-vhost.conf + /etc/apache2/mysso_auth.lua",
  },
  matching: {
    heading: "路由匹配优先级与五重 AND 裁决规则",
    priorityTitle: "路由路径匹配优先级",
    p1: "当同一组织下存在多条网关策略时，MySSO 按路径匹配类型与特异性评分从高到低选出唯一命中策略：",
    colPriority: "优先级",
    colMatchType: "匹配类型",
    colPattern: "路径模式示例",
    colScore: "评分规则",
    colExplain: "匹配说明",
    pHigh: "1（最高）",
    pMid: "2",
    pLow: "3",
    typeExact: "精确路径匹配",
    typePrefix: "前缀通配匹配（`/*`）",
    typeSegment: "路径段通配匹配（`*`）",
    explainExact: "与规范化后的请求路径完全一致（大小写不敏感）；路径越长分值越高。",
    explainPrefix:
      "以 `/*` 结尾的前缀匹配（大小写不敏感）：`/api/orders/*` 同时匹配 `/api/orders` 本身（不含末尾斜杠），`/*` 匹配所有路径；更长、更具体的前缀优先命中。",
    explainSegment: "单段通配符 `*` 匹配任意单个路径段（大小写不敏感）；固定段数量越多、模式越长优先级越高。",
    tieBreakerBullets: {
      b1: "HTTP 方法决胜规则：当两条规则的路径匹配得分相同时，精确 HTTP 方法（如 `POST`）优先于通配方法 `ANY`。",
      b2: "未命中任何策略（`default_deny`）：当请求路径未匹配到任何已启用策略时，由 `网关策略` -> `网关策略与安全配置` 中的 `default_deny` 开关决定。默认 `default_deny = true`，直接返回 `403 Forbidden`；若设为 `false`，则在完成基础 JWT 签名与撤销校验后放行。",
      b3: "恶意原始路径拦截（优先于 `default_deny`）：若原始路径包含 `\\x00`、`\\`、`;`、`%2f`、`%5c`、`%00`、`%2e`、`%3b`、非法百分号编码或双重编码，MySSO 会在进入策略匹配与 `default_deny` 之前立即返回 `403 Forbidden`（`\"malformed request path\"`）。",
    },
    evalTitle: "五重 AND 策略裁决顺序",
    evalIntro:
      "命中路由策略后，MySSO 按以下顺序逐项执行逻辑 AND 校验；任意一项不满足立即拒绝并返回 `403 Forbidden`：",
    evalSteps: {
      s1: "`allowed_token_types`：校验令牌类型是否符合策略允许范围（`any`、`user` 或 `client_credentials`）。",
      s2: "`required_audience`：精确比对令牌中的 `aud` 声明是否匹配策略要求的受众（可在 `网关策略` -> `API 资源 (OpenAPI / M2M)` 中维护）。",
      s3: "`scopes`：执行不区分大小写（case-insensitive）比对，要求令牌已授权的 Scope 集合必须完整包含策略声明的全部必填 Scope。",
      s4: "`claims`：执行区分大小写（case-sensitive）校验，仅支持 `key=value`（精确标量或数组元素匹配，如 `email_verified=true`、`org_roles=org_admin`、`org_groups=ops`、`app_roles=editor`）或 `key`（非空存在性检查）；不支持正则、通配符、取反或点号嵌套路径。",
      s5: "`required_app_permissions`：实时查询用户在应用权限中心的生效权限集合，并执行区分大小写（case-sensitive）的权限点校验。",
    },
    claimPitfallTitle: "安全警示：布尔型 Claim 必须显式写 email_verified=true",
    claimPitfallDesc:
      "仅写存在性规则 `email_verified` 时，只要令牌中存在该非空布尔字段——即便其值为 `false`——校验仍会通过！对所有布尔声明务必写成 `email_verified=true` 等 `key=value` 形式。此外请注意大小写规则差异：`scopes` 不区分大小写，而 `claims` 与 `required_app_permissions` 均严格区分大小写。",
    isolationTitle: "实时声明注入与组织 / 平台隔离规则",
    isolationBullets: {
      b1: "实时注入与非实时声明边界：组织级校验会实时刷新 `org_roles`，并对用户态令牌实时解析 `app_roles` 与 `app_permissions`；而 `org_groups` 不会实时回库刷新，直接来自令牌通过 `groups` Scope 签发的声明。",
      b2: "组织级校验应用归属隔离：`/api/orgs/{orgId}/gateway/verify` 严格要求签发令牌的应用满足 `app.OrgID == targetOrgID`；使用平台级应用签发的用户态令牌调用组织校验入口会被直接拒绝并返回 `403 Forbidden`。",
      b3: "平台级校验 M2M 令牌隔离：`/api/gateway/verify` 会拒绝组织应用签发的 M2M 令牌，除非该令牌请求的受众为平台级 API 资源（`org_id == \"\"`）。",
    },
  },
  response: {
    heading: "响应头契约、截断降级与状态码表",
    headersTitle: "X-MySSO-* 响应头全集（共 13 项）",
    p1: "校验返回 `200 OK` 时，MySSO 会根据入口类型（平台级或组织级）和令牌内容注入以下响应头，供反向代理透传给上游服务：",
    colHeader: "响应头名称",
    colAvailability: "适用入口",
    colExample: "示例值",
    colDescription: "含义与说明",
    availBoth: "平台级 / 组织级",
    availPlatform: "仅平台级",
    availOrg: "仅组织级",
    headers: {
      userId: "已认证用户的稳定 `sub` UUID；对于 M2M（`client_credentials`）令牌，其值为 `\"client:<client_id>\"`（非空）。",
      email: "令牌中包含的已绑定用户邮箱地址。",
      role: "平台级校验入口输出的用户平台角色（`user` / `admin`）。",
      platformRole: "组织级校验入口输出的用户平台角色（替代 `X-MySSO-Role`）。",
      orgRoles: "组织级校验入口输出的当前组织 RBAC 角色编码（逗号分隔）。",
      orgId: "当前鉴权上下文或令牌关联的组织 ID。",
      clientId: "发起请求的应用 `client_id`（取自令牌 `azp`）。",
      scopes: "令牌已授予的 Scope 列表（空格分隔）。",
      policyId: "本次命中的网关策略 ID（`default_deny = false` 放行时为空）。",
      tokenUse: "令牌类别标识：`user` 或 `client_credentials`。",
      appRoles: "用户在当前应用权限中心生效的应用角色编码列表（逗号分隔）。",
      appPermissions: "用户在当前应用权限中心生效的权限点编码列表（逗号分隔）。",
      appPermsTruncated:
        "当 `X-MySSO-App-Roles` 或 `X-MySSO-App-Permissions` 超出 2048 字节被省略时设为 `true`。",
    },
    spoofingTitle: "防响应头伪造保护（13 项全量清零覆写）",
    spoofingDesc:
      "每次校验通过返回 `200 OK` 前，MySSO 都会先将全部 13 个 `X-MySSO-*` 响应头显式置空，再为非空字段写入真实值。这样 Traefik、Caddy、Nginx 等 ForwardAuth 代理在复制响应头时会自动覆写任何由客户端伪造的 `X-MySSO-*` 请求头。",
    truncationTitle: "2048 字节响应头截断保护与上游降级",
    truncationDesc:
      "为避免 Nginx 或下游代理因响应头过大触发 `502 Bad Gateway`，当 `X-MySSO-App-Roles` 或 `X-MySSO-App-Permissions` 序列化长度超过 `2048` 字节时，MySSO 会自动省略超长响应头并注入 `X-MySSO-App-Permissions-Truncated: true`。上游业务服务必须检测该标记，并在命中时降级调用 `GET /api/app/users/{userId}/permissions`（或用户态 `GET /api/app/permissions`）拉取完整权限清单。",
    jsonBodyTitle: "校验接口 JSON 响应体示例（200 OK / 403 Forbidden）",
    jsonBodyNote:
      "除透传给代理的 `X-MySSO-*` 响应头外，`/api/gateway/verify` 与 `/api/orgs/{orgId}/gateway/verify` 同时返回结构化 JSON 响应体便于日志审计与调试（组织级校验在 `200 OK` 中额外包含 `org_roles` 字段）。",
    json200Title: "HTTP 200 OK 响应体示例（组织级校验）",
    json403Title: "HTTP 403 Forbidden 响应体示例",
    statusTitle: "HTTP 状态码与网关处置建议",
    colStatus: "HTTP 状态码",
    colMeaning: "含义",
    colHandling: "触发原因与网关建议动作",
    status: {
      s200Meaning: "鉴权通过",
      s200Handling: "令牌有效且满足匹配策略；复制 `X-MySSO-*` 响应头并放行至上游服务。",
      s400Meaning: "代理请求头缺失",
      s400Handling:
        "未携带当前 `proxy_mode` 要求的路径头（`X-Original-URI` 或 `X-Forwarded-Uri`）；请检查反向代理配置。",
      s401Meaning: "未认证或密钥无效",
      s401Handling:
        "缺失或错误的 `X-Gateway-Secret`、缺少 `Authorization: Bearer` 令牌、JWT 签名无效、令牌已过期或已撤销；直接拒绝请求并引导客户端重新登录。",
      s403Meaning: "策略拒绝或路径非法",
      s403Handling:
        "原始路径触发恶意路径防护（`\"malformed request path\"`）、令牌所属应用不匹配目标组织、未匹配路由且 `default_deny = true`、未通过五重 AND 裁决中的任意一项或缺少 `required_app_permissions`；向客户端返回 `403`。",
      s404Meaning: "目标组织不存在或已停用",
      s404Handling:
        "仅组织级校验入口返回：URL 中的 `{orgId}` 不存在或该组织已被禁用；请核对代理配置中的组织 ID 与组织状态。",
      s429Meaning: "密钥校验限流",
      s429Handling:
        "同一组织 + 来源 IP 每分钟错误 `X-Gateway-Secret` 尝试超过 20 次；立即排查代理密钥是否轮换未同步或存在探测攻击。",
      s503Meaning: "网关密钥未配置",
      s503Handling:
        "尚未在 `网关策略` -> `网关策略与安全配置` 初始化 `X-Gateway-Secret`（故障关闭保护）；请先生成并配置密钥后再接入流量。",
    },
  },
  operations: {
    heading: "缓存策略、密钥轮换与调试工具",
    cacheRotationTitle: "缓存 TTL 与共享密钥轮换规范",
    cacheRotationBullets: {
      b1: "服务端缓存窗口：网关策略与安全配置缓存 TTL 为 `30s`，令牌鉴权快照缓存 TTL 为 `10s`；策略或配置更新时会自动触发缓存失效。",
      b2: "手动设置与自动轮换：手动配置 `X-Gateway-Secret` 时最短长度要求 `16` 个字符；调用轮换接口 `POST /api/orgs/{orgId}/gateway-config/rotate-secret`（平台级为 `POST /api/admin/gateway-config/rotate-secret`）会自动生成 `gws_<43位 base64url>` 高熵密钥。",
      b3: "立即生效与轮换限流：密钥轮换立即生效且无宽限期（no grace period），旧密钥会即刻返回 `401`，请在变更窗口内同步更新所有代理节点；轮换接口按 `(org, actor)` 维度限流 `10 req / 10 min`。",
    },
    toolingTitle: "策略模拟器（Dry-Run）与内置探活端点",
    toolingIntro:
      "在上线新路由策略前，可调用组织策略模拟接口 `POST /api/orgs/{orgId}/gateway-policies/simulate`（或在控制台点击“策略模拟”）传入 `{method, path, scopes, claims}` 模拟裁决结果，无需签发真实 JWT。",
    simulateCodeTitle: "POST /api/orgs/{orgId}/gateway-policies/simulate 请求示例",
    protectedCalloutTitle: "内置联调受保护端点：GET /api/gateway/protected",
    protectedCalloutDesc:
      "MySSO 内置了 `GET /api/gateway/protected` 测试端点（要求令牌携带 `gateway.read` Scope），可用于快速验证反向代理 ForwardAuth 配置、令牌签发链路与 `X-MySSO-*` 透传是否正常工作。",
  },
};
