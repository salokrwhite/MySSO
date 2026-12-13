import { Form, Input, Modal, Switch } from "antd";
import { useEffect } from "react";
import { useAdminI18n } from "../../i18n";
import type { User } from "../../types";

type UserAnnouncementModalProps = {
  open: boolean;
  user?: User;
  loading: boolean;
  onCancel: () => void;
  onSubmit: (enabled: boolean, content: string) => Promise<void>;
};

type FormValues = {
  enabled: boolean;
  content: string;
};

export function UserAnnouncementModal({ open, user, loading, onCancel, onSubmit }: UserAnnouncementModalProps) {
  const [form] = Form.useForm<FormValues>();
  const { t } = useAdminI18n();
  const enabled = Form.useWatch("enabled", form);

  useEffect(() => {
    if (!open) {
      return;
    }
    form.setFieldsValue({
      enabled: user?.personal_announcement_enabled === true,
      content: user?.personal_announcement_content || ""
    });
  }, [form, open, user]);

  return (
    <Modal
      open={open}
      title={user ? t("admin.setAnnouncementFor", { email: user.email }) : t("admin.setAnnouncement")}
      okText={t("admin.save")}
      cancelText={t("admin.cancel")}
      confirmLoading={loading}
      forceRender
      onCancel={onCancel}
      onOk={() => {
        void form.validateFields().then((values) => onSubmit(values.enabled, values.content));
      }}
      destroyOnHidden
    >
      <Form form={form} layout="vertical">
        <Form.Item label={t("admin.enablePersonalAnnouncement")} name="enabled" valuePropName="checked">
          <Switch checkedChildren={t("admin.enabled")} unCheckedChildren={t("admin.disabled3")} />
        </Form.Item>
        <Form.Item
          label={t("admin.announcementContent")}
          name="content"
          rules={[
            {
              validator(_, value) {
                if (!enabled || String(value || "").trim()) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error(t("admin.pleaseEnterAnnouncementContentAfter")));
              }
            }
          ]}
          extra={t("admin.itAppearsAboveTheGlobal")}
        >
          <Input.TextArea rows={5} placeholder={t("admin.enterTheAnnouncementContentFor")} />
        </Form.Item>
      </Form>
    </Modal>
  );
}
