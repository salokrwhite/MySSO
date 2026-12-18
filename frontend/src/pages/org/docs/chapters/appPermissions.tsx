import { Space } from "antd";
import type { HelpDocItem } from "../../../user/help/types";
import {
  DocBullets,
  DocCallout,
  DocCode,
  DocParagraphs,
  DocSteps,
  DocSubHeading,
  DocTable,
  mdCallout,
  mdCode,
  mdList,
  mdOrderedList,
  mdTable,
  type ManualContext,
  type SimpleTableColumn,
} from "./shared";

export function buildAppPermissionsDoc(ctx: ManualContext): HelpDocItem {
  const { t, endpoints } = ctx;
  const k = (path: string) => t(`docsManual.appPermissions.${path}`);

  // Section 1: 3-layer App RBAC model
  const modelColumns: SimpleTableColumn[] = [
    { key: "layer", title: k("model.colLayer"), width: 190 },
    { key: "fields", title: k("model.colFields"), width: 280 },
    { key: "desc", title: k("model.colDesc") },
  ];
  const modelRows = [
    {
      layer: k("model.layerResource"),
      fields: k("model.fieldsResource"),
      desc: k("model.descResource"),
    },
    {
      layer: k("model.layerRole"),
      fields: k("model.fieldsRole"),
      desc: k("model.descRole"),
    },
    {
      layer: k("model.layerBinding"),
      fields: k("model.fieldsBinding"),
      desc: k("model.descBinding"),
    },
  ];

  const constraintBullets = [
    k("model.constraintsBullets.b1"),
    k("model.constraintsBullets.b2"),
    k("model.constraintsBullets.b3"),
  ];

  // Section 2: User-context query GET /api/app/permissions
  const userApiColumns: SimpleTableColumn[] = [
    { key: "prop", title: k("userApi.colProp"), width: 190 },
    { key: "value", title: k("userApi.colValue") },
  ];
  const userApiRows = [
    { prop: k("userApi.propEndpoint"), value: `\`${endpoints.appPermissionsURL}\`` },
    { prop: k("userApi.propMethod"), value: "`GET`" },
    { prop: k("userApi.propAuth"), value: k("userApi.valAuth") },
    { prop: k("userApi.propM2M"), value: k("userApi.valM2M") },
    { prop: k("userApi.propApp"), value: k("userApi.valApp") },
    { prop: k("userApi.propRateLimit"), value: k("userApi.valRateLimit") },
  ];

  const userApiCurl = `curl -sS -X GET "${endpoints.appPermissionsURL}" \\
  -H "Authorization: Bearer <user_access_token>"`;

  // Section 3: Server-to-server query GET /api/app/users/{userId}/permissions
  const serverApiColumns: SimpleTableColumn[] = [
    { key: "prop", title: k("serverApi.colProp"), width: 190 },
    { key: "value", title: k("serverApi.colValue") },
  ];
  const serverApiRows = [
    {
      prop: k("serverApi.propEndpoint"),
      value: `\`GET ${endpoints.appM2MPermissionsURL}\``,
    },
    { prop: k("serverApi.propPathParam"), value: k("serverApi.valPathParam") },
    {
      prop: k("serverApi.propErrorBehavior"),
      value: k("serverApi.valErrorBehavior"),
    },
    { prop: k("serverApi.propRateLimit"), value: k("serverApi.valRateLimit") },
  ];

  const authMethodColumns: SimpleTableColumn[] = [
    { key: "priority", title: k("serverApi.colPriority"), width: 90 },
    { key: "method", title: k("serverApi.colMethod"), width: 180 },
    { key: "header", title: k("serverApi.colHeader"), width: 320, code: true },
    { key: "recommend", title: k("serverApi.colRecommend") },
  ];
  const authMethodRows = [
    {
      priority: "1",
      method: k("serverApi.m1Name"),
      header: "Authorization: Bearer <m2m_access_token>",
      recommend: k("serverApi.m1Rec"),
    },
    {
      priority: "2",
      method: k("serverApi.m2Name"),
      header: "Authorization: Basic base64(client_id:client_secret)",
      recommend: k("serverApi.m2Rec"),
    },
    {
      priority: "3",
      method: k("serverApi.m3Name"),
      header: "X-Client-Id + X-Client-Secret",
      recommend: k("serverApi.m3Rec"),
    },
  ];

  const serverApiCurl = `# 1. M2M Bearer Token (Recommended)
curl -sS -X GET "${endpoints.appM2MPermissionsURL}" \\
  -H "Authorization: Bearer <m2m_access_token>"

# 2. HTTP Basic Auth (client_id:client_secret)
curl -sS -X GET "${endpoints.appM2MPermissionsURL}" \\
  -u "<client_id>:<client_secret>"

# 3. Custom Client Headers
curl -sS -X GET "${endpoints.appM2MPermissionsURL}" \\
  -H "X-Client-Id: <client_id>" \\
  -H "X-Client-Secret: <client_secret>"`;

  // Section 4: Response payload contract
  const respColumns: SimpleTableColumn[] = [
    { key: "field", title: k("response.colField"), width: 240, code: true },
    { key: "type", title: k("response.colType"), width: 180, code: true },
    { key: "desc", title: k("response.colDesc") },
  ];
  const respRows = [
    { field: "app_id", type: "string", desc: k("response.fAppId") },
    { field: "client_id", type: "string", desc: k("response.fClientId") },
    { field: "user_id", type: "string", desc: k("response.fUserId") },
    { field: "roles", type: "AppRoleSummary[]", desc: k("response.fRoles") },
    { field: "permissions", type: "string[]", desc: k("response.fPermissions") },
    {
      field: "resource_tree",
      type: "AppResourceNode[]",
      desc: k("response.fResourceTree"),
    },
    {
      field: "resource_tree[].id / app_id / parent_id",
      type: "string",
      desc: k("response.fNodeId"),
    },
    {
      field: "resource_tree[].type",
      type: '"menu" | "button" | "api"',
      desc: k("response.fNodeType"),
    },
    {
      field: "resource_tree[].code / name",
      type: "string",
      desc: k("response.fNodeCodeName"),
    },
    {
      field: "resource_tree[].http_method / path",
      type: "string (optional)",
      desc: k("response.fNodeHttp"),
    },
    {
      field: "resource_tree[].sort_order / enabled",
      type: "number / boolean",
      desc: k("response.fNodeSort"),
    },
    {
      field: "resource_tree[].meta_json",
      type: "string (optional)",
      desc: k("response.fNodeMeta"),
    },
    {
      field: "resource_tree[].created_at / updated_at",
      type: "string (RFC3339)",
      desc: k("response.fNodeTimestamps"),
    },
    {
      field: "resource_tree[].children",
      type: "AppResourceNode[] (optional)",
      desc: k("response.fNodeChildren"),
    },
  ];

  const responseJson = JSON.stringify(
    {
      app_id: "app_0195c8a2-aaaa-7000-8000-000000000010",
      client_id: "app_crm_web",
      user_id: "u_0195c8a2-7b4d-7f10-8a11-4f8e9d2a1b3c",
      roles: [
        {
          id: "arole_01J9X2A0000000000000000001",
          code: "auditor",
          name: "Auditor",
        },
        {
          id: "arole_01J9X2A0000000000000000002",
          code: "order_manager",
          name: "Order Manager",
        },
      ],
      permissions: [
        "order:menu",
        "order:list",
        "order:export:btn",
        "order:export:api",
      ],
      resource_tree: [
        {
          id: "res_order_root",
          app_id: "app_0195c8a2-aaaa-7000-8000-000000000010",
          parent_id: "",
          code: "order:menu",
          name: "Orders",
          type: "menu",
          sort_order: 10,
          enabled: true,
          meta_json: '{"route":"/orders","icon":"shopping-cart"}',
          created_at: "2025-03-01T08:00:00Z",
          updated_at: "2025-03-01T08:00:00Z",
          children: [
            {
              id: "res_order_list",
              app_id: "app_0195c8a2-aaaa-7000-8000-000000000010",
              parent_id: "res_order_root",
              code: "order:list",
              name: "List Orders",
              type: "api",
              http_method: "GET",
              path: "/api/orders",
              sort_order: 1,
              enabled: true,
              created_at: "2025-03-01T08:00:00Z",
              updated_at: "2025-03-01T08:00:00Z",
            },
            {
              id: "res_order_export_btn",
              app_id: "app_0195c8a2-aaaa-7000-8000-000000000010",
              parent_id: "res_order_root",
              code: "order:export:btn",
              name: "Export Orders Button",
              type: "button",
              sort_order: 2,
              enabled: true,
              meta_json: '{"danger":false}',
              created_at: "2025-03-01T08:00:00Z",
              updated_at: "2025-03-01T08:00:00Z",
            },
            {
              id: "res_order_export_api",
              app_id: "app_0195c8a2-aaaa-7000-8000-000000000010",
              parent_id: "res_order_root",
              code: "order:export:api",
              name: "Export Orders API",
              type: "api",
              http_method: "POST",
              path: "/api/orders/export",
              sort_order: 3,
              enabled: true,
              created_at: "2025-03-01T08:00:00Z",
              updated_at: "2025-03-01T08:00:00Z",
            },
          ],
        },
      ],
    },
    null,
    2,
  );

  // Section 5: Caching strategy & gateway truncation fallback
  const cachingSteps = [
    k("caching.steps.s1"),
    k("caching.steps.s2"),
    k("caching.steps.s3"),
  ];

  return {
    id: "app-permissions",
    title: t("menu.docsAppPermissions"),
    sections: [
      {
        id: "model",
        heading: k("model.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("model.p1")]} />
            <DocTable columns={modelColumns} rows={modelRows} />
            <DocSubHeading>{k("model.constraintsTitle")}</DocSubHeading>
            <DocBullets items={constraintBullets} />
            <DocCallout
              type="info"
              title={k("model.previewTitle")}
              description={k("model.previewDesc")}
            />
          </Space>
        ),
        markdown: [
          k("model.p1"),
          mdTable(modelColumns, modelRows),
          `### ${k("model.constraintsTitle")}`,
          mdList(constraintBullets),
          mdCallout(k("model.previewTitle"), k("model.previewDesc")),
        ].join("\n\n"),
      },
      {
        id: "user-api",
        heading: k("userApi.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("userApi.p1")]} />
            <DocTable columns={userApiColumns} rows={userApiRows} />
            <DocCode
              title={k("userApi.curlTitle")}
              language="bash"
              code={userApiCurl}
            />
          </Space>
        ),
        markdown: [
          k("userApi.p1"),
          mdTable(userApiColumns, userApiRows),
          mdCode("bash", userApiCurl),
        ].join("\n\n"),
      },
      {
        id: "server-api",
        heading: k("serverApi.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("serverApi.p1")]} />
            <DocTable columns={serverApiColumns} rows={serverApiRows} />
            <DocSubHeading>{k("serverApi.authTitle")}</DocSubHeading>
            <DocTable columns={authMethodColumns} rows={authMethodRows} />
            <DocCode
              title={k("serverApi.curlTitle")}
              language="bash"
              code={serverApiCurl}
            />
          </Space>
        ),
        markdown: [
          k("serverApi.p1"),
          mdTable(serverApiColumns, serverApiRows),
          `### ${k("serverApi.authTitle")}`,
          mdTable(authMethodColumns, authMethodRows),
          mdCode("bash", serverApiCurl),
        ].join("\n\n"),
      },
      {
        id: "response-contract",
        heading: k("response.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("response.p1")]} />
            <DocTable columns={respColumns} rows={respRows} />
            <DocCallout
              type="warning"
              title={k("response.treeSemanticsTitle")}
              description={k("response.treeSemanticsDesc")}
            />
            <DocCode
              title={k("response.jsonTitle")}
              language="json"
              code={responseJson}
            />
          </Space>
        ),
        markdown: [
          k("response.p1"),
          mdTable(respColumns, respRows),
          mdCallout(
            k("response.treeSemanticsTitle"),
            k("response.treeSemanticsDesc"),
          ),
          mdCode("json", responseJson),
        ].join("\n\n"),
      },
      {
        id: "caching-fallback",
        heading: k("caching.heading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs items={[k("caching.p1")]} />
            <DocSubHeading>{k("caching.patternsTitle")}</DocSubHeading>
            <DocSteps items={cachingSteps} />
            <DocCallout
              type="info"
              title={k("caching.ttlCalloutTitle")}
              description={k("caching.ttlCalloutDesc")}
            />
          </Space>
        ),
        markdown: [
          k("caching.p1"),
          `### ${k("caching.patternsTitle")}`,
          mdOrderedList(cachingSteps),
          mdCallout(k("caching.ttlCalloutTitle"), k("caching.ttlCalloutDesc")),
        ].join("\n\n"),
      },
    ],
  };
}
