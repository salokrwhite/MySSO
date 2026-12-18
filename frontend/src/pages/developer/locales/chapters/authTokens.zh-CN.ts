export const authTokensZh = {
  authorize: {
    heading: "发起授权请求（GET /oauth2/authorize）",
    intro:
      "业务服务端通过浏览器将用户 302 重定向至 MySSO 授权端点，以完成身份认证、应用访问策略校验与授权同意，最终将一次性授权码（`code`）回传至 `redirect_uri`。",
    paramCols: {
      param: "参数名",
      required: "是否必填",
      type: "类型",
      desc: "说明与约束",
    },
    req: {
      yes: "必填",
      no: "可选",
      recommended: "强烈推荐",
      conditional: "条件必填",
    },
    params: {
      clientId: "应用唯一标识，在组织工作台 `应用接入` 中查看。",
      redirectUri: "回调地址，必须与控制台登记的 `redirect_uri` 逐字符完全一致。",
      responseType: "固定值 `code`，MySSO 仅支持 OAuth 2.0 授权码模式。",
      scope:
        "空格分隔的权限列表，默认 `openid`。OIDC 登录必须包含 `openid`，且所有请求项必须是应用已授权 Scope 的子集。",
      state:
        "业务端生成的防 CSRF 高熵不透明随机值，MySSO 在回调 URL 中原样回传，服务端必须严格比对。",
      nonce:
        "防重放随机值，将原样写入签发的 `id_token` 的 `nonce` 声明中，服务端验签时必须与会话值核对一致。",
      codeChallenge:
        "PKCE 挑战值，计算方式为 `BASE64URL(SHA256(ASCII(code_verifier)))`。原始 `code_verifier` 长度须为 43–128 个字符。",
      codeChallengeMethod:
        "PKCE 摘要方法，仅支持 `S256`（不支持 `plain`），需与 `code_challenge` 成对提供。",
      prompt:
        "交互控制参数，支持 `none`、`login`、`consent`（空格分隔，但 `none` 不可与其他值组合）。`prompt=none` 绝不渲染任何登录或同意 UI，不满足条件时直接重定向返回错误码：`login_required`、`consent_required`、`access_denied`（含组织策略要求 `require_mfa` 但当前会话未满足）或 `invalid_request`（含 `acr_values_not_satisfied` 或缺少 `openid`）。非静默交互流程发生错误时，MySSO 直接在 `{FrontendBase}/authorize` 页面渲染错误提示，而不将错误重定向至 `redirect_uri`。`prompt=login` 强制用户重新认证，后端通过签名 Cookie `mysso_prompt_login_ts`（有效期 900 秒）记录本次新鲜登录。",
      maxAge:
        "允许的最大认证时长（非负整数，单位：秒）。若当前会话认证时间超出 `max_age`，则触发重新登录；在 `prompt=none` 下返回 `login_required`。",
      acrValues:
        "空格分隔的期望认证上下文等级列表。当前会话的 `acr` 必须匹配其中之一，否则要求重新认证（`prompt=none` 下重定向返回 `invalid_request`，错误描述为 `acr_values_not_satisfied`）。",
    },
    orgRoutingTitle: "组织上下文不由查询参数指定",
    orgRoutingDesc:
      "`/oauth2/authorize` 不接受 `org` 或 `org_slug` 查询参数。授权过程中的组织上下文由目标应用所属的组织绑定关系以及用户当前的活动身份会话自动决定。",
    pkceSubHeading: "PKCE 校验边界规则",
    pkceRules: [
      "仅支持 `S256` 摘要方法，传入 `code_challenge_method=plain` 将被直接拒绝。",
      "`code_challenge` 与 `code_challenge_method=S256` 必须成对出现，缺少任意一项均会校验失败。",
      "第三方机密应用可按需开启 PKCE（推荐始终开启）；MySSO 内置第一方客户端强制要求 PKCE。",
      "若发起 `/oauth2/authorize` 时未传入 `code_challenge`，随后在 `/oauth2/token` 传入的 `code_verifier` 将被后端忽略。",
    ],
    consentSubHeading: "授权同意跳过与重新同意规则",
    consentRules: [
      "当用户已对该应用存在有效且未撤销的授权同意记录，且已授予 Scope 覆盖本次全部请求（`consent.scopes ⊇ requested`），或目标应用为平台自动批准客户端时，MySSO 自动跳过同意页并直接签发授权码。",
      "显式传入 `prompt=consent` 会强制展示同意页；若本次请求包含任意超出既往同意范围的新增 Scope，也会自动触发重新同意流程。",
    ],
    acrSubHeading: "MySSO 认证上下文等级（`acr`）清单",
    acrIntro:
      "MySSO 共定义 11 个标准 `acr` 值，划分为单因素认证（5 个）与强认证 / MFA（6 个）。组织策略开启 `require_mfa` 时，会话必须具备以下 6 个强认证 `acr` 之一：",
    acrCols: {
      acr: "ACR 标识值",
      category: "认证强度",
      desc: "对应认证方式",
    },
    acrCategory: {
      single: "单因素",
      mfa: "强认证 / MFA（满足 `require_mfa`）",
    },
    acrRows: {
      password: "账号密码登录",
      emailOtp: "邮箱一次性验证码登录",
      smsOtp: "短信一次性验证码登录",
      qrLogin: "移动端扫码登录",
      magicLink: "邮箱魔法链接登录",
      passkey: "Passkey（WebAuthn）无密码强认证",
      passwordMfa: "密码 + 二次验证（TOTP / 备用码等）",
      emailOtpMfa: "邮箱验证码 + 二次验证",
      smsOtpMfa: "短信验证码 + 二次验证",
      qrLoginMfa: "扫码登录 + 二次验证",
      magicLinkMfa: "魔法链接 + 二次验证",
    },
    exampleTitle: "授权请求 URL 示例（Authorization Code + PKCE S256）",
  },
  tokenExchange: {
    heading: "换取令牌（POST /oauth2/token）",
    paragraphs: [
      "回调地址验证 `state` 通过后，由业务服务端向 `POST /oauth2/token` 发起 `Content-Type: application/x-www-form-urlencoded` 请求，使用一次性授权码换取令牌。",
      "客户端身份认证支持两种方式：`Authorization: Basic base64(client_id:client_secret)`（`client_secret_basic`，同时传递时优先生效）或在表单体中提交 `client_id` 与 `client_secret`（`client_secret_post`）。",
    ],
    reqCols: {
      param: "表单参数",
      required: "是否必填",
      desc: "说明",
    },
    reqParams: {
      grantType: "固定值 `authorization_code`（若请求体省略 `grant_type`，后端默认按 `authorization_code` 处理，生产环境仍建议显式传入）。",
      code: "回调 URL 返回的一次性授权码。有效期 **5 分钟**，后端以原子方式一次性消费，重复提交立即失效。",
      redirectUri: "必须与发起 `/oauth2/authorize` 时携带的 `redirect_uri` 逐字符一致。",
      codeVerifier:
        "若授权请求传入了 `code_challenge`，此处必须提交原始 `code_verifier`（43–128 字符）。",
      clientId: "采用 `client_secret_post` 时必填；使用 HTTP Basic 认证头时可省略。",
      clientSecret: "采用 `client_secret_post` 时必填；使用 HTTP Basic 认证头时可省略。",
    },
    respSubHeading: "响应字段与令牌有效期",
    respCols: {
      field: "响应字段",
      type: "格式 / 类型",
      ttl: "默认有效期",
      desc: "用途与说明",
    },
    respRows: {
      accessToken: {
        type: "RS256 JWT",
        ttl: "15 分钟（`900s`）",
        desc: "访问令牌，用于调用 `/oauth2/userinfo`、受保护业务 API、网关鉴权及应用权限中心。",
      },
      tokenType: {
        type: "string",
        ttl: "-",
        desc: "固定值 `Bearer`。",
      },
      expiresIn: {
        type: "integer",
        ttl: "`900`",
        desc: "`access_token` 有效秒数，默认 900 秒（15 分钟）。",
      },
      idToken: {
        type: "RS256 JWT",
        ttl: "15 分钟（`900s`）",
        desc: "OIDC 身份令牌，承载 `sub`、`nonce`、`auth_time`、`acr` 及授权声明，服务端必须执行 JWKS 验签。",
      },
      refreshToken: {
        type: "不透明字符串（`rt_<32hex>`）",
        ttl: "24 小时",
        desc: "刷新令牌（应用启用 `refresh_token` 授权类型时签发），每次使用均执行单次轮换。",
      },
      scope: {
        type: "string",
        ttl: "-",
        desc: "本次实际授予的空格分隔 Scope 列表。",
      },
    },
    curlTitle: "cURL 请求示例（client_secret_basic）",
    responseTitle: "成功响应示例（HTTP 200）",
  },
  idTokenVerification: {
    heading: "ID Token 校验规范",
    intro:
      "业务服务端在信任 `id_token` 中的用户身份前，必须完整执行以下 7 项本地校验，禁止仅对 JWT 载荷做 Base64 解码：",
    checklist: [
      "验证 RS256 签名：JWT Header 固定包含 `alg: \"RS256\"`、`typ: \"JWT\"` 与 `kid`；按 `kid` 从 `/.well-known/jwks.json` 获取对应公钥完成验签，服务端应缓存 JWKS 并在遇到未知 `kid` 时主动刷新。",
      "校验 `iss`：必须与 MySSO Issuer 地址完全一致。",
      "校验 `aud`：MySSO 签发的 `aud` 始终为单个字符串，在 `id_token` 中必须严格等于当前应用的 `client_id`（`id_token` 不签发 `azp`）。",
      "校验 `exp` 与 `iat`：确保 `exp` 晚于当前时间（可允许少量时钟偏差，如 60 秒内），并检查 `iat` 处于合理范围。",
      "校验 `nonce`：首次授权码换票签发的 `id_token` 中 `nonce` 必须与授权前存入当前服务端会话的值严格相等；通过 `refresh_token` 重新签发的 `id_token` 不包含 `nonce`。",
      "校验 `max_age`：若授权请求指定了 `max_age`，必须确认 `auth_time` 存在且满足 `now - auth_time <= max_age`。",
      "校验 `acr`：若授权请求指定了 `acr_values`，必须确认 `id_token` 中的 `acr` 属于允许的认证等级集合。",
    ],
    claimsNoteSubHeading: "MySSO JWT 结构与刷新时 `id_token` 行为说明",
    claimsNotes: [
      "Header 与未签发声明：MySSO JWT Header 仅包含 `alg: \"RS256\"`、`typ: \"JWT\"` 与 `kid`；`aud` 始终为单个字符串。`id_token` 不签发 `azp`（仅 `access_token` 携带 `azp`），且所有 JWT 均不签发 `jti`、`nbf`、`at_hash`、`amr` 与 `sid`。",
      "刷新时的 `id_token`：每次调用 `grant_type=refresh_token` 均会重新签发一份新的 `id_token`，其中**省略 `nonce`**，保留原始认证时的 `auth_time` 与 `acr`，并从数据库实时重新查询用户的个人资料与组织声明。",
    ],
    warningTitle: "安全提醒",
    warningDesc:
      "验证库必须将允许算法白名单限定为 `RS256`，拒绝 `alg: none` 或对称算法（`HS256`）降级攻击。",
  },
  refreshRotation: {
    heading: "Refresh Token 轮换与重放检测",
    intro:
      "当 `access_token` 即将过期时，服务端可携带 `refresh_token` 调用 `POST /oauth2/token` 获取新令牌，无需打断用户会话。",
    reqCols: {
      param: "表单参数",
      required: "是否必填",
      desc: "说明",
    },
    reqParams: {
      grantType: "固定值 `refresh_token`。",
      refreshToken: "上次换票或刷新返回的 `rt_<32hex>` 刷新令牌。",
      clientAuth: "同令牌端点规范，通过 HTTP Basic 或表单提交 `client_id` 与 `client_secret`。",
    },
    rulesSubHeading: "轮换机制与安全约束",
    rules: [
      "单次原子轮换：MySSO 在数据库事务中通过 `SELECT ... FOR UPDATE` 原子消费旧 `refresh_token`，每次刷新都会立即签发全新的 `access_token`、`refresh_token`、`id_token`（不含 `nonce`，实时重查用户/组织声明）、`expires_in`（`900`）与 `scope`，同时令旧 `refresh_token` 立刻失效。",
      "不支持 Scope 缩权：`grant_type=refresh_token` **不支持**通过 `scope` 参数缩小权限范围；请求中传入的任何 `scope` 参数都会被后端忽略，刷新后的令牌始终沿用原始授权的 Scope 集合。",
      "重放检测（Reuse Detection）：若同一个已被轮换的 `refresh_token` 被再次提交，后端将返回 HTTP `400` 与 `{\"error\": \"refresh token reuse detected\"}`（不返回 `invalid_grant` 或 `error_description` 字段），并立即吊销该用户在此应用下的**全部** Refresh Token，阻断令牌泄露后的持续访问。",
      "实时策略重评：每次刷新均会重新校验用户状态、应用状态、组织状态、组织 `require_mfa` 策略、组织允许的登录方式（`password` / `magic_link` / `passkey` / `qr_login`）、单用户访问控制（ACL）以及 `auth_version` / `access_version`。若策略不再满足或用户被封禁、移除组织，后端会立即吊销该 `refresh_token` 并拒绝刷新。",
      "并发刷新建议：业务服务端对同一用户会话刷新令牌时应加分布式锁或队列串行化，防止并发请求携带同一旧 `refresh_token` 误触发重放吊销。",
    ],
    curlTitle: "cURL 刷新令牌示例",
  },
  introspectRevoke: {
    heading: "令牌自省与主动撤销",
    introspectSubHeading: "令牌实时自省（POST /api/gateway/introspect）",
    introspectParagraphs: [
      "由于 JWT 在本地验签时无法感知即时封禁或全局登出，需要强实时状态校验的后端服务可调用 `POST /api/gateway/introspect`。接口同时支持 `application/x-www-form-urlencoded` 与 `application/json` 两种请求体格式；客户端认证支持 HTTP Basic 或请求体中的 `client_id` + `client_secret`（同时传递时 HTTP Basic 优先）。",
      "后端将实时校验令牌签名、过期时间、`ver`（用户全局 `auth_version`）、`app_ver` / `app_epoch`（应用访问纪元与用户应用级访问版本）、用户/应用/组织状态以及访问控制规则。任意校验未通过均返回 `{\"active\": false}`。",
    ],
    introspectFieldCols: {
      field: "响应字段",
      type: "类型",
      desc: "说明",
    },
    introspectFields: {
      active: "令牌当前是否有效（`true` / `false`）；无效时响应仅包含 `{\"active\": false}`。",
      tokenType: "固定值 `\"Bearer\"`。",
      clientId: "签发该令牌的应用 `client_id`。",
      iss: "MySSO Issuer 地址。",
      sub: "终端用户主体 ID（M2M 令牌为 `\"client:<client_id>\"`）。",
      scope: "空格分隔的有效 Scope 列表。",
      exp: "过期时间（Unix 秒）。",
      iat: "签发时间（Unix 秒）。",
      aud: "目标受众标识（终端用户令牌默认值为 `\"mysso-resource\"`）。",
      tokenUse: "仅在 M2M 令牌自省时返回，固定值 `\"client_credentials\"`；终端用户令牌不返回 `token_use`，且接口不返回 `username` 字段。",
    },
    introspectWarningTitle: "自省接口的两项硬性限制",
    introspectWarningDesc:
      "仅允许自省本客户端签发的令牌：后端强制校验 `azp == 调用方 client_id`，A 应用无法使用自身凭据自省 B 应用签发的令牌（组织应用可使用自身凭据自省本应用的组织级 M2M 令牌与用户令牌；若需跨应用校验第三方客户端令牌，请使用本地 JWKS 验签或接入 ForwardAuth 网关）。",
    introspectCurlTitle: "cURL 令牌自省示例",
    introspectRespTitle: "自省成功响应示例（终端用户 Access Token）",
    revokeSubHeading: "主动撤销令牌（POST /oauth2/revoke）",
    revokeParagraphs: [
      "遵循 RFC 7009 规范，业务服务端在用户主动登出或切换账号时，应携带机密客户端凭据调用 `POST /oauth2/revoke` 并传入表单参数 `token`。",
      "重要：MySSO 的 `/oauth2/revoke` **仅撤销 Refresh Token**，后端会忽略 `token_type_hint` 参数。向该接口传入无状态 `access_token` 虽然按 RFC 7009 返回 HTTP `200`，但属于无操作（no-op），**不会**使该 JWT 提前失效；撤销有效 `refresh_token` 会立即使其失效并阻止后续静默续期。",
    ],
    revokeCurlTitle: "cURL 撤销 Refresh Token 示例",
  },
};
