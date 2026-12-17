import { Form, Input, Modal, Space, Typography } from "antd";
import type { FormInstance } from "antd/es/form";
import type {
  DeletePasskeyValues,
  PasskeyValues,
} from "../hooks/userControllerUtils";
import type { PasskeyItem } from "../types";
import { CurrentPasswordMfaFields } from "./CurrentPasswordMfaFields";

type PasskeyManagementModalsProps = {
  t: (key: string) => string;
  userMfaEnabled?: boolean;
  userMfaMethod?: string;
  creatingPasskey: boolean;
  savingPasskey: boolean;
  deletingPasskey: boolean;
  deletingPasskeyItem: PasskeyItem | null;
  sendingCurrentMFACode: boolean;
  currentMFACodeRemainingSeconds: number;
  createPasskeyForm: FormInstance<PasskeyValues>;
  deletePasskeyForm: FormInstance<DeletePasskeyValues>;
  onAddPasskey: (values: PasskeyValues) => void;
  onRemovePasskey: (values: DeletePasskeyValues) => void;
  onSendCurrentMFACode: (currentPassword: string) => void;
  onCloseCreate: () => void;
  onCloseDelete: () => void;
};

export function PasskeyManagementModals({
  t,
  userMfaEnabled,
  userMfaMethod,
  creatingPasskey,
  savingPasskey,
  deletingPasskey,
  deletingPasskeyItem,
  sendingCurrentMFACode,
  currentMFACodeRemainingSeconds,
  createPasskeyForm,
  deletePasskeyForm,
  onAddPasskey,
  onRemovePasskey,
  onSendCurrentMFACode,
  onCloseCreate,
  onCloseDelete,
}: PasskeyManagementModalsProps) {
  return (
    <>
      <Modal
        title={t("security.addPasskey")}
        open={creatingPasskey}
        forceRender
        okText={savingPasskey ? t("common.saving") : t("common.save")}
        cancelText={t("common.cancel")}
        confirmLoading={savingPasskey}
        onOk={() => {
          void createPasskeyForm.validateFields().then((values) => {
            onAddPasskey(values);
          });
        }}
        onCancel={onCloseCreate}
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Typography.Text type="secondary">
            {t("security.passkeyManageVerify")}
          </Typography.Text>
          <Form name="create-passkey" form={createPasskeyForm} layout="vertical">
            <Form.Item
              name="name"
              label={t("security.passkeyName")}
              rules={[
                {
                  required: true,
                  message: t("security.passkeyNamePlaceholder"),
                },
              ]}
            >
              <Input
                autoComplete="off"
                placeholder={t("security.passkeyNamePlaceholder")}
              />
            </Form.Item>
            <CurrentPasswordMfaFields
              form={createPasskeyForm}
              requiresCurrentCode={Boolean(userMfaEnabled)}
              currentMFAMethod={userMfaMethod}
              sendingCurrentCode={sendingCurrentMFACode}
              currentCodeRemainingSeconds={currentMFACodeRemainingSeconds}
              onSendCurrentCode={onSendCurrentMFACode}
              mfaHtmlFor="create-passkey_current_mfa_code"
            />
          </Form>
        </Space>
      </Modal>

      <Modal
        title={t("security.deletePasskey")}
        open={Boolean(deletingPasskeyItem)}
        forceRender
        okText={deletingPasskey ? t("common.saving") : t("common.confirm")}
        cancelText={t("common.cancel")}
        confirmLoading={deletingPasskey}
        onOk={() => {
          void deletePasskeyForm.validateFields().then((values) => {
            onRemovePasskey(values);
          });
        }}
        onCancel={onCloseDelete}
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Typography.Text type="secondary">
            {deletingPasskeyItem
              ? `${t("security.deletePasskey")}：${deletingPasskeyItem.name}`
              : t("security.passkeyManageVerify")}
          </Typography.Text>
          <Form name="delete-passkey" form={deletePasskeyForm} layout="vertical">
            <CurrentPasswordMfaFields
              form={deletePasskeyForm}
              requiresCurrentCode={Boolean(userMfaEnabled)}
              currentMFAMethod={userMfaMethod}
              sendingCurrentCode={sendingCurrentMFACode}
              currentCodeRemainingSeconds={currentMFACodeRemainingSeconds}
              onSendCurrentCode={onSendCurrentMFACode}
              mfaHtmlFor="delete-passkey_current_mfa_code"
            />
          </Form>
        </Space>
      </Modal>
    </>
  );
}
