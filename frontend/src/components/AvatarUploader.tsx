import { Avatar, Button, Space, Upload, message } from "antd";
import type { CSSProperties, ReactNode } from "react";
import { useState } from "react";
import { AvatarCropModal } from "./AvatarCropModal";

type AvatarUploaderProps = {
  avatarUrl?: string;
  size?: number;
  showEmptyAvatar?: boolean;
  defaultIcon?: ReactNode;
  defaultAvatarStyle?: CSSProperties;
  avatarClassName?: string;
  uploading?: boolean;
  clearing?: boolean;
  disabled?: boolean;
  uploadLabel: string;
  clearLabel: string;
  invalidFileMessage: string;
  onUpload: (croppedFile: File) => void | Promise<void>;
  onClear?: () => void | Promise<void>;
};

export function AvatarUploader({
  avatarUrl,
  size = 44,
  showEmptyAvatar = false,
  defaultIcon,
  defaultAvatarStyle,
  avatarClassName,
  uploading = false,
  clearing = false,
  disabled = false,
  uploadLabel,
  clearLabel,
  invalidFileMessage,
  onUpload,
  onClear,
}: AvatarUploaderProps) {
  const [messageApi, contextHolder] = message.useMessage();
  const [pendingFile, setPendingFile] = useState<File | null>(null);
  const normalizedUrl = (avatarUrl || "").trim();

  function handleSelect(file: File) {
    if (!file.type || !file.type.startsWith("image/")) {
      messageApi.error(invalidFileMessage);
      return false;
    }
    setPendingFile(file);
    return false;
  }

  function handleCropConfirm(croppedFile: File) {
    setPendingFile(null);
    void onUpload(croppedFile);
  }

  return (
    <>
      {contextHolder}
      <AvatarCropModal
        file={pendingFile}
        confirmLoading={uploading}
        onCancel={() => setPendingFile(null)}
        onConfirm={handleCropConfirm}
      />
      <Space size={12} align="center" wrap>
        {normalizedUrl || showEmptyAvatar ? (
          <Avatar
            size={size}
            src={normalizedUrl || undefined}
            icon={normalizedUrl ? undefined : defaultIcon}
            className={avatarClassName}
            style={
              normalizedUrl
                ? { backgroundColor: "#f0f2f5", flexShrink: 0 }
                : {
                    backgroundColor: "#e5e7eb",
                    color: "#9ca3af",
                    flexShrink: 0,
                    ...defaultAvatarStyle,
                  }
            }
          />
        ) : null}
        {!disabled ? (
          <Space size={8} wrap>
            <Upload
              accept="image/*"
              showUploadList={false}
              disabled={uploading || clearing}
              beforeUpload={handleSelect}
            >
              <Button loading={uploading} disabled={clearing}>
                {uploadLabel}
              </Button>
            </Upload>
            {normalizedUrl && onClear ? (
              <Button
                danger
                loading={clearing}
                disabled={uploading}
                onClick={() => void onClear()}
              >
                {clearLabel}
              </Button>
            ) : null}
          </Space>
        ) : null}
      </Space>
    </>
  );
}
