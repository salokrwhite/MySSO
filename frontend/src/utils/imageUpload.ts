import i18n from "i18next";
import { api } from "../api/client";

type CanvasDrawSpec = {
  canvasWidth: number;
  canvasHeight: number;
  sx: number;
  sy: number;
  sw: number;
  sh: number;
};

async function renderImageFileToWebpDataUrl(
  file: File,
  resolveSpec: (img: HTMLImageElement) => CanvasDrawSpec,
): Promise<string> {
  const imageUrl = URL.createObjectURL(file);
  try {
    const image = await new Promise<HTMLImageElement>((resolve, reject) => {
      const element = new Image();
      element.onload = () => resolve(element);
      element.onerror = () =>
        reject(new Error(i18n.t("common.imageLoadFailed")));
      element.src = imageUrl;
    });

    const spec = resolveSpec(image);
    const canvas = document.createElement("canvas");
    canvas.width = spec.canvasWidth;
    canvas.height = spec.canvasHeight;

    const context = canvas.getContext("2d");
    if (!context) {
      throw new Error(i18n.t("common.imageConversionUnsupported"));
    }

    context.drawImage(
      image,
      spec.sx,
      spec.sy,
      spec.sw,
      spec.sh,
      0,
      0,
      spec.canvasWidth,
      spec.canvasHeight,
    );
    return canvas.toDataURL("image/webp", 0.92);
  } finally {
    URL.revokeObjectURL(imageUrl);
  }
}

export async function convertImageToWebp(file: File, maxSize = 256): Promise<string> {
  return renderImageFileToWebpDataUrl(file, (image) => {
    const ratio = Math.min(maxSize / image.width, maxSize / image.height, 1);
    return {
      canvasWidth: Math.max(1, Math.round(image.width * ratio)),
      canvasHeight: Math.max(1, Math.round(image.height * ratio)),
      sx: 0,
      sy: 0,
      sw: image.width,
      sh: image.height,
    };
  });
}

export async function convertImageToSquareWebp(
  file: File,
  size: number,
): Promise<string> {
  return renderImageFileToWebpDataUrl(file, (image) => {
    const shortestEdge = Math.min(image.width, image.height);
    const offsetX = Math.max(0, Math.round((image.width - shortestEdge) / 2));
    const offsetY = Math.max(0, Math.round((image.height - shortestEdge) / 2));
    return {
      canvasWidth: size,
      canvasHeight: size,
      sx: offsetX,
      sy: offsetY,
      sw: shortestEdge,
      sh: shortestEdge,
    };
  });
}

export function buildFormDataFromDataUrl(
  dataUrl: string,
  filename: string,
  fieldName = "file",
): FormData {
  const commaIdx = dataUrl.indexOf(",");
  const meta = commaIdx >= 0 ? dataUrl.slice(0, commaIdx) : "";
  const base64 = commaIdx >= 0 ? dataUrl.slice(commaIdx + 1) : dataUrl;
  const mime = meta.match(/data:([^;]+);base64/)?.[1] || "image/webp";
  const binary = atob(base64 || "");
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i);
  }
  const formData = new FormData();
  formData.append(fieldName, new File([bytes], filename, { type: mime }));
  return formData;
}

export async function uploadDataUrlImage(
  endpoint: string,
  dataUrl: string,
  filename: string,
): Promise<string> {
  const formData = buildFormDataFromDataUrl(dataUrl, filename);
  const payload = await api<{ data?: { url?: string }; url?: string }>(
    endpoint,
    {
      method: "POST",
      timeout_ms: 30000,
      body: formData,
    },
  );
  const url = (payload?.data?.url || payload?.url || "").trim();
  if (!url) {
    throw new Error("image upload returned an empty url");
  }
  return url;
}
