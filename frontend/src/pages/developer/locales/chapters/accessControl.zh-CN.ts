export const accessControlZh = {
  priorityHeading: "五层访问裁决优先级",
  priorityIntro:
    "MySSO 在每一次 `/oauth2/authorize` 授权请求、`/oauth2/token`（Refresh Token 刷新）以及网关鉴权校验中，均按严格的五层优先级从高到低裁决访问权限。高优先级规则一旦命中拒绝，低优先级放行配置将不生效。",
  priorityColOrder: "优先级",
  priorityColLayer: "规则层级",
  priorityColConsole: "控制台配置入口",
  priorityColBehavior: "裁决逻辑与拒绝行为",
  priorityRow1Order: "第 1 层（最高）",
  priorityRow1Layer: "托管账号约束（Managed Account）",
  priorityRow1Console: "`成员与邀请` / `组织设置`",
  priorityRow1Behavior:
    "组织创建的企业托管账号严格绑定至所属组织的生命周期与登录策略：未验证邮箱的托管账号（`!email_verified`）仅允许访问其 `HomeOrgID` 归属应用与第一方门户；托管账号禁止使用标准密码/邮箱 OTP/短信 OTP 登录，必须通过组织登录入口（`/login?tab=org` 或 `/login?tab=org_email`）、Passkey 或组织免密链接登录。组织停用或账号受限时直接拒绝授权与刷新（`access_denied` / `401`）。",
  priorityRow2Order: "第 2 层",
  priorityRow2Layer: "组织状态与安全策略",
  priorityRow2Console: "`组织设置` / `成员与邀请`",
  priorityRow2Behavior:
    "校验组织启用状态、成员活跃状态、`restrict_app_login_to_org`（要求为本组织活跃成员，且 `/oauth2/authorize` 阶段还要求当前会话 `session.ActiveOrgID == orgID`）以及 `require_mfa`（校验 `UserHasMFAOrPasskey`，且在授权与刷新阶段校验会话/令牌 ACR 属于 MFA 或 Passkey 强认证）。不满足时引导重认证或返回 `access_denied` / `401`。",
  priorityRow3Order: "第 3 层",
  priorityRow3Layer: "单用户应用 ACL（`Deny` > `Allow`）",
  priorityRow3Console: "`应用接入` → 目标应用 → `用户访问控制`",
  priorityRow3Behavior:
    "`AppUserACL` 支持配置可选的未来过期时间 `expires_at`。显式 `Deny` 优先阻断所有低层放行（且禁止对组织所有者 `Owner` 设置 `Deny`）；显式 `Allow` 会同时短路跳过第 4 层历史应用封禁与第 5 层 `access_scope` 限制（但仍须通过第 1–2 层约束）。",
  priorityRow4Order: "第 4 层",
  priorityRow4Layer: "历史应用封禁记录（Legacy App Ban）",
  priorityRow4Console: "平台历史封禁记录",
  priorityRow4Behavior:
    "针对兼容历史数据的单应用封禁记录，未被第 3 层显式 `Allow` 短路时即拦截授权与 Refresh Token 刷新，返回 `access_denied` 或令牌失效。",
  priorityRow5Order: "第 5 层（基础）",
  priorityRow5Layer: "应用访问范围（`access_scope`）与自定义用户组",
  priorityRow5Console: "`应用接入` / `自定义用户组`",
  priorityRow5Behavior:
    "支持三种范围：`all_users`（全部平台用户）、`org_members`（所属组织活跃成员）、`restricted_groups`（仅限绑定在 `自定义用户组` 中的成员；注意当 `restricted_groups` 绑定 0 个用户组时默认拒绝所有人）。不命中即拒绝。",
  priorityCalloutTitle: "核心覆盖原则",
  priorityCalloutDesc:
    "单用户 ACL 的 `Deny` 优先级高于 `Allow` 与一切用户组（且不可作用于组织 Owner）；单用户 `Allow` 可同时短路第 4 层历史封禁与第 5 层 `access_scope` / `restricted_groups`，但永远无法绕过第 1 层托管账号约束与第 2 层组织状态及 MFA 策略。",

  policiesHeading: "组织登录策略在各链路上的生效差异",
  policiesIntro:
    "管理员在 `组织设置` 中配置的安全策略并非在所有协议链路上完全同构。下表列出各项策略在授权入口、Refresh Token 刷新以及网关实时校验中的实际执行差异，便于业务设计会话过期与重认证策略。",
  policiesColItem: "组织安全策略项",
  policiesColAuthorize: "登录与授权（`/oauth2/authorize`）",
  policiesColRefresh: "令牌刷新（`/oauth2/token`）",
  policiesColGateway: "网关校验与自省（`网关策略` / Introspect）",
  policiesRowMfaItem: "强制 MFA（`require_mfa`）",
  policiesRowMfaAuthorize:
    "校验 `UserHasMFAOrPasskey` 与当前会话是否具备 MFA/Passkey 强认证 ACR；未满足时交互式引导 MFA 升级，携带 `prompt=none` 时返回 `access_denied`。",
  policiesRowMfaRefresh:
    "强制实时校验：若令牌原始 ACR 不属于 MFA/Passkey 或用户不具备 MFA/Passkey，立即吊销并拒绝 Refresh Token。此外，在控制台开启 `require_mfa` 时会立即批量吊销该组织既有的组织 Refresh Token。",
  policiesRowMfaGateway:
    "强制实时校验：活跃组织成员若未启用 MFA/Passkey（`!UserHasMFAOrPasskey`），网关校验直接返回 `401` 拦截；同时校验令牌状态、`access_version` 及网关策略显式 `acr`/Claims 规则。",
  policiesRowMethodsItem: "允许登录方式（4 项组织开关）",
  policiesRowMethodsAuthorize:
    "组织实际提供 4 个登录方式开关：`password`、`magic_link`、`passkey`、`qr_login`（注意：邮箱/短信 OTP 并非组织登录方式策略开关）。在组织登录与交互式 `/oauth2/authorize` 时实时强制拦截禁用方式。",
  policiesRowMethodsRefresh:
    "强制实时校验：当 Refresh Token 携带 `tokenOrgID != \"\"` 且原始认证 ACR 对应的登录方式已被组织禁用时，立即吊销并拒绝该 Refresh Token。",
  policiesRowMethodsGateway:
    "持续校验令牌有效性、组织/成员活跃状态与 `access_version`；不对已签发 Access Token 重复校验登录方式开关。",
  policiesRowIpItem: "IP 白名单（IPv4/IPv6 CIDR）",
  policiesRowIpAuthorize:
    "支持 IPv4 与 IPv6 CIDR 网段；组织所有者（Owner）与平台管理员豁免。在登录与交互式 `/oauth2/authorize` 时严格校验来源 IP；`prompt=none` 静默授权不会重复校验 IP 白名单。",
  policiesRowIpRefresh:
    "收紧 IP 白名单后，既有 Refresh 链路持续校验组织与成员活跃状态及 `access_version`；如需立即踢出旧会话，请同步执行强制下线。",
  policiesRowIpGateway:
    "不重复校验组织 IP 白名单（仅校验组织/成员活跃状态与 `access_version`）；如需网关层来源 IP 限制请在反向代理或边缘防火墙配置。",
  policiesRowTimeItem: "允许登录时段（Login Time Window）",
  policiesRowTimeAuthorize:
    "按 `HH:MM` 起止时间（双端包含，支持跨午夜时段如 `22:00`–`06:00`）、ISO 星期 `1–7`（默认 `1–5`）与 IANA 时区（默认 `Asia/Shanghai`）配置；组织 Owner 与平台管理员豁免。仅在登录与交互式 `/oauth2/authorize` 生效，`prompt=none` 静默授权不重复校验。",
  policiesRowTimeRefresh:
    "新时段策略作用于后续登录与交互式授权；已签发令牌的刷新受组织/成员状态与 `access_version` 管控。",
  policiesRowTimeGateway:
    "不重复校验组织登录时段（仅校验令牌签发状态、组织/成员启用状态与 `access_version`）。",
  policiesRowManagedItem: "企业托管账号（Managed Accounts）",
  policiesRowManagedAuthorize:
    "必须通过组织入口（`/login?tab=org`、`/login?tab=org_email`）、Passkey 或组织免密链接登录（禁止标准密码/邮箱 OTP/短信 OTP）；未验证邮箱（`!email_verified`）仅限访问 `HomeOrgID` 应用与门户。",
  policiesRowManagedRefresh:
    "所属组织停用或托管成员被禁用时，Refresh Token 立即被拒绝。",
  policiesRowManagedGateway:
    "所属组织停用或托管成员被禁用时，自省与网关校验立即返回失效（`401` / `active: false`）。",
  policiesRowRestrictItem: "仅限本组织成员登录应用（`restrict_app_login_to_org`）",
  policiesRowRestrictAuthorize:
    "要求用户为本组织活跃成员，且 `/oauth2/authorize` 阶段要求 `session.ActiveOrgID == orgID`，否则返回 `access_denied`。",
  policiesRowRestrictRefresh:
    "开启该开关时会立即批量吊销既有组织 Refresh Token；成员被移出组织或禁用后，Refresh Token 刷新立即失败。",
  policiesRowRestrictGateway:
    "成员身份失效或 `access_version` 变更后，网关与自省校验立即拦截。",
  policiesNoteTitle: "策略收紧后的即时生效与收口建议",
  policiesNoteDesc:
    "开启 `require_mfa` 或 `restrict_app_login_to_org` 会立即吊销既有组织 Refresh Token；收紧允许登录方式会在下次刷新时拒绝不合规的组织 Refresh Token；而调整 IP 白名单或登录时段不会自动踢出既有浏览器会话，建议配合短有效期 Access Token（15 分钟）并在必要时执行强制下线。",

  lifecycleHeading: "应用审核、敏感变更吊销、委派管理与审计边界",
  lifecycleIntro:
    "在 `应用接入` 中创建或修改组织应用时，应用遵循平台审核生命周期。只有处于 `approved` 状态的应用才能正常发起 OIDC 授权、换取令牌、轮换密钥与使用 M2M 凭证。",
  lifecycleColStatus: "审核状态",
  lifecycleColMeaning: "状态含义",
  lifecycleColEffect: "对授权与令牌的影响",
  lifecycleColAction: "处理建议",
  lifecycleRowPendingStatus: "pending_review",
  lifecycleRowPendingMeaning: "待审核（新建提交或敏感配置变更后自动触发）",
  lifecycleRowPendingEffect:
    "授权与令牌端点拒绝该应用请求（`authorization_code`/`refresh_token` 返回 `400 application not approved`，`client_credentials`/`revoke`/`introspect` 返回 `401 invalid client credentials`）；若由已通过应用回退，旧令牌已自动吊销。",
  lifecycleRowPendingAction: "等待平台管理员审核通过后恢复业务流量。",
  lifecycleRowApprovedStatus: "approved",
  lifecycleRowApprovedMeaning: "已通过审核，正常运行",
  lifecycleRowApprovedEffect: "允许正常执行 OIDC 授权、令牌换取、刷新、密钥轮换、M2M 与网关校验。",
  lifecycleRowApprovedAction: "生产稳定运行；修改敏感配置、收紧访问范围或轮换密钥前请评估令牌影响。",
  lifecycleRowRejectedStatus: "rejected",
  lifecycleRowRejectedMeaning: "审核未通过",
  lifecycleRowRejectedEffect: "禁止发起授权与令牌请求。",
  lifecycleRowRejectedAction: "在 `应用接入` 中查看驳回原因，修正配置后重新提交审核。",
  lifecycleRowDisabledStatus: "disabled",
  lifecycleRowDisabledMeaning: "已禁用",
  lifecycleRowDisabledEffect: "全面阻断该应用的授权、刷新与令牌校验。",
  lifecycleRowDisabledAction: "确认合规与安全无误后重新启用，或下线清理客户端配置。",
  lifecycleWarningTitle: "高危提醒：已上线应用修改敏感配置将立即回退审核并全量吊销旧令牌",
  lifecycleWarningDesc:
    "对已处于 `approved` 状态的组织应用修改以下任一敏感配置时，系统会自动回退为 `pending_review`、递增 `AccessEpoch`，并立即吊销全部既有 Refresh Token 与在线 Access Token：（1）`redirect_uris` 或 `post_logout_redirect_uris`（按数组顺序严格比对，仅调整 URI 顺序也会触发回退与吊销！）；（2）`frontchannel_logout_uri`；（3）开启 `allow_get_session_logout`（仅 `false -> true` 触发，关闭 `true -> false` 不触发）；（4）`scopes`、`grant_types`、`allowed_audiences`；（5）放宽 `access_scope`（例如从 `restricted_groups` 放宽至 `org_members` / `all_users`）。",
  lifecycleNonRevertSubHeading: "不回退审核但仍会失效令牌的变更操作",
  lifecycleNonRevertBullets: [
    "收紧 `access_scope` 或修改 `access-groups` 绑定分组：不会将应用回退为 `pending_review`，但仍会递增 `AccessEpoch` 并立即吊销该应用全部既有 Refresh Token 与已签发 Access Token。",
    "轮换 Client Secret（格式 `sec_<32hex>`）：仅允许在应用处于 `approved` 状态时执行；轮换不会重置审核状态，也不会吊销既有 Refresh Token，但会递增 `AccessEpoch` 使当前已签发的 M2M 与用户 Access Token 在自省与网关校验中立刻失效，请确保业务端及时热更新密钥。",
    "仅修改展示类元数据（应用名称、图标、描述）或关闭 `allow_get_session_logout`（`true -> false`）：既不回退审核，也不吊销令牌。",
  ],
  lifecycleDelegateSubHeading: "委派应用 / 用户组管理员权限边界（`read` / `manage`）",
  lifecycleDelegateBullets: [
    "只读委派（`read`）：可查看所委派应用或用户组的配置详情及该应用范围的操作日志，不可修改配置。",
    "管理委派（`manage`）：可编辑所委派应用配置、轮换 `client_secret`、管理其自定义用户组 / 单用户 ACL / 应用级 RBAC（App RBAC）并查看应用范围操作日志；无权创建或删除应用、无权管理委派关系，也无权配置 `网关策略` 与 `API Resources`。",
  ],
  lifecycleAuditTitle: "审计日志可见范围边界（组织日志 vs 平台审计日志 vs 网关校验）",
  lifecycleAuditDesc:
    "组织控制台的 `操作与访问日志`（`org_access_logs`）仅记录组织侧管理操作（应用增删改、ACL 变更、App RBAC 变更、网关策略 CRUD、成员/用户组/组织设置变更）；OIDC 运行时的授权、令牌签发与刷新事件记录在「平台审计日志」（仅平台管理员可见）；网关实时校验接口（`/api/gateway/verify` 与 `/api/orgs/{orgId}/gateway/verify`）出于高吞吐考虑不写入审计日志，请结合反向代理访问日志与 HTTP 状态码观测。",

  spaCorsHeading: "CORS 限制、纯前端 SPA 架构与用户中心状态",
  spaSubHeading: "CORS 策略与纯前端 SPA（BFF）架构要求",
  spaParagraphs: [
    "出于浏览器安全边界控制，MySSO 的 `/oauth2/token` 端点不会向任意第三方前端域名开放跨站 CORS，且机密客户端（Confidential Client）严禁在浏览器前端代码、环境变量或移动端包体中暴露 `client_secret`。",
  ],
  spaBullets: [
    "单页应用（React / Vue / Angular）与移动端 WebView 必须通过自有业务后端或 BFF（Backend-for-Frontend）接收 `/oauth2/authorize` 回调、在服务端完成授权码换取与 Refresh Token 轮换。",
    "BFF 与浏览器之间使用带有 `HttpOnly`、`Secure` 与合理 `SameSite` 属性的会话 Cookie 维持登录态，避免在 `localStorage` / `sessionStorage` 中明文存放 Access Token 或 Refresh Token。",
    "若需要由浏览器直接发起退出，由前端导航至 BFF 退出接口，再由 BFF 构造 `GET /oauth2/logout` 地址（携带未过期的 `id_token_hint` 或改传 `client_id`）执行 302 重定向。",
  ],
  consentSubHeading: "用户账号中心授权可见性与撤销影响",
  consentParagraphs: [
    "终端用户可在 MySSO 个人账号中心随时查看自己已授权的第三方与组织应用列表，并可自主撤销单个应用的授权（Consent）。业务系统必须将授权撤销视为正常业务分支处理：",
  ],
  consentBullets: [
    "刷新与实时校验失效：用户撤销某应用 Consent 后，该应用下该用户的既有授权关系失效，触发令牌吊销与重新认证。",
    "下次登录重新展示授权确认页：用户再次访问该应用时，`/oauth2/authorize` 将重新展示授权同意页（若请求携带 `prompt=none` 则返回 `consent_required`）。",
    "单点退出兜底降级：Consent 被撤销后，未携带 `id_token_hint` 的 `GET /oauth2/logout` 将无法命中「有效 Consent」免确认条件，而是跳转至退出确认页。",
  ],
};
