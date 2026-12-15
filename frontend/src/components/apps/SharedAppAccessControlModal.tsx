import { Alert, Button, Modal, Select, Space, Spin, Typography } from "antd";
import type { SharedAppAccessScope, SharedAppGroupOption } from "./types";

export type SharedAppAccessControlModalLabels = {
  accessScopeLabel: string;
  accessScopeOrgMembers: string;
  accessScopeAllUsers: string;
  accessScopeRestrictedGroups: string;
  accessGroupsLabel: string;
  emptyGroupsWarning: string;
  noAvailableGroupsHint?: string;
  retryLabel: string;
};

type SharedAppAccessControlModalProps = {
  open: boolean;
  title: string;
  allowOrgMembers: boolean;
  loading: boolean;
  saving: boolean;
  loadError?: string | null;
  accessScope: SharedAppAccessScope;
  onAccessScopeChange: (scope: SharedAppAccessScope) => void;
  selectedGroupIds: string[];
  onSelectedGroupIdsChange: (ids: string[]) => void;
  availableGroups: SharedAppGroupOption[];
  onRetry?: () => void;
  onCancel: () => void;
  onOk: () => void;
  labels: SharedAppAccessControlModalLabels;
};

export function SharedAppAccessControlModal({
  open,
  title,
  allowOrgMembers,
  loading,
  saving,
  loadError,
  accessScope,
  onAccessScopeChange,
  selectedGroupIds,
  onSelectedGroupIdsChange,
  availableGroups,
  onRetry,
  onCancel,
  onOk,
  labels,
}: SharedAppAccessControlModalProps) {
  const scopeOptions: Array<{ value: SharedAppAccessScope; label: string }> = [
    ...(allowOrgMembers
      ? [
          {
            value: "org_members" as const,
            label: labels.accessScopeOrgMembers,
          },
        ]
      : []),
    {
      value: "all_users",
      label: labels.accessScopeAllUsers,
    },
    {
      value: "restricted_groups",
      label: labels.accessScopeRestrictedGroups,
    },
  ];

  return (
    <Modal
      open={open}
      title={title}
      destroyOnHidden
      confirmLoading={saving}
      okButtonProps={{ disabled: loading || Boolean(loadError) }}
      onCancel={onCancel}
      onOk={onOk}
    >
      <Spin spinning={loading}>
        {loadError ? (
          <Alert
            type="error"
            showIcon
            title={loadError}
            action={
              onRetry ? (
                <Button size="small" onClick={onRetry}>
                  {labels.retryLabel}
                </Button>
              ) : null
            }
          />
        ) : (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <div>
              <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
                {labels.accessScopeLabel}
              </Typography.Text>
              <Select
                style={{ width: "100%" }}
                value={accessScope}
                onChange={onAccessScopeChange}
                options={scopeOptions}
              />
            </div>
            {accessScope === "restricted_groups" ? (
              <div>
                <Typography.Text strong style={{ display: "block", marginBottom: 8 }}>
                  {labels.accessGroupsLabel}
                </Typography.Text>
                <Select
                  mode="multiple"
                  showSearch
                  optionFilterProp="label"
                  style={{ width: "100%" }}
                  value={selectedGroupIds}
                  onChange={onSelectedGroupIdsChange}
                  options={availableGroups.map((g) => ({
                    value: g.id,
                    label: g.name,
                  }))}
                />
                {availableGroups.length === 0 && labels.noAvailableGroupsHint ? (
                  <Alert
                    type="info"
                    showIcon
                    style={{ marginTop: 12 }}
                    title={labels.noAvailableGroupsHint}
                  />
                ) : null}
                {selectedGroupIds.length === 0 ? (
                  <Alert
                    type="warning"
                    showIcon
                    style={{ marginTop: 12 }}
                    title={labels.emptyGroupsWarning}
                  />
                ) : null}
              </div>
            ) : null}
          </Space>
        )}
      </Spin>
    </Modal>
  );
}
