import { ReloadOutlined, ZoomInOutlined, ZoomOutOutlined } from "@ant-design/icons";
import { Button, Modal, Slider, Space, Spin, Typography, message } from "antd";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";

type AvatarCropModalProps = {
  file: File | null;
  confirmLoading?: boolean;
  onCancel: () => void;
  onConfirm: (croppedFile: File) => void;
};

type Point = { x: number; y: number };
type Size = { width: number; height: number };

const STAGE_SIZE = 300;
const CROP_SIZE = 240;
const OUTPUT_SIZE = 320;
const MIN_ZOOM = 1;
const MAX_ZOOM = 3;
const ZOOM_STEP = 0.01;

function clamp(value: number, min: number, max: number) {
  return Math.min(Math.max(value, min), max);
}

export function AvatarCropModal({
  file,
  confirmLoading = false,
  onCancel,
  onConfirm,
}: AvatarCropModalProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [imageUrl, setImageUrl] = useState<string>("");
  const [naturalSize, setNaturalSize] = useState<Size | null>(null);
  const [zoom, setZoom] = useState<number>(MIN_ZOOM);
  const [offset, setOffset] = useState<Point>({ x: 0, y: 0 });
  const [dragging, setDragging] = useState(false);
  const [exporting, setExporting] = useState(false);

  const imageRef = useRef<HTMLImageElement | null>(null);
  const stageRef = useRef<HTMLDivElement | null>(null);
  const dragStartRef = useRef<{
    pointerX: number;
    pointerY: number;
    offsetX: number;
    offsetY: number;
  } | null>(null);

  const baseScale = naturalSize
    ? Math.max(CROP_SIZE / naturalSize.width, CROP_SIZE / naturalSize.height)
    : 1;

  const clampOffset = useCallback(
    (nextOffset: Point, nextZoom: number, size: Size | null): Point => {
      if (!size) return { x: 0, y: 0 };
      const scale = Math.max(CROP_SIZE / size.width, CROP_SIZE / size.height) * nextZoom;
      const displayW = size.width * scale;
      const displayH = size.height * scale;
      const maxX = Math.max(0, (displayW - CROP_SIZE) / 2);
      const maxY = Math.max(0, (displayH - CROP_SIZE) / 2);
      return {
        x: clamp(nextOffset.x, -maxX, maxX),
        y: clamp(nextOffset.y, -maxY, maxY),
      };
    },
    [],
  );

  useEffect(() => {
    if (!file) {
      setImageUrl("");
      setNaturalSize(null);
      setZoom(MIN_ZOOM);
      setOffset({ x: 0, y: 0 });
      setDragging(false);
      setExporting(false);
      return;
    }

    const nextUrl = URL.createObjectURL(file);
    setImageUrl(nextUrl);
    setNaturalSize(null);
    setZoom(MIN_ZOOM);
    setOffset({ x: 0, y: 0 });
    setDragging(false);

    return () => {
      URL.revokeObjectURL(nextUrl);
    };
  }, [file]);

  const applyZoom = useCallback(
    (nextZoomRaw: number) => {
      const nextZoom = clamp(Number(nextZoomRaw.toFixed(2)), MIN_ZOOM, MAX_ZOOM);
      setZoom((prevZoom) => {
        if (prevZoom === nextZoom) return prevZoom;
        const ratio = nextZoom / prevZoom;
        setOffset((prevOffset) =>
          clampOffset(
            { x: prevOffset.x * ratio, y: prevOffset.y * ratio },
            nextZoom,
            naturalSize,
          ),
        );
        return nextZoom;
      });
    },
    [clampOffset, naturalSize],
  );

  useEffect(() => {
    const stageEl = stageRef.current;
    if (!stageEl || !file) return;

    const handleWheel = (event: WheelEvent) => {
      event.preventDefault();
      const delta = event.deltaY < 0 ? 0.1 : -0.1;
      applyZoom(zoom + delta);
    };

    stageEl.addEventListener("wheel", handleWheel, { passive: false });
    return () => {
      stageEl.removeEventListener("wheel", handleWheel);
    };
  }, [applyZoom, file, zoom]);

  function handleImageLoad(event: React.SyntheticEvent<HTMLImageElement>) {
    const img = event.currentTarget;
    imageRef.current = img;
    if (!img.naturalWidth || !img.naturalHeight) {
      messageApi.error(t("common.imageReadFailed"));
      onCancel();
      return;
    }
    setNaturalSize({ width: img.naturalWidth, height: img.naturalHeight });
    setZoom(MIN_ZOOM);
    setOffset({ x: 0, y: 0 });
  }

  function handleImageError() {
    messageApi.error(t("common.imageReadFailed"));
    onCancel();
  }

  function handlePointerDown(event: React.PointerEvent<HTMLDivElement>) {
    if (!naturalSize) return;
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    setDragging(true);
    dragStartRef.current = {
      pointerX: event.clientX,
      pointerY: event.clientY,
      offsetX: offset.x,
      offsetY: offset.y,
    };
  }

  function handlePointerMove(event: React.PointerEvent<HTMLDivElement>) {
    const dragStart = dragStartRef.current;
    if (!dragStart || !naturalSize) return;
    const dx = event.clientX - dragStart.pointerX;
    const dy = event.clientY - dragStart.pointerY;
    setOffset(
      clampOffset(
        { x: dragStart.offsetX + dx, y: dragStart.offsetY + dy },
        zoom,
        naturalSize,
      ),
    );
  }

  function handlePointerUp(event: React.PointerEvent<HTMLDivElement>) {
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
    dragStartRef.current = null;
    setDragging(false);
  }

  function handleReset() {
    setZoom(MIN_ZOOM);
    setOffset({ x: 0, y: 0 });
  }

  async function handleConfirm() {
    const image = imageRef.current;
    if (!image || !naturalSize) return;

    setExporting(true);
    try {
      const scale = baseScale * zoom;
      const displayW = naturalSize.width * scale;
      const displayH = naturalSize.height * scale;
      const srcX = ((displayW - CROP_SIZE) / 2 - offset.x) / scale;
      const srcY = ((displayH - CROP_SIZE) / 2 - offset.y) / scale;
      const srcSize = CROP_SIZE / scale;

      const canvas = document.createElement("canvas");
      canvas.width = OUTPUT_SIZE;
      canvas.height = OUTPUT_SIZE;
      const context = canvas.getContext("2d");
      if (!context) {
        throw new Error(t("common.imageProcessUnsupported"));
      }
      context.imageSmoothingEnabled = true;
      context.imageSmoothingQuality = "high";
      context.drawImage(
        image,
        srcX,
        srcY,
        srcSize,
        srcSize,
        0,
        0,
        OUTPUT_SIZE,
        OUTPUT_SIZE,
      );

      let blob = await new Promise<Blob | null>((resolve) => {
        canvas.toBlob((result) => resolve(result), "image/webp", 0.9);
      });
      let ext = "webp";
      if (!blob || blob.type !== "image/webp") {
        blob = await new Promise<Blob | null>((resolve) => {
          canvas.toBlob((result) => resolve(result), "image/png");
        });
        ext = "png";
      }
      if (!blob) {
        throw new Error(t("common.avatarConvertFailed"));
      }
      const croppedFile = new File([blob], `avatar.${ext}`, { type: blob.type });
      onConfirm(croppedFile);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("common.avatarConvertFailed"),
      );
    } finally {
      setExporting(false);
    }
  }

  const displayWidth = naturalSize ? naturalSize.width * baseScale * zoom : 0;
  const displayHeight = naturalSize ? naturalSize.height * baseScale * zoom : 0;

  return (
    <>
      {contextHolder}
      <Modal
        open={Boolean(file)}
        title={t("profile.cropAvatarTitle")}
        width={420}
        centered
        destroyOnHidden
        maskClosable={!exporting && !confirmLoading}
        onCancel={onCancel}
        footer={
          <div className="avatar-crop-footer">
            <Button
              icon={<ReloadOutlined />}
              onClick={handleReset}
              disabled={!naturalSize || exporting || confirmLoading}
            >
              {t("profile.cropReset")}
            </Button>
            <Space>
              <Button onClick={onCancel} disabled={exporting || confirmLoading}>
                {t("common.cancel")}
              </Button>
              <Button
                type="primary"
                loading={exporting || confirmLoading}
                disabled={!naturalSize}
                onClick={() => void handleConfirm()}
              >
                {t("profile.cropConfirm")}
              </Button>
            </Space>
          </div>
        }
      >
        <div className="avatar-crop-body">
          <div
            ref={stageRef}
            className={`avatar-crop-stage${dragging ? " is-dragging" : ""}`}
            style={{ width: STAGE_SIZE, height: STAGE_SIZE }}
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerCancel={handlePointerUp}
          >
            {!naturalSize ? (
              <div className="avatar-crop-loading">
                <Spin />
              </div>
            ) : null}
            {imageUrl ? (
              <img
                src={imageUrl}
                alt={t("profile.avatar")}
                draggable={false}
                onLoad={handleImageLoad}
                onError={handleImageError}
                className="avatar-crop-image"
                style={{
                  width: displayWidth || undefined,
                  height: displayHeight || undefined,
                  opacity: naturalSize ? 1 : 0,
                  transform: `translate(-50%, -50%) translate3d(${offset.x}px, ${offset.y}px, 0)`,
                }}
              />
            ) : null}
            <div
              className="avatar-crop-mask"
              style={{ width: CROP_SIZE, height: CROP_SIZE }}
            >
              {dragging ? <div className="avatar-crop-grid" /> : null}
            </div>
          </div>

          <Typography.Text type="secondary" className="avatar-crop-hint">
            {t("profile.cropAvatarHint")}
          </Typography.Text>

          <div className="avatar-crop-controls">
            <Button
              type="text"
              size="small"
              icon={<ZoomOutOutlined />}
              aria-label={t("profile.cropZoom")}
              disabled={!naturalSize || zoom <= MIN_ZOOM}
              onClick={() => applyZoom(zoom - 0.15)}
            />
            <Slider
              className="avatar-crop-slider"
              min={MIN_ZOOM}
              max={MAX_ZOOM}
              step={ZOOM_STEP}
              value={zoom}
              disabled={!naturalSize}
              tooltip={{ formatter: (value) => `${Math.round((value ?? 1) * 100)}%` }}
              onChange={(value) => applyZoom(value)}
            />
            <Button
              type="text"
              size="small"
              icon={<ZoomInOutlined />}
              aria-label={t("profile.cropZoom")}
              disabled={!naturalSize || zoom >= MAX_ZOOM}
              onClick={() => applyZoom(zoom + 0.15)}
            />
          </div>
        </div>
      </Modal>
    </>
  );
}
