package http

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestNormalizeUploadedImageBytes_ReencodesToWebP(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 30, G: 120, B: 220, A: 200})
		}
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	outPNG, extPNG, err := normalizeUploadedImageBytes(pngBuf.Bytes())
	if err != nil {
		t.Fatalf("normalize png failed: %v", err)
	}
	if extPNG != ".webp" || !isWebPMagic(outPNG) {
		t.Fatalf("expected .webp output from png, got ext=%q len=%d", extPNG, len(outPNG))
	}
	if _, format, err := image.DecodeConfig(bytes.NewReader(outPNG)); err != nil || format != "webp" {
		t.Fatalf("normalized png is not decodable webp: format=%q err=%v", format, err)
	}

	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	outJPG, extJPG, err := normalizeUploadedImageBytes(jpgBuf.Bytes())
	if err != nil {
		t.Fatalf("normalize jpeg failed: %v", err)
	}
	if extJPG != ".webp" || !isWebPMagic(outJPG) {
		t.Fatalf("expected .webp output from jpeg, got ext=%q len=%d", extJPG, len(outJPG))
	}

	if _, _, err := normalizeUploadedImageBytes([]byte("<svg onload=alert(1)></svg>")); err == nil {
		t.Fatalf("expected svg payload to be rejected")
	}
}
