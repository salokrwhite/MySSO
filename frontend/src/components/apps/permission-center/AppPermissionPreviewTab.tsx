import { SearchOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Descriptions,
  Empty,
  Select,
  Space,
  Spin,
  Tag,
  Tree,
  Typography,
  message,
} from "antd";
import type { DataNode } from "antd/es/tree";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import type { AppResourceNode, UserAppPermissionsResult } from "./types";

type AppPermissionPreviewTabProps = {
  apiBase: string;
  orgId?: string;
};

type UserOption = {
  value: string;
  label: string;
};

function toTreeData(nodes: AppResourceNode[]): DataNode[] {
  return nodes.map((node) => ({
    key: node.id,
    title: `${node.name} (${node.code})${node.path ? ` - ${node.path}` : ""}`,
    children: node.children ? toTreeData(node.children) : undefined,
  }));
}

export function AppPermissionPreviewTab({
  apiBase,
}: AppPermissionPreviewTabProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [userOptions, setUserOptions] = useState<UserOption[]>([]);
  const [searchingUsers, setSearchingUsers] = useState(false);
  const [selectedUserId, setSelectedUserId] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<UserAppPermissionsResult | null>(null);

  const searchUsers = useCallback(
    async (keyword = "") => {
      setSearchingUsers(true);
      try {
        const res = await api<{
          users: Array<{ id: string; name: string; email?: string }>;
        }>(
          `${apiBase}/permission-subjects?keyword=${encodeURIComponent(keyword)}`,
        );
        setUserOptions(
          (res.users || []).map((u) => ({
            value: u.id,
            label: u.email && u.name !== u.email ? `${u.name} (${u.email})` : u.name || u.id,
          })),
        );
      } catch {
        setUserOptions([]);
      } finally {
        setSearchingUsers(false);
      }
    },
    [apiBase],
  );

  useEffect(() => {
    void searchUsers("");
  }, [searchUsers]);

  async function handleQuery() {
    if (!selectedUserId) return;
    setLoading(true);
    try {
      const res = await api<UserAppPermissionsResult>(
        `${apiBase}/users/${encodeURIComponent(selectedUserId)}/permissions`,
      );
      setResult(res);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("common.loadingFailed"),
      );
      setResult(null);
    } finally {
      setLoading(false);
    }
  }

  const treeData = useMemo(
    () => toTreeData(result?.resource_tree || []),
    [result?.resource_tree],
  );

  return (
    <div>
      {contextHolder}
      <div
        style={{
          display: "flex",
          flexWrap: "wrap",
          gap: 8,
          width: "100%",
          marginBottom: 16,
          alignItems: "center",
        }}
      >
        <Select
          showSearch
          style={{ flex: 1, minWidth: 220 }}
          placeholder={t("appPermCenter.selectUserToPreview")}
          loading={searchingUsers}
          filterOption={false}
          value={selectedUserId || undefined}
          onSearch={(val) => void searchUsers(val)}
          onChange={(val) => setSelectedUserId(val)}
          options={userOptions}
        />
        <Button
          type="primary"
          icon={<SearchOutlined />}
          disabled={!selectedUserId}
          loading={loading}
          onClick={() => void handleQuery()}
        >
          {t("appPermCenter.queryPermissions")}
        </Button>
      </div>

      {loading ? (
        <div style={{ textAlign: "center", padding: 32 }}>
          <Spin />
        </div>
      ) : !result ? (
        <Empty description={t("appPermCenter.previewEmptyHint")} />
      ) : (
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Descriptions bordered size="small" column={1}>
            <Descriptions.Item label={t("appPermCenter.effectiveRoles")}>
              {result.roles && result.roles.length > 0 ? (
                <Space wrap size={4}>
                  {result.roles.map((r) => (
                    <Tag key={r.id || r.code} color="blue">
                      {r.name ? `${r.name} (${r.code})` : r.code}
                    </Tag>
                  ))}
                </Space>
              ) : (
                <Typography.Text type="secondary">-</Typography.Text>
              )}
            </Descriptions.Item>
            <Descriptions.Item label={t("appPermCenter.effectivePermissions")}>
              {result.permissions && result.permissions.length > 0 ? (
                <Space wrap size={4}>
                  {result.permissions.map((p) => (
                    <Tag key={p} color="geekblue">
                      {p}
                    </Tag>
                  ))}
                </Space>
              ) : (
                <Typography.Text type="secondary">-</Typography.Text>
              )}
            </Descriptions.Item>
          </Descriptions>

          <Card size="small" title={t("appPermCenter.effectiveResourceTree")}>
            {treeData.length > 0 ? (
              <Tree defaultExpandAll selectable={false} treeData={treeData} />
            ) : (
              <Empty description={t("appPermCenter.noEffectiveResources")} />
            )}
          </Card>
        </Space>
      )}
    </div>
  );
}
