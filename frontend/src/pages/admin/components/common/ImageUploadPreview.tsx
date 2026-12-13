import { Button, Form, Input, Space, Upload } from "antd";
import { useAdminI18n } from "../../i18n";

type ImageUploadPreviewProps = {
  value?: string;
  backendOrigin: string;
  onUpload: (file: File) => void;
  onClear: () => void;
};

export function ImageUploadPreview({ value, backendOrigin, onUpload, onClear }: ImageUploadPreviewProps) {
  const { t } = useAdminI18n();

  return (
    <Space size={12} wrap style={{ width: "100%" }}>
      <Upload
        accept="image/*"
        showUploadList={false}
        beforeUpload={(file) => {
          onUpload(file as File);
          return false;
        }}
      >
        <Button>{t("admin.uploadIcon")}</Button>
      </Upload>
      <Form.Item name="site_logo_data_url" noStyle>
        <Input type="hidden" />
      </Form.Item>
      {value ? (
        <div className="site-logo-preview">
          <img
            src={
              String(value).startsWith("http") || String(value).startsWith("data:")
                ? String(value)
                : `${backendOrigin}${String(value)}`
            }
            alt={t("admin.siteIconPreview")}
            className="site-logo-preview-image"
          />
          <Button type="link" danger onClick={onClear}>
            {t("admin.clearIcon")}
          </Button>
        </div>
      ) : null}
    </Space>
  );
}
