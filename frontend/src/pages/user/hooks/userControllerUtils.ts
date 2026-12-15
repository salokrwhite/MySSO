export type SaveEmailValues = {
  email: string;
  code: string;
  current_password: string;
  current_mfa_code?: string;
};

export type SavePhoneValues = {
  current_phone_code?: string;
  phone: string;
  code: string;
  current_password: string;
  current_mfa_code?: string;
};

export type SavePasswordValues = {
  current_password: string;
  new_password: string;
  current_mfa_code?: string;
};

export type SaveMFAValues = {
  method?: "email" | "sms";
  current_password: string;
  current_mfa_code?: string;
  target_mfa_code?: string;
};

export type PasskeyValues = {
  name: string;
  current_password: string;
  current_mfa_code?: string;
};

export type DeletePasskeyValues = {
  current_password: string;
  current_mfa_code?: string;
};

export type DeleteAccountValues = {
  current_password: string;
  email_code: string;
  phone_code?: string;
};

export type ExportUserDataValues = {
  current_password: string;
};

export async function convertImageToWebp(file: File, t: (key: string) => string) {
  const imageURL = URL.createObjectURL(file);
  try {
    const image = await new Promise<HTMLImageElement>((resolve, reject) => {
      const nextImage = new Image();
      nextImage.onload = () => resolve(nextImage);
      nextImage.onerror = () => reject(new Error(t("common.imageReadFailed")));
      nextImage.src = imageURL;
    });
    const targetSize = 320;
    const cropSize = Math.min(image.width, image.height);
    const offsetX = (image.width - cropSize) / 2;
    const offsetY = (image.height - cropSize) / 2;
    const canvas = document.createElement("canvas");
    canvas.width = targetSize;
    canvas.height = targetSize;
    const context = canvas.getContext("2d");
    if (!context) {
      throw new Error(t("common.imageProcessUnsupported"));
    }
    context.drawImage(
      image,
      offsetX,
      offsetY,
      cropSize,
      cropSize,
      0,
      0,
      targetSize,
      targetSize,
    );
    const blob = await new Promise<Blob | null>((resolve) => {
      canvas.toBlob((result) => resolve(result), "image/webp", 0.9);
    });
    if (!blob) {
      throw new Error(t("common.avatarConvertFailed"));
    }
    return blob;
  } finally {
    URL.revokeObjectURL(imageURL);
  }
}
