import { Alert, Button, Modal, Select, Space, Spin, Tabs, Typography } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { AppUserACLTab } from "./AppUserACLTab";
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
  aclEndpointBase?: string;
  canWriteACL?: boolean;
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
  aclEndpointBase,
  canWriteACL = true,
  labels,
}: SharedAppAccessControlModalProps) {
  const { i18n } = useTranslation();
  const isZh = (i18n.language || "").toLowerCase().startsWith("zh");
  const [activeTab, setActiveTab] = useState("scope");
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

  const scopeBody = (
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
  );

  return (
    <Modal
      open={open}
      title={title}
      width={aclEndpointBase ? 760 : 520}
      destroyOnHidden
      confirmLoading={saving}
      okButtonProps={{
        disabled: loading || Boolean(loadError),
        style: activeTab === "acl" ? { display: "none" } : undefined,
      }}
      onCancel={() => {
        setActiveTab("scope");
        onCancel();
      }}
      onOk={onOk}
    >
      {aclEndpointBase ? (
        <Tabs
          activeKey={activeTab}
          onChange={setActiveTab}
          items={[
            {
              key: "scope",
              label: isZh ? "范围与用户组" : "Scope & Groups",
              children: scopeBody,
            },
            {
              key: "acl",
              label: isZh ? "用户级访问控制 (ACL)" : "User ACL (Allow/Deny)",
              children: (
                <AppUserACLTab
                  endpointBase={aclEndpointBase}
                  open={open && activeTab === "acl"}
                  canWrite={canWriteACL}
                />
              ),
            },
          ]}
        />
      ) : (
        scopeBody
      )}
    </Modal>
  );
}
