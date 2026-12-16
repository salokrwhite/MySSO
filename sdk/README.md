# MySSO SDK Examples

这个目录放的是“其他系统如何接入 MySSO”的示例代码，重点演示标准 OIDC / OAuth 2.0 授权码 + PKCE（`S256`）流程。

## 当前推荐接入方式

1. 在 MySSO 组织工作台「应用接入」中创建应用，保存 `client_id` 与 `client_secret`，并配置精确的 `redirect_uri` 与 `post_logout_redirect_uri`
2. 在应用配置中勾选实际需要申请的 `scope`（至少包含 `openid`）
3. 等待管理员审核应用通过
4. 第三方系统把用户浏览器重定向到：

```text
GET {MyssoBase}/oauth2/authorize
```

常用参数：

- `client_id`
- `redirect_uri`
- `response_type=code`
- `scope=openid profile email`（按需追加 `phone`、`country`、`role`、`gateway.read`、`org`、`groups`、`roles`）
- `state`
- `nonce`
- `code_challenge`
- `code_challenge_method=S256`

5. 回调页收到 `code` 后，第三方系统后端向：

```text
POST {MyssoBase}/oauth2/token
```

提交表单参数（支持 `client_secret_post` 或 `client_secret_basic`）：

- `grant_type=authorization_code`
- `client_id` / `client_secret`
- `code`
- `redirect_uri`
- `code_verifier`

6. 响应返回（标准授权码模式默认签发 `refresh_token`，无需 `offline_access`；每次刷新都会轮换新的 `refresh_token` 并启用重用检测）：

- `access_token`
- `id_token`（建议通过 JWKS 校验签名、`iss`、`aud`、`exp`、`nonce`）
- `refresh_token`

7. 常用配套端点：

- `GET /.well-known/openid-configuration` — OIDC Discovery
- `GET /.well-known/jwks.json` — RS256 公钥集
- `GET /oauth2/userinfo` — 使用 `Authorization: Bearer <access_token>` 读取用户信息
- `POST /oauth2/revoke` — 撤销 `refresh_token`（需机密客户端认证）
- `POST /api/gateway/introspect` — 在线内省 `access_token` 状态（需机密客户端认证，校验 `azp` 与实时封禁/成员状态）
- `GET /oauth2/logout` — 浏览器单点退出（推荐携带 `id_token_hint` 与 `post_logout_redirect_uri`）
- `GET` / `POST /api/gateway/verify` 与 `/api/orgs/{orgId}/gateway/verify` — 反向代理（Nginx / Traefik / Caddy / Apache）外部鉴权接口（响应头包含 `X-MySSO-Token-Use: user | client_credentials`）

## OpenAPI / M2M（`client_credentials`）接入

针对无最终用户参与的后端服务间调用、定时任务或 OpenAPI 集成：

1. 在管理后台或组织工作台「网关策略 → API 资源 (OpenAPI / M2M)」中注册目标服务标识（`audience`，例如 `https://api.example.com/orders`）及允许的 `scopes`。
2. 在「应用接入」中勾选 `client_credentials` 授权模式并绑定允许访问的 API 资源（纯 M2M 应用无需填写 `redirect_uri` 与 `openid` Scope）。
3. 后端直接向 `POST {MyssoBase}/oauth2/token` 换取 Access Token：

```bash
curl -X POST "{MyssoBase}/oauth2/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=client_credentials" \
  -d "client_id=your-client-id" \
  -d "client_secret=your-client-secret" \
  -d "audience=https://api.example.com/orders" \
  -d "scope=gateway.read"
```

4. 响应仅包含 `access_token`（含 `token_use=client_credentials`、`gty=client_credentials`、`sub=client:<client_id>`、`aud=<audience>`），不可用于调用 `/oauth2/userinfo`；网关策略可配置 `allowed_token_types` 与 `required_audience` 实现精确隔离。重置 `client_secret` 或禁用 API 资源后，旧 M2M Token 在网关侧立即失效。

## 内置 Scope 与主要 Claims 速查

| Scope | 返回的主要 Claims（`id_token` / `/oauth2/userinfo`） |
| --- | --- |
| `openid` | `sub`（必选，推荐作为第三方唯一绑定主键） |
| `profile` | `name`、`gender`、`picture`、`locale`（非空时返回） |
| `email` | `email`、`email_verified` |
| `phone` | `phone` |
| `country` | `country` |
| `role` | `role`（平台角色） |
| `gateway.read` | 用于访问受 `gateway.read` 保护的网关/API 资源 |
| `org` | `org_id`、`org_slug`、`org_name`、`org_departments`（需处于组织身份上下文） |
| `groups` | `org_id`、`org_groups`（需处于组织身份上下文） |
| `roles` | `org_id`、`org_roles`（需处于组织身份上下文） |

## 下游应用统一权限中心 API

在组织工作台或管理后台的「应用权限中心」中配置好应用的 **资源树（菜单 / 按钮 / API）**、**应用角色** 与 **角色分配（用户 / 用户组 / 部门）** 后，业务系统可通过以下接口获取用户的实时权限集与资源树：

1. **用户态查询当前用户权限**（使用用户的 OAuth2 `access_token`）：

```bash
curl -H "Authorization: Bearer <USER_ACCESS_TOKEN>" \
  https://<your-mysso-domain>/api/app/permissions
```

2. **服务端按用户 ID 查询**（使用 `client_credentials` M2M Token 或 `client_id:client_secret` Basic Auth）：

```bash
curl -u "<CLIENT_ID>:<CLIENT_SECRET>" \
  https://<your-mysso-domain>/api/app/users/<USER_ID>/permissions
```

返回结构示例：

```json
{
  "app_id": "app_01J...",
  "client_id": "your-client-id",
  "user_id": "usr_01J...",
  "roles": [
    { "id": "arole_01J...", "code": "order_manager", "name": "Order Manager" }
  ],
  "permissions": ["order:menu", "order:list", "order:approve"],
  "resource_tree": [
    {
      "id": "ares_01J...",
      "code": "order:menu",
      "name": "Orders",
      "type": "menu",
      "path": "/orders",
      "sort_order": 1,
      "enabled": true,
      "children": [
        {
          "id": "ares_01K...",
          "code": "order:approve",
          "name": "Approve Order",
          "type": "button",
          "sort_order": 1,
          "enabled": true
        }
      ]
    }
  ]
}
```

此外，在网关策略中配置 `required_app_permissions` 即可在反向代理层拦截无权请求，并在放行时向下游透传 `X-MySSO-App-Roles` 与 `X-MySSO-App-Permissions` 请求头；当两者任一超过 2048 字节时，网关会返回 `X-MySSO-App-Permissions-Truncated: true`，提示下游服务改调 `/api/app/permissions` 拉取完整权限集。

> 访问控制优先级说明：用户级 ACL 遵循 **Deny（拒绝） > Allow（允许例外） > 应用访问范围 / 用户组规则**。

## 示例列表

- `node-express/` Node.js + Express
- `python-flask/` Python + Flask
- `php/` PHP 原生示例
- `java-springboot/` Java + Spring Boot
- `spa-backend/` 前后端分离 SPA + 后端 API 示例

这些示例都偏“最小可运行思路”，方便你给不同技术栈的业务方对接参考。
