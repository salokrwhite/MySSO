import { Form, Input, Modal, Typography } from "antd";
import type { FormInstance } from "antd/es/form";
import type { TranslateFn } from "../../../utils/authErrors";
import { AccountDeleteWizardModal } from "./AccountDeleteWizardModal";

type DeleteAccountValues = {
  current_password: string;
  email_code: string;
  phone_code?: string;
};

type ExportUserDataValues = {
  current_password: string;
};

type PrivacyActionModalsProps = {
  t: TranslateFn;
  userPhone?: string;
  confirmingExportUserData: boolean;
  exportingUserData: boolean;
  confirmingAccountDeletion: boolean;
  deletingAccount: boolean;
  sendingDeleteEmailCode: boolean;
  sendingDeletePhoneCode: boolean;
  deleteEmailRemainingSeconds: number;
  deletePhoneRemainingSeconds: number;
  exportUserDataForm: FormInstance<ExportUserDataValues>;
  deleteAccountForm: FormInstance<DeleteAccountValues>;
  onExportUserData: (values: ExportUserDataValues) => void;
  onDeleteAccount: (values: DeleteAccountValues) => void;
  onSendDeleteEmailCode: () => void;
  onSendDeletePhoneCode: () => void;
  onCloseExport: () => void;
  onCloseDelete: () => void;
};

export function PrivacyActionModals({
  t,
  userPhone,
  confirmingExportUserData,
  exportingUserData,
  confirmingAccountDeletion,
  deletingAccount,
  sendingDeleteEmailCode,
  sendingDeletePhoneCode,
  deleteEmailRemainingSeconds,
  deletePhoneRemainingSeconds,
  exportUserDataForm,
  deleteAccountForm,
  onExportUserData,
  onDeleteAccount,
  onSendDeleteEmailCode,
  onSendDeletePhoneCode,
  onCloseExport,
  onCloseDelete,
}: PrivacyActionModalsProps) {
  return (
    <>
      <Modal
        open={confirmingExportUserData}
        title={t("privacy.exportTitle")}
        okText={t("privacy.exportAction")}
        cancelText={t("common.cancel")}
        okButtonProps={{ loading: exportingUserData }}
        onOk={() => {
          void exportUserDataForm.submit();
        }}
        onCancel={onCloseExport}
      >
        <Typography.Paragraph type="secondary">
          {t("privacy.exportPasswordVerifyDesc")}
        </Typography.Paragraph>
        <Form
          form={exportUserDataForm}
          layout="vertical"
          onFinish={(values) => {
            onExportUserData(values);
          }}
        >
          <Form.Item
            name="current_password"
            label={t("security.currentPassword")}
            rules={[
              {
                required: true,
                message: t("security.currentPasswordPlaceholder"),
              },
            ]}
          >
            <Input.Password
              autoComplete="current-password"
              placeholder={t("security.currentPasswordPlaceholder")}
            />
          </Form.Item>
        </Form>
      </Modal>

      <AccountDeleteWizardModal
        t={t}
        open={confirmingAccountDeletion}
        userPhone={userPhone}
        deletingAccount={deletingAccount}
        sendingDeleteEmailCode={sendingDeleteEmailCode}
        sendingDeletePhoneCode={sendingDeletePhoneCode}
        deleteEmailRemainingSeconds={deleteEmailRemainingSeconds}
        deletePhoneRemainingSeconds={deletePhoneRemainingSeconds}
        deleteAccountForm={deleteAccountForm}
        onDeleteAccount={onDeleteAccount}
        onSendDeleteEmailCode={onSendDeleteEmailCode}
        onSendDeletePhoneCode={onSendDeletePhoneCode}
        onClose={onCloseDelete}
      />
    </>
  );
}
