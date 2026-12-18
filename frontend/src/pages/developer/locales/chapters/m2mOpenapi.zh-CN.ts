export const m2mOpenapiZh = {
  overview: {
    heading: "适用场景与核心概念",
    paragraphs: [
      "OAuth 2.0 客户端凭据模式（`grant_type=client_credentials`，又称 Machine-to-Machine / M2M）面向无终端用户交互的服务间调用场景，例如定时数据同步、微服务内部 API 鉴权以及外部 OpenAPI 集成。",
      "在 MySSO 中，M2M 授权围绕「API 资源」与「客户端应用」两个核心模型协同完成：",
    ],
    conceptCols: {
      concept: "核心概念",
      desc: "职责与模型说明",
    },
    concepts: {
      apiResource: {
        name: "API 资源（API Resource）",
        desc: "代表受保护的目标后端服务，定义全局唯一标识符 `identifier`（即令牌中的 `aud`）、展示名称以及该资源对外声明的可用 Scope 清单。",
      },
      clientApp: {
        name: "客户端应用（Client Application）",
        desc: "代表调用方服务或第三方 OpenAPI 接入方。应用需在 `grant_types` 中启用 `client_credentials`，配置 `allowed_audiences` 目标资源白名单，并勾选允许申请的 Scope。",
      },
      m2mToken: {
        name: "M2M 访问令牌（Access Token）",
        desc: "由 `POST /oauth2/token` 签发的 RS256 JWT，固定携带 `sub: \"client:<client_id>\"`、`token_use: \"client_credentials\"`、`aud`、`scope` 与 `app_epoch`。",
      },
    },
    pureM2MTitle: "纯 M2M 应用无需配置回调地址或 `openid`",
    pureM2MDesc:
      "如果应用仅用于服务间调用（仅启用 `client_credentials` 而不启用 `authorization_code`），则无需填写 `redirect_uris`，也不需要勾选 `openid` Scope。",
  },
  setup: {
    heading: "控制台配置步骤",
    intro: "按以下 3 个步骤在组织工作台完成 API 资源注册与调用方应用授权：",
    steps: [
      "在组织工作台左侧进入 `网关策略`，切换至 `API 资源 (OpenAPI / M2M)` 标签页，点击新建 API 资源，填写唯一标识符 `identifier`（如 `https://api.example.com/orders`）、显示名称以及允许的 Scope（如 `orders:read`、`orders:write`），并确保该资源处于启用状态。",
      "进入 `应用接入`，创建或编辑调用方应用：在授权类型（`grant_types`）中勾选 `client_credentials`，在 `allowed_audiences` 中绑定目标 API 资源，并勾选允许该客户端请求的 Scope 列表。",
      "若组织开启了应用审核策略，等待管理员审批通过；随后获取并妥善保存 `client_id` 与 `client_secret`（仅在创建或重置时明文展示一次），写入调用方服务端的密钥管理配置。",
    ],
    constraintsTitle: "API 资源 `identifier` 校验约束",
    constraintsDesc:
      "`identifier` 最大长度 255 个字符，禁止包含任何空白字符，且在全平台全局唯一。若 `identifier` 包含 `://`，则必须是合法的 `http` 或 `https` URL 且包含非空主机名（host）。",
  },
  rules: {
    heading: "Audience 与 Scope 交集裁决规则",
    intro:
      "每次发起 `client_credentials` 请求时，MySSO 后端会严格按照应用与 API 资源的配置执行交集裁决。M2M 校验失败统一返回 HTTP `400` 与 `{\"error\": \"<错误码>: <原因>\"}`（不含 `error_description` 字段）；客户端凭据错误或应用未审批通过则返回 HTTP `401 {\"error\": \"invalid client credentials\"}`：",
    cols: {
      dimension: "校验维度",
      rule: "后端裁决规则",
      error: "失败响应格式",
    },
    rows: {
      grantType: {
        dimension: "授权类型（`grant_types`）",
        rule: "应用配置中必须显式启用 `client_credentials`，否则拒绝签发 M2M 令牌。",
        error: "400 {\"error\": \"unauthorized_client: ...\"}",
      },
      audience: {
        dimension: "目标受众（`audience`）",
        rule: "显式传入 `audience` 时，对应 API 资源必须存在、已启用且位于 `app.allowed_audiences` 白名单内。省略 `audience` 时，仅当应用允许默认受众才会回退签发 `mysso-resource`。",
        error: "400 {\"error\": \"invalid_target: ...\"}",
      },
      scope: {
        dimension: "权限范围交集（`scope`）",
        rule: "请求携带 `scope`（空格分隔）时必须满足 `requested ⊆ (app.scopes ∩ apiResource.scopes)`；若省略 `scope`，后端自动授予该交集中的全部 Scope（生产环境仍建议按最小权限原则显式指定所需 Scope）。",
        error: "400 {\"error\": \"invalid_scope: ...\"}",
      },
      clientStatus: {
        dimension: "凭据与应用状态",
        rule: "凭据错误或应用未处于 `approved` 审批状态时返回 `401`；应用或所属组织被禁用/封禁、或触发访问控制拒绝时返回 `400 access_denied`。",
        error: "401 {\"error\": \"invalid client credentials\"} / 400 {\"error\": \"access_denied: ...\"}",
      },
    },
    tipTitle: "最小权限原则建议",
    tipDesc:
      "建议按业务服务划分独立的 API 资源，并为只读与写操作设计独立 Scope（如 `orders:read`、`orders:write`），在 `应用接入` 中仅向调用方授予其必需的最小权限子集。",
  },
  requestResponse: {
    heading: "请求参数、响应与 JWT 载荷",
    intro:
      "调用方向 `POST /oauth2/token` 发送 `Content-Type: application/x-www-form-urlencoded` 请求，支持 HTTP Basic（`client_secret_basic`）或表单（`client_secret_post`）传递客户端凭据。",
    reqCols: {
      param: "表单参数",
      required: "是否必填",
      desc: "说明",
    },
    req: {
      yes: "必填",
      recommended: "推荐",
    },
    reqParams: {
      grantType: "固定值 `client_credentials`。",
      audience:
        "目标 API 资源的 `identifier`（例如 `https://api.example.com/orders`）。省略且允许默认受众时回退为 `mysso-resource`。",
      scope:
        "推荐按最小权限显式传入，空格分隔的期望 Scope，须为 `app.scopes ∩ apiResource.scopes` 的子集；省略时自动授予交集中的全部 Scope。",
      clientAuth:
        "机密客户端凭据：推荐使用 `Authorization: Basic base64(client_id:client_secret)`，或在表单中提供 `client_id` 与 `client_secret`。",
    },
    curlTitle: "cURL 获取 M2M 令牌示例",
    respTitle: "M2M 令牌响应示例（HTTP 200）",
    respNote:
      "注意：M2M 令牌响应包含 `access_token`、`token_type`（`Bearer`）、`expires_in`（`900`）、`scope` 与 `audience` 五个字段，**不包含 `refresh_token`，也不包含 `id_token`**。令牌过期前由调用方直接再次申请即可。",
    jwtSubHeading: "解码后的 M2M Access Token 载荷与字段说明",
    jwtTitle: "M2M JWT Payload 示例",
    claimCols: {
      claim: "Claim 字段",
      type: "类型",
      desc: "含义与验签用途",
    },
    claims: {
      iss: "MySSO Issuer 地址，资源服务端必须严格比对。",
      sub: "固定格式 `\"client:<client_id>\"`，与终端用户 `sub` 严格隔离，防止服务账号与自然人账号混用。",
      aud: "目标 API 资源的 `identifier`（省略且允许默认时为 `mysso-resource`）。",
      azpClientId: "发起请求的调用方客户端 `client_id`。",
      tokenUse: "固定值 `\"client_credentials\"`，用于明确区分 M2M 令牌与终端用户令牌。",
      gty: "授权类型标识，固定值 `\"client_credentials\"`。",
      scope: "本次生效的空格分隔 Scope 列表。",
      appEpoch:
        "整型应用访问纪元号；当重置 `client_secret`、变更 `allowed_audiences`/Scope 或禁用应用时递增，用于秒级吊销。",
      orgId: "应用所属组织字符串 ID（UUID，如 `\"org_01J...\"`，组织级应用签发时必带）。",
      iatExp: "签发时间与过期时间（Unix 秒），默认有效期 **15 分钟（`900s`）**。",
    },
  },
  resourceVerification: {
    heading: "资源服务端验签与秒级吊销",
    localSubHeading: "方案一：本地 JWKS RS256 离线验签（低延迟）",
    localBullets: [
      "从 `/.well-known/jwks.json` 拉取并缓存 RS256 公钥，根据 JWT Header 中的 `kid` 验证数字签名。",
      "严格校验 `iss` 等于当前 MySSO Issuer、`aud` 等于本资源服务对应的 API 资源 `identifier`，以及 `exp` 尚未过期。",
      "校验 `token_use === \"client_credentials\"`（同时可核对 `gty === \"client_credentials\"`），防止终端用户令牌混入纯 M2M 接口。",
      "解析 `scope` 字符串并确认包含当前 API 所需权限编码（例如 `orders:write`）。",
      "调用方缓存策略：调用方应按 `(audience, scope)` 在内存中缓存 M2M 令牌，并在距离 `exp` 剩余 **60 秒** 前提前续领，避免每次业务请求都调用 `/oauth2/token` 触发限流。",
    ],
    revokeSubHeading: "方案二：网关 ForwardAuth 实时鉴权（秒级吊销）",
    revokeBullets: [
      "本地验签在令牌 15 分钟有效期内无法感知后台即时吊销。若业务接口要求权限回收或密钥重置立即生效，请在流量入口接入组织级或平台级 `ForwardAuth`（`/api/orgs/{orgId}/gateway/verify` 或 `/api/gateway/verify`）。",
      "请勿在资源服务端调用 `POST /api/gateway/introspect` 校验其他客户端发来的 M2M 令牌：该接口强制校验 `azp == 调用方 client_id`（仅允许客户端自省本应用签发的令牌）；跨应用资源服务端实时校验请使用 `ForwardAuth` 网关。",
      "当管理员禁用应用、修改 `allowed_audiences` / Scope 或重置 `client_secret` 时，后端会立即递增应用的 `app_epoch`。`ForwardAuth` 网关端点实时校验 `app_epoch`，所有旧 M2M 令牌将在秒级内被拒绝。",
    ],
    warningTitle: "M2M 令牌不可调用用户态接口",
    warningDesc:
      "M2M 令牌不含终端用户身份：调用 `/oauth2/userinfo` 返回 `401`；调用 `/api/app/permissions` 时，平台级 M2M 令牌返回 `403`，指向组织 API 资源的组织级 M2M 令牌返回 `401`。若业务服务端需要以 M2M 身份查询某个终端用户在当前应用下的生效权限，请改用 `GET /api/app/users/{userId}/permissions`（使用本应用的 M2M 令牌即可，不要求特定 `scope` 或 `audience`）。",
  },
};
