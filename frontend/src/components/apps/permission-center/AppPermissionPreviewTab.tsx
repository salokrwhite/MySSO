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
import { useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../../../api/client";
import { toTreeData } from "./permissionCenterUtils";
import type { UserAppPermissionsResult } from "./types";
import { usePermissionSubjectSearch } from "./usePermissionSubjectSearch";

type AppPermissionPreviewTabProps = {
  apiBase: string;
};

export function AppPermissionPreviewTab({
  apiBase,
}: AppPermissionPreviewTabProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const { userOptions, searchingUsers, searchUsers } =
    usePermissionSubjectSearch(apiBase, true);
  const [selectedUserId, setSelectedUserId] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<UserAppPermissionsResult | null>(null);
  const [appliedBase, setAppliedBase] = useState(apiBase);
  const querySeqRef = useRef(0);

  if (apiBase !== appliedBase) {
    setAppliedBase(apiBase);
    setSelectedUserId("");
    setResult(null);
    setLoading(false);
  }

  async function handleQuery() {
    if (!selectedUserId) return;
    const seq = ++querySeqRef.current;
    setLoading(true);
    try {
      const res = await api<UserAppPermissionsResult>(
        `${apiBase}/users/${encodeURIComponent(selectedUserId)}/permissions`,
      );
      if (seq !== querySeqRef.current) return;
      setResult(res);
    } catch (err) {
      if (seq !== querySeqRef.current) return;
      messageApi.error(
        err instanceof Error ? err.message : t("common.loadingFailed"),
      );
      setResult(null);
    } finally {
      if (seq === querySeqRef.current) {
        setLoading(false);
      }
    }
  }

  const treeData = useMemo(
    () => toTreeData(result?.resource_tree || [], { includePath: true }),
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
          onSearch={searchUsers}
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
