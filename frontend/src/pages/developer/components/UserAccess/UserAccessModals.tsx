import { Form, Input, Modal, Radio, Select, Typography } from "antd";
import type { FormInstance } from "antd";
import type {
  DeveloperAccessApp,
  DeveloperGroup,
  DeveloperManagedUser,
} from "../../types";
import type { BanFormValues, BatchGroupFormValues, GroupFormValues } from "./utils";

type UserAccessModalsProps = {
  t: (key: string, options?: Record<string, unknown>) => string;
  isMobile: boolean;
  groups: DeveloperGroup[];
  accessApps: DeveloperAccessApp[];
  managedUsers: DeveloperManagedUser[];
  memberCandidateUsers: DeveloperManagedUser[];
  selectedGroupId: string;
  editingGroup: DeveloperGroup | null;
  groupModalOpen: boolean;
  groupForm: FormInstance<GroupFormValues>;
  onGroupModalCancel: () => void;
  onSubmitGroup: () => Promise<void>;
  banModalOpen: boolean;
  banSubmitting: boolean;
  banTargetUserIDs: string[];
  banForm: FormInstance<BanFormValues>;
  onBanModalCancel: () => void;
  onSubmitBan: () => Promise<void>;
  addGroupMemberModalOpen: boolean;
  groupMemberForm: FormInstance<{ user_ids: string[] }>;
  memberCandidateSearchInput: string;
  memberCandidateEmailKeyword: string;
  onMemberCandidateSearchInputChange: (value: string) => void;
  onMemberCandidateEmailKeywordChange: (value: string) => void;
  onAddGroupMemberModalCancel: () => void;
  onSubmitAddGroupMembers: () => Promise<void>;
  batchGroupModalOpen: boolean;
  batchGroupSubmitting: boolean;
  batchTargetUserIDs: string[];
  batchGroupForm: FormInstance<BatchGroupFormValues>;
  onBatchGroupModalCancel: () => void;
  onSubmitBatchGroupUpdate: () => Promise<void>;
};

export function UserAccessModals({
  t,
  isMobile,
  groups,
  accessApps,
  managedUsers,
  memberCandidateUsers,
  selectedGroupId,
  editingGroup,
  groupModalOpen,
  groupForm,
  onGroupModalCancel,
  onSubmitGroup,
  banModalOpen,
  banSubmitting,
  banTargetUserIDs,
  banForm,
  onBanModalCancel,
  onSubmitBan,
  addGroupMemberModalOpen,
  groupMemberForm,
  memberCandidateSearchInput,
  memberCandidateEmailKeyword,
  onMemberCandidateSearchInputChange,
  onMemberCandidateEmailKeywordChange,
  onAddGroupMemberModalCancel,
  onSubmitAddGroupMembers,
  batchGroupModalOpen,
  batchGroupSubmitting,
  batchTargetUserIDs,
  batchGroupForm,
  onBatchGroupModalCancel,
  onSubmitBatchGroupUpdate,
}: UserAccessModalsProps) {
  const modalWidth = isMobile ? "calc(100vw - 24px)" : 520;

  return (
    <>
      <Modal
        title={editingGroup ? t("userAccess.editGroup") : t("userAccess.createGroup")}
        open={groupModalOpen}
        width={modalWidth}
        okText={t("common.confirm")}
        cancelText={t("common.cancel")}
        onOk={() => void onSubmitGroup()}
        onCancel={onGroupModalCancel}
      >
        <Form layout="vertical" form={groupForm}>
          <Form.Item name="name" label={t("userAccess.groupName")} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label={t("userAccess.groupDescription")}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>
      <Modal
        title={banTargetUserIDs.length > 0 ? t("userAccess.banSelectedUsers") : t("userAccess.banUser")}
        open={banModalOpen}
        width={modalWidth}
        okText={t("common.confirm")}
        cancelText={t("common.cancel")}
        okButtonProps={{ loading: banSubmitting }}
        onOk={() => void onSubmitBan()}
        onCancel={onBanModalCancel}
      >
        <Form layout="vertical" form={banForm}>
          {banTargetUserIDs.length > 0 ? (
            <Form.Item>
              <Typography.Text type="secondary">
                {t("userAccess.banSelectedUsersDescription", {
                  count: banTargetUserIDs.length,
                })}
              </Typography.Text>
            </Form.Item>
          ) : null}
          <Form.Item
            name="app_ids"
            label={t("userAccess.logApp")}
            rules={[{ required: true, message: t("userAccess.selectAtLeastOneApp") }]}
          >
            <Select
              mode="multiple"
              showSearch
              optionFilterProp="label"
              filterOption={(input, option) =>
                String(option?.label || "").toLowerCase().includes(input.toLowerCase())
              }
              options={accessApps.map((item) => ({
                value: item.app_id,
                label: `${item.name} (${item.client_id})`,
              }))}
            />
          </Form.Item>
          {banTargetUserIDs.length === 0 ? (
            <Form.Item name="user_id" label={t("userAccess.logUser")} rules={[{ required: true }]}>
              <Select
                showSearch
                optionFilterProp="label"
                filterOption={(input, option) =>
                  String(option?.label || "").toLowerCase().includes(input.toLowerCase())
                }
                options={managedUsers.map((item) => ({
                  value: item.user_id,
                  label: `${item.display_name} (${item.masked_email || item.masked_phone || item.user_id})`,
                }))}
              />
            </Form.Item>
          ) : null}
          <Form.Item name="reason" label={t("userAccess.banReason")} rules={[{ required: true }]}>
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>
      <Modal
        title={t("userAccess.addGroupMembers")}
        open={addGroupMemberModalOpen}
        width={modalWidth}
        okText={t("common.confirm")}
        cancelText={t("common.cancel")}
        onOk={() => void onSubmitAddGroupMembers()}
        onCancel={onAddGroupMemberModalCancel}
      >
        <Form layout="vertical" form={groupMemberForm}>
          <Form.Item label={t("userAccess.searchCandidateUser")}>
            <Input.Search
              allowClear
              placeholder={t("userAccess.searchCandidateUserPlaceholder")}
              value={memberCandidateSearchInput}
              onChange={(event) => {
                const value = event.target.value;
                onMemberCandidateSearchInputChange(value);
                if (value === "" && memberCandidateEmailKeyword !== "") {
                  onMemberCandidateEmailKeywordChange("");
                }
              }}
              onSearch={(value) => onMemberCandidateEmailKeywordChange(value.trim())}
            />
          </Form.Item>
          <Form.Item
            name="user_ids"
            label={t("userAccess.logUser")}
            rules={[{ required: true, message: t("userAccess.selectAtLeastOneUser") }]}
          >
            <Select
              mode="multiple"
              showSearch
              optionFilterProp="label"
              filterOption={(input, option) =>
                String(option?.label || "").toLowerCase().includes(input.toLowerCase())
              }
              options={memberCandidateUsers
                .filter((item) => !(item.group_ids ?? []).includes(selectedGroupId))
                .map((item) => ({
                  value: item.user_id,
                  label: `${item.display_name || item.user_id} (${item.masked_email || item.masked_phone || item.user_id})`,
                }))}
            />
          </Form.Item>
        </Form>
      </Modal>
      <Modal
        title={t("userAccess.batchSetGroups")}
        open={batchGroupModalOpen}
        width={modalWidth}
        okText={t("common.confirm")}
        cancelText={t("common.cancel")}
        okButtonProps={{ loading: batchGroupSubmitting }}
        onOk={() => void onSubmitBatchGroupUpdate()}
        onCancel={onBatchGroupModalCancel}
      >
        <Form layout="vertical" form={batchGroupForm}>
          <Form.Item>
            <Typography.Text type="secondary">
              {t("userAccess.batchSetGroupsDescription", { count: batchTargetUserIDs.length })}
            </Typography.Text>
          </Form.Item>
          <Form.Item name="mode" label={t("userAccess.batchGroupMode")} initialValue="append">
            <Radio.Group
              optionType="button"
              buttonStyle="solid"
              options={[
                { label: t("userAccess.batchGroupModeAppend"), value: "append" },
                { label: t("userAccess.batchGroupModeReplace"), value: "replace" },
                { label: t("userAccess.batchGroupModeRemove"), value: "remove" },
              ]}
            />
          </Form.Item>
          <Form.Item
            name="group_ids"
            label={t("userAccess.groups")}
            rules={[{ required: true, message: t("userAccess.selectAtLeastOneGroup") }]}
          >
            <Select
              mode="multiple"
              options={groups.map((group) => ({
                value: group.id,
                label: group.name,
              }))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
