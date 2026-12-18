import { CopyOutlined, PlayCircleOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Typography,
  message,
} from "antd";
import { useState } from "react";
import { getPreferredBackendOrigin } from "../../../../api/client";
import { copyTextToClipboard } from "../../../../utils/clipboard";
import { useAdminI18n } from "../../i18n";
import {
  simulateGatewayPolicy,
  type GatewaySimulationDecision,
} from "../../services/gatewayApi";
import type { GatewayProxyMode, ScopeDefinition } from "../../types";

type GatewayIntegrationModalProps = {
  open: boolean;
  defaultTab: "snippets" | "simulate";
  proxyMode: GatewayProxyMode;
  scopes: ScopeDefinition[];
  apiPrefix?: string;
  verifyPath?: string;
  onClose: () => void;
};

export function GatewayIntegrationModal({
  open,
  defaultTab,
  proxyMode,
  scopes,
  apiPrefix = "/admin",
  verifyPath = "/api/gateway/verify",
  onClose,
}: GatewayIntegrationModalProps) {
  const { t } = useAdminI18n();
  const [messageApi, contextHolder] = message.useMessage();
  const [simulating, setSimulating] = useState(false);
  const [decision, setDecision] = useState<GatewaySimulationDecision | null>(
    null,
  );
  const [simForm] = Form.useForm<{
    method: string;
    path: string;
    scopes?: string[];
    claims_text?: string;
  }>();

  const backendOrigin = getPreferredBackendOrigin();
  const verifyURL = `${backendOrigin}${verifyPath}`;

  const nginxSnippet = `# 1. Internal auth subrequest to MySSO (requires Proxy Mode = Nginx)
location = /_mysso_auth {
    internal;
    proxy_pass ${verifyURL};
    proxy_pass_request_body off;
    proxy_set_header Content-Length "";
    proxy_set_header Authorization $http_authorization;
    proxy_set_header X-Original-Method $request_method;
    proxy_set_header X-Original-URI $request_uri;
    proxy_set_header X-Gateway-Secret "YOUR_GATEWAY_SHARED_SECRET";
}

# 2. Protected upstream API route
location /api/protected/ {
    auth_request /_mysso_auth;
    auth_request_set $mysso_user_id $upstream_http_x_mysso_user_id;
    auth_request_set $mysso_email $upstream_http_x_mysso_email;
    auth_request_set $mysso_role $upstream_http_x_mysso_role;
    auth_request_set $mysso_org_id $upstream_http_x_mysso_org_id;
    auth_request_set $mysso_scopes $upstream_http_x_mysso_scopes;

    proxy_set_header X-MySSO-User-Id $mysso_user_id;
    proxy_set_header X-MySSO-Email $mysso_email;
    proxy_set_header X-MySSO-Role $mysso_role;
    proxy_set_header X-MySSO-Org-Id $mysso_org_id;
    proxy_set_header X-MySSO-Scopes $mysso_scopes;
    proxy_pass http://your-upstream-service:9000;
}`;

  const traefikSnippet = `# Requires Proxy Mode = Traefik / Caddy
# Never place X-Gateway-Secret in authRequestHeaders; inject it via customRequestHeaders middleware!
http:
  middlewares:
    mysso-gateway-secret:
      headers:
        customRequestHeaders:
          X-Gateway-Secret: "YOUR_GATEWAY_SHARED_SECRET"
    mysso-forward-auth:
      forwardAuth:
        address: "${verifyURL}"
        trustForwardHeader: false
        authRequestHeaders:
          - "Authorization"
        authResponseHeaders:
          - "X-MySSO-User-Id"
          - "X-MySSO-Email"
          - "X-MySSO-Role"
          - "X-MySSO-Org-Id"
          - "X-MySSO-Client-Id"
          - "X-MySSO-Scopes"
          - "X-MySSO-Policy-Id"`;

  const isHttpsVerify = verifyURL.startsWith("https://");
  const apacheSnippet = `# Requires Proxy Mode = Nginx (X-Original-Method / X-Original-URI)
# Modules required: mod_proxy, mod_proxy_http, mod_headers, mod_lua (${isHttpsVerify ? "luasec" : "luasocket"})
# 1. Apache VirtualHost config
<Location "/api/protected/">
    # Prevent clients from spoofing trusted identity headers
    RequestHeader unset X-MySSO-User-Id
    RequestHeader unset X-MySSO-Email
    RequestHeader unset X-MySSO-Role
    RequestHeader unset X-MySSO-Org-Id
    RequestHeader unset X-MySSO-Client-Id
    RequestHeader unset X-MySSO-Scopes
    RequestHeader unset X-MySSO-Policy-Id

    LuaHookAccessChecker /etc/apache2/mysso_auth.lua check_mysso_auth
    ProxyPass "http://your-upstream-service:9000/api/protected/"
    ProxyPassReverse "http://your-upstream-service:9000/api/protected/"
</Location>

# 2. /etc/apache2/mysso_auth.lua
local http = require("${isHttpsVerify ? "ssl.https" : "socket.http"}")
local ltn12 = require("ltn12")

function check_mysso_auth(r)
    local auth = r.headers_in["Authorization"] or ""
    if auth == "" then
        return 401
    end
    local _, status, resp_headers = http.request({
        url = "${verifyURL}",
        method = "GET",
        headers = {
            ["Authorization"] = auth,
            ["X-Original-Method"] = r.method,
            ["X-Original-URI"] = r.unparsed_uri,
            ["X-Gateway-Secret"] = "YOUR_GATEWAY_SHARED_SECRET",
        },
        sink = ltn12.sink.null(),
    })
    if status == 200 then
        if resp_headers then
            for _, h in ipairs({
                "x-mysso-user-id", "x-mysso-email", "x-mysso-role",
                "x-mysso-org-id", "x-mysso-client-id", "x-mysso-scopes", "x-mysso-policy-id"
            }) do
                if resp_headers[h] then
                    r.headers_in[h] = resp_headers[h]
                end
            end
        end
        return apache2.OK
    end
    return (status == 401 or status == 403) and status or 503
end`;

  async function copyText(text: string) {
    const copied = await copyTextToClipboard(text);
    if (copied) {
      messageApi.success(t("admin.gatewayCopied"));
    } else {
      messageApi.error(t("admin.gatewayCopyFailed"));
    }
  }

  async function runSimulation(values: {
    method: string;
    path: string;
    scopes?: string[];
    claims_text?: string;
  }) {
    setSimulating(true);
    try {
      const forbiddenKeys = new Set(["__proto__", "constructor", "prototype"]);
      const parsedClaims: Record<string, unknown> = Object.assign(
        Object.create(null) as Record<string, unknown>,
        { sub: "sim-user" },
      );
      const lines = (values.claims_text || "")
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean);
      for (const line of lines) {
        const idx = line.indexOf("=");
        const rawKey = idx > 0 ? line.slice(0, idx).trim() : line;
        if (!rawKey || forbiddenKeys.has(rawKey)) {
          continue;
        }
        parsedClaims[rawKey] =
          idx > 0 ? line.slice(idx + 1).trim() : "present";
      }
      const res = await simulateGatewayPolicy(
        {
          method: values.method,
          path: values.path,
          scopes: values.scopes || [],
          claims: parsedClaims,
        },
        apiPrefix,
      );
      setDecision(res.decision);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.gatewaySimulateFailed"),
      );
    } finally {
      setSimulating(false);
    }
  }

  const isSimulate = defaultTab === "simulate";

  return (
    <Modal
      open={open}
      title={
        isSimulate
          ? t("admin.gatewayPolicySimulator")
          : t("admin.gatewayIntegrationSnippets")
      }
      width="min(720px, calc(100vw - 24px))"
      footer={null}
      destroyOnHidden
      onCancel={() => {
        setDecision(null);
        onClose();
      }}
    >
      {contextHolder}
      {isSimulate ? (
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Form
            form={simForm}
            layout="vertical"
            initialValues={{
              method: "GET",
              path: "/api/gateway/protected",
              scopes: ["gateway.read"],
              claims_text: "sub=user-1\nrole=user",
            }}
            onFinish={(values) => void runSimulation(values)}
          >
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
                gap: 12,
              }}
            >
              <Form.Item
                name="method"
                label="Method"
                rules={[{ required: true }]}
              >
                <Select
                  options={[
                    "GET",
                    "POST",
                    "PUT",
                    "PATCH",
                    "DELETE",
                    "HEAD",
                    "OPTIONS",
                  ].map((m) => ({ value: m, label: m }))}
                />
              </Form.Item>
              <Form.Item
                name="path"
                label="Path"
                rules={[{ required: true }]}
              >
                <Input placeholder="/api/orders/123" />
              </Form.Item>
            </div>
            <Form.Item name="scopes" label="Token Scopes">
              <Select
                mode="tags"
                allowClear
                options={scopes.map((s) => ({
                  value: s.key,
                  label: s.key,
                }))}
              />
            </Form.Item>
            <Form.Item
              name="claims_text"
              label={t("admin.gatewaySimulateClaimsLabel")}
              extra={t("admin.gatewaySimulateClaimsHint")}
            >
              <Input.TextArea
                rows={3}
                placeholder="role=admin&#10;org_id=org_123"
              />
            </Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              icon={<PlayCircleOutlined />}
              loading={simulating}
            >
              {t("admin.gatewayRunSimulation")}
            </Button>
          </Form>

          {decision ? (
            <Alert
              type={decision.allowed ? "success" : "error"}
              showIcon
              message={
                decision.allowed
                  ? t("admin.gatewaySimAllowed")
                  : t("admin.gatewaySimDenied")
              }
              description={
                <div>
                  <div>
                    {decision.matched
                      ? t("admin.gatewaySimMatchedPolicy", {
                          name: decision.policy_name || decision.policy_id || "",
                        })
                      : t("admin.gatewaySimNoMatchedPolicy")}
                  </div>
                  {decision.reason ? (
                    <div style={{ marginTop: 4 }}>
                      {t("admin.gatewaySimReason")}: {decision.reason}
                    </div>
                  ) : null}
                </div>
              }
            />
          ) : null}
        </Space>
      ) : (
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Alert
            type="info"
            showIcon
            message={t("admin.gatewayVerifyEndpointTitle")}
            description={
              <div>
                <div>
                  {t("admin.gatewayVerifyEndpointDesc", {
                    url: verifyURL,
                  })}
                </div>
                <div style={{ marginTop: 4 }}>
                  {t("admin.gatewayCurrentProxyModeNotice", {
                    mode:
                      proxyMode === "traefik_caddy"
                        ? t("admin.gatewayProxyModeTraefikCaddy")
                        : t("admin.gatewayProxyModeNginx"),
                  })}
                </div>
              </div>
            }
          />
          <div>
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                marginBottom: 8,
              }}
            >
              <Typography.Text strong>Nginx (auth_request)</Typography.Text>
              <Button
                size="small"
                icon={<CopyOutlined />}
                onClick={() => void copyText(nginxSnippet)}
              >
                {t("admin.gatewayCopySnippet")}
              </Button>
            </div>
            <pre
              style={{
                margin: 0,
                padding: 12,
                borderRadius: 8,
                background: "#0f172a",
                color: "#e2e8f0",
                fontSize: 12,
                overflowX: "auto",
                overflowY: "hidden",
              }}
            >
              {nginxSnippet}
            </pre>
          </div>
          <div>
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                marginBottom: 8,
              }}
            >
              <Typography.Text strong>Traefik (ForwardAuth)</Typography.Text>
              <Button
                size="small"
                icon={<CopyOutlined />}
                onClick={() => void copyText(traefikSnippet)}
              >
                {t("admin.gatewayCopySnippet")}
              </Button>
            </div>
            <pre
              style={{
                margin: 0,
                padding: 12,
                borderRadius: 8,
                background: "#0f172a",
                color: "#e2e8f0",
                fontSize: 12,
                overflowX: "auto",
                overflowY: "hidden",
              }}
            >
              {traefikSnippet}
            </pre>
          </div>
          <div>
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                marginBottom: 8,
              }}
            >
              <Typography.Text strong>Apache httpd (mod_lua + mod_proxy)</Typography.Text>
              <Button
                size="small"
                icon={<CopyOutlined />}
                onClick={() => void copyText(apacheSnippet)}
              >
                {t("admin.gatewayCopySnippet")}
              </Button>
            </div>
            <pre
              style={{
                margin: 0,
                padding: 12,
                borderRadius: 8,
                background: "#0f172a",
                color: "#e2e8f0",
                fontSize: 12,
                overflowX: "auto",
                overflowY: "hidden",
              }}
            >
              {apacheSnippet}
            </pre>
          </div>
        </Space>
      )}
    </Modal>
  );
}
