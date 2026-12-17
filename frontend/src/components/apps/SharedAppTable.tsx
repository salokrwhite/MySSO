import { Avatar, Card, Checkbox, Empty, Grid, List, Space, Table, Tag, Typography } from "antd";
import type { TableProps } from "antd";
import type { ReactNode } from "react";
import { getPreferredBackendOrigin } from "../../api/client";
import { resolveSafeImageURL } from "../../utils/safeRedirect";
import type { SharedAppAccessScope, SharedAppRecord } from "./types";

export type SharedAppTableLabels = {
  nameColumn: string;
  statusColumn: string;
  accessScopeColumn: string;
  scopesColumn?: string;
  actionsColumn: string;
  orgTagFallback?: string;
  accessScopeAllUsersShort: string;
  accessScopeOrgMembersShort: string;
  accessScopeRestrictedGroupsShort: string;
};

type SharedAppTableProps<T extends SharedAppRecord> = {
  apps: T[];
  loading: boolean;
  labels: SharedAppTableLabels;
  showOrgTag?: boolean;
  scrollX?: number;
  actionsWidth?: number;
  fixedActionsRight?: boolean;
  pagination?: TableProps<T>["pagination"];
  rowSelection?: TableProps<T>["rowSelection"];
  renderStatusTag: (status: string) => ReactNode;
  renderActions: (record: T) => ReactNode;
};

function renderAccessScopeTag(
  scope: SharedAppAccessScope | undefined,
  labels: SharedAppTableLabels,
) {
  if (scope === "org_members") {
    return <Tag color="cyan">{labels.accessScopeOrgMembersShort}</Tag>;
  }
  if (scope === "restricted_groups") {
    return <Tag color="purple">{labels.accessScopeRestrictedGroupsShort}</Tag>;
  }
  return <Tag color="blue">{labels.accessScopeAllUsersShort}</Tag>;
}

export function SharedAppTable<T extends SharedAppRecord>({
  apps,
  loading,
  labels,
  showOrgTag = false,
  scrollX = 1040,
  actionsWidth = 320,
  fixedActionsRight = true,
  pagination = false,
  rowSelection,
  renderStatusTag,
  renderActions,
}: SharedAppTableProps<T>) {
  const backendOrigin = getPreferredBackendOrigin();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  if (isMobile) {
    const selectedKeys = new Set(
      (rowSelection?.selectedRowKeys || []).map((k) => String(k)),
    );
    const mobilePagination =
      pagination && typeof pagination === "object"
        ? {
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: pagination.total,
            simple: true,
            onChange: pagination.onChange,
          }
        : false;

    return (
      <List<T>
        loading={loading}
        dataSource={apps}
        locale={{ emptyText: <Empty /> }}
        pagination={mobilePagination}
        renderItem={(record) => {
          const checked = selectedKeys.has(record.id);
          return (
            <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
              <Card
                size="small"
                style={{
                  width: "100%",
                  borderRadius: 12,
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                }}
              >
                <Space direction="vertical" size={10} style={{ width: "100%" }}>
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "flex-start",
                      gap: 8,
                    }}
                  >
                    <Space size={10} align="start" style={{ minWidth: 0, flex: 1 }}>
                      {rowSelection?.onChange ? (
                        <Checkbox
                          checked={checked}
                          style={{ marginTop: 8 }}
                          onChange={(event) => {
                            const nextKeys = event.target.checked
                              ? Array.from(new Set([...selectedKeys, record.id]))
                              : Array.from(selectedKeys).filter((k) => k !== record.id);
                            const nextRows = apps.filter((item) => nextKeys.includes(item.id));
                            rowSelection.onChange?.(nextKeys, nextRows, { type: "single" });
                          }}
                        />
                      ) : null}
                      <Avatar
                        shape="square"
                        size={38}
                        src={resolveSafeImageURL(record.icon_url, backendOrigin)}
                        style={{
                          borderRadius: 10,
                          border: "1px solid rgba(18, 38, 58, 0.08)",
                          background: "#f8fafc",
                          color: "#94a3b8",
                          flexShrink: 0,
                        }}
                      >
                        {!record.icon_url ? "APP" : null}
                      </Avatar>
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <Space size={6} wrap>
                          <Typography.Text strong style={{ wordBreak: "break-word" }}>
                            {record.name}
                          </Typography.Text>
                          {showOrgTag && record.org_id ? (
                            <Tag color="geekblue" style={{ marginInlineEnd: 0 }}>
                              {record.org_name || labels.orgTagFallback || "Org"}
                            </Tag>
                          ) : null}
                        </Space>
                        <div>
                          <Typography.Text
                            copyable
                            type="secondary"
                            style={{ fontSize: 12, wordBreak: "break-all" }}
                          >
                            {record.client_id}
                          </Typography.Text>
                        </div>
                      </div>
                    </Space>
                    <div style={{ flexShrink: 0 }}>{renderStatusTag(record.status)}</div>
                  </div>

                  <Space size={[6, 6]} wrap>
                    {renderAccessScopeTag(record.access_scope, labels)}
                    {(record.scopes || []).map((scope) => (
                      <Tag key={scope} style={{ marginInlineEnd: 0 }}>
                        {scope}
                      </Tag>
                    ))}
                  </Space>

                  <div
                    style={{
                      paddingTop: 8,
                      borderTop: "1px solid rgba(18, 38, 58, 0.06)",
                    }}
                  >
                    {renderActions(record)}
                  </div>
                </Space>
              </Card>
            </List.Item>
          );
        }}
      />
    );
  }

  return (
    <Table<T>
      rowKey="id"
      dataSource={apps}
      loading={loading}
      pagination={pagination}
      rowSelection={rowSelection}
      scroll={{ x: scrollX }}
      columns={[
        {
          title: labels.nameColumn,
          width: 280,
          render: (_, record) => (
            <Space size={10} align="center">
              <Avatar
                shape="square"
                size={36}
                src={resolveSafeImageURL(record.icon_url, backendOrigin)}
                style={{
                  borderRadius: 10,
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                  background: "#f8fafc",
                  color: "#94a3b8",
                  flexShrink: 0,
                }}
              >
                {!record.icon_url ? "APP" : null}
              </Avatar>
              <div style={{ minWidth: 0 }}>
                <Space size={6} wrap>
                  <Typography.Text strong>{record.name}</Typography.Text>
                  {showOrgTag && record.org_id ? (
                    <Tag color="geekblue" style={{ marginInlineEnd: 0 }}>
                      {record.org_name || labels.orgTagFallback || "Org"}
                    </Tag>
                  ) : null}
                </Space>
                <div>
                  <Typography.Text
                    copyable
                    type="secondary"
                    style={{ fontSize: 12, wordBreak: "break-all" }}
                  >
                    {record.client_id}
                  </Typography.Text>
                </div>
              </div>
            </Space>
          ),
        },
        {
          title: labels.statusColumn,
          width: 120,
          dataIndex: "status",
          render: (value: string) => renderStatusTag(value),
        },
        {
          title: labels.accessScopeColumn,
          width: 150,
          dataIndex: "access_scope",
          render: (value: SharedAppAccessScope | undefined) =>
            renderAccessScopeTag(value, labels),
        },
        {
          title: labels.scopesColumn || "Scopes",
          width: 240,
          render: (_, record) => (
            <Space wrap size={4}>
              {(record.scopes || []).map((scope) => (
                <Tag key={scope}>{scope}</Tag>
              ))}
            </Space>
          ),
        },
        {
          title: labels.actionsColumn,
          fixed: fixedActionsRight ? "right" : undefined,
          width: actionsWidth,
          render: (_, record) => renderActions(record),
        },
      ]}
    />
  );
}
